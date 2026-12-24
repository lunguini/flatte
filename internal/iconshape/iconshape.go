// Package iconshape holds icon shapes drawn by both the terminal's vector
// icons (flatui/layout) and the window host, so each shape is defined once.
// A shape lives in a unit box centered on the origin, x right and y down,
// within ±0.5; each host scales it and strokes it in its own line width.
package iconshape

import "math"

// Point is a point of the unit box.
type Point struct{ X, Y float64 }

// Stroke is an open polyline in the icon's line width, or, with Fill, a
// filled closed polygon.
type Stroke struct {
	Pts  []Point
	Fill bool
}

// Circle is a filled disc of radius R, or a ring whose outer edge is at R,
// in the icon's line width.
type Circle struct {
	C    Point
	R    float64
	Fill bool
}

// Shape is an icon's strokes and circles.
type Shape struct {
	Strokes []Stroke
	Circles []Circle
}

// FileTypes are the file-type marks, in the order of layout's IconMarkdown
// through IconText.
var FileTypes = []Shape{
	markdown(), monogram(letterG, letterO), monogram(letterJ, letterS), monogram(letterT, letterS),
	monogram(letterP, letterY), monogram(letterR, letterS), braces(), sliders(), picture(),
	containers(), hammer(), certificate(), book(), git(), text(),
}

// Shared are the shapes both hosts draw, in the order of layout's
// IconMarkdown through IconTarget: the file-type marks, the IDE shapes
// defined here, then a tree's folders and the later file-type marks
// (fileshapes.go).
var Shared = append(append(append([]Shape(nil), FileTypes...), outline(), asterisk(), lightBulb(), replaceAll(), hexagon(), puzzle(), folders()), MoreFileTypes...)

func line(pts ...Point) Stroke { return Stroke{Pts: pts} }

func ring(c Point, r float64) Circle { return Circle{C: c, R: r} }

func dot(c Point, r float64) Circle { return Circle{C: c, R: r, Fill: true} }

func closed(pts ...Point) Stroke { return line(append(pts, pts[0])...) }

// arc is the ellipse (rx, ry) around c from angle a0 to a1 in degrees,
// clockwise on screen as the angle grows (0 is right, 90 is down).
func arc(c Point, rx, ry, a0, a1 float64) []Point {
	n := max(int(math.Abs(a1-a0)/15), 2)
	pts := make([]Point, n+1)
	for i := range pts {
		a := (a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi / 180
		pts[i] = Point{c.X + rx*math.Cos(a), c.Y + ry*math.Sin(a)}
	}
	return pts
}

// Letters of a monogram: capitals lw wide and from lt to lb high, the left
// edge at x.
const lw, lt, lb = 0.28, -0.3, 0.3

type letter func(x float64) []Stroke

// monogram is two capitals side by side.
func monogram(a, b letter) Shape {
	return Shape{Strokes: append(a(-0.37), b(0.09)...)}
}

func letterG(x float64) []Stroke {
	c := Point{x + lw/2, 0}
	pts := arc(c, lw/2, (lb-lt)/2, -45, -360)
	return []Stroke{line(append(pts, Point{c.X + 0.02, 0})...)}
}

func letterO(x float64) []Stroke {
	return []Stroke{line(arc(Point{x + lw/2, 0}, lw/2, (lb-lt)/2, 0, 360)...)}
}

func letterJ(x float64) []Stroke {
	r := lw / 2
	pts := append([]Point{{x + lw, lt}}, arc(Point{x + r, lb - r}, r, r, 0, 180)...)
	return []Stroke{line(pts...)}
}

func letterS(x float64) []Stroke {
	rx, ry := lw/2, (lb-lt)/4
	top := arc(Point{x + rx, lt + ry}, rx, ry, -25, -270)
	bottom := arc(Point{x + rx, lb - ry}, rx, ry, -90, 155)
	return []Stroke{line(append(top, bottom[1:]...)...)}
}

func letterT(x float64) []Stroke {
	return []Stroke{line(Point{x, lt}, Point{x + lw, lt}), line(Point{x + lw/2, lt}, Point{x + lw/2, lb})}
}

// bowl is the stem and bowl of a P or an R.
func bowl(x float64) []Point {
	r := (0 - lt) / 2
	pts := []Point{{x, lb}, {x, lt}, {x + lw - r, lt}}
	pts = append(pts, arc(Point{x + lw - r, lt + r}, r, r, -90, 90)...)
	return append(pts, Point{x, 0})
}

func letterP(x float64) []Stroke { return []Stroke{line(bowl(x)...)} }

func letterR(x float64) []Stroke {
	return []Stroke{line(bowl(x)...), line(Point{x + lw/2 - 0.02, 0}, Point{x + lw, lb})}
}

func letterY(x float64) []Stroke {
	mid := Point{x + lw/2, 0}
	return []Stroke{line(Point{x, lt}, mid, Point{x + lw, lt}), line(mid, Point{mid.X, lb})}
}

// markdown is M↓ in a box.
func markdown() Shape {
	return Shape{Strokes: []Stroke{
		closed(Point{-0.48, -0.32}, Point{0.48, -0.32}, Point{0.48, 0.32}, Point{-0.48, 0.32}),
		line(Point{-0.3, 0.14}, Point{-0.3, -0.14}, Point{-0.18, 0.01}, Point{-0.06, -0.14}, Point{-0.06, 0.14}),
		line(Point{0.2, -0.15}, Point{0.2, 0.13}),
		line(Point{0.09, 0.03}, Point{0.2, 0.14}, Point{0.31, 0.03}),
	}}
}

// mirror is pts flipped left to right.
func mirror(pts []Point) []Point {
	out := make([]Point, len(pts))
	for i, p := range pts {
		out[i] = Point{-p.X, p.Y}
	}
	return out
}

// braces is { }.
func braces() Shape {
	left := []Point{{-0.12, -0.42}, {-0.22, -0.4}, {-0.26, -0.32}, {-0.26, -0.1}, {-0.3, -0.03}, {-0.4, 0},
		{-0.3, 0.03}, {-0.26, 0.1}, {-0.26, 0.32}, {-0.22, 0.4}, {-0.12, 0.42}}
	return Shape{Strokes: []Stroke{line(left...), line(mirror(left)...)}}
}

// sliders is three sliders, each a line with its knob.
func sliders() Shape {
	var s Shape
	for i, knob := range []float64{-0.16, 0.18, -0.02} {
		y := -0.28 + 0.28*float64(i)
		s.Strokes = append(s.Strokes, line(Point{-0.42, y}, Point{0.42, y}))
		s.Circles = append(s.Circles, dot(Point{knob, y}, 0.11))
	}
	return s
}

// picture is a framed landscape: hills and a sun.
func picture() Shape {
	return Shape{
		Strokes: []Stroke{
			closed(Point{-0.45, -0.36}, Point{0.45, -0.36}, Point{0.45, 0.36}, Point{-0.45, 0.36}),
			line(Point{-0.45, 0.24}, Point{-0.16, -0.04}, Point{0.08, 0.2}, Point{0.2, 0.09}, Point{0.45, 0.32}),
		},
		Circles: []Circle{dot(Point{0.2, -0.15}, 0.08)},
	}
}

// containers is stacked containers on a hull.
func containers() Shape {
	box := func(x, y float64) Stroke {
		const d = 0.14
		return Stroke{Pts: []Point{{x, y}, {x + d, y}, {x + d, y + d}, {x, y + d}}, Fill: true}
	}
	return Shape{Strokes: []Stroke{
		box(-0.36, -0.12), box(-0.17, -0.12), box(0.02, -0.12),
		box(-0.17, -0.31), box(0.02, -0.31),
		line(Point{-0.44, 0.08}, Point{0.28, 0.08}, Point{0.38, -0.02}, Point{0.46, -0.06}),
		line(Point{-0.44, 0.08}, Point{-0.36, 0.24}, Point{-0.16, 0.36}, Point{0.08, 0.36}, Point{0.24, 0.26}, Point{0.33, 0.06}),
	}}
}

// hammer is a hammer, its head up and right.
func hammer() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.38, 0.42}, Point{0.12, -0.08}),
		{Pts: []Point{{0.395, -0.055}, {0.225, 0.115}, {-0.115, -0.225}, {0.055, -0.395}}, Fill: true},
	}}
}

// certificate is a page of lines with a seal at its corner.
func certificate() Shape {
	return Shape{
		Strokes: []Stroke{
			line(Point{-0.04, 0.42}, Point{-0.36, 0.42}, Point{-0.36, -0.44}, Point{0.24, -0.44}, Point{0.24, -0.06}),
			line(Point{-0.2, -0.26}, Point{0.08, -0.26}),
			line(Point{-0.2, -0.08}, Point{0.08, -0.08}),
			line(Point{-0.2, 0.1}, Point{-0.08, 0.1}),
		},
		Circles: []Circle{ring(Point{0.22, 0.24}, 0.2), dot(Point{0.22, 0.24}, 0.05)},
	}
}

// book is an open book.
func book() Shape {
	left := []Point{{0, -0.26}, {-0.18, -0.36}, {-0.46, -0.36}, {-0.46, 0.3}, {-0.18, 0.3}, {0, 0.38}}
	return Shape{Strokes: []Stroke{line(left...), line(mirror(left)...), line(Point{0, -0.26}, Point{0, 0.38})}}
}

// git is a branch in a diamond.
func git() Shape {
	return Shape{
		Strokes: []Stroke{
			closed(Point{0, -0.46}, Point{0.46, 0}, Point{0, 0.46}, Point{-0.46, 0}),
			line(Point{-0.24, -0.24}, Point{0.12, 0.12}),
			line(Point{-0.1, -0.1}, Point{-0.1, 0.17}),
		},
		Circles: []Circle{dot(Point{-0.1, -0.1}, 0.085), dot(Point{0.12, 0.12}, 0.085), dot(Point{-0.1, 0.17}, 0.085)},
	}
}

// text is a page of lines with its corner folded.
func text() Shape {
	return Shape{Strokes: []Stroke{
		closed(Point{-0.32, -0.45}, Point{0.1, -0.45}, Point{0.32, -0.23}, Point{0.32, 0.45}, Point{-0.32, 0.45}),
		line(Point{0.1, -0.45}, Point{0.1, -0.23}, Point{0.32, -0.23}),
		line(Point{-0.14, -0.1}, Point{0.14, -0.1}),
		line(Point{-0.14, 0.08}, Point{0.14, 0.08}),
		line(Point{-0.14, 0.26}, Point{0.04, 0.26}),
	}}
}

// outline is a short indented list: a bullet and a line, then two more a
// step in, as a document's outline or a file's definitions.
func outline() Shape {
	row := func(x, y, end float64) (Circle, Stroke) {
		return dot(Point{x, y}, 0.07), line(Point{x + 0.17, y}, Point{end, y})
	}
	var sh Shape
	for _, r := range [][3]float64{{-0.38, -0.3, 0.4}, {-0.18, 0, 0.4}, {-0.18, 0.3, 0.26}} {
		c, st := row(r[0], r[1], r[2])
		sh.Circles = append(sh.Circles, c)
		sh.Strokes = append(sh.Strokes, st)
	}
	return sh
}

// asterisk is eight rays from the center (✻), four strokes through it.
// lightBulb is a round bulb on a short neck and base.
func lightBulb() Shape {
	bulb := arc(Point{0, -0.14}, 0.26, 0.26, 140, 400)
	bulb = append(bulb, Point{0.12, 0.18}, Point{-0.12, 0.18})
	bulb = append([]Point{{-0.12, 0.18}}, bulb...)
	return Shape{Strokes: []Stroke{
		line(bulb...),
		line(Point{-0.11, 0.3}, Point{0.11, 0.3}),
		line(Point{-0.06, 0.42}, Point{0.06, 0.42}),
	}}
}

// replaceAll is two lines of text, an arrow down from beside them, and the
// bar it points into.
func replaceAll() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.42, -0.32}, Point{0.06, -0.32}),
		line(Point{-0.42, -0.1}, Point{0.06, -0.1}),
		line(Point{0.3, -0.4}, Point{0.3, 0.16}),
		line(Point{0.14, 0.02}, Point{0.3, 0.18}, Point{0.46, 0.02}),
		line(Point{-0.42, 0.38}, Point{0.46, 0.38}),
	}}
}

// hexagon is a regular hexagon's outline, a point at the top.
func hexagon() Shape {
	var pts []Point
	for i := range 6 {
		a := -math.Pi/2 + float64(i)*math.Pi/3
		pts = append(pts, Point{0.4 * math.Cos(a), 0.4 * math.Sin(a)})
	}
	return Shape{Strokes: []Stroke{closed(pts...)}}
}

// puzzle is a square piece with a round knob, on a neck, on its top edge
// and one on its right.
func puzzle() Shape {
	const left, right, top, bottom = -0.4, 0.2, -0.2, 0.4
	const r, lift, neck = 0.14, 0.1, 0.098 // the knob's radius, how far its centre stands off the edge, half its neck
	const tx, ry = -0.1, 0.1               // where on the edges the knobs sit
	pts := []Point{{left, top}, {tx - neck, top}}
	pts = append(pts, arc(Point{tx, top - lift}, r, r, 134, 406)...)
	pts = append(pts, Point{right, top}, Point{right, ry - neck})
	pts = append(pts, arc(Point{right + lift, ry}, r, r, 224, 496)...)
	pts = append(pts, Point{right, bottom}, Point{left, bottom})
	return Shape{Strokes: []Stroke{closed(pts...)}}
}

// folders is a folder in front, down and to the left, and the top and right
// edges of one behind it.
func folders() Shape {
	const left, right, top, bottom, step = -0.45, 0.3, -0.16, 0.38, 0.15
	front := closed(Point{left, top}, Point{-0.18, top}, Point{-0.09, top + 0.09},
		Point{right, top + 0.09}, Point{right, bottom}, Point{left, bottom})
	back := line(Point{left + step, top - step + 0.09}, Point{left + step, top - step},
		Point{-0.18 + step, top - step}, Point{-0.09 + step, top - step + 0.09},
		Point{right + step, top - step + 0.09}, Point{right + step, bottom - step}, Point{right, bottom - step})
	return Shape{Strokes: []Stroke{front, back}}
}

func asterisk() Shape {
	var sh Shape
	for i := range 4 {
		a := float64(i) * math.Pi / 4
		dx, dy := 0.42*math.Cos(a), 0.42*math.Sin(a)
		sh.Strokes = append(sh.Strokes, line(Point{-dx, -dy}, Point{dx, dy}))
	}
	return sh
}
