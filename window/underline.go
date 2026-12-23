package window

import (
	"math"

	uv "github.com/charmbracelet/ultraviolet"
)

// underlineShape is the geometry of a cell run's underline, as cellShape
// the painters already draw: the run spans [x, x+w], the font's underline
// is th thick with its top at y, and the cell ends at bottom (a mark that
// would cross it moves up instead). Dots, dashes and the curly wave are
// phased by x rather than by the run's start, so neighbouring runs (a style
// change mid-word) join into one line. A style it does not know draws as a
// single line.
func underlineShape(style uv.Underline, x, w, y, th, bottom float64) cellShape {
	if style == uv.UnderlineNone || w <= 0 {
		return cellShape{}
	}
	th = max(th, 0.5)
	switch style {
	case uv.UnderlineDouble:
		y = min(y, bottom-3*th)
		return cellShape{rects: []shapeRect{{X: x, Y: y, W: w, H: th, Alpha: 1}, {X: x, Y: y + 2*th, W: w, H: th, Alpha: 1}}}
	case uv.UnderlineDotted:
		return cellShape{rects: dashes(x, w, min(y, bottom-th), th, th, 2*th)}
	case uv.UnderlineDashed:
		return cellShape{rects: dashes(x, w, min(y, bottom-th), th, 3*th, 5*th)}
	case uv.UnderlineCurly:
		return cellShape{polys: []poly{curly(x, w, y, th, bottom)}}
	default:
		return cellShape{rects: []shapeRect{{X: x, Y: min(y, bottom-th), W: w, H: th, Alpha: 1}}}
	}
}

// dashes is marks mark long every period along the line at y, clipped to
// the run.
func dashes(x, w, y, th, mark, period float64) []shapeRect {
	var out []shapeRect
	for at := math.Floor(x/period) * period; at < x+w; at += period {
		a, b := max(at, x), min(at+mark, x+w)
		if b > a {
			out = append(out, shapeRect{X: a, Y: y, W: b - a, H: th, Alpha: 1})
		}
	}
	return out
}

// curly is a sine wave stroked th wide, centered on the underline and
// swinging th either way, one period every 6th (at least 4pt).
func curly(x, w, y, th, bottom float64) poly {
	amp := th
	period := max(6*th, 4)
	center := min(y+th/2, bottom-amp-th/2)
	at := func(px float64) point {
		return point{X: px, Y: center + amp*math.Sin(2*math.Pi*px/period)}
	}
	step := period / 8
	pts := []point{at(x)}
	for px := (math.Floor(x/step) + 1) * step; px < x+w; px += step {
		pts = append(pts, at(px))
	}
	pts = append(pts, at(x+w))
	return poly{pts: pts, width: th, round: true}
}
