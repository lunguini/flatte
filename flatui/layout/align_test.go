package layout

import (
	"os"
	"strings"
	"testing"
)

func TestRowAlignPlacesChildrenVertically(t *testing.T) {
	row := func(a Align) Row {
		return Row{NodeBase: NodeBase{H: Fixed(5)}, Align: a, Children: []Node{
			Label{NodeBase: NodeBase{ID: "label"}, Text: "a"},
			Col{NodeBase: NodeBase{ID: "box", W: Fixed(2), H: Fixed(3)}},
			Col{NodeBase: NodeBase{ID: "grow", W: Fixed(2), H: Grow(1)}},
		}}
	}
	for _, c := range []struct {
		align      Align
		label, box Rect
	}{
		{AlignStretch, Rect{0, 0, 1, 5}, Rect{1, 0, 2, 3}},
		{AlignStart, Rect{0, 0, 1, 1}, Rect{1, 0, 2, 3}},
		{AlignCenter, Rect{0, 2, 1, 1}, Rect{1, 1, 2, 3}},
		{AlignEnd, Rect{0, 4, 1, 1}, Rect{1, 2, 2, 3}},
	} {
		r := Solve(row(c.align), 10, 5)
		if r["label"] != c.label || r["box"] != c.box || r["grow"] != (Rect{3, 0, 2, 5}) {
			t.Errorf("align %d: label %+v box %+v grow %+v; want %+v %+v and a whole-height grow", c.align, r["label"], r["box"], r["grow"], c.label, c.box)
		}
	}
}

func TestColAlignPlacesChildrenHorizontally(t *testing.T) {
	col := Col{NodeBase: NodeBase{W: Fixed(10)}, Align: AlignCenter, Children: []Node{
		Label{NodeBase: NodeBase{ID: "label"}, Text: "abcd"},
	}}
	if r := Solve(col, 10, 3); r["label"] != (Rect{3, 0, 4, 1}) {
		t.Fatalf("centered label %+v", r["label"])
	}
	col.Align = AlignEnd
	if r := Solve(col, 10, 3); r["label"] != (Rect{6, 0, 4, 1}) {
		t.Fatalf("end label %+v", r["label"])
	}
}

func TestAlignCentersInPoints(t *testing.T) {
	// A 17pt label beside a 32pt button, centered: 7.5pt above the label.
	m := scaledMetric(1)
	root := Row{NodeBase: NodeBase{H: Points(32)}, Align: AlignCenter, Children: []Node{
		Button{NodeBase: NodeBase{ID: "b", W: Points(32), H: Points(32)}, Icon: IconPlay, Label: "▶"},
		Label{NodeBase: NodeBase{ID: "l"}, Text: "Now"},
	}}
	s := LayoutScene(root, 200, 32, m.Metrics)
	if l := s.Rects["l"]; l.Y != 7.5 || l.H != 17 {
		t.Fatalf("label %+v, want y 7.5 h 17", l)
	}
	if b := s.Rects["b"]; b.Y != 0 || b.H != 32 {
		t.Fatalf("button %+v", b)
	}
}

func TestLabelAlignsEveryWrappedLineAndRichRun(t *testing.T) {
	label := Label{Text: "one two", Wrap: true, Align: AlignCenter}
	eqLines(t, frameLines(label, 6, 2), " one", " two")
	label.Align = AlignEnd
	eqLines(t, frameLines(label, 6, 2), "   one", "   two")

	label = Label{Wrap: true, Align: AlignCenter, Runs: []Run{{Text: "one "}, {Text: "two", Style: TextStyle{Bold: true}}}}
	eqLines(t, frameLines(label, 6, 2), " one", " two")
}

func TestLabelAlignmentTerminalGolden(t *testing.T) {
	root := Col{Children: []Node{
		Label{Text: "one two", Wrap: true, Align: AlignCenter},
		Label{Text: "one two", Wrap: true, Align: AlignEnd},
	}}
	got := strings.Join(frameLines(root, 6, 4), "\n") + "\n"
	want, err := os.ReadFile("testdata/label-alignment.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("terminal frame:\n%s\nwant:\n%s", got, want)
	}
}

func TestRunHitRectFollowsLabelAlignment(t *testing.T) {
	label := Label{
		NodeBase: NodeBase{ID: "label", W: Fixed(5)},
		Wrap:     true,
		Align:    AlignEnd,
		Runs:     []Run{{Text: "x "}, {Text: "link", ID: "link"}},
	}
	c := Compose(Row{Align: AlignStart, Children: []Node{label}}, 5, 2)
	if id, rect := c.HitTest(1, 1); id != "link" || rect != (Rect{X: 1, Y: 1, W: 4, H: 1}) {
		t.Fatalf("aligned run hit = %q %+v, want the right-aligned link", id, rect)
	}
}

func TestPointSceneAlignsTextAndRunHit(t *testing.T) {
	label := Label{
		NodeBase: NodeBase{ID: "label"},
		Align:    AlignEnd,
		Runs:     []Run{{Text: "x", ID: "run"}},
	}
	s := LayoutScene(label, 40, 16, testMetrics)
	op := s.Ops[0].(TextOp)
	if op.Align != AlignEnd {
		t.Fatalf("TextOp.Align = %v, want AlignEnd", op.Align)
	}
	if id, rect := s.HitTest(35, 8); id != "run" || rect != (PointRect{X: 32, W: 8, H: 16}) {
		t.Fatalf("right-aligned run hit = %q %+v, want its point glyph bounds", id, rect)
	}
}
