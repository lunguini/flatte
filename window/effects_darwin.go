package window

import (
	"sync"

	"github.com/ebitengine/purego"

	"github.com/lunguini/flatte/flatui/layout"
)

// caretReach is how far past its rect a caret paints, glow included: a
// blink repaints that much around it.
const caretReach = 2 + glowBlur

// glows reports whether the theme lights the focus and the caret.
func (l look) glows() bool { return l.glow.A > 0 }

var (
	gradientOnce sync.Once
	gradientOK   bool

	cgGradientCreateWithColorComponents func(space uintptr, components, locations *float64, count uintptr) uintptr
	cgGradientRelease                   func(g uintptr)
	cgContextDrawLinearGradient         func(ctx, g uintptr, start, end CGPoint, options uint32)
)

// bindGradients binds CoreGraphics' gradient functions once; false when
// they cannot be (accent fills then stay solid).
func bindGradients() bool {
	gradientOnce.Do(func() {
		h, err := purego.Dlopen(frameworkCoreGraphics, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
		if err != nil {
			return
		}
		purego.RegisterLibFunc(&cgGradientCreateWithColorComponents, h, "CGGradientCreateWithColorComponents")
		purego.RegisterLibFunc(&cgGradientRelease, h, "CGGradientRelease")
		purego.RegisterLibFunc(&cgContextDrawLinearGradient, h, "CGContextDrawLinearGradient")
		gradientOK = true
	})
	return gradientOK
}

// glowing runs draw with the theme's glow around what it paints: a soft
// shadow of the glow color, centered, glowBlur points. Without a glow it
// only draws.
func (p *painter) glowing(draw func()) {
	g := p.th.lk.glow
	if g.A <= 0 {
		draw()
		return
	}
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	cgContextSaveGState(p.ctx)
	color := cgColorCreateGenericRGB(g.R, g.G, g.B, g.A)
	cgContextSetShadowWithColor(p.ctx, CGSize{}, glowBlur*scale, color)
	draw()
	cgColorRelease(color)
	cgContextRestoreGState(p.ctx)
}

// accentFill fills the path path draws with start, the accent as it is
// shown, fading along r's length to the theme's accent end when it has
// one.
func (p *painter) accentFill(r CGRect, start rgba, path func(func())) {
	if !p.th.lk.fades() || !bindGradients() {
		p.fill(start)
		path(func() { cgContextFillPath(p.ctx) })
		return
	}
	end := p.th.lk.endFor(start)
	cgContextSaveGState(p.ctx)
	path(func() { cgContextClip(p.ctx) })
	cs := cgColorSpaceCreateDeviceRGB() // as CGContextSetRGBFillColor's
	comps := [8]float64{start.R, start.G, start.B, start.A, end.R, end.G, end.B, end.A}
	locs := [2]float64{0, 1}
	g := cgGradientCreateWithColorComponents(cs, &comps[0], &locs[0], 2)
	x0, y0, w, h := r.Origin.X, r.Origin.Y, r.Size.Width, r.Size.Height
	from, to := CGPoint{X: x0, Y: y0 + h/2}, CGPoint{X: x0 + w, Y: y0 + h/2}
	if h > w { // a vertical band fades down it
		from, to = CGPoint{X: x0 + w/2, Y: y0}, CGPoint{X: x0 + w/2, Y: y0 + h}
	}
	cgContextDrawLinearGradient(p.ctx, g, from, to, 0)
	cgGradientRelease(g)
	cgColorSpaceRelease(cs)
	cgContextRestoreGState(p.ctx)
}

// edgeBand fills a Box.Edge's band r (snapped like cell fills) in its
// color: an accent edge fades as accent fills do.
func (p *painter) edgeBand(b layout.Box, r layout.PointRect) {
	c := p.th.edgeColor(b)
	x0, y0, x1, y1 := p.snap(r.X), p.snap(r.Y), p.snap(r.X+r.W), p.snap(r.Y+r.H)
	band := cgRect(x0, y0, x1-x0, y1-y0)
	if c != p.th.lk.accent {
		p.fill(c)
		cgContextFillRect(p.ctx, band)
		return
	}
	p.accentFill(band, c, func(f func()) { p.roundedPath(band, 0, f) })
}
