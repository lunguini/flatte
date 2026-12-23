package window

import (
	"math"
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// The icon tests draw into a 2-column, 20pt line at a fractional position.
const ix, iy, iw, ih, icol = 30.5, 40.0, 15.6, 20.0, 7.8

func inside(p point) bool { return p.X >= ix && p.X <= ix+iw && p.Y >= iy && p.Y <= iy+ih }

func TestIconShapesStayInTheirColumns(t *testing.T) {
	for _, name := range []layout.IconName{layout.IconChevronRight, layout.IconDisclosureClosed, layout.IconDisclosureOpen, layout.IconDot, layout.IconCircle} {
		s, ok := iconShape(name, ix, iy, iw, ih, icol)
		if !ok {
			t.Fatalf("icon %d has no shape", name)
		}
		for _, p := range s.polys {
			for _, pt := range p.pts {
				if !inside(pt) {
					t.Errorf("icon %d point %+v outside its rect", name, pt)
				}
			}
		}
		for _, c := range s.circles {
			if !inside(point{c.c.X - c.r, c.c.Y - c.r}) || !inside(point{c.c.X + c.r, c.c.Y + c.r}) {
				t.Errorf("icon %d circle %+v outside its rect", name, c)
			}
		}
	}
	// A blank icon is a shape with nothing in it: it draws nothing.
	if blank, ok := iconShape(layout.IconBlank, ix, iy, iw, ih, icol); !ok || len(blank.rects)+len(blank.arcs)+len(blank.polys)+len(blank.circles) != 0 {
		t.Errorf("IconBlank = %+v, %v; want an empty shape", blank, ok)
	}
	if _, ok := iconShape(layout.IconNone, ix, iy, iw, ih, icol); ok {
		t.Error("IconNone has a shape; it should draw its text")
	}
	if _, ok := iconShape(layout.IconName(99), ix, iy, iw, ih, icol); ok {
		t.Error("an unknown icon has a shape; it should draw its text")
	}
}

func TestIconShapes(t *testing.T) {
	// Icons sit where the terminal spells them: centered on the first
	// column (the marker), vertically centered in the line.
	cx, cy := ix+icol/2, iy+ih/2
	dot, _ := iconShape(layout.IconDot, ix, iy, iw, ih, icol)
	if len(dot.circles) != 1 || !dot.circles[0].fill || dot.circles[0].c != (point{cx, cy}) {
		t.Fatalf("dot = %+v, want a filled circle at %v,%v", dot, cx, cy)
	}
	ring, _ := iconShape(layout.IconCircle, ix, iy, iw, ih, icol)
	if len(ring.circles) != 1 || ring.circles[0].fill {
		t.Fatalf("circle = %+v, want an outlined circle", ring)
	}
	// ▸ is an open chevron pointing right: its tip is its rightmost point,
	// on the center line.
	closed, _ := iconShape(layout.IconDisclosureClosed, ix, iy, iw, ih, icol)
	tip := closed.polys[0].pts[1]
	for _, p := range closed.polys[0].pts {
		if p.X > tip.X {
			t.Fatalf("▸ %+v: tip %+v is not rightmost", closed.polys[0].pts, tip)
		}
	}
	if closed.polys[0].fill || closed.polys[0].width <= 0 || math.Abs(tip.Y-cy) > 1e-9 {
		t.Fatalf("▸ = %+v", closed.polys[0])
	}
	// ▾ points down (the chevron turned: its tip still the middle point).
	open, _ := iconShape(layout.IconDisclosureOpen, ix, iy, iw, ih, icol)
	low := open.polys[0].pts[1]
	for _, p := range open.polys[0].pts {
		if p.Y > low.Y {
			t.Fatalf("▾ %+v: tip %+v is not lowest", open.polys[0].pts, low)
		}
	}
	// The chevron is a stroked, open shape pointing right.
	chev, _ := iconShape(layout.IconChevronRight, ix, iy, iw, ih, icol)
	if p := chev.polys[0]; p.fill || len(p.pts) != 3 || !(p.pts[1].X > p.pts[0].X) || !(p.width > 1) {
		t.Fatalf("chevron = %+v", p)
	}
}

func TestFileTypeIconsStayInTheirBox(t *testing.T) {
	const cx, cy, s = 50.0, 40.0, 14.0
	for name := layout.IconMarkdown; name <= layout.IconFolders; name++ {
		g, ok := symbol(name, cx, cy, s)
		if !ok || len(g.polys)+len(g.circles) == 0 {
			t.Fatalf("icon %d has no shape", name)
		}
		for _, p := range g.polys {
			if !p.fill && !(p.round && p.width >= 1.25) {
				t.Errorf("icon %d stroke %+v: want round, at least 1.25pt", name, p)
			}
			for _, pt := range p.pts {
				if math.Abs(pt.X-cx) > s/2 || math.Abs(pt.Y-cy) > s/2 {
					t.Errorf("icon %d point %+v outside its %vpt box", name, pt, s)
				}
			}
		}
		for _, c := range g.circles {
			if math.Abs(c.c.X-cx)+c.r > s/2+1e-9 || math.Abs(c.c.Y-cy)+c.r > s/2+1e-9 {
				t.Errorf("icon %d circle %+v outside its box", name, c)
			}
		}
	}
}

// A menu button's chevron fills its ChevronRect across with its ink, the
// square ends of its stroke included, and centers in it down; a button
// without one draws none.
func TestMenuChevronInkFillsItsRect(t *testing.T) {
	r := layout.PointRect{X: 40.25, Y: 10, W: layout.MenuChevronPoints, H: 26}
	for _, name := range []layout.IconName{layout.IconChevronDown, layout.IconChevronUp} {
		s, ok := menuChevron(layout.ControlOp{Chevron: name, ChevronRect: r})
		if !ok || len(s.polys) != 1 || s.polys[0].width != chevronStroke {
			t.Fatalf("chevron %d = %+v, %v", name, s, ok)
		}
		lo, hi, top, bottom := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range s.polys[0].pts {
			lo, hi = min(lo, p.X), max(hi, p.X)
			top, bottom = min(top, p.Y), max(bottom, p.Y)
		}
		if math.Abs(lo-chevronCap-r.X) > 1e-9 || math.Abs(hi+chevronCap-(r.X+r.W)) > 1e-9 {
			t.Errorf("chevron %d ink %v..%v, want %v..%v", name, lo-chevronCap, hi+chevronCap, r.X, r.X+r.W)
		}
		if math.Abs((top+bottom)/2-(r.Y+r.H/2)) > 1e-9 {
			t.Errorf("chevron %d centered at %v, want %v", name, (top+bottom)/2, r.Y+r.H/2)
		}
	}
	if _, ok := menuChevron(layout.ControlOp{ChevronRect: r}); ok {
		t.Error("a button without a chevron draws one")
	}
}
