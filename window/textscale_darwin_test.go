package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// Text.Scale mixes sizes in one grid: a line at 2 is set in the face's
// font at twice the size, is two cells tall and its columns two wide, and
// its caret follows; the line below starts two cells down.
func TestSnapshotScaledGridLines(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	red := color.NRGBA{0xff, 0, 0, 0xff}
	type st struct{}
	app := flatte.App[st]{State: &st{}, View: func(*st, flatte.RenderContext) flatte.Frame {
		return flatte.Frame{CursorStyle: &flatte.CursorStyle{Color: red}, Root: layout.Text{
			String: "M\nM", Scale: []float64{2},
			Caret: &layout.Caret{X: 1, Y: 0}, Carets: []layout.Caret{{X: 0, Y: 1}},
		}}
	}}
	img, err := Snapshot(app, Options{Width: 10, Height: 6}, 2)
	if err != nil {
		t.Fatal(err)
	}
	cell := newTheme(themeFor(nil, true, nil)).metrics().Cell(layout.FaceCode)
	px := func(col, line float64) color.Color { // col columns and line lines into the grid, in points
		return img.At(int(col*cell.Column*2), int(line*cell.Line*2))
	}
	sum := func(c color.Color) int {
		r, g, b, _ := c.RGBA()
		return int(r) + int(g) + int(b)
	}
	reddish := func(c color.Color) bool {
		r, g, b, _ := c.RGBA()
		return r > 0x6000 && r > 2*g && r > 2*b
	}
	bg := sum(px(9, 0.5))
	ink := func(c color.Color) bool { return sum(c) > bg+0x3000 } // light on the dark ground
	// Line 0's caret, one column in, sits two base columns in and is drawn
	// with the doubled font: taller than a cell, within its two-cell line.
	if !reddish(px(2.02, 1.4)) || reddish(px(2.02, 0.1)) || reddish(px(2.02, 1.9)) {
		t.Error("scaled caret: want it two columns in, taller than a cell, within its two-cell line")
	}
	// Line 1's caret starts two cells down and is one cell's font tall.
	if !reddish(px(0.02, 2.5)) || reddish(px(0.02, 1.9)) || reddish(px(0.02, 3.0)) {
		t.Error("the caret after a scaled line: want one cell's height, two cells down")
	}
	// The M, at twice the size, has ink a cell and a third down (a one-cell
	// glyph ends within its cell) and a column and a half in (one cell wide
	// at one), and nothing beyond its two columns or below its two-cell line.
	if !ink(px(0.02, 1.3)) || !ink(px(1.5, 0.9)) {
		t.Errorf("scaled glyph at %v and %v, want ink", px(0.02, 1.3), px(1.5, 0.9))
	}
	if ink(px(2.6, 1.0)) || ink(px(0.02, 1.9)) {
		t.Errorf("ink at %v or %v beyond the scaled glyph", px(2.6, 1.0), px(0.02, 1.9))
	}
}

// ScaleFrom keeps a gutter at size 1: its digit is a base glyph centred in
// the scaled line, and the scaled text starts right after the gutter.
func TestSnapshotScaledLineKeepsItsGutter(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	type st struct{}
	app := flatte.App[st]{State: &st{}, View: func(*st, flatte.RenderContext) flatte.Frame {
		return flatte.Frame{Root: layout.Text{String: "█ █\n█ █", Scale: []float64{2}, ScaleFrom: 2}}
	}}
	img, err := Snapshot(app, Options{Width: 10, Height: 6}, 2)
	if err != nil {
		t.Fatal(err)
	}
	cell := newTheme(themeFor(nil, true, nil)).metrics().Cell(layout.FaceCode)
	px := func(col, line float64) color.Color { return img.At(int(col*cell.Column*2), int(line*cell.Line*2)) }
	lit := func(c color.Color) bool { r, g, b, _ := c.RGBA(); return r+g+b > 3*0x8000 }
	// The gutter's block is one cell, centred in the two-line row: lit at
	// the row's middle, dark at its top and bottom quarter and past its
	// one column.
	if !lit(px(0.5, 1.0)) || lit(px(0.5, 0.2)) || lit(px(0.5, 1.8)) || lit(px(1.5, 1.0)) {
		t.Errorf("gutter block: middle %v top %v bottom %v right %v", px(0.5, 1.0), px(0.5, 0.2), px(0.5, 1.8), px(1.5, 1.0))
	}
	// The scaled block starts at column 2 and is two columns wide, two
	// lines tall.
	if !lit(px(2.2, 0.2)) || !lit(px(3.8, 1.8)) || lit(px(4.3, 1.0)) {
		t.Errorf("scaled block: %v %v, past it %v", px(2.2, 0.2), px(3.8, 1.8), px(4.3, 1.0))
	}
}
