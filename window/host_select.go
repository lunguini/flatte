package window

import (
	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// selectableAt is the topmost Selectable TextOp at (x, y) points, and its
// index in the scene; none under an overlay layer above it, or over an
// Input or a control.
func (s *surface) selectableAt(x, y float64) (int, layout.TextOp, bool) {
	if x < 0 || y < 0 {
		return 0, layout.TextOp{}, false
	}
	id, _ := s.scene.HitTest(x, y)
	if _, ok := s.input(id); ok {
		return 0, layout.TextOp{}, false
	}
	if _, ok := s.control(id); ok {
		return 0, layout.TextOp{}, false
	}
	in := func(r layout.PointRect) bool { return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H }
	for i := len(s.scene.Ops) - 1; i >= 0; i-- {
		switch op := s.scene.Ops[i].(type) {
		case layout.TextOp:
			if op.Selectable && in(op.Rect) && in(op.Clip) {
				return i, op, true
			}
		case layout.LayerOp:
			if in(op.Rect) {
				return 0, layout.TextOp{}, false
			}
		}
	}
	return 0, layout.TextOp{}, false
}

// opAt is the scene's op at index i, if it is an O.
func opAt[O layout.Op](s layout.Scene, i int) (O, bool) {
	var zero O
	if i < 0 || i >= len(s.Ops) {
		return zero, false
	}
	op, ok := s.Ops[i].(O)
	return op, ok
}

// selectedText is the text selected in a label, or "".
func (s *surface) selectedText() string {
	sel := s.pres.sel
	op, ok := opAt[layout.TextOp](s.scene, sel.op)
	if !ok {
		return ""
	}
	a, b := sel.in(sel.op, op)
	return op.Text[a:b]
}

// selectText tracks a left-button press, drag, or release at (x, y) for
// label selection: a press on selectable text starts a selection there (and
// one anywhere else clears it); a drag extends it, clamped to its label.
func (s *surface) selectText(x, y float64, action flatte.MouseAction) {
	text := s.h.text
	before := s.pres.sel
	switch action {
	case flatte.MousePress:
		s.pres.sel, s.selecting = textSel{}, false
		if i, op, ok := s.selectableAt(x, y); ok && text != nil {
			at := text.textOffset(op, x, y)
			s.pres.sel = textSel{op: i, text: op.Text, from: at, to: at, ok: true}
			s.selecting = true
		}
	case flatte.MouseMotion:
		if op, ok := opAt[layout.TextOp](s.scene, s.pres.sel.op); s.selecting && ok && op.Text == s.pres.sel.text {
			s.pres.sel.to = text.textOffset(op, x, y)
		}
	case flatte.MouseRelease:
		s.selecting = false
	}
	if s.pres.sel != before {
		s.invalidate()
	}
}

// paste delivers text as a PasteEvent, as a terminal delivers a paste.
func (s *surface) paste() {
	if s.h.clip != nil {
		s.h.handle(flatte.PasteEvent{Text: s.h.clip.get()})
	}
}
