package window

import (
	"math"
	"unicode/utf16"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// input draws a text field: a filled rounded rect — the Tint wash
// with no outline (filled controls), or the Field color outlined in the
// control border — that turns the Field color in a focus ring when
// focused (none for a Bare one), with its text laid out by field — rows,
// scroll, selection, input-method text — and the caret when focused.
func (p *painter) input(op layout.InputOp) {
	r := op.Rect
	if !op.Bare {
		p.clipped(op.Clip, func() {
			outer := op.Field
			if outer.W == 0 && outer.H == 0 {
				outer = r
			}
			field := cgRect(outer.X+0.5, outer.Y+0.5, max(outer.W-1, 0), max(outer.H-1, 0))
			if !op.Multiline {
				field = controlBezel(outer)
			}
			lk := p.th.lk
			rad := min(lk.radius, field.Size.Height/2)
			hot := op.ID != "" && (p.hovered == op.ID || p.hovered == clearHoverID(op.ID))
			fill, outline, width := lk.fieldLook(op.Focused, hot, p.th.text)
			if op.Focused {
				p.fill(fill)
				p.roundedPath(field, rad, func() { cgContextFillPath(p.ctx) })
			} else { // a lifted control at rest
				p.lifted(fill, func(f func()) { p.roundedPath(field, rad, f) })
			}
			if op.Focused && lk.filled {
				p.halo(field, rad)
			}
			if width > 0 {
				p.stroke(outline)
				cgContextSetLineWidth(p.ctx, width)
				stroke := func() { p.roundedPath(field, rad, func() { cgContextStrokePath(p.ctx) }) }
				if op.Focused && !lk.filled { // an outlined field's focus ring glows (a filled one's halo does)
					p.glowing(stroke)
				} else {
					stroke()
				}
			}
		})
	}
	p.clipped(intersect(inputTextRect(op), op.Clip), func() { p.inputText(op) })
	if clear, ok := inputClearRect(op); ok {
		p.clipped(op.Clip, func() { p.inputClear(op, clear) })
	}
}

// halo is a focused field's soft ring: the focus color, faint, spread
// round the field outside its edge stroke.
func (p *painter) halo(r CGRect, rad float64) {
	c := p.th.lk.focus
	c.A *= haloAlpha
	p.stroke(c)
	cgContextSetLineWidth(p.ctx, haloWidth)
	o := haloWidth / 2
	p.glowing(func() {
		p.roundedPath(cgRect(r.Origin.X-o, r.Origin.Y-o, r.Size.Width+2*o, r.Size.Height+2*o), rad+o, func() { cgContextStrokePath(p.ctx) })
	})
}

func (p *painter) inputClear(op layout.InputOp, r layout.PointRect) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(7.0, r.H/2-1)
	hot := p.hovered == clearHoverID(op.ID)
	if hot {
		color := p.th.text
		color.A *= 0.12
		p.fill(color)
		cgContextAddEllipseInRect(p.ctx, cgRect(cx-radius, cy-radius, 2*radius, 2*radius))
		cgContextFillPath(p.ctx)
	}
	color := p.th.subtle
	if hot {
		color = p.th.text
	}
	p.stroke(color)
	cgContextSetLineWidth(p.ctx, 1.4)
	arm := min(3.5, radius-2)
	cgContextMoveToPoint(p.ctx, cx-arm, cy-arm)
	cgContextAddLineToPoint(p.ctx, cx+arm, cy+arm)
	cgContextMoveToPoint(p.ctx, cx-arm, cy+arm)
	cgContextAddLineToPoint(p.ctx, cx+arm, cy-arm)
	cgContextStrokePath(p.ctx)
}

func (p *painter) inputText(op layout.InputOp) {
	r := inputTextRect(op)

	fl := p.th.layoutField(op, p.marked)
	if fl.text == "" {
		p.line(op.Placeholder, fl.f, fl.x0, fl.y0, fl.pitch, p.th.subtle, nil, false, false)
		if op.Focused {
			p.caretAt(fl.x0, fl.y0, fl.pitch, fl.f)
		}
		return
	}
	selStart, selEnd := fl.shift(min(op.SelStart, op.SelEnd)), fl.shift(max(op.SelStart, op.SelEnd))
	space := fl.f.width(" ")
	cr := caretRow(fl.rows, fl.at)
	for i := fl.first; i < len(fl.rows) && float64(i-fl.first)*fl.pitch < r.H; i++ {
		row, y := fl.rows[i], fl.y0+float64(i-fl.first)*fl.pitch
		s := fl.text[row.start:row.end]
		l := shape(s, fl.f)
		x := func(b int) float64 { return fl.x0 - fl.scroll + l.offset(s, b-row.start) }
		if a, b := max(selStart, row.start), min(selEnd, row.end); a < b || (row.lineEnd && selStart <= row.end && selEnd > row.end) {
			w := x(b) - x(a)
			if row.lineEnd && selEnd > row.end {
				w += space // the selected line break
			}
			p.fill(p.th.selection)
			cgContextFillRect(p.ctx, cgRect(x(a), y, w, fl.pitch))
		}
		p.line(s, fl.f, fl.x0-fl.scroll, y, fl.pitch, p.roleColor(op.Style), nil, op.Style.Underline, op.Style.Strikethrough)
		if a, b := max(fl.caret, row.start), min(fl.at, row.end); fl.mark > 0 && a < b {
			p.fill(p.th.marked)
			cgContextFillRect(p.ctx, cgRect(x(a), y+(fl.pitch+fl.f.lineHeight())/2-1.5, x(b)-x(a), 1.5))
		}
		if op.Focused && i == cr {
			p.caretAt(x(fl.at), y, fl.pitch, fl.f)
		}
		l.release()
	}
}

// fieldText is a field's text as the window lays it out — the one layout
// painting and caret hit-testing share. Rows are visual rows of text (one
// for a single-line field); rows from first show from (x0, y0), pitch
// apart, shifted left by scroll.
type fieldText struct {
	f           font
	pitch       float64
	text        string // the value, with any input-method text at the caret
	rows        []areaRow
	first       int
	scroll      float64
	x0, y0      float64
	caret, mark int // the caret in the value; the input-method text's length
	at          int // the caret in text: after the input-method text
	single      bool
}

// shift maps a byte offset into the value to one into text.
func (fl fieldText) shift(i int) int {
	if i > fl.caret {
		return i + fl.mark
	}
	return i
}

// x is the x of byte b of text in row i, from the row's start.
func (fl fieldText) x(i, b int) float64 {
	row := fl.rows[i]
	s := fl.text[row.start:row.end]
	l := shape(s, fl.f)
	defer l.release()
	return l.offset(s, b-row.start)
}

// index is the byte offset into text of the caret position in row i
// nearest x (from the row's start).
func (fl fieldText) index(i int, x float64) int {
	row := fl.rows[i]
	s := fl.text[row.start:row.end]
	l := shape(s, fl.f)
	defer l.release()
	return row.start + byteOfUTF16(s, ctLineGetStringIndexForPosition(l.ref, CGPoint{X: x}))
}

// byteOfUTF16 is the byte offset in s of UTF-16 index u, clamped into s.
func byteOfUTF16(s string, u int) int {
	n := 0
	for i, r := range s {
		if n >= u {
			return i
		}
		n += utf16.RuneLen(r)
	}
	return len(s)
}

// layoutField lays out op's text in th's type, with marked input-method
// text at a focused field's caret.
func (th theme) layoutField(op layout.InputOp, marked string) fieldText {
	r := inputTextRect(op)
	inset := fieldInset
	if op.Field.W > 0 || op.Field.H > 0 {
		inset = 0
	}
	fl := fieldText{f: th.styleFont(op.Style), x0: r.X + inset, y0: r.Y, single: !op.Multiline}
	avail := max(r.W-2*inset, 1)
	caret := min(max(op.Caret, 0), len(op.Value))
	for caret > 0 && caret < len(op.Value) && !runeStart(op.Value, caret) {
		caret--
	}
	fl.text, fl.caret, fl.at = op.Value, caret, caret
	if op.Focused && marked != "" {
		fl.text, fl.mark = op.Value[:caret]+marked+op.Value[caret:], len(marked)
		fl.at = caret + fl.mark
	}
	if fl.single {
		fl.pitch = r.H
		fl.rows = []areaRow{{start: 0, end: len(fl.text), lineEnd: true}}
	} else {
		fl.pitch = fl.f.pitch()
		fl.rows = areaRows(fl.text, avail, op.Wrap, fl.f.width)
		fl.first = firstRow(op.OffsetY, caretRow(fl.rows, fl.at), int(r.H/fl.pitch), len(fl.rows))
	}
	// Unwrapped text scrolls sideways to keep a focused caret visible.
	if op.Focused && (fl.single || !op.Wrap) {
		if x := fl.x(caretRow(fl.rows, fl.at), fl.at); x > avail-2 {
			fl.scroll = x - avail + 2
		}
	}
	return fl
}

// windowText is the window's textLayout: carets in fields as the painter
// lays them out, in the window's current theme.
type windowText struct{ th func() theme }

func (w windowText) caretAt(op layout.InputOp, x, y float64) int {
	fl := w.th().layoutField(op, "")
	i := 0
	if !fl.single {
		i = min(max(fl.first+int(math.Floor((y-fl.y0)/fl.pitch)), 0), len(fl.rows)-1)
	}
	return fl.index(i, x-fl.x0+fl.scroll)
}

func (w windowText) textOffset(op layout.TextOp, x, y float64) int {
	rt := w.th().opText(op)
	lines := rt.layout(op)
	for i, ln := range lines {
		if y < ln.y+ln.pitch || i == len(lines)-1 {
			return rt.nearest(ln.span, x-ln.x)
		}
	}
	return 0
}

func (w windowText) caretX(op layout.InputOp, caret int) float64 {
	fl := w.th().layoutField(op, "")
	return fl.x(caretRow(fl.rows, caret), caret)
}

func (w windowText) caretStep(op layout.InputOp, caret, dir int, x float64) int {
	fl := w.th().layoutField(op, "")
	from := caretRow(fl.rows, caret)
	to := min(max(from+dir, 0), len(fl.rows)-1)
	if to == from {
		return caret
	}
	return fl.index(to, x)
}

// caretAt draws the caret at x in the row of height h at y, as tall as f's
// text and centered like it.
func (p *painter) caretAt(x, y, h float64, f font) {
	p.caret = cgRect(x, y+(h-f.lineHeight())/2, 1.5, f.lineHeight())
	p.caretOK, p.caretClip, p.caretAlpha, p.caretCell = true, p.clip, 1, false
}

// blockCaretAlpha is a block caret's opacity: its character shows through.
const blockCaretAlpha = 0.45

// cellCaretRect is the caret of the w×h cell at (x, y) in a grid set in f,
// shaped as p.cellCaret says, and its opacity.
func (p *painter) cellCaretRect(x, y, w, h float64, f font) (CGRect, float64) {
	shape := flatte.CursorShapeDefault
	if p.cellCaret != nil {
		shape = p.cellCaret.Shape
	}
	switch shape {
	case flatte.CursorShapeBlock:
		return cgRect(x, y, w, h), blockCaretAlpha
	case flatte.CursorShapeUnderline:
		return cgRect(x, y+h-2, w, 2), 1
	}
	return cgRect(x, y+(h-f.lineHeight())/2, 1.5, f.lineHeight()), 1
}

// caretFill is the caret color at opacity a; a cell grid's caret takes
// cellCaret's color when it has one.
func (p *painter) caretFill(a float64, cell bool) rgba {
	c := p.th.caret
	if cell && p.cellCaret != nil && p.cellCaret.Color != nil {
		c = rgbaOf(p.cellCaret.Color)
	}
	c.A *= a
	return c
}

// paintCaret draws the caret placed while drawing, clipped to its field. It
// is separate so a window can blink it.
func (p *painter) paintCaret() {
	// An opaque caret (a bar, an underline) glows; a block's glow would
	// tint the character it shows through.
	fill := func(r CGRect, a float64, cell bool) {
		p.fill(p.caretFill(a, cell))
		if a < 1 {
			cgContextFillRect(p.ctx, r)
			return
		}
		p.glowing(func() { cgContextFillRect(p.ctx, r) })
	}
	if p.caretOK {
		p.clipped(p.caretClip, func() { fill(p.caret, p.caretAlpha, p.caretCell) })
	}
	for i, r := range p.extra {
		p.clipped(p.extraClip[i], func() { fill(r, p.extraAlpha, true) })
	}
}
