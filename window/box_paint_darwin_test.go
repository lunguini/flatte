package window

import (
	"image"
	"reflect"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func distinctColors(img image.Image, r layout.PointRect, scale float64) int {
	colors := make(map[[4]uint32]struct{})
	for y := int(r.Y * scale); y < int((r.Y+r.H)*scale); y++ {
		for x := int(r.X * scale); x < int((r.X+r.W)*scale); x++ {
			red, green, blue, alpha := img.At(x, y).RGBA()
			colors[[4]uint32{red, green, blue, alpha}] = struct{}{}
		}
	}
	return len(colors)
}

func TestSnapshotPaintsChildrenInRoundedFilledBoxes(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		height layout.Size
		border layout.BorderKind
		fill   layout.Fill
	}{
		{name: "glass control", height: layout.ControlSize(), border: layout.BorderRounded, fill: layout.FillGlass},
		{name: "glass control borderless", height: layout.ControlSize(), fill: layout.FillGlass},
		{name: "glass compact", height: layout.Points(20), border: layout.BorderRounded, fill: layout.FillGlass},
		{name: "glass taller", height: layout.Points(72), border: layout.BorderRounded, fill: layout.FillGlass},
		{name: "opaque control", height: layout.ControlSize(), border: layout.BorderRounded, fill: layout.FillSurface},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := func(border layout.BorderKind) layout.Node {
				return layout.Col{
					NodeBase: layout.NodeBase{ID: "root", NoPadding: true},
					Children: []layout.Node{
						layout.Row{
							NodeBase: layout.NodeBase{
								// Keep the compact row free of the default panel inset.
								ID: "box", W: layout.Grow(1), H: tc.height, NoPadding: true,
								Box: layout.Box{Border: border, Fill: tc.fill, Round: true},
							},
							Align: layout.AlignCenter,
							Children: []layout.Node{
								layout.Label{NodeBase: layout.NodeBase{ID: "label", PadLeft: 1}, Text: "Paint"},
							},
						},
					},
				}
			}
			const scale = 2
			img, err := Snapshot(snapApp(func() layout.Node { return root(tc.border) }), Options{Width: 40, Height: 5}, scale)
			if err != nil {
				t.Fatal(err)
			}
			m := metrics()
			width, height := 40*m.Column, 5*m.Line
			scene := layout.LayoutScene(root(tc.border), width, height, m)
			borderless := layout.LayoutScene(root(layout.BorderNone), width, height, m)
			if len(scene.Ops) != len(borderless.Ops) {
				t.Fatalf("bordered scene has %d ops, borderless has %d", len(scene.Ops), len(borderless.Ops))
			}
			var label layout.TextOp
			for i, op := range scene.Ops {
				if box, ok := op.(layout.BoxOp); ok {
					box.Box.Border = layout.BorderNone
					op = box
				}
				if !reflect.DeepEqual(op, borderless.Ops[i]) {
					t.Errorf("scene op %d differs from borderless box beyond its border:\n got: %#v\nwant: %#v", i, op, borderless.Ops[i])
				}
				if text, ok := scene.Ops[i].(layout.TextOp); ok && text.ID == "label" {
					label = text
				}
			}
			if label.ID == "" {
				t.Fatal("layout scene has no label text operation")
			}
			if got := distinctColors(img, label.Rect, scale); got < 4 {
				t.Errorf("label area has %d distinct colors, want at least 4 (label text is missing)", got)
			}
			if !region(img, label.Rect, scale, toColor(darkTheme.text), 60) {
				t.Error("label text color is absent from its box")
			}
		})
	}
}
