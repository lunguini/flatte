package window

import (
	"math"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// sliderState is a slider (and a button beside it) the way a gallery lays
// them out: 20 columns wide, one line tall.
func sliderState(steps int) *testState {
	return &testState{root: func(*testState) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{Gap: 2}, Children: []layout.Node{
			layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(20)}, Value: 0.5, Steps: steps},
			layout.Button{NodeBase: layout.NodeBase{ID: "ok"}, Label: "OK"},
		}}
	}}
}

// travel is where the knob's center can go in the slider's rect.
func travel(r layout.PointRect) (x0, x1 float64) {
	return r.X + sliderKnobD/2, r.X + r.W - sliderKnobD/2
}

func mouseEvents(s *testState) []flatte.MouseEvent {
	var out []flatte.MouseEvent
	for _, ev := range s.events {
		if m, ok := ev.(flatte.MouseEvent); ok {
			out = append(out, m)
		}
	}
	return out
}

func near64(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestSliderPressJumpsToThePointer(t *testing.T) {
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, x1 := travel(r)
	y := r.Y + r.H/2
	for _, want := range []float64{0, 0.1, 0.25, 0.5, 0.77, 1} {
		h.mouse(x0+want*(x1-x0), y, flatte.MouseLeft, flatte.MousePress, 0)
		ev := lastMouse(t, s)
		if ev.Target != "vol" || !ev.HasValue || !near64(ev.Value, want) {
			t.Fatalf("press at value %v: target %q value %v (has %v)", want, ev.Target, ev.Value, ev.HasValue)
		}
		h.mouse(x0+want*(x1-x0), y, flatte.MouseLeft, flatte.MouseRelease, 0)
	}
	// Past either end of the travel (the track's rounded caps) is the end.
	h.mouse(r.X+1, y, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); !ev.HasValue || ev.Value != 0 {
		t.Fatalf("press on the left cap: %+v", ev)
	}
	h.mouse(r.X+r.W-1, y, flatte.MouseLeft, flatte.MouseRelease, 0)
	h.mouse(r.X+r.W-1, y, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); !ev.HasValue || ev.Value != 1 {
		t.Fatalf("press on the right cap: %+v", ev)
	}
}

func TestSliderValueIsNotCellQuantized(t *testing.T) {
	// A pointer a fraction of a column apart must give different values:
	// the value follows the pointer in points, not the cell it is in.
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, _ := travel(r)
	y := r.Y + r.H/2
	h.mouse(x0+40, y, flatte.MouseLeft, flatte.MousePress, 0)
	a := lastMouse(t, s).Value
	h.mouse(x0+41, y, flatte.MouseLeft, flatte.MouseMotion, 0)
	b := lastMouse(t, s).Value
	if !(b > a) {
		t.Fatalf("a point further on gave %v then %v", a, b)
	}
}

func TestSliderGrabsTheWholeHeightAndASliver(t *testing.T) {
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x := r.X + r.W/2
	for name, y := range map[string]float64{
		"top edge":    r.Y + 0.5,
		"bottom edge": r.Y + r.H - 0.5,
		"just above":  r.Y - sliderGrabSlop + 0.5,
		"just below":  r.Y + r.H + sliderGrabSlop - 0.5,
	} {
		h.mouse(x, y, flatte.MouseLeft, flatte.MousePress, 0)
		if ev := lastMouse(t, s); ev.Target != "vol" || !ev.HasValue {
			t.Fatalf("%s: press at y=%v: %+v", name, y, ev)
		}
		h.mouse(x, y, flatte.MouseLeft, flatte.MouseRelease, 0)
	}
	// Further out is not the slider's.
	h.mouse(x, r.Y-sliderGrabSlop-2, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); ev.HasValue || ev.Target == "vol" {
		t.Fatalf("a press well above grabbed: %+v", ev)
	}
	h.mouse(x, r.Y-sliderGrabSlop-2, flatte.MouseLeft, flatte.MouseRelease, 0)
	// The sliver never steals a press from a control under it.
	ok := h.scene.Rects["ok"]
	h.mouse(ok.X+1, ok.Y+0.5, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); ev.Target != "ok" || ev.HasValue {
		t.Fatalf("a press on the button beside the slider: %+v", ev)
	}
}

func TestSliderDragIsCapturedUntilRelease(t *testing.T) {
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, x1 := travel(r)
	y := r.Y + r.H/2
	h.mouse(x0+0.5*(x1-x0), y, flatte.MouseLeft, flatte.MousePress, 0)
	ok := h.scene.Rects["ok"]
	for name, at := range map[string][2]float64{
		"over the next control": {ok.X + 2, ok.Y + 2},
		"far below the track":   {x0 + 0.25*(x1-x0), 90},
		"outside the window":    {-300, -300},
		"far right of it":       {5000, y},
	} {
		h.mouse(at[0], at[1], flatte.MouseLeft, flatte.MouseMotion, 0)
		ev := lastMouse(t, s)
		if ev.Target != "vol" || !ev.HasValue || ev.Value < 0 || ev.Value > 1 {
			t.Fatalf("%s: %+v", name, ev)
		}
	}
	// Outside the window to the left is 0; to the right 1.
	h.mouse(-300, y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); ev.Value != 0 {
		t.Fatalf("far left: %v", ev.Value)
	}
	h.mouse(5000, y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); ev.Value != 1 {
		t.Fatalf("far right: %v", ev.Value)
	}
	h.mouse(x0+0.3*(x1-x0), y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); !near64(ev.Value, 0.3) {
		t.Fatalf("back on the track: %v, want 0.3", ev.Value)
	}
	h.mouse(x0+0.6*(x1-x0), 500, flatte.MouseLeft, flatte.MouseRelease, 0)
	if ev := lastMouse(t, s); ev.Action != flatte.MouseRelease || ev.Target != "vol" || !near64(ev.Value, 0.6) {
		t.Fatalf("release off the track: %+v", ev)
	}
	// Let go: the pointer is just a pointer again.
	h.mouse(x0+0.9*(x1-x0), y, flatte.MouseNone, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); ev.HasValue {
		t.Fatalf("hover after release carries a value: %+v", ev)
	}
	h.mouse(x0+0.9*(x1-x0), y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); ev.HasValue {
		t.Fatalf("a drag that began elsewhere carries a value: %+v", ev)
	}
}

func TestSliderDragSnapsToStops(t *testing.T) {
	s := sliderState(5)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, x1 := travel(r)
	y := r.Y + r.H/2
	stop := (x1 - x0) / 4
	h.mouse(x0+1.4*stop, y, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); !near64(ev.Value, 0.25) {
		t.Fatalf("1.4 stops in: %v, want 0.25", ev.Value)
	}
	h.mouse(x0+2.6*stop, y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); !near64(ev.Value, 0.75) {
		t.Fatalf("2.6 stops in: %v, want 0.75", ev.Value)
	}
	// A short step of travel moves only once past the midpoint to the next
	// stop: no more than half a stop of travel to change it.
	h.mouse(x0+2.45*stop, y, flatte.MouseLeft, flatte.MouseMotion, 0)
	if ev := lastMouse(t, s); !near64(ev.Value, 0.5) {
		t.Fatalf("2.45 stops in: %v, want 0.5", ev.Value)
	}
}

func TestSliderEscapeCancelsTheDrag(t *testing.T) {
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, x1 := travel(r)
	y := r.Y + r.H/2
	h.mouse(x0+0.8*(x1-x0), y, flatte.MouseLeft, flatte.MousePress, 0)
	h.mouse(x0+0.2*(x1-x0), y, flatte.MouseLeft, flatte.MouseMotion, 0)
	before := len(s.events)
	h.key(flatte.KeyEvent{Key: flatte.KeyEscape})
	cancel := lastMouse(t, s)
	if !cancel.Cancel || cancel.Target != "vol" || !cancel.HasValue || !near64(cancel.Value, 0.5) {
		t.Fatalf("Escape: %+v, want a cancel carrying the value before the press (0.5)", cancel)
	}
	for _, ev := range s.events[before:] {
		if _, ok := ev.(flatte.KeyEvent); ok {
			t.Fatalf("the Escape reached the app: %+v", ev)
		}
	}
	after := len(s.events)
	h.mouse(x0+0.9*(x1-x0), y, flatte.MouseLeft, flatte.MouseMotion, 0)
	h.mouse(x0+0.9*(x1-x0), y, flatte.MouseLeft, flatte.MouseRelease, 0)
	for _, ev := range s.events[after:] {
		if m, ok := ev.(flatte.MouseEvent); ok && m.HasValue {
			t.Fatalf("the cancelled drag kept going: %+v", m)
		}
	}
	// The next press is a new drag.
	h.mouse(x0+0.1*(x1-x0), y, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); !ev.HasValue || ev.Cancel || !near64(ev.Value, 0.1) {
		t.Fatalf("a press after a cancel: %+v", ev)
	}
	h.mouse(x0+0.1*(x1-x0), y, flatte.MouseLeft, flatte.MouseRelease, 0)
	// Escape with no drag is the app's.
	h.key(flatte.KeyEvent{Key: flatte.KeyEscape})
	if k := lastKey(t, s); k.Key != flatte.KeyEscape {
		t.Fatalf("Escape with no drag: %+v", k)
	}
}

func TestSliderHoldsPressedWhileDragged(t *testing.T) {
	s := sliderState(0)
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	x0, x1 := travel(r)
	h.mouse(x0+0.5*(x1-x0), r.Y+r.H/2, flatte.MouseLeft, flatte.MousePress, 0)
	if h.pres.pressed != "vol" {
		t.Fatalf("pressed %q", h.pres.pressed)
	}
	// Off the track, the knob still shows the pointer's grip.
	h.mouse(x0, 90, flatte.MouseLeft, flatte.MouseMotion, 0)
	h.hover(x0, 90)
	if h.pres.hovered != "vol" || h.pres.pressed != "vol" {
		t.Fatalf("dragging off the track: hovered %q pressed %q", h.pres.hovered, h.pres.pressed)
	}
	h.mouse(x0, 90, flatte.MouseLeft, flatte.MouseRelease, 0)
	if h.pres.pressed != "" {
		t.Fatalf("released, pressed %q", h.pres.pressed)
	}
	h.hover(x0, 90)
	if h.pres.hovered != "" {
		t.Fatalf("released, hovered %q", h.pres.hovered)
	}
}

func TestDisabledSliderIsNotGrabbed(t *testing.T) {
	s := &testState{root: func(*testState) layout.Node {
		return layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(20)}, Value: 0.5, Disabled: true}
	}}
	h, _ := newTestHost(t, s)
	h.start(200, 100)
	h.render()
	r := h.scene.Rects["vol"]
	h.mouse(r.X+r.W/2, r.Y+1, flatte.MouseLeft, flatte.MousePress, 0)
	if ev := lastMouse(t, s); ev.HasValue {
		t.Fatalf("a disabled slider took the press: %+v", ev)
	}
	if got := len(mouseEvents(s)); got == 0 {
		t.Fatal("the press was not delivered at all")
	}
}
