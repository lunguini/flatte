package layout

import "testing"

// Steps is a length in layout steps, as Pad and Gap are: a GUI reads it
// at its Metrics.Step, so density restyles it, both axes alike; a
// terminal reads a step as a cell, unless Cells says otherwise (a line
// where a window gives two steps, as a card's top and bottom inset).
func TestStepsSizes(t *testing.T) {
	root := Row{Children: []Node{
		&Spacer{NodeBase: NodeBase{ID: "a", W: Steps(2), H: Steps(2).Cells(1)}},
		&Spacer{NodeBase: NodeBase{ID: "b", W: Steps(-1), H: Steps(3)}},
		&Spacer{NodeBase: NodeBase{ID: "rest", W: Grow(1)}},
	}}
	cells := Solve(root, 40, 10)
	for id, want := range map[string]Rect{
		"a":    {X: 0, Y: 0, W: 2, H: 1},
		"b":    {X: 2, Y: 0, W: 0, H: 3},
		"rest": {X: 2, Y: 0, W: 38, H: 10},
	} {
		if got := cells[id]; got != want {
			t.Errorf("cells %s = %+v, want %+v", id, got, want)
		}
	}
	for _, step := range []float64{6, 8, 10} {
		m := testMetrics
		m.Step = step
		scene := LayoutScene(root, 320, 160, m)
		if got, want := scene.Rects["a"], (PointRect{W: 2 * step, H: 2 * step}); got != want {
			t.Errorf("step %v: a = %+v, want %+v", step, got, want)
		}
		if got := scene.Rects["b"].H; got != 3*step {
			t.Errorf("step %v: b height = %v, want %v", step, got, 3*step)
		}
	}
	if got := normalizeSize(Size{Kind: SizeSteps, Value: -2}); got != (Size{Kind: SizeSteps}) {
		t.Errorf("normalize = %+v", got)
	}
}
