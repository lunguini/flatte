package window

import (
	"maps"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// resize records the view size; the main window tells the app its size in
// cells (secondary windows' sizes reach it as LayoutEvents).
func (s *surface) resize(width, height float64) {
	if width == s.width && height == s.height {
		return
	}
	s.width, s.height = width, height
	if s.id == "" {
		s.h.handle(flatte.ResizeEvent{Width: s.h.cols(width), Height: s.h.lines(height)})
		return
	}
	s.dirty = true
	s.invalidate()
}

// setFullScreen has View told that the window fills the screen, or no longer.
func (s *surface) setFullScreen(on bool) {
	if on == s.fullScreen {
		return
	}
	s.fullScreen, s.dirty = on, true
	s.invalidate()
}

// key delivers a key event. Up and Down (plain or with Shift) over a
// focused multi-line Input carry the caret one visual row away in the
// backend's layout, keeping the x a run of vertical moves started at.
func (s *surface) key(ev flatte.KeyEvent) {
	h := s.h
	// Escape during a slider drag puts the value back, and is not the app's.
	if ev.Key == flatte.KeyEscape && ev.Mod == 0 && s.cancelSlide() {
		return
	}
	// ⌘C copies selected label text; with none it is the app's.
	if ev == copyKey && s.copySelection() {
		return
	}
	if h.page {
		if menu, ok := menuEventForKey(h.state.Menus, ev); ok {
			h.handle(menu)
			return
		}
	}
	vertical := (ev.Key == flatte.KeyUp || ev.Key == flatte.KeyDown) && ev.Mod&^flatte.ModShift == 0
	if op, ok := s.focusedArea(); vertical && ok && h.text != nil {
		if op.ID != s.goalID || op.Caret != s.goalCaret {
			s.goal = h.text.caretX(op, op.Caret)
		}
		dir := 1
		if ev.Key == flatte.KeyUp {
			dir = -1
		}
		ev.Caret, ev.HasCaret = h.text.caretStep(op, op.Caret, dir, s.goal), true
		s.goalID, s.goalCaret = op.ID, ev.Caret
	}
	h.handle(ev)
}

func menuEventForKey(menus []flatte.Menu, key flatte.KeyEvent) (flatte.MenuEvent, bool) {
	item, ok := flatte.MenuShortcut(menus, key)
	if !ok || item.ID == "" || item.Disabled {
		return flatte.MenuEvent{}, false
	}
	return flatte.MenuEvent{ID: item.ID}, true
}

// control is the control with id in the scene; ok is false when there is
// none or it is disabled.
func (s *surface) control(id string) (layout.ControlOp, bool) {
	if id == "" {
		return layout.ControlOp{}, false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if c, ok := s.scene.Ops[i].(layout.ControlOp); ok && c.ID == id {
			return c, !c.Disabled
		}
	}
	return layout.ControlOp{}, false
}

// resizeBox is the axis of the splitter named id (ResizeNone when id is no
// splitter).
func (s *surface) resizeBox(id string) layout.Resize {
	if id == "" {
		return layout.ResizeNone
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if box, ok := s.scene.Ops[i].(layout.BoxOp); ok && box.ID == id {
			return box.Box.Resize
		}
	}
	return layout.ResizeNone
}

// interactiveBox reports a named custom item that requests native hover.
func (s *surface) interactiveBox(id string) bool {
	if id == "" {
		return false
	}
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		if box, ok := s.scene.Ops[i].(layout.BoxOp); ok && box.ID == id {
			return box.Box.Interactive
		}
	}
	return false
}

// hover tracks the pointer at (x, y) points (outside the view: x < 0):
// it records the control under it, redrawing when that changes, and
// reports the pointer shape and tooltip to show there.
func (s *surface) hover(x, y float64) (pointer, string) {
	s.pointerX, s.pointerY, s.pointerKnown = x, y, x >= 0 && y >= 0
	scene := s.fresh()
	id, tooltip, shape := "", "", pointerArrow
	inputHovered := false
	if x >= 0 && y >= 0 {
		id, _ = scene.HitTest(x, y)
		if op, ok := s.sliderAt(scene, x, y, id); ok {
			id = op.ID // the sliver a press would grab
		}
		tooltip = scene.TooltipAt(x, y)
		if input, ok := s.input(id); ok {
			inputHovered = true
			shape = pointerText
			if inputClearAt(input, x, y) {
				id, shape, tooltip = clearHoverID(id), pointerHand, "Clear text"
			}
		}
	}
	if !inputHovered {
		switch r := s.resizeBox(id); r {
		case layout.ResizeColumns:
			shape, id = pointerResizeColumns, ""
		case layout.ResizeRows:
			shape, id = pointerResizeRows, ""
		default:
			if _, ok := s.control(id); ok || s.interactiveBox(id) || s.runTarget(id) {
				shape = pointerHand
			} else {
				id = ""
			}
		}
	}
	if d := s.slide; d != nil && !d.cancelled {
		id, shape = d.id, pointerHand // a dragged slider is held wherever the pointer is
	}
	if shape == pointerArrow {
		if _, _, ok := s.selectableAt(x, y); ok {
			shape = pointerText
		}
	}
	if frame, ok := s.framePointer(); ok {
		shape = frame
	}
	tooltip, changed := s.scrollAt(x, y, tooltip)
	changed = changed || id != s.pres.hovered
	s.pres.hovered = id
	whole, _ := s.wholeAt(x, y)
	if whole.ShowWhole {
		tooltip = whole.Text
	}
	if tooltip != s.tip.text || whole.Rect != s.tip.whole.Rect {
		changed = changed || whole.ShowWhole || s.tip.shown(s.now())
		s.tip = tipState{text: tooltip, x: x, y: y, since: s.now(), whole: whole}
	}
	var left []string
	if over := s.idsAt(x, y); !maps.Equal(over, s.over) {
		left = s.reportsLeaving(over)
		s.over, changed = over, true
		s.faders()
		s.hovers.only(over, s.now())
	}
	if changed {
		s.invalidate()
	}
	for _, id := range left {
		s.h.handle(flatte.LeaveEvent{ID: id, Window: s.id})
	}
	return shape, tooltip
}

// framePointer is the shape the last frame's Pointer asks for; false for
// PointerShapeDefault, which leaves the host's own.
func (s *surface) framePointer() (pointer, bool) {
	switch s.pointer {
	case flatte.PointerShapeHand:
		return pointerHand, true
	case flatte.PointerShapeGrab:
		return pointerGrab, true
	case flatte.PointerShapeGrabbing:
		return pointerGrabbing, true
	}
	return pointerArrow, false
}

// pointerAfter is the pointer shape to show after a button event at (x, y)
// was delivered, and false to leave the shown one. A backend that sends no
// hover while a button is held (AppKit) calls it after each press, drag and
// release. A press or drag shows the frame's Pointer, which an app sets to
// show what it drags, or the arrow once the frame stops asking mid-drag;
// otherwise the shape the drag began with stays. A release hovers at
// (x, y), so the shape follows the frame again at once.
func (s *surface) pointerAfter(x, y float64, action flatte.MouseAction) (pointer, bool) {
	if action == flatte.MouseRelease {
		s.dragPointer = false
		shape, _ := s.hover(x, y)
		return shape, true
	}
	s.fresh()
	shape, ok := s.framePointer()
	switch {
	case ok:
		s.dragPointer = true
		return shape, true
	case s.dragPointer:
		s.dragPointer = false
		return pointerArrow, true
	}
	return pointerArrow, false
}

func (s *surface) refreshPointer() (pointer, string) {
	if !s.pointerKnown {
		return s.hover(-1, -1)
	}
	return s.hover(s.pointerX, s.pointerY)
}

func (s *surface) runTarget(id string) bool {
	if id == "" {
		return false
	}
	for _, op := range s.scene.Ops {
		text, ok := op.(layout.TextOp)
		if !ok {
			continue
		}
		for _, run := range text.Runs {
			if run.ID == id {
				return true
			}
		}
	}
	return false
}

// reportsLeaving is the boxes the pointer was over, and is not now, that
// report it.
func (s *surface) reportsLeaving(over map[string]bool) []string {
	var out []string
	for _, op := range s.scene.Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.ReportLeave && b.ID != "" && s.over[b.ID] && !over[b.ID] {
			out = append(out, b.ID)
		}
	}
	return out
}

// idsAt is the visible ID'd nodes under the pointer, above the topmost overlay.
func (s *surface) idsAt(x, y float64) map[string]bool {
	out := map[string]bool{}
	for _, id := range s.scene.IDsAt(x, y) {
		out[id] = true
	}
	return out
}

func (s *surface) faders() {
	if s.hovers == nil {
		s.hovers, s.presses = newFader(hoverFade), newFader(pressFade)
	}
}

func (s *surface) now() time.Time {
	if s.clock != nil {
		return s.clock()
	}
	return time.Now()
}

// drop delivers files or text dropped at (x, y) points as a DropEvent,
// located as mouse events are.
func (s *surface) drop(x, y float64, paths []string, text string) {
	h := s.h
	scene := s.fresh()
	ev := flatte.DropEvent{X: h.cols(x), Y: h.lines(y), Paths: paths, Text: text, Window: s.id}
	if id, r := scene.HitTest(x, y); id != "" {
		ev.Target, ev.TargetRect = id, r.Cells(h.metrics)
		ev.X = ev.TargetRect.X + h.cols(x-r.X)
		ev.Y = ev.TargetRect.Y + h.lines(y-r.Y)
	}
	h.handle(ev)
}

// presentation is what to draw over the scene, with the hover and press
// levels of now.
func (s *surface) presentation() presentation {
	p := s.pres
	s.faders()
	p.now = s.now()
	var moved bool
	p.hovers, p.moving = s.hovers.levels(p.now)
	p.presses, moved = s.presses.levels(p.now)
	p.moving = p.moving || moved
	if t := s.tip; t.text != "" && !t.off {
		if t.whole.ShowWhole {
			// The text may have moved or gone from under a resting pointer.
			if now, ok := s.wholeAt(s.pointerX, s.pointerY); ok && now.Text == t.whole.Text && now.Rect == t.whole.Rect {
				p.tip, p.tipX, p.tipY, p.tipWhole = t.text, t.x, t.y, now
			}
		} else if wait := tipDelay - p.now.Sub(t.since); wait > 0 {
			p.tipWait = wait
		} else {
			p.tip, p.tipX, p.tipY = t.text, t.x, t.y
		}
	}
	return p
}
