package kit

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// The reset in a Setting's gutter and the words around a change are the
// caller's: kit keeps the gutter and the accent, the app says what they
// mean. With or without a reset, the control ends at one edge.
func TestSettingResetIsTheCallers(t *testing.T) {
	row := func(modified bool, reset layout.Node) Setting {
		return Setting{ID: "set", Name: "Wrap", Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "wrap"}, Label: "Wrap"},
			Modified: modified, NameTip: "Differs from the project's", Reset: reset}
	}
	changed := layout.LayoutScene(row(true, ResetAction("wrap.reset", "Back to the project's")).Layout(), 600, 200, points)
	plain := layout.LayoutScene(row(false, nil).Layout(), 600, 200, points)
	r, ok := changed.Rects["wrap.reset"]
	if !ok || r.W <= 0 {
		t.Fatalf("no reset: %+v", changed.Rects)
	}
	if c, p := changed.Rects["wrap"], plain.Rects["wrap"]; c.X+c.W != p.X+p.W || r.X < c.X+c.W {
		t.Errorf("control %+v with the reset %+v, %+v without", c, r, p)
	}
	var name layout.TextOp
	for _, op := range changed.Ops {
		if op, ok := op.(layout.TextOp); ok && op.Text == "Wrap" {
			name = op
		}
	}
	mid := func(r layout.PointRect) (float64, float64) { return r.X + r.W/2, r.Y + r.H/2 }
	if name.Style.Color != layout.ColorAccent || changed.TooltipAt(mid(name.Rect)) != "Differs from the project's" {
		t.Errorf("modified name %+v, tip %q", name.Style, changed.TooltipAt(mid(name.Rect)))
	}
	if tip := changed.TooltipAt(mid(r)); tip != "Back to the project's" {
		t.Errorf("reset tip %q", tip)
	}
	// Unmodified, the name says nothing.
	for _, op := range plain.Ops {
		if op, ok := op.(layout.TextOp); ok && op.Text == "Wrap" && plain.TooltipAt(mid(op.Rect)) != "" {
			t.Errorf("an unmodified name has a tip: %q", plain.TooltipAt(mid(op.Rect)))
		}
	}
}
