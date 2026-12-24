package layout

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// scaledMetric is a GUI-style metric scaled by k: 7.5pt columns, 17pt
// lines, 8pt steps, a 1pt border, and Labels measured proportionally (0.8
// of a column per rune), not as cells.
func scaledMetric(k float64) pointMetric {
	col := 7.5 * k
	return pointMetric{Metrics: Metrics{
		Column: col, Line: 17 * k, Step: 8 * k, Border: k,
		MeasureText: func(text string, _ TextStyle, maxWidth float64) (float64, float64) {
			return measureWords(text, 0.8*col, 17*k, maxWidth)
		},
	}}
}

// measureWords measures text at advance points per rune and lineH per
// line, wrapping greedily by words at maxWidth (> 0), words wider than it
// on their own line — a stand-in for a font's word wrapping.
func measureWords(text string, advance, lineH, maxWidth float64) (w, h float64) {
	lines := 0
	for _, para := range strings.Split(text, "\n") {
		lineW := 0.0
		lines++
		for i, word := range strings.Split(para, " ") {
			ww := advance * float64(utf8.RuneCountInString(word))
			if i > 0 {
				if maxWidth > 0 && lineW+advance+ww > maxWidth {
					w, lineW = max(w, lineW), ww
					lines++
					continue
				}
				ww += advance
			}
			lineW += ww
		}
		w = max(w, lineW)
	}
	return w, float64(lines) * lineH
}

var pt = scaledMetric(1)

func TestPointsAspectImageUsesSolvedWidthAndHeightCap(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 2))
	aspect := func(nb NodeBase) Image {
		return Image{NodeBase: nb, Source: src, Aspect: true}
	}
	imageNode := aspect(NodeBase{ID: "image", W: Grow(1)})
	root := Col{Children: []Node{imageNode}}
	if got := solvePoints(root, 300, 500)["image"]; got.W != 300 || got.H != 150 {
		t.Fatalf("aspect image = %+v, want 300×150 from its solved width", got)
	}

	imageNode.H = Auto().AtMost(120)
	root.Children[0] = imageNode
	if got := solvePoints(root, 300, 500)["image"]; got.W != 300 || got.H != 120 {
		t.Fatalf("capped aspect image = %+v, want 300×120", got)
	}

	// Padding and a border come out of the width first, and go back on top:
	// a step is 8pt and a border 1pt in pt.
	padded := aspect(NodeBase{ID: "image", W: Grow(1), Pad: 1, Bordered: true})
	if got := solvePoints(Col{Children: []Node{padded}}, 300, 500)["image"]; got.W != 300 || got.H != 159 {
		t.Errorf("padded aspect image = %+v, want 300×159: (300-18)/2 plus 18", got)
	}
	// A Row measures the image at the width distribution gives it, after the
	// Fixed sibling's 10 columns (75pt).
	row := Col{Children: []Node{Row{Children: []Node{
		aspect(NodeBase{ID: "image", W: Grow(1)}),
		Label{NodeBase: NodeBase{W: Fixed(10)}, Text: "side"},
	}}}}
	if got := solvePoints(row, 400, 500)["image"]; got.W != 325 || got.H != 162.5 {
		t.Errorf("row aspect image = %+v, want 325×162.5", got)
	}
	// A Col inside a Row takes the Row's width, and is as tall as the picture.
	nested := Col{Children: []Node{Row{Children: []Node{Col{NodeBase: NodeBase{ID: "col", W: Grow(1)}, Children: []Node{
		aspect(NodeBase{ID: "image", W: Grow(1)}),
	}}}}}}
	if got := solvePoints(nested, 400, 500); got["image"] != (rect[float64]{W: 400, H: 200}) || got["col"] != (rect[float64]{W: 400, H: 200}) {
		t.Errorf("nested aspect image = %+v in col %+v, want 400×200", got["image"], got["col"])
	}
	// A Fit's fallback (a picture narrower than its natural size) is measured
	// at the width it falls back to.
	fitted := Fit{Preferred: aspect(NodeBase{ID: "preferred", W: Points(400)}), Fallback: aspect(NodeBase{ID: "image", W: Grow(1), H: Auto().AtMost(120)})}
	if got := solvePoints(Col{Children: []Node{fitted}}, 300, 500)["image"]; got.W != 300 || got.H != 120 {
		t.Errorf("fit fallback aspect image = %+v, want 300×120", got)
	}
	// A terminal-only Cells hint leaves the height Auto for a GUI.
	hinted := aspect(NodeBase{ID: "image", W: Grow(1), H: Auto().Cells(1)})
	if got := solvePoints(Col{Children: []Node{hinted}}, 300, 500)["image"]; got.H != 150 {
		t.Errorf("hinted aspect image = %+v, want 150pt: Cells is a terminal length", got)
	}
}

func solvePoints(root Node, w, h float64) map[string]rect[float64] {
	return solveTree[float64](pt, root, w, h, nil).rects
}

func TestPointsFixedColumnsAndSteps(t *testing.T) {
	root := Row{NodeBase: NodeBase{Pad: 1, Gap: 2}, Children: []Node{
		Text{NodeBase: NodeBase{ID: "side", W: Fixed(10)}, String: "x"},
		Text{NodeBase: NodeBase{ID: "main", W: Grow(1)}, String: "y"},
	}}
	r := solvePoints(root, 400, 200)
	// Pad is one 8pt step; Fixed(10) is ten 7.5pt columns; Gap two steps.
	if got := r["side"]; got != (rect[float64]{8, 8, 75, 184}) {
		t.Errorf("side = %+v", got)
	}
	if got := r["main"]; got != (rect[float64]{8 + 75 + 16, 8, 400 - 16 - 75 - 16, 184}) {
		t.Errorf("main = %+v", got)
	}
}

func TestPointsGrowSharesAreExact(t *testing.T) {
	root := Col{Children: []Node{
		Text{NodeBase: NodeBase{ID: "a", H: Grow(1)}},
		Text{NodeBase: NodeBase{ID: "b", H: Grow(2)}},
		Text{NodeBase: NodeBase{ID: "c", H: Grow(4)}},
	}}
	r := solvePoints(root, 100, 100)
	// Cells would floor and hand out a remainder; points split exactly.
	want := []float64{100.0 / 7, 200.0 / 7, 400.0 / 7}
	y := 0.0
	for i, id := range []string{"a", "b", "c"} {
		got := r[id]
		if math.Abs(got.H-want[i]) > 1e-9 || math.Abs(got.Y-y) > 1e-9 {
			t.Errorf("%s = %+v, want y %.4f h %.4f", id, got, y, want[i])
		}
		y += want[i]
	}
}

func TestPointsBorderAndMeasuredLabel(t *testing.T) {
	root := Row{Children: []Node{
		Col{NodeBase: NodeBase{ID: "card", Bordered: true}, Children: []Node{
			Label{NodeBase: NodeBase{ID: "l"}, Text: "hello"},
		}},
		NewSpacer(),
	}}
	r := solvePoints(root, 300, 100)
	// The card's width is the label's measured width (0.8×5 columns) plus
	// two 1pt borders — not a whole number of cells.
	if got := r["card"].W; math.Abs(got-(0.8*7.5*5+2)) > 1e-9 {
		t.Errorf("card width = %v", got)
	}
	if got := r["l"]; got.X != 1 || got.Y != 1 {
		t.Errorf("label origin = %+v, want inside the 1pt border", got)
	}
}

func TestPointsScrollOffsetIsInLines(t *testing.T) {
	root := Scroll{NodeBase: NodeBase{ID: "s"}, OffsetY: 2, Child: Col{NodeBase: NodeBase{ID: "content"}, Children: []Node{
		Text{NodeBase: NodeBase{H: Fixed(10)}},
	}}}
	r := solvePoints(root, 100, 51)
	if got := r["content"]; got.Y != -34 || got.H != 170 {
		t.Errorf("content = %+v, want y -34 (two 17pt lines), h 170", got)
	}
	// Past the end clamps to content - window, in points.
	root.OffsetY = 100
	if got := solvePoints(root, 100, 51)["content"].Y; got != -(170 - 51) {
		t.Errorf("clamped content y = %v", got)
	}
}

func TestPointsOverlayCentredFractionally(t *testing.T) {
	root := Col{Children: []Node{
		Text{NodeBase: NodeBase{ID: "modal", Overlay: true, W: Fixed(5), H: Fixed(1)}},
	}}
	if got := solvePoints(root, 100, 50)["modal"]; got != (rect[float64]{31.25, 16.5, 37.5, 17}) {
		t.Errorf("modal = %+v", got)
	}
}

// TestPointsCorpusInvariants: every generated tree solves to finite,
// non-negative geometry whose hit areas stay inside the frame.
func TestPointsCorpusInvariants(t *testing.T) {
	for i := range corpusTrees {
		rng := rand.New(rand.NewPCG(uint64(i), 0x5eed))
		root := (&treeGen{rng: rng}).node(0)
		w, h := 1+rng.Float64()*500, 1+rng.Float64()*300
		s := solveTree[float64](pt, root, w, h, nil)
		for id, r := range s.rects {
			for _, v := range []float64{r.X, r.Y, r.W, r.H} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("tree %d: %s = %+v is not finite", i, id, r)
				}
			}
			if r.W < 0 || r.H < 0 {
				t.Fatalf("tree %d: %s = %+v has a negative size", i, id, r)
			}
		}
		for _, hit := range s.hits {
			a := hit.area
			if a.W > 0 && a.H > 0 && (a.X < 0 || a.Y < 0 || a.X+a.W > w+1e-9 || a.Y+a.H > h+1e-9) {
				t.Fatalf("tree %d: hit %q area %+v escapes the %vx%v frame", i, hit.id, a, w, h)
			}
		}
	}
}

// TestPointsHomogeneous: scaling every metric and the frame by k scales
// every rect by k. A hidden integer assumption (flooring, a +1, a cell
// constant) breaks this.
func TestPointsHomogeneous(t *testing.T) {
	const k = 2.5
	scaled := scaledMetric(k)
	for i := range corpusTrees {
		rng := rand.New(rand.NewPCG(uint64(i), 0x5eed))
		root := (&treeGen{rng: rng}).node(0)
		w, h := 1+rng.Float64()*500, 1+rng.Float64()*300
		base := solveTree[float64](pt, root, w, h, nil).rects
		big := solveTree[float64](scaled, root, w*k, h*k, nil).rects
		for id, r := range base {
			b := big[id]
			for j, pair := range [][2]float64{{r.X, b.X}, {r.Y, b.Y}, {r.W, b.W}, {r.H, b.H}} {
				if d := math.Abs(pair[0]*k - pair[1]); d > 1e-6*max(1, math.Abs(pair[1])) {
					t.Fatalf("tree %d: %s field %d: %v×%v = %v, scaled solve %v", i, id, j, pair[0], k, pair[0]*k, pair[1])
				}
			}
		}
	}
}

// holdsWrapped reports a wrapping Label in n's layout.
func holdsWrapped(n Node) bool {
	if _, ok := wrapping(n); ok {
		return true
	}
	c, ok := n.(childContainer)
	return ok && slices.ContainsFunc(c.GetChildren(), func(c Node) bool { return !isOverlay(c) && holdsWrapped(c) })
}

// TestPointsHomogeneousWithWrapping: the homogeneity property over trees
// with wrapping Labels — wrapping (measured at each node's width) must not
// introduce an integer assumption either. k is 2 so scaling is exact in
// floating point and line breaks cannot flip at a boundary.
func TestPointsHomogeneousWithWrapping(t *testing.T) {
	const k = 2
	scaled := scaledMetric(k)
	wrapped := 0
	for i := range corpusTrees {
		rng := rand.New(rand.NewPCG(uint64(i), 0x3a9))
		g := &treeGen{rng: rng, wrap: true}
		root := g.node(0)
		if holdsWrapped(root) {
			wrapped++
		}
		w, h := 1+rng.Float64()*500, 1+rng.Float64()*300
		base := solveTree[float64](pt, root, w, h, nil).rects
		big := solveTree[float64](scaled, root, w*k, h*k, nil).rects
		for id, r := range base {
			b := big[id]
			for j, pair := range [][2]float64{{r.X, b.X}, {r.Y, b.Y}, {r.W, b.W}, {r.H, b.H}} {
				if d := math.Abs(pair[0]*k - pair[1]); d > 1e-6*max(1, math.Abs(pair[1])) {
					t.Fatalf("tree %d: %s field %d: %v×%v = %v, scaled solve %v", i, id, j, pair[0], k, pair[0]*k, pair[1])
				}
			}
		}
	}
	if wrapped < corpusTrees/4 {
		t.Fatalf("only %d of %d trees wrap; the property is not exercised", wrapped, corpusTrees)
	}
}

// TestWrappingSolveMatchesCompose: in cells, the geometry-only solve and
// the painting walk agree on every rect of trees with wrapping Labels.
func TestWrappingSolveMatchesCompose(t *testing.T) {
	for i := range corpusTrees {
		rng := rand.New(rand.NewPCG(uint64(i), 0x3a9))
		root := (&treeGen{rng: rng, wrap: true}).node(0)
		w, h := 1+rng.IntN(60), 1+rng.IntN(30)
		if c, s := Compose(root, w, h).Rects, Solve(root, w, h); fmt.Sprint(c) != fmt.Sprint(s) {
			t.Fatalf("tree %d: Solve %v, Compose %v", i, s, c)
		}
	}
}
