package layout

import (
	"testing"

	"github.com/lunguini/flatte/theme"
)

// A row selected on a card stands off the card at least as far as an
// inactive selection stands off a list, and its text stays readable, in
// every built-in theme, light and dark.
func TestSelectionRaisedReadsOnACard(t *testing.T) {
	for _, named := range theme.Builtin() {
		for _, dark := range []bool{false, true} {
			p := named.Theme.Palette(dark)
			sel, _ := FillColor(p, FillSelectionRaised)
			onCard := theme.Contrast(sel, p.Raised)
			onList := theme.Contrast(p.SelectionInactive, p.Content)
			if onCard < onList*0.95 {
				t.Errorf("%s dark=%v: %.3f off the card, %.3f off a list", named.Name, dark, onCard, onList)
			}
			if c := theme.Contrast(p.Text, sel); c < 4.5 {
				t.Errorf("%s dark=%v: text contrast %.2f on it", named.Name, dark, c)
			}
		}
	}
}
