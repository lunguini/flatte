package window

import (
	ds "github.com/lunguini/flatte/theme"

	"github.com/lunguini/flatte"

	"image"
	"image/color"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestSnapshotControls(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	root := func() layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Row{Children: []layout.Node{
				layout.Button{NodeBase: layout.NodeBase{ID: "save"}, Label: "Save", Default: true},
				layout.Button{NodeBase: layout.NodeBase{ID: "off"}, Label: "Save", Default: true, Disabled: true},
			}},
			layout.Toggle{NodeBase: layout.NodeBase{ID: "box"}, Label: "x", Checked: true},
			layout.Toggle{NodeBase: layout.NodeBase{ID: "on"}, Kind: layout.ToggleSwitch, Checked: true},
			layout.Toggle{NodeBase: layout.NodeBase{ID: "offsw"}, Kind: layout.ToggleSwitch},
			layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(20)}, Value: 0.5},
		}}
	}
	m := metrics()
	img, err := Snapshot(snapApp(root), Options{Width: 30, Height: 9}, 2)
	if err != nil {
		t.Fatal(err)
	}
	s := layout.LayoutScene(root(), 30*m.Column, 9*m.Line, m)
	at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
	mid := func(id string, fx float64) color.Color { r := s.Rects[id]; return at(r.X+r.W*fx, r.Y+r.H/2) }
	accent := toColor(darkTheme.caret)
	fill := toColor(darkTheme.lk.fill) // the accent behind a label: deeper than the caret's in dark
	if c := mid("save", 0.1); !near(c, fill, 12) {
		t.Errorf("default button fill %v, want the accent fill", c)
	}
	if c := mid("off", 0.1); near(c, accent, 30) {
		t.Errorf("disabled default button %v, want it dimmed", c)
	}
	box := s.Rects["box"]
	checkSize, _ := layout.ToggleIndicator(m.Sizes, layout.ToggleCheckbox)
	switchW, _ := layout.ToggleIndicator(m.Sizes, layout.ToggleSwitch)
	// A toggle has no side inset: its indicator starts at its left edge.
	if c := at(box.X+checkSize-3, box.Y+box.H/2); !near(c, fill, 12) {
		t.Errorf("checked checkbox %v, want the accent fill", c)
	}
	on, off := s.Rects["on"], s.Rects["offsw"]
	if c := at(on.X+3, on.Y+on.H/2); !near(c, fill, 30) {
		t.Errorf("switch on %v, want the accent fill track", c)
	}
	if c := at(off.X+switchW-3, off.Y+off.H/2); !near(c, toColor(darkTheme.lk.switchTrack().over(darkTheme.bg)), 12) {
		t.Errorf("switch off %v, want the tinted track", c)
	}
	vol := s.Rects["vol"]
	if c := at(vol.X+sliderKnobD, vol.Y+vol.H/2); !near(c, accent, 30) {
		t.Errorf("slider before the knob %v, want the accent (no label on it)", c)
	}
	if c := at(vol.X+vol.W-sliderKnobD, vol.Y+vol.H/2); !near(c, toColor(darkTheme.lk.sliderTrackWash().over(darkTheme.bg)), 12) {
		t.Errorf("slider after the knob %v, want the track wash", c)
	}
}

// TestSnapshotSliderStops: a stepped slider draws a dot at each stop on
// the track, quieter than the knob: light on the fill before the knob,
// dark on the track after it; a plain slider has none.
func TestSnapshotSliderStops(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cs := darkTheme.lk.sliderColors(darkTheme.bg, darkTheme.title, nil)
	for _, steps := range []int{0, 5} {
		root := func() layout.Node {
			return layout.Col{Children: []layout.Node{
				layout.Slider{NodeBase: layout.NodeBase{ID: "glass", W: layout.Fixed(24)}, Value: 0.5, Steps: steps},
			}}
		}
		m := metrics()
		img, err := Snapshot(snapApp(root), Options{Width: 30, Height: 3}, 2)
		if err != nil {
			t.Fatal(err)
		}
		r := layout.LayoutScene(root(), 30*m.Column, 3*m.Line, m).Rects["glass"]
		sh := sliderShapeOf(r, 0.5, 5)
		at := func(fx float64) color.Color { return img.At(int((sh.x0+fx*(sh.x1-sh.x0))*2), int(sh.cy*2)) }
		track := cs.track.over(darkTheme.bg)
		for _, tc := range []struct {
			fx          float64
			plain, dots rgba
		}{{0.25, cs.fill, cs.dotOn.over(cs.fill)}, {1, track, cs.dotOff.over(track)}} {
			want := tc.plain
			if steps == 5 {
				want = tc.dots
			}
			if c := at(tc.fx); !near(c, toColor(want), 12) {
				t.Errorf("%d steps: at %v got %v, want %v", steps, tc.fx, c, toColor(want))
			}
		}
	}
}

func TestViewTracksThePointer(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cls, err := registerViewClass()
	if err != nil {
		t.Fatal(err)
	}
	view := objc.ID(cls).Send(sel("alloc")).Send(sel("initWithFrame:"), cgRect(0, 0, 10, 10))
	defer view.Send(sel("release"))
	for _, name := range []string{"mouseMoved:", "mouseExited:"} {
		if !objc.Send[bool](view, sel("respondsToSelector:"), sel(name)) {
			t.Errorf("view does not respond to %s", name)
		}
	}
}

func TestControlHoverAndPress(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "b"}, Label: "Button"}, layout.NewSpacer()}}
	scene := layout.LayoutScene(root, 20*m.Column, m.Line, m)
	r := scene.Rects["b"]
	fill := func(hovered, pressed string) color.Color {
		img := renderImage(scene, darkTheme, m, 20*m.Column, m.Line, 2, nil, presentation{hovered: hovered, pressed: pressed})
		return img.At(int((r.X+3)*2), int((r.Y+r.H/2)*2))
	}
	lum := func(c color.Color) uint32 { r, g, b, _ := c.RGBA(); return r + g + b }
	plain, hot, down := fill("", ""), fill("b", ""), fill("b", "b")
	if lum(hot) <= lum(plain) {
		t.Errorf("hovered %v not lighter than plain %v", hot, plain)
	}
	// A filled button lifts under the pointer and is pressed in while
	// down: darker than at rest, in dark as in light.
	if lum(down) >= lum(plain) {
		t.Errorf("pressed %v not darker than at rest %v", down, plain)
	}
	if other := fill("other", "other"); other != plain {
		t.Errorf("another control's hover changed this one: %v", other)
	}
}

// Controls draw the design recipe: filled (the default), a secondary
// button sits on the control tint with no outline and a focused field
// turns its own color in a focus stroke; outlined, a secondary button is
// outlined with no fill and a focused field's outline turns the focus
// color. Focus is a ring in the theme's focus color either way.
func TestControlRecipe(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Col{NodeBase: layout.NodeBase{Pad: 1}, Children: []layout.Node{
		layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "b"}, Label: "Button", Focused: true}, layout.NewSpacer()}},
		layout.Row{Children: []layout.Node{layout.Input{NodeBase: layout.NodeBase{ID: "in", W: layout.Fixed(12)}, Value: "x", Focused: true}, layout.NewSpacer()}},
		layout.Row{Children: []layout.Node{layout.Input{NodeBase: layout.NodeBase{ID: "rest", W: layout.Fixed(12)}, Value: "x"}, layout.NewSpacer()}},
	}}
	scene := layout.LayoutScene(root, 30*m.Column, 6*m.Line, m)
	outlined := ds.Default().With(ds.Seeds{Controls: ds.ControlsOutlined})
	for name, th := range map[string]theme{"filled": darkTheme, "outlined": newTheme(fromDesign(&outlined, true))} {
		img := renderImage(scene, th, m, 30*m.Column, 6*m.Line, 2, nil, presentation{})
		at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
		b, in, rest := scene.Rects["b"], scene.Rects["in"], scene.Rects["rest"]
		inside, edge := toColor(th.bg), toColor(th.lk.border)
		restInside := toColor(th.lk.field)
		if th.lk.filled {
			inside = toColor(th.lk.lift.over(th.bg))
			edge, restInside = inside, inside
		}
		if c := at(b.X+b.W/2, b.Y+b.H/2+5); !near(c, inside, 6) {
			t.Errorf("%s: secondary button inside %v, want %v", name, c, inside)
		}
		if c := at(b.X+b.W/2, b.Y+1.5); !near(c, edge, 30) {
			t.Errorf("%s: secondary button edge %v, want %v", name, c, edge)
		}
		if c := at(rest.X+rest.W/2, rest.Y+1.6); !near(c, edge, 30) {
			t.Errorf("%s: field edge at rest %v, want %v", name, c, edge)
		}
		if c := at(rest.X+rest.W-4, rest.Y+rest.H/2); !near(c, restInside, 6) {
			t.Errorf("%s: field at rest %v, want %v", name, c, restInside)
		}
		focus := toColor(th.lk.focus)
		if c := at(b.X+b.W/2, b.Y); !near(c, focus, 40) {
			t.Errorf("%s: button focus ring %v, want %v", name, c, focus)
		}
		if c := at(in.X+in.W/2, in.Y+1.5); !near(c, focus, 40) {
			t.Errorf("%s: focused field outline %v, want %v", name, c, focus)
		}
	}
}

// A Box.Edge is a band of the accent along its side, the focus stroke
// thick.
func TestBoxEdge(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Row{Children: []layout.Node{
		layout.Label{NodeBase: layout.NodeBase{ID: "tab", W: layout.Fixed(8), Box: layout.Box{Fill: layout.FillContent, Edge: layout.SideTop}}, Text: "tab"},
		layout.Label{NodeBase: layout.NodeBase{ID: "row", W: layout.Fixed(8), Box: layout.Box{Edge: layout.SideLeft}}, Text: "row"},
	}}
	scene := layout.LayoutScene(root, 20*m.Column, 2*m.Line, m)
	img := renderImage(scene, darkTheme, m, 20*m.Column, 2*m.Line, 2, nil, presentation{})
	at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
	tab, row := scene.Rects["tab"], scene.Rects["row"]
	accent := toColor(darkTheme.lk.accent)
	if c := at(tab.X+tab.W/2, tab.Y+0.5); !near(c, accent, 6) {
		t.Errorf("tab top %v, want the accent", c)
	}
	if c := at(tab.X+tab.W/2, tab.Y+3); near(c, accent, 30) {
		t.Errorf("edge thicker than the focus stroke: %v", c)
	}
	if c := at(row.X+0.5, row.Y+row.H/2); !near(c, accent, 6) {
		t.Errorf("row left %v, want the accent", c)
	}
}

// A Round box with a Flat side rounds only the other corners, and its Edge
// stays inside the rounded shape.
func TestFlatSideRoundsTheOtherCorners(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Row{Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{ID: "tab", W: layout.Points(60), H: layout.Points(30), Box: layout.Box{Fill: layout.FillAccent, Round: true, Flat: layout.SideBottom, Edge: layout.SideTop}}},
	}}
	scene := layout.LayoutScene(root, 100, 40, m)
	img := renderImage(scene, darkTheme, m, 100, 40, 2, nil, presentation{})
	at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
	r := scene.Rects["tab"]
	bg, accent := toColor(darkTheme.bg), toColor(darkTheme.lk.fill) // FillAccent is the accent's fill
	if c := at(r.X+0.5, r.Y+0.5); !near(c, bg, 8) {
		t.Errorf("top-left corner %v, want rounded off (background)", c)
	}
	if c := at(r.X+r.W-0.5, r.Y+0.5); !near(c, bg, 8) {
		t.Errorf("top-right corner %v, want rounded off", c)
	}
	if c := at(r.X+0.5, r.Y+r.H-0.5); !near(c, accent, 8) {
		t.Errorf("bottom-left corner %v, want square (filled)", c)
	}
	if c := at(r.X+r.W-0.5, r.Y+r.H-0.5); !near(c, accent, 8) {
		t.Errorf("bottom-right corner %v, want square", c)
	}
	if c := at(r.X+r.W/2, r.Y+r.H/2); !near(c, accent, 8) {
		t.Errorf("middle %v", c)
	}
}

// An Edge with EdgeFill draws in that role, not the accent: an unfocused
// pane's active tab.
func TestEdgeFillIsNotTheAccent(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Row{Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{ID: "quiet", W: layout.Points(60), H: layout.Points(30), Box: layout.Box{Fill: layout.FillContent, Edge: layout.SideTop, EdgeFill: layout.FillBorder}}},
	}}
	scene := layout.LayoutScene(root, 100, 40, m)
	img := renderImage(scene, darkTheme, m, 100, 40, 2, nil, presentation{})
	r := scene.Rects["quiet"]
	c := img.At(int((r.X+r.W/2)*2), int((r.Y+0.5)*2))
	if want := toColor(rgbaOf(darkTheme.pal.ControlBorder)); !near(c, want, 8) {
		t.Errorf("quiet edge %v, want the control border %v", c, want)
	}
	if near(c, toColor(darkTheme.lk.accent), 30) {
		t.Errorf("quiet edge %v is the accent", c)
	}
}

// Filled controls' states: a switch's thumb is white on and off, a light
// slider's knob is white, and a disabled secondary button's label is its
// enabled label faded (legible on its faded tint), not the disabled gray.
func TestFilledControlStates(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	root := func() layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Toggle{NodeBase: layout.NodeBase{ID: "on"}, Kind: layout.ToggleSwitch, Checked: true},
			layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(20)}, Value: 0.5},
		}}
	}
	m := metrics()
	for _, look := range []flatte.Appearance{flatte.AppearanceDark, flatte.AppearanceLight} {
		img, err := Snapshot(snapApp(root), Options{Width: 30, Height: 4, Appearance: look}, 2)
		if err != nil {
			t.Fatal(err)
		}
		s := layout.LayoutScene(root(), 30*m.Column, 4*m.Line, m)
		at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
		on := s.Rects["on"]
		switchW, switchH := layout.ToggleIndicator(m.Sizes, layout.ToggleSwitch)
		knob := switchH - 2*switchKnobInset
		cx := on.X + switchW - switchKnobInset - knob/2
		if c := at(cx, on.Y+on.H/2); !near(c, color.White, 12) {
			t.Errorf("appearance %v: the on switch's thumb %v, want white", look, c)
		}
		vol := s.Rects["vol"]
		if c := at(vol.X+vol.W/2, vol.Y+vol.H/2); look == flatte.AppearanceLight && !near(c, color.White, 12) {
			t.Errorf("light slider knob %v, want white", c)
		}
	}
	l := darkTheme.lk
	if !l.filled || l.sliderKnob(darkTheme.title, darkTheme.bg) == l.knob {
		t.Errorf("a dark slider knob is the white thumb: %+v", l.sliderKnob(darkTheme.title, darkTheme.bg))
	}
}

// A destructive secondary button (its label in ColorDanger) sits on the
// danger tint, not the neutral one.
func TestDestructiveButtonTakesTheDangerTint(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	root := layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "del"}, Label: "Delete", Style: layout.TextStyle{Color: layout.ColorDanger}}, layout.NewSpacer()}}
	scene := layout.LayoutScene(root, 20*m.Column, m.Line, m)
	img := renderImage(scene, darkTheme, m, 20*m.Column, m.Line, 2, nil, presentation{})
	r := scene.Rects["del"]
	want := toColor(rgbaOf(darkTheme.pal.DangerTint))
	if c := img.At(int((r.X+3)*2), int((r.Y+r.H/2)*2)); !near(c, want, 8) {
		t.Errorf("destructive button %v, want the danger tint %v", c, want)
	}
}

// Lifted controls on a light page cast a soft shadow under them (white on
// white needs it); in dark they are a lighter wash and cast none.
func TestLiftedControlsShadowOnLight(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	light := newTheme(Light())
	if !light.lk.shadowed || darkTheme.lk.shadowed {
		t.Fatalf("shadowed: light %v dark %v", light.lk.shadowed, darkTheme.lk.shadowed)
	}
	m := metrics()
	root := layout.Col{NodeBase: layout.NodeBase{Pad: 1}, Children: []layout.Node{
		layout.Row{Children: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "b"}, Label: "Button"}, layout.NewSpacer()}},
	}}
	scene := layout.LayoutScene(root, 20*m.Column, 4*m.Line, m)
	img := renderImage(scene, light, m, 20*m.Column, 4*m.Line, 2, nil, presentation{})
	b := scene.Rects["b"]
	bez := controlBezel(b)
	below := img.At(int((b.X+b.W/2)*2), int((bez.Origin.Y+bez.Size.Height)*2)+1)
	if near(below, toColor(light.bg), 2) {
		t.Errorf("no shadow under a lifted button: %v", below)
	}
	if c := img.At(int((b.X+b.W/2)*2), int((b.Y+b.H/2+5)*2)); !near(c, toColor(light.lk.lift), 3) {
		t.Errorf("button face %v, want the lift %v", c, light.lk.lift)
	}
}

// TestSliderStates walks a slider through what is shown, light and dark:
// at its first stop (the Translucency setting's Off) the knob and the
// unfilled track both stand off the surface; a hover and a press change
// the knob, a disabled slider fades, and a focused one is ringed.
func TestSliderStates(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	m := metrics()
	for name, th := range map[string]theme{"dark": darkTheme, "light": newTheme(Light())} {
		slider := func(value float64, set func(*layout.Slider)) (layout.PointRect, layout.Scene) {
			s := layout.Slider{NodeBase: layout.NodeBase{ID: "s", W: layout.Fixed(24)}, Value: value, Steps: 5}
			if set != nil {
				set(&s)
			}
			root := layout.Row{Children: []layout.Node{s, layout.NewSpacer()}}
			scene := layout.LayoutScene(root, 30*m.Column, 2*m.Line, m)
			return scene.Rects["s"], scene
		}
		draw := func(scene layout.Scene, p presentation) image.Image {
			return renderImage(scene, th, m, 30*m.Column, 2*m.Line, 2, nil, p)
		}
		at := func(img image.Image, x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
		r, scene := slider(0, nil)
		sh := sliderShapeOf(r, 0, 5)
		cs := th.lk.sliderColors(th.bg, th.title, nil)
		img := draw(scene, presentation{})
		// Off: the knob at the left end, the track running right of it.
		if c := at(img, sh.kx, sh.cy); !near(c, toColor(cs.knob), 12) {
			t.Errorf("%s: knob at Off %v, want %v", name, c, toColor(cs.knob))
		}
		track := toColor(cs.track.over(th.bg))
		if c := at(img, sh.x0+(sh.x1-sh.x0)*0.125, sh.cy); !near(c, track, 12) {
			t.Errorf("%s: unfilled track %v, want the track wash %v", name, c, track)
		}
		if c := at(img, sh.x0+(sh.x1-sh.x0)*0.125, sh.cy); near(c, toColor(th.bg), 24) {
			t.Errorf("%s: the track %v is the surface's own color", name, c)
		}
		if c := at(img, sh.x1, sh.cy); !near(c, toColor(cs.dotOff.over(cs.track.over(th.bg))), 12) {
			t.Errorf("%s: last stop %v, want its dot", name, c)
		}
		// Hover and press change the knob, and not a disabled one.
		knob := func(p presentation, set func(*layout.Slider)) color.Color {
			r, scene := slider(0, set)
			return at(draw(scene, p), r.X+sliderKnobD/2, r.Y+r.H/2)
		}
		rest, hot, down := knob(presentation{}, nil), knob(presentation{hovered: "s"}, nil), knob(presentation{hovered: "s", pressed: "s"}, nil)
		if hot == rest || down == hot {
			t.Errorf("%s: knob rest %v, hovered %v, pressed %v: each state should differ", name, rest, hot, down)
		}
		off := func(s *layout.Slider) { s.Disabled = true }
		if c := knob(presentation{hovered: "s"}, off); c != knob(presentation{}, off) || c == rest {
			t.Errorf("%s: a disabled slider's knob %v: want it faded and unmoved by the pointer (rest %v)", name, c, rest)
		}
		// Focus rings the knob.
		ringed := func(focused bool) color.Color {
			r, scene := slider(0, func(s *layout.Slider) { s.Focused = focused })
			return at(draw(scene, presentation{}), r.X+sliderKnobD/2, r.Y+r.H/2-sliderKnobD/2-th.lk.focusWidth/2-1)
		}
		if c := ringed(true); !near(c, toColor(th.lk.focus), 40) || near(ringed(false), toColor(th.lk.focus), 40) {
			t.Errorf("%s: focused ring %v, want the focus color %v only when focused", name, c, toColor(th.lk.focus))
		}
	}
}
