package window

import (
	"image"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

var damageFrame = layout.PointRect{W: 400, H: 300}

func pr(x, y, w, h float64) layout.PointRect { return layout.PointRect{X: x, Y: y, W: w, H: h} }

// Only the ops that changed are repainted, old and new places both; equal
// ops built afresh (new Caret and Scale pointers, new Runs) are unchanged.
func TestSceneDamageCoversChangedOps(t *testing.T) {
	tree := layout.TextOp{Rect: pr(0, 0, 100, 20), Clip: damageFrame, Text: "tree", Runs: []layout.Run{{Text: "tree"}}}
	cells := func(content string, caretX int) layout.CellsOp {
		return layout.CellsOp{Rect: pr(120, 0, 280, 200), Clip: damageFrame, Cols: 40, Lines: 10, Content: content, Caret: &layout.Caret{X: caretX}}
	}
	status := layout.TextOp{Rect: pr(0, 280, 400, 20), Clip: damageFrame, Text: "Ln 1"}
	old := layout.Scene{Ops: []layout.Op{tree, cells("a", 1), status}}
	again := layout.Scene{Ops: []layout.Op{
		layout.TextOp{Rect: pr(0, 0, 100, 20), Clip: damageFrame, Text: "tree", Runs: []layout.Run{{Text: "tree"}}},
		cells("a", 1), status,
	}}
	if rects, full := sceneDamage(old, again, damageFrame); full || len(rects) != 0 {
		t.Fatalf("an equal scene built afresh: %v full %v, want nothing", rects, full)
	}
	scrolled := layout.Scene{Ops: []layout.Op{tree, cells("b", 1), status}}
	rects, full := sceneDamage(old, scrolled, damageFrame)
	if full || len(rects) != 1 || !covers(rects, pr(120, 0, 280, 200)) || covers(rects, pr(0, 0, 100, 20)) {
		t.Fatalf("scrolled editor: %v full %v, want the editor alone", rects, full)
	}
	moved := layout.Scene{Ops: []layout.Op{tree, cells("a", 1), layout.TextOp{Rect: pr(0, 260, 400, 20), Clip: damageFrame, Text: "Ln 1"}}}
	rects, _ = sceneDamage(old, moved, damageFrame)
	if !covers(rects, pr(0, 280, 400, 20)) || !covers(rects, pr(0, 260, 400, 20)) {
		t.Fatalf("moved status %v, want old and new places", rects)
	}
}

// A damaged op is repainted no further than its clip, with room around its
// rect for what draws just outside it (focus rings).
func TestSceneDamageClipsAndPads(t *testing.T) {
	clip := pr(0, 0, 200, 100)
	a := layout.ControlOp{Rect: pr(10, 10, 50, 20), Clip: clip}
	b := a
	b.Focused = true
	rects, _ := sceneDamage(layout.Scene{Ops: []layout.Op{a}}, layout.Scene{Ops: []layout.Op{b}}, damageFrame)
	if len(rects) != 1 || !covers(rects, pr(10-damagePad, 10-damagePad, 50+2*damagePad, 20+2*damagePad)) {
		t.Fatalf("focused control %v, want its rect padded", rects)
	}
	far := layout.ControlOp{Rect: pr(190, 90, 50, 50), Clip: clip}
	farB := far
	farB.Focused = true
	rects, _ = sceneDamage(layout.Scene{Ops: []layout.Op{far}}, layout.Scene{Ops: []layout.Op{farB}}, damageFrame)
	for _, r := range rects {
		if r.X+r.W > 200 || r.Y+r.H > 100 {
			t.Fatalf("damage %v past the clip", rects)
		}
	}
}

// Scenes that cannot be matched op for op, or changes over most of the
// window, repaint it all.
func TestSceneDamageFallsBackToFull(t *testing.T) {
	a := layout.BoxOp{Rect: pr(0, 0, 10, 10), Clip: damageFrame}
	if _, full := sceneDamage(layout.Scene{Ops: []layout.Op{a}}, layout.Scene{Ops: []layout.Op{a, a}}, damageFrame); !full {
		t.Error("an op added: want full")
	}
	big, bigger := layout.BoxOp{Rect: damageFrame, Clip: damageFrame}, layout.BoxOp{Rect: damageFrame, Clip: damageFrame, Box: layout.Box{Round: true}}
	if _, full := sceneDamage(layout.Scene{Ops: []layout.Op{big}}, layout.Scene{Ops: []layout.Op{bigger}}, damageFrame); !full {
		t.Error("the whole window changed: want full")
	}
	img := layout.ImageOp{Rect: pr(0, 0, 10, 10), Clip: damageFrame, Source: unequalImage{}} // not comparable
	if rects, full := sceneDamage(layout.Scene{Ops: []layout.Op{img}}, layout.Scene{Ops: []layout.Op{img}}, damageFrame); !full && len(rects) == 0 {
		t.Error("an op that cannot be compared: want it repainted")
	}
}

// covers reports whether rects together cover r (here: one of them does).
func covers(rects []layout.PointRect, r layout.PointRect) bool {
	for _, d := range rects {
		if d.X <= r.X && d.Y <= r.Y && d.X+d.W >= r.X+r.W && d.Y+d.H >= r.Y+r.H {
			return true
		}
	}
	return false
}

// unequalImage is an image that == cannot compare.
type unequalImage struct {
	image.Image
	_ []byte // makes it incomparable
}

// What the scene does not carry repaints the whole frame when it changes;
// an unchanged frame repaints only its carets' places, on whole pixels.
func TestFrameDamage(t *testing.T) {
	scene := layout.Scene{Ops: []layout.Op{layout.BoxOp{Rect: pr(0, 0, 10, 10), Clip: damageFrame}}}
	last := &drawnFrame{scene: scene, width: 400, height: 300, carets: []CGRect{cgRect(100.3, 50, 1.5, 17)}}
	if _, full := frameDamage(nil, scene, presentation{}, 400, 300, 2, ""); !full {
		t.Error("first frame: want full")
	}
	for name, change := range map[string]func() (*drawnFrame, presentation, float64, string){
		"resized": func() (*drawnFrame, presentation, float64, string) { return last, presentation{}, 401, "" },
		"hovered": func() (*drawnFrame, presentation, float64, string) { return last, presentation{hovered: "x"}, 400, "" },
		"fading":  func() (*drawnFrame, presentation, float64, string) { return last, presentation{moving: true}, 400, "" },
		"marked":  func() (*drawnFrame, presentation, float64, string) { return last, presentation{}, 400, "か" },
		"animated": func() (*drawnFrame, presentation, float64, string) {
			a := *last
			a.animated = true
			return &a, presentation{}, 400, ""
		},
	} {
		l, pres, w, marked := change()
		if _, full := frameDamage(l, scene, pres, w, 300, 2, marked); !full {
			t.Errorf("%s: want full", name)
		}
	}
	rects, full := frameDamage(last, scene, presentation{hovers: map[string]float64{}}, 400, 300, 2, "")
	if full || len(rects) != 1 {
		t.Fatalf("blink: %v full %v, want the caret alone", rects, full)
	}
	r := rects[0]
	if !covers(rects, grow(pr(100.3, 50, 1.5, 17), caretReach)) || r.W > 1.5+2*caretReach+1 || r.X*2 != float64(int(r.X*2)) || (r.X+r.W)*2 != float64(int((r.X+r.W)*2)) {
		t.Fatalf("caret damage %v: want its place and its glow, on whole pixels", r)
	}
}
