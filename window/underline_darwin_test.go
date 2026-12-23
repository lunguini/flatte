package window

import (
	"image"
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// A cell's underline style and colour reach the window: a red curly line
// under white text is red (not the text's colour) and wavy (its lowest red
// pixel changes along the run); a plain underline stays straight in the
// text's colour; spaces carry their underline too.
func TestSnapshotDrawsCellUnderlineStyleAndColor(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	snap := func(s string) (image.Image, layout.CellSize) {
		type st struct{}
		app := flatte.App[st]{State: &st{}, View: func(*st, flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Root: layout.Text{String: s}}
		}}
		img, err := Snapshot(app, Options{Width: 20, Height: 3}, 2)
		if err != nil {
			t.Fatal(err)
		}
		return img, newTheme(themeFor(nil, true, nil)).metrics().Cell(layout.FaceCode)
	}
	reddish := func(c color.Color) bool {
		r, g, b, _ := c.RGBA()
		return r > 0x6000 && r > 2*g && r > 2*b
	}
	// lowest is, per device column of the first row, the lowest red row
	// (-1: none).
	lowest := func(img image.Image, cell layout.CellSize, cols int) []int {
		out := make([]int, int(cell.Column*float64(cols)*2))
		for x := range out {
			out[x] = -1
			for y := 0; y < int(cell.Line*2); y++ {
				if reddish(img.At(x, y)) {
					out[x] = y
				}
			}
		}
		return out
	}

	img, cell := snap("\x1b[4:3;58:2::255:0:0mab  cdefgh\x1b[0m")
	low := lowest(img, cell, 10)
	seen := map[int]bool{}
	for x := 2; x < len(low)-2; x++ {
		if low[x] < 0 {
			t.Fatalf("device column %d has no red underline: %v", x, low)
		}
		if float64(low[x]) < cell.Line*2*0.6 {
			t.Fatalf("the underline at column %d is at row %d, up in the text", x, low[x])
		}
		seen[low[x]] = true
	}
	if len(seen) < 3 {
		t.Fatalf("the curly underline is flat: rows %v", seen)
	}

	img, cell = snap("\x1b[4mabcdefgh\x1b[0m")
	for x, y := range lowest(img, cell, 8) {
		if y >= 0 {
			t.Fatalf("a plain underline drew red at column %d", x)
		}
	}
}
