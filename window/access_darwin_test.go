package window

import (
	"context"
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// The view exposes its scene's elements to VoiceOver as AppKit
// accessibility objects: roles, labels, help, values and state, frames on
// the screen that hit-test back to the element, and a press that reaches
// the app as a click on the node.
func TestAccessElementsInAppKit(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	s := controlsState()
	m := metrics()
	b := &fakeBackend{}
	h := newHost(context.Background(), testApp(s), m, b.post, func() {}, func() {})
	t.Cleanup(func() { h.cancel(); h.session.Cancel() })
	h.start(300, 160)
	h.render()
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, m, "a11y", 40, 10, 20, 4, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		st := &windowState{view: view, window: win, ui: h.surface, m: m}
		register(st)
		defer unregister(st)
		st.drawn = &drawnFrame{scene: h.scene}
		if len(h.scene.Access) != 0 {
			t.Error("a tree built before anything asked for it")
		}

		kids := view.Send(sel("accessibilityChildren"))
		n := int(objc.Send[uint](kids, sel("count")))
		els := map[string]objc.ID{}
		for i := range n {
			e := kids.Send(sel("objectAtIndex:"), uint(i))
			els[plainString(e.Send(sel("accessibilityIdentifier")))] = e
		}
		str := func(e objc.ID, name string) string { return plainString(e.Send(sel(name))) }
		for id, want := range map[string][3]string{
			"ok":   {"AXButton", "OK", "Confirm"},
			"off":  {"AXButton", "Off", ""},
			"name": {"AXTextField", "", ""},
			"text": {"AXStaticText", "plain", ""},
		} {
			e := els[id]
			if e == 0 {
				t.Errorf("%s: no element among %d", id, n)
				continue
			}
			if got := [3]string{str(e, "accessibilityRole"), str(e, "accessibilityLabel"), str(e, "accessibilityHelp")}; got != want {
				t.Errorf("%s: role, label, help %q, want %q", id, got, want)
			}
			if p := e.Send(sel("accessibilityParent")); p != view {
				t.Errorf("%s: parent %v, want the view", id, p)
			}
		}
		if objc.Send[bool](els["off"], sel("isAccessibilityEnabled")) || !objc.Send[bool](els["ok"], sel("isAccessibilityEnabled")) {
			t.Error("enabled state wrong")
		}
		if v := str(els["name"], "accessibilityValue"); v != "x" {
			t.Errorf("field value %q", v)
		}

		// The frame is the node's rect on the screen, and hit-tests back.
		ok := els["ok"]
		f := objc.Send[CGRect](ok, sel("accessibilityFrame"))
		r := h.scene.Rects["ok"]
		if math.Abs(f.Size.Width-r.W) > 0.5 || math.Abs(f.Size.Height-r.H) > 0.5 {
			t.Errorf("frame %+v, want the node's size %+v", f.Size, r)
		}
		mid := CGPoint{X: f.Origin.X + f.Size.Width/2, Y: f.Origin.Y + f.Size.Height/2}
		if hit := view.Send(sel("accessibilityHitTest:"), mid); hit != ok {
			t.Errorf("hit test at the frame's middle: %v, want the button %v", hit, ok)
		}

		// Elements keep their identity across frames.
		st.accessFrameDrawn()
		again := view.Send(sel("accessibilityChildren"))
		if e := again.Send(sel("objectAtIndex:"), uint(0)); e != kids.Send(sel("objectAtIndex:"), uint(0)) {
			t.Error("a redraw replaced the elements")
		}

		// Press clicks the node.
		s.events = nil
		if !objc.Send[bool](ok, sel("accessibilityPerformPress")) {
			t.Error("press refused")
		}
		var pressed bool
		for _, ev := range s.events {
			if me, isMouse := ev.(flatte.MouseEvent); isMouse && me.Target == "ok" && me.Action == flatte.MousePress {
				pressed = true
			}
		}
		if !pressed {
			t.Errorf("press reached the app as %+v", s.events)
		}
		if objc.Send[bool](els["off"], sel("accessibilityPerformPress")) {
			t.Error("a disabled button pressed")
		}
	})
}

// VoiceOver presses a row, an option or a button itself, though another
// node covers its middle; a list or a group offers no press, so it cannot
// press whatever row or option sits under its middle.
func TestAccessPressReachesTheElement(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	s := pressState()
	m := metrics()
	b := &fakeBackend{}
	h := newHost(context.Background(), testApp(s), m, b.post, func() {}, func() {})
	t.Cleanup(func() { h.cancel(); h.session.Cancel() })
	h.start(400, 400)
	h.render()
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, m, "a11y", 40, 10, 50, 50, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		st := &windowState{view: view, window: win, ui: h.surface, m: m}
		register(st)
		defer unregister(st)
		st.drawn = &drawnFrame{scene: h.scene}

		els := map[string]objc.ID{}
		var walk func(objc.ID)
		walk = func(parent objc.ID) {
			kids := parent.Send(sel("accessibilityChildren"))
			for i := range int(objc.Send[uint](kids, sel("count"))) {
				e := kids.Send(sel("objectAtIndex:"), uint(i))
				if id := plainString(e.Send(sel("accessibilityIdentifier"))); id != "" {
					els[id] = e
				}
				walk(e)
			}
		}
		walk(view)
		allowed := func(e objc.ID) bool {
			return objc.Send[bool](e, sel("isAccessibilitySelectorAllowed:"), sel("accessibilityPerformPress"))
		}
		for _, id := range []string{"row", "b", "seg:1"} {
			e := els[id]
			if e == 0 {
				t.Errorf("%s: no element", id)
				continue
			}
			s.events = nil
			if !allowed(e) || !objc.Send[bool](e, sel("accessibilityPerformPress")) {
				t.Errorf("%s: press refused", id)
			}
			if got := pressTargets(s.events); len(got) != 2 || got[0] != id || got[1] != id {
				t.Errorf("%s: the press reached %v", id, got)
			}
		}
		for _, id := range []string{"seg", "set"} {
			e := els[id]
			if e == 0 {
				t.Errorf("%s: no element", id)
				continue
			}
			s.events = nil
			if allowed(e) || objc.Send[bool](e, sel("accessibilityPerformPress")) || len(pressTargets(s.events)) != 0 {
				t.Errorf("%s: a group pressed %v", id, pressTargets(s.events))
			}
		}
	})
}

// AppKit is told a grid's text is focused, its selection and its lines,
// and a tree row's depth and whether it is open; other elements offer
// neither.
func TestAccessTextAndTreeInAppKit(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Text{NodeBase: layout.NodeBase{ID: "ed", W: layout.Fixed(5), H: layout.Fixed(2)}, String: "hello\nworld",
				Focused: true, Caret: &layout.Caret{X: 2, Y: 1}, SelStart: layout.Caret{X: 3}, SelEnd: layout.Caret{X: 2, Y: 1}},
			kit.ListRow{ID: "dir", Title: "src", Disclosure: kit.DisclosureOpen}.Layout(),
			kit.ListRow{ID: "file", Title: "a.go", Disclosure: kit.DisclosureLeaf, Indent: 1}.Layout(),
			kit.ListRow{ID: "flat", Title: "flat"}.Layout(),
		}}
	}}
	m := metrics()
	b := &fakeBackend{}
	h := newHost(context.Background(), testApp(s), m, b.post, func() {}, func() {})
	t.Cleanup(func() { h.cancel(); h.session.Cancel() })
	h.start(300, 300)
	h.render()
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, m, "a11y", 40, 20, 20, 4, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		st := &windowState{view: view, window: win, ui: h.surface, m: m}
		register(st)
		defer unregister(st)
		st.drawn = &drawnFrame{scene: h.scene}

		kids := view.Send(sel("accessibilityChildren"))
		els := map[string]objc.ID{}
		for i := range int(objc.Send[uint](kids, sel("count"))) {
			e := kids.Send(sel("objectAtIndex:"), uint(i))
			els[plainString(e.Send(sel("accessibilityIdentifier")))] = e
		}
		ed := els["ed"]
		if ed == 0 || els["dir"] == 0 || els["file"] == 0 || els["flat"] == 0 {
			t.Errorf("elements %v", els)
			return
		}
		if view.Send(sel("accessibilityFocusedUIElement")) != ed || !objc.Send[bool](ed, sel("isAccessibilityFocused")) {
			t.Error("the focused text is not the focused element")
		}
		if r := objc.Send[NSRange](ed, sel("accessibilitySelectedTextRange")); r != (NSRange{Location: 3, Length: 5}) {
			t.Errorf("selected range %+v", r)
		}
		if got := plainString(ed.Send(sel("accessibilitySelectedText"))); got != "lo\nwo" {
			t.Errorf("selected text %q", got)
		}
		line := objc.Send[int](ed, sel("accessibilityLineForIndex:"), 8)
		r := objc.Send[NSRange](ed, sel("accessibilityRangeForLine:"), line)
		if got := plainString(ed.Send(sel("accessibilityStringForRange:"), r)); line != 1 || got != "world" {
			t.Errorf("line %d %+v reads %q", line, r, got)
		}
		allowed := func(id, name string) bool {
			return objc.Send[bool](els[id], sel("isAccessibilitySelectorAllowed:"), sel(name))
		}
		for id, want := range map[string]struct {
			subrole                string
			level                  int
			open, leveled, folding bool
		}{
			"dir": {"AXOutlineRow", 0, true, true, true}, "file": {"AXOutlineRow", 1, false, true, false}, "flat": {"", 0, false, false, false},
		} {
			e := els[id]
			if sub := plainString(e.Send(sel("accessibilitySubrole"))); sub != want.subrole {
				t.Errorf("%s: subrole %q", id, sub)
			}
			if objc.Send[int](e, sel("accessibilityDisclosureLevel")) != want.level || objc.Send[bool](e, sel("isAccessibilityExpanded")) != want.open || objc.Send[bool](e, sel("isAccessibilityDisclosed")) != want.open {
				t.Errorf("%s: level or open state wrong", id)
			}
			if allowed(id, "accessibilityDisclosureLevel") != want.leveled || allowed(id, "isAccessibilityExpanded") != want.folding || allowed(id, "accessibilityStringForRange:") {
				t.Errorf("%s: offers the wrong attributes", id)
			}
		}
	})
}
