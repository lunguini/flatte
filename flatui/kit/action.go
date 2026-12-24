package kit

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
)

// Action is a small icon button inside a row, a tab or a pane header — a
// tab's close, a row's reveal: in a window a compact square with the hover
// wash under its icon, in a terminal its glyph. With IconNone, Glyph is text
// in both hosts and a window sizes the action to that text. Its node ID is ID.
type Action struct {
	ID       string
	Icon     layout.IconName
	Glyph    string // the terminal spelling ("": the icon's glyph); IconNone also draws it as window text
	Tooltip  string
	Disabled bool             // it can do nothing now: dimmed, with no hover; its tooltip stays
	Focused  bool             // keyboard focus rings the action and accents its glyph
	Color    layout.TextColor // of the icon (the default: secondary)
	// Bleed puts the icon's box on the node's edges, so its ink lines up
	// with the text above and below it, and its hover wash reaches out
	// past them (layout.Box.Bleed): for an action at the start or end of a
	// content column rather than between others in a bar.
	Bleed bool
	// Label is what a screen reader calls it, where the Tooltip does not
	// say which ("Close main.go"); "" is the Tooltip.
	Label string
}

func (a Action) Layout() layout.Node {
	c := a.Color
	if c == layout.ColorDefault {
		c = layout.ColorSecondary
	}
	if a.Focused {
		c = layout.ColorAccent
	}
	if a.Disabled {
		c = layout.ColorDisabled
	}
	g := a.Glyph
	if g == "" {
		g = glyph(a.Icon)
	}
	nb := layout.NodeBase{ID: a.ID, W: layout.Points(actionPoints), NoPadding: true, Tooltip: a.Tooltip, Access: layout.Access{Label: a.Label}, Box: layout.Box{Round: true, Focused: a.Focused, Interactive: a.ID != "" && !a.Disabled}}
	inset := layout.Points(actionTextInsetPoints).Cells(0)
	if a.Bleed {
		nb.W, nb.Box.Bleed = layout.Points(actionIconPoints).Cells(2), layout.Points((actionPoints-actionIconPoints)/2).Cells(0)
	}
	var children []layout.Node
	if a.Icon == layout.IconNone {
		nb.W = (layout.Size{Kind: layout.SizeAuto}).Cells(max(2, ansi.StringWidth(g)))
		if a.Bleed {
			nb.Box.Bleed, inset = inset, layout.Points(0).Cells(0)
		}
		children = []layout.Node{
			&layout.Spacer{NodeBase: layout.NodeBase{W: inset}},
			layout.Label{Text: g, Style: layout.TextStyle{Color: c}},
			&layout.Spacer{NodeBase: layout.NodeBase{W: inset}},
		}
	} else {
		children = []layout.Node{
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Grow(1)}},
			layout.Icon{NodeBase: layout.NodeBase{W: layout.Points(actionIconPoints)}, Name: a.Icon, Text: g, Style: layout.TextStyle{Color: c}},
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Grow(1)}},
		}
	}
	return layout.Row{NodeBase: nb, Align: layout.AlignCenter, Children: children}
}

// An Action's box and icon widths in a window (two cells each in a
// terminal: the glyph and a space; a longer text glyph takes its full width).
const (
	actionPoints          = 16
	actionIconPoints      = 10
	actionTextInsetPoints = 3
)

// ToggleButton is an on/off button with a short label or an icon — a find
// bar's match case: in a window a control-sized square, selected while On,
// with the hover wash under it; in a terminal its label, in the primary color while On.
// Focused draws the focus look. Its node ID is ID: clicks arrive on it,
// and flipping On (on a click, or Space or Enter while focused) is the
// app's.
type ToggleButton struct {
	ID      string
	Label   string          // the text, and an icon's terminal spelling
	Icon    layout.IconName // drawn instead of Label in a window
	Tooltip string
	On      bool
	Focused bool
	// Bleed puts the label's ink on the node's edges, the button's pressed
	// fill and hover wash reaching the control inset past them
	// (layout.Box.Bleed), instead of a control-sized square: for a toggle
	// button at the start or end of a content column.
	Bleed bool
}

func (t ToggleButton) Layout() layout.Node {
	// Off it is bare (the hover wash says it is a button); on, it is
	// pressed in: the Inset wash, darker than what it sits on, under
	// primary text.
	style := layout.TextStyle{Color: layout.ColorSecondary}
	box := layout.Box{Round: true, Interactive: t.ID != ""}
	if t.On {
		style.Color = layout.ColorPrimary
		box.Fill = layout.FillInset
	}
	nb := layout.NodeBase{ID: t.ID, W: layout.ControlSize(), H: layout.ControlSize(), Tooltip: t.Tooltip, Box: box}
	if t.Bleed {
		nb.W, nb.Box.Bleed = layout.Size{}, layout.ControlInsetSize()
	}
	return layout.Button{
		NodeBase: nb,
		Label:    t.Label, Icon: t.Icon, Style: style, Plain: true, Focused: t.Focused,
	}
}
