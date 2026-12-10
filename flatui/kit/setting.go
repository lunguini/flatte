package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Setting is a settings row: a name with an optional description under
// it, and the control (a toggle, a segmented choice, a field) at the right.
//
// Beside the text the control sits right-aligned in a column of fixed
// width (ControlW), so every row's text ends at the same edge and a
// control that grows or shrinks moves nothing else. The row ends in a
// gutter for the reset, a small round button, kept empty while the value
// is the default (and on a row with no ResetID): a change shows the reset
// without rewrapping the description or moving anything, and every row's
// control ends at the same edge. In a kit.Section with Gutter the gutter
// lies outside the card, beside the row. A changed value also draws the
// name in the accent.
type Setting struct {
	ID          string
	Name        string
	Description string
	Control     layout.Node
	// Stacked puts the control under the name and description instead of
	// beside them, for a column too narrow to share.
	Stacked bool
	// Modified: the value differs from its default. The name is drawn in
	// the accent and, with a ResetID, the reset action shows in its slot.
	Modified bool
	// ResetID is the reset action's node ID ("": the row has none). Clicks
	// arrive on it; putting the default back is the app's.
	ResetID string
	// ControlW is the control column's width beside the text, in points
	// (a terminal: a cell per 8; zero: SettingControlW). A row narrower
	// than the column and settingTextMin of text stacks; Stacked rows
	// ignore it.
	ControlW int
}

// SettingControlW is a Setting's control column by default, in points:
// room for a text field, a three-way choice or a stepper. Rows that share
// it (a switch's too) end their text at one edge.
const SettingControlW = 240

// settingTextMin is the least room for a row's name and description beside
// its control, in points.
const settingTextMin = 150

func (s Setting) Layout() layout.Node {
	name := layout.TextStyle{Role: layout.TextStrong}
	tip := ""
	if s.Modified {
		name.Color, tip = layout.ColorAccent, "Changed from the default"
	}
	text := []layout.Node{layout.Label{NodeBase: layout.NodeBase{Tooltip: tip}, Text: s.Name, Style: name, Wrap: true}}
	if s.Description != "" {
		text = append(text, layout.Label{Text: s.Description, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true})
	}
	// The gutter is always there: only the reset in it comes and goes. It
	// is the control's height, level with the control: beside it on a row
	// that stacks.
	gutter := emptyGutter()
	if s.Modified && s.ResetID != "" {
		gutter.Children = []layout.Node{
			layout.NewSpacer(), resetButton(s.ResetID), layout.NewSpacer(),
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Points(settingGutterW - settingResetCol).Cells(1)}},
		}
	}
	stacked := func() layout.Node {
		col := append([]layout.Node(nil), text...)
		if s.Control != nil {
			col = append(col, layout.Row{NodeBase: layout.NodeBase{PadTop: 1, NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{s.Control}})
		}
		return layout.Row{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), NoPadding: true, Access: s.access()}, Align: layout.AlignEnd, Children: []layout.Node{
			layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: 1, PadRight: 1}, Children: col},
			gutter,
		}}
	}
	if s.Stacked || s.Control == nil {
		return stacked()
	}
	w := s.ControlW
	if w <= 0 {
		w = SettingControlW
	}
	cells := func(points int) int { return (points + 7) / 8 }
	side := layout.Row{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), NoPadding: true, Access: s.access()}, Align: layout.AlignCenter, Children: []layout.Node{
		layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 2, PadLeft: 1, PadRight: 1}, Align: layout.AlignCenter, Children: []layout.Node{
			layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: text},
			layout.Row{NodeBase: layout.NodeBase{W: layout.Points(w).Cells(cells(w)), NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{layout.NewSpacer(), s.Control}},
		}},
		gutter,
	}}
	least := w + settingTextMin + settingGutterW + 32 // the gap and the row's padding
	return layout.Fit{Preferred: side, Fallback: stacked(), MinWidth: layout.Points(least).Cells(cells(least))}
}

// access groups a setting's controls under its name, which is what a
// screen reader calls a switch or a field that has no label of its own.
func (s Setting) access() layout.Access {
	return layout.Access{Role: layout.AccessGroup, Label: s.Name}
}

// A Setting's gutter, in points, inside the card's surface at its right:
// the column the reset is centered in (settingResetCol), then the card's
// right step.
const (
	settingResetCol    = 28
	settingGutterW     = settingResetCol + 8
	settingResetPoints = 20
)

func emptyGutter() layout.Row {
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Points(settingGutterW).Cells(3), H: layout.ControlSize(), NoPadding: true}, Align: layout.AlignCenter,
		Children: []layout.Node{layout.NewSpacer()}}
}

// WithGutter is n followed by an empty Setting gutter: a row of a Gutter
// Section that is not a Setting (a list, a tree) ends where the Settings'
// controls do.
func WithGutter(n layout.Node) layout.Node {
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Align: layout.AlignStart, Children: []layout.Node{n, emptyGutter()}}
}

// resetButton is a Setting's reset: a small round button with the reset
// icon, a wash at rest so it reads as a button in the card's margin.
func resetButton(id string) layout.Node {
	b := Action{ID: id, Icon: layout.IconReset, Glyph: "↺", Tooltip: "Reset to default"}.Layout().(layout.Row)
	b.W, b.H = layout.Points(settingResetPoints).Cells(2), layout.Points(settingResetPoints).Cells(1)
	b.Box.Pill, b.Box.Fill = true, layout.FillPressed
	return b
}
