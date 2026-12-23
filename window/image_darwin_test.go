package window

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

func TestFitRect(t *testing.T) {
	box := layout.PointRect{X: 10, Y: 20, W: 100, H: 50}
	for _, c := range []struct {
		fit  layout.ImageFit
		w, h float64
		want layout.PointRect
	}{
		{layout.ImageContain, 200, 200, layout.PointRect{X: 35, Y: 20, W: 50, H: 50}},
		{layout.ImageContain, 400, 100, layout.PointRect{X: 10, Y: 32.5, W: 100, H: 25}},
		{layout.ImageCover, 200, 200, layout.PointRect{X: 10, Y: -5, W: 100, H: 100}},
		{layout.ImageStretch, 3, 7, box},
		{layout.ImageContain, 0, 7, box},
	} {
		if got := fitRect(box, c.w, c.h, c.fit); got != c.want {
			t.Errorf("fit %v %vx%v = %+v, want %+v", c.fit, c.w, c.h, got, c.want)
		}
	}
}

// quarters is a 2×2 picture: red, green on top; blue, white below.
func quarters() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(5, 5, 7, 7)) // not at the origin
	img.Set(5, 5, color.NRGBA{R: 255, A: 255})
	img.Set(6, 5, color.NRGBA{G: 255, A: 255})
	img.Set(5, 6, color.NRGBA{B: 255, A: 255})
	img.Set(6, 6, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	return img
}

func TestSnapshotImage(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	src := quarters()
	op := layout.ImageOp{Rect: layout.PointRect{X: 10, Y: 10, W: 40, H: 40}, Clip: layout.PointRect{W: 100, H: 100}, Source: src, Fit: layout.ImageStretch}
	img := renderImage(layout.Scene{Ops: []layout.Op{op}}, darkTheme, metrics(), 60, 60, 2, nil, presentation{})
	at := func(x, y float64) color.Color { return img.At(int(x*2), int(y*2)) }
	// Upright, each quarter where the picture has it (sampled away from the
	// smoothed middle).
	for _, c := range []struct {
		x, y float64
		want color.Color
	}{
		{14, 14, color.RGBA{R: 255, A: 255}},
		{46, 14, color.RGBA{G: 255, A: 255}},
		{14, 46, color.RGBA{B: 255, A: 255}},
		{46, 46, color.RGBA{R: 255, G: 255, B: 255, A: 255}},
		{55, 30, toColor(darkTheme.bg)},
	} {
		if got := at(c.x, c.y); !near(got, c.want, 40) {
			t.Errorf("at (%v, %v): %v, want %v", c.x, c.y, got, c.want)
		}
	}
	// Cover crops to its box: nothing drawn outside it.
	op.Rect, op.Fit = layout.PointRect{X: 10, Y: 10, W: 40, H: 10}, layout.ImageCover
	img = renderImage(layout.Scene{Ops: []layout.Op{op}}, darkTheme, metrics(), 60, 60, 2, nil, presentation{})
	if got := img.At(30*2, 25*2); !near(got, toColor(darkTheme.bg), 10) {
		t.Errorf("cover drew outside its box: %v", got)
	}
}

func TestSnapshotAspectImageUsesSolvedWidth(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	src := image.NewRGBA(image.Rect(0, 0, 40, 20)) // 2:1
	red := color.RGBA{R: 255, A: 255}
	for i := 0; i < len(src.Pix); i += 4 {
		copy(src.Pix[i:i+4], []byte{red.R, red.G, red.B, red.A})
	}
	m := metrics()
	width := 100 * m.Column
	// The picture is contained in its solved box: full width and half as
	// tall; capped at a quarter, where the box is wider than the picture, so
	// the picture is centered in it.
	for _, tc := range []struct {
		name string
		h    layout.Size
		want layout.PointRect
	}{
		{name: "derived", h: layout.Auto(), want: layout.PointRect{W: width, H: width / 2}},
		{name: "capped", h: layout.Auto().AtMost(int(width / 4)), want: layout.PointRect{X: width / 4, W: width / 2, H: width / 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := func() layout.Node {
				return layout.Col{Children: []layout.Node{
					layout.Image{NodeBase: layout.NodeBase{W: layout.Grow(1), H: tc.h}, Source: src, Fit: layout.ImageContain, Aspect: true},
				}}
			}
			img, err := Snapshot(snapApp(root), Options{Width: 100, Height: 40}, 1)
			if err != nil {
				t.Fatal(err)
			}
			if bounds := img.Bounds(); math.Abs(float64(bounds.Dx())-width) > 1 {
				t.Fatalf("snapshot bounds %v, want %v points wide", bounds, width)
			}
			// Red just inside each edge of the picture, background just
			// outside it.
			for _, c := range []struct {
				x, y float64
				red  bool
			}{
				{tc.want.X + 2, tc.want.Y + 2, true}, {tc.want.X + tc.want.W - 2, tc.want.Y + 2, true},
				{tc.want.X + 2, tc.want.Y + tc.want.H - 2, true}, {tc.want.X + tc.want.W - 2, tc.want.Y + tc.want.H - 2, true},
				{tc.want.X - 2, tc.want.Y + tc.want.H/2, false}, {tc.want.X + tc.want.W + 2, tc.want.Y + tc.want.H/2, false},
				{tc.want.X + tc.want.W/2, tc.want.Y + tc.want.H + 2, false},
			} {
				if c.x < 0 || c.y < 0 || int(c.x) >= img.Bounds().Dx() || int(c.y) >= img.Bounds().Dy() {
					continue
				}
				if got := img.At(int(c.x), int(c.y)); near(got, red, 16) != c.red {
					t.Errorf("pixel at (%v, %v) = %v, want red=%v", c.x, c.y, got, c.red)
				}
			}
		})
	}
}

func TestImageCache(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	scene := layout.Scene{Ops: []layout.Op{layout.ImageOp{Rect: layout.PointRect{W: 4, H: 4}, Clip: layout.PointRect{W: 10, H: 10}, Source: src}}}
	cached := func() (uintptr, bool) {
		images.Lock()
		defer images.Unlock()
		c, ok := images.m[image.Image(src)]
		if !ok {
			return 0, false
		}
		return c.ref, true
	}
	renderImage(scene, darkTheme, metrics(), 10, 10, 1, nil, presentation{})
	first, ok := cached()
	if !ok || first == 0 {
		t.Fatal("not cached")
	}
	renderImage(scene, darkTheme, metrics(), 10, 10, 1, nil, presentation{})
	if again, _ := cached(); again != first {
		t.Error("converted again while still drawn")
	}
	renderImage(layout.Scene{}, darkTheme, metrics(), 10, 10, 1, nil, presentation{})
	if _, ok := cached(); ok {
		t.Error("kept after a frame without it")
	}
	// An empty picture and an uncomparable one draw nothing and leak
	// nothing.
	empty := layout.ImageOp{Rect: layout.PointRect{W: 4, H: 4}, Clip: layout.PointRect{W: 10, H: 10}, Source: image.NewRGBA(image.Rect(0, 0, 0, 0))}
	odd := layout.ImageOp{Rect: layout.PointRect{W: 4, H: 4}, Clip: layout.PointRect{W: 10, H: 10}, Source: uncomparable{image.NewRGBA(image.Rect(0, 0, 2, 2)), nil}}
	renderImage(layout.Scene{Ops: []layout.Op{empty, odd}}, darkTheme, metrics(), 10, 10, 1, nil, presentation{})
	images.Lock()
	n := len(images.m)
	images.Unlock()
	if n != 1 { // the empty one, cached as unconvertible
		t.Errorf("%d cached", n)
	}
}

// uncomparable is an image type that cannot be a map key.
type uncomparable struct {
	*image.RGBA
	_ []int
}

func TestRoundImagesClipTheirCorners(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	red := color.RGBA{0xff, 0, 0, 0xff}
	src := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range src.Pix {
		src.Pix[i] = []uint8{0xff, 0, 0, 0xff}[i%4]
	}
	for _, round := range []bool{false, true} {
		root := func() layout.Node {
			return layout.Col{Children: []layout.Node{layout.Row{Children: []layout.Node{
				layout.Image{NodeBase: layout.NodeBase{W: layout.Points(40), H: layout.Points(40), Box: layout.Box{Round: round}}, Source: src, Fit: layout.ImageCover},
			}}}}
		}
		img, err := Snapshot(snapApp(root), Options{Width: 10, Height: 4}, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got := img.At(20, 20); !near(got, red, 0x10) {
			t.Fatalf("round %v: middle %v, want red", round, got)
		}
		if corner := near(img.At(0, 0), red, 0x10); corner == round {
			t.Errorf("round %v: corner red = %v", round, corner)
		}
	}
}

func TestPicturesRoundInProportion(t *testing.T) {
	thumb, cover := cgRect(0, 0, 32, 32), cgRect(0, 0, 300, 300)
	if r := boxRadius(thumb, true); r < 3 || r > 5 {
		t.Errorf("a 32pt picture's radius is %v, want about 4", r)
	}
	if r := boxRadius(cover, true); r != 10 {
		t.Errorf("a 300pt picture's radius is %v, want the 10pt cap", r)
	}
	// A plain 32pt box keeps its pill-like radius (tabs, buttons, rows).
	if r := boxRadius(thumb, false); r != 10 {
		t.Errorf("a 32pt box's radius is %v, want 10", r)
	}
}

func TestBareInputsDrawNoField(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	red := color.NRGBA{0xc0, 0x20, 0x20, 0xff}
	for _, bare := range []bool{false, true} {
		root := func() layout.Node {
			return layout.Col{Children: []layout.Node{layout.Row{NodeBase: layout.NodeBase{NoPadding: true, Box: layout.Box{Background: red}}, Children: []layout.Node{
				layout.Input{Placeholder: "", Focused: true, Bare: bare},
			}}}}
		}
		img, err := Snapshot(snapApp(root), Options{Width: 20, Height: 2}, 1)
		if err != nil {
			t.Fatal(err)
		}
		// Mid-field, right of the caret: the container's red shows only when bare.
		if got := near(img.At(80, 8), red, 0x18); got != bare {
			t.Errorf("bare %v: red at the field's middle = %v", bare, got)
		}
	}
}
