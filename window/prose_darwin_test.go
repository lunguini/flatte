package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// measureProse gives every byte boundary's x: the runs' shaped widths
// laid end to end, each run in its font, a byte inside a character at its
// start, never running back.
func TestMeasureProse(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	th := newTheme(themeFor(nil, true, nil))
	runs := []layout.Run{{Text: "Wide é "}, {Text: "bold", Style: layout.TextStyle{Bold: true}}, {Text: " code", Style: layout.TextStyle{Role: layout.TextCode}}}
	xs := th.measureProse(runs, 1)
	text := "Wide é bold code"
	if len(xs) != len(text)+1 || xs[0] != 0 {
		t.Fatalf("%d offsets from %v, want %d from 0", len(xs), xs[0], len(text)+1)
	}
	for i := 1; i < len(xs); i++ {
		if xs[i] < xs[i-1] {
			t.Fatalf("offset %d runs back: %v", i, xs)
		}
	}
	if xs[6] != xs[5] { // é's second byte at its start
		t.Errorf("é's second byte at %v, its start %v", xs[6], xs[5])
	}
	plain := th.proseFont(false, false, false, 1).width("Wide é ")
	bold := th.proseFont(true, false, false, 1).width("bold")
	code := th.proseFont(false, false, true, 1).width(" code")
	if xs[8] != plain || xs[12] != plain+bold || xs[len(text)] != plain+bold+code {
		t.Errorf("run ends %v %v %v, want %v %v %v", xs[8], xs[12], xs[len(text)], plain, plain+bold, plain+bold+code)
	}
	// Proportional: an i is narrower than a W, unlike the code font's cells.
	ws := th.measureProse([]layout.Run{{Text: "Wi"}}, 1)
	if !(ws[2]-ws[1] < ws[1]-ws[0]) {
		t.Errorf("i %v not narrower than W %v", ws[2]-ws[1], ws[1])
	}
	// At a scale the text is larger.
	if big := th.measureProse([]layout.Run{{Text: "Wi"}}, 2); !(big[2] > 1.8*ws[2]) {
		t.Errorf("at 2: %v, at 1: %v", big[2], ws[2])
	}
}

// A window draws a prose line's text at the points its X gives: a W
// placed 40 points in has its ink there, not at its cell column.
func TestSnapshotProseLine(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	red := color.NRGBA{0xff, 0, 0, 0xff}
	type st struct{}
	app := flatte.App[st]{State: &st{}, View: func(*st, flatte.RenderContext) flatte.Frame {
		return flatte.Frame{CursorStyle: &flatte.CursorStyle{Color: red}, Root: layout.Text{
			String: "W\nW", Prose: []layout.ProseLine{{X: []float64{40, 52}}},
			Caret: &layout.Caret{X: 0, Y: 0},
		}}
	}}
	img, err := Snapshot(app, Options{Width: 12, Height: 4}, 2)
	if err != nil {
		t.Fatal(err)
	}
	cell := newTheme(themeFor(nil, true, nil)).metrics().Cell(layout.FaceCode)
	at := func(x, line float64) color.Color { return img.At(int(x*2), int(line*cell.Line*2)) }
	inked := func(x0, x1, line float64) bool {
		for x := x0; x < x1; x += 0.5 {
			if r, g, b, _ := at(x, line).RGBA(); r+g+b > 3*0x8000 {
				return true
			}
		}
		return false
	}
	if inked(0, 38, 0.5) || !inked(40, 52, 0.5) {
		t.Error("prose W: want ink from 40 points in, none before")
	}
	if !inked(0, cell.Column, 1.5) {
		t.Error("the plain line's W left its first cell")
	}
	if r, g, b, _ := at(40.5, 0.5).RGBA(); r <= 0x6000 || r <= 2*g || r <= 2*b {
		t.Errorf("caret at the prose column: %v", at(40.5, 0.5))
	}
}

// A LayoutEvent carries the window's prose measure.
func TestHostLayoutCarriesMeasureProse(t *testing.T) {
	s := &faceState{}
	h, _ := newTestHostWithApp(t, faceApp(s))
	m := cellMetrics
	m.MeasureProse = func(runs []layout.Run, _ float64) []float64 { return []float64{7} }
	h.metrics = m
	h.start(400, 200)
	h.render()
	if len(s.layouts) == 0 || s.layouts[len(s.layouts)-1].MeasureProse == nil || s.layouts[len(s.layouts)-1].MeasureProse(nil, 1)[0] != 7 {
		t.Fatal("no prose measure in the layout")
	}
}

// A new theme that moves no cell (a UI font change, say) delivers a
// layout again, so the app measures prose in it.
func TestHostRedeliversLayoutForANewTheme(t *testing.T) {
	s := &faceState{}
	h, _ := newTestHostWithApp(t, faceApp(s))
	h.restyle = func(*ds.Theme) layout.Metrics { return cellMetrics }
	h.start(400, 200)
	h.render()
	n := len(s.layouts)
	other := ds.Default()
	other.Font = "Georgia"
	s.pick = &other
	h.render()
	if len(s.layouts) != n+1 {
		t.Fatalf("layouts %d, want %d", len(s.layouts), n+1)
	}
	h.render()
	if len(s.layouts) != n+1 {
		t.Fatal("redelivered an unchanged theme")
	}
}
