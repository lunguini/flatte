package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/window"
)

// galleryScale is the snapshots' pixels per point.
const galleryScale = 2

// galleryTol is how far, in points, two edges or centre lines may differ
// and still read as one: a glyph's side bearing, antialiasing.
const galleryTol = 1.5

// gallery is one page rendered whole in a window, its node rects in points
// and its pixels.
type gallery struct {
	img   image.Image
	rects map[string]layout.PointRect
}

// renderPage draws page p at density d in look, its text at text points (0:
// the theme's), in a window tall enough for the whole page, so nothing
// scrolls.
func renderPage(t *testing.T, p, d int, look flatte.Appearance, text float64) gallery {
	t.Helper()
	s := NewState()
	s.page = p
	s.dials[dialDensity].Select(d)
	s.text = text
	s.restyle()
	app := flatte.App[State]{State: s, Handle: Handle, View: View}
	opts := window.Options{Width: 140, Height: 40, Appearance: look}
	if _, err := window.Snapshot(app, opts, 1); err != nil {
		t.Fatal(err)
	}
	if s.line > 0 {
		opts.Height = int(math.Ceil(s.points[idContent].H/s.line)) + 8
	}
	img, err := window.Snapshot(app, opts, galleryScale)
	if err != nil {
		t.Fatal(err)
	}
	if v, c := s.points[idView], s.points[idContent]; c.H > v.H+0.5 {
		t.Fatalf("page %d: the window (%v) still scrolls its page (%v)", p, v.H, c.H)
	}
	return gallery{img: img, rects: s.points}
}

// writePNG writes img to path.
func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// differs reports whether a and b are told apart by eye: ink on a ground.
func differs(a, b image.Image, ax, ay, bx, by int) bool {
	r1, g1, b1, _ := a.At(ax, ay).RGBA()
	r2, g2, b2, _ := b.At(bx, by).RGBA()
	d := func(x, y uint32) int { return int(math.Abs(float64(int(x>>8) - int(y>>8)))) }
	return d(r1, r2)+d(g1, g2)+d(b1, b2) > 12
}

// inkLeft is the left edge, in points, of what r draws on the ground at
// ground's x (a column of the card's own padding), or NaN with no ink.
func (g gallery) inkLeft(r layout.PointRect, groundX float64) float64 {
	gx := int(groundX * galleryScale)
	y0, y1 := int(math.Ceil(r.Y*galleryScale)), int((r.Y+r.H)*galleryScale)
	for x := int(math.Floor(r.X * galleryScale)); x < int((r.X+r.W)*galleryScale); x++ {
		for y := y0; y < y1; y++ {
			if differs(g.img, g.img, x, y, gx, y) {
				return float64(x) / galleryScale
			}
		}
	}
	return math.NaN()
}

// inkDown reports whether the column at x, from y0 to y1, has ink on the
// ground at groundX.
func (g gallery) inkDown(x, y0, y1, groundX float64) bool {
	px, gx := int(x*galleryScale), int(groundX*galleryScale)
	for y := int(math.Ceil(y0 * galleryScale)); y < int(y1*galleryScale); y++ {
		if differs(g.img, g.img, px, y, gx, y) {
			return true
		}
	}
	return false
}

// inkDown2 reports whether r has ink at or below y, on the ground at
// groundX.
func (g gallery) inkDown2(r layout.PointRect, y, groundX float64) bool {
	for x := r.X; x < r.X+r.W; x += 1.0 / galleryScale {
		if g.inkDown(x, y, r.Y+r.H, groundX) {
			return true
		}
	}
	return false
}

// leadBand is the vertical extent, in points, of r's first band of ink on
// the ground at groundX: its primary control, before any gap of a step or
// more (the room above supporting text hung under it). ok is false with no
// ink.
func (g gallery) leadBand(r layout.PointRect, groundX, step float64) (top, bottom float64, ok bool) {
	gx := int(groundX * galleryScale)
	x0, x1 := int(math.Floor(r.X*galleryScale)), int((r.X+r.W)*galleryScale)
	gap := int(step * galleryScale * 0.75)
	first, last, empty := -1, -1, 0
	for y := int(math.Ceil(r.Y * galleryScale)); y < int((r.Y+r.H)*galleryScale); y++ {
		inked := false
		for x := x0; x < x1 && !inked; x++ {
			inked = differs(g.img, g.img, x, y, gx, y)
		}
		switch {
		case inked:
			if first < 0 {
				first = y
			}
			last, empty = y, 0
		case first >= 0:
			if empty++; empty >= gap {
				return float64(first) / galleryScale, float64(last+1) / galleryScale, true
			}
		}
	}
	if first < 0 {
		return 0, 0, false
	}
	return float64(first) / galleryScale, float64(last+1) / galleryScale, true
}

// gridCell is a grid's sample or caption: its specimen, row and column.
type gridCell struct {
	spec     string
	row, col int
}

// cells parses the gallery's sample and caption IDs with prefix.
func (g gallery) cells(prefix string) map[gridCell]layout.PointRect {
	out := map[gridCell]layout.PointRect{}
	for id, r := range g.rects {
		rest, ok := strings.CutPrefix(id, prefix+":")
		if !ok {
			continue
		}
		i := strings.LastIndex(rest, ":")
		j := strings.LastIndex(rest[:i], ":")
		var c gridCell
		c.spec = rest[:j]
		fmt.Sscanf(rest[j+1:], "%d:%d", &c.row, &c.col)
		out[c] = r
	}
	return out
}

// galleryExempt are specimens whose samples' ink is not meant to start on
// their captions' edge, and why; their boxes still do.
var galleryExempt = map[string]string{
	"All icons": "an icon keeps its drawn margin inside its square, as a symbol font's does; the square is on the edge",
	"Slider":    "its track stands half a knob in, so the knob stays inside its box at either end",
	// Pane furniture: in a pane its text stands at the pane's rows'
	// content, a step in, which its sample keeps.
	"Divider":     "a list's group caption: a step in, over a pane's rows' content",
	"Pane header": "its title stands at the pane's inset, from a pane its sample leaves out",
	"Section":     "a plain section's rows carry a step of their own, as a pane's do (on a card, its box is on the edge)",
}

// galleryIconTol is galleryTol for a block led by an icon (a list row's):
// an icon keeps its drawn margin inside its square.
const galleryIconTol = 2.5

// TestGalleryLayout (FLAT_GALLERY_PAGES=<dir> writes the pages it
// measured) walks every gallery page, rendered whole in a window
// at every density, dark and light, and checks how its items line up with each other:
// in each specimen grid row the samples share a centre line (their top,
// beside a block), on their controls where an item hangs a label or a
// message off its control, and their captions one line, each caption
// starts where its sample's ink does (a block's too: a list row's icon),
// the gap between two samples stays clear of their fills,
// every specimen card pads its grid the card inset on every side, and a
// page's sections and cards start at one left edge.
func TestGalleryLayout(t *testing.T) {
	looks := map[string]flatte.Appearance{"dark": flatte.AppearanceDark, "light": flatte.AppearanceLight}
	for _, look := range []string{"dark", "light"} {
		for d, name := range densityNames {
			for p := range pageCount {
				t.Run(fmt.Sprintf("%s/%s/%s", look, name, pageNames[p]), func(t *testing.T) {
					g := renderPage(t, p, d, looks[look], 0)
					if dir := os.Getenv("FLAT_GALLERY_PAGES"); dir != "" { // to look at
						writePNG(t, filepath.Join(dir, fmt.Sprintf("%s-%s-%d.png", look, name, p)), g.img)
					}
					for _, msg := range g.check([]float64{12, 16, 20}[d]) { // the card inset: two steps
						t.Error(msg)
					}
				})
			}
		}
	}
}

// The Components page keeps its lines at larger text too, in every
// density: no row, control or strip is too short for it.
func TestGalleryLayoutLargerText(t *testing.T) {
	for _, text := range []float64{15, 18} {
		for d, name := range densityNames {
			t.Run(fmt.Sprintf("%s/%g", name, text), func(t *testing.T) {
				g := renderPage(t, pageComponents, d, flatte.AppearanceLight, text)
				for _, msg := range g.check([]float64{12, 16, 20}[d]) {
					t.Error(msg)
				}
			})
		}
	}
}

// check returns what is out of line on the page.
func (g gallery) check(inset float64) []string {
	var bad []string
	samples, captions := g.cells("gallery-sample"), g.cells("gallery-caption")
	spans := g.cells("gallery-span")
	ink := map[gridCell]bool{}
	for c := range samples {
		ink[c] = true
	}
	for c, r := range spans {
		samples[c] = r
	}
	type rowKey struct {
		spec string
		row  int
	}
	rows := map[rowKey][]gridCell{}
	for c := range samples {
		k := rowKey{c.spec, c.row}
		rows[k] = append(rows[k], c)
	}
	// A row with a block in it (a span) lines its samples up by their top.
	blocks := map[rowKey]bool{}
	for c := range spans {
		blocks[rowKey{c.spec, c.row}] = true
	}
	keys := make([]rowKey, 0, len(rows))
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].spec != keys[j].spec {
			return keys[i].spec < keys[j].spec
		}
		return keys[i].row < keys[j].row
	})
	for _, k := range keys {
		cs := rows[k]
		sort.Slice(cs, func(i, j int) bool { return cs[i].col < cs[j].col })
		card := g.rects[cardID(k.spec)]
		first, firstCap := samples[cs[0]], captions[cs[0]]
		ground := card.X + inset/4 // the card's own padding, short of a row's fill bleeding into it
		lead, leadOK := 0.0, false // the centre line of the row's first control
		// Items of one height line up by their boxes; where they differ, one
		// may carry text hung under or over its control inside its box, so
		// they line up by their controls: each one's first band of ink.
		mixed := false
		for _, c := range cs {
			mixed = mixed || math.Abs(samples[c].H-first.H) > 0.5
		}
		for _, c := range cs {
			s, cp := samples[c], captions[c]
			where := fmt.Sprintf("%s row %d item %d", k.spec, k.row, c.col)
			if blocks[k] {
				if dt := s.Y - first.Y; math.Abs(dt) > 0.5 {
					bad = append(bad, fmt.Sprintf("%s: top %.1fpt off its row's", where, dt))
				}
			} else if dc := (s.Y + s.H/2) - (first.Y + first.H/2); math.Abs(dc) > 0.5 {
				bad = append(bad, fmt.Sprintf("%s: centre %.1fpt off its row's", where, dc))
			}
			if mixed && !blocks[k] && ink[c] {
				if lt, lb, ok := g.leadBand(s, ground, inset/2); ok {
					if !leadOK {
						lead, leadOK = (lt+lb)/2, true
					} else if dc := (lt+lb)/2 - lead; math.Abs(dc) > galleryTol {
						bad = append(bad, fmt.Sprintf("%s: control's centre %.1fpt off its row's", where, dc))
					}
				}
			}
			if c.col > 0 { // a clear gap parts it from the one before: no fill reaches across
				prev := samples[cs[c.col-1]]
				y0, y1 := min(prev.Y, s.Y), max(prev.Y+prev.H, s.Y+s.H)
				run, best := 0.0, 0.0
				for x := prev.X + prev.W/2; x < s.X+s.W/2; x += 1.0 / galleryScale {
					if g.inkDown(x, y0, y1, ground) {
						run = 0
					} else {
						run += 1.0 / galleryScale
						best = max(best, run)
					}
				}
				if best < inset/4 { // half a step
					bad = append(bad, fmt.Sprintf("%s: %.1fpt clear between it and the one before", where, best))
				}
			}
			if dy := cp.Y - firstCap.Y; math.Abs(dy) > 0.5 {
				bad = append(bad, fmt.Sprintf("%s: caption %.1fpt off its row's", where, dy))
			}
			if _, ok := galleryExempt[k.spec]; ok {
				continue
			}
			left, capInk := g.inkLeft(s, ground), g.inkLeft(cp, ground)
			if math.IsNaN(left) || math.IsNaN(capInk) {
				bad = append(bad, fmt.Sprintf("%s: no ink found (sample %v, caption %v)", where, left, capInk))
				continue
			}
			tol := galleryTol
			if !ink[c] {
				tol = galleryIconTol
			}
			if dx := left - capInk; math.Abs(dx) > tol {
				bad = append(bad, fmt.Sprintf("%s: ink starts %+.1fpt from its caption's", where, dx))
			}
		}
	}
	// Blocks that are only a line each (rules, tracks) line up by their
	// lines, not by their boxes' tops.
	for _, k := range keys {
		if !blocks[k] {
			continue
		}
		cs, card := rows[k], g.rects[cardID(k.spec)]
		var mids []float64
		for _, c := range cs {
			t, b, ok := g.leadBand(samples[c], card.X+inset/4, inset/2)
			if !ok || b-t > inset/2 || g.inkDown2(samples[c], b+inset/2, card.X+inset/4) {
				mids = nil
				break
			}
			mids = append(mids, (t+b)/2)
		}
		for i := 1; i < len(mids); i++ {
			if d := mids[i] - mids[0]; math.Abs(d) > galleryTol {
				bad = append(bad, fmt.Sprintf("%s row %d: its lines %.1fpt apart", k.spec, k.row, d))
			}
		}
	}
	// Each card pads its grid the card inset on every side.
	type box struct{ l, t, r, b float64 }
	grids := map[string]*box{}
	for _, m := range []map[gridCell]layout.PointRect{samples, captions} {
		for c, r := range m {
			b := grids[c.spec]
			if b == nil {
				b = &box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
				grids[c.spec] = b
			}
			b.l, b.t = min(b.l, r.X), min(b.t, r.Y)
			b.r, b.b = max(b.r, r.X+r.W), max(b.b, r.Y+r.H)
		}
	}
	for id, r := range g.rects { // labels over and messages under the controls
		rest, ok := strings.CutPrefix(id, "gallery-above:")
		if !ok {
			rest, ok = strings.CutPrefix(id, "gallery-below:")
		}
		if !ok || r.H == 0 {
			continue
		}
		if b := grids[rest[:strings.LastIndex(rest, ":")]]; b != nil {
			b.t, b.b = min(b.t, r.Y), max(b.b, r.Y+r.H)
		}
	}
	specs := make([]string, 0, len(grids))
	for s := range grids {
		specs = append(specs, s)
	}
	sort.Strings(specs)
	for _, spec := range specs {
		b, card := grids[spec], g.rects[cardID(spec)]
		for side, got := range map[string]float64{"left": b.l - card.X, "top": b.t - card.Y, "bottom": card.Y + card.H - b.b} {
			if math.Abs(got-inset) > 0.5 {
				bad = append(bad, fmt.Sprintf("%s card: %s padding %.1fpt, want the card inset %.0f", spec, side, got, inset))
			}
		}
		if over := b.r - (card.X + card.W - inset); over > 0.5 {
			bad = append(bad, fmt.Sprintf("%s card: its grid runs %.1fpt into the right padding", spec, over))
		}
	}
	// A page's sections and cards start at one edge.
	edge := math.NaN()
	var ids []string
	for id := range g.rects {
		if strings.HasPrefix(id, "sec:") || strings.HasPrefix(id, "gallery-card:") {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		x := g.rects[id].X
		if math.IsNaN(edge) {
			edge = x
		} else if math.Abs(x-edge) > 0.5 {
			bad = append(bad, fmt.Sprintf("%s starts at %.1f, the page's edge is %.1f", id, x, edge))
		}
	}
	return bad
}
