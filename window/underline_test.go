package window

import (
	"math"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// A cell run's underline attribute becomes the shape the painters draw: its
// style picks the geometry, which stays inside the run and the cell.
func TestUnderlineShapeByStyle(t *testing.T) {
	t.Parallel()
	const x, w, y, th, bottom = 10.0, 40.0, 20.0, 1.0, 26.0
	within := func(t *testing.T, s cellShape) {
		t.Helper()
		const eps = 1e-9
		for _, r := range s.rects {
			if r.X < x-eps || r.X+r.W > x+w+eps || r.Y+r.H > bottom+eps || r.W <= 0 || r.H <= 0 {
				t.Fatalf("rect %+v outside the run [%v, %v] or below the foot %v", r, x, x+w, bottom)
			}
		}
		for _, pl := range s.polys {
			for _, p := range pl.pts {
				if p.X < x-eps || p.X > x+w+eps || p.Y+pl.width/2 > bottom+eps {
					t.Fatalf("point %v outside the run or below the foot %v", p, bottom)
				}
			}
		}
	}
	t.Run("none", func(t *testing.T) {
		t.Parallel()
		if got := underlineShape(uv.UnderlineNone, x, w, y, th, bottom); len(got.rects)+len(got.polys) != 0 {
			t.Fatalf("no underline drew %+v", got)
		}
	})
	t.Run("single", func(t *testing.T) {
		t.Parallel()
		got := underlineShape(uv.UnderlineSingle, x, w, y, th, bottom)
		if len(got.rects) != 1 || len(got.polys) != 0 || got.rects[0] != (shapeRect{X: x, Y: y, W: w, H: th, Alpha: 1}) {
			t.Fatalf("single = %+v", got)
		}
	})
	t.Run("double", func(t *testing.T) {
		t.Parallel()
		got := underlineShape(uv.UnderlineDouble, x, w, y, th, bottom)
		within(t, got)
		if len(got.rects) != 2 || got.rects[1].Y-got.rects[0].Y < 2*th || got.rects[0].W != w || got.rects[1].W != w {
			t.Fatalf("double = %+v, want two full lines apart", got)
		}
	})
	t.Run("double stays in the cell", func(t *testing.T) {
		t.Parallel()
		within(t, underlineShape(uv.UnderlineDouble, x, w, y, th, y+th))
	})
	for _, tc := range []struct {
		name  string
		style uv.Underline
	}{{"dotted", uv.UnderlineDotted}, {"dashed", uv.UnderlineDashed}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := underlineShape(tc.style, x, w, y, th, bottom)
			within(t, got)
			if len(got.rects) < 3 {
				t.Fatalf("%s = %+v, want several marks", tc.name, got)
			}
			covered := 0.0
			for _, r := range got.rects {
				if r.Y != y || r.H != th {
					t.Fatalf("%s mark %+v off the line", tc.name, r)
				}
				covered += r.W
			}
			if covered >= w*0.8 || covered <= w*0.2 {
				t.Fatalf("%s covers %v of %v: want gaps between marks", tc.name, covered, w)
			}
		})
	}
	t.Run("dotted is finer than dashed", func(t *testing.T) {
		t.Parallel()
		dots, dashes := underlineShape(uv.UnderlineDotted, x, w, y, th, bottom), underlineShape(uv.UnderlineDashed, x, w, y, th, bottom)
		if dots.rects[0].W >= dashes.rects[0].W {
			t.Fatalf("a dot %+v is not shorter than a dash %+v", dots.rects[0], dashes.rects[0])
		}
	})
	t.Run("curly", func(t *testing.T) {
		t.Parallel()
		got := underlineShape(uv.UnderlineCurly, x, w, y, th, bottom)
		within(t, got)
		if len(got.polys) != 1 || got.polys[0].fill || len(got.rects) != 0 {
			t.Fatalf("curly = %+v, want one stroked wave", got)
		}
		pts := got.polys[0].pts
		if pts[0].X != x || pts[len(pts)-1].X != x+w {
			t.Fatalf("the wave runs %v..%v, want the run %v..%v", pts[0].X, pts[len(pts)-1].X, x, x+w)
		}
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range pts {
			lo, hi = min(lo, p.Y), max(hi, p.Y)
		}
		if hi-lo < 1.5*th {
			t.Fatalf("the wave spans %v..%v: flat", lo, hi)
		}
	})
	t.Run("curly runs join", func(t *testing.T) {
		t.Parallel()
		// Two runs side by side draw the wave one run would: its phase
		// follows x, not where a run starts.
		left := underlineShape(uv.UnderlineCurly, x, 13, y, th, bottom).polys[0].pts
		right := underlineShape(uv.UnderlineCurly, x+13, w-13, y, th, bottom).polys[0].pts
		if a, b := left[len(left)-1], right[0]; math.Abs(a.Y-b.Y) > 1e-9 {
			t.Fatalf("the wave breaks at the join: %v then %v", a, b)
		}
	})
	t.Run("curly stays in the cell", func(t *testing.T) {
		t.Parallel()
		// A foot right under the line: the wave moves up rather than out.
		within(t, underlineShape(uv.UnderlineCurly, x, w, y, th, y+th))
	})
}
