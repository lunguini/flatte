package window

import (
	"context"
	"image"
	"testing"
	"time"

	"github.com/lunguini/flatte/flatui/layout"
)

// Hover is paint on the node under the pointer and nowhere else: pointing at
// any control changes the picture inside that control (and its halo) only;
// pointing at something with no ID changes nothing. (An Input with no ID
// once took "nothing hovered" for its own hover, so it turned lighter or
// plainer as the pointer crossed any control.)
func TestHoverPaintsOnlyTheNodeUnderThePointer(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name  string
		theme Theme
	}{{"dark", Dark()}, {"light", Light()}} {
		t.Run(mode.name, func(t *testing.T) {
			th := newTheme(mode.theme)
			m := th.metrics()
			s := &testState{root: func(*testState) layout.Node {
				return layout.Col{NodeBase: layout.NodeBase{Gap: 1, PadLeft: 1, PadTop: 1}, Children: []layout.Node{
					layout.Button{NodeBase: layout.NodeBase{ID: "ok"}, Label: "OK"},
					layout.Button{NodeBase: layout.NodeBase{ID: "plain"}, Label: "Plain", Plain: true},
					layout.Toggle{NodeBase: layout.NodeBase{ID: "check"}, Kind: layout.ToggleCheckbox, Label: "Option"},
					layout.Toggle{NodeBase: layout.NodeBase{ID: "switch"}, Kind: layout.ToggleSwitch, Label: "Setting"},
					layout.Slider{NodeBase: layout.NodeBase{ID: "vol", W: layout.Fixed(24)}, Value: 0.4},
					layout.Slider{NodeBase: layout.NodeBase{W: layout.Fixed(24)}, Value: 0.7, Steps: 5},
					layout.Input{NodeBase: layout.NodeBase{ID: "name", W: layout.Fixed(24)}, Value: "named"},
					layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(24)}, Value: "no id"},
					layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(24), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Value: "a text area with no ID"},
					layout.Input{NodeBase: layout.NodeBase{ID: "area", W: layout.Fixed(24), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Value: "a text area"},
					layout.Label{Text: "just text"},
				}}
			}}
			now := time.Unix(100, 0)
			const w, hgt = 320.0, 640.0
			b := &fakeBackend{}
			h := newHost(context.Background(), testApp(s), m, b.post, func() {}, func() {})
			t.Cleanup(func() { h.cancel(); h.session.Cancel() })
			h.clock = func() time.Time { return now }
			h.start(w, hgt)
			h.render()

			picture := func(x, y float64) *image.RGBA {
				h.hover(x, y)
				now = now.Add(10 * hoverFade)
				return renderImage(h.scene, th, m, w, hgt, 1, nil, h.presentation())
			}
			rest := picture(-1, -1)
			// anonymous returns a point on the second slider (no ID) and the
			// label: nothing the host tracks.
			var anon []layout.PointRect
			for _, op := range h.scene.Ops {
				switch op := op.(type) {
				case layout.ControlOp:
					if op.ID == "" {
						anon = append(anon, op.Rect)
					}
				case layout.TextOp:
					if op.ID == "" && op.Text == "just text" {
						anon = append(anon, op.Rect)
					}
				}
			}
			if len(anon) != 2 {
				t.Fatalf("found %d anonymous targets, want the slider and the label", len(anon))
			}
			for _, r := range anon {
				if d, ok := firstDiff(rest, picture(r.X+r.W/2, r.Y+r.H/2), image.Rectangle{}); ok {
					t.Fatalf("pointing at an ID-less node at %v changed the picture at %v", r, d)
				}
			}
			const halo = 8 // a shadow or focus glow past the control
			for _, id := range []string{"ok", "plain", "check", "switch", "vol", "name", "area"} {
				r := h.scene.Rects[id]
				got := picture(r.X+r.W/2, r.Y+r.H/2)
				inside := image.Rect(int(r.X)-halo, int(r.Y)-halo, int(r.X+r.W)+halo, int(r.Y+r.H)+halo)
				if d, ok := firstDiff(rest, got, inside); ok {
					t.Errorf("pointing at %q (%v) changed the picture outside it, at %v", id, r, d)
				}
			}
		})
	}
}

// firstDiff is the first pixel of a and b that differs outside skip, if any.
func firstDiff(a, b *image.RGBA, skip image.Rectangle) (image.Point, bool) {
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			if p := (image.Point{X: x, Y: y}); p.In(skip) {
				continue
			}
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return image.Point{X: x, Y: y}, true
			}
		}
	}
	return image.Point{}, false
}
