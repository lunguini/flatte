package window

import (
	"image/color"
	"math"
	"testing"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

func TestSnapshotActionTextGlyphExpandsToFit(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	root := func() layout.Node {
		return layout.Row{Align: layout.AlignStart, Children: []layout.Node{
			kit.Action{ID: "shortcut", Icon: layout.IconNone, Glyph: "M↓", Color: layout.ColorDanger}.Layout(),
		}}
	}
	img, err := Snapshot(snapApp(root), Options{Width: 20, Height: 3}, 2)
	if err != nil {
		t.Fatal(err)
	}
	m := darkTheme.metrics()
	scene := layout.LayoutScene(root(), 20*m.Column, 3*m.Line, m)
	r := scene.Rects["shortcut"]
	var text layout.TextOp
	for _, op := range scene.Ops {
		if label, ok := op.(layout.TextOp); ok && label.Text == "M↓" {
			text = label
			break
		}
	}
	if text.Text != "M↓" {
		t.Fatal("text action did not lay out as a Label")
	}
	body := darkTheme.styleFont(layout.TextStyle{Color: layout.ColorDanger})
	if math.Abs(r.W-(body.width("M↓")+6)) > 0.01 {
		t.Fatalf("action width %v, want text plus two 3pt insets (%v)", r.W, body.width("M↓")+6)
	}
	left, right := text.Rect.X+body.width("M"), text.Rect.X+body.width("M↓")
	found := false
	for y := int(math.Floor(text.Rect.Y * 2)); y < int(math.Ceil((text.Rect.Y+text.Rect.H)*2)); y++ {
		for x := int(math.Floor(left * 2)); x < int(math.Ceil(right*2)); x++ {
			if !sameColor(img.At(x, y), toColor(darkTheme.bg)) {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatal("the second glyph has no painted pixels in the snapshot")
	}
}

func sameColor(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
