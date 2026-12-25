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

// However long its title and meta, a header keeps its actions in the pane,
// and its title before its meta.
func TestPaneHeaderKeepsItsActions(t *testing.T) {
	h := PaneHeader{ID: "h", Title: "Commit", Meta: "feature/" + strings.Repeat("long-", 12) + "name · not pushed", Actions: []layout.Node{
		Action{ID: "pull", Icon: layout.IconArrowDown}.Layout(), Action{ID: "push", Icon: layout.IconArrowUp}.Layout()}}.Layout()
	for _, s := range []layout.Scene{layout.LayoutScene(h, 260, 36, points), layout.LayoutScene(h, 40, 1, layout.Metrics{Column: 1, Line: 1, Step: 1, DefaultPadding: true})} {
		end := s.Rects["h"].X + s.Rects["h"].W
		for _, id := range []string{"pull", "push"} {
			if r := s.Rects[id]; r.W == 0 || r.X+r.W > end {
				t.Errorf("%s at %+v of %v", id, r, end)
			}
		}
		for _, op := range s.Ops {
			if x, ok := op.(layout.TextOp); ok && strings.EqualFold(x.Text, "Commit") && x.Rect.W < 6 {
				t.Errorf("title cut: %+v", x.Rect)
			}
		}
	}
}

// Where the actions leave a header next to no room, its meta is left out
// rather than shown as a letter; one that fits whole always shows.
func TestPaneHeaderLeavesOutAMetaWithNoRoom(t *testing.T) {
	shown := func(meta string, width float64) bool {
		h := PaneHeader{Title: "Commit", Meta: meta, Actions: []layout.Node{Action{ID: "push", Icon: layout.IconArrowUp}.Layout()}}.Layout()
		for _, op := range layout.LayoutScene(h, width, 36, points).Ops {
			if x, ok := op.(layout.TextOp); ok && x.Text == meta {
				return true
			}
		}
		return false
	}
	for _, c := range []struct {
		meta  string
		width float64
		want  bool
	}{{"feature/long-name", 120, false}, {"feature/long-name", 170, true}, {"3", 120, true}} {
		if got := shown(c.meta, c.width); got != c.want {
			t.Errorf("%q in %v points: shown %v, want %v", c.meta, c.width, got, c.want)
		}
	}
}
