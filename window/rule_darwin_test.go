package window

import (
	"image/color"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestSnapshotHairlineRuleIsOnePointAndPaints(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	root := func() layout.Node {
		return layout.Col{Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{H: layout.Points(24)}, Text: "top"},
			layout.Rule{NodeBase: layout.NodeBase{ID: "hairline"}, Hairline: true},
			layout.Label{NodeBase: layout.NodeBase{H: layout.Points(24)}, Text: "bottom"},
		}}
	}
	img, err := Snapshot(snapApp(root), Options{Width: 20, Height: 6}, 2)
	if err != nil {
		t.Fatal(err)
	}
	m := darkTheme.metrics()
	scene := layout.LayoutScene(root(), 20*m.Column, 6*m.Line, m)
	r := scene.Rects["hairline"]
	if r.H != 1 {
		t.Fatalf("hairline rect %+v, want a 1pt rule", r)
	}
	line := img.At(int((r.X+r.W/2)*2), int((r.Y+0.5)*2))
	if samePixel(line, toColor(darkTheme.bg)) {
		t.Fatalf("hairline pixel %v matches the window background", line)
	}
}

func samePixel(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
