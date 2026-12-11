package window

import (
	"math"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// TestFrameTranslucencyLaysTheBackgroundOverTheBlur: a frame's
// translucency level lays the window background over the blur (the
// snapshot's corner) at glassOpacity — opaque at 0, the theme's floor at
// 1, between at 0.5, Translucent alone the default level, a window's
// Options.Translucent too — and a node's own fill stays.
func TestFrameTranslucencyLaysTheBackgroundOverTheBlur(t *testing.T) {
	floor := darkTheme.glassFloor
	for _, tc := range []struct {
		name   string
		frame  flatte.Frame
		always bool
		want   float64
	}{
		{"opaque", flatte.Frame{}, false, 1},
		{"Translucent", flatte.Frame{Translucent: true}, false, floor},
		{"strongest", flatte.Frame{Translucency: 1}, false, floor},
		{"half", flatte.Frame{Translucency: 0.5}, false, 1 - 0.5*(1-floor)},
		{"Options.Translucent", flatte.Frame{}, true, floor},
		{"Options.Translucent at a frame's level", flatte.Frame{Translucency: 0.5}, true, 1 - 0.5*(1-floor)},
	} {
		app := flatte.App[struct{}]{State: &struct{}{}, View: func(*struct{}, flatte.RenderContext) flatte.Frame {
			f := tc.frame
			f.Root = layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)}, Children: []layout.Node{
				layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Fixed(2), Box: layout.Box{Fill: layout.FillField}}},
			}}
			return f
		}}
		img, err := Snapshot(app, Options{Width: 20, Height: 6, Translucent: tc.always}, 1)
		if err != nil {
			t.Fatal(err)
		}
		b := img.Bounds()
		_, _, _, corner := img.At(b.Max.X-1, b.Max.Y-1).RGBA()
		_, _, _, filled := img.At(2, 2).RGBA()
		if got := float64(corner) / 0xffff; math.Abs(got-tc.want) > 1.5/255 {
			t.Errorf("%s: background opacity %.3f, want %.3f", tc.name, got, tc.want)
		}
		if filled != 0xffff {
			t.Errorf("%s: the field's own fill is not opaque (%d)", tc.name, filled)
		}
	}
	if floor <= 0.5 || floor >= 0.9 {
		t.Errorf("the default dark theme's floor %.2f: measured near 0.75", floor)
	}
}

// TestWindowTranslucencyLevelsSwitchLive: a window moves between
// translucency levels as its frames ask: over the blur at any level
// above 0 (a new level keeps the blur view), opaque again at 0.
func TestWindowTranslucencyLevelsSwitchLive(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		cls, err := registerViewClass()
		if err != nil {
			t.Error(err)
			return
		}
		win, view := makeWindow(cls, layout.Metrics{Column: 8, Line: 20}, "glass", 100, 30, 20, 4, "", chrome{})
		defer win.Send(sel("release"))
		defer view.Send(sel("release"))
		st := &windowState{m: layout.Metrics{Column: 8, Line: 20}, th: darkTheme, window: win, view: view}
		states[view], byWindow[win] = st, st
		defer unregister(st)
		opaque := func() bool { return objc.Send[bool](view, sel("isOpaque")) }
		var effect objc.ID
		for _, level := range []float64{0.5, 1, 0.25, 0, 0.75} {
			st.setTranslucent(level)
			content := win.Send(sel("contentView"))
			switch {
			case st.glass != level:
				t.Errorf("level %v: the window is at %v", level, st.glass)
			case level > 0 && (content == view || opaque()):
				t.Errorf("level %v: not over the blur", level)
			case level > 0 && effect != 0 && content != effect:
				t.Errorf("level %v: a new blur view", level)
			case level == 0 && (content != view || !opaque()):
				t.Errorf("level 0: still over the blur")
			}
			if level > 0 {
				effect = content
			}
		}
	})
}
