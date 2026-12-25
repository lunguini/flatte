package kit

import (
	"strings"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// A strip too full for equal tabs scrolls anyway, so its tabs are as wide
// as their names: a short one takes no room a longer one is cut for.
func TestAutoFillStripThatScrollsShowsWholeNames(t *testing.T) {
	names := []string{"package.json", "chip.ts", "modules/theme/index.ts", strings.Repeat("long", 20) + ".go", "README.md"}
	var tabs []Tab
	for i, n := range names {
		tabs = append(tabs, Tab{ID: string(rune('a' + i)), Label: n, Close: "x" + n})
	}
	strip := Tabs{ID: "s", AutoFill: true, Scroll: true, Tabs: tabs, Trailing: []layout.Node{Action{ID: "new", Icon: layout.IconPlus}.Layout()}}
	one := func(i int) float64 {
		return layout.LayoutScene(Tabs{ID: "s", Tabs: tabs[i : i+1]}.Layout(), 2000, 36, points).Rects[tabs[i].ID].W
	}
	r := layout.LayoutScene(strip.Layout(), 400, 36, points).Rects
	for i := range names {
		want := one(i)
		if i == 3 {
			want = MaxTabCols * points.Column
		}
		if got := r[tabs[i].ID].W; got != want {
			t.Errorf("%s: %v wide, want %v", names[i], got, want)
		}
	}
	if _, ok := r["s.fill"]; !ok {
		t.Error("the crowded branch is not reported")
	}
	if n := r["new"]; n.W == 0 || n.X+n.W > 400 {
		t.Errorf("+ is out of sight: %v", n)
	}
	// With room for MinTabCols each, they still share the strip.
	r = layout.LayoutScene(strip.Layout(), 760, 36, points).Rects
	if a, b := r["a"].W, r["b"].W; a-b > 1 || b-a > 1 || r["e"].X+r["e"].W > 760 {
		t.Errorf("shared strip: %v and %v wide, the last at %v", a, b, r["e"])
	}
}
