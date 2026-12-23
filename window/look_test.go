package window

import (
	"fmt"
	"image/color"
	"testing"

	ds "github.com/lunguini/flatte/theme"
)

// Controls follow the design: the medium radius per roundness seed, the
// palette's focus, washes and accent.
func TestLookFollowsDesign(t *testing.T) {
	for _, tc := range []struct {
		r            ds.Roundness
		radius, chck float64
	}{{ds.Subtle, 8, 4}, {ds.Square, 0, 0}, {ds.Round, 12, 4}} {
		d := ds.Default().With(ds.Seeds{Roundness: tc.r})
		l := fromDesign(&d, true).look()
		if l.radius != tc.radius || l.check != tc.chck {
			t.Errorf("roundness %v: radius %v check %v, want %v %v", tc.r, l.radius, l.check, tc.radius, tc.chck)
		}
	}
	d := ds.Default()
	for _, dark := range []bool{true, false} {
		p := d.Palette(dark)
		l := fromDesign(&d, dark).look()
		if l.focus != rgbaOf(p.Focus) || l.hover != rgbaOf(p.Hover) || l.pressed != rgbaOf(p.Pressed) ||
			l.accent != rgbaOf(p.Accent) || l.fill != rgbaOf(p.Fill()) || l.fillHot != rgbaOf(p.AccentHover) || l.onAccent != rgbaOf(p.OnAccent) ||
			l.field != rgbaOf(p.Field) || l.border != rgbaOf(p.ControlBorder) {
			t.Errorf("dark=%v: look %+v not the palette's", dark, l)
		}
		if l.focusWidth != 2 || l.control != 1 {
			t.Errorf("strokes %v %v", l.focusWidth, l.control)
		}
	}
}

// A Theme an app set field by field keeps its own accent, field, border
// and radius.
func TestLookKeepsAppColors(t *testing.T) {
	th := Dark()
	th.Accent, th.Field, th.Border, th.Radius = color.RGBA{0xff, 0x80, 0, 0xff}, color.RGBA{1, 2, 3, 0xff}, color.RGBA{9, 9, 9, 0xff}, 3
	l := th.look()
	if l.accent != rgbaOf(th.Accent) || l.focus != rgbaOf(th.Accent) || l.field != rgbaOf(th.Field) || l.border != rgbaOf(th.Border) {
		t.Errorf("app colors lost: %+v", l)
	}
	if l.onAccent != (rgba{0.04, 0.07, 0.13, 1}) {
		t.Errorf("text on a light orange accent %+v", l.onAccent)
	}
	if l.radius != 4 || l.check != 3 {
		t.Errorf("app radius: %v %v", l.radius, l.check)
	}
	th.Radius = -1
	if l := th.look(); l.radius != 0 || l.check != 0 {
		t.Errorf("square: %v %v", l.radius, l.check)
	}
}

func TestWash(t *testing.T) {
	l := Dark().look()
	if w := l.wash(0, 0); w.A != 0 {
		t.Errorf("idle wash %+v", w)
	}
	if w := l.wash(1, 0); w != l.hover {
		t.Errorf("hover %+v, want %+v", w, l.hover)
	}
	if w := l.wash(1, 1); w != l.pressed {
		t.Errorf("pressed %+v, want %+v", w, l.pressed)
	}
	bg := rgba{0.1, 0.1, 0.1, 1}
	if got := l.hover.over(bg); got.A != 1 || got.R <= bg.R {
		t.Errorf("white wash over dark %+v", got)
	}
}

// A disabled control fades: an opaque color toward the ground, a
// translucent wash by its opacity, so neither gets heavier.
func TestDimmedFadesWashesByOpacity(t *testing.T) {
	bg := rgba{1, 1, 1, 1}
	wash := rgba{0, 0, 0, 0.06}
	if got := dimmed(wash, bg, true); got.A >= wash.A || got.R != 0 {
		t.Errorf("a disabled wash %+v, want fainter than %+v", got, wash)
	}
	if got := dimmed(rgba{0, 0, 0, 1}, bg, true); got.A != 1 || got.R <= 0 {
		t.Errorf("a disabled opaque color %+v, want toward the ground", got)
	}
	if got := dimmed(wash, bg, false); got != wash {
		t.Errorf("an enabled color changed: %+v", got)
	}
}

// A label measured to its text's width is never cut, though the layout's
// float sums may land its rect a few ulps under that width.
func TestTextAtItsOwnWidthDoesNotOverflow(t *testing.T) {
	w := 54.55242187499999
	if overflows(w, 54.552421874999936) || !overflows(w, w-0.5) {
		t.Fatal("overflows")
	}
}

// groundNames name look.grounds.
var groundNames = [...]string{"content", "chrome", "glass over black", "glass over white", "glass over grey"}

// A slider reads in every theme Flatte ships, light and dark, opaque and
// translucent: its unfilled track against the surface (and the card on
// it), its knob against the track and the surface, its filled part
// against the surface, and its stops' dots visible yet quiet on both parts. Such a test keeps a theme from regressing it.
func TestSliderReadsInEveryTheme(t *testing.T) {
	const (
		fillMin   = 3.0 // the filled part: a lone mark's non-text contrast
		knobEdge  = 1.4 // the knob's edge or body against the surface: a shadow carries the rest in light
		knobTrack = 1.8 // the knob against the track it rides on
		dotMin    = 1.4 // a dot against its part: visible
		dotMax    = 2.5 // and quiet: no louder than the track itself
	)
	for _, named := range ds.Builtin() {
		for _, dark := range []bool{false, true} {
			name := fmt.Sprintf("%s dark=%v", named.Name, dark)
			th := named.Theme
			l := fromDesign(&th, dark).look()
			p := th.Palette(dark)
			title := rgbaOf(p.Text)
			var grounds []rgba // each ground bare and under a card's tint
			var names []string
			for i, g := range l.grounds {
				grounds, names = append(grounds, g, l.tint.over(g)), append(names, groundNames[i], groundNames[i]+" card")
			}
			for i, g := range grounds {
				cs := l.sliderColors(g, title, nil)
				if r := contrastRatio(cs.track.over(g), g); r < sliderTrackContrast-0.05 {
					t.Errorf("%s: track on %s %.2f:1, want %.1f", name, names[i], r, sliderTrackContrast)
				}
				// The knob is drawn over what is under it: its body, or its edge
				// where the body is the surface's own color, stands off the ground.
				if r := max(contrastRatio(cs.knob, g), contrastRatio(cs.edge.over(g), g)); r < knobEdge {
					t.Errorf("%s: knob on %s %.2f:1, want %.1f", name, names[i], r, knobEdge)
				}
				if r := contrastRatio(cs.knob, cs.track.over(g)); r < knobTrack {
					t.Errorf("%s: knob on the track on %s %.2f:1, want %.1f", name, names[i], r, knobTrack)
				}
			}
			// The filled part and the dots, on the opaque surfaces and a card.
			for _, g := range grounds[:4] {
				cs := l.sliderColors(g, title, nil)
				if r := contrastRatio(cs.fill, g); r < fillMin {
					t.Errorf("%s: filled part %.2f:1 on %v, want %.1f", name, r, g, fillMin)
				}
				on, off := cs.dotOn.over(cs.fill), cs.dotOff.over(cs.track.over(g))
				if r := contrastRatio(on, cs.fill); r < dotMin {
					t.Errorf("%s: dot on the fill %.2f:1, want %.1f", name, r, dotMin)
				}
				if r := contrastRatio(off, cs.track.over(g)); r < dotMin {
					t.Errorf("%s: dot on the track %.2f:1, want %.1f", name, r, dotMin)
				}
				if r := contrastRatio(on, cs.fill); r > dotMax {
					t.Errorf("%s: dot on the fill %.2f:1 is louder than %.1f", name, r, dotMax)
				}
				if r := contrastRatio(off, cs.track.over(g)); r > dotMax {
					t.Errorf("%s: dot on the track %.2f:1 is louder than %.1f", name, r, dotMax)
				}
			}
		}
	}
}
