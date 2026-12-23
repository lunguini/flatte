package window

import (
	"math"
	"testing"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// TestSpacingChevronSlot measures every trailing chevron's slot from the
// pixels (quick-reference.md, "Spacing"): the room from the label's end
// (its line box) to the chevron's ink is the room from that ink to the
// control's edge — a menu button's control inset, a composed row's side
// padding and the chevron's room — at each density and look, however wide
// the control; a menu button's label starts at its inset.
func TestSpacingChevronSlot(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, d := range spacingDensities {
		for _, look := range spacingLooks(d.d) {
			r := newRig(t, look)
			inset := r.tokens().ControlInset
			for _, tc := range []struct {
				name string
				node layout.Node
				want float64 // the room either side; 0: equal is enough
			}{
				{"menu button", layout.Button{NodeBase: layout.NodeBase{ID: "c"}, Label: probe, Chevron: layout.IconChevronDown}, inset},
				{"menu button open", layout.Button{NodeBase: layout.NodeBase{ID: "c"}, Label: probe, Chevron: layout.IconChevronUp}, inset},
				{"wide menu button", layout.Button{NodeBase: layout.NodeBase{ID: "c", W: layout.Points(200)}, Label: probe, Chevron: layout.IconChevronDown}, 0},
				{"segmented popup", kit.Segmented{ID: "c", Options: []string{probe}}.Layout(), inset},
				{"composed row", layout.Row{NodeBase: layout.NodeBase{ID: "c", Gap: 1, PadLeft: 1, PadRight: 1, H: layout.ControlSize()}, Align: layout.AlignCenter,
					Children: []layout.Node{layout.Label{Text: probe}, kit.MenuChevron(false, layout.ColorPrimary)}}, 0},
			} {
				if tc.name == "segmented popup" { // its narrow layout: the popup button
					tc.node = tc.node.(layout.Fit).Fallback
				}
				s := r.render(in(tc.node))
				box := s.scene.Rects["c"]
				inner := layout.PointRect{X: box.X + 4, Y: box.Y + 5, W: box.W - 8, H: box.H - 10}
				runs := inkRuns(s.img, inner, 2)
				if len(runs) < 2 {
					t.Errorf("%s %s %s: %d ink runs", d.name, look.name, tc.name, len(runs))
					continue
				}
				text, chev := runs[0], runs[len(runs)-1]
				for _, p := range runs[1 : len(runs)-1] {
					text = union(text, p)
				}
				line := r.lineBox(text, layout.TextStyle{})
				tw, _ := r.m.MeasureText(probe, layout.TextStyle{}, 0)
				gap := chev.X - (line.X + tw)
				edge := box.X + box.W - (chev.X + chev.W)
				t.Logf("%s %s %s: label at %.2f, label→chevron %.2f, chevron→edge %.2f", d.name, look.name, tc.name, line.X-box.X, gap, edge)
				if tc.name != "wide menu button" && math.Abs(gap-edge) > spacingTol {
					t.Errorf("%s %s %s: %.2fpt from the label to the chevron, %.2f from it to the edge", d.name, look.name, tc.name, gap, edge)
				}
				if tc.want > 0 && math.Abs(edge-tc.want) > spacingTol {
					t.Errorf("%s %s %s: chevron %.2fpt from the edge, want %.2f", d.name, look.name, tc.name, edge, tc.want)
				}
				if _, ok := tc.node.(layout.Button); ok && math.Abs(line.X-box.X-inset) > spacingTol {
					t.Errorf("%s %s %s: label %.2fpt in, want %.2f", d.name, look.name, tc.name, line.X-box.X, inset)
				}
			}
		}
	}
}
