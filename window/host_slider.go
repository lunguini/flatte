package window

import (
	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// sliderGrabSlop is how far, in points, past a slider's rect a press still
// grabs it, where nothing else is: a knob taller than a tight line, or a
// pointer a hair off.
const sliderGrabSlop = 4.0

// sliderDrag is a left-button drag on a slider: from the press until the
// release the window targets the slider with the value under the pointer,
// wherever the pointer goes (see sliderValueAt).
type sliderDrag struct {
	id string
	// from is the slider's value when the drag began, which Escape puts back.
	from float64
	// x, y is where the pointer last was, in points.
	x, y float64
	// cancelled: Escape ended the drag; what remains of the button press is
	// swallowed.
	cancelled bool
}

// sliderValueAt is the value (0..1) of the slider op for a pointer at x
// points: 0 at the knob's centre when it is furthest left, 1 furthest
// right, so the knob sits under the pointer; snapped to the nearest stop
// with Steps.
func sliderValueAt(op layout.ControlOp, x float64) float64 {
	sh := sliderShapeOf(op.Rect, 0, op.Steps)
	span := sh.x1 - sh.x0
	if !(span > 0) {
		return 0
	}
	v := min(max((x-sh.x0)/span, 0), 1)
	if op.Steps > 1 {
		v = float64(layout.Slider{Steps: op.Steps}.Stop(v)) / float64(op.Steps-1)
	}
	return v
}

// slider is the enabled slider with id in the scene.
func (s *surface) slider(id string) (layout.ControlOp, bool) {
	op, ok := s.control(id)
	return op, ok && op.Kind == layout.ControlSlider
}

// sliderAt is the slider a press at (x, y) grabs, given hit, the ID the hit
// test found there: the slider itself, or one within sliderGrabSlop of the
// point when what is under it is not a control of its own.
func (s *surface) sliderAt(scene layout.Scene, x, y float64, hit string) (layout.ControlOp, bool) {
	if op, ok := s.slider(hit); ok {
		return op, true
	}
	if _, ok := s.control(hit); ok || hit != "" && (s.interactiveBox(hit) || s.resizeBox(hit) != layout.ResizeNone || s.runTarget(hit)) {
		return layout.ControlOp{}, false
	}
	if _, ok := s.input(hit); ok {
		return layout.ControlOp{}, false
	}
	for i := len(scene.Ops) - 1; i >= 0; i-- {
		op, ok := scene.Ops[i].(layout.ControlOp)
		if !ok || op.Kind != layout.ControlSlider || op.ID == "" || op.Disabled {
			continue
		}
		r, ok := scene.Rects[op.ID]
		if !ok || x < r.X-sliderGrabSlop || x >= r.X+r.W+sliderGrabSlop || y < r.Y-sliderGrabSlop || y >= r.Y+r.H+sliderGrabSlop {
			continue
		}
		// Not under an overlay or another node: the slider is what the
		// pointer's nearest point in it hits.
		cx, cy := min(max(x, r.X+0.5), r.X+r.W-0.5), min(max(y, r.Y+0.5), r.Y+r.H-0.5)
		if id, _ := scene.HitTest(cx, cy); id == op.ID {
			return op, true
		}
	}
	return layout.ControlOp{}, false
}

// sliderPress starts a drag on the slider a left press at (x, y) grabs,
// reporting it; hit is the ID the hit test found there.
func (s *surface) sliderPress(scene layout.Scene, x, y float64, hit string) (layout.ControlOp, bool) {
	op, ok := s.sliderAt(scene, x, y, hit)
	if !ok {
		s.slide = nil
		return op, false
	}
	s.slide = &sliderDrag{id: op.ID, from: op.Value, x: x, y: y}
	return op, true
}

// sliderDragged is the slider a left-button drag or release at (x, y) is
// for: the one the button went down on, whose capture lasts until the
// release. It follows the slider through a redraw; none when it is gone.
func (s *surface) sliderDragged(x, y float64) (layout.ControlOp, bool) {
	d := s.slide
	if d == nil {
		return layout.ControlOp{}, false
	}
	op, ok := s.slider(d.id)
	if !ok {
		s.slide = nil
		return layout.ControlOp{}, false
	}
	d.x, d.y = x, y
	return op, true
}

// cancelSlide ends a slider drag at Escape: the app is told to put the
// value back, and the rest of the button press is swallowed. It reports
// whether there was a drag to end.
func (s *surface) cancelSlide() bool {
	d := s.slide
	if d == nil || d.cancelled {
		return false
	}
	scene := s.fresh()
	r, ok := scene.Rects[d.id]
	if !ok {
		s.slide = nil
		return false
	}
	d.cancelled = true
	ev := s.pointerAt(d.x, d.y, d.id, r)
	ev.Button, ev.Action, ev.Clicks = flatte.MouseLeft, flatte.MouseRelease, 1
	ev.Value, ev.HasValue, ev.Cancel = d.from, true, true
	s.drag = ""
	s.pres.pressed = ""
	s.faders()
	s.presses.only(nil, s.now())
	s.invalidate()
	s.h.handle(ev)
	return true
}
