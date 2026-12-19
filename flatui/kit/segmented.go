package kit

import (
	"strconv"

	"github.com/lunguini/flatte/flatui/layout"
)

// Segmented shows a few options side by side while they fit; when narrow it
// shows a popup button with the chosen option. Option i's node ID is ID +
// ":" + its index (OptionID). The app owns Open and Highlighted; Tooltip is
// optional.
type Segmented struct {
	ID          string
	Options     []string
	Selected    int
	Focused     bool
	Disabled    bool
	Tooltip     string // help text for the choice
	Open        bool   // show the popup menu in the narrow layout
	Highlighted int    // option to highlight while Open; an invalid value uses Selected
}

// SegmentInset is how far, in points, each option's fill (the chosen
// one's accent, a hover wash) stands inside the track: the rim of track
// around the selection.
const SegmentInset = 2

// OptionID is the node ID of a Segmented's option i.
func OptionID(id string, i int) string { return id + ":" + strconv.Itoa(i) }

func (s Segmented) Layout() layout.Node {
	if s.Disabled {
		s.Focused, s.Open = false, false
	}
	kids := make([]layout.Node, len(s.Options))
	for i, o := range s.Options {
		chosen := i == s.Selected
		style := layout.TextStyle{Color: layout.ColorSecondary}
		box := layout.Box{Round: true, Interactive: !s.Disabled, InsetX: SegmentInset, InsetY: SegmentInset}
		if chosen {
			style = layout.TextStyle{Role: layout.TextStrong, Color: layout.ColorOnAccent}
			box = layout.Box{Round: true, Fill: layout.FillAccent, InsetX: SegmentInset, InsetY: SegmentInset}
			if s.Disabled {
				box.Fill = layout.FillSelectionInactive
				style.Color = layout.ColorSecondary
			}
		}
		// The options sit in a lifted track (a control's surface, lighter
		// than the page); the chosen one is the selection, filled with the
		// accent under on-accent text and inset SegmentInset points from
		// the track's edges, so a rim of the track frames it on any
		// surface and in every theme, with no edge of its own. Focus rings
		// the track in a window — one edge around the control, not a
		// second around the selection — and marks the chosen option in a
		// terminal. A plain Button fills the track's height and centers its
		// label, a step from either side. (A terminal ignores the inset:
		// the chosen option's cells are accent.)
		kids[i] = layout.Button{
			NodeBase: layout.NodeBase{ID: OptionID(s.ID, i), PadLeft: 1, PadRight: 1, NoPadding: true, Tooltip: s.Tooltip, Box: box,
				Access: layout.Access{Role: layout.AccessRadio, Label: o, Checked: chosen}},
			Label: o, Style: style, Plain: true, Disabled: s.Disabled, Focused: chosen && s.Focused,
		}
	}
	wide := layout.Row{
		NodeBase: layout.NodeBase{ID: s.ID, H: layout.ControlSize(), NoPadding: true, Tooltip: s.Tooltip, Box: layout.Box{Fill: layout.FillLift, Round: true, Focused: s.Focused},
			Access: layout.Access{Role: layout.AccessGroup}},
		Align: layout.AlignStretch, Children: kids,
	}
	return layout.Fit{Preferred: wide, Fallback: s.popup()}
}

func (s Segmented) popup() layout.Node {
	label := "Select"
	if s.Selected >= 0 && s.Selected < len(s.Options) {
		label = s.Options[s.Selected]
	}
	button := layout.Button{NodeBase: layout.NodeBase{ID: s.ID, Tooltip: s.Tooltip}, Label: label, Disabled: s.Disabled, Chevron: layout.IconChevronDown, Focused: s.Focused}
	if !s.Open || len(s.Options) == 0 {
		return button
	}
	selected := s.Selected
	highlighted := s.Highlighted
	if highlighted < 0 || highlighted >= len(s.Options) {
		highlighted = selected
	}
	// The menu is the popover recipe's: a check on the chosen option, the
	// highlight the row's selection, rows inset in a raised panel.
	rows := make([]ListRow, len(s.Options))
	for i, option := range s.Options {
		rows[i] = ListRow{ID: OptionID(s.ID, i), Icon: layout.IconBlank, Glyph: " ", Title: option, Selected: i == highlighted, Active: true}
		if i == selected {
			rows[i].Icon, rows[i].Glyph = layout.IconCheck, "✓"
		}
	}
	menu := Popover{ID: s.ID + ":menu", Anchor: s.ID, Rows: rows}.Layout()
	return layout.Row{Children: []layout.Node{button, menu}}
}
