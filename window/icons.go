package window

import (
	"math"
	"time"

	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/iconshape"
)

// chevronStroke is a chevron icon's line width (iconShape). Its arms
// run at a slope of one half, so their square ends take chevronCap of
// ink beyond the end points across (half the stroke times sin(atan ½)).
const (
	chevronStroke = 1.5
	chevronCap    = chevronStroke / 2 / 2.2360679774997896 // ÷ √5
)

// menuChevron is a menu button's chevron (ControlOp.Chevron), its ink
// filling op.ChevronRect across and centered in it down; false when it
// has none.
func menuChevron(op layout.ControlOp) (cellShape, bool) {
	r := op.ChevronRect
	if op.Chevron == layout.IconNone || r.W <= 2*chevronCap {
		return cellShape{}, false
	}
	w := r.W - 2*chevronCap
	return iconShape(op.Chevron, r.X+chevronCap, r.Y, w, r.H, w)
}

// iconShape is the shape of a layout.Icon drawn in the rect (x, y, w, h).
// The first shapes are centered on the first column (where the terminal
// spells the marker) and on the line, half a line high and no wider than
// that column; the rest are 0.7 of a line high (no wider than the rect),
// centered in the rect. It reports false for IconNone and unknown names,
// which draw their text.
func iconShape(name layout.IconName, x, y, w, h, column float64) (cellShape, bool) {
	col := min(column, w)
	cx, cy := x+col/2, y+h/2
	s := min(h/2, col) // the icon's box: half a line, within one column
	chevron := []point{{cx - s/4, cy - s/2}, {cx + s/4, cy}, {cx - s/4, cy + s/2}}
	switch name {
	case layout.IconChevronRight:
		return cellShape{polys: []poly{{pts: chevron, width: chevronStroke}}}, true
	case layout.IconChevronLeft, layout.IconChevronDown, layout.IconChevronUp:
		turns := map[layout.IconName]int{layout.IconChevronDown: 1, layout.IconChevronLeft: 2, layout.IconChevronUp: 3}[name]
		return cellShape{polys: []poly{{pts: rotated(chevron, point{cx, cy}, turns), width: chevronStroke}}}, true
	case layout.IconDisclosureClosed, layout.IconDisclosureOpen:
		// A small open chevron, as Finder's and Xcode's outlines turn,
		// not a filled triangle: right while closed, down while open.
		d := []point{{cx - s*0.18, cy - s*0.36}, {cx + s*0.18, cy}, {cx - s*0.18, cy + s*0.36}}
		if name == layout.IconDisclosureOpen {
			d = rotated(d, point{cx, cy}, 1)
		}
		return cellShape{polys: []poly{{pts: d, width: 1.4, round: true}}}, true
	case layout.IconDot:
		return cellShape{circles: []circle{{c: point{cx, cy}, r: s * 0.35, fill: true}}}, true
	case layout.IconCircle:
		return cellShape{circles: []circle{{c: point{cx, cy}, r: s*0.35 - 0.5}}}, true
	case layout.IconBlank:
		return cellShape{}, true
	}
	return symbol(name, x+w/2, cy, min(0.7*h, w))
}

// symbol is one of the larger icons, in an s-point box centered on (cx, cy).
func symbol(name layout.IconName, cx, cy, s float64) (cellShape, bool) {
	// at is a point of the box in units of s from its center.
	at := func(a, b float64) point { return point{cx + a*s, cy + b*s} }
	sw := max(1.25, s/9) // stroke width
	line := func(pts ...point) poly { return poly{pts: pts, width: sw, round: true} }
	ring := func(c point, r float64) circle { return circle{c: c, r: r - sw/2, width: sw} }
	dot := func(c point, r float64) circle { return circle{c: c, r: r, fill: true} }
	box := func(a, b point) poly { return poly{pts: []point{a, {b.X, a.Y}, b, {a.X, b.Y}}, fill: true} }
	cross := func(d float64) []poly {
		return []poly{line(at(-d, -d), at(d, d)), line(at(d, -d), at(-d, d))}
	}
	arrow := []point{at(-0.4, 0), at(0.4, 0)}
	head := []point{at(0.08, -0.32), at(0.4, 0), at(0.08, 0.32)}
	turns := map[layout.IconName]int{layout.IconArrowDown: 1, layout.IconArrowLeft: 2, layout.IconArrowUp: 3}
	if name >= layout.IconMarkdown && name <= layout.IconFolders {
		return sharedShape(iconshape.Shared[name-layout.IconMarkdown], at, sw, s), true
	}
	switch name {
	case layout.IconCheck:
		return cellShape{polys: []poly{line(at(-0.4, 0.02), at(-0.12, 0.32), at(0.42, -0.32))}}, true
	case layout.IconClose:
		return cellShape{polys: cross(0.32)}, true
	case layout.IconPlus:
		return cellShape{polys: []poly{line(at(-0.38, 0), at(0.38, 0)), line(at(0, -0.38), at(0, 0.38))}}, true
	case layout.IconMinus:
		return cellShape{polys: []poly{line(at(-0.38, 0), at(0.38, 0))}}, true
	case layout.IconPlay:
		return cellShape{polys: []poly{{pts: []point{at(-0.32, -0.4), at(0.4, 0), at(-0.32, 0.4)}, fill: true}}}, true
	case layout.IconPause:
		return cellShape{polys: []poly{box(at(-0.32, -0.38), at(-0.08, 0.38)), box(at(0.08, -0.38), at(0.32, 0.38))}}, true
	case layout.IconNext, layout.IconPrevious:
		g := cellShape{polys: []poly{
			{pts: []point{at(-0.36, -0.36), at(0.18, 0), at(-0.36, 0.36)}, fill: true},
			box(at(0.22, -0.36), at(0.36, 0.36)),
		}}
		if name == layout.IconPrevious {
			g = mirrored(g, cx)
		}
		return g, true
	case layout.IconShuffle:
		return cellShape{polys: []poly{
			line(at(-0.44, 0.28), at(-0.16, 0.28), at(0.16, -0.28), at(0.4, -0.28)),
			line(at(-0.44, -0.28), at(-0.16, -0.28), at(0.16, 0.28), at(0.4, 0.28)),
			line(at(0.26, -0.42), at(0.42, -0.28), at(0.26, -0.14)),
			line(at(0.26, 0.14), at(0.42, 0.28), at(0.26, 0.42)),
		}}, true
	case layout.IconRepeat, layout.IconRepeatOne:
		g := cellShape{polys: []poly{
			line(at(-0.42, 0.06), at(-0.42, -0.26), at(0.36, -0.26)),
			line(at(0.22, -0.4), at(0.38, -0.26), at(0.22, -0.12)),
			line(at(0.42, -0.06), at(0.42, 0.26), at(-0.36, 0.26)),
			line(at(-0.22, 0.12), at(-0.38, 0.26), at(-0.22, 0.4)),
		}}
		if name == layout.IconRepeatOne {
			g.polys = append(g.polys, line(at(-0.12, -0.08), at(0.04, -0.21), at(0.04, 0.21)))
		}
		return g, true
	case layout.IconSpeaker:
		g := cellShape{polys: []poly{{pts: []point{at(-0.44, -0.14), at(-0.24, -0.14), at(-0.02, -0.36), at(-0.02, 0.36), at(-0.24, 0.14), at(-0.44, 0.14)}, fill: true}}}
		for _, r := range []float64{0.2, 0.36} {
			var pts []point
			for k := -3; k <= 3; k++ {
				a := float64(k) * math.Pi / 9 // ±60°
				pts = append(pts, at(0.02+r*math.Cos(a), r*math.Sin(a)))
			}
			g.polys = append(g.polys, line(pts...))
		}
		return g, true
	case layout.IconHome:
		return cellShape{polys: []poly{line(at(-0.32, 0.4), at(-0.32, -0.06), at(0, -0.36), at(0.32, -0.06), at(0.32, 0.4), at(-0.32, 0.4))}}, true
	case layout.IconHeart, layout.IconHeartOutline:
		// The classic heart curve, scaled into the box.
		var pts []point
		for k := range 48 {
			t := float64(k) / 48 * 2 * math.Pi
			x := 16 * math.Pow(math.Sin(t), 3)
			y := 13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t)
			pts = append(pts, at(x/34, -(y+2.5)/34))
		}
		if name == layout.IconHeart {
			return cellShape{polys: []poly{{pts: pts, fill: true}}}, true
		}
		return cellShape{polys: []poly{line(append(pts, pts[0])...)}}, true
	case layout.IconClock:
		return cellShape{
			circles: []circle{ring(at(0, 0), 0.46*s)},
			polys:   []poly{line(at(0, -0.26), at(0, 0), at(0.18, 0.12))},
		}, true
	case layout.IconEqualizer:
		return cellShape{polys: []poly{
			box(at(-0.36, 0.06), at(-0.16, 0.4)),
			box(at(-0.1, -0.4), at(0.1, 0.4)),
			box(at(0.16, -0.16), at(0.36, 0.4)),
		}}, true
	case layout.IconLibrary:
		return cellShape{polys: []poly{
			line(at(-0.3, -0.38), at(-0.3, 0.38)),
			line(at(-0.08, -0.38), at(-0.08, 0.38)),
			line(at(0.1, -0.34), at(0.34, 0.36)),
		}}, true
	case layout.IconSearch:
		return cellShape{
			circles: []circle{ring(at(-0.08, -0.08), 0.32*s)},
			polys:   []poly{{pts: []point{at(0.16, 0.16), at(0.42, 0.42)}, width: sw * 1.4, round: true}},
		}, true
	case layout.IconGear:
		g := cellShape{circles: []circle{{c: at(0, 0), r: 0.24 * s, width: 0.16 * s}}}
		for k := range 8 {
			a := float64(k) * math.Pi / 4
			c, sn := math.Cos(a), math.Sin(a)
			g.polys = append(g.polys, poly{pts: []point{at(0.28*c, 0.28*sn), at(0.47*c, 0.47*sn)}, width: 0.17 * s})
		}
		return g, true
	case layout.IconInfo:
		return cellShape{
			circles: []circle{ring(at(0, 0), 0.5*s), dot(at(0, -0.2), max(0.065*s, sw*0.6))},
			polys:   []poly{line(at(0, -0.04), at(0, 0.26))},
		}, true
	case layout.IconWarning:
		return cellShape{
			polys:   []poly{line(at(0, -0.44), at(0.48, 0.4), at(-0.48, 0.4), at(0, -0.44)), line(at(0, -0.14), at(0, 0.1))},
			circles: []circle{dot(at(0, 0.24), max(0.06*s, sw*0.6))},
		}, true
	case layout.IconError:
		return cellShape{circles: []circle{ring(at(0, 0), 0.5*s)}, polys: cross(0.17)}, true
	case layout.IconArrowRight, layout.IconArrowDown, layout.IconArrowLeft, layout.IconArrowUp:
		c := at(0, 0)
		return cellShape{polys: []poly{line(rotated(arrow, c, turns[name])...), line(rotated(head, c, turns[name])...)}}, true
	case layout.IconEllipsis:
		r := max(0.07*s, 1)
		return cellShape{circles: []circle{dot(at(-0.32, 0), r), dot(at(0, 0), r), dot(at(0.32, 0), r)}}, true
	case layout.IconFolder:
		return cellShape{polys: []poly{line(at(-0.45, -0.3), at(-0.14, -0.3), at(-0.04, -0.2), at(0.45, -0.2), at(0.45, 0.34), at(-0.45, 0.34), at(-0.45, -0.3))}}, true
	case layout.IconFile:
		return cellShape{polys: []poly{
			line(at(-0.32, -0.45), at(0.1, -0.45), at(0.32, -0.23), at(0.32, 0.45), at(-0.32, 0.45), at(-0.32, -0.45)),
			line(at(0.1, -0.45), at(0.1, -0.23), at(0.32, -0.23)),
		}}, true
	case layout.IconTerminal:
		return cellShape{polys: []poly{
			line(at(-0.45, -0.36), at(0.45, -0.36), at(0.45, 0.36), at(-0.45, 0.36), at(-0.45, -0.36)),
			line(at(-0.28, -0.14), at(-0.1, 0.02), at(-0.28, 0.18)),
			line(at(0.0, 0.18), at(0.26, 0.18)),
		}}, true
	case layout.IconPanelBottom:
		return cellShape{polys: []poly{
			line(at(-0.45, -0.36), at(0.45, -0.36), at(0.45, 0.36), at(-0.45, 0.36), at(-0.45, -0.36)),
			line(at(-0.45, 0.1), at(0.45, 0.1)),
		}}, true
	case layout.IconSidebarLeft:
		return cellShape{polys: []poly{
			line(at(-0.45, -0.36), at(0.45, -0.36), at(0.45, 0.36), at(-0.45, 0.36), at(-0.45, -0.36)),
			line(at(-0.14, -0.36), at(-0.14, 0.36)),
		}}, true
	case layout.IconSidebarRight:
		return cellShape{polys: []poly{
			line(at(-0.45, -0.36), at(0.45, -0.36), at(0.45, 0.36), at(-0.45, 0.36), at(-0.45, -0.36)),
			line(at(0.14, -0.36), at(0.14, 0.36)),
		}}, true
	case layout.IconBranch:
		return cellShape{
			polys:   []poly{line(at(-0.24, -0.2), at(-0.24, 0.2)), line(at(0.26, -0.16), at(0.26, -0.02), at(0.14, 0.1), at(-0.1, 0.1), at(-0.24, 0.2))},
			circles: []circle{ring(at(-0.24, -0.32), 0.15*s), ring(at(-0.24, 0.32), 0.15*s), ring(at(0.26, -0.28), 0.15*s)},
		}, true
	case layout.IconSparkle:
		return cellShape{polys: []poly{line(at(0, -0.45), at(0.1, -0.1), at(0.45, 0), at(0.1, 0.1), at(0, 0.45), at(-0.1, 0.1), at(-0.45, 0), at(-0.1, -0.1), at(0, -0.45))}}, true
	}
	return cellShape{}, false
}

// sharedShape is a shape both hosts draw, scaled by at into an s-point box
// and stroked sw wide.
func sharedShape(sh iconshape.Shape, at func(a, b float64) point, sw, s float64) cellShape {
	var g cellShape
	for _, st := range sh.Strokes {
		pts := make([]point, len(st.Pts))
		for i, p := range st.Pts {
			pts[i] = at(p.X, p.Y)
		}
		if st.Fill {
			g.polys = append(g.polys, poly{pts: pts, fill: true})
		} else {
			g.polys = append(g.polys, poly{pts: pts, width: sw, round: true})
		}
	}
	for _, c := range sh.Circles {
		if c.Fill {
			g.circles = append(g.circles, circle{c: at(c.C.X, c.C.Y), r: c.R * s, fill: true})
		} else {
			g.circles = append(g.circles, circle{c: at(c.C.X, c.C.Y), r: c.R*s - sw/2, width: sw})
		}
	}
	return g
}

// rotated is pts turned clockwise (down is +y) by quarter turns about c.
func rotated(pts []point, c point, turns int) []point {
	out := make([]point, len(pts))
	for i, p := range pts {
		dx, dy := p.X-c.X, p.Y-c.Y
		for range turns % 4 {
			dx, dy = -dy, dx
		}
		out[i] = point{c.X + dx, c.Y + dy}
	}
	return out
}

// mirrored is g flipped left to right about x = cx.
func mirrored(g cellShape, cx float64) cellShape {
	flip := func(pts []point) []point {
		out := make([]point, len(pts))
		for i, p := range pts {
			out[i] = point{2*cx - p.X, p.Y}
		}
		return out
	}
	out := cellShape{}
	for _, p := range g.polys {
		p.pts = flip(p.pts)
		out.polys = append(out.polys, p)
	}
	return out
}

// equalizer is IconEqualizer's bars at time now, each rising and falling
// at its own pace, in an s-point box centered on (cx, cy).
func equalizer(cx, cy, s float64, now time.Time) cellShape {
	t := float64(now.UnixNano()) / 1e9
	var g cellShape
	for i, pace := range []float64{5.1, 7.3, 6.2} {
		h := 0.25 + 0.75*math.Abs(math.Sin(t*pace+float64(i)*1.7))
		x0 := cx + (-0.36+float64(i)*0.26)*s
		top, bottom := cy+(0.4-0.8*h)*s, cy+0.4*s
		g.polys = append(g.polys, poly{pts: []point{{x0, top}, {x0 + 0.2*s, top}, {x0 + 0.2*s, bottom}, {x0, bottom}}, fill: true})
	}
	return g
}
