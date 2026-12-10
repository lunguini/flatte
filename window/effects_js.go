//go:build js && wasm

package window

import "github.com/lunguini/flatte/flatui/layout"

// glowing runs draw with the theme's glow around what it paints (a
// centered canvas shadow, glowBlur wide); without a glow it only draws.
func (p *canvasPainter) glowing(draw func()) {
	lk := p.theme.look()
	if !lk.glows() {
		draw()
		return
	}
	p.ctx.Call("save")
	p.ctx.Set("shadowColor", canvasColor(colorFromRGBA(lk.glow)))
	p.ctx.Set("shadowBlur", glowBlur)
	draw()
	p.ctx.Call("restore")
}

// accentFill fills r (corner radius radius) with start, the accent as it
// is shown, fading along r's length to the theme's accent end when it has
// one.
func (p *canvasPainter) accentFill(r layout.PointRect, radius float64, start rgba) {
	lk := p.theme.look()
	if !lk.fades() || r.W <= 0 || r.H <= 0 {
		p.fillRounded(r, radius, colorFromRGBA(start))
		return
	}
	x0, y0, x1, y1 := r.X, r.Y+r.H/2, r.X+r.W, r.Y+r.H/2
	if r.H > r.W { // a vertical band fades down it
		x0, y0, x1, y1 = r.X+r.W/2, r.Y, r.X+r.W/2, r.Y+r.H
	}
	g := p.ctx.Call("createLinearGradient", x0, y0, x1, y1)
	g.Call("addColorStop", 0, canvasColor(colorFromRGBA(start)))
	g.Call("addColorStop", 1, canvasColor(colorFromRGBA(lk.endFor(start))))
	p.roundedPath(r, radius)
	p.ctx.Set("fillStyle", g)
	p.ctx.Call("fill")
}
