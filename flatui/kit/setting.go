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
// gutter for Reset (a ResetAction), kept empty while there is none: a
// reset that comes and goes rewraps and moves nothing, and every row's
// control ends at the same edge. In a kit.Section with Gutter the gutter
// lies inside the card's margin, beside the row. A Modified value draws
// the name in the accent.
type Setting struct {
	ID          string
	Name        string
	Description string
	Control     layout.Node
	// Stacked puts the control under the name and description instead of
	// beside them, for a column too narrow to share.
	Stacked bool
	// Modified: the value differs from its default; the name is drawn in
	// the accent, NameTip its tooltip (the app's words for what changed).
	Modified bool
	NameTip  string
	// Reset is what the gutter shows (nil: nothing): a ResetAction while
	// the value is not its default. Clicks arrive on its ID; putting the
	// default back is the app's.
	Reset layout.Node
	// NoReset omits the reserved space in forms that never offer a row reset.
	// A supplied Reset always takes precedence.
	NoReset bool
	// ControlW is the control column's width beside the text, in points
	// (a terminal: a cell per 8; zero: SettingControlW). A control wider
	// than the column widens it; a row too narrow for the column and
	// settingTextMin of text stacks. Stacked rows ignore it.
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
		name.Color, tip = layout.ColorAccent, s.NameTip
	}
	var text []layout.Node
	if s.Name != "" {
		text = append(text, layout.Label{NodeBase: layout.NodeBase{Tooltip: tip}, Text: s.Name, Style: name, Wrap: true})
	}
	if s.Description != "" {
		text = append(text, layout.Label{Text: s.Description, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true})
	}
	// Reserve the gutter across edits unless the form opts out. It
	// is the control's height, level with the control: beside it on a row
	// that stacks.
	gutter := emptyGutter()
	if s.NoReset && s.Reset == nil {
		gutter.W = layout.Points(0).Cells(0)
	}
	if s.Reset != nil {
		gutter.Children = []layout.Node{
			layout.NewSpacer(), s.Reset, layout.NewSpacer(),
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Points(settingGutterW - settingResetCol).Cells(1)}},
		}
	}
	stacked := func() layout.Node {
		col := append([]layout.Node(nil), text...)
		if s.Control != nil {
			col = append(col, layout.Row{NodeBase: layout.NodeBase{PadTop: min(len(text), 1), NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{s.Control}})
		}
		// The gutter is level with a stacked control, at the bottom; with
		// no control the text is centred beside it, as a row's is.
		align := layout.AlignEnd
		if s.Control == nil {
			align = layout.AlignCenter
		}
		row := layout.Row{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), NoPadding: true, Access: s.access()}, Align: align, Children: []layout.Node{
			layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: 1, PadRight: 1}, Children: col},
			gutter,
		}}
		if s.Control == nil {
			return row
		}
		// The text line includes room above its ink. A stacked control's
		// bezel reaches its bottom edge, so balance it below the whole row
		// (including the reset, which must stay level with the control).
		row.ID, row.Access = "", layout.Access{}
		return layout.Col{NodeBase: layout.NodeBase{ID: s.ID, Access: s.access(), W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{row,
			&layout.Spacer{NodeBase: layout.NodeBase{H: layout.Points(4).Cells(0)}},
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
	// The control column is ControlW wide, or the control's own width when
	// that is more: a column holding an invisible ControlW-wide strip over
	// the control is as wide as the larger, and rows whose controls fit
	// still end their text at one edge.
	column := layout.Col{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{
		&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Points(w).Cells(cells(w)), H: layout.Points(0).Cells(0)}},
		layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{layout.NewSpacer(), s.Control}},
	}}
	beside := func(text layout.Node, gutter layout.Node) layout.Node {
		return layout.Row{NodeBase: layout.NodeBase{ID: s.ID, W: layout.Grow(1), NoPadding: true, Access: s.access()}, Align: layout.AlignCenter, Children: []layout.Node{
			layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 2, PadLeft: 1, PadRight: 1}, Align: layout.AlignCenter, Children: []layout.Node{text, column}},
			gutter,
		}}
	}
	side := beside(layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: text}, gutter)
	// What the row needs to share: the least text, the column at its
	// width, the gutter, and the gap and padding between.
	least := settingTextMin + 32
	need := layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{
		&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Points(least).Cells(cells(least))}},
		column,
		&layout.Spacer{NodeBase: layout.NodeBase{W: gutter.W}},
	}}
	return layout.Fit{Preferred: side, Fallback: stacked(), Measure: need}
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

// ResetAction is a Setting's reset (Setting.Reset): a small round button
// with the reset icon, a wash at rest so it reads as a button in the
// card's margin, tooltip the app's words ("Reset to default").
func ResetAction(id, tooltip string) layout.Node {
	return Action{ID: id, Tooltip: tooltip}.LayoutReset()
}

// LayoutReset draws the action as a setting reset. It uses the reset icon
// and glyph while keeping the action's focus, ID and tooltip.
func (a Action) LayoutReset() layout.Node {
	a.Icon, a.Glyph = layout.IconReset, "↺"
	b := a.Layout().(layout.Row)
	b.W, b.H = layout.Points(settingResetPoints).Cells(2), layout.Points(settingResetPoints).Cells(1)
	b.Box.Pill, b.Box.Fill = true, layout.FillPressed
	return b
}
