package window

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/sessionaccess"
)

// The scroll benchmark drives an editor-shaped app through the window's
// real frame path: trackpad deltas gathered by the host, the app's View
// and layout (render), then the painter into a Retina bitmap (draw), as
// drawRect: does. It splits each frame's time between the two and counts
// the CoreText lines made.

// benchEditor is a code editor's state: highlighted source scrolled to a
// fractional line top.
type benchEditor struct {
	lines []string
	top   float64
}

// benchSource is a few thousand lines of Go, highlighted as an editor
// would: keywords, strings, comments and numbers in their own colors.
func benchSource(tb testing.TB) []string {
	var src []string
	for _, name := range []string{"host.go", "draw_darwin.go", "view_darwin.go", "run_darwin.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			tb.Fatal(err)
		}
		src = append(src, strings.Split(string(b), "\n")...)
	}
	for i, l := range src {
		src[i] = fmt.Sprintf("\x1b[38;2;110;118;129m%5d \x1b[0m", i+1) + highlightGo(strings.ReplaceAll(l, "\t", "    "))
	}
	return src
}

var goKeywords = map[string]bool{
	"func": true, "return": true, "if": true, "else": true, "for": true, "range": true, "var": true,
	"const": true, "type": true, "struct": true, "package": true, "import": true, "switch": true,
	"case": true, "defer": true, "go": true, "nil": true, "true": true, "false": true, "map": true,
}

// highlightGo colors a line of Go with SGR escapes, token by token.
func highlightGo(l string) string {
	const (
		kw, str, com, num, plain = "\x1b[38;2;198;120;221m", "\x1b[38;2;152;195;121m", "\x1b[38;2;92;99;112;3m", "\x1b[38;2;209;154;102m", "\x1b[0m"
	)
	var b strings.Builder
	for i := 0; i < len(l); {
		c := l[i]
		switch {
		case strings.HasPrefix(l[i:], "//"):
			b.WriteString(com + l[i:] + plain)
			return b.String()
		case c == '"':
			j := strings.IndexByte(l[i+1:], '"')
			if j < 0 {
				j = len(l) - i - 2
			}
			b.WriteString(str + l[i:i+j+2] + plain)
			i += j + 2
		case c >= '0' && c <= '9':
			j := i
			for j < len(l) && l[j] >= '0' && l[j] <= '9' {
				j++
			}
			b.WriteString(num + l[i:j] + plain)
			i = j
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			j := i
			for j < len(l) && (l[j] == '_' || l[j] >= 'a' && l[j] <= 'z' || l[j] >= 'A' && l[j] <= 'Z' || l[j] >= '0' && l[j] <= '9') {
				j++
			}
			if goKeywords[l[i:j]] {
				b.WriteString(kw + l[i:j] + plain)
			} else {
				b.WriteString(l[i:j])
			}
			i = j
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// benchEditorApp is the editor with a file tree beside it, tabs above and
// a status line below: the panes an IDE keeps open while scrolling.
func benchEditorApp(lines []string) flatte.App[benchEditor] {
	return flatte.App[benchEditor]{
		State: &benchEditor{lines: lines},
		Handle: func(s *benchEditor, ev flatte.Event, _ flatte.Effects[benchEditor]) {
			if m, ok := ev.(flatte.MouseEvent); ok && m.Target == "editor" {
				s.top = min(max(s.top+m.ScrollLines(), 0), float64(len(s.lines)-1))
			}
		},
		View: func(s *benchEditor, rc flatte.RenderContext) flatte.Frame {
			tree := make([]layout.Node, 60)
			for i := range tree {
				tree[i] = layout.Label{NodeBase: layout.NodeBase{ID: fmt.Sprintf("tree%d", i), H: layout.Fixed(1)}, Text: fmt.Sprintf("%s file_%02d.go", strings.Repeat("  ", i%4), i)}
			}
			tabs := make([]layout.Node, 6)
			for i := range tabs {
				tabs[i] = layout.Label{NodeBase: layout.NodeBase{ID: fmt.Sprintf("tab%d", i), W: layout.Fixed(16)}, Text: fmt.Sprintf("tab_%d.go", i)}
			}
			top := int(s.top)
			end := min(top+rc.Height+1, len(s.lines))
			return flatte.Frame{Title: "bench", Root: layout.Row{Children: []layout.Node{
				layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(32), Bordered: true, Box: layout.Box{Round: true, Fill: layout.FillSurface}}, Children: tree},
				layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), Bordered: true, Box: layout.Box{Round: true, Fill: layout.FillField}}, Children: []layout.Node{
					layout.Row{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Children: tabs},
					layout.Text{NodeBase: layout.NodeBase{ID: "editor", W: layout.Grow(1), H: layout.Grow(1)}, String: strings.Join(s.lines[top:end], "\n"), OffsetY: s.top - float64(top)},
					layout.Label{NodeBase: layout.NodeBase{H: layout.Fixed(1)}, Text: fmt.Sprintf("Ln %d  Go  UTF-8", top+1)},
				}},
			}}}
		},
	}
}

// frameSample is one frame's cost: View and layout, painting, and the
// CoreText lines made.
type frameSample struct {
	render, draw time.Duration
	lines        int64
	repainted    float64 // the share of the window painted
}

// scrollBench is the editor app in a window host of opts, drawing into a
// bitmap at scale.
type scrollBench struct {
	r    *snapshotRenderer
	x, y float64 // where the pointer scrolls, over the editor
	acc  wheelAccumulator
	ctx  uintptr
	pw   int // the bitmap's width and height in pixels
	ph   int
	// partial repaints only the damage since last, as the view does;
	// otherwise every frame is painted whole.
	partial    bool
	last       *drawnFrame
	lastDamage []layout.PointRect
}

func newScrollBench(tb testing.TB, scale float64) *scrollBench {
	tb.Helper()
	if err := loadFrameworks(); err != nil {
		tb.Fatal(err)
	}
	dark := Dark()
	r, err := newSnapshotRenderer(benchEditorApp(benchSource(tb)), Options{Width: 180, Height: 56, Theme: &dark}, scale)
	if err != nil {
		tb.Fatal(err)
	}
	tb.Cleanup(r.close)
	sessionaccess.SetPreciseScrolling(r.host.session, true)
	scene := r.render()
	e, ok := scene.Rects["editor"]
	if !ok {
		tb.Fatal("no editor in the scene")
	}
	pw, ph := int(math.Ceil(r.width*scale)), int(math.Ceil(r.height*scale))
	b := &scrollBench{r: r, x: e.X + e.W/2, y: e.Y + e.H/2, pw: pw, ph: ph, partial: true}
	b.ctx = newFlippedBitmap(tb, pw, ph, scale)
	return b
}

// frame scrolls by deltas (points, as a trackpad reports them, gathered as
// the window gathers them between frames), then renders and draws.
func (b *scrollBench) frame(deltas ...float64) frameSample {
	s := b.r.host.surface
	for _, d := range deltas {
		s.scrollPoints(b.x, b.y, d, &b.acc, 0)
	}
	before := linesShaped.Load()
	t0 := time.Now()
	scene := s.render()
	pres := s.presentation()
	scene = s.withTip(scene, pres)
	t1 := time.Now()
	st := b.r.state
	// The whole bitmap, the partial pixel its point size rounds up to too,
	// as a view's bounds are.
	w, h := float64(b.pw)/b.r.scale, float64(b.ph)/b.r.scale
	dirty, full := frameDamage(b.last, scene, pres, w, h, b.r.scale, "")
	if !b.partial {
		dirty, full = nil, true
	}
	b.lastDamage = dirty
	p := &painter{ctx: b.ctx, m: st.m, th: st.th, scale: b.r.scale, presentation: pres}
	share := 1.0
	if !full {
		share = 0
		for _, r := range dirty {
			share += r.W * r.H / (w * h)
		}
	}
	carets := paintFrame(p, scene, w, h, dirty, full, false)
	b.last = &drawnFrame{scene: scene, pres: pres, width: w, height: h, carets: carets, animated: p.animated}
	return frameSample{render: t1.Sub(t0), draw: time.Since(t1), lines: linesShaped.Load() - before, repainted: share}
}

// newFlippedBitmap is a bitmap of pw×ph pixels to draw in as in a view: in
// points from its top left.
func newFlippedBitmap(tb testing.TB, pw, ph int, scale float64) uintptr {
	tb.Helper()
	cs := cgColorSpaceCreateDeviceRGB()
	defer cgColorSpaceRelease(cs)
	ctx := cgBitmapContextCreate(0, uintptr(pw), uintptr(ph), 8, 0, cs, cgImageAlphaPremultipliedLast|cgBitmapByteOrder32Big)
	tb.Cleanup(func() { cgContextRelease(ctx) })
	cgContextTranslateCTM(ctx, 0, float64(ph))
	cgContextScaleCTM(ctx, scale, -scale)
	return ctx
}

// paintFrame has p paint scene as drawRect: does, whole (full) or clipped to
// dirty as AppKit clips it to the rects invalidated, with the carets when they
// are on, and returns the carets' places.
func paintFrame(p *painter, scene layout.Scene, w, h float64, dirty []layout.PointRect, full, caretOn bool) []CGRect {
	if !full {
		if len(dirty) == 0 {
			return nil
		}
		p.dirty = dirty
	}
	withPool(func() {
		cgContextSaveGState(p.ctx)
		defer cgContextRestoreGState(p.ctx)
		if !full {
			rects := make([]CGRect, len(dirty))
			for i, r := range dirty {
				rects[i] = rectOf(r)
			}
			cgContextClipToRects(p.ctx, &rects[0], uintptr(len(rects)))
		}
		p.draw(scene, w, h)
		if caretOn {
			p.paintCaret()
		}
	})
	carets := slices.Clone(p.extra)
	if p.caretOK {
		carets = append(carets, p.caret)
	}
	return carets
}

// pixels is a copy of the bitmap drawn so far.
func (b *scrollBench) pixels() []byte {
	data, stride := cgBitmapContextGetData(b.ctx), int(cgBitmapContextGetBytesPer(b.ctx))
	return slices.Clone(unsafe.Slice((*byte)(data), stride*b.ph))
}

// frameStats summarizes samples: medians, 95th percentiles and the frames
// over a 120 Hz and a 60 Hz budget.
type frameStats struct {
	renderP50, renderP95, drawP50, drawP95, totalP50, totalP95, totalMax time.Duration
	linesP50                                                             int64
	miss120, miss60, frames                                              int
	repainted                                                            float64 // the median share of the window painted
}

func statsOf(samples []frameSample) frameStats {
	pick := func(f func(frameSample) time.Duration) (p50, p95, top time.Duration) {
		v := make([]time.Duration, len(samples))
		for i, s := range samples {
			v[i] = f(s)
		}
		slices.Sort(v)
		return v[len(v)/2], v[len(v)*95/100], v[len(v)-1]
	}
	var st frameStats
	st.frames = len(samples)
	st.renderP50, st.renderP95, _ = pick(func(s frameSample) time.Duration { return s.render })
	st.drawP50, st.drawP95, _ = pick(func(s frameSample) time.Duration { return s.draw })
	st.totalP50, st.totalP95, st.totalMax = pick(func(s frameSample) time.Duration { return s.render + s.draw })
	ls := make([]int64, len(samples))
	for i, s := range samples {
		ls[i] = s.lines
		if t := s.render + s.draw; t > time.Second/120 {
			st.miss120++
			if t > time.Second/60 {
				st.miss60++
			}
		}
	}
	slices.Sort(ls)
	st.linesP50 = ls[len(ls)/2]
	rs := make([]float64, len(samples))
	for i, s := range samples {
		rs[i] = s.repainted
	}
	slices.Sort(rs)
	st.repainted = rs[len(rs)/2]
	return st
}

func (st frameStats) String() string {
	ms := func(d time.Duration) string { return fmt.Sprintf("%.2f", float64(d)/float64(time.Millisecond)) }
	return fmt.Sprintf("render p50/p95 %s/%s ms | draw p50/p95 %s/%s ms | frame p50/p95/max %s/%s/%s ms | over 8.3 ms %d/%d, over 16.7 ms %d/%d | CTLines/frame %d | repainted %.0f%%",
		ms(st.renderP50), ms(st.renderP95), ms(st.drawP50), ms(st.drawP95), ms(st.totalP50), ms(st.totalP95), ms(st.totalMax),
		st.miss120, st.frames, st.miss60, st.frames, st.linesP50, st.repainted*100)
}

// scrollRun is a trackpad flick: frames frames of two 7-point deltas each
// (about 1700 points a second at 120 Hz), after a warm-up.
func scrollRun(b *scrollBench, frames int) []frameSample {
	for range 30 {
		b.frame(-7, -7)
	}
	samples := make([]frameSample, frames)
	for i := range samples {
		samples[i] = b.frame(-7, -7)
	}
	return samples
}

// TestScrollFrameStats prints the scroll benchmark's frame table at
// Retina scale. Set FLATTE_SCROLL_STATS=1 to run it.
func TestScrollFrameStats(t *testing.T) {
	if os.Getenv("FLATTE_SCROLL_STATS") == "" {
		t.Skip("set FLATTE_SCROLL_STATS=1 to measure scrolling")
	}
	full := newScrollBench(t, 2)
	full.partial = false
	t.Log("whole frames:   ", statsOf(scrollRun(full, 300)))
	t.Log("partial repaint:", statsOf(scrollRun(newScrollBench(t, 2), 300)))
}

// Repainting only the damage leaves the same pixels as painting every
// frame whole.
func TestPartialRepaintMatchesWholeFrames(t *testing.T) {
	whole, partial := newScrollBench(t, 2), newScrollBench(t, 2)
	whole.partial = false
	for i := range 40 {
		d := -7.0
		if i%10 > 6 {
			d = 11 // back up now and then
		}
		whole.frame(d)
		partial.frame(d)
		if i%5 != 4 {
			continue
		}
		a, b := whole.pixels(), partial.pixels()
		if !slices.Equal(a, b) {
			diff, stride := 0, len(a)/whole.ph
			x0, y0, x1, y1 := stride, whole.ph, 0, 0
			for j := range a {
				if a[j] != b[j] {
					diff++
					x, y := j%stride/4, j/stride
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
			t.Fatalf("frame %d: %d bytes differ from a whole repaint, pixels (%d,%d)-(%d,%d); damage %v", i, diff, x0, y0, x1, y1, partial.lastDamage)
		}
	}
	if partial.last == nil {
		t.Fatal("nothing drawn")
	}
}

// BenchmarkScrollFrame is one scrolled frame of the editor at Retina
// scale: render, draw, and CoreText lines made per frame.
func BenchmarkScrollFrame(b *testing.B) {
	sb := newScrollBench(b, 2)
	for range 30 {
		sb.frame(-7, -7)
	}
	var render, draw time.Duration
	var lines int64
	b.ReportAllocs()
	for b.Loop() {
		s := sb.frame(-7, -7)
		render += s.render
		draw += s.draw
		lines += s.lines
	}
	n := float64(b.N)
	b.ReportMetric(float64(render.Microseconds())/n, "render-µs/frame")
	b.ReportMetric(float64(draw.Microseconds())/n, "draw-µs/frame")
	b.ReportMetric(float64(lines)/n, "ctlines/frame")
}
