package layout

import (
	"math"
	"testing"
)

func TestTextScaleReachesTheCellsOp(t *testing.T) {
	root := Text{String: "a\nb\nc", Scale: []float64{1, 2, 1.5}}
	scene := LayoutScene(root, 200, 100, Metrics{Column: 10, Line: 20})
	var got CellsOp
	for _, op := range scene.Ops {
		if c, ok := op.(CellsOp); ok {
			got = c
		}
	}
	if got.Scale == nil || got.Scale.At(1) != 2 || got.Scale.At(2) != 1.5 || got.Scale.At(3) != 1 {
		t.Fatalf("CellsOp scale = %v, want the Text's", got.Scale)
	}
	plain := LayoutScene(Text{String: "a"}, 200, 100, Metrics{Column: 10, Line: 20})
	for _, op := range plain.Ops {
		if c, ok := op.(CellsOp); ok && c.Scale != nil {
			t.Fatalf("unscaled Text carries scale %v", c.Scale)
		}
	}
	// A terminal is a cell grid at one size: Scale changes nothing there.
	scaled := Compose(Text{String: "ab", Scale: []float64{2}}, 10, 1).Frame
	if want := Compose(Text{String: "ab"}, 10, 1).Frame; scaled != want {
		t.Fatalf("Scale changed a terminal frame:\n%q\n%q", scaled, want)
	}
}

func TestCellsOpRowsFollowScale(t *testing.T) {
	op := CellsOp{Rect: PointRect{X: 5, Y: 7, W: 100, H: 80}, Scale: NewLineScale([]float64{1, 2, 0.5}, 0), Cols: 10, Lines: 4}
	cell := CellSize{Column: 10, Line: 20}
	// Row tops accumulate each line's own height; past the slice, lines are
	// one cell tall like an unscaled line.
	for _, tc := range []struct {
		y          int
		top, h, sc float64
	}{{0, 7, 20, 1}, {1, 27, 40, 2}, {2, 67, 10, 0.5}, {3, 77, 20, 1}} {
		top, h := op.Row(tc.y, cell)
		if top != tc.top || h != tc.h || op.ScaleAt(tc.y) != tc.sc {
			t.Errorf("row %d = %v,%v scale %v; want %v,%v %v", tc.y, top, h, op.ScaleAt(tc.y), tc.top, tc.h, tc.sc)
		}
	}
	// Bad scales (zero, negative, NaN, infinite) are one.
	for _, s := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if op := (CellsOp{Scale: NewLineScale([]float64{s}, 0)}); op.ScaleAt(0) != 1 {
			t.Errorf("scale %v treated as %v", s, op.ScaleAt(0))
		}
	}
	if NewLineScale([]float64{1, 1}, 0) != nil || NewLineScale(nil, 0) != nil || (*LineScale)(nil).At(3) != 1 {
		t.Fatal("an all-1 or empty scale is not the nil scale")
	}
}

func TestSceneExtraCaretsFollowScale(t *testing.T) {
	m := Metrics{Column: 10, Line: 20, Border: 10}
	root := Text{String: "abc\ndef\nghi", Scale: []float64{1, 2}, Caret: &Caret{X: 1, Y: 1}, Carets: []Caret{{X: 2, Y: 1}, {X: 0, Y: 2}}}
	scene := LayoutScene(root, 200, 100, m)
	var cells []PointRect
	for _, op := range scene.Ops {
		if c, ok := op.(CaretOp); ok {
			cells = append(cells, c.Cell)
		}
	}
	// A line at 2 is twice as tall, and its columns twice as wide.
	want := []PointRect{{X: 40, Y: 20, W: 20, H: 40}, {X: 0, Y: 60, W: 10, H: 20}}
	if len(cells) != len(want) || cells[0] != want[0] || cells[1] != want[1] {
		t.Fatalf("caret cells = %v, want %v", cells, want)
	}
	for _, op := range scene.Ops {
		if c, ok := op.(CellsOp); ok && (c.Caret == nil || *c.Caret != (Caret{X: 1, Y: 1})) {
			t.Fatalf("primary caret = %v", c.Caret)
		}
	}
}

// ScaleFrom keeps a gutter at size 1: the columns before it are base
// cells, centred in a taller line, and the scaled columns start after them.
func TestCellsOpScaleFromKeepsAGutter(t *testing.T) {
	op := CellsOp{Rect: PointRect{X: 5, Y: 7, W: 200, H: 100}, Scale: NewLineScale([]float64{2}, 3), Cols: 10, Lines: 2}
	cell := CellSize{Column: 10, Line: 20}
	for _, tc := range []struct {
		x, y  int
		want  PointRect
		scale float64
	}{
		{1, 0, PointRect{X: 15, Y: 17, W: 10, H: 20}, 1}, // the gutter: base size, centred
		{3, 0, PointRect{X: 35, Y: 7, W: 20, H: 40}, 2},  // the first scaled column
		{5, 0, PointRect{X: 75, Y: 7, W: 20, H: 40}, 2},
		{5, 1, PointRect{X: 55, Y: 47, W: 10, H: 20}, 1}, // an unscaled line below
	} {
		if got, s := op.Cell(tc.x, tc.y, cell); got != tc.want || s != tc.scale {
			t.Errorf("cell %d,%d = %+v at %v, want %+v at %v", tc.x, tc.y, got, s, tc.want, tc.scale)
		}
	}
	root := Text{String: "12 abc\n12 def", Scale: []float64{2}, ScaleFrom: 3, Carets: []Caret{{X: 4, Y: 0}}}
	scene := LayoutScene(root, 200, 100, Metrics{Column: 10, Line: 20})
	for _, o := range scene.Ops {
		if c, ok := o.(CaretOp); ok && c.Cell != (PointRect{X: 50, Y: 0, W: 20, H: 40}) {
			t.Errorf("caret after a gutter = %+v", c.Cell)
		}
	}
}

// Below puts a node under a line of the grid in a GUI: the line is followed
// by room as tall as the node, laid out across the grid from ScaleFrom;
// the lines after it move down, carets with them; it is clipped to the
// Text; a terminal ignores it.
func TestTextBelowLeavesRoomForANode(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	pic := Col{NodeBase: NodeBase{ID: "pic", W: Grow(1), H: Points(30)}}
	root := Text{String: "ab\ncd\nef", Below: map[int]Node{0: pic}, ScaleFrom: 2, Carets: []Caret{{X: 1, Y: 2}}}
	scene := LayoutScene(Col{Children: []Node{root}}, 200, 200, m)
	if got, want := scene.Rects["pic"], (PointRect{X: 20, Y: 20, W: 180, H: 30}); got != want {
		t.Errorf("node below line 0 = %+v, want %+v", got, want)
	}
	var cells CellsOp
	var carets []PointRect
	for _, op := range scene.Ops {
		switch o := op.(type) {
		case CellsOp:
			cells = o
		case CaretOp:
			carets = append(carets, o.Cell)
		}
	}
	if top, h := cells.Row(1, CellSize{Column: 10, Line: 20}); top != 50 || h != 20 {
		t.Errorf("line 1 at %v, %v; want 50, 20 (after the node)", top, h)
	}
	if len(carets) != 1 || carets[0] != (PointRect{X: 10, Y: 70, W: 10, H: 20}) {
		t.Errorf("caret on line 2 = %v, want at y 70", carets)
	}
	// A scaled line's room starts under its taller row.
	scaled := LayoutScene(Text{String: "ab\ncd", Scale: []float64{2}, Below: map[int]Node{0: pic}}, 200, 200, m)
	if got := scaled.Rects["pic"]; got.Y != 40 || got.X != 0 {
		t.Errorf("node below a scaled line = %+v, want at y 40", got)
	}
	// Clipped to the Text: a grid 40 points tall shows 20 of the node, and
	// only that part is hit.
	short := LayoutScene(Col{Children: []Node{Text{NodeBase: NodeBase{H: Points(40)}, String: "ab\ncd", Below: map[int]Node{0: pic}}}}, 200, 200, m)
	if id, _ := short.HitTest(50, 35); id != "pic" {
		t.Errorf("hit inside the visible node = %q", id)
	}
	if id, _ := short.HitTest(50, 45); id == "pic" {
		t.Error("the node is hit past the Text's bottom")
	}
	// A terminal draws the grid as if there were nothing below.
	plain := Compose(Text{String: "ab\ncd"}, 10, 3)
	if got := Compose(Text{String: "ab\ncd", Below: map[int]Node{0: pic}}, 10, 3); got.Frame != plain.Frame || len(got.Rects) != len(plain.Rects) {
		t.Errorf("Below changed a terminal frame: %q %v", got.Frame, got.Rects)
	}
}
