package window

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

func controlsState() *testState {
	return &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Button{NodeBase: layout.NodeBase{ID: "ok", Tooltip: "Confirm"}, Label: "OK"},
			layout.Button{NodeBase: layout.NodeBase{ID: "off"}, Label: "Off", Disabled: true},
			layout.Input{NodeBase: layout.NodeBase{ID: "name"}, Value: "x"},
			layout.Label{NodeBase: layout.NodeBase{ID: "text"}, Text: "plain"},
		}}
	}}
}

func TestHostHoverPointerAndTooltip(t *testing.T) {
	s := controlsState()
	h, b := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	at := func(id string) (float64, float64) { r := h.scene.Rects[id]; return r.X + 1, r.Y + 1 }

	before := b.invalidates
	shape, tip := h.hover(at("ok"))
	if shape != pointerHand || tip != "Confirm" || h.pres.hovered != "ok" || b.invalidates != before+1 {
		t.Fatalf("over the button: shape %v tip %q hovered %q redraws %d", shape, tip, h.pres.hovered, b.invalidates-before)
	}
	h.hover(at("ok")) // unchanged: no redraw
	if b.invalidates != before+1 {
		t.Fatal("hovering the same control redrew")
	}
	if shape, _ := h.hover(at("off")); shape != pointerArrow || h.pres.hovered != "" {
		t.Fatalf("over a disabled button: shape %v hovered %q", shape, h.pres.hovered)
	}
	if shape, _ := h.hover(at("name")); shape != pointerText {
		t.Fatalf("over an input: shape %v, want text", shape)
	}
	if shape, tip := h.hover(at("text")); shape != pointerArrow || tip != "" {
		t.Fatalf("over a label: shape %v tip %q", shape, tip)
	}
	h.hover(at("ok"))
	h.hover(-1, -1) // left the view
	if h.pres.hovered != "" {
		t.Fatalf("left the view, hovered %q", h.pres.hovered)
	}
	// Hover is presentation: the app saw no events for it.
	for _, ev := range s.events {
		if _, ok := ev.(flatte.MouseEvent); ok {
			t.Fatalf("hover delivered %+v", ev)
		}
	}
}

func TestFramePointerAndMotionEvents(t *testing.T) {
	s := &testState{pointer: flatte.PointerShapeHand, root: func(*testState) layout.Node {
		return layout.Label{NodeBase: layout.NodeBase{ID: "text"}, Text: "plain"}
	}}
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["text"]
	if shape, _ := h.hover(r.X+1, r.Y+1); shape != pointerHand {
		t.Fatalf("frame pointer = %v, want hand", shape)
	}

	h.modifiers(flatte.ModSuper)
	mod, ok := s.events[len(s.events)-1].(flatte.ModifiersEvent)
	if !ok || mod.Mod != flatte.ModSuper || mod.Window != "" {
		t.Fatalf("modifier event = %#v", s.events[len(s.events)-1])
	}

	h.mouse(r.X+1, r.Y+1, flatte.MouseNone, flatte.MouseMotion, flatte.ModSuper)
	m := lastMouse(t, s)
	if m.Action != flatte.MouseMotion || m.Button != flatte.MouseNone || m.Mod != flatte.ModSuper || m.Target != "text" {
		t.Fatalf("motion event = %+v", m)
	}
}

func TestHostPressedControl(t *testing.T) {
	s := controlsState()
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	ok, off := h.scene.Rects["ok"], h.scene.Rects["off"]
	h.mouse(ok.X+1, ok.Y+1, flatte.MouseLeft, flatte.MousePress, 0)
	if pressed := h.presentation().pressed; pressed != "ok" {
		t.Fatalf("pressed %q, want ok", pressed)
	}
	if m := lastMouse(t, s); m.Target != "ok" {
		t.Fatalf("the click reached the app as %+v", m)
	}
	h.mouse(ok.X+1, ok.Y+1, flatte.MouseLeft, flatte.MouseRelease, 0)
	if pressed := h.presentation().pressed; pressed != "" {
		t.Fatalf("released, still pressed %q", pressed)
	}
	h.mouse(off.X+1, off.Y+1, flatte.MouseLeft, flatte.MousePress, 0)
	if pressed := h.presentation().pressed; pressed != "" {
		t.Fatalf("a disabled button shows pressed")
	}
}

func TestHostHoverIgnoresClippedAndCoveredRows(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Text: "head"},
			layout.Scroll{NodeBase: layout.NodeBase{H: layout.Fixed(2)}, OffsetY: 1, Child: layout.Col{Children: []layout.Node{
				layout.Label{NodeBase: layout.NodeBase{ID: "hidden", H: layout.Fixed(1)}, Text: "hidden"},
				layout.Label{NodeBase: layout.NodeBase{ID: "row", H: layout.Fixed(1)}, Text: "row"},
				layout.Label{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Text: "bottom"},
			}}},
			layout.Label{NodeBase: layout.NodeBase{ID: "modal", Overlay: true, W: layout.Fixed(4), H: layout.Fixed(1)}, Text: "modal"},
		}}
	}}
	h, _ := newTestHost(t, s)
	h.start(200, 60)
	h.render()
	r := h.scene.Rects["hidden"]
	h.hover(r.X+1, r.Y+1)
	if h.over["hidden"] {
		t.Fatal("clipped row hovered")
	}
	r = h.scene.Rects["modal"]
	h.hover(r.X+1, r.Y+1)
	if h.over["row"] || !h.over["modal"] {
		t.Fatalf("covered row hovered: %v", h.over)
	}
}

func TestHostInteractiveBoxHoverIsDefaultPresentation(t *testing.T) {
	state := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Row{NodeBase: layout.NodeBase{ID: "item", Box: layout.Box{Interactive: true, Round: true}}, Children: []layout.Node{layout.Label{Text: "Choose"}}},
			layout.Row{NodeBase: layout.NodeBase{ID: "plain"}, Children: []layout.Node{layout.Label{Text: "Plain"}}},
		}}
	}}
	host, _ := newTestHost(t, state)
	host.start(200, 100)
	host.render()
	rect := host.scene.Rects["item"]
	shape, _ := host.hover(rect.X+1, rect.Y+1)
	if shape != pointerHand || !host.over["item"] {
		t.Fatalf("interactive row shape=%v over=%v", shape, host.over)
	}
	if len(state.events) != 0 {
		for _, event := range state.events {
			if _, ok := event.(flatte.MouseEvent); ok {
				t.Fatal("hover wrote app state")
			}
		}
	}
	rect = host.scene.Rects["plain"]
	if shape, _ := host.hover(rect.X+1, rect.Y+1); shape != pointerArrow {
		t.Fatal("ordinary row became interactive")
	}
}

func TestInteractiveItemHoverRespectsScrollAndOverlay(t *testing.T) {
	state := &testState{root: func(*testState) layout.Node {
		item := func(id string) layout.Node {
			return layout.Row{NodeBase: layout.NodeBase{ID: id, H: layout.Fixed(1), Box: layout.Box{Interactive: true}}, Children: []layout.Node{layout.Label{Text: id}}}
		}
		return layout.Col{Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Text: "header"},
			layout.Scroll{NodeBase: layout.NodeBase{H: layout.Fixed(2)}, OffsetY: 1, Child: layout.Col{Children: []layout.Node{item("hidden-item"), item("visible-item"), item("last-item")}}},
			layout.Label{NodeBase: layout.NodeBase{ID: "cover", Overlay: true, W: layout.Fixed(4), H: layout.Fixed(1)}, Text: "cover"},
		}}
	}}
	host, _ := newTestHost(t, state)
	host.start(200, 60)
	host.render()
	hidden := host.scene.Rects["hidden-item"]
	if shape, _ := host.hover(hidden.X+1, hidden.Y+1); shape != pointerArrow || host.over["hidden-item"] {
		t.Fatal("clipped item gained hover")
	}
	visible := host.scene.Rects["visible-item"]
	if shape, _ := host.hover(visible.X+1, visible.Y+1); shape != pointerHand {
		t.Fatal("visible item lacks hover")
	}
	cover := host.scene.Rects["cover"]
	if shape, _ := host.hover(cover.X+1, cover.Y+1); shape != pointerArrow || host.over["visible-item"] {
		t.Fatal("item behind overlay gained hover")
	}
}

// A box marked Resize is a splitter: the pointer over it is a resize arrow
// along its axis, and it is not a control (no hover fill).
func TestHostResizeBoxShowsAResizePointer(t *testing.T) {
	state := &testState{root: func(*testState) layout.Node {
		return layout.Row{Children: []layout.Node{
			layout.Col{NodeBase: layout.NodeBase{ID: "left", W: layout.Grow(1)}, Children: []layout.Node{layout.Label{Text: "a"}}},
			layout.Col{NodeBase: layout.NodeBase{ID: "split", W: layout.Points(6), Box: layout.Box{Resize: layout.ResizeColumns}}},
			layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: []layout.Node{
				layout.Col{NodeBase: layout.NodeBase{ID: "top", H: layout.Grow(1)}},
				layout.Col{NodeBase: layout.NodeBase{ID: "hsplit", H: layout.Points(6), Box: layout.Box{Resize: layout.ResizeRows}}},
				layout.Col{NodeBase: layout.NodeBase{H: layout.Grow(1)}},
			}},
		}}
	}}
	host, _ := newTestHost(t, state)
	host.start(200, 100)
	host.render()
	r := host.scene.Rects["split"]
	if shape, _ := host.hover(r.X+r.W/2, r.Y+r.H/2); shape != pointerResizeColumns {
		t.Fatalf("over a column splitter: shape %v", shape)
	}
	r = host.scene.Rects["hsplit"]
	if shape, _ := host.hover(r.X+r.W/2, r.Y+r.H/2); shape != pointerResizeRows {
		t.Fatalf("over a row splitter: shape %v", shape)
	}
	if host.pres.hovered != "" {
		t.Fatalf("a splitter took hover presentation: %q", host.pres.hovered)
	}
	r = host.scene.Rects["left"]
	if shape, _ := host.hover(r.X+r.W/2, r.Y+r.H/2); shape == pointerResizeColumns || shape == pointerResizeRows {
		t.Fatal("resize pointer outside the splitter")
	}
}

// A splitter that moves under a still pointer (a pane shown or dragged
// wider) changes the pointer shape without a mouse move: asking the host
// again where the pointer rests gives the new frame's answer, in a layout
// of bordered panes and a splitter drawn as a hairline.
func TestHostResizePointerFollowsASplitterMovedUnderAStillPointer(t *testing.T) {
	state := &testState{}
	var leftW int
	state.root = func(*testState) layout.Node {
		line := layout.Col{NodeBase: layout.NodeBase{W: layout.Points(1), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillSeparator}}}
		return layout.Row{Children: []layout.Node{
			layout.Col{NodeBase: layout.NodeBase{ID: "left", W: layout.Points(leftW), H: layout.Grow(1), Box: layout.Box{Border: layout.BorderRounded}}},
			layout.Row{NodeBase: layout.NodeBase{ID: "split", W: layout.Points(8), H: layout.Grow(1), Box: layout.Box{Resize: layout.ResizeColumns}},
				Align: layout.AlignStretch, Children: []layout.Node{layout.NewSpacer(), line, layout.NewSpacer()}},
			layout.Col{NodeBase: layout.NodeBase{ID: "right", W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Border: layout.BorderRounded}}},
		}}
	}
	host, _ := newTestHost(t, state)
	host.start(300, 100)
	leftW = 100
	host.render()
	r := host.scene.Rects["split"]
	x, y := r.X+r.W/2, r.Y+r.H/2 // on the hairline itself
	if shape, _ := host.hover(x, y); shape != pointerResizeColumns {
		t.Fatalf("over the splitter's hairline: shape %v", shape)
	}
	leftW = 160 // the splitter moves right, away from the still pointer
	host.invalidate()
	host.render()
	if shape, _ := host.refreshPointer(); shape == pointerResizeColumns {
		t.Fatalf("a splitter moved from under the pointer still shows its pointer")
	}
	leftW = 100 // and back
	host.invalidate()
	host.render()
	if shape, _ := host.refreshPointer(); shape != pointerResizeColumns {
		t.Fatalf("a splitter moved under the pointer: shape %v", shape)
	}
}

// An app's Frame.Pointer shows during a button drag too: AppKit sends a
// drag no hover, so the host applies the frame's shape after each press
// and drag event, and hovers again on the release.
func TestFramePointerAppliesDuringADrag(t *testing.T) {
	type dragState struct {
		pointer flatte.PointerShape
		claim   bool
	}
	s := &dragState{claim: true}
	app := flatte.App[dragState]{
		State: s,
		Handle: func(s *dragState, ev flatte.Event, _ flatte.Effects[dragState]) {
			m, ok := ev.(flatte.MouseEvent)
			if !ok || m.Button != flatte.MouseLeft || !s.claim {
				return
			}
			switch m.Action {
			case flatte.MousePress:
				s.pointer = flatte.PointerShapeGrab
			case flatte.MouseMotion:
				s.pointer = flatte.PointerShapeGrabbing
			case flatte.MouseRelease:
				s.pointer = flatte.PointerShapeDefault
			}
		},
		View: func(s *dragState, _ flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Root: layout.Col{Children: []layout.Node{
				layout.Label{NodeBase: layout.NodeBase{ID: "tab"}, Text: "tab"},
				layout.Input{NodeBase: layout.NodeBase{ID: "name"}, Value: "x"},
			}}, Pointer: s.pointer}
		},
	}
	h, _ := newTestHostWithApp(t, app)
	h.start(200, 100)
	h.render()
	tab, name := h.scene.Rects["tab"], h.scene.Rects["name"]
	step := func(x, y float64, action flatte.MouseAction) (pointer, bool) {
		h.mouse(x, y, flatte.MouseLeft, action, 0)
		return h.pointerAfter(x, y, action)
	}
	if shape, ok := step(tab.X+1, tab.Y+1, flatte.MousePress); !ok || shape != pointerGrab {
		t.Fatalf("press: %v %v, want the open hand", shape, ok)
	}
	if shape, ok := step(name.X+2, name.Y+2, flatte.MouseMotion); !ok || shape != pointerGrabbing {
		t.Fatalf("drag over a field: %v %v, want the closed hand", shape, ok)
	}
	if shape, ok := step(name.X+2, name.Y+2, flatte.MouseRelease); !ok || shape != pointerText {
		t.Fatalf("release over a field: %v %v, want what hover shows", shape, ok)
	}
	if h.pointerX != name.X+2 || !h.pointerKnown {
		t.Fatalf("the release did not record the pointer: %v %v", h.pointerX, h.pointerKnown)
	}

	// A drag the app does not claim keeps the shape it began with.
	s.claim = false
	h.mouse(tab.X+1, tab.Y+1, flatte.MouseLeft, flatte.MousePress, 0)
	if _, ok := step(name.X+2, name.Y+2, flatte.MouseMotion); ok {
		t.Fatal("an unclaimed drag changed the pointer")
	}
	// One that stops asking mid-drag goes back to the arrow.
	s.claim = true
	if shape, ok := step(name.X+2, name.Y+2, flatte.MouseMotion); !ok || shape != pointerGrabbing {
		t.Fatalf("claimed mid-drag: %v %v", shape, ok)
	}
	s.claim = false
	s.pointer = flatte.PointerShapeDefault
	h.dirty = true
	if shape, ok := step(name.X+3, name.Y+2, flatte.MouseMotion); !ok || shape != pointerArrow {
		t.Fatalf("stopped asking mid-drag: %v %v, want the arrow", shape, ok)
	}
	if _, ok := step(name.X+4, name.Y+2, flatte.MouseMotion); ok {
		t.Fatal("the arrow was shown again")
	}
}

// Every frame pointer maps to its backend shape when hovering.
func TestFramePointerShapes(t *testing.T) {
	for frame, want := range map[flatte.PointerShape]pointer{
		flatte.PointerShapeHand:     pointerHand,
		flatte.PointerShapeGrab:     pointerGrab,
		flatte.PointerShapeGrabbing: pointerGrabbing,
	} {
		s := &testState{pointer: frame, root: func(*testState) layout.Node {
			return layout.Input{NodeBase: layout.NodeBase{ID: "name"}, Value: "x"}
		}}
		h, _ := newTestHost(t, s)
		h.start(200, 100)
		h.render()
		r := h.scene.Rects["name"]
		if shape, _ := h.hover(r.X+2, r.Y+2); shape != want {
			t.Errorf("frame %v: %v, want %v", frame, shape, want)
		}
	}
}

// A pointer resting anywhere over a control settles on one shape: hovering
// redraws the control, and each frame drawn asks the host for the pointer
// again, which must give the same shape and no further redraw (a pointer
// over buttons must not switch shapes from frame to frame).
func TestRestingPointerShapeSettles(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			kit.Action{ID: "act", Icon: layout.IconNone, Glyph: "x", Tooltip: "Close"}.Layout(),
			kit.ToggleButton{ID: "tog", Label: "Aa", Tooltip: "Case"}.Layout(),
			layout.Button{NodeBase: layout.NodeBase{ID: "ok", Tooltip: "Confirm"}, Label: "OK"},
			layout.Button{NodeBase: layout.NodeBase{ID: "plain"}, Label: "Plain button", Plain: true},
			layout.Label{NodeBase: layout.NodeBase{ID: "text"}, Text: "selectable", Selectable: true},
		}}
	}}
	h, b := newTestHost(t, s)
	h.start(300, 200)
	h.render()
	for _, id := range []string{"act", "tog", "ok", "plain"} {
		r := h.scene.Rects[id]
		for y := r.Y; y < r.Y+r.H; y += 2 {
			for x := r.X; x < r.X+r.W; x += 2 {
				shape, _ := h.hover(x, y)
				if shape != pointerHand {
					t.Fatalf("%s at %v,%v: shape %v", id, x, y, shape)
				}
				for range 3 { // frames drawn under the resting pointer
					h.fresh()
					before := b.invalidates
					if again, _ := h.refreshPointer(); again != shape || b.invalidates != before {
						t.Fatalf("%s at %v,%v: a frame gave %v (redraws %d), want %v and none", id, x, y, again, b.invalidates-before, shape)
					}
				}
			}
		}
	}
}
