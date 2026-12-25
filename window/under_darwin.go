package window

import (
	"sync"
	"unsafe"

	"github.com/lunguini/flatte/flatui/layout"
)

// Washes over one color. A pane or a card is a translucent wash over the
// background, and blending is several times dearer than filling: the panes
// of a large Retina window take more than a frame. Where the painter knows
// the one color under a wide fill, it works out the pixel the blend would
// give and fills with that.

// pixel is a device pixel as a bitmap keeps it: 8 bits a channel, the color
// premultiplied.
type pixel struct{ R, G, B, A uint8 }

// rgba is px as a fill color, which gives px again on a pixel it replaces.
func (px pixel) rgba() rgba {
	if px.A == 0 {
		return rgba{}
	}
	a := float64(px.A)
	return rgba{float64(px.R) / a, float64(px.G) / a, float64(px.B) / a, a / 255}
}

// paintedArea is what an op left on the frame: where it painted at most
// (bounds), and the area it left one color (even, when even.W > 0), px.
type paintedArea struct {
	bounds, even layout.PointRect
	px           pixel
}

// alwaysBlend has every wash blended, for tests to compare with.
var alwaysBlend bool

// under is the part of r that shows one color so far, px: none (an empty rect)
// when what was last painted over r may show several.
func (p *painter) under(r layout.PointRect) (even layout.PointRect, px pixel) {
	for i := len(p.painted) - 1; i >= 0; i-- {
		a := p.painted[i]
		if in := intersect(a.bounds, r); in.W > 0 && in.H > 0 {
			return intersect(a.even, r), a.px
		}
	}
	return layout.PointRect{}, pixel{}
}

// paintBounds is opBounds without the room around an op that paints none of
// it: what draws clipped to its rect, and a box with no ring or shadow. A
// pane's edge is then no part of the pane beside it.
func (p *painter) paintBounds(op layout.Op) layout.PointRect {
	var r, clip layout.PointRect
	switch op := op.(type) {
	case layout.BoxOp:
		if op.Box.Focused || op.Box.Fill == layout.FillLift {
			return opBounds(op)
		}
		if op.Box.Title != "" { // on the top stroke, half above it
			return grow(op.Rect, p.m.Line)
		}
		r, clip = op.Rect, op.Clip
	case layout.TextOp:
		r, clip = op.Rect, op.Clip
	case layout.IconOp:
		r, clip = op.Rect, op.Clip
	case layout.CellsOp:
		r, clip = op.Rect, op.Clip
	default:
		return opBounds(op)
	}
	return snapOut(intersect(r, clip), p.scale)
}

// fillEven fills r, whole pixels, with c where the frame shows one color
// under it (px), as blending c over it does, and returns the pixel left.
func (p *painter) fillEven(r layout.PointRect, c rgba, px pixel) pixel {
	left := blended(px, c)
	if c.A < 1 {
		cgContextSetBlendMode(p.ctx, cgBlendModeCopy)
		defer cgContextSetBlendMode(p.ctx, cgBlendModeNormal)
		c = left.rgba()
	}
	p.fill(c)
	cgContextFillRect(p.ctx, rectOf(r))
	return left
}

// CGBlendMode values.
const (
	cgBlendModeNormal = 0
	cgBlendModeCopy   = 17
)

type blend struct {
	under pixel
	c     rgba
}

// blends keeps blended's answers. A theme has a handful of washes; fades
// add some, so it starts over when it grows.
var blends = struct {
	sync.Mutex
	m map[blend]pixel
}{m: map[blend]pixel{}}

const maxBlends = 1024

// blended is the pixel CoreGraphics leaves filling c over under: asked of
// it once, on a bitmap of one pixel, as its rounding is its own.
func blended(under pixel, c rgba) pixel {
	blends.Lock()
	defer blends.Unlock()
	k := blend{under, c}
	if px, ok := blends.m[k]; ok {
		return px
	}
	cs := cgColorSpaceCreateDeviceRGB()
	defer cgColorSpaceRelease(cs)
	ctx := cgBitmapContextCreate(0, 1, 1, 8, 0, cs, cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big)
	defer cgContextRelease(ctx)
	one := unsafe.Slice((*pixel)(cgBitmapContextGetData(ctx)), 1)
	one[0] = under
	cgContextSetRGBFillColor(ctx, c.R, c.G, c.B, c.A)
	cgContextFillRect(ctx, cgRect(0, 0, 1, 1))
	px := one[0]
	if len(blends.m) >= maxBlends {
		clear(blends.m)
	}
	blends.m[k] = px
	return px
}
