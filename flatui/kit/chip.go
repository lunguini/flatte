package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Chip is a small button shaped like a Badge: its text (and an optional
// leading icon) on its tone's tint, rounded, one line tall, with the hover
// wash over it. It sits in a line of text, beside badges, where a full
// Button would be too tall and a link too faint. Its node ID is ID:
// clicks arrive on it. ToneNeutral is the usual one.
type Chip struct {
	ID      string
	Text    string
	Icon    layout.IconName // drawn before Text (IconNone: none)
	Glyph   string          // the icon's terminal spelling ("": the icon's glyph)
	Tooltip string
	Tone    Tone
}

func (c Chip) Layout() layout.Node {
	style := layout.TextStyle{Role: layout.TextMeta, Color: c.Tone.color()}
	if c.Tone == ToneNeutral {
		style.Color = layout.ColorDefault
	}
	var kids []layout.Node
	if c.Icon != layout.IconNone {
		g := c.Glyph
		if g == "" {
			g = glyph(c.Icon)
		}
		kids = append(kids, layout.Icon{NodeBase: layout.NodeBase{W: layout.Points(actionPoints)}, Name: c.Icon, Text: g, Style: layout.TextStyle{Color: c.Tone.color()}})
	}
	kids = append(kids, layout.Label{Text: c.Text, Style: style})
	return layout.Row{
		NodeBase: layout.NodeBase{
			ID: c.ID, H: layout.Fixed(1), PadLeft: 1, PadRight: 1, NoPadding: true, Tooltip: c.Tooltip,
			Box: layout.Box{Fill: c.Tone.fill(), Round: true, Interactive: c.ID != ""},
		},
		Align:    layout.AlignCenter,
		Children: kids,
	}
}
