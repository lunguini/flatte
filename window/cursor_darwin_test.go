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

// The view owns the window's cursor: AppKit's cursor rects are off for the
// window, its tracking area asks the view for cursor updates, and whatever
// reset the cursor, a cursor update or a redraw puts back the shape the
// pointer last asked for.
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
		if objc.Send[bool](win, sel("areCursorRectsEnabled")) {
			t.Error("the window's cursor rects are on: AppKit would apply a cursor of its own")
		}
		for _, name := range []string{"cursorUpdate:", "mouseEntered:"} {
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

// restingUI answers the host's pointer query with a shape the test picks.
type restingUI struct {
	ui
	shape pointer
	asked int
}

func (r *restingUI) refreshPointer() (pointer, string) { r.asked++; return r.shape, "" }

// AppKit may put the arrow back after the event that set a splitter's
// resize pointer, and a layout can move a splitter under a still pointer:
// the pointer is shown again when the event is done, and a drawn frame
// shows what the pointer's place gives now.
func TestResizePointerSurvivesAppKitResettingIt(t *testing.T) {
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
		ui := &restingUI{shape: pointerResizeColumns}
		st := &windowState{view: view, window: win, ui: ui, inside: true, moved: true}
		register(st)
		defer unregister(st)
		cursor := func(name string) objc.ID { return class("NSCursor").Send(sel(name)) }
		current := func() objc.ID { return class("NSCursor").Send(sel("currentCursor")) }

		st.showPointer(pointerResizeColumns)
		cursor("arrowCursor").Send(sel("set")) // AppKit, after the event
		runPosted()
		if current() != cursor("resizeLeftRightCursor") {
			t.Error("the resize pointer was not shown again after the event")
		}

		// A frame drawn under a pointer that has not moved: the splitter went.
		ui.shape = pointerArrow
		st.followPointer()
		if current() != cursor("arrowCursor") || st.cursor != pointerArrow {
			t.Errorf("a frame without a splitter under the pointer left %v", st.cursor)
		}
		// And one that put it there.
		ui.shape = pointerResizeRows
		st.followPointer()
		if current() != cursor("resizeUpDownCursor") {
			t.Error("a splitter moved under the pointer did not show its resize pointer")
		}

		// Before the pointer has moved over the view, a frame only keeps the
		// cursor it has, and outside the view it sets none.
		asked := ui.asked
		st.moved = false
		cursor("arrowCursor").Send(sel("set"))
		st.followPointer()
		if ui.asked != asked || current() != cursor("resizeUpDownCursor") {
			t.Errorf("an unmoved pointer was asked for (%d, was %d) or the cursor not kept", ui.asked, asked)
		}
		st.inside = false
		cursor("arrowCursor").Send(sel("set"))
		st.followPointer()
		if current() != cursor("arrowCursor") {
			t.Error("a frame set the cursor with the pointer outside")
		}
	})
}

// A pointer resting over a button writes the cursor once: moves, drawn
// frames and the event's second look find it already shown, so nothing
// else writes it while AppKit leaves it alone. When something does reset
// it, the next frame writes it back, once.
func TestRestingPointerWritesTheCursorOnce(t *testing.T) {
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
		ui := &restingUI{shape: pointerHand}
		st := &windowState{view: view, window: win, ui: ui, inside: true, moved: true}
		register(st)
		defer unregister(st)
		cursor := func(name string) objc.ID { return class("NSCursor").Send(sel(name)) }
		current := func() objc.ID { return class("NSCursor").Send(sel("currentCursor")) }
		cursor("arrowCursor").Send(sel("set"))

		for range 20 { // moves over the button, a frame after each
			st.showPointer(pointerHand)
			st.followPointer()
		}
		runPosted()
		if st.cursorWrites != 1 || current() != cursor("pointingHandCursor") {
			t.Errorf("a resting pointer wrote the cursor %d times, showing %v", st.cursorWrites, current())
		}

		cursor("arrowCursor").Send(sel("set")) // AppKit
		st.followPointer()
		st.followPointer()
		if st.cursorWrites != 2 || current() != cursor("pointingHandCursor") {
			t.Errorf("after a reset: %d writes, showing %v", st.cursorWrites, current())
		}

		// A cursor update says the pointer came back: written even when it
		// looks the same.
		view.Send(sel("cursorUpdate:"), objc.ID(0))
		if st.cursorWrites != 3 {
			t.Errorf("a cursor update wrote %d times in all", st.cursorWrites)
		}

		// Moving over a label and back to the button writes each shape once.
		before := st.cursorWrites
		for _, shape := range []pointer{pointerText, pointerText, pointerHand, pointerHand} {
			st.showPointer(shape)
		}
		runPosted()
		if st.cursorWrites != before+2 {
			t.Errorf("two shape changes wrote %d times", st.cursorWrites-before)
		}
	})
}
