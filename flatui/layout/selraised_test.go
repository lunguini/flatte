package layout

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte/theme"
)

// A row selected on a card (raised, or tinted over the content) stands
// off the card as an unfocused selection must (theme.
// SelectionInactiveContrast), and its text stays readable, in every
// built-in theme, light and dark.
func TestSelectionRaisedReadsOnACard(t *testing.T) {
	for _, named := range theme.Builtin() {
		for _, dark := range []bool{false, true} {
			p := named.Theme.Palette(dark)
			sel, _ := FillColor(p, FillSelectionRaised)
			for name, card := range map[string]color.NRGBA{"raised": p.Raised, "tinted": theme.Over(p.Tint, p.Content)} {
				if r := theme.Contrast(sel, card); r < theme.SelectionInactiveContrast {
					t.Errorf("%s dark=%v: %.3f off a %s card, want %.2f", named.Name, dark, r, name, theme.SelectionInactiveContrast)
				}
			}
			if c := theme.Contrast(p.Text, sel); c < 4.5 {
				t.Errorf("%s dark=%v: text contrast %.2f on it", named.Name, dark, c)
			}
		}
	}
}
