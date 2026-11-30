package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Setting is a settings row: a name with an optional description under
// it, and the control (a toggle, a segmented choice, a field) at the right.
//
// Beside the text the control sits right-aligned in a column of fixed
// width (ControlW), so every row's text ends at the same edge and a
// control that grows or shrinks moves nothing else. After it is a slot
// for the reset action, kept empty while the value is the default: a
// change shows the reset without rewrapping the description or moving the
// rows below. A changed value also draws the name in the accent.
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
	// The reset's slot is always there: only its content comes and goes.
	reset := layout.Node(layout.Col{NodeBase: layout.NodeBase{W: layout.Points(actionPoints).Cells(2), NoPadding: true}})
	if s.Modified && s.ResetID != "" {
		reset = Action{ID: s.ResetID, Icon: layout.IconReset, Glyph: "↺", Tooltip: "Reset to default"}.Layout()
	}
	stacked := func() layout.Node {
		col := append([]layout.Node(nil), text...)
		if s.Control != nil {
			col = append(col, layout.Row{NodeBase: layout.NodeBase{PadTop: 1, Gap: 1, NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{s.Control, reset}})
		}
		return layout.Col{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), PadLeft: 1, PadRight: 1}, Children: col}
	}
	if s.Stacked || s.Control == nil {
		return stacked()
	}
	w := s.ControlW
	if w <= 0 {
		w = SettingControlW
	}
	cells := func(points int) int { return (points + 7) / 8 }
	side := layout.Row{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), Gap: 2, PadLeft: 1, PadRight: 1}, Align: layout.AlignCenter, Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: text},
		layout.Row{NodeBase: layout.NodeBase{W: layout.Points(w).Cells(cells(w)), NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{layout.NewSpacer(), s.Control}},
		reset,
	}}
	least := w + settingTextMin + actionPoints + 48 // the gaps and the row's padding
	return layout.Fit{Preferred: side, Fallback: stacked(), MinWidth: layout.Points(least).Cells(cells(least))}
}
