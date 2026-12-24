package window

import (
	"fmt"
	"math"
	"testing"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// textScaled is the default design at a density with its interface text at
// body points (code stays at its size).
func textScaled(d ds.Density, body float64) *ds.Theme {
	th := ds.Default().With(ds.Seeds{Density: d})
	k := body / th.Type.Body.Size
	for _, s := range []*ds.TextSpec{&th.Type.PageTitle, &th.Type.Title, &th.Type.Body, &th.Type.Meta, &th.Type.Caption} {
		s.Size, s.Line = s.Size*k, s.Line*k
	}
	return &th
}

// eachTextSize runs f over the interface text sizes an app offers in every
// density, with that theme and the scene of a row, a menu row, a tab strip
// and a popover's field, each with a chip or an icon.
func eachTextSize(t *testing.T, f func(t *testing.T, body float64, design *ds.Theme, th theme, m layout.Metrics, s layout.Scene)) {
	t.Helper()
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	row := func(id string, menu bool) layout.Node {
		return kit.ListRow{ID: id, Icon: layout.IconFile, Title: "gypsy", Menu: menu, Trailing: []layout.Node{kit.Chip{ID: id + ".chip", Text: "12", Icon: layout.IconBranch}.Layout()}}.Layout()
	}
	root := layout.Col{Children: []layout.Node{
		row("row", false), row("menu", true),
		kit.Tabs{ID: "tabs", Tabs: []kit.Tab{{ID: "tab", Label: "gypsy", Icon: layout.IconFile, Close: "x"}}}.Layout(),
		kit.Popover{ID: "pop", Field: layout.Input{NodeBase: layout.NodeBase{ID: "field"}, Value: "gypsy"}}.Layout(),
	}}
	for _, body := range []float64{13, 15, 18} {
		for name, d := range map[string]ds.Density{"regular": ds.Regular, "compact": ds.Compact, "comfortable": ds.Comfortable} {
			t.Run(fmt.Sprintf("%s/%g", name, body), func(t *testing.T) {
				design := textScaled(d, body)
				th := newTheme(fromDesign(design, false))
				m := th.metrics()
				m.Access = true
				f(t, body, design, th, m, layout.LayoutScene(root, 600, 400, m))
			})
		}
	}
}

// At every interface text size and density the heights are the design's
// fitted to the text, laid out and read out alike, and no line is cut.
func TestRowsFitTheirText(t *testing.T) {
	eachTextSize(t, func(t *testing.T, body float64, design *ds.Theme, th theme, m layout.Metrics, s layout.Scene) {
		if line := th.font(fontKey{}).pitch(); m.Sizes != design.Size.Fit(line) || m.Sizes.Line != line {
			t.Errorf("sizes %+v are not the design's fitted to %v", m.Sizes, line)
		}
		if body == 13 && m.Sizes != design.Size {
			t.Errorf("the default text moved the sizes: %+v, want %+v", m.Sizes, design.Size)
		}
		for id, want := range map[string]float64{
			"row": m.Sizes.Row, "menu": m.Sizes.MenuRow, "tabs": m.Sizes.Tab, "tab": m.Sizes.Tab,
			"row.chip": m.Sizes.Line, "field": m.Sizes.Line,
		} {
			if got := s.Rects[id].H; got != want {
				t.Errorf("%s is %v tall, want %v", id, got, want)
			}
		}
		for _, n := range s.Access { // a screen reader's box is the row laid out
			if n.ID == "row" && n.Rect != s.Rects["row"] {
				t.Errorf("row %+v, read at %+v", s.Rects["row"], n.Rect)
			}
		}
		for _, op := range s.Ops {
			op, ok := op.(layout.TextOp)
			if !ok {
				continue
			}
			f := th.styleFont(op.Style)
			if op.Rect.H < f.pitch() {
				t.Errorf("%q has %v for its line of %v", op.Text, op.Rect.H, f.pitch())
			}
			ln := th.opText(op).layout(op)[0]
			low := ln.y + (ln.pitch-ln.height)/2 + ln.ascent + f.descent
			if low > op.Clip.Y+op.Clip.H || low > op.Rect.Y+op.Rect.H {
				t.Errorf("the tails of %q are cut at %v, they reach %v", op.Text, op.Rect.Y+op.Rect.H, low)
			}
		}
	})
}

// Code set larger than the interface leaves a chip and a popover's field
// at their own text's height.
func TestChipIsNotACodeLine(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	design := ds.Default()
	design.Type.Code.Size = 24
	m := newTheme(fromDesign(&design, false)).metrics()
	s := layout.LayoutScene(layout.Row{Align: layout.AlignCenter, Children: []layout.Node{
		kit.Chip{ID: "chip", Text: "12"}.Layout(),
		kit.Popover{ID: "pop", Field: layout.Input{NodeBase: layout.NodeBase{ID: "field"}}}.Layout(),
	}}, 600, 400, m)
	for _, id := range []string{"chip", "field"} {
		if h := s.Rects[id].H; h != 19 {
			t.Errorf("%s %v tall beside 24pt code, want its text's 19", id, h)
		}
	}
}

// At every size a row's title, a tab's label and a chip's number sit on the
// middle of the icon beside them, and the number on the title's baseline.
func TestTextSitsBesideItsIcon(t *testing.T) {
	eachTextSize(t, func(t *testing.T, body float64, _ *ds.Theme, th theme, _ layout.Metrics, s layout.Scene) {
		var middle, title float64
		for _, op := range s.Ops {
			switch op := op.(type) {
			case layout.IconOp:
				middle = op.Rect.Y + op.Rect.H/2
			case layout.TextOp:
				f := th.styleFont(op.Style)
				ln := th.opText(op).layout(op)[0]
				base := ln.y + (ln.pitch-ln.height)/2 + ln.ascent
				if off := base - (f.ascent-f.descent)/2 - middle; math.Abs(off) > 0.5 {
					t.Errorf("%q sits %.2f off its icon", op.Text, off)
				}
				if op.Text != "12" {
					title = base
				} else if off := base - title; math.Abs(off) > body/30 {
					// Smaller text centered beside larger: a thirtieth of an
					// em (under half a point at the default text) higher.
					t.Errorf("the chip's baseline is %.2f off the title's", off)
				}
			}
		}
	})
}
