package window

import (
	"math"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// fresh returns the scene as the app now stands, rendering again when the
// app changed since the last one.
func (s *surface) fresh() layout.Scene {
	s.flushWheel()
	if s.dirty {
		s.render()
	}
	return s.scene
}

// focusedArea is the topmost focused multi-line Input of a fresh scene.
func (s *surface) focusedArea() (layout.InputOp, bool) {
	ops := s.fresh().Ops
	for i := len(ops) - 1; i >= 0; i-- {
		if in, ok := ops[i].(layout.InputOp); ok && in.Focused && in.Multiline {
			return in, true
		}
	}
	return layout.InputOp{}, false
}

// input is the topmost Input with id in the scene.
func (s *surface) input(id string) (layout.InputOp, bool) {
	if id == "" {
		return layout.InputOp{}, false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if in, ok := s.scene.Ops[i].(layout.InputOp); ok && in.ID == id {
			return in, true
		}
	}
	return layout.InputOp{}, false
}

// inputClearRect is the affordance area inside a nonempty single-line field.
// Its reserved text area is shared by painting and native caret layout.
func inputClearRect(op layout.InputOp) (layout.PointRect, bool) {
	r := op.Rect
	if !op.Clearable || op.Multiline || op.Value == "" || r.W < 24 || r.H < 12 {
		return layout.PointRect{}, false
	}
	return layout.PointRect{X: r.X + r.W - 20, Y: r.Y, W: 20, H: r.H}, true
}
func inputClearAt(op layout.InputOp, x, y float64) bool {
	r, ok := inputClearRect(op)
	return ok && x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H && x >= op.Clip.X && x < op.Clip.X+op.Clip.W && y >= op.Clip.Y && y < op.Clip.Y+op.Clip.H
}
func inputTextRect(op layout.InputOp) layout.PointRect {
	r := op.Rect
	if clear, ok := inputClearRect(op); ok {
		r.W = max(clear.X-r.X-2, 0)
	}
	return r
}
func clearHoverID(id string) string { return id + "\x00clear" }

// mouse delivers a pointer event at (x, y) points (see pointerAt).
//
// Over an ID'd Input the event carries the caret nearest the pointer; a
// left-button drag that began on one keeps targeting it, with carets
// clamped to it, until the button is released.
func (s *surface) mouse(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod) {
	s.mouseClicks(x, y, button, action, mod, 1)
}

func (s *surface) modifiers(mod flatte.Mod) {
	if s.mods == mod {
		return
	}
	s.mods = mod
	s.h.handle(flatte.ModifiersEvent{Mod: mod, Window: s.id})
}

func (s *surface) mouseClicks(x, y float64, button flatte.MouseButton, action flatte.MouseAction, mod flatte.Mod, clicks int) {
	h := s.h
	s.mods = mod
	scene := s.fresh()
	id, r := scene.HitTest(x, y)
	dragging := s.drag != "" && button == flatte.MouseLeft && action != flatte.MousePress
	if dragging {
		id, r = s.drag, scene.Rects[s.drag]
	}
	// A drag that began on a slider stays on it, wherever the pointer goes,
	// carrying the value under it; a press the slider's sliver grabs is the
	// slider's.
	var slider layout.ControlOp
	sliding, swallow := false, false
	if button == flatte.MouseLeft && !mod.Contains(flatte.ModCtrl) {
		if action == flatte.MousePress {
			slider, sliding = s.sliderPress(scene, x, y, id)
		} else {
			slider, sliding = s.sliderDragged(x, y)
		}
		if sliding {
			id, r = slider.ID, scene.Rects[slider.ID]
			swallow = s.slide.cancelled
		}
	}
	ev := s.pointerAt(x, y, id, r)
	ev.Button, ev.Action, ev.Mod, ev.Clicks = button, action, mod, max(clicks, 1)
	if sliding {
		ev.Value, ev.HasValue = sliderValueAt(slider, x), true
	}
	if action == flatte.MousePress && s.tip.text != "" && !s.tip.off {
		// A press hides the tooltip until the pointer moves to another.
		if s.tip.shown(s.now()) {
			s.invalidate()
		}
		s.tip.off = true
	}
	// A right press (or a Control-click, as on macOS) with a context menu
	// shows it instead of being delivered; the choice arrives as a
	// MenuEvent.
	secondary := button == flatte.MouseRight || button == flatte.MouseLeft && mod.Contains(flatte.ModCtrl)
	if secondary && action == flatte.MousePress && h.menus != nil {
		items := h.session.ContextMenuAt(id, ev)
		if len(items) > 0 {
			if chosen := h.menus.popUp(s.id, items, x, y); chosen != "" {
				h.handle(flatte.MenuEvent{ID: chosen, Target: id, Press: ev})
			}
			return
		}
	}
	if op, ok := s.input(id); ok && h.text != nil {
		if !dragging && inputClearAt(op, x, y) && button == flatte.MouseLeft && action == flatte.MousePress {
			ev.Clear = true
			s.drag = ""
		} else {
			ev.Caret, ev.HasCaret = h.text.caretAt(op, x, y), true
			if button == flatte.MouseLeft && action == flatte.MousePress {
				s.drag = id
			}
		}
	}
	if button == flatte.MouseLeft && action == flatte.MouseRelease {
		s.drag, s.slide = "", nil
	}
	// A control shows pressed while the left button is down on it.
	if button == flatte.MouseLeft {
		s.selectText(x, y, action)
		pressed := s.pres.pressed
		switch action {
		case flatte.MousePress:
			if _, ok := s.control(id); ok {
				pressed = id
			}
		case flatte.MouseRelease:
			pressed = ""
		}
		if pressed != s.pres.pressed {
			s.pres.pressed = pressed
			s.invalidate()
		}
		// What is under the press shows pressed, fading in and out.
		s.faders()
		switch action {
		case flatte.MousePress:
			s.presses.only(s.idsAt(x, y), s.now())
			s.invalidate()
		case flatte.MouseRelease:
			s.presses.only(nil, s.now())
			s.invalidate()
		}
	}
	if !swallow { // what is left of a cancelled drag is nobody's
		h.handle(ev)
	}
}

func (s *surface) hit(x, y float64) string {
	id, _ := s.fresh().HitTest(x, y)
	return id
}

// bare reports whether (x, y) is on nothing of the app's: no ID'd node, or
// only one that fills the whole frame, as a frame's root does when the app
// gives it an ID to read its size. Such a node is the backdrop, not a
// control, so a title strip over it still drags the window.
func (s *surface) bare(x, y float64) bool {
	id, r := s.fresh().HitTest(x, y)
	return id == "" || r.W >= s.width-0.5 && r.H >= s.height-0.5
}

// press delivers a left press and release targeting id at its middle,
// without a hit test: a node inside it there (a list's row, a group's
// option) does not take the press.
func (s *surface) press(id string) bool {
	if id == "" {
		return false
	}
	r, ok := s.fresh().Rects[id]
	if !ok {
		return false
	}
	x, y := r.X+r.W/2, r.Y+r.H/2
	for _, action := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
		ev := s.pointerAt(x, y, id, r)
		ev.Button, ev.Action, ev.Clicks = flatte.MouseLeft, action, 1
		s.h.handle(ev)
	}
	return true
}

// wheel delivers notches wheel presses at (x, y), all hit-tested against
// one scene: a fast scroll brings many notches at once, and laying the
// frame out again between them made scrolling stutter.
// A trackpad sends scroll events faster than a frame can be rendered, so
// the turns are gathered and delivered once per frame: handling (and
// redrawing) each one on arrival backs the events up, which caps the
// scrolling speed and keeps it going after the gesture ends.
func (s *surface) wheel(x, y float64, button flatte.MouseButton, notches int, mod flatte.Mod) {
	if notches <= 0 {
		return
	}
	s.gatherWheel(x, y, button, mod, false).n += notches
}

func (s *surface) scrollPoints(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod) {
	line := s.h.metrics.Line
	if line <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) || delta == 0 {
		return
	}
	s.scrollUnits(x, y, delta, line, flatte.MouseWheelUp, flatte.MouseWheelDown, acc, mod)
}

// scrollAcross is scrollPoints sideways: delta is positive toward the start
// of the lines, and a column is the unit.
func (s *surface) scrollAcross(x, y, delta float64, acc *wheelAccumulator, mod flatte.Mod) {
	col := s.h.metrics.Column
	if col <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) || delta == 0 {
		return
	}
	s.scrollUnits(x, y, delta, col, flatte.MouseWheelLeft, flatte.MouseWheelRight, acc, mod)
}

func (s *surface) scrollUnits(x, y, delta, line float64, less, more flatte.MouseButton, acc *wheelAccumulator, mod flatte.Mod) {
	if s.h.session.PreciseScrolling() {
		lines := -delta / line
		button := more
		if lines < 0 {
			button = less
		}
		s.gatherWheel(x, y, button, mod, true).lines += lines
		return
	}
	n := acc.notches(delta, line)
	button := less
	if n < 0 {
		button, n = more, -n
	}
	s.wheel(x, y, button, n, mod)
}

// gatherWheel is the scrolling pending for the next frame, for an event at
// (x, y) of button: what was gathered for another button, target or kind
// is delivered first.
func (s *surface) gatherWheel(x, y float64, button flatte.MouseButton, mod flatte.Mod, precise bool) *pendingWheel {
	var scene layout.Scene
	if s.scroll != nil {
		scene = s.scene // targets do not move under a gathered scroll
	} else {
		scene = s.fresh()
	}
	id, r := scene.HitTest(x, y)
	ev := s.pointerAt(x, y, id, r)
	ev.Button, ev.Action, ev.Mod = button, flatte.MousePress, mod
	if op, ok := s.input(id); ok && s.h.text != nil {
		ev.Caret, ev.HasCaret = s.h.text.caretAt(op, x, y), true
	}
	if p := s.scroll; p != nil && (p.ev.Button != ev.Button || p.ev.Mod != ev.Mod || p.ev.Target != ev.Target || p.precise != precise) {
		s.flushWheel()
	}
	if s.scroll == nil {
		s.scroll = &pendingWheel{precise: precise}
	}
	s.scroll.ev = ev
	s.invalidate()
	return s.scroll
}

// pendingWheel is the scrolling gathered for the next frame: n turns of
// ev's button, at its latest position.
type pendingWheel struct {
	ev flatte.MouseEvent
	n  int
	// precise: lines of fractional scrolling, delivered as one event.
	precise bool
	lines   float64
}

// flushWheel delivers the gathered scrolling: one event per turn, as a
// wheel reports them, and one redraw for all of them.
func (s *surface) flushWheel() {
	p := s.scroll
	if p == nil {
		return
	}
	s.scroll = nil
	h := s.h
	var events []flatte.Event
	if p.precise {
		ev := p.ev
		ev.Scroll = p.lines
		events = []flatte.Event{ev}
	} else {
		ev := p.ev
		ev.Scroll = ev.ScrollLines() // ±1, the notch
		events = make([]flatte.Event, p.n)
		for i := range events {
			events[i] = ev
		}
	}
	step := h.session.Step(flatte.StepInput{Events: events})
	h.after(step)
}

// pointerAt is a pointer event at (x, y) points over target id with rect r
// ("": none). The cell coordinates are chosen so that X-TargetRect.X and
// Y-TargetRect.Y are the exact column and line inside the target, even
// though the target is not aligned to the cell grid.
func (s *surface) pointerAt(x, y float64, id string, r layout.PointRect) flatte.MouseEvent {
	h := s.h
	ev := flatte.MouseEvent{X: h.cols(x), Y: h.lines(y), Window: s.id}
	col, line := h.metrics.Column, h.metrics.Line
	if col > 0 && line > 0 {
		ev.PreciseX, ev.PreciseY, ev.HasPrecise = x/col, y/line, true
	}
	if id != "" {
		ev.Target, ev.TargetRect = id, r.Cells(h.metrics)
		ev.X = ev.TargetRect.X + h.cols(x-r.X)
		ev.Y = ev.TargetRect.Y + h.lines(y-r.Y)
		if ev.HasPrecise {
			// In the target's cells, as X and Y are.
			ev.PreciseX = float64(ev.TargetRect.X) + (x-r.X)/col
			ev.PreciseY = float64(ev.TargetRect.Y) + (y-r.Y)/line
		}
	}
	return ev
}

// wheelAccumulator turns precise scroll deltas (trackpads, in points) into
// whole wheel notches of one line each, keeping the remainder.
type wheelAccumulator struct{ rest float64 }

// notches adds delta points (positive scrolls content down, i.e. wheel up)
// and returns how many whole lines to report, signed.
func (w *wheelAccumulator) notches(delta, line float64) int {
	if line <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
		return 0
	}
	w.rest += delta / line
	n := math.Trunc(w.rest)
	w.rest -= n
	return int(n)
}
