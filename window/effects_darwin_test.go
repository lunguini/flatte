package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// neonTheme is the built-in Neon theme's dark window theme.
func neonTheme(t *testing.T) theme {
	t.Helper()
	n, ok := ds.ByName("neon")
	if !ok {
		t.Fatal("no neon theme")
	}
	return newTheme(fromDesign(&n, true))
}

// A theme with an accent end fades its primary button and its accent
// edge along their length; the default's stay solid.
func TestAccentFillsFade(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Col{NodeBase: layout.NodeBase{Pad: 1}, Children: []layout.Node{
		layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "b", W: layout.Points(120)}, Label: "", Default: true}, layout.NewSpacer()}},
		layout.Row{Children: []layout.Node{layout.Label{NodeBase: layout.NodeBase{ID: "tab", W: layout.Points(120), Box: layout.Box{Fill: layout.FillContent, Edge: layout.SideTop}}, Text: ""}, layout.NewSpacer()}},
	}}
	scene := layout.LayoutScene(root, 30*m.Column, 6*m.Line, m)
	for name, th := range map[string]theme{"neon": neonTheme(t), "default": darkTheme} {
		img := renderImage(scene, th, m, 30*m.Column, 6*m.Line, 2, nil, presentation{})
		at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
		b, tab := scene.Rects["b"], scene.Rects["tab"]
		left, right := at(b.X+6, b.Y+b.H/2), at(b.X+b.W-6, b.Y+b.H/2)
		tabLeft, tabRight := at(tab.X+2, tab.Y+0.5), at(tab.X+tab.W-2, tab.Y+0.5)
		if !th.lk.fades() {
			if !near(left, right, 2) || !near(tabLeft, tabRight, 2) {
				t.Errorf("%s: solid accent fills vary: button %v..%v, tab %v..%v", name, left, right, tabLeft, tabRight)
			}
			continue
		}
		if !near(left, toColor(th.lk.fill), 24) || !near(right, toColor(th.lk.accentEnd), 24) {
			t.Errorf("%s: button %v..%v, want the accent fill %v fading to %v", name, left, right, th.lk.fill, th.lk.accentEnd)
		}
		if near(tabLeft, tabRight, 12) {
			t.Errorf("%s: the accent edge does not fade: %v..%v", name, tabLeft, tabRight)
		}
	}
}

// A theme's glow lights just outside a focus ring; the default has none.
// An app's own accent is solid, its glow in that accent.
func TestFocusGlows(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Col{NodeBase: layout.NodeBase{Pad: 2}, Children: []layout.Node{
		layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "b"}, Label: "Button", Focused: true}, layout.NewSpacer()}},
	}}
	scene := layout.LayoutScene(root, 30*m.Column, 6*m.Line, m)
	for name, th := range map[string]theme{"neon": neonTheme(t), "default": darkTheme} {
		img := renderImage(scene, th, m, 30*m.Column, 6*m.Line, 2, nil, presentation{})
		b := scene.Rects["b"]
		bez := controlBezel(b)
		// A point past the ring's outer edge (1 point clear, the focus stroke wide).
		out := bez.Origin.Y - 1 - th.lk.focusWidth - 1
		c := img.At(int((b.X+b.W/2)*2), int(out*2))
		lit := !near(c, toColor(th.bg), 3)
		if lit != th.lk.glows() {
			t.Errorf("%s: past the focus ring %v (background %v), glow %v", name, c, th.bg, th.lk.glows())
		}
	}
	own := fromDesign(func() *ds.Theme { n, _ := ds.ByName("neon"); return &n }(), true)
	own.Accent = color.NRGBA{0x20, 0xc0, 0x60, 0xff}
	lk := newTheme(own).lk
	if lk.fades() || !lk.glows() || lk.glow.G < lk.glow.R {
		t.Errorf("an app's own accent: fades %v, glow %v", lk.fades(), lk.glow)
	}
}

// The caret glows around a bar; the damage a blink repaints covers it.
func TestCaretGlows(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	scene := layout.LayoutScene(layout.Col{}, 20*m.Column, 4*m.Line, m)
	cursor := &flatte.Cursor{X: 5, Y: 1}
	for name, th := range map[string]theme{"neon": neonTheme(t), "default": darkTheme} {
		// The caret a cursor places at column 5, row 1: a bar at the cell's
		// left; 2 points left of it is lit.
		img := renderImage(scene, th, m, 20*m.Column, 4*m.Line, 2, cursor, presentation{})
		x, y := 5*m.Column-2, 1*m.Line+m.Line/2
		c := img.At(int(x*2), int(y*2))
		if lit := !near(c, toColor(th.bg), 3); lit != th.lk.glows() {
			t.Errorf("%s: beside the caret %v, glow %v", name, c, th.lk.glows())
		}
	}
	if caretReach < 2+glowBlur {
		t.Errorf("a blink repaints %v points round the caret, the glow reaches %v", caretReach, 2+glowBlur)
	}
}
