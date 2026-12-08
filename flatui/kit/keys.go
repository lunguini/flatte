package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Keys is a command's shortcuts, each chord on its own keycap: a small
// rounded tile on the pressed wash, its text in the meta role, a cell
// apart. A terminal shows each chord a space in on either side, so two
// read apart without a fill. Disabled greys them (a binding that does not
// apply here).
type Keys struct {
	Chords   []string
	Disabled bool
}

func (k Keys) Layout() layout.Node {
	color := layout.ColorSecondary
	if k.Disabled {
		color = layout.ColorDisabled
	}
	caps := make([]layout.Node, 0, len(k.Chords))
	for _, c := range k.Chords {
		caps = append(caps, layout.Label{
			NodeBase: layout.NodeBase{PadLeft: 1, PadRight: 1, NoPadding: true, Box: layout.Box{Fill: layout.FillPressed, Round: true, Tight: true}},
			Text:     c, Style: layout.TextStyle{Role: layout.TextMeta, Color: color},
		})
	}
	return layout.Row{NodeBase: layout.NodeBase{Gap: 1, NoPadding: true}, Align: layout.AlignCenter, Children: caps}
}
