package layout

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// In points a bordered overlay is pulled toward its anchor so its drawn
// border (the band's middle) sits anchorGap below the anchor and lines up
// with its left edge; cells keep the border at the overlay's edge.
func TestBorderedOverlayHugsItsAnchor(t *testing.T) {
	root := func(border BorderKind) Node {
		return Col{Children: []Node{
			Row{NodeBase: NodeBase{Pad: 2}, Children: []Node{Button{NodeBase: NodeBase{ID: "open"}, Label: "Open"}, NewSpacer()}},
			Col{NodeBase: NodeBase{ID: "pop", Overlay: true, Anchor: "open", W: Fixed(20), Box: Box{Border: border}}, Children: []Node{Label{Text: "item"}}},
		}}
	}
	m := Metrics{Column: 8, Line: 16, Step: 8, Border: 12, DefaultPadding: true}
	s := LayoutScene(root(BorderRounded), 400, 300, m)
	a, p := s.Rects["open"], s.Rects["pop"]
	if got, want := p.Y+m.Border/2, a.Y+a.H+anchorGap; got != want {
		t.Errorf("border drawn at y %v, want %v (anchor bottom %v + gap)", got, want, a.Y+a.H)
	}
	if got := p.X + m.Border/2; got != a.X {
		t.Errorf("border drawn at x %v, want the anchor's %v", got, a.X)
	}
	// Without a border nothing is pulled.
	s = LayoutScene(root(BorderNone), 400, 300, m)
	if a, p := s.Rects["open"], s.Rects["pop"]; p.Y != a.Y+a.H || p.X != a.X {
		t.Errorf("borderless overlay moved: %+v under %+v", p, a)
	}
	// Cells: just below, left-aligned, as before.
	c := Compose(root(BorderRounded), 60, 20)
	if a, p := c.Rects["open"], c.Rects["pop"]; p.Y != a.Y+a.H || p.X != a.X {
		t.Errorf("cells: %+v under %+v", p, a)
	}
}

// At places an overlay at a point: from the frame's top-left, or from its
// Anchor's, in columns and lines (fractional in points, rounded down in
// cells), kept inside the frame and never pulled toward the anchor.
func TestOverlayAtPoint(t *testing.T) {
	root := func(anchor string, at Point, border BorderKind) Node {
		return Col{Children: []Node{
			Row{NodeBase: NodeBase{Pad: 2, H: Fixed(6)}, Children: []Node{NewSpacer(), Col{NodeBase: NodeBase{ID: "pane", W: Fixed(20), H: Fixed(4)}}}},
			Col{NodeBase: NodeBase{ID: "ghost", Overlay: true, Anchor: anchor, At: &at, W: Fixed(10), H: Fixed(2), NoPadding: true, Box: Box{Border: border}}},
		}}
	}
	m := Metrics{Column: 8, Line: 16, Step: 8, Border: 12, DefaultPadding: true}
	near := func(got, want PointRect) bool {
		return math.Abs(got.X-want.X) < 1e-9 && math.Abs(got.Y-want.Y) < 1e-9 && got.W == want.W && got.H == want.H
	}

	s := LayoutScene(root("", Point{X: 3.5, Y: 2.25}, BorderNone), 400, 300, m)
	if got, want := s.Rects["ghost"], (PointRect{X: 28, Y: 36, W: 80, H: 32}); !near(got, want) {
		t.Errorf("from the frame: %+v, want %+v", got, want)
	}
	c := Compose(root("", Point{X: 3.5, Y: 2.25}, BorderNone), 60, 20)
	if got, want := c.Rects["ghost"], (Rect{X: 3, Y: 2, W: 10, H: 2}); got != want {
		t.Errorf("cells from the frame: %+v, want %+v", got, want)
	}

	// From the anchor's top-left, a bordered layer included: no pull.
	s = LayoutScene(root("pane", Point{X: 1, Y: 0.5}, BorderRounded), 400, 300, m)
	a := s.Rects["pane"]
	if got, want := s.Rects["ghost"], (PointRect{X: a.X + 8, Y: a.Y + 8, W: 80, H: 32}); !near(got, want) {
		t.Errorf("from the anchor %+v: %+v, want %+v", a, got, want)
	}
	c = Compose(root("pane", Point{X: 1, Y: 1}, BorderRounded), 60, 20)
	if ca, got := c.Rects["pane"], c.Rects["ghost"]; got.X != ca.X+1 || got.Y != ca.Y+1 {
		t.Errorf("cells from the anchor %+v: %+v", ca, got)
	}

	// Kept inside the frame on every side.
	s = LayoutScene(root("", Point{X: 1000, Y: 1000}, BorderNone), 400, 300, m)
	if got, want := s.Rects["ghost"], (PointRect{X: 320, Y: 268, W: 80, H: 32}); !near(got, want) {
		t.Errorf("past the end: %+v, want %+v", got, want)
	}
	s = LayoutScene(root("", Point{X: -5, Y: -5}, BorderNone), 400, 300, m)
	if got := s.Rects["ghost"]; got.X != 0 || got.Y != 0 {
		t.Errorf("before the start: %+v", got)
	}
	c = Compose(root("", Point{X: 1000, Y: -3}, BorderNone), 60, 20)
	if got, want := c.Rects["ghost"], (Rect{X: 50, Y: 0, W: 10, H: 2}); got != want {
		t.Errorf("cells past the edge: %+v, want %+v", got, want)
	}

	// An anchor that is not laid out measures from the frame.
	s = LayoutScene(root("missing", Point{X: 2, Y: 1}, BorderNone), 400, 300, m)
	if got := s.Rects["ghost"]; got.X != 16 || got.Y != 16 {
		t.Errorf("missing anchor: %+v", got)
	}
	// Not finite: the frame's top-left.
	s = LayoutScene(root("", Point{X: math.NaN(), Y: math.Inf(1)}, BorderNone), 400, 300, m)
	if got := s.Rects["ghost"]; got.X != 0 || got.Y != 0 {
		t.Errorf("NaN/Inf: %+v", got)
	}
}

// An overlay whose root Box is explicitly color.Transparent is see-through:
// its layer is not cleared, so the page shows around (and under translucent
// fills of) what it draws.
func TestSeeThroughOverlay(t *testing.T) {
	root := func(bg color.Color) Node {
		return Col{Children: []Node{
			Label{Text: "abcdefghij"},
			Col{NodeBase: NodeBase{Overlay: true, NoPadding: true, Box: Box{Background: bg}}, Children: []Node{
				Col{NodeBase: NodeBase{Overlay: true, At: &Point{X: 4}, W: Fixed(1), H: Fixed(1), NoPadding: true, Box: Box{Background: color.White}}},
			}},
		}}
	}
	layers := func(s Scene) []LayerOp {
		var out []LayerOp
		for _, op := range s.Ops {
			if l, ok := op.(LayerOp); ok {
				out = append(out, l)
			}
		}
		return out
	}
	m := Metrics{Column: 8, Line: 16, Step: 8}
	if l := layers(LayoutScene(root(color.Transparent), 200, 100, m)); len(l) != 2 || !l[0].SeeThrough || l[1].SeeThrough {
		t.Fatalf("transparent root: %+v", l)
	}
	for _, bg := range []color.Color{nil, color.Black, color.NRGBA{R: 1}} {
		if l := layers(LayoutScene(root(bg), 200, 100, m)); len(l) != 2 || l[0].SeeThrough {
			t.Fatalf("background %v: %+v", bg, l)
		}
	}
	// A terminal keeps the page's cells under a see-through layer.
	if got := ansi.Strip(strings.SplitN(Compose(root(color.Transparent), 12, 2).Frame, "\n", 2)[0]); strings.TrimRight(got, " ") != "abcd fghij" {
		t.Errorf("see-through cells: %q", got)
	}
	if got := ansi.Strip(strings.SplitN(Compose(root(nil), 12, 2).Frame, "\n", 2)[0]); strings.Contains(got, "abc") {
		t.Errorf("an opaque layer kept the page: %q", got)
	}
}

// An overlay placed At a laid-out Anchor sizes Grow and Auto against the
// anchor, so a preview over a pane takes its size in the frame it is drawn
// in; Fixed and Content stay exact, up to the frame.
func TestOverlayAtAnchorGrowsWithIt(t *testing.T) {
	root := func(w, h Size, anchor string) Node {
		return Col{Children: []Node{
			Row{NodeBase: NodeBase{H: Fixed(10)}, Children: []Node{NewSpacer(), Col{NodeBase: NodeBase{ID: "pane", W: Fixed(30), H: Fixed(8)}}}},
			Row{NodeBase: NodeBase{ID: "layer", Overlay: true, Anchor: anchor, At: &Point{}, W: w, H: h, NoPadding: true}, Children: []Node{
				Col{NodeBase: NodeBase{ID: "half", W: Grow(1), H: Grow(1), NoPadding: true}},
				NewSpacer(),
			}},
		}}
	}
	m := Metrics{Column: 8, Line: 16, Step: 8}
	s := LayoutScene(root(Grow(1), Grow(1), "pane"), 400, 300, m)
	if p, l := s.Rects["pane"], s.Rects["layer"]; l != p {
		t.Errorf("Grow layer %+v, want the pane %+v", l, p)
	}
	if p, h := s.Rects["pane"], s.Rects["half"]; h.W != p.W/2 || h.X != p.X {
		t.Errorf("half %+v of the pane %+v", h, p)
	}
	s = LayoutScene(root(Auto(), Grow(0.5), "pane"), 400, 300, m)
	if p, l := s.Rects["pane"], s.Rects["layer"]; l.W != p.W || l.H != p.H/2 || l.X != p.X || l.Y != p.Y {
		t.Errorf("Auto × Grow(0.5) layer %+v over the pane %+v", l, p)
	}
	c := Compose(root(Grow(1), Grow(1), "pane"), 60, 20)
	if p, l := c.Rects["pane"], c.Rects["layer"]; l != p {
		t.Errorf("cells: layer %+v, want the pane %+v", l, p)
	}
	// Fixed stays exact, past the anchor, up to the frame.
	s = LayoutScene(root(Fixed(40), Fixed(2), "pane"), 400, 300, m)
	if l := s.Rects["layer"]; l.W != 320 || l.H != 32 {
		t.Errorf("Fixed layer %+v", l)
	}
	// Without a laid-out anchor Grow is the frame's.
	s = LayoutScene(root(Grow(1), Grow(1), "missing"), 400, 300, m)
	if l := s.Rects["layer"]; l.W != 400 || l.H != 300 {
		t.Errorf("unanchored Grow layer %+v", l)
	}
}

// Beside places an anchored overlay level with its anchor's top on its
// right, on its left when only that side has room, inside the frame, at
// its own measured height; a bordered one's band overlaps the anchor's
// edge by half.
func TestOverlayBesideItsAnchor(t *testing.T) {
	root := func(x int, border BorderKind) Node {
		return Col{Children: []Node{
			Row{NodeBase: NodeBase{H: Fixed(6)}, Children: []Node{Col{NodeBase: NodeBase{W: Fixed(x)}}, Col{NodeBase: NodeBase{ID: "list", W: Fixed(20), H: Fixed(4)}}, NewSpacer()}},
			Col{NodeBase: NodeBase{ID: "doc", Overlay: true, Anchor: "list", Beside: true, W: Fixed(15), NoPadding: true, Box: Box{Border: border}},
				Children: []Node{Label{Text: "one"}, Label{Text: "two"}}},
		}}
	}
	c := Compose(root(5, BorderNone), 60, 20)
	if a, d := c.Rects["list"], c.Rects["doc"]; d != (Rect{X: a.X + a.W, Y: a.Y, W: 15, H: 2}) {
		t.Errorf("right of %+v: %+v", a, d)
	}
	c = Compose(root(30, BorderNone), 60, 20) // 30+20+15 > 60: the left
	if a, d := c.Rects["list"], c.Rects["doc"]; d != (Rect{X: a.X - 15, Y: a.Y, W: 15, H: 2}) {
		t.Errorf("left of %+v: %+v", a, d)
	}
	c = Compose(root(10, BorderNone), 40, 20) // room on neither side: the larger, inside the frame
	if d := c.Rects["doc"]; d.X != 25 {
		t.Errorf("no room: %+v", d)
	}
	m := Metrics{Column: 8, Line: 16, Step: 8, Border: 12, DefaultPadding: true}
	s := LayoutScene(root(5, BorderRounded), 800, 300, m)
	if a, d := s.Rects["list"], s.Rects["doc"]; d.X != a.X+a.W-m.Border/2 || d.Y != a.Y {
		t.Errorf("points: %+v beside %+v", d, a)
	}
}

// Over places an anchored overlay over its anchor, centered on it and
// level with its top, at its own size, inside the frame: a search field
// that opens into its results. A bordered one's drawn border sits on the
// anchor's top edge.
func TestOverlayOverItsAnchor(t *testing.T) {
	root := func(x int, border BorderKind) Node {
		return Col{Children: []Node{
			Col{NodeBase: NodeBase{H: Fixed(2)}},
			Row{NodeBase: NodeBase{H: Fixed(3)}, Children: []Node{Col{NodeBase: NodeBase{W: Fixed(x)}}, Col{NodeBase: NodeBase{ID: "field", W: Fixed(10), H: Fixed(1)}}, NewSpacer()}},
			Col{NodeBase: NodeBase{ID: "pop", Overlay: true, Anchor: "field", Over: true, W: Fixed(20), NoPadding: true, Box: Box{Border: border}},
				Children: []Node{Label{Text: "one"}, Label{Text: "two"}}},
		}}
	}
	c := Compose(root(20, BorderNone), 60, 20)
	if a, p := c.Rects["field"], c.Rects["pop"]; p != (Rect{X: a.X - 5, Y: a.Y, W: 20, H: 2}) {
		t.Errorf("over %+v: %+v", a, p)
	}
	c = Compose(root(0, BorderNone), 60, 20) // no room on the left: kept inside the frame
	if p := c.Rects["pop"]; p.X != 0 {
		t.Errorf("at the edge: %+v", p)
	}
	m := Metrics{Column: 8, Line: 16, Step: 8, Border: 12, DefaultPadding: true}
	s := LayoutScene(root(20, BorderRounded), 800, 300, m)
	if a, p := s.Rects["field"], s.Rects["pop"]; p.X+p.W/2 != a.X+a.W/2 || p.Y != a.Y-m.Border/2 {
		t.Errorf("points: %+v over %+v", p, a)
	}
}
