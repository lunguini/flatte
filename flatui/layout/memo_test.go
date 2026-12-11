package layout

import (
	"fmt"
	"strconv"
	"testing"
)

// TestMemoizedMeasureMatches pins the solve's measurement memo to the plain
// measurement: every corpus tree, and every node in it, measures the same
// with and without it, in cells and in points, unknown width and known.
func TestMemoizedMeasureMatches(t *testing.T) {
	check := func(name string, root Node, widths []int) {
		var visit func(n Node)
		visit = func(n Node) {
			for _, w := range widths {
				gw, gh := measure(cells{}.withMemo(newMeasureMemo[int]()), n, w)
				ww, wh := measure[int](cells{}, n, w)
				if fmt.Sprint(gw, gh) != fmt.Sprint(ww, wh) {
					t.Fatalf("%s cells at %d: memoized %v×%v, plain %v×%v", name, w, gw, gh, ww, wh)
				}
				pt := scaledMetric(1)
				pw := float64(w) * pt.Column
				if w < 0 {
					pw = -1
				}
				fw, fh := measure(pt.withMemo(newMeasureMemo[float64]()), n, pw)
				vw, vh := measure[float64](pt, n, pw)
				if fmt.Sprint(fw, fh) != fmt.Sprint(vw, vh) {
					t.Fatalf("%s points at %v: memoized %v×%v, plain %v×%v", name, pw, fw, fh, vw, vh)
				}
			}
			if c, ok := n.(childContainer); ok {
				for _, child := range c.GetChildren() {
					visit(child)
				}
			}
		}
		visit(root)
	}
	for i, c := range corpusCases() {
		check("corpus "+strconv.Itoa(i), c.root, []int{-1, 0, 1, c.w, 7, 40})
	}
	check("nested", nested(8), []int{-1, 3, 30, 120})
}
