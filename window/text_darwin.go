package window

import (
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte/flatui/layout"
)

type fontKey struct {
	role               layout.TextRole
	bold, italic, mono bool
	// size overrides the role's point size when positive, leading the
	// theme's line spacing, and family the theme's font family.
	size, leading float64
	family        string
	// kern is extra space after each character in points (a caption's
	// tracking), applied when a line is shaped.
	kern float64
}

type font struct {
	ref                               uintptr
	ascent, descent, leading, spacing float64
	kern                              float64 // tracking in points (fontKey.kern)
}

func (f font) lineHeight() float64 { return f.ascent + f.descent + f.leading }

// pitch is the height of one line of f's text, on whole points.
func (f font) pitch() float64 { return math.Round(f.lineHeight() * f.spacing) }

// width is the advance width of s set in f, shaped once per font and text:
// a layout pass measures each label several times, and a live resize lays
// the same labels out frame after frame.
func (f font) width(s string) float64 {
	k := widthKey{font: f.ref, kern: f.kern, text: s}
	if w, ok := widths.get(k); ok {
		return w
	}
	l := shape(s, f)
	defer l.release()
	widths.put(k, l.width)
	return l.width
}

type widthKey struct {
	font uintptr
	// kern is the font's tracking: CoreText may hand out one font object
	// for the same face and size, so the ref alone does not tell a
	// tracked caption from the same text untracked.
	kern float64
	text string
	// wrap is the width the text is wrapped at, for its wrapped size.
	wrap float64
}

// wrapped is the size of s in f wrapped by words at maxWidth, remembered
// whole: wrapping measures every line as it grows, word by word, and a page
// of such text would push everything else out of widths.
func (f font) wrapped(s string, maxWidth float64) wrappedSize {
	if maxWidth <= 0 && !strings.Contains(s, "\n") {
		return wrappedSize{width: f.width(s), lines: 1}
	}
	k := widthKey{font: f.ref, kern: f.kern, text: s, wrap: maxWidth}
	if w, ok := wraps.get(k); ok {
		return w
	}
	lines := wrapWords(s, maxWidth, f.width)
	w := wrappedSize{lines: len(lines)}
	for _, l := range lines {
		w.width = max(w.width, f.width(l))
	}
	wraps.put(k, w)
	return w
}

type wrappedSize struct {
	width float64
	lines int
}

var wraps = &twoGen[wrappedSize]{limit: 2048}

// widthCache is a bounded cache in two generations: when the current one
// fills it becomes the previous, so text still in use survives the turn.
type widthCache = twoGen[float64]

var widths = &widthCache{limit: 4096}

// twoGen is a bounded cache of shaped text's measures in two generations.
// drop, when set, is called once for each value leaving the cache: one in
// the previous generation as the current fills, or one replaced.
type twoGen[V any] struct {
	mu        sync.Mutex
	cur, prev map[widthKey]V
	limit     int
	drop      func(V)
}

func (c *twoGen[V]) get(k widthKey) (V, bool) {
	return c.hold(k, nil)
}

// hold is get, calling keep with the value, when there is one, before
// another goroutine can drop it.
func (c *twoGen[V]) hold(k widthKey, keep func(V)) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	w, ok := c.cur[k]
	if !ok {
		if w, ok = c.prev[k]; ok {
			delete(c.prev, k) // carried into the current generation
			c.store(k, w)
		}
	}
	if ok && keep != nil {
		keep(w)
	}
	return w, ok
}

func (c *twoGen[V]) put(k widthKey, w V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, gen := range []map[widthKey]V{c.cur, c.prev} {
		if old, ok := gen[k]; ok {
			delete(gen, k)
			if c.drop != nil {
				c.drop(old)
			}
		}
	}
	c.store(k, w)
}

func (c *twoGen[V]) store(k widthKey, w V) {
	if c.cur == nil || len(c.cur) >= c.limit {
		if c.drop != nil {
			for _, old := range c.prev {
				c.drop(old)
			}
		}
		c.prev, c.cur = c.cur, make(map[widthKey]V, c.limit)
	}
	c.cur[k] = w
}

// fontID is a font as a theme asks for it.
type fontID struct {
	fontKey
	family        string
	size, spacing float64
}

var (
	fontsMu sync.Mutex
	fonts   = map[fontID]font{}
)

// fontFor is darkTheme's font for a role and emphasis.
func fontFor(k fontKey) font { return darkTheme.font(k) }

// font returns the CoreText font for a role and emphasis in th's type;
// fonts are created once and live for the process.
func (th theme) font(k fontKey) font {
	id := fontID{fontKey: k, family: th.family, size: th.body, spacing: th.spacing}
	if k.mono { // one font whatever the role (code text, a cell grid)
		id.family, id.size, id.role = th.mono, th.monoSize, layout.TextBody
	} else if k.role == layout.TextTitle {
		id.size = th.titleSize
	}
	if k.family != "" {
		id.family = k.family
	}
	id.fontKey.family = ""
	// The size lives in id.size alone, so a bad one (NaN, ≤ 0, +Inf) never
	// reaches the cache key.
	if k.size > 0 && !math.IsInf(k.size, 1) {
		id.size = math.Round(min(k.size, maxFontSize)*4) / 4
	}
	id.fontKey.size = 0
	if k.leading > 0 && !math.IsInf(k.leading, 1) {
		id.spacing = min(max(k.leading, minLeading), maxLeading)
	}
	id.leading = 0
	fontsMu.Lock()
	defer fontsMu.Unlock()
	if f, ok := fonts[id]; ok {
		return f
	}
	var ref uintptr
	bold := k.bold // the bold trait, unless the weight already is bold
	switch {
	case id.family != "":
		// A named family; titles are its bold face.
		bold = bold || (!k.mono && k.role == layout.TextTitle)
		withPool(func() { ref = ctFontCreateWithName(uintptr(nsString(id.family)), id.size, nil) })
	case k.mono:
		ref = ctFontCreateUIFontForLanguage(ctFontUserFixedPitch, id.size, 0)
	case k.role == layout.TextTitle:
		// System titles are semibold, bold ones bold. Neither weight is a
		// CTFontUIFontType (and the bold trait does not apply over
		// semibold), so they come from NSFont, which is toll-free bridged.
		weight := nsFontWeightSemibold
		if k.bold {
			weight, bold = nsFontWeightBold, false
		}
		withPool(func() {
			f := objc.Send[objc.ID](class("NSFont"), sel("systemFontOfSize:weight:"), id.size, weight)
			ref = uintptr(f.Send(sel("retain")))
		})
	default:
		ref = ctFontCreateUIFontForLanguage(ctFontSystem, id.size, 0)
	}
	var traits uint32
	if bold {
		traits |= ctTraitBold
	}
	if k.italic {
		traits |= ctTraitItalic
	}
	if traits != 0 {
		if styled := ctFontCreateCopyWithSymbolicTr(ref, 0, nil, traits, traits); styled != 0 {
			cfRelease(ref)
			ref = styled
		}
	}
	f := font{ref: ref, ascent: ctFontGetAscent(ref), descent: ctFontGetDescent(ref), leading: ctFontGetLeading(ref), spacing: id.spacing, kern: k.kern}
	fonts[id] = f
	return f
}

func (th theme) styleFont(s layout.TextStyle) font {
	look := s.Look(th.pal, th.ts)
	s, kern := look.Style, look.Tracking // tracking in ems of the size
	if kern != 0 {
		size := s.Size
		if size <= 0 {
			size = th.body
		}
		kern = math.Round(kern*size*100) / 100
	}
	return th.font(fontKey{role: s.Role, bold: s.Bold, italic: s.Italic, mono: s.Role == layout.TextCode, size: s.Size, leading: s.Leading, family: s.Font, kern: kern})
}

// textLine is a shaped CoreText line. Call release.
type textLine struct {
	ref   uintptr
	width float64
}

// linesShaped counts the CoreText lines made, for tests and the frame
// benchmarks; cachedLines is how many shapedLines holds.
var linesShaped, cachedLines atomic.Int64

// shapedLines keeps shaped lines across frames, by font and text: a frame
// draws mostly the text the last one drew. Fonts live for the process, so
// a font's ref names it; color comes from the context at draw time, so it
// is not part of the key. Each cached line holds one reference of the
// cache's own, released as the line leaves.
var shapedLines = newLineCache(2048)

func newLineCache(limit int) *twoGen[textLine] {
	return &twoGen[textLine]{limit: limit, drop: func(l textLine) {
		cachedLines.Add(-1)
		cfRelease(l.ref)
	}}
}

// shape lays out text in f; color comes from the context fill at draw time.
// The line comes from shapedLines when it has it.
func shape(text string, f font) textLine {
	retain := func(l textLine) { cfRetain(l.ref) }
	if l, ok := shapedLines.hold(widthKey{font: f.ref, kern: f.kern, text: text}, retain); ok {
		return l
	}
	linesShaped.Add(1)
	var l textLine
	withPool(func() {
		attrs := class("NSMutableDictionary").Send(sel("dictionary"))
		attrs.Send(sel("setObject:forKey:"), objc.ID(f.ref), kCTFontAttributeName)
		attrs.Send(sel("setObject:forKey:"), class("NSNumber").Send(sel("numberWithBool:"), true), kCTForegroundFromCtx)
		if f.kern != 0 {
			attrs.Send(sel("setObject:forKey:"), class("NSNumber").Send(sel("numberWithDouble:"), f.kern), kCTKernAttributeName)
		}
		attr := alloc("NSAttributedString").Send(sel("initWithString:attributes:"), nsString(text), attrs)
		l.ref = ctLineCreateWithAttributedString(attr)
		attr.Send(sel("release"))
	})
	l.width = ctLineGetTypographicBounds(l.ref, nil, nil, nil)
	retain(l) // the caller's; the creation's is the cache's
	cachedLines.Add(1)
	shapedLines.put(widthKey{font: f.ref, kern: f.kern, text: text}, l)
	return l
}

func (l textLine) release() { cfRelease(l.ref) }

// offset is the x offset of the byte index i of text in l.
func (l textLine) offset(text string, i int) float64 {
	i = min(max(i, 0), len(text))
	return ctLineGetOffsetForStringIndex(l.ref, utf16Len(text[:i]), nil)
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// faceFont is a grid face's regular font: code's, or the terminal's
// family at its size.
func (th theme) faceFont(f layout.Face) fontKey {
	k := fontKey{mono: true}
	if f == layout.FaceTerminal {
		k.family, k.size = th.termFamily, th.termSize
	}
	return k
}

// richText is a rich-text Label's runs in th's fonts, as one text.
type richText struct {
	text  string
	runs  []layout.Run
	fonts []font
	// ends[i] is where run i ends in text.
	ends []int
}

func (th theme) richText(runs []layout.Run) richText {
	rt := richText{runs: runs, fonts: make([]font, len(runs)), ends: make([]int, len(runs))}
	var b strings.Builder
	for i, r := range runs {
		b.WriteString(r.Text)
		rt.fonts[i], rt.ends[i] = th.styleFont(r.Style), b.Len()
	}
	rt.text = b.String()
	return rt
}

// pieces calls f for each run's part of text[a:b], in order.
func (rt richText) pieces(a, b int, f func(run, a, b int)) {
	start := 0
	for i, end := range rt.ends {
		if lo, hi := max(a, start), min(b, end); lo < hi {
			f(i, lo, hi)
		}
		start = end
	}
}

// width is the width of text[a:b], each run in its font.
func (rt richText) width(a, b int) float64 {
	w := 0.0
	rt.pieces(a, b, func(i, a, b int) { w += rt.fonts[i].width(rt.text[a:b]) })
	return w
}

// lines wraps the text at maxWidth (only at "\n" when maxWidth <= 0).
func (rt richText) lines(maxWidth float64) []span {
	return wrapSpans(rt.text, maxWidth, rt.width)
}

// lineMetrics is a line's height and where its baseline goes: the tallest
// font on it sets both, so mixed sizes share a baseline.
type lineMetrics struct{ pitch, ascent, height float64 }

// metrics is sp's line metrics: of the fonts of the runs on it, or — on an
// empty line — of the run it sits in.
func (rt richText) metrics(sp span) lineMetrics {
	var m lineMetrics
	add := func(f font) {
		m.pitch, m.ascent, m.height = max(m.pitch, f.pitch()), max(m.ascent, f.ascent), max(m.height, f.lineHeight())
	}
	rt.pieces(sp.start, sp.end, func(i, _, _ int) { add(rt.fonts[i]) })
	if m.pitch == 0 && len(rt.fonts) > 0 {
		i := 0
		for i < len(rt.ends)-1 && rt.ends[i] < sp.start {
			i++
		}
		add(rt.fonts[i])
	}
	return m
}

// truncatedKeeping is truncated, keeping the last keep bytes of the line
// after the ellipsis where there is room for them: they begin at tail.
func (rt richText) truncatedKeeping(sp span, width float64, keep int) (end, run, tail int) {
	if t := layout.TruncatedTail(rt.text[sp.start:sp.end], keep); t != "" {
		at := sp.end - len(t)
		if w := rt.width(at, sp.end); w+rt.fonts[len(rt.fonts)-1].width("…")*2 <= width {
			end, run = rt.truncated(span{start: sp.start, end: at}, width-w)
			return end, run, at
		}
	}
	end, run = rt.truncated(sp, width)
	return end, run, sp.end
}

// truncated is where sp is cut to fit width with an ellipsis after it, and
// the run whose style the ellipsis takes (the last one kept).
func (rt richText) truncated(sp span, width float64) (end, run int) {
	runAt := func(i int) int {
		for k, e := range rt.ends {
			if i < e {
				return k
			}
		}
		return len(rt.ends) - 1
	}
	// The rune boundaries, searched for the longest prefix that fits:
	// a few measurements, not one per rune.
	cuts := []int{sp.start}
	for i := sp.start; i < sp.end; {
		_, n := utf8.DecodeRuneInString(rt.text[i:sp.end])
		i += n
		cuts = append(cuts, i)
	}
	fits := func(k int) bool {
		last := runAt(max(cuts[k]-1, sp.start))
		return rt.width(sp.start, cuts[k])+rt.fonts[last].width("…") <= width
	}
	k := sort.Search(len(cuts), func(k int) bool { return !fits(k) }) - 1
	k = max(k, 0)
	return cuts[k], runAt(max(cuts[k]-1, sp.start))
}

// laidLine is one laid-out line of a TextOp: its bytes, top, and metrics.
type laidLine struct {
	span
	y float64
	x float64
	lineMetrics
}

// opText is op's text in th's fonts: its runs, or its text as one run.
func (th theme) opText(op layout.TextOp) richText {
	if len(op.Runs) > 0 {
		return th.richText(op.Runs)
	}
	return th.richText([]layout.Run{{Text: op.Text, Style: op.Style}})
}

// layout is rt laid out as op draws it: wrapped at its width when it wraps,
// lines stacked from its top.
func (rt richText) layout(op layout.TextOp) []laidLine {
	wrap := 0.0
	if op.Wrap {
		wrap = op.Rect.W
	}
	spans := rt.lines(wrap)
	lines := make([]laidLine, len(spans))
	y := op.Rect.Y
	for i, sp := range spans {
		x := op.Rect.X + textAlignOffset(op.Align, op.Rect.W, rt.width(sp.start, sp.end))
		lines[i] = laidLine{span: sp, y: y, x: x, lineMetrics: rt.metrics(sp)}
		y += lines[i].pitch
	}
	return lines
}

func (th theme) runRects(runs []layout.Run, width float64, wrap bool, align layout.Align) map[string][]layout.PointRect {
	rt := th.richText(runs)
	maxWidth := 0.0
	if wrap {
		maxWidth = width
	}
	areas := map[string][]layout.PointRect{}
	y := 0.0
	for _, sp := range rt.lines(maxWidth) {
		pitch := rt.metrics(sp).pitch
		xOffset := textAlignOffset(align, width, rt.width(sp.start, sp.end))
		rt.pieces(sp.start, sp.end, func(i, a, b int) {
			id := rt.runs[i].ID
			if id == "" {
				return
			}
			x := xOffset + rt.width(sp.start, a)
			w := rt.width(a, b)
			if w > 0 && pitch > 0 {
				areas[id] = append(areas[id], layout.PointRect{X: x, Y: y, W: w, H: pitch})
			}
		})
		y += pitch
	}
	return areas
}

func textAlignOffset(align layout.Align, width, textWidth float64) float64 {
	if textWidth >= width {
		return 0
	}
	switch align {
	case layout.AlignCenter:
		return (width - textWidth) / 2
	case layout.AlignEnd:
		return width - textWidth
	default:
		return 0
	}
}

// nearest is the byte offset in line sp nearest x points from its start.
func (rt richText) nearest(sp span, x float64) int {
	prev := 0.0
	for i := sp.start; i < sp.end; {
		_, n := utf8.DecodeRuneInString(rt.text[i:sp.end])
		next := rt.width(sp.start, i+n)
		if x < (prev+next)/2 {
			return i
		}
		prev, i = next, i+n
	}
	return sp.end
}
