package window

import (
	"testing"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

func TestSnapshotAutoFillTabsUsesWindowLayout(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	tabs := func(auto, fill bool) layout.Node {
		return kit.Tabs{ID: "tabs", AutoFill: auto, Fill: fill, Active: 0, Tabs: []kit.Tab{
			{ID: "first", Label: "a very wide first file.go", Close: "first:close"},
			{ID: "second", Label: "another wide file.go", Close: "second:close"},
		}}.Layout()
	}
	rootFor := func(auto, fill bool) layout.Node {
		return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), NoPadding: true}, Children: []layout.Node{tabs(auto, fill)}}
	}
	root := func() layout.Node { return rootFor(true, false) }
	th := Dark()
	const width, height = 24, 4
	m := metrics()
	scene := layout.LayoutScene(root(), width*m.Column, height*m.Line, m)
	if _, ok := scene.Rects["tabs.fill"]; !ok {
		t.Fatal("the window metrics did not select the filled tab branch")
	}
	first, second := scene.Rects["first"], scene.Rects["second"]
	if first.W != second.W {
		t.Fatalf("window auto-fill widths %v and %v are not equal", first.W, second.W)
	}

	img, err := Snapshot(snapApp(root), Options{Width: width, Height: height, Theme: &th}, 1)
	if err != nil {
		t.Fatal(err)
	}
	forced, err := Snapshot(snapApp(func() layout.Node { return rootFor(false, true) }), Options{Width: width, Height: height, Theme: &th}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds() != forced.Bounds() {
		t.Fatalf("auto-fill snapshot bounds %v, forced-fill bounds %v", img.Bounds(), forced.Bounds())
	}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if !near(img.At(x, y), forced.At(x, y), 0) {
				t.Fatalf("auto-fill snapshot differs from forced fill at (%d,%d): %v vs %v", x, y, img.At(x, y), forced.At(x, y))
			}
		}
	}
}
