package layout

import (
	"math/rand/v2"
	"testing"
)

type corpusCase struct {
	root Node
	w, h int
}

func corpusCases() []corpusCase {
	out := make([]corpusCase, corpusTrees)
	for i := range out {
		rng := rand.New(rand.NewPCG(uint64(i), 0x5eed))
		root := (&treeGen{rng: rng}).node(0)
		out[i] = corpusCase{root, 1 + rng.IntN(60), 1 + rng.IntN(30)}
	}
	return out
}

// BenchmarkComposeCorpus composes every corpus tree once per iteration.
func BenchmarkComposeCorpus(b *testing.B) {
	cases := corpusCases()
	b.ReportAllocs()
	for b.Loop() {
		for _, c := range cases {
			Compose(c.root, c.w, c.h)
		}
	}
}

// BenchmarkSolveCorpus is the geometry-only walk over the same trees.
func BenchmarkSolveCorpus(b *testing.B) {
	cases := corpusCases()
	b.ReportAllocs()
	for b.Loop() {
		for _, c := range cases {
			Solve(c.root, c.w, c.h)
		}
	}
}

// nested is a tree depth levels deep, alternating Rows and Cols of two
// children each, one a padded wrapping Label: every level's height depends
// on its width, the case that re-measured each subtree at every ancestor.
func nested(depth int) Node {
	if depth == 0 {
		return Label{Text: "a wrapping label at the bottom", Wrap: true}
	}
	kids := []Node{Label{NodeBase: NodeBase{Pad: 1}, Text: "leaf words wrap", Wrap: true}, nested(depth - 1)}
	if depth%2 == 0 {
		return Row{NodeBase: NodeBase{Gap: 1, Bordered: true}, Align: AlignStart, Children: kids}
	}
	return Col{NodeBase: NodeBase{Gap: 1}, Children: kids}
}

// BenchmarkComposeNested composes a 12-level nested tree in 120×30 cells.
func BenchmarkComposeNested(b *testing.B) {
	root := nested(12)
	b.ReportAllocs()
	for b.Loop() {
		Compose(root, 120, 30)
	}
}

// BenchmarkSceneNested lays the same tree out in points.
func BenchmarkSceneNested(b *testing.B) {
	root := nested(12)
	m := scaledMetric(1).Metrics
	b.ReportAllocs()
	for b.Loop() {
		LayoutScene(root, 900, 510, m)
	}
}
