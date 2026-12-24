package layout

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
)

// withHeight is n with its H set.
func withHeight(n Node, h Size) Node {
	switch c := n.(type) {
	case Row:
		c.H = h
		return c
	case Col:
		c.H = h
		return c
	case Scroll:
		c.H = h
		return c
	case Text:
		c.H = h
		return c
	case Label:
		c.H = h
		return c
	case Input:
		c.H = h
		return c
	case *Spacer:
		s := *c
		s.H = h
		return &s
	}
	panic(fmt.Sprintf("withHeight: %T", n))
}

// rowsCase is a random page twice over: its rows in Children, and in Rows.
type rowsCase struct {
	plain, lazy Node
	nodes       []Node
	auto        int // rows of unknown height
	keep        []int
	built       map[int]int
	w, h        int
}

func newRowsCase(seed uint64) *rowsCase {
	rng := rand.New(rand.NewPCG(seed, 0x9a9e))
	g := &treeGen{rng: rng, wrap: true, flat: true}
	c := &rowsCase{built: map[int]int{}, w: 1 + rng.IntN(60), h: 1 + rng.IntN(30)}
	n := rng.IntN(40)
	heights := make([]Size, n)
	for i := range n {
		node := g.node(2)
		if rng.IntN(3) == 0 { // text over several lines, wrapped
			node = Label{NodeBase: NodeBase{ID: fmt.Sprintf("wrapped%d", i)}, Wrap: true, Text: "some words that wrap over a line or more when it is narrow"}
		}
		if grip, ok := node.(Row); ok && rng.IntN(4) == 0 {
			grip.ID, grip.Box.Resize = fmt.Sprintf("grip%d", i), ResizeRows
			node = grip
		}
		switch rng.IntN(8) {
		case 0:
			heights[i] = Auto()
			node = withHeight(node, Auto())
			c.auto++
		case 1:
			heights[i] = Points(5 + rng.IntN(60))
		case 2:
			heights[i] = Points(24).Cells(1)
		case 3:
			heights[i] = Grow(float64(rng.IntN(3)))
		case 4:
			heights[i] = Fixed(rng.IntN(3) - 1)
		default:
			heights[i] = Fixed(1 + rng.IntN(3))
		}
		if rng.IntN(9) == 0 {
			c.keep = append(c.keep, i)
		}
		c.nodes = append(c.nodes, withHeight(node, heights[i]))
	}
	rng.Shuffle(len(c.keep), func(i, j int) { c.keep[i], c.keep[j] = c.keep[j], c.keep[i] })
	head := g.children(3)
	if rng.IntN(3) == 0 {
		head = append(head, Label{NodeBase: NodeBase{ID: "pop", Overlay: true, Bordered: true}, Text: "over"})
	}
	col := Col{NodeBase: g.base(), Align: Align(rng.IntN(4))}
	col.ID, col.W = "content", Grow(1)
	if rng.IntN(4) == 0 {
		col.W = Fixed(rng.IntN(80))
	}
	if rng.IntN(5) != 0 {
		col.H = Auto()
	}
	frame := func(col Col) Node {
		s := Scroll{NodeBase: NodeBase{ID: "view", W: Grow(1), H: Grow(1), Bordered: seed%3 == 0}, Child: col,
			OffsetY: int(seed*7%60) - 3, OffsetPoints: float64(seed % 23), ScrollX: seed%4 == 0, OffsetX: int(seed % 9)}
		if seed%11 == 0 {
			return col // not scrolled at all
		}
		return Col{Children: []Node{Label{Text: "above"}, s, Label{Text: "below"}}}
	}
	plain, lazy := col, col
	plain.Children = append(slices.Clone(head), c.nodes...)
	lazy.Children = head
	lazy.Rows = &Rows{Count: n, Keep: c.keep,
		Height: func(i int) Size { return heights[i] },
		Row: func(i int) Node {
			c.built[i]++
			// Height decides, whatever the row says itself.
			if heights[i].Kind != SizeAuto && i%2 == 0 {
				return withHeight(c.nodes[i], Fixed(17))
			}
			return c.nodes[i]
		}}
	c.plain, c.lazy = frame(plain), frame(lazy)
	return c
}

// rectsMatch checks the lazy rects against the plain ones: none differ, and
// none is missing that can be hit (hits) or is in a row to keep.
func rectsMatch[R comparable](t *testing.T, seed uint64, c *rowsCase, plain, lazy map[string]R, hits []string) {
	t.Helper()
	for id, r := range lazy {
		if plain[id] != r {
			t.Fatalf("seed %d: %s at %v, in Children %v", seed, id, r, plain[id])
		}
	}
	for _, id := range hits {
		if _, ok := lazy[id]; !ok && id != "" {
			t.Fatalf("seed %d: %s at %v has no rect", seed, id, plain[id])
		}
	}
	for _, i := range c.keep {
		if id := getID(c.nodes[i]); id != "" {
			if _, ok := lazy[id]; !ok {
				t.Fatalf("seed %d: kept row %d (%s) has no rect", seed, i, id)
			}
		}
	}
}

// Rows shows exactly what the same nodes in Children do, wherever it is
// scrolled: every cell or op, every hit region, tooltip, caret and
// accessibility element.
func TestRowsMatchChildren(t *testing.T) {
	pm := scaledMetric(1).Metrics
	pm.Access = true
	skipped := 0
	for seed := range uint64(1200) {
		c := newRowsCase(seed)
		a, b := Compose(c.plain, c.w, c.h), Compose(c.lazy, c.w, c.h)
		if a.Frame != b.Frame {
			t.Fatalf("seed %d frame:\n%s\nin Children:\n%s", seed, b.Frame, a.Frame)
		}
		if !slices.Equal(a.hits, b.hits) {
			t.Fatalf("seed %d hits:\n%v\nin Children:\n%v", seed, b.hits, a.hits)
		}
		if !reflect.DeepEqual(a.caret, b.caret) || !reflect.DeepEqual(a.TerminalImages, b.TerminalImages) {
			t.Fatalf("seed %d: caret %v, in Children %v", seed, b.caret, a.caret)
		}
		var shown []string
		for _, h := range a.hits {
			shown = append(shown, h.id)
		}
		rectsMatch(t, seed, c, a.Rects, b.Rects, shown)
		for i, times := range c.built {
			if times > 1 {
				t.Fatalf("seed %d: row %d built %d times in one frame", seed, i, times)
			}
		}
		skipped += len(c.nodes) - len(c.built)

		w, h := float64(c.w)*pm.Column, float64(c.h)*pm.Line
		p, q := LayoutScene(c.plain, w, h, pm), LayoutScene(c.lazy, w, h, pm)
		if !reflect.DeepEqual(p.Ops, q.Ops) {
			t.Fatalf("seed %d ops:\n%+v\nin Children:\n%+v", seed, q.Ops, p.Ops)
		}
		if !slices.Equal(p.hits, q.hits) || !slices.Equal(p.tips, q.tips) || !slices.Equal(p.Access, q.Access) {
			t.Fatalf("seed %d: hits, tips or access differ:\n%v\nin Children:\n%v", seed, q.hits, p.hits)
		}
		shown = nil
		for _, h := range p.hits {
			shown = append(shown, h.id)
		}
		rectsMatch(t, seed, c, p.Rects, q.Rects, shown)
	}
	if skipped < 3000 {
		t.Fatalf("only %d rows were not built; laziness is not exercised", skipped)
	}
}

// The page of the benchmark, at every step of a scroll.
func TestLongPageRowsMatchChildren(t *testing.T) {
	p := pageOf(300)
	m := scaledMetric(1).Metrics
	for offset := 0; offset < 420; offset += 7 {
		points := float64(offset%17) + 0.5
		plain, lazy := p.plain(offset, points), p.lazy(offset, points, p.height)
		a, b := Compose(plain, 100, 30), Compose(lazy, 100, 30)
		if a.Frame != b.Frame || !slices.Equal(a.hits, b.hits) || a.Rects["content"] != b.Rects["content"] {
			t.Fatalf("offset %d:\n%s\nin Children:\n%s", offset, b.Frame, a.Frame)
		}
		q, r := LayoutScene(plain, 800, 500, m), LayoutScene(lazy, 800, 500, m)
		if !reflect.DeepEqual(q.Ops, r.Ops) || !slices.Equal(q.hits, r.hits) || q.Rects["content"] != r.Rects["content"] {
			t.Fatalf("offset %d: the scenes differ", offset)
		}
	}
}

// Only the rows in view are built, plus those of unknown height and the
// ones asked for, whose rects say where they are.
func TestRowsBuildsWhatShows(t *testing.T) {
	var built []int
	page := func(offset int, keep ...int) Node {
		built = nil
		return Scroll{NodeBase: NodeBase{ID: "view"}, OffsetY: offset, Child: Col{NodeBase: NodeBase{ID: "content"}, Rows: &Rows{
			Count: 10_000, Keep: keep,
			Height: func(i int) Size {
				if i == 2 {
					return Auto()
				}
				return Fixed(2)
			},
			Row: func(i int) Node {
				built = append(built, i)
				return Text{NodeBase: NodeBase{ID: fmt.Sprintf("row:%d", i)}, String: "a\nb"}
			},
		}}}
	}
	c := Compose(page(1001, 9000, 7), 20, 10)
	slices.Sort(built)
	if want := []int{2, 7, 500, 501, 502, 503, 504, 505, 9000}; !slices.Equal(built, want) {
		t.Fatalf("built %v, want %v", built, want)
	}
	if got, want := c.Rects["row:9000"], (Rect{Y: 18_000 - 1001, W: 20, H: 2}); got != want {
		t.Fatalf("kept row at %v, want %v", got, want)
	}
	if got := c.Rects["content"].H; got != 20_000 {
		t.Fatalf("content is %d tall, want 20000", got)
	}
	if n := len(Col{Children: []Node{Text{}}, Rows: &Rows{Count: 3, Row: func(int) Node { return nil }}}.GetChildren()); n != 4 {
		t.Fatalf("%d children, want 4", n)
	}
	for _, r := range []*Rows{nil, {Count: 5}, {Count: -1, Row: func(int) Node { return Text{} }}} {
		if got := Compose(Col{Rows: r}, 4, 2); got.Frame != Compose(Col{}, 4, 2).Frame {
			t.Fatalf("empty rows show %q", got.Frame)
		}
	}
}
