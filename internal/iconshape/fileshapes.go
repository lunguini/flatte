package iconshape

import "math"

// MoreFileTypes are a tree's two folders, the file-type marks after
// FileTypes and a tree's actions, in the order of layout's IconFolderClosed through IconTarget.
var MoreFileTypes = []Shape{
	folderClosed(), folderOpen(),
	vue(), single(letterS), astro(), react(), code(), hash(), database(), cup(),
	single(letterK), single(letterC), monogram(letterC, plus), monogram(letterC, sharp), gem(),
	monogram(letterP, letterH), monogram(letterS, letterW), lock(), key(), font(), flask(),
	expandAll(), collapseAll(), target(),
}

func filled(pts ...Point) Stroke { return Stroke{Pts: pts, Fill: true} }

// single is one capital, as tall as the box allows.
func single(l letter) Shape {
	const grow = 1.4
	var sh Shape
	for _, st := range l(-lw / 2) {
		pts := make([]Point, len(st.Pts))
		for i, p := range st.Pts {
			pts[i] = Point{p.X * grow, p.Y * grow}
		}
		sh.Strokes = append(sh.Strokes, Stroke{Pts: pts, Fill: st.Fill})
	}
	return sh
}

func letterC(x float64) []Stroke {
	return []Stroke{line(arc(Point{x + lw/2, 0}, lw/2, (lb-lt)/2, -45, -315)...)}
}

func letterH(x float64) []Stroke {
	return []Stroke{line(Point{x, lt}, Point{x, lb}), line(Point{x + lw, lt}, Point{x + lw, lb}), line(Point{x, 0}, Point{x + lw, 0})}
}

func letterK(x float64) []Stroke {
	return []Stroke{line(Point{x, lt}, Point{x, lb}), line(Point{x + lw, lt}, Point{x, 0.04}), line(Point{x + 0.09, -0.05}, Point{x + lw, lb})}
}

// letterW stands a little wider than the other capitals.
func letterW(x float64) []Stroke {
	const w = lw + 0.08
	x -= 0.02
	return []Stroke{line(Point{x, lt}, Point{x + w/4, lb}, Point{x + w/2, -0.06}, Point{x + w*3/4, lb}, Point{x + w, lt})}
}

func plus(x float64) []Stroke {
	c := x + lw/2
	return []Stroke{line(Point{x, 0}, Point{x + lw, 0}), line(Point{c, -lw / 2}, Point{c, lw / 2})}
}

func sharp(x float64) []Stroke {
	return []Stroke{
		line(Point{x + 0.07, -0.18}, Point{x + 0.07, 0.18}), line(Point{x + lw - 0.07, -0.18}, Point{x + lw - 0.07, 0.18}),
		line(Point{x - 0.02, -0.08}, Point{x + lw + 0.02, -0.08}), line(Point{x - 0.02, 0.08}, Point{x + lw + 0.02, 0.08}),
	}
}

// folderClosed is a filled folder with its tab.
func folderClosed() Shape {
	return Shape{Strokes: []Stroke{filled(Point{-0.46, -0.36}, Point{-0.12, -0.36}, Point{-0.02, -0.24}, Point{0.46, -0.24}, Point{0.46, 0.36}, Point{-0.46, 0.36})}}
}

// folderOpen is a folder's outline with its filled front leaning out.
func folderOpen() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.42, 0.3}, Point{-0.42, -0.32}, Point{-0.14, -0.32}, Point{-0.04, -0.21}, Point{0.34, -0.21}, Point{0.34, -0.06}),
		filled(Point{-0.27, -0.06}, Point{0.48, -0.06}, Point{0.34, 0.36}, Point{-0.44, 0.36}),
	}}
}

// vue is a V within a V.
func vue() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.46, -0.36}, Point{0, 0.4}, Point{0.46, -0.36}),
		line(Point{-0.2, -0.36}, Point{0, -0.02}, Point{0.2, -0.36}),
	}}
}

// astro is an A whose bar is a spark under it.
func astro() Shape {
	return Shape{
		Strokes: []Stroke{line(Point{-0.32, 0.24}, Point{0, -0.44}, Point{0.32, 0.24})},
		Circles: []Circle{dot(Point{0, 0.3}, 0.12)},
	}
}

// react is three orbits around a dot.
func react() Shape {
	sh := Shape{Circles: []Circle{dot(Point{}, 0.09)}}
	for i := range 3 {
		turn := float64(i) * math.Pi / 3
		c, s := math.Cos(turn), math.Sin(turn)
		pts := arc(Point{}, 0.46, 0.17, 0, 360)
		for j, p := range pts {
			pts[j] = Point{p.X*c - p.Y*s, p.X*s + p.Y*c}
		}
		sh.Strokes = append(sh.Strokes, line(pts...))
	}
	return sh
}

// code is </>.
func code() Shape {
	left := []Point{{-0.24, -0.24}, {-0.46, 0}, {-0.24, 0.24}}
	return Shape{Strokes: []Stroke{line(left...), line(mirror(left)...), line(Point{0.08, -0.32}, Point{-0.08, 0.32})}}
}

// hash is a leaning #.
func hash() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.1, -0.4}, Point{-0.22, 0.4}), line(Point{0.22, -0.4}, Point{0.1, 0.4}),
		line(Point{-0.36, -0.15}, Point{0.4, -0.15}), line(Point{-0.4, 0.15}, Point{0.36, 0.15}),
	}}
}

// database is a cylinder of two bands.
func database() Shape {
	const rx, ry, top, bottom = 0.36, 0.12, -0.32, 0.32
	side := append([]Point{{-rx, top}}, arc(Point{0, bottom}, rx, ry, 180, 0)...)
	return Shape{Strokes: []Stroke{
		line(arc(Point{0, top}, rx, ry, 0, 360)...),
		line(append(side, Point{rx, top})...),
		line(arc(Point{0, 0}, rx, ry, 180, 0)...),
	}}
}

// cup is a steaming cup on its saucer.
func cup() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.34, -0.1}, Point{0.2, -0.1}, Point{0.2, 0.1}, Point{0.08, 0.26}, Point{-0.22, 0.26}, Point{-0.34, 0.1}, Point{-0.34, -0.1}),
		line(arc(Point{0.22, 0.02}, 0.18, 0.12, -90, 90)...),
		line(Point{-0.4, 0.42}, Point{0.28, 0.42}),
		line(Point{-0.18, -0.44}, Point{-0.13, -0.36}, Point{-0.18, -0.28}), line(Point{0.04, -0.44}, Point{0.09, -0.36}, Point{0.04, -0.28}),
	}}
}

// gem is a cut stone.
func gem() Shape {
	return Shape{Strokes: []Stroke{
		closed(Point{-0.26, -0.36}, Point{0.26, -0.36}, Point{0.46, -0.1}, Point{0, 0.42}, Point{-0.46, -0.1}),
		line(Point{-0.46, -0.1}, Point{0.46, -0.1}),
		line(Point{-0.17, -0.1}, Point{0, 0.42}, Point{0.17, -0.1}),
	}}
}

// lock is a closed padlock.
func lock() Shape {
	shackle := append([]Point{{-0.2, -0.04}}, arc(Point{0, -0.24}, 0.2, 0.2, 180, 360)...)
	return Shape{Strokes: []Stroke{
		line(append(shackle, Point{0.2, -0.04})...),
		filled(Point{-0.34, -0.06}, Point{0.34, -0.06}, Point{0.34, 0.42}, Point{-0.34, 0.42}),
	}}
}

// key is a key, its bow up and left.
func key() Shape {
	return Shape{
		Strokes: []Stroke{line(Point{-0.04, -0.04}, Point{0.4, 0.4}), line(Point{0.2, 0.2}, Point{0.34, 0.06}), line(Point{0.36, 0.36}, Point{0.46, 0.26})},
		Circles: []Circle{ring(Point{-0.2, -0.2}, 0.27)},
	}
}

// font is Aa.
func font() Shape {
	return Shape{
		Strokes: []Stroke{
			line(Point{-0.46, 0.3}, Point{-0.22, -0.34}, Point{0.02, 0.3}), line(Point{-0.38, 0.1}, Point{-0.06, 0.1}),
			line(Point{0.42, -0.1}, Point{0.42, 0.3}),
		},
		Circles: []Circle{ring(Point{0.27, 0.11}, 0.21)},
	}
}

// flask is a laboratory flask, part full.
func flask() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.2, -0.43}, Point{0.2, -0.43}),
		line(Point{-0.11, -0.43}, Point{-0.11, -0.12}, Point{-0.38, 0.34}, Point{-0.32, 0.43}, Point{0.32, 0.43}, Point{0.38, 0.34}, Point{0.11, -0.12}, Point{0.11, -0.43}),
		filled(Point{-0.2, 0.12}, Point{0.2, 0.12}, Point{0.34, 0.38}, Point{-0.34, 0.38}),
	}}
}

// expandAll is two chevrons pointing apart, up and down.
func expandAll() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.26, -0.14}, Point{0, -0.4}, Point{0.26, -0.14}),
		line(Point{-0.26, 0.14}, Point{0, 0.4}, Point{0.26, 0.14}),
	}}
}

// collapseAll is two chevrons pointing at each other.
func collapseAll() Shape {
	return Shape{Strokes: []Stroke{
		line(Point{-0.26, -0.38}, Point{0, -0.12}, Point{0.26, -0.38}),
		line(Point{-0.26, 0.38}, Point{0, 0.12}, Point{0.26, 0.38}),
	}}
}

// target is a ring with a mark at each side and a dot in it.
func target() Shape {
	return Shape{
		Strokes: []Stroke{
			line(Point{0, -0.46}, Point{0, -0.24}), line(Point{0, 0.24}, Point{0, 0.46}),
			line(Point{-0.46, 0}, Point{-0.24, 0}), line(Point{0.24, 0}, Point{0.46, 0}),
		},
		Circles: []Circle{ring(Point{}, 0.38), dot(Point{}, 0.07)},
	}
}
