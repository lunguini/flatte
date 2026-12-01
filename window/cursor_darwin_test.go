package window

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte/flatui/layout"
)

// Every pointer shape is a distinct system cursor, the two resize shapes
// included.
func TestPointerCursors(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	seen := map[string]pointer{}
	for shape := pointerArrow; shape <= pointerGrabbing; shape++ {
		name := cursorName(shape)
		if !objc.Send[bool](class("NSCursor"), sel("respondsToSelector:"), sel(name)) {
			t.Errorf("shape %v: NSCursor has no %s", shape, name)
		}
		if other, ok := seen[name]; ok {
			t.Errorf("shapes %v and %v are both %s", other, shape, name)
		}
		seen[name] = shape
	}
	if cursorName(pointerResizeColumns) != "resizeLeftRightCursor" || cursorName(pointerResizeRows) != "resizeUpDownCursor" {
		t.Errorf("resize cursors: columns %s, rows %s", cursorName(pointerResizeColumns), cursorName(pointerResizeRows))
	}
}

// The view owns the window's cursor: its tracking area asks it for cursor
// updates, and whatever reset the cursor (AppKit's arrow after cursor
// rects are rebuilt, a redraw, the blur view), a cursor update, the cursor
// rects and a redraw put back the shape the pointer last asked for.
func TestViewOwnsTheCursor(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, layout.Metrics{Column: 8, Line: 20}, "cursor", 40, 10, 20, 4, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		for _, name := range []string{"cursorUpdate:", "resetCursorRects", "mouseEntered:"} {
			if !objc.Send[bool](view, sel("respondsToSelector:"), sel(name)) {
				t.Errorf("view does not respond to %s", name)
			}
		}
		areas := view.Send(sel("trackingAreas"))
		if n := objc.Send[uint](areas, sel("count")); n != 1 {
			t.Errorf("%d tracking areas", n)
			return
		}
		if opts := objc.Send[uint](areas.Send(sel("objectAtIndex:"), uint(0)), sel("options")); opts&nsTrackingCursorUpdate == 0 {
			t.Errorf("tracking options %#x ask for no cursor updates", opts)
		}
		st := &windowState{view: view, window: win, inside: true}
		register(st)
		defer unregister(st)
		cursor := func(name string) objc.ID { return class("NSCursor").Send(sel(name)) }
		arrow := func() { cursor("arrowCursor").Send(sel("set")) }
		current := func() objc.ID { return class("NSCursor").Send(sel("currentCursor")) }
		for _, shape := range []pointer{pointerResizeColumns, pointerResizeRows} {
			want := cursor(cursorName(shape))
			st.showPointer(shape)
			if current() != want {
				t.Errorf("shape %v not shown", shape)
			}
			arrow()
			view.Send(sel("cursorUpdate:"), objc.ID(0))
			if current() != want {
				t.Errorf("shape %v: a cursor update left the arrow", shape)
			}
			arrow()
			st.reapplyPointer()
			if current() != want {
				t.Errorf("shape %v: a redraw left the arrow", shape)
			}
		}
		// Once the window is not key, a redraw leaves the cursor alone: the
		// pointer may be over another app by then.
		defer func(stop func()) { delegateStop = stop }(delegateStop)
		delegate, err := newDelegate(func() {})
		if err != nil {
			t.Error(err)
			return
		}
		defer delegate.Send(sel("release"))
		delegate.Send(sel("windowDidResignKey:"), class("NSNotification").Send(sel("notificationWithName:object:"), nsString("NSWindowDidResignKeyNotification"), win))
		arrow()
		st.reapplyPointer()
		if current() != cursor("arrowCursor") {
			t.Error("a redraw set the cursor after the window resigned key")
		}
		st.inside = true
		st.showPointer(pointerArrow)
		cursor("IBeamCursor").Send(sel("set"))
		view.Send(sel("cursorUpdate:"), objc.ID(0))
		if current() != cursor("arrowCursor") {
			t.Error("a cursor update did not show the arrow asked for")
		}
	})
}
