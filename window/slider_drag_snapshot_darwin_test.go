package window

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// TestSliderDragSnapshots writes a slider mid-drag, dark and light: pressed
// at a value, then dragged below the track and past its end, the knob
// following the pointer's x and held pressed, the text areas beside it
// unchanged. FLAT_SLIDER_SNAPSHOTS=<dir> (it skips otherwise).
func TestSliderDragSnapshots(t *testing.T) {
	dir := os.Getenv("FLAT_SLIDER_SNAPSHOTS")
	if dir == "" {
		t.Skip("set FLAT_SLIDER_SNAPSHOTS to a directory to write them")
	}
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name  string
		theme Theme
	}{{"dark", Dark()}, {"light", Light()}} {
		th := newTheme(mode.theme)
		m := th.metrics()
		vol, steps := 0.3, 0.5
		s := &testState{root: func(*testState) layout.Node {
			return layout.Col{NodeBase: layout.NodeBase{Gap: 1, PadLeft: 2, PadTop: 1}, Children: []layout.Node{
				layout.Label{Text: "Slider: drag the knob; it follows the pointer, off the track too", Style: layout.TextStyle{Role: layout.TextMeta}},
				layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(30)}, Value: vol},
				layout.Slider{NodeBase: layout.NodeBase{ID: "steps", W: layout.Fixed(30)}, Value: steps, Steps: 5},
				layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(36), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Placeholder: "A text area with no ID: it does not change under the pointer"},
				layout.Input{NodeBase: layout.NodeBase{ID: "area", W: layout.Fixed(36), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Value: "A text area with an ID"},
			}}
		}}
		now := time.Unix(100, 0)
		const w, hgt = 420.0, 260.0
		b := &fakeBackend{}
		h := newHost(context.Background(), testApp(s), m, b.post, func() {}, func() {})
		t.Cleanup(func() { h.cancel(); h.session.Cancel() })
		h.clock = func() time.Time { return now }
		h.start(w, hgt)
		h.render()
		r := h.scene.Rects["vol"]
		x0, x1 := travel(r)
		y := r.Y + r.H/2
		drive := func(x, y float64, action flatte.MouseAction) {
			h.mouse(x, y, flatte.MouseLeft, action, 0)
			if ev := lastMouse(t, s); ev.HasValue {
				vol = ev.Value
			}
			h.render()
		}
		drive(x0+0.4*(x1-x0), y, flatte.MousePress)
		drive(x0+0.72*(x1-x0), y+46, flatte.MouseMotion) // below the track, over the text areas
		h.hover(x0+0.72*(x1-x0), y+46)
		now = now.Add(10 * hoverFade)
		img := renderImage(h.scene, th, m, w, hgt, 2, nil, h.presentation())
		f, err := os.Create(filepath.Join(dir, "slider-drag-"+mode.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
