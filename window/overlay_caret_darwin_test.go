package window

import (
	"image"
	"image/color"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// A caret is painted after the frame (so it can blink), but an overlay
// opened over it still hides it: a popover over a text's carets hides
// them, a caret outside it still shows, and the caret of a field inside
// the overlay shows over it.
func TestOverlayHidesTheCaretUnderIt(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	red := color.NRGBA{0xff, 0, 0, 0xff}
	root := func(field bool) layout.Node {
		var inside []layout.Node
		if field {
			inside = append(inside, layout.Input{NodeBase: layout.NodeBase{ID: "field", W: layout.Grow(1)}, Value: "x", Caret: 1, Focused: true})
		}
		return layout.Col{Children: []layout.Node{
			layout.Text{NodeBase: layout.NodeBase{ID: "a", W: layout.Fixed(12), H: layout.Fixed(2)}, String: "      \n      ", Caret: &layout.Caret{X: 1}, Carets: []layout.Caret{{X: 3}}},
			layout.Text{NodeBase: layout.NodeBase{ID: "b", H: layout.Fixed(2)}, String: "      \n      ", Carets: []layout.Caret{{X: 1}}},
			layout.Col{NodeBase: layout.NodeBase{ID: "cover", Overlay: true, Anchor: "a", Over: true, W: layout.Fixed(12), H: layout.Fixed(2),
				Box: layout.Box{Fill: layout.FillRaised}}, Children: inside},
		}}
	}
	m := newTheme(themeFor(nil, true, nil)).metrics()
	cell := m.Cell(layout.FaceCode)
	shot := func(field bool) (image.Image, layout.Scene) {
		type st struct{}
		app := flatte.App[st]{State: &st{}, View: func(*st, flatte.RenderContext) flatte.Frame {
			return flatte.Frame{CursorStyle: &flatte.CursorStyle{Color: red}, Root: root(field)}
		}}
		img, err := Snapshot(app, Options{Width: 20, Height: 6}, 2)
		if err != nil {
			t.Fatal(err)
		}
		return img, layout.LayoutScene(root(field), 20*m.Column, 6*m.Line, m)
	}
	has := func(img image.Image, r layout.PointRect, want func(r, g, b uint32) bool) bool {
		for y := int(r.Y * 2); y < int((r.Y+r.H)*2); y++ {
			for x := int(r.X * 2); x < int((r.X+r.W)*2); x++ {
				cr, g, b, _ := img.At(x, y).RGBA()
				if want(cr, g, b) {
					return true
				}
			}
		}
		return false
	}
	reddish := func(r, g, b uint32) bool { return r > 0x6000 && r > 2*g && r > 2*b }
	caretAt := func(s layout.Scene, id string, col int) layout.PointRect {
		r := s.Rects[id]
		return layout.PointRect{X: r.X + float64(col)*cell.Column - 1, Y: r.Y + 1, W: 4, H: cell.Line - 2}
	}
	img, s := shot(false)
	cover := s.Rects["cover"]
	if a := caretAt(s, "a", 3); a.X+a.W > cover.X+cover.W || a.Y+a.H > cover.Y+cover.H || a.X < cover.X {
		t.Fatalf("the overlay %+v does not cover a's carets %+v", cover, a)
	}
	if has(img, caretAt(s, "a", 1), reddish) || has(img, caretAt(s, "a", 3), reddish) {
		t.Error("a caret under the overlay shows through it")
	}
	if !has(img, caretAt(s, "b", 1), reddish) {
		t.Error("the caret outside the overlay is gone")
	}

	img, s = shot(true)
	accent := rgbaOf(themeFor(nil, true, nil).Accent)
	f := s.Rects["field"]
	near := func(r, g, b uint32) bool {
		d := func(v uint32, w float64) float64 { x := float64(v)/0xffff - w; return x * x }
		return d(r, accent.R)+d(g, accent.G)+d(b, accent.B) < 0.02
	}
	if !has(img, f, near) {
		t.Error("the overlay's own field has no caret")
	}
}
