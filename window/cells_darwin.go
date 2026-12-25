package window

import (
	"math"
	"strings"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/lunguini/flatte/flatui/layout"
)

// cells draws terminal content as a monospace grid: runs of same-styled
// cells as one shaped line each, wide cells on their own so the grid stays
// aligned whatever the font's advance for them. A line the grid scales
// (CellsOp.Scale) is set in the font at that size, as tall and as wide as
// its scale; a line left without room below a taller one is not drawn.
func (p *painter) cells(op layout.CellsOp) {
	defer p.cellsCaret(op)
	g := p.gridOf(op.Face)
	buf := uv.NewScreenBuffer(op.Cols, op.Lines)
	uv.NewStyledString(op.Content).Draw(buf, buf.Bounds())
	for y := range op.Lines {
		top, h := op.Row(y, g.cell)
		if top >= op.Rect.Y+op.Rect.H {
			break
		}
		// A line's glyphs reach past it by less than its height.
		if !p.visible(layout.PointRect{X: op.Rect.X, Y: top - h, W: op.Rect.W, H: 3 * h}) {
			continue
		}
		split := op.Cols // a run never crosses into the scaled columns
		switch {
		case op.Prose(y):
			split = op.ScaleFrom()
		case op.ScaleAt(y) != 1:
			split = scaleStart(op, y, g.cell)
		}
		x := 0
		for x < op.Cols {
			c := buf.CellAt(x, y)
			if c == nil || c.Width == 0 {
				x++
				continue
			}
			at, s := op.Cell(x, y, g.cell)
			row := p.scaledGrid(g, s)
			cw := float64(max(c.Width, 1)) * at.W
			if sh, ok := gridGlyph(c, at.X, at.Y, cw, at.H); ok {
				p.cellShape(sh, c.Style, at.X, at.Y, cw, at.H)
				x += max(c.Width, 1)
				continue
			}
			start, style := x, c.Style
			prose := op.InProse(x, y)
			var run strings.Builder
			for x < op.Cols {
				cc := buf.CellAt(x, y)
				if cc == nil || !cc.Style.Equal(&style) || (cc.Width > 1 && x > start) || x == split && x > start || op.InProse(x, y) != prose {
					break
				}
				if _, ok := gridGlyph(cc, 0, 0, 1, 1); ok {
					break
				}
				if cc.Width == 0 {
					x++
					continue
				}
				run.WriteString(cellText(cc))
				x += max(cc.Width, 1)
				if cc.Width > 1 {
					break
				}
			}
			if op.Prose(y) && start >= op.ScaleFrom() {
				p.proseRun(op, run.String(), style, start, x, y, g, !prose)
				continue
			}
			p.cellRun(run.String(), style, at.X, at.Y, float64(x-start)*at.W, row)
		}
	}
}

// scaledGrid is g's line at zoom s: its font at s times the size (a face
// without one of its own: the code size), and its cell grown to match.
func (p *painter) scaledGrid(g grid, s float64) grid {
	if s == 1 {
		return g
	}
	size := g.font.size
	if size <= 0 {
		size = p.th.monoSize
	}
	return grid{
		cell: layout.CellSize{Column: g.cell.Column * s, Line: g.cell.Line * s},
		font: fontKey{role: g.font.role, bold: g.font.bold, italic: g.font.italic, mono: g.font.mono, size: size * s, leading: g.font.leading, family: g.font.family},
	}
}

// grid is a cell grid's face in drawing terms: its cell and its regular
// font.
type grid struct {
	cell layout.CellSize
	font fontKey
}

func (p *painter) gridOf(f layout.Face) grid {
	return grid{cell: p.m.Cell(f), font: p.th.faceFont(f)}
}

func cellText(c *uv.Cell) string {
	if c.Content == "" {
		return " "
	}
	return c.Content
}

// cellColors resolves a cell style's colors over the theme.
func (p *painter) cellColors(st uv.Style) (fg, bg rgba, hasBg bool) {
	fg = p.th.text
	if st.Fg != nil {
		fg = rgbaOf(ansiColor(&p.th.ansi, st.Fg))
	}
	if st.Bg != nil {
		bg, hasBg = rgbaOf(ansiColor(&p.th.ansi, st.Bg)), true
	}
	if st.Attrs&uv.AttrReverse != 0 {
		if !hasBg {
			bg = p.th.bg
		}
		fg, bg, hasBg = bg, fg, true
	}
	if st.Attrs&uv.AttrFaint != 0 {
		fg.A *= 0.6
	}
	return fg, bg, hasBg
}

// cellFill fills a cell-grid rect with its edges snapped to device pixels.
// Columns are fractional, so unsnapped fills would leave each shared edge
// pixel half-covered twice: a visible seam between neighboring cells.
func (p *painter) cellFill(c rgba, x, y, w, h float64) {
	x0, y0, x1, y1 := p.snap(x), p.snap(y), p.snap(x+w), p.snap(y+h)
	p.fill(c)
	cgContextFillRect(p.ctx, cgRect(x0, y0, x1-x0, y1-y0))
}

// snap rounds v (points) to the nearest device pixel.
func (p *painter) snap(v float64) float64 {
	s := p.scale
	if !(s > 0) {
		s = 1
	}
	return math.Round(v*s) / s
}

func (p *painter) cellRun(text string, st uv.Style, x, y, w float64, g grid) {
	k := g.font
	k.bold, k.italic = st.Attrs&uv.AttrBold != 0, st.Attrs&uv.AttrItalic != 0
	f := p.th.font(k)
	p.cellRunIn(text, st, x, y, w, g.cell.Line, f, y+(g.cell.Line-f.lineHeight())/2+f.ascent)
}

// cellRunIn draws a run of cells w wide in the row of height h at y, its
// text set in f on baseline base.
func (p *painter) cellRunIn(text string, st uv.Style, x, y, w, h float64, f font, base float64) {
	fg, bg, hasBg := p.cellColors(st)
	if hasBg {
		p.cellFill(bg, x, y, w, h)
	}
	if st.Attrs&uv.AttrConceal != 0 {
		return
	}
	if strings.TrimSpace(text) != "" {
		p.lineOn(text, f, x, base, y, h, fg, nil, false, st.Attrs&uv.AttrStrikethrough != 0)
	}
	if st.Underline != uv.UnderlineNone {
		// Spaces carry their underline too (a misspelt phrase, a link).
		under := fg
		if st.UnderlineColor != nil {
			under = rgbaOf(ansiColor(&p.th.ansi, st.UnderlineColor))
		}
		th := max(ctFontGetUnderlineThickness(f.ref), 1)
		p.shape(underlineShape(st.Underline, x, w, base-ctFontGetUnderlinePosition(f.ref), th, y+h), under)
	}
}

// proseRun draws cells [from, to) of prose line y (layout.Text.Prose) at
// the points op places them, in the UI font (code: the code font) at the
// line's size, on the baseline of the grid's own font, so code and prose
// in one line share it.
func (p *painter) proseRun(op layout.CellsOp, text string, st uv.Style, from, to, y int, g grid, code bool) {
	at, s := op.Cell(from, y, g.cell)
	end, _ := op.Cell(to, y, g.cell)
	f := p.th.proseFont(st.Attrs&uv.AttrBold != 0, st.Attrs&uv.AttrItalic != 0, code, s)
	grid := p.th.font(p.scaledGrid(g, s).font)
	base := at.Y + (at.H-grid.lineHeight())/2 + grid.ascent
	p.cellRunIn(text, st, at.X, at.Y, end.X-at.X, at.H, f, base)
}

// gridGlyph is the shape of a grid cell drawn as one (see cellGlyph).
func gridGlyph(c *uv.Cell, x, y, w, h float64) (cellShape, bool) {
	r, size := utf8.DecodeRuneInString(c.Content)
	if size == 0 || size != len(c.Content) {
		return cellShape{}, false
	}
	return cellGlyph(r, x, y, w, h)
}

// cellShape draws a line-drawing or block cell in its colors.
func (p *painter) cellShape(g cellShape, st uv.Style, x, y, w, h float64) {
	fg, bg, hasBg := p.cellColors(st)
	if hasBg {
		p.cellFill(bg, x, y, w, h)
	}
	if st.Attrs&uv.AttrConceal != 0 {
		return
	}
	p.shape(g, fg)
}

// cellsCaret places a cell grid's text caret (CellsOp.Caret) as the
// window's caret: a bar at the cell's left edge, as tall as the grid's
// font, clipped to the grid and blinking like an Input's.
func (p *painter) cellsCaret(op layout.CellsOp) {
	c := op.Caret
	if c == nil || c.X < 0 || c.Y < 0 || c.X >= op.Cols || c.Y >= op.Lines {
		return
	}
	p.clip = intersect(op.Rect, op.Clip)
	g := p.gridOf(op.Face)
	at, s := op.Cell(c.X, c.Y, g.cell)
	g = p.scaledGrid(g, s)
	p.caret, p.caretAlpha = p.cellCaretRect(at.X, at.Y, at.W, at.H, p.th.font(g.font))
	p.caretOK, p.caretClip, p.caretCell = true, p.clip, true
}
