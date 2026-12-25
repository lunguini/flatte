package window

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// meterThickness is a Meter bar's height in points.
const meterThickness = 6.0

// meter draws a Meter: a thin rounded track across the rect, centered on the
// line, with the filled part over it.
func (p *painter) meter(op layout.MeterOp) {
	r := op.Rect
	h := min(meterThickness, r.H)
	bar := cgRect(r.X, r.Y+(r.H-h)/2, r.W, h)
	track, fill := p.th.track, p.th.caret
	if op.Track != nil {
		track = rgbaOf(op.Track)
	}
	if op.Fill != nil {
		fill = rgbaOf(op.Fill)
	}
	p.fill(track)
	p.roundedPath(bar, h/2, func() { cgContextFillPath(p.ctx) })
	if w := r.W * min(max(op.Value, 0), 1); w > 0 {
		filled := cgRect(bar.Origin.X, bar.Origin.Y, w, h)
		p.fill(fill)
		p.roundedPath(filled, min(h/2, w/2), func() { cgContextFillPath(p.ctx) })
	}
}

// icon draws an Icon's shape in its style's color, or its text when the
// name has no shape.
// Scroll bar thumb sizes in points: its width, and its shortest length.
const (
	thumbWidth = 5.0
	thumbMin   = 16.0
)

// scrollBar draws a thin rounded thumb centered in the bar's column, in
// the bar's color or a translucent subtle grey, and nothing when the
// content fits.
func (p *painter) scrollBar(op layout.ScrollBarOp) {
	if !op.Show {
		return
	}
	r := op.Rect
	w := min(thumbWidth, r.W)
	h := min(max(op.Length*r.H, thumbMin), r.H)
	// The thumb moves over the track less its length, as the content
	// moves under the window.
	y := r.Y
	if op.Length < 1 {
		y += op.Start / (1 - op.Length) * (r.H - h)
	}
	c := p.th.subtle
	c.A *= 0.6
	if op.Color != nil {
		c = rgbaOf(op.Color)
	}
	p.fill(c)
	p.roundedPath(cgRect(r.X+(r.W-w)/2, y, w, h), w/2, func() { cgContextFillPath(p.ctx) })
}

func (p *painter) icon(op layout.IconOp) {
	if op.Animate && op.Name == layout.IconEqualizer {
		p.animated = append(p.animated, opBounds(op))
		s := min(0.7*op.Rect.H, op.Rect.W)
		p.shape(equalizer(op.Rect.X+op.Rect.W/2, op.Rect.Y+op.Rect.H/2, s, p.now), p.roleColor(op.Style))
		return
	}
	if g, ok := iconShape(op.Name, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H, p.m.Column); ok {
		p.shape(g, p.roleColor(op.Style))
		return
	}
	f := p.th.styleFont(op.Style)
	p.line(op.Text, f, op.Rect.X, op.Rect.Y, f.pitch(), p.roleColor(op.Style), op.Style.Bg, op.Style.Underline, op.Style.Strikethrough)
}

// shape fills and strokes g in fg.
func (p *painter) shape(g cellShape, fg rgba) {
	for _, r := range g.rects {
		c := fg
		c.A *= r.Alpha
		p.cellFill(c, r.X, r.Y, r.W, r.H)
	}
	p.fill(fg)
	p.stroke(fg)
	cgContextSetLineWidth(p.ctx, strokeWidth)
	for _, c := range g.circles {
		cgContextAddEllipseInRect(p.ctx, cgRect(c.c.X-c.r, c.c.Y-c.r, 2*c.r, 2*c.r))
		if c.fill {
			cgContextFillPath(p.ctx)
		} else {
			cgContextSetLineWidth(p.ctx, max(c.width, strokeWidth))
			cgContextStrokePath(p.ctx)
			cgContextSetLineWidth(p.ctx, strokeWidth)
		}
	}
	for _, a := range g.arcs {
		cgContextMoveToPoint(p.ctx, a.from.X, a.from.Y)
		cgContextAddArcToPoint(p.ctx, a.corner.X, a.corner.Y, a.to.X, a.to.Y, a.r)
		cgContextAddLineToPoint(p.ctx, a.to.X, a.to.Y)
		cgContextStrokePath(p.ctx)
	}
	for _, pl := range g.polys {
		cgContextMoveToPoint(p.ctx, pl.pts[0].X, pl.pts[0].Y)
		for _, pt := range pl.pts[1:] {
			cgContextAddLineToPoint(p.ctx, pt.X, pt.Y)
		}
		if pl.fill {
			cgContextClosePath(p.ctx)
			cgContextFillPath(p.ctx)
		} else {
			cgContextSetLineWidth(p.ctx, max(pl.width, strokeWidth))
			if pl.round {
				cgContextSetLineCap(p.ctx, cgLineCapRound)
				cgContextSetLineJoin(p.ctx, cgLineJoinRound)
			}
			cgContextStrokePath(p.ctx)
			cgContextSetLineWidth(p.ctx, strokeWidth)
			cgContextSetLineCap(p.ctx, cgLineCapButt)
			cgContextSetLineJoin(p.ctx, cgLineJoinMiter)
		}
	}
}
