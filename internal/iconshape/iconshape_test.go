package iconshape

import (
	"math"
	"testing"
)

// The stroke's half width in the unit box, as the hosts draw a large icon.
const halfStroke = 1.0 / 18

func TestFileTypeShapesStayInTheUnitBox(t *testing.T) {
	if len(FileTypes) != 15 {
		t.Fatalf("%d file-type shapes, want 15", len(FileTypes))
	}
	// Points stay within 0.48, as the other large icons do, so a stroke's
	// round cap reaches at most just past the box.
	in := func(p Point) bool {
		return math.Abs(p.X) <= 0.48+1e-9 && math.Abs(p.Y) <= 0.48+1e-9
	}
	for i, s := range append(append([]Shape(nil), FileTypes...), MoreFileTypes...) {
		if len(s.Strokes)+len(s.Circles) == 0 {
			t.Errorf("shape %d is empty", i)
		}
		for _, st := range s.Strokes {
			if len(st.Pts) < 2 {
				t.Errorf("shape %d has a stroke of %d points", i, len(st.Pts))
			}
			for _, p := range st.Pts {
				if !in(p) {
					t.Errorf("shape %d point %+v leaves the box", i, p)
				}
			}
		}
		for _, c := range s.Circles {
			if math.Abs(c.C.X)+c.R > 0.5+1e-9 || math.Abs(c.C.Y)+c.R > 0.5+1e-9 {
				t.Errorf("shape %d circle %+v leaves the box", i, c)
			}
		}
	}
}

func TestMonogramLettersSitSideBySide(t *testing.T) {
	// The two capitals keep a gap wider than a stroke between them.
	go_ := FileTypes[1]
	var leftMax, rightMin = -1.0, 1.0
	for _, st := range go_.Strokes {
		for _, p := range st.Pts {
			if p.X < 0 {
				leftMax = max(leftMax, p.X)
			} else {
				rightMin = min(rightMin, p.X)
			}
		}
	}
	if gap := rightMin - leftMax; gap < 2*halfStroke+0.05 {
		t.Errorf("letters %.3f apart; want a visible gap", gap)
	}
}

func TestArcEndsAtItsAngles(t *testing.T) {
	pts := arc(Point{0, 0}, 1, 2, 0, 90)
	if a, b := pts[0], pts[len(pts)-1]; math.Abs(a.X-1) > 1e-9 || math.Abs(a.Y) > 1e-9 || math.Abs(b.X) > 1e-9 || math.Abs(b.Y-2) > 1e-9 {
		t.Fatalf("arc ends %+v %+v, want (1,0) and (0,2)", a, b)
	}
}

func TestSharedShapesAreTheFileTypesThenTheOutline(t *testing.T) {
	if len(Shared) != len(FileTypes)+7+len(MoreFileTypes) { // outline, asterisk, light bulb, replace all, hexagon, puzzle, folders
		t.Fatalf("%d shared shapes for %d file types", len(Shared), len(FileTypes))
	}
	o := Shared[len(FileTypes)]
	if len(o.Circles) != 3 || len(o.Strokes) != 3 {
		t.Fatalf("outline: %d bullets, %d lines; want three of each", len(o.Circles), len(o.Strokes))
	}
	// The second and third rows sit a step in from the first.
	if !(o.Circles[1].C.X > o.Circles[0].C.X && o.Circles[2].C.X == o.Circles[1].C.X) {
		t.Fatalf("outline rows are not indented: %+v", o.Circles)
	}
	for _, c := range o.Circles {
		if math.Abs(c.C.X)+c.R > 0.5 || math.Abs(c.C.Y)+c.R > 0.5 {
			t.Fatalf("outline bullet %+v leaves the box", c)
		}
	}
}

func TestPuzzleStaysInItsBoxAndIsOneClosedOutline(t *testing.T) {
	p := Shared[len(FileTypes)+5]
	if len(p.Strokes) != 1 || len(p.Circles) != 0 {
		t.Fatalf("puzzle: %d strokes, %d circles; want one outline", len(p.Strokes), len(p.Circles))
	}
	pts := p.Strokes[0].Pts
	if pts[0] != pts[len(pts)-1] {
		t.Errorf("puzzle outline is open: %+v .. %+v", pts[0], pts[len(pts)-1])
	}
	for _, pt := range pts {
		if math.Abs(pt.X) > 0.45 || math.Abs(pt.Y) > 0.45 {
			t.Fatalf("puzzle point %+v leaves the box", pt)
		}
	}
}

func TestFoldersStayInTheBoxWithTheFrontOneClosed(t *testing.T) {
	f := Shared[len(FileTypes)+6]
	if len(f.Strokes) != 2 {
		t.Fatalf("folders: %d strokes; want the front folder and the back one's edges", len(f.Strokes))
	}
	front := f.Strokes[0].Pts
	if front[0] != front[len(front)-1] {
		t.Errorf("front folder is open: %+v .. %+v", front[0], front[len(front)-1])
	}
	for _, s := range f.Strokes {
		for _, pt := range s.Pts {
			if math.Abs(pt.X) > 0.45 || math.Abs(pt.Y) > 0.45 {
				t.Fatalf("folders point %+v leaves the box", pt)
			}
		}
	}
}
