package window

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestUncoveredCaretClip(t *testing.T) {
	clip := layout.PointRect{W: 100, H: 100}
	caret := layout.PointRect{X: 10, Y: 20, W: 2, H: 16}
	for _, c := range []struct {
		name  string
		cover layout.PointRect
		want  layout.PointRect
	}{
		{"missed", layout.PointRect{X: 50, Y: 50, W: 10, H: 10}, clip},
		{"hidden", layout.PointRect{X: 0, Y: 0, W: 40, H: 60}, layout.PointRect{}},
		{"lower half covered", layout.PointRect{X: 0, Y: 28, W: 40, H: 60}, layout.PointRect{W: 100, H: 28}},
		{"left of it shows", layout.PointRect{X: 11, Y: 0, W: 40, H: 100}, layout.PointRect{W: 11, H: 100}},
	} {
		if got := uncovered(clip, caret, c.cover); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
