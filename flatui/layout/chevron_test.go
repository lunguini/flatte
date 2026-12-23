package layout

import (
	"testing"

	"github.com/lunguini/flatte/theme"
)

// A menu button's chevron has a slot of its own: its ink ends where its
// label's inset begins on the right (the control inset, at every density)
// and starts that inset after its label, which starts at its inset however
// wide the button; the terminal spells the mark after
// the label and a screen reader hears the label alone.
func TestButtonChevronSitsAtTheControlInset(t *testing.T) {
	for _, d := range []theme.Density{theme.Compact, theme.Regular, theme.Comfortable} {
		th := theme.Default().With(theme.Seeds{Density: d})
		m := testMetrics
		m.DefaultPadding, m.Sizes, m.Step = true, th.Size, th.Space[1]
		m.Insets = Insets{Vertical: th.Space[0], Horizontal: th.Size.ControlInset, Panel: th.Space[2]}
		for _, w := range []Size{Auto(), Points(200)} {
			b := Button{NodeBase: NodeBase{ID: "b", W: w}, Label: "System", Chevron: IconChevronDown}
			s := LayoutScene(Col{Align: AlignStart, Children: []Node{b}}, 400, 80, m)
			var op ControlOp
			for _, o := range s.Ops {
				if c, ok := o.(ControlOp); ok {
					op = c
				}
			}
			r, c := op.Rect, op.ChevronRect
			if op.Chevron != IconChevronDown || c.W != MenuChevronPoints {
				t.Fatalf("density %v: chevron %v %+v", d, op.Chevron, c)
			}
			if right := r.X + r.W - (c.X + c.W); right != th.Size.ControlInset {
				t.Errorf("density %v width %v: chevron %v from the edge, want %v", d, w, right, th.Size.ControlInset)
			}
			if gap := c.X - (op.Content.X + op.Content.W); w.Kind == SizeAuto && gap != th.Size.ControlInset {
				t.Errorf("density %v width %v: label room ends %v before the chevron, want the inset %v", d, w, gap, th.Size.ControlInset)
			}
			if left := op.Content.X - r.X; left != th.Size.ControlInset {
				t.Errorf("density %v: label inset %v", d, left)
			}
			if tw, _ := m.MeasureText("System", TextStyle{}, 0); op.Content.W != tw {
				t.Errorf("density %v: label room %v, label %v", d, op.Content.W, tw)
			}
		}
	}
	if got := (Button{Label: "System", Chevron: IconChevronUp}).spelling(); got != "[ System ▴ ]" {
		t.Errorf("terminal %q", got)
	}
	if got := (Button{Label: "x", Chevron: IconPlus}).spelling(); got != "[ x ]" {
		t.Errorf("not a chevron: %q", got)
	}
	if got := (Button{Label: "x", Icon: IconSearch, Chevron: IconChevronDown}).chevron(); got != IconNone {
		t.Errorf("icon button chevron %v", got)
	}
}
