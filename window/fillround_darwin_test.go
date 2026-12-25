package window

import (
	"bytes"
	"image/color"
	"testing"
	"unsafe"

	"github.com/lunguini/flatte/flatui/layout"
)

// A large rounded fill painted in parts has the pixels of the path filled
// whole: at whole and fractional places, opaque and translucent, clipped,
// at 1x and 2x.
func TestFillRoundedMatchesItsPath(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	const w, h = 320, 260
	paint := func(scale float64, clip *CGRect, f func(p *painter)) []byte {
		pw, ph := int(w*scale), int(h*scale)
		cs := cgColorSpaceCreateDeviceRGB()
		defer cgColorSpaceRelease(cs)
		ctx := cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, 0, cs, cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big)
		defer cgContextRelease(ctx)
		cgContextTranslateCTM(ctx, 0, float64(ph))
		cgContextScaleCTM(ctx, scale, -scale)
		p := &painter{ctx: ctx, scale: scale, th: darkTheme}
		p.fill(rgba{0.1, 0.4, 0.3, 1})
		cgContextFillRect(ctx, cgRect(0, 0, w, h))
		if clip != nil {
			p.clipped(pointRect(*clip), func() { f(p) })
		} else {
			f(p)
		}
		data, stride := cgBitmapContextGetData(ctx), int(cgBitmapContextGetBytesPer(ctx))
		return bytes.Clone(unsafe.Slice((*byte)(data), stride*ph))
	}
	clip := cgRect(30, 20.5, 200, 100)
	for _, scale := range []float64{1, 2} {
		for _, r := range []CGRect{cgRect(10, 10, 300, 240), cgRect(10.5, 9.5, 299, 241), cgRect(10.3, 7.77, 280.41, 230.9)} {
			for _, rad := range []float64{0, 6, 10, 13.5} {
				for _, c := range []rgba{{0.9, 0.2, 0.5, 1}, {1, 1, 1, 0.06}, {0.3, 0.6, 0.9, 0.5}} {
					for _, in := range []*CGRect{nil, &clip} {
						whole := paint(scale, in, func(p *painter) {
							p.fill(c)
							p.roundedPath(r, rad, func() { cgContextFillPath(p.ctx) })
						})
						parts := paint(scale, in, func(p *painter) { p.fillRounded(r, rad, c) })
						worst, n := 0, 0
						for i := range whole {
							if d := int(whole[i]) - int(parts[i]); d != 0 {
								n++
								worst = max(worst, d, -d)
							}
						}
						if n > 0 {
							t.Errorf("%v rad %v at %vx in %v clip %v: %d bytes differ, by %d at most", r, rad, scale, c, in != nil, n, worst)
						}
					}
				}
			}
		}
	}
}

// Washes over one color, filled with the pixel they blend to, are the
// pixels blending gives: washes on washes, over an opaque background and a
// see-through one (a translucent window).
func TestWashesMatchBlending(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	box := func(x, y, w, h float64, b layout.Box) layout.Op {
		return layout.BoxOp{ID: "box", Rect: pr(x, y, w, h), Clip: pr(0, 0, 400, 300.25), Box: b}
	}
	wash := func(a uint8) color.Color { return color.NRGBA{255, 244, 230, a} }
	scene := layout.Scene{Ops: []layout.Op{
		box(5, 5, 390.5, 290, layout.Box{Round: true, Fill: layout.FillSurface}),
		box(20, 20, 340, 100, layout.Box{Round: true, Background: wash(18)}),
		layout.TextOp{Rect: pr(30, 30, 100, 20), Clip: pr(0, 0, 400, 300), Text: "Text"},
		box(25, 60, 320, 200, layout.Box{Round: true, Background: wash(40)}), // over the card, its text and the pane
		box(40, 70, 280, 90, layout.Box{Background: wash(90)}),
		box(40, 165, 280, 90, layout.Box{Border: layout.BorderRounded, Fill: layout.FillRaised}),
		box(50, 170, 260, 80, layout.Box{Round: true, Selected: true, Background: wash(12)}),
	}}
	for _, glass := range []float64{0, 1} {
		for name, pres := range map[string]presentation{"at rest": {}, "hovered": {hovers: map[string]float64{"box": 0.4}}} {
			paint := func(blendAll bool) []byte {
				defer func(was bool) { alwaysBlend = was }(alwaysBlend)
				alwaysBlend = blendAll
				return renderScene(scene, darkTheme, metrics(), 400, 300, 2, nil, pres, glass, nil).Pix
			}
			n, worst := 0, 0
			a, b := paint(true), paint(false)
			for i := range a {
				if d := int(a[i]) - int(b[i]); d != 0 {
					n, worst = n+1, max(worst, d, -d)
				}
			}
			if n > 0 {
				t.Errorf("glass %v, %s: %d bytes differ from blending, by %d at most", glass, name, n, worst)
			}
		}
	}
}

// A pane under its tabs (Box.Flat), at the fractional widths panes have,
// is painted in parts too, with the pixels of its path clipped at the side.
func TestFlatFillMatchesItsPath(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, r := range []layout.PointRect{pr(20, 20, 250.865, 200), pr(20.2, 20, 250, 200), pr(20.2, 20.3, 250, 200.4)} {
		for _, side := range []layout.Side{layout.SideTop, layout.SideBottom, layout.SideLeft, layout.SideRight} {
			paint := func(whole bool) []byte {
				defer func(was float64) { wideFill = was }(wideFill)
				if whole {
					wideFill = 1e9
				}
				op := layout.BoxOp{Rect: r, Clip: pr(0, 0, 300, 240), Box: layout.Box{Round: true, Flat: side, Background: color.NRGBA{200, 90, 40, 80}}}
				return renderScene(layout.Scene{Ops: []layout.Op{op}}, darkTheme, metrics(), 300, 240, 2, nil, presentation{}, 0, nil).Pix
			}
			if !bytes.Equal(paint(true), paint(false)) {
				t.Errorf("%v flat at %v: painted in parts it differs from its path", r, side)
			}
		}
	}
}

// A page of panes and cards at Retina size blends no wide wash: each lies
// over one color, though rows, text and plain groups lie between them.
func TestWidePanesAreNotBlended(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	clip := pr(0, 0, 900, 700)
	pane, card := layout.Box{Round: true, Fill: layout.FillSurface}, layout.Box{Round: true, Fill: layout.FillTint}
	ops := []layout.Op{
		layout.BoxOp{Rect: pr(0, 0, 300, 700), Clip: clip, Box: pane},
		layout.TextOp{Rect: pr(10, 10, 280, 20), Clip: clip, Text: "Files"},
		layout.BoxOp{Rect: pr(300, 0, 599.6, 700), Clip: clip, Box: pane}, // right beside it, at a fraction
		layout.BoxOp{ID: "page", Rect: pr(310, 10, 580, 680), Clip: clip}, // a group: nothing to see
		layout.BoxOp{Rect: pr(320, 40, 500, 200), Clip: clip, Box: card},
		layout.BoxOp{Rect: pr(320, 500, 500, 400), Clip: clip, Box: card}, // past the page's end
	}
	p := &painter{scale: 2, th: darkTheme, m: metrics(), presentation: presentation{hovers: map[string]float64{"page": 1}}}
	pw, ph := 1800, 1400
	cs := cgColorSpaceCreateDeviceRGB()
	defer cgColorSpaceRelease(cs)
	p.ctx = cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, 0, cs, cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big)
	defer cgContextRelease(p.ctx)
	withPool(func() { p.draw(layout.Scene{Ops: ops}, 900, 700) })
	for i, a := range p.painted[1:] { // the first is the background's
		op, ok := ops[i].(layout.BoxOp)
		if !ok || op.Box.Fill == layout.FillNone {
			continue
		}
		seen := intersect(op.Rect, clip)
		if share := a.even.W * a.even.H / (seen.W * seen.H); share < 0.85 {
			t.Errorf("box %d at %v: %.0f%% of it filled over one color, want nearly all", i, op.Rect, share*100)
		}
	}
}
