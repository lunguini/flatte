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

// A control wider than the ControlW column neither draws over the name and
// description nor gets squeezed: the column widens to the control's own
// width while the text still has its minimum beside it, and the row stacks
// when it has not.
func TestSettingWiderControlNeverOverlapsTheText(t *testing.T) {
	row := Setting{ID: "set", Name: "Words per minute", Description: "How fast the reader moves.",
		Control: layout.Row{NodeBase: layout.NodeBase{ID: "wide", W: layout.Points(360).Cells(45), H: layout.ControlSize()}, Children: []layout.Node{layout.NewSpacer()}}}
	for _, width := range []float64{900, 700, 560, 440} {
		s := layout.LayoutScene(row.Layout(), width, 300, points)
		ctl, ok := s.Rects["wide"]
		if !ok || ctl.W < 360 {
			t.Fatalf("width %v: control %+v, %v", width, ctl, ok)
		}
		if ctl.X < 0 || ctl.X+ctl.W > width {
			t.Errorf("width %v: control %+v leaves the row", width, ctl)
		}
		for _, op := range s.Ops {
			text, ok := op.(layout.TextOp)
			if !ok || (text.Text != "Words per minute" && text.Text != "How fast the reader moves.") {
				continue
			}
			r := text.Rect
			if r.X < ctl.X+ctl.W && ctl.X < r.X+r.W && r.Y < ctl.Y+ctl.H && ctl.Y < r.Y+r.H {
				t.Errorf("width %v: control %+v over %q %+v", width, ctl, text.Text, r)
			}
		}
	}
	// Room to share: beside the text. None: under it.
	textBottom := func(s layout.Scene) (bottom float64) {
		for _, op := range s.Ops {
			if text, ok := op.(layout.TextOp); ok && text.Text == "How fast the reader moves." {
				bottom = text.Rect.Y + text.Rect.H
			}
		}
		return bottom
	}
	side := layout.LayoutScene(row.Layout(), 900, 300, points)
	if ctl := side.Rects["wide"]; ctl.Y >= textBottom(side) {
		t.Errorf("at 900 the control %+v is not beside the text", ctl)
	}
	under := layout.LayoutScene(row.Layout(), 440, 300, points)
	if ctl := under.Rects["wide"]; ctl.Y < textBottom(under) {
		t.Errorf("at 440 the control %+v is not under the text", ctl)
	}
}

func TestSettingWithoutRowResets(t *testing.T) {
	for _, stack := range []bool{false, true} {
		row := Setting{NoReset: true, Name: "Font", Stacked: stack, Control: layout.Input{NodeBase: layout.NodeBase{ID: "field", W: layout.Grow(1), H: layout.ControlSize()}}}
		card := Section{ID: "card", Card: true, Children: []layout.Node{row.Layout()}}
		scene := layout.LayoutScene(layout.Col{Children: []layout.Node{card.Layout()}}, 600, 300, points)
		c, f := scene.Rects["card"], scene.Rects["field"]
		if right := c.X + c.W - f.X - f.W; right != 2*points.Step {
			t.Errorf("stacked %v, right %v", stack, right)
		}
		if stack && (f.X != 2*points.Step || c.H-f.Y-f.H != points.Step+4) {
			t.Errorf("stacked field %+v in %+v", f, c)
		}
	}
}

func TestResetKeyboardFocus(t *testing.T) {
	a := Action{ID: "reset", Focused: true}
	r := a.LayoutReset().(layout.Row)
	if !r.Box.Focused || !r.Box.Pill || r.Children[1].(layout.Icon).Style.Color != layout.ColorAccent {
		t.Errorf("reset focus missing: %+v", r)
	}
}
