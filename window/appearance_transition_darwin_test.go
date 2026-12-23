package window

import (
	"image"
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

type appearanceTransitionState struct {
	design  ds.Theme
	forced  flatte.Appearance
	seen    []flatte.Appearance
	events  []flatte.Appearance
	picture image.Image
}

func appearanceTransitionApp(s *appearanceTransitionState) flatte.App[appearanceTransitionState] {
	return flatte.App[appearanceTransitionState]{
		State: s,
		Handle: func(s *appearanceTransitionState, ev flatte.Event, _ flatte.Effects[appearanceTransitionState]) {
			if a, ok := ev.(flatte.AppearanceEvent); ok {
				s.events = append(s.events, a.Appearance)
			}
		},
		View: func(s *appearanceTransitionState, ctx flatte.RenderContext) flatte.Frame {
			s.seen = append(s.seen, ctx.Appearance)
			return flatte.Frame{
				Theme:      &s.design,
				Appearance: s.forced,
				Root: layout.Col{
					NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillCanvas}},
					Children: []layout.Node{
						layout.Row{
							NodeBase: layout.NodeBase{ID: "swatches", W: layout.Grow(1), H: layout.Points(48)},
							Children: []layout.Node{
								appearanceSwatch("canvas", layout.FillCanvas),
								appearanceSwatch("content", layout.FillContent),
								appearanceSwatch("glass", layout.FillGlass),
								appearanceSwatch("accent", layout.FillAccent),
							},
						},
						layout.Row{
							NodeBase: layout.NodeBase{ID: "details", W: layout.Grow(1), H: layout.Grow(1)},
							Children: []layout.Node{
								layout.Text{
									NodeBase: layout.NodeBase{ID: "ansi", W: layout.Fixed(12), H: layout.Fixed(1)},
									String:   "\x1b[44m            \x1b[0m",
									Caret:    &layout.Caret{X: 11},
								},
								layout.Image{
									NodeBase: layout.NodeBase{ID: "picture", W: layout.Points(20), H: layout.Points(20)},
									Source:   s.picture,
									Fit:      layout.ImageStretch,
								},
								layout.Label{NodeBase: layout.NodeBase{ID: "text", W: layout.Grow(1)}, Text: "Appearance"},
							},
						},
					},
				},
			}
		},
	}
}

func appearanceSwatch(id string, fill layout.Fill) layout.Node {
	return layout.Col{NodeBase: layout.NodeBase{
		ID: id, W: layout.Grow(1), H: layout.Grow(1), Box: layout.Box{Fill: fill},
	}}
}

func TestSystemAppearanceChangeRepaintsTheSnapshotHost(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	accent := ds.Pair{Light: ds.Hex("#9a3ee5"), Dark: ds.Hex("#e5a03e")}
	design := ds.Default().With(ds.Seeds{Accent: &accent})
	picture := image.NewRGBA(image.Rect(0, 0, 20, 20))
	for y := range 20 {
		for x := range 20 {
			picture.Set(x, y, color.NRGBA{R: 0xd8, G: 0x36, B: 0x42, A: 0xff})
		}
	}
	state := &appearanceTransitionState{design: design, picture: picture}
	renderer, err := newSnapshotRenderer(appearanceTransitionApp(state), Options{Width: 48, Height: 8}, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.close()

	before, err := renderer.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	darkTheme := renderer.state.th
	darkScene := renderer.host.scene
	viewsBefore := len(state.seen)

	if !renderer.state.effectiveAppearanceChanged(false) {
		t.Fatal("light system appearance was not adopted")
	}
	after, err := renderer.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	lightTheme := renderer.state.th
	lightScene := renderer.host.scene

	if len(state.seen) <= viewsBefore {
		t.Fatal("View was not called again after the appearance change")
	}
	if got := state.seen[len(state.seen)-1]; got != flatte.AppearanceLight {
		t.Fatalf("View saw appearance %v after the switch, want light", got)
	}
	if len(state.events) < 2 || state.events[len(state.events)-1] != flatte.AppearanceLight {
		t.Fatalf("AppearanceEvent history = %v, want a final light event", state.events)
	}
	if got := differentPixels(before, after, imageRect(before.Bounds())); got == 0 {
		t.Fatal("snapshot pixels did not change after the appearance switch")
	}

	for _, sample := range []struct {
		id   string
		fill layout.Fill
	}{
		{"canvas", layout.FillCanvas},
		{"content", layout.FillContent},
		{"glass", layout.FillGlass},
		{"accent", layout.FillAccent},
	} {
		darkRect, ok := darkScene.Rects[sample.id]
		if !ok {
			t.Fatalf("dark snapshot has no %q rect", sample.id)
		}
		lightRect, ok := lightScene.Rects[sample.id]
		if !ok {
			t.Fatalf("light snapshot has no %q rect", sample.id)
		}
		if sample.fill == layout.FillGlass {
			if differentPixels(before, after, lightRect) == 0 {
				t.Error("glass material swatch retained its old appearance")
			}
			continue
		}
		darkWant, lightWant := appearanceFillColor(t, darkTheme, sample.fill), appearanceFillColor(t, lightTheme, sample.fill)
		if !near(before.At(int(darkRect.X+darkRect.W/2), int(darkRect.Y+darkRect.H/2)), darkWant, 2) {
			t.Errorf("dark %s swatch does not use its theme color", sample.id)
		}
		if !near(after.At(int(lightRect.X+lightRect.W/2), int(lightRect.Y+lightRect.H/2)), lightWant, 2) {
			t.Errorf("light %s swatch does not use its theme color", sample.id)
		}
	}
	accentRect := lightScene.Rects["accent"]
	accentX, accentY := int(accentRect.X+accentRect.W/2), int(accentRect.Y+accentRect.H/2)
	if want := state.design.Palette(false).Accent; !near(after.At(accentX, accentY), want, 2) {
		t.Errorf("frame-selected design accent = %v, want %v", after.At(accentX, accentY), want)
	}
	if differentPixels(before, after, lightScene.Rects["text"]) == 0 {
		t.Error("theme-colored text was not repainted")
	}

	ansiRect := lightScene.Rects["ansi"]
	ansiX, ansiY := int(ansiRect.X+ansiRect.W/2), int(ansiRect.Y+ansiRect.H/2)
	darkANSI := darkScene.Rects["ansi"]
	if !near(before.At(int(darkANSI.X+darkANSI.W/2), int(darkANSI.Y+darkANSI.H/2)), darkTheme.ansi[4], 2) {
		t.Error("dark terminal cell did not use its theme palette color")
	}
	if !near(after.At(ansiX, ansiY), lightTheme.ansi[4], 2) {
		t.Errorf("terminal cell stayed in the old palette: got %v, want %v", after.At(ansiX, ansiY), lightTheme.ansi[4])
	}
	cellMetrics := lightTheme.metrics()
	darkCaret := layout.PointRect{X: darkANSI.X + 11*darkTheme.metrics().Column - 1, Y: darkANSI.Y + 2, W: 3, H: darkTheme.metrics().Line - 4}
	lightCaret := layout.PointRect{X: ansiRect.X + 11*cellMetrics.Column - 1, Y: ansiRect.Y + 2, W: 3, H: cellMetrics.Line - 4}
	if !region(before, darkCaret, 1, toColor(darkTheme.caret), 40) {
		t.Error("dark terminal caret did not use the dark accent")
	}
	if !region(after, lightCaret, 1, toColor(lightTheme.caret), 40) {
		t.Error("terminal caret stayed in the old accent color")
	}
	pictureRect := lightScene.Rects["picture"]
	pictureX, pictureY := int(pictureRect.X+pictureRect.W/2), int(pictureRect.Y+pictureRect.H/2)
	if got, want := after.At(pictureX, pictureY), state.picture.At(0, 0); !near(got, want, 2) {
		t.Errorf("cached picture changed during palette repaint: got %v, want %v", got, want)
	}
}

func appearanceFillColor(t *testing.T, th theme, fill layout.Fill) color.Color {
	t.Helper()
	c, ok := th.fill(fill)
	if !ok {
		t.Fatalf("theme has no color for fill role %d", fill)
	}
	return color.NRGBA{R: uint8(c.R*255 + 0.5), G: uint8(c.G*255 + 0.5), B: uint8(c.B*255 + 0.5), A: uint8(c.A*255 + 0.5)}
}

func TestForcedAppearanceSurvivesSystemChangeAndCanSwitchLive(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, forced := range []flatte.Appearance{flatte.AppearanceLight, flatte.AppearanceDark} {
		state := &appearanceTransitionState{design: ds.Default(), forced: forced}
		renderer, err := newSnapshotRenderer(appearanceTransitionApp(state), Options{Width: 48, Height: 8}, 1)
		if err != nil {
			t.Fatal(err)
		}
		initial, err := renderer.snapshot()
		if err != nil {
			renderer.close()
			t.Fatal(err)
		}
		if renderer.state.effectiveAppearanceChanged(!forced.Dark()) {
			renderer.close()
			t.Fatalf("system appearance overrode the frame's forced %v appearance", forced)
		}
		stillForced, err := renderer.snapshot()
		if err != nil {
			renderer.close()
			t.Fatal(err)
		}
		if differentPixels(initial, stillForced, imageRect(initial.Bounds())) != 0 {
			renderer.close()
			t.Fatalf("system change repainted the frame's forced %v appearance", forced)
		}
		renderer.close()
	}

	lightTheme := Light()
	for _, tc := range []struct {
		name string
		opts Options
		want flatte.Appearance
	}{
		{"fixed light appearance", Options{Appearance: flatte.AppearanceLight}, flatte.AppearanceLight},
		{"fixed dark appearance", Options{Appearance: flatte.AppearanceDark}, flatte.AppearanceDark},
		{"fixed theme", Options{Theme: &lightTheme}, flatte.AppearanceLight},
	} {
		state := &appearanceTransitionState{design: ds.Default()}
		renderer, err := newSnapshotRenderer(appearanceTransitionApp(state), Options{Width: 48, Height: 8, Theme: tc.opts.Theme, Appearance: tc.opts.Appearance}, 1)
		if err != nil {
			t.Fatal(err)
		}
		initial, err := renderer.snapshot()
		if err != nil {
			renderer.close()
			t.Fatal(err)
		}
		if renderer.state.effectiveAppearanceChanged(!tc.want.Dark()) {
			renderer.close()
			t.Errorf("%s: system appearance overrode the fixed option", tc.name)
			continue
		}
		after, err := renderer.snapshot()
		renderer.close()
		if err != nil {
			t.Fatal(err)
		}
		if changed := differentPixels(initial, after, imageRect(initial.Bounds())); changed != 0 {
			t.Errorf("%s: system change repainted a fixed appearance (%d pixels)", tc.name, changed)
		}
		if got := state.seen[len(state.seen)-1]; got != tc.want {
			t.Errorf("%s: View saw %v, want %v", tc.name, got, tc.want)
		}
	}

	state := &appearanceTransitionState{design: ds.Default(), forced: flatte.AppearanceLight}
	renderer, err := newSnapshotRenderer(appearanceTransitionApp(state), Options{Width: 48, Height: 8}, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer renderer.close()
	light, err := renderer.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	state.forced = flatte.AppearanceDark
	dark, err := renderer.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if differentPixels(light, dark, imageRect(light.Bounds())) == 0 {
		t.Fatal("changing the frame's forced appearance live did not repaint")
	}
	if got := state.seen[len(state.seen)-1]; got != flatte.AppearanceDark {
		t.Fatalf("View saw %v after the frame appearance change, want dark", got)
	}
}

func TestWindowAppearancePolicyLeavesSystemAppearanceInherited(t *testing.T) {
	light := Light()
	if got := initialWindowAppearance(Options{}, darkTheme); got != flatte.AppearanceUnknown {
		t.Fatalf("following window appearance = %v, want system inheritance", got)
	}
	if got := initialWindowAppearance(Options{Translucent: true}, darkTheme); got != flatte.AppearanceUnknown {
		t.Fatalf("translucent following appearance = %v, want system inheritance", got)
	}
	if got := initialWindowAppearance(Options{Theme: &light}, newTheme(themeFor(&light, true, nil))); got != flatte.AppearanceLight {
		t.Fatalf("fixed theme window appearance = %v, want light", got)
	}
	if got := initialWindowAppearance(Options{Appearance: flatte.AppearanceLight}, newTheme(themeFor(nil, false, nil))); got != flatte.AppearanceLight {
		t.Fatalf("fixed appearance window appearance = %v, want light", got)
	}
	if got := initialNativeAppearance(true, darkTheme); got != flatte.AppearanceUnknown {
		t.Fatalf("secondary following appearance = %v, want system inheritance", got)
	}
	if got := initialNativeAppearance(false, newTheme(themeFor(nil, false, nil))); got != flatte.AppearanceLight {
		t.Fatalf("secondary fixed appearance = %v, want light", got)
	}

	state := &windowState{follow: true, asked: flatte.AppearanceDark, th: darkTheme}
	if got := state.nativeAppearance(); got != flatte.AppearanceDark {
		t.Fatalf("frame override appearance = %v, want dark", got)
	}
	state.asked = flatte.AppearanceUnknown
	if got := state.nativeAppearance(); got != flatte.AppearanceUnknown {
		t.Fatalf("unforced window appearance = %v, want system inheritance", got)
	}
	if got := appearanceObject(flatte.AppearanceUnknown); got != 0 {
		t.Fatalf("system appearance mapped to AppKit appearance %v, want nil inheritance", got)
	}
}

func imageRect(r image.Rectangle) layout.PointRect {
	return layout.PointRect{X: float64(r.Min.X), Y: float64(r.Min.Y), W: float64(r.Dx()), H: float64(r.Dy())}
}
