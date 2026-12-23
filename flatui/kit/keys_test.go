package kit

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
)

// Each chord is its own keycap: a tile on the pressed wash in a window,
// spaced apart in a terminal.
func TestKeysPutsEachChordOnACap(t *testing.T) {
	k := Keys{Chords: []string{"⇧⌘O", "⌥⇧O"}}
	frame, _ := layout.SolveAndCompose(k.Layout(), 30, 1)
	if frame = ansi.Strip(frame); !strings.Contains(frame, " ⇧⌘O   ⌥⇧O") {
		t.Fatalf("terminal %q", frame)
	}
	var caps []layout.PointRect
	for _, op := range layout.LayoutScene(k.Layout(), 300, 40, points).Ops {
		if b, ok := op.(layout.BoxOp); ok && b.Box.Fill == layout.FillPressed {
			caps = append(caps, b.Rect)
		}
	}
	if len(caps) != 2 || caps[1].X <= caps[0].X+caps[0].W {
		t.Fatalf("keycaps %+v", caps)
	}
	for _, raw := range (Keys{Chords: []string{"⌘P"}, Disabled: true}).Layout().(layout.Row).Children {
		if l := raw.(layout.Label); l.Style.Color != layout.ColorDisabled {
			t.Fatalf("disabled cap %+v", l.Style)
		}
	}
}
