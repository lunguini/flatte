package window

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

func TestBaseThemesAreComplete(t *testing.T) {
	for name, th := range map[string]Theme{"dark": Dark(), "light": Light()} {
		v := reflect.ValueOf(th)
		for i := range v.NumField() {
			f := v.Field(i)
			if f.Kind() == reflect.Interface && f.IsNil() {
				t.Errorf("%s: %s is unset", name, v.Type().Field(i).Name)
			}
		}
		if th.FontSize <= 0 || th.TitleSize <= th.FontSize || th.LineSpacing < 1 || th.Radius <= 0 {
			t.Errorf("%s: sizes %+v", name, th)
		}
	}
	// Light is light: its background is brighter than its text.
	lum := func(c color.Color) uint32 { r, g, b, _ := c.RGBA(); return r + g + b }
	if l := Light(); lum(l.Background) <= lum(l.Text) {
		t.Error("light theme background is darker than its text")
	}
	if d := Dark(); lum(d.Background) >= lum(d.Text) {
		t.Error("dark theme background is lighter than its text")
	}
}

func TestThemeFor(t *testing.T) {
	if !reflect.DeepEqual(themeFor(nil, true, nil), Dark()) || !reflect.DeepEqual(themeFor(nil, false, nil), Light()) {
		t.Fatal("no theme should follow the system appearance")
	}
	// A partial theme keeps the base's other fields; a custom one is not
	// switched by the system.
	red := color.RGBA{0xff, 0, 0, 0xff}
	got := themeFor(&Theme{Accent: red, FontSize: 16, Radius: -1}, false, nil)
	want := Dark()
	want.Accent, want.FontSize, want.Radius = red, 16, -1
	want.MonoSize = 0 // FontSize alone sizes the grid too, as before MonoSize
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("partial theme = %+v, want Dark with the overrides", got)
	}
	light := Light()
	light.Accent = red
	if got := themeFor(&light, true, nil); !reflect.DeepEqual(got, light) {
		t.Fatal("an explicit light theme followed the dark system appearance")
	}
}

func TestControlHeightThemeDefaultAndOverride(t *testing.T) {
	if want := ds.Default().Size.Control; Dark().ControlHeight != want || Light().ControlHeight != want {
		t.Fatal("themes do not share regular control height")
	}
	if got := themeFor(&Theme{ControlHeight: 40}, true, nil); got.ControlHeight != 40 {
		t.Fatalf("control height override %+v", got)
	}
	if got := themeFor(&Theme{ControlHeight: -1}, true, nil); got.ControlHeight != -1 {
		t.Fatal("minimum optout lost")
	}
}

// Cell grids draw the 16 ANSI colors in the theme's palette, tuned to read
// on its background; other colors pass through.
func TestThemeMapsANSIColors(t *testing.T) {
	for name, th := range map[string]Theme{"dark": Dark(), "light": Light()} {
		for i := range 16 {
			if th.ANSI[i] == nil {
				t.Fatalf("%s: ANSI[%d] unset", name, i)
			}
			if got := th.cellColor(ansi.BasicColor(i)); got != th.ANSI[i] {
				t.Fatalf("%s: basic %d → %v, want the palette's", name, i, got)
			}
			if got := th.cellColor(ansi.IndexedColor(i)); got != th.ANSI[i] {
				t.Fatalf("%s: indexed %d → %v, want the palette's", name, i, got)
			}
		}
		// Terminal text colors read on the content surface. Black on dark is
		// the one exception: it is meant to blend into the background.
		for i := range 16 {
			if name == "dark" && i == 0 {
				continue
			}
			if r := contrastRatio(rgbaOf(th.ANSI[i]), rgbaOf(th.palette().Content)); r < 3 {
				t.Errorf("%s: ANSI %d contrast %.2f on content", name, i, r)
			}
		}
		for _, c := range []color.Color{ansi.IndexedColor(16), ansi.IndexedColor(208), color.RGBA{1, 2, 3, 255}} {
			if got := th.cellColor(c); got != c {
				t.Fatalf("%s: %v changed to %v", name, c, got)
			}
		}
	}
	// A partial palette keeps the base's other entries.
	custom := Theme{ANSI: [16]color.Color{4: color.RGBA{9, 9, 9, 255}}}.over(Dark())
	if custom.ANSI[4] != (color.RGBA{9, 9, 9, 255}) || custom.ANSI[1] != Dark().ANSI[1] {
		t.Fatal("partial palette not merged over the base")
	}
}

// Density sets the layout step and default insets: regular is an 8pt
// step with 4×12 control insets and 12pt panels.
func TestThemeSpacingFollowsDensity(t *testing.T) {
	step, in, sizes := Dark().spacing()
	if step != 8 || in != (layout.Insets{Vertical: 4, Horizontal: 12, Panel: 12}) {
		t.Fatalf("regular spacing %v %+v", step, in)
	}
	if sizes != (ds.Sizes{Row: 26, Control: 34, Bar: 42, Tab: 36, Header: 48, Icon: 16, MenuRow: 30, MenuInset: 6, ControlInset: 12, Check: 14, SwitchWidth: 28, SwitchHeight: 16, CardInset: 16, Line: 19}) {
		t.Fatalf("regular sizes %+v", sizes)
	}
	compact := ds.Default().With(ds.Seeds{Density: ds.Compact})
	step, in, sizes = themeFor(nil, true, &compact).spacing()
	if step != compact.Space[1] || in != (layout.Insets{Vertical: compact.Space[0], Horizontal: compact.Size.ControlInset, Panel: compact.Space[2]}) || step >= 8 {
		t.Fatalf("compact spacing %v %+v", step, in)
	}
	if sizes.Row != compact.Size.Row || sizes.Row >= 24 {
		t.Fatalf("compact sizes %+v", sizes)
	}
	// A partial custom theme keeps the base's design spacing.
	if step, _, _ := themeFor(&Theme{FontSize: 15}, true, &compact).spacing(); step != compact.Space[1] {
		t.Fatalf("custom theme lost the design step: %v", step)
	}
}

// A window given Light() keeps the app's own design, in its light palette.
func TestOptionsThemeKeepsTheAppsDesignInItsAppearance(t *testing.T) {
	design := ds.Default()
	design.Type.Code.Size = 15
	light := Light()
	th := themeFor(&light, true, &design)
	if th.dark || th.design != &design {
		t.Fatalf("dark %v, design is the app's %v", th.dark, th.design == &design)
	}
	dark := Dark()
	if th := themeFor(&dark, false, &design); !th.dark || th.design != &design {
		t.Fatalf("Dark(): dark %v, design is the app's %v", th.dark, th.design == &design)
	}
	custom := Theme{Background: light.Background} // no design: dark, as before
	if th := themeFor(&custom, false, &design); !th.dark {
		t.Fatal("a hand-made theme is no longer over the dark design")
	}
}
