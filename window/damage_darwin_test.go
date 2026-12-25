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

// A field is repainted with its frame, which stands around its text's rect.
func TestSceneDamageOfAField(t *testing.T) {
	a := layout.InputOp{ID: "field", Rect: pr(20, 20, 60, 16), Field: pr(10, 12, 80, 32), Clip: damageFrame}
	b := a
	b.Focused = true
	if rects, _ := sceneDamage(layout.Scene{Ops: []layout.Op{a}}, layout.Scene{Ops: []layout.Op{b}}, damageFrame); !covers(rects, grow(a.Field, damagePad)) {
		t.Fatalf("focused field %v, want all of its frame %v", rects, a.Field)
	}
}

// Ops added or removed in one place (a popover opened, a row scrolled into
// view) damage their own places, not the ops that only moved along the list.
func TestSceneDamageOfOpsAddedAndRemoved(t *testing.T) {
	op := func(y float64) layout.Op {
		return layout.TextOp{Rect: pr(0, y, 50, 10), Clip: damageFrame, Text: "row"}
	}
	few, more := layout.Scene{Ops: []layout.Op{op(0), op(200)}}, layout.Scene{Ops: []layout.Op{op(0), op(100), op(200)}}
	for name, s := range map[string][2]layout.Scene{"added": {few, more}, "removed": {more, few}} {
		rects, full := sceneDamage(s[0], s[1], damageFrame)
		if full || len(rects) != 1 || !covers(rects, pr(0, 100, 50, 10)) || covers(rects, pr(0, 200, 50, 10)) || covers(rects, pr(0, 0, 50, 10)) {
			t.Errorf("%s: %v full %v, want the one row", name, rects, full)
		}
	}
}

// Changes in two places damage both and nothing between, whatever they add
// to the list: a button pressed in the header and the popover it opened.
func TestSceneDamageOfTwoPlaces(t *testing.T) {
	label := func(y float64, text string) layout.Op {
		return layout.TextOp{Rect: pr(0, y, 50, 10), Clip: damageFrame, Text: text}
	}
	var old, cur layout.Scene
	old.Ops = append(old.Ops, label(0, "closed"))
	cur.Ops = append(cur.Ops, label(0, "open"), label(20, "added"))
	for i := range 20 {
		same := label(100+float64(i), "same")
		old.Ops, cur.Ops = append(old.Ops, same), append(cur.Ops, same)
	}
	cur.Ops = append(cur.Ops, label(250, "popover"))
	rects, full := sceneDamage(old, cur, damageFrame)
	if full || !covers(rects, pr(0, 0, 50, 10)) || !covers(rects, pr(0, 20, 50, 10)) || !covers(rects, pr(0, 250, 50, 10)) || covers(rects, pr(0, 110, 50, 1)) {
		t.Fatalf("%v full %v, want the header and the popover", rects, full)
	}
}

// Changes over most of the window repaint it all; what cannot be compared
// is repainted.
func TestSceneDamageFallsBackToFull(t *testing.T) {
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

// What has no place of its own repaints the whole frame when it changes; an
// unchanged frame repaints only its carets' places, on whole pixels.
func TestFrameDamage(t *testing.T) {
	scene := layout.Scene{Ops: []layout.Op{layout.BoxOp{Rect: pr(0, 0, 10, 10), Clip: damageFrame}}}
	last := &drawnFrame{scene: scene, width: 400, height: 300, carets: []CGRect{cgRect(100.3, 50, 1.5, 17)}}
	if _, full := frameDamage(nil, scene, presentation{}, 400, 300, 2, ""); !full {
		t.Error("first frame: want full")
	}
	if _, full := frameDamage(last, scene, presentation{}, 401, 300, 2, ""); !full {
		t.Error("resized: want full")
	}
	if _, full := frameDamage(last, scene, presentation{}, 400, 300, 2, "か"); !full {
		t.Error("marked text: want full")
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

// What the host draws itself (hover and press, selected text, a scrolling
// label) and a running animation repaint the ops that show them, and no more.
func TestFrameDamageOfPresentation(t *testing.T) {
	button := layout.ControlOp{ID: "button", Rect: pr(10, 10, 40, 20), Clip: damageFrame}
	pane := layout.BoxOp{ID: "pane", Rect: damageFrame, Clip: damageFrame} // under the pointer too, shows nothing
	row := layout.BoxOp{ID: "row", Rect: pr(10, 100, 100, 20), Clip: damageFrame, Box: layout.Box{Interactive: true}}
	label := layout.TextOp{Rect: pr(10, 200, 100, 20), Clip: damageFrame, Text: "label", Selectable: true}
	scene := layout.Scene{Ops: []layout.Op{pane, button, row, label}}
	for name, c := range map[string]struct {
		was, is  presentation
		animated []layout.PointRect
		want     []layout.PointRect
	}{
		"a pane that shows no hover": {is: presentation{moving: true, hovers: map[string]float64{"pane": 0.5}}},
		"a row fading in":            {is: presentation{moving: true, hovers: map[string]float64{"pane": 0.5, "row": 0.5}}, want: []layout.PointRect{row.Rect}},
		"from a row to a button": {
			was: presentation{hovered: "row", hovers: map[string]float64{"pane": 1, "row": 1}},
			is:  presentation{hovered: "button", hovers: map[string]float64{"pane": 1, "row": 0.9, "button": 0.1}}, want: []layout.PointRect{row.Rect, button.Rect}},
		"a press":           {is: presentation{pressed: "button", presses: map[string]float64{"button": 0.2}}, want: []layout.PointRect{button.Rect}},
		"text selected":     {is: presentation{sel: textSel{op: 3, text: "label", to: 2, ok: true}}, want: []layout.PointRect{label.Rect}},
		"text deselected":   {was: presentation{sel: textSel{op: 3, text: "label", to: 2, ok: true}}, want: []layout.PointRect{label.Rect}},
		"a label scrolling": {is: presentation{scroll: textScroll{text: "label", rect: label.Rect}}, want: []layout.PointRect{label.Rect}},
		"an animation":      {animated: []layout.PointRect{pr(300, 50, 20, 20)}, want: []layout.PointRect{pr(300, 50, 20, 20)}},
	} {
		last := &drawnFrame{scene: scene, pres: c.was, width: 400, height: 300, animated: c.animated}
		rects, full := frameDamage(last, scene, c.is, 400, 300, 2, "")
		if full || len(rects) != len(c.want) {
			t.Errorf("%s: %v full %v, want %v", name, rects, full, c.want)
			continue
		}
		for _, r := range c.want {
			if !covers(rects, r) {
				t.Errorf("%s: %v does not cover %v", name, rects, r)
			}
		}
	}
}
