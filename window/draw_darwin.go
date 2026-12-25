package window

import (
	"image/color"
	"math"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// painter draws a scene into a CoreGraphics context whose user space is
// top-left origin points (a flipped view, or a flipped bitmap).
type painter struct {
	ctx uintptr
	m   layout.Metrics
	th  theme
	// animated is where an animation was drawn (an animated icon, a
	// scrolling label): the view draws there again soon.
	animated []layout.PointRect
	// glass, above 0, is the window's translucency level (Frame.
	// TranslucencyLevel): the background is laid over the blur behind at
	// glassOpacity.
	glass float64
	// scale is device pixels per point, for snapping the cell grid.
	scale float64
	// marked is the input method's uncommitted text, shown at the focused
	// input's caret.
	marked string
	// caret is where the focused input's caret goes (for the input
	// method's candidate window, and paintCaret); ok reports whether there
	// is one; caretClip is the field it must stay inside.
	caret     CGRect
	caretOK   bool
	caretClip layout.PointRect
	// extra are further carets (layout.CaretOp) and extraClip their clips;
	// they blink with the caret.
	extra     []CGRect
	extraClip []layout.PointRect
	// cellCaret shapes and colors the carets of cell grids (a Text's,
	// Frame.CursorStyle; nil: bars); caretAlpha is the primary caret's
	// opacity and extraAlpha the further carets' (a block's is partial, so
	// its character shows).
	cellCaret              *flatte.CursorStyle
	caretAlpha, extraAlpha float64
	caretCell              bool // the primary caret is a cell grid's
	// clip is the clip of the op being drawn.
	clip layout.PointRect
	// presentation is what the host draws itself: hovered and pressed
	// controls, selected label text.
	presentation
	// layer is the rect of the overlay layer just started: its box, the
	// next op, is a raised surface.
	layer   layout.PointRect
	inLayer bool
	// covers are the opaque overlay layers painted so far: a caret placed
	// before one, painted after the frame, is clipped out from under it.
	covers []layout.PointRect
	// dirty is the part of the frame being repainted (nil: all of it); ops
	// outside it are not drawn.
	dirty []layout.PointRect
}

// visible reports whether r reaches the part of the frame being repainted.
func (p *painter) visible(r layout.PointRect) bool {
	if p.dirty == nil {
		return true
	}
	for _, d := range p.dirty {
		if in := intersect(d, r); in.W > 0 && in.H > 0 {
			return true
		}
	}
	return false
}

func (p *painter) fill(c rgba)   { cgContextSetRGBFillColor(p.ctx, c.R, c.G, c.B, c.A) }
func (p *painter) stroke(c rgba) { cgContextSetRGBStrokeColor(p.ctx, c.R, c.G, c.B, c.A) }

func rectOf(r layout.PointRect) CGRect { return cgRect(r.X, r.Y, r.W, r.H) }

// clipped runs f with drawing clipped to r.
func (p *painter) clipped(r layout.PointRect, f func()) {
	cgContextSaveGState(p.ctx)
	cgContextClipToRect(p.ctx, rectOf(r))
	f()
	cgContextRestoreGState(p.ctx)
}

func (p *painter) draw(s layout.Scene, width, height float64) {
	p.clip = layout.PointRect{W: width, H: height}
	background := []layout.PointRect{p.clip}
	if p.dirty != nil {
		background = p.dirty
	}
	for _, r := range background {
		bg := p.th.bg
		if p.glass > 0 { // what was drawn there goes; the blur shows through
			cgContextClearRect(p.ctx, rectOf(r))
			bg.A *= glassOpacity(p.glass, p.th.glassFloor)
		}
		p.fill(bg)
		cgContextFillRect(p.ctx, rectOf(r))
	}
	// The space is flipped; flip glyphs back.
	cgContextSetTextMatrix(p.ctx, CGAffineTransform{A: 1, D: -1})
	beginImages()
	defer endImages()
	for i, op := range s.Ops {
		_, layer := op.(layout.LayerOp)
		_, box := op.(layout.BoxOp)
		if !layer && !box {
			p.inLayer = false
		}
		if !p.visible(opBounds(op)) {
			switch op := op.(type) {
			case layout.LayerOp, layout.InputOp, layout.CaretOp: // layer state and carets are wanted
			case layout.CellsOp:
				p.cellsCaret(op)
				continue
			default:
				continue
			}
		}
		switch op := op.(type) {
		case layout.LayerOp:
			// A decorated overlay paints its own raised surface. Clearing its
			// bounding rectangle first would erase the page outside rounded
			// corners (and outside a clipped surface). Plain overlays still
			// need the legacy rectangular clear behind their content; a
			// see-through one lets the page show under its content.
			raisedBox := false
			if i+1 < len(s.Ops) {
				if next, ok := s.Ops[i+1].(layout.BoxOp); ok {
					raisedBox = next.Rect == op.Rect
				}
			}
			if !raisedBox && !op.SeeThrough {
				p.fill(p.th.bg)
				cgContextFillRect(p.ctx, rectOf(op.Rect))
			}
			p.layer, p.inLayer = op.Rect, true
			if !op.SeeThrough {
				p.cover(op.Rect)
			}
		case layout.BoxOp:
			p.clipped(op.Clip, func() { p.box(op) })
		case layout.TextOp:
			from, to := p.sel.in(i, op)
			p.clipped(intersect(op.Rect, op.Clip), func() { p.text(op, from, to) })
		case layout.InputOp:
			p.clip = intersect(op.Rect, op.Clip)
			p.input(op)
		case layout.IconOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.icon(op) })
		case layout.ImageOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.image(op) })
		case layout.MeterOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.meter(op) })
		case layout.ControlOp:
			// Not clipped to its rect: a focus ring draws just outside it.
			p.clip = op.Clip
			p.clipped(op.Clip, func() { p.control(op) })
		case layout.ScrollBarOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.scrollBar(op) })
		case layout.CellsOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.cells(op) })
		case layout.CaretOp:
			r, a := p.cellCaretRect(op.Cell.X, op.Cell.Y, op.Cell.W, op.Cell.H, p.th.font(fontKey{mono: true}))
			p.extra, p.extraAlpha = append(p.extra, r), a
			p.extraClip = append(p.extraClip, op.Clip)
		}
	}
}

// cover records an opaque overlay layer at r and clips the carets placed
// so far out from under it: they are painted after the frame (to blink),
// so the layer's own paint does not hide them.
func (p *painter) cover(r layout.PointRect) {
	p.covers = append(p.covers, r)
	if p.caretOK {
		p.caretClip = uncovered(p.caretClip, pointRect(p.caret), r)
	}
	for i, c := range p.extra {
		p.extraClip[i] = uncovered(p.extraClip[i], pointRect(c), r)
	}
}

// coverCaret clips the primary caret out from under every overlay painted:
// a caret placed after the frame (Frame.Cursor) is under them all.
func (p *painter) coverCaret() {
	for _, r := range p.covers {
		p.caretClip = uncovered(p.caretClip, pointRect(p.caret), r)
	}
}

func pointRect(r CGRect) layout.PointRect {
	return layout.PointRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height}
}

func (p *painter) roundedPath(r CGRect, rad float64, f func()) {
	path := cgPathCreateWithRoundedRect(r, rad, rad, nil)
	cgContextAddPath(p.ctx, path)
	f()
	cgPathRelease(path)
}

// boxPath is roundedPath for a Round box: with Box.Flat, the corners along
// that side stay square (the path runs past the side, clipped at it).
func (p *painter) boxPath(box layout.Box, r CGRect, rad float64, f func()) {
	ext, ok := flatExtend(layout.PointRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height}, box.Flat, rad)
	if !ok {
		p.roundedPath(r, rad, f)
		return
	}
	cgContextSaveGState(p.ctx)
	cgContextClipToRect(p.ctx, r)
	p.roundedPath(rectOf(ext), rad, f)
	cgContextRestoreGState(p.ctx)
}

// boxRadius is the corner radius a Round box's fill takes: up to a pill's
// for a plain box, but in proportion to its size for a picture (an Image,
// or a box with a Backdrop) — a pill-like radius makes a small thumbnail
// look like a squircle.
func boxRadius(r CGRect, picture bool) float64 {
	if picture {
		return min(min(r.Size.Width, r.Size.Height)*pictureRound, 10)
	}
	return min(r.Size.Height/2, r.Size.Width/2, 10)
}

func selectionRadius(r CGRect, th theme) float64 {
	return min(th.radiusOf(layout.BorderNormal), r.Size.Width/2, r.Size.Height/2)
}

func boxFillRadius(box layout.Box, r CGRect, th theme) float64 {
	if box.Pill { // a round button
		return max(min(r.Size.Width/2, r.Size.Height/2), 0)
	}
	if box.Flat != layout.SideNone || box.Tight { // a tab or pane: the control radius
		return max(min(th.lk.radius, r.Size.Width/2, r.Size.Height/2), 0)
	}
	if box.Backdrop != nil {
		return boxRadius(r, true)
	}
	if box.Interactive {
		return selectionRadius(r, th)
	}
	return boxRadius(r, false)
}

// backdrop draws bd's picture covering op's box (rounded like its fill),
// blurred and at its opacity.
func (p *painter) backdrop(op layout.BoxOp, bd layout.Backdrop) {
	r := rectOf(op.Rect)
	cgContextSaveGState(p.ctx)
	defer cgContextRestoreGState(p.ctx)
	if op.Box.Round {
		p.roundedPath(r, boxRadius(r, true), func() { cgContextClip(p.ctx) })
	} else {
		cgContextClipToRect(p.ctx, r)
	}
	if bd.Opacity > 0 && bd.Opacity < 1 {
		cgContextSetAlpha(p.ctx, bd.Opacity)
	}
	src := blurred(bd.Source, op.Rect.W, op.Rect.H, bd.Blur)
	p.image(layout.ImageOp{Rect: op.Rect, Clip: intersect(op.Rect, op.Clip), Source: src, Fit: layout.ImageCover})
}

// hoverFill draws a box's hover feedback at its node's hover and press
// levels: its Hover color, or for an Interactive box the theme's hover
// wash turning into the pressed wash.
func (p *painter) hoverFill(op layout.BoxOp) {
	if op.ID == "" || op.Box.Hover == nil && !op.Box.Interactive {
		return
	}
	hot, down := p.hovers[op.ID], p.presses[op.ID]
	if hot <= 0 && down <= 0 {
		return
	}
	c := p.th.lk.wash(hot, down)
	if op.Box.Hover != nil {
		c = rgbaOf(op.Box.Hover)
		c.A *= min(hot+0.5*down, 1.5)
	}
	r := rectOf(op.Rect)
	p.fill(c)
	if op.Box.Round {
		p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), func() { cgContextFillPath(p.ctx) })
		return
	}
	p.cellFill(c, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H)
}

// edge draws a Box.Edge: a band of the accent, the focus stroke thick.
func (p *painter) edge(op layout.BoxOp) {
	r, ok := edgeRect(op.Rect, op.Box.Edge, p.th.lk.focusWidth)
	if !ok {
		return
	}
	p.clipped(op.Clip, func() {
		if op.Box.Round { // inside the box's rounded corners
			b := rectOf(op.Rect)
			rad := boxFillRadius(op.Box, b, p.th)
			ext, flat := flatExtend(op.Rect, op.Box.Flat, rad)
			if flat {
				cgContextClipToRect(p.ctx, b)
				b = rectOf(ext)
			}
			p.roundedPath(b, rad, func() { cgContextClip(p.ctx) })
		}
		p.edgeBand(op.Box, r)
	})
}

// edgeColor is a Box.Edge's color: its EdgeFill role, else the accent.
func (th theme) edgeColor(b layout.Box) rgba {
	if b.EdgeFill != layout.FillNone {
		if c, ok := th.fill(b.EdgeFill); ok {
			return c
		}
	}
	return th.lk.accent
}

// box draws a Box. A border is a rounded stroke down the middle of its
// band, with the background filling inside it; the first box of an overlay
// layer is a raised surface; a selected box is highlighted first.
func (p *painter) box(op layout.BoxOp) {
	op.Box = p.th.lk.selectionBox(op.Box)
	raised := p.inLayer && op.Rect == p.layer
	p.inLayer = false
	if bd := op.Box.Backdrop; bd != nil && bd.Source != nil {
		p.backdrop(op, *bd)
	}
	if op.Box.Focused { // last, around all of it
		r := rectOf(op.Rect)
		defer p.ring(r, boxFillRadius(op.Box, r, p.th))
	}
	defer p.hoverFill(op)
	defer p.edge(op)
	if op.Box.Selected {
		r := rectOf(op.Rect)
		p.fill(p.th.selection)
		p.roundedPath(r, selectionRadius(r, p.th), func() { cgContextFillPath(p.ctx) })
	}
	bg, hasBg := rgba{}, false
	if op.Box.Background != nil && op.Box.Background != color.Transparent {
		bg, hasBg = rgbaOf(op.Box.Background), true
	} else if c, ok := p.th.fill(op.Box.Fill); ok {
		bg, hasBg = c, true
	} else if raised {
		bg, hasBg = p.th.surface, true
	}
	if op.Box.Border == layout.BorderNone {
		switch {
		case hasBg && op.Box.Round && op.Box.Fill == layout.FillLift && op.Box.Background == nil:
			r := rectOf(op.Rect) // a lifted control's surface (a chip, a segmented track)
			p.lifted(bg, func(f func()) { p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), f) })
		case hasBg && op.Box.Round:
			r := rectOf(op.Rect)
			p.fill(bg)
			p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), func() { cgContextFillPath(p.ctx) })
		case hasBg:
			// Snapped like cell fills: adjacent filled boxes meet on whole
			// pixels, with no seam at fractional edges.
			p.cellFill(bg, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H)
		}
		return
	}
	in := strokeRect(op.Rect, strokeWidth)
	rad := min(p.th.radiusOf(op.Box.Border), in.Size.Width/2, in.Size.Height/2)
	if hasBg {
		p.fill(bg)
		p.roundedPath(in, rad, func() { cgContextFillPath(p.ctx) })
	}
	c := p.th.border
	if raised && p.th.lk.filled { // a popover's edge is a hairline, its shadow the elevation
		c = p.th.lk.edge.over(bg)
	}
	if op.Box.BorderColor != nil {
		c = rgbaOf(op.Box.BorderColor)
	}
	stroke := func() {
		p.stroke(c)
		cgContextSetLineWidth(p.ctx, strokeWidth)
		p.roundedPath(in, rad, func() { cgContextStrokePath(p.ctx) })
	}
	if op.Box.Title == "" {
		stroke()
		return
	}
	p.legend(op, in, rad, stroke)
}

// titleGap is the space between a box title and the stroke broken around it.
const titleGap = 4.0

// legend draws a titled border: the title on the top stroke, past the
// corner, with the stroke broken around it (cut to fit the box).
func (p *painter) legend(op layout.BoxOp, in CGRect, rad float64, stroke func()) {
	f := p.th.styleFont(op.Box.TitleStyle)
	pitch := f.pitch()
	right := in.Origin.X + in.Size.Width - rad - titleGap
	gap0 := in.Origin.X + max(rad, titleGap) + titleGap
	gap1 := min(gap0+titleGap+f.width(op.Box.Title)+titleGap, right)
	if gap1 <= gap0+2*titleGap {
		stroke()
		return
	}
	r := op.Rect
	keep := [3]CGRect{
		cgRect(r.X, r.Y, gap0-r.X, r.H),
		cgRect(gap1, r.Y, r.X+r.W-gap1, r.H),
		cgRect(r.X, in.Origin.Y+strokeWidth, r.W, r.H),
	}
	cgContextSaveGState(p.ctx)
	cgContextClipToRects(p.ctx, &keep[0], uintptr(len(keep)))
	stroke()
	cgContextRestoreGState(p.ctx)
	p.clipped(layout.PointRect{X: gap0, Y: in.Origin.Y - pitch/2, W: gap1 - gap0, H: pitch}, func() {
		st := op.Box.TitleStyle
		p.line(op.Box.Title, f, gap0+titleGap, in.Origin.Y-pitch/2, pitch, p.roleColor(st), nil, st.Underline, st.Strikethrough)
	})
}

// strokeRect is the centerline of a border stroke: half its width inside r,
// on half points so a 1pt stroke covers whole pixels at 1× and 2×.
func strokeRect(r layout.PointRect, width float64) CGRect {
	x0, y0 := math.Floor(r.X+width/2)+0.5, math.Floor(r.Y+width/2)+0.5
	x1, y1 := math.Ceil(r.X+r.W-width/2)-0.5, math.Ceil(r.Y+r.H-width/2)-0.5
	if x1 <= x0 || y1 <= y0 {
		return cgRect(r.X+0.5, r.Y+0.5, max(r.W-1, 0), max(r.H-1, 0))
	}
	return cgRect(x0, y0, x1-x0, y1-y0)
}

func (p *painter) roleColor(s layout.TextStyle) rgba {
	s = s.Look(p.th.pal, p.th.ts).Style
	return roleRGBA(s, p.th.text, p.th.subtle, p.th.title)
}

// line draws one line of text from x in the row of height h at y, centered
// vertically; a background fills the row behind it.
func (p *painter) line(text string, f font, x, y, h float64, fg rgba, bg color.Color, underline, strike bool) float64 { //nolint:unparam // the run's end, for callers that chain runs
	return p.lineOn(text, f, x, y+(h-f.lineHeight())/2+f.ascent, y, h, fg, bg, underline, strike)
}

// lineOn draws one line of text from x on the baseline base, in the row of
// height h at y (which a background fills).
func (p *painter) lineOn(text string, f font, x, base, y, h float64, fg rgba, bg color.Color, underline, strike bool) float64 {
	l := shape(text, f)
	defer l.release()
	if bg != nil {
		p.fill(rgbaOf(bg))
		cgContextFillRect(p.ctx, cgRect(x, y, l.width, h))
	}
	p.fill(fg)
	cgContextSetTextPosition(p.ctx, x, base)
	ctLineDraw(l.ref, p.ctx)
	if underline {
		t := max(ctFontGetUnderlineThickness(f.ref), 1)
		cgContextFillRect(p.ctx, cgRect(x, base-ctFontGetUnderlinePosition(f.ref), l.width, t))
	}
	if strike {
		t := max(ctFontGetUnderlineThickness(f.ref), 1)
		cgContextFillRect(p.ctx, cgRect(x, base-ctFontGetXHeight(f.ref)/2-t/2, l.width, t))
	}
	return l.width
}

// text draws a Label's text — plain, or its runs — wrapped as MeasureText
// and MeasureRuns wrap it; each line's runs share the baseline of its
// tallest font. sel (from < to) is the selected bytes, highlighted behind.
func (p *painter) text(op layout.TextOp, from, to int) {
	rt := p.th.opText(op)
	hover := p.levelOf(p.hovers, op.ID, op.ID != "" && op.ID == p.hovered, false)
	hoverFg := rgba{}
	if op.HoverFg != nil && hover > 0 {
		hoverFg = rgbaOf(op.HoverFg)
	}
	for _, ln := range rt.layout(op) {
		if a, b := max(from, ln.start), min(to, ln.end); a < b || (from <= ln.end && to > ln.end && ln.end < len(rt.text)) {
			x0, x1 := rt.width(ln.start, a), rt.width(ln.start, b)
			if b < to { // the selected line break
				x1 += rt.fonts[0].width(" ")
			}
			p.fill(p.th.selection)
			cgContextFillRect(p.ctx, cgRect(ln.x+x0, ln.y, x1-x0, ln.pitch))
		}
		base := ln.y + (ln.pitch-ln.height)/2 + ln.ascent
		x := ln.x
		end, ellipsis, tail := ln.end, -1, ln.end
		// A text measured to its own width fits it: the layout's sums may
		// land a hair under the measured width (fitSlack).
		if w := rt.width(ln.start, ln.end); op.Truncate && overflows(w, op.Rect.W) {
			off, more := p.scroll.offset(op, w-op.Rect.W, p.now)
			if more {
				p.animated = append(p.animated, opBounds(op))
			}
			if x -= off; off == 0 {
				end, ellipsis, tail = rt.truncatedKeeping(ln.span, op.Rect.W, op.KeepEnd)
			}
		}
		rt.pieces(ln.start, end, func(i, a, b int) {
			st := rt.runs[i].Style
			fg := p.roleColor(st)
			if op.HoverFg != nil && hover > 0 {
				fg = mix(fg, hoverFg, hover)
			}
			x += p.lineOn(rt.text[a:b], rt.fonts[i], x, base, ln.y, ln.pitch, fg, st.Bg, st.Underline, st.Strikethrough)
		})
		if ellipsis >= 0 {
			st := rt.runs[ellipsis].Style
			fg := p.roleColor(st)
			if op.HoverFg != nil && hover > 0 {
				fg = mix(fg, hoverFg, hover)
			}
			x += p.lineOn("…", rt.fonts[ellipsis], x, base, ln.y, ln.pitch, fg, st.Bg, false, false)
			rt.pieces(tail, ln.end, func(i, a, b int) {
				st := rt.runs[i].Style
				fg := p.roleColor(st)
				if op.HoverFg != nil && hover > 0 {
					fg = mix(fg, hoverFg, hover)
				}
				x += p.lineOn(rt.text[a:b], rt.fonts[i], x, base, ln.y, ln.pitch, fg, st.Bg, st.Underline, st.Strikethrough)
			})
		}
	}
}

// secondaryFill is a filled secondary button's fill (secondaryFillOf).
func (th theme) secondaryFill(st layout.TextStyle) rgba { return secondaryFillOf(th.lk, th.pal, st) }
