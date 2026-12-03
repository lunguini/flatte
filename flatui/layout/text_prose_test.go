package layout

import (
	"strings"
	"testing"
)

func proseOp(t *testing.T, root Text, m Metrics) (CellsOp, []PointRect) {
	t.Helper()
	scene := LayoutScene(root, 200, 100, m)
	var op CellsOp
	var carets []PointRect
	found := false
	for _, o := range scene.Ops {
		switch o := o.(type) {
		case CellsOp:
			op, found = o, true
		case CaretOp:
			carets = append(carets, o.Cell)
		}
	}
	if !found {
		t.Fatal("no CellsOp")
	}
	return op, carets
}

// A prose line places its columns from ScaleFrom at the points X gives;
// the gutter stays base cells, columns past X follow at the cell width,
// and other lines are untouched.
func TestProseLinePlacesColumns(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	cell := CellSize{Column: 10, Line: 20}
	root := Text{String: "12abc\n12abc", ScaleFrom: 2, Prose: []ProseLine{{X: []float64{0, 4, 12, 15}, Code: [][2]int{{1, 2}}}}}
	op, _ := proseOp(t, root, m)
	for _, tc := range []struct {
		x, y int
		want PointRect
	}{
		{0, 0, PointRect{X: 0, Y: 0, W: 10, H: 20}},  // gutter
		{2, 0, PointRect{X: 20, Y: 0, W: 4, H: 20}},  // X[0]..X[1]
		{3, 0, PointRect{X: 24, Y: 0, W: 8, H: 20}},  // X[1]..X[2]
		{4, 0, PointRect{X: 32, Y: 0, W: 3, H: 20}},  // X[2]..X[3]
		{5, 0, PointRect{X: 35, Y: 0, W: 10, H: 20}}, // past X: a cell on
		{6, 0, PointRect{X: 45, Y: 0, W: 10, H: 20}},
		{3, 1, PointRect{X: 30, Y: 20, W: 10, H: 20}}, // not prose
	} {
		if got, s := op.Cell(tc.x, tc.y, cell); got != tc.want || s != 1 {
			t.Errorf("cell (%d,%d) = %v %v, want %v", tc.x, tc.y, got, s, tc.want)
		}
	}
	if !op.Prose(0) || op.Prose(1) || op.ScaleFrom() != 2 {
		t.Fatalf("prose lines %v %v from %d", op.Prose(0), op.Prose(1), op.ScaleFrom())
	}
	for x, want := range []bool{false, false, true, false, true, true} {
		if op.InProse(x, 0) != want {
			t.Errorf("InProse(%d) = %v", x, !want)
		}
	}
	if op.InProse(3, 1) {
		t.Error("a plain line in prose")
	}
}

// A prose line on a scaled line is as tall as its scale; past X its
// columns are the scaled cell's width.
func TestProseLineFollowsScale(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	root := Text{String: "ab\nab", Scale: []float64{2}, Prose: []ProseLine{{X: []float64{0, 13}}}}
	op, _ := proseOp(t, root, m)
	cell := CellSize{Column: 10, Line: 20}
	if got, s := op.Cell(1, 0, cell); got != (PointRect{X: 13, Y: 0, W: 20, H: 40}) || s != 2 {
		t.Fatalf("past X on a line at 2: %v %v", got, s)
	}
	if top, _ := op.Row(1, cell); top != 40 {
		t.Fatalf("next line at %v", top)
	}
}

// Carets on a prose line sit at its columns' points.
func TestProseLineCarets(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	root := Text{String: "abc\nabc", Prose: []ProseLine{{X: []float64{0, 5, 9, 16}}}, Caret: &Caret{X: 2, Y: 0}, Carets: []Caret{{X: 3, Y: 0}}}
	op, carets := proseOp(t, root, m)
	if at, _ := op.Cell(op.Caret.X, op.Caret.Y, CellSize{Column: 10, Line: 20}); at.X != 9 {
		t.Fatalf("caret at %v", at)
	}
	if len(carets) != 1 || carets[0].X != 16 {
		t.Fatalf("extra carets %v", carets)
	}
}

// Without a prose line (none, or an empty X), the grid has no line scale;
// a terminal ignores Prose.
func TestProseLineOff(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	op, _ := proseOp(t, Text{String: "ab", Prose: []ProseLine{{}}}, m)
	if op.Scale != nil || op.Prose(0) {
		t.Fatalf("an empty prose line: %v", op.Scale)
	}
	if got, want := Compose(Text{String: "ab", Prose: []ProseLine{{X: []float64{0, 1, 2}}}}, 10, 1).Frame, Compose(Text{String: "ab"}, 10, 1).Frame; got != want {
		t.Fatalf("Prose changed a terminal frame:\n%q\n%q", got, want)
	}
}

// A prose line may hold more columns than the rect has cells: the grid
// takes its widest line's columns, so none is cut off.
func TestProseGridHoldsWideLines(t *testing.T) {
	m := Metrics{Column: 10, Line: 20}
	line := "iiiiiiiiiiiiiiiiiiiiiiiiiiiiii" // 30 columns in a 100-point (10-cell) rect
	xs := make([]float64, len(line)+1)
	for i := range xs {
		xs[i] = float64(i) * 3
	}
	scene := LayoutScene(Text{NodeBase: NodeBase{W: Points(100), H: Points(40)}, String: line + "\nab", Prose: []ProseLine{{X: xs}}}, 200, 100, m)
	for _, o := range scene.Ops {
		if op, ok := o.(CellsOp); ok {
			if op.Cols != 30 || !strings.Contains(op.Content, line) {
				t.Fatalf("grid %d columns, content %q", op.Cols, op.Content)
			}
			return
		}
	}
	t.Fatal("no CellsOp")
}
