package layout

import (
	"image/color"
	"testing"
)

// TestTextBandsDrawUnderTheGrid draws a band behind lines of the grid, at
// their real heights, from its column less its pad, under the cells; a
// band running out of the grid is clipped to it; a terminal ignores bands.
func TestTextBandsDrawUnderTheGrid(t *testing.T) {
	fill := color.NRGBA{R: 40, G: 40, B: 40, A: 255}
	root := Text{String: "a\nb\nc\nd", Scale: []float64{1, 2}, Bands: []Band{
		{From: 1, To: 3, Col: 2, Pad: 4, Fill: fill},
		{From: -2, To: 1, Fill: fill},
		{From: 3, To: 9, Fill: fill},
		{From: 5, To: 9, Fill: fill}, // wholly past the grid
		{From: 2, To: 2, Fill: fill}, // empty
	}}
	scene := LayoutScene(root, 200, 100, Metrics{Column: 10, Line: 20})
	var boxes []BoxOp
	cells := -1
	for i, op := range scene.Ops {
		switch o := op.(type) {
		case BoxOp:
			if o.Box.Background == fill {
				boxes = append(boxes, o)
				if cells >= 0 {
					t.Fatalf("band %d drawn over the cells", i)
				}
			}
		case CellsOp:
			cells = i
		}
	}
	if len(boxes) != 3 {
		t.Fatalf("%d bands drawn, want 3: %+v", len(boxes), boxes)
	}
	// Line 1 is 40 tall from y 20; line 2 20 tall: the band is 20..80.
	if b := boxes[0]; b.Rect != (PointRect{X: 16, Y: 20, W: 184, H: 60}) || !b.Box.Round {
		t.Errorf("band = %+v, want lines 1–2 from column 2 less 4", b.Rect)
	}
	// Starting above the grid: it runs out of the top, clipped there.
	if b := boxes[1]; b.Rect.Y != -40 || b.Rect.Y+b.Rect.H != 20 || b.Clip.Y != 0 {
		t.Errorf("band above = %+v clip %+v", b.Rect, b.Clip)
	}
	if b := boxes[2]; b.Rect.Y != 80 || b.Clip.Y+b.Clip.H != 100 {
		t.Errorf("band below = %+v clip %+v", b.Rect, b.Clip)
	}
	if banded, plain := Compose(root, 10, 4).Frame, Compose(Text{String: root.String}, 10, 4).Frame; banded != plain {
		t.Fatalf("Bands changed a terminal frame:\n%q\n%q", banded, plain)
	}
}

// TestTextBandRisesIntoTheRoomAbove starts a band Rise points above its
// first line, in the room under the line before it.
func TestTextBandRisesIntoTheRoomAbove(t *testing.T) {
	fill := color.NRGBA{R: 40, G: 40, B: 40, A: 255}
	root := Text{String: "a\nb\nc", Below: map[int]Node{0: &Spacer{NodeBase: NodeBase{H: Points(6)}}}, Bands: []Band{{From: 1, To: 3, Fill: fill, Rise: 6}}}
	scene := LayoutScene(root, 200, 100, Metrics{Column: 10, Line: 20})
	for _, op := range scene.Ops {
		if o, ok := op.(BoxOp); ok && o.Box.Background == fill {
			// Line 1 starts at 20 + 6 (the room under line 0); the band 6 above.
			if o.Rect.Y != 20 || o.Rect.Y+o.Rect.H != 66 {
				t.Fatalf("band = %+v, want 20..66", o.Rect)
			}
			return
		}
	}
	t.Fatal("no band drawn")
}
