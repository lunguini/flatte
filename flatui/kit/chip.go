package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Chip is a small button shaped like a Badge: its text (and an optional
// leading icon) on its tone's tint, rounded, one line of the interface text tall, with the hover
// wash over it. It sits in a line of text, beside badges, where a full
// Button would be too tall and a link too faint. Its node ID is ID:
// clicks arrive on it. ToneNeutral (accent text on the neutral tint) is
// the usual one.
type Chip struct {
	ID      string
	Text    string
	Icon    layout.IconName // drawn before Text (IconNone: none)
	Glyph   string          // the icon's terminal spelling ("": the icon's glyph)
	Tooltip string
	Tone    Tone
}

// chipIconGap is the room between a chip's icon and its text, in points.
const chipIconGap = 3

func (c Chip) Layout() layout.Node {
	// A neutral chip's text is the accent: on the same tint as a neutral
	// Badge, it is what says "this is a button".
	style := layout.TextStyle{Role: layout.TextMeta, Color: c.Tone.color()}
	if c.Tone == ToneNeutral {
		style.Color = layout.ColorAccent
	}
	var kids []layout.Node
	if c.Icon != layout.IconNone {
		g := c.Glyph
		if g == "" {
			g = glyph(c.Icon)
		}
		kids = append(kids, layout.Icon{NodeBase: layout.NodeBase{W: layout.Points(actionPoints)}, Name: c.Icon, Text: g, Style: layout.TextStyle{Color: style.Color}},
			// A little room between the icon and its text in a window (a
			// terminal's glyph already has its cell).
			&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Points(chipIconGap).Cells(0)}})
	}
	kids = append(kids, layout.Label{Text: c.Text, Style: style})
	return layout.Row{
		NodeBase: layout.NodeBase{
			ID: c.ID, H: layout.TextLineSize(), PadLeft: 1, PadRight: 1, NoPadding: true, Tooltip: c.Tooltip,
			Box: layout.Box{Fill: c.chipFill(), Round: true, Interactive: c.ID != ""},
		},
		Align:    layout.AlignCenter,
		Children: kids,
	}
}

// chipFill is a chip's surface: a neutral chip is a control, lifted
// (FillLift) as a button is; a toned one keeps its tone's tint.
func (c Chip) chipFill() layout.Fill {
	if c.Tone == ToneNeutral {
		return layout.FillLift
	}
	return c.Tone.fill()
}
