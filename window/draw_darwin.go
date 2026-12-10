package window

import (
	"image/color"
	"math"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf16"
	"unicode/utf8"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	ds "github.com/lunguini/flatte/theme"
)

// theme is a Theme in drawing terms. Roles and Boxes map onto it; explicit
// colors in a TextStyle or Box override it.
type theme struct {
	// surface is the raised fill of an overlay's box; selection highlights
	// a Selected box; track is a Meter's unfilled bar (its fill defaults to
	// the caret's accent).
	bg, surface, text, subtle, title, border, field, caret, marked, selection, track rgba
	// family and mono are font families ("": the system's); body and
	// titleSize are point sizes; spacing is a line's height over its font's
	// (a CSS line-height: text is centered in the line); radius is a plain
	// border's corner radius (negative: square).
	family, mono                     string
	body, titleSize, spacing, radius float64
	// monoSize is the cell grid's (code's) size.
	monoSize float64
	// termFamily and termSize are the terminal face's font ("": mono's)
	// and termLine its line height (0: the pitch at termSize).
	termFamily         string
	termSize, termLine float64
	controlHeight      float64
	// step is one Pad or Gap and insets the default component insets, in
	// points (Theme.spacing).
	step       float64
	insets     layout.Insets
	sizes      layout.Sizes
	appearance flatte.Appearance
	// ansi is the palette cell grids draw ANSI colors 0–15 in.
	ansi [16]color.Color
	// pal and ts are the design palette and type scale layout's newer
	// roles resolve in (resolveStyle).
	pal *ds.Palette
	ts  ds.TypeScale
	// lk is the control recipe: radii, washes, focus (Theme.look).
	lk look
}

// fill is th's color for a Box.Fill role, and whether the role has one.
func (th theme) fill(f layout.Fill) (rgba, bool) {
	switch f {
	case layout.FillSurface:
		return th.surface, true
	case layout.FillField:
		return th.field, true
	case layout.FillSeparator:
		return rgbaOf(th.pal.Divider), true
	}
	if c, ok := layout.FillColor(th.pal, f); ok {
		return rgbaOf(c), true
	}
	return rgba{}, false
}

func newTheme(t Theme) theme {
	t = t.over(Dark())
	step, insets, sizes := t.spacing()
	return theme{
		bg: rgbaOf(t.Background), surface: rgbaOf(t.Surface),
		text: rgbaOf(t.Text), subtle: rgbaOf(t.Subtle), title: rgbaOf(t.Title),
		border: rgbaOf(t.Border), field: rgbaOf(t.Field),
		caret: rgbaOf(t.Accent), marked: rgbaOf(t.Accent), selection: rgbaOf(t.Selection),
		track:  rgbaOf(t.Track),
		family: t.Font, mono: t.MonoFont,
		body: t.FontSize, titleSize: t.TitleSize, spacing: t.LineSpacing, radius: t.Radius,
		monoSize:   t.monoSize(),
		termFamily: t.TerminalFont, termSize: t.terminalSize(), termLine: t.terminalLine(),
		controlHeight: t.ControlHeight,
		step:          step, insets: insets, sizes: sizes,
		appearance: t.appearance(),
		ansi:       t.ANSI,
		pal:        t.palette(), ts: t.typeScale(),
		lk: t.look(),
	}
}

// darkTheme is the default theme, and the one tests draw with.
var darkTheme = newTheme(Dark())

// Spacing and stroke sizes in points.
const (
	// CGLineCap and CGLineJoin values.
	cgLineCapButt   = 0
	cgLineCapRound  = 1
	cgLineJoinMiter = 0
	cgLineJoinRound = 1
	// NSFontWeightSemibold and NSFontWeightBold.
	nsFontWeightSemibold = 0.3
	nsFontWeightBold     = 0.4
)

// radiusOf is a border kind's corner radius: Normal is slightly rounded,
// Rounded twice as round.
func (th theme) radiusOf(k layout.BorderKind) float64 {
	switch {
	case th.radius < 0:
		return 0
	case k == layout.BorderNormal:
		return th.radius
	}
	return 2 * th.radius
}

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
	k := widthKey{f.ref, f.kern, s}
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
}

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
	kern := 0.0
	if s.Role == layout.TextCaption { // the type scale's tracking, in ems of the caption's size
		kern = th.ts.Caption.Tracking
	}
	s = resolveStyle(s, th.pal, th.ts)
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
	if l, ok := shapedLines.hold(widthKey{f.ref, f.kern, text}, retain); ok {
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
	shapedLines.put(widthKey{f.ref, f.kern, text}, l)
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

// metrics is the layout metric for darkTheme's type.
func metrics() layout.Metrics { return darkTheme.metrics() }

// metrics is the layout metric for th's fonts on this machine: columns are
// the fixed-pitch advance and lines the body font's pitch, both at the
// code size; a step is 8pt. Box borders are strokes, not layout insets.
func (th theme) metrics() layout.Metrics {
	zero := shape("0", th.font(fontKey{mono: true}))
	defer zero.release()
	term := shape("0", th.font(th.faceFont(layout.FaceTerminal)))
	defer term.release()
	termLine := th.termLine
	if termLine <= 0 {
		termLine = th.font(fontKey{size: th.termSize}).pitch()
	}
	return layout.Metrics{
		Faces:          map[layout.Face]layout.CellSize{layout.FaceTerminal: {Column: term.width, Line: termLine}},
		DefaultPadding: true,
		ControlHeight:  th.controlHeight,
		Column:         zero.width,
		Line:           th.font(fontKey{size: th.monoSize}).pitch(),
		Step:           th.step,
		Insets:         th.insets,
		Sizes:          th.sizes,
		Border:         0, // the GUI stroke overlays Rect and takes no layout space
		MeasureText: func(text string, style layout.TextStyle, maxWidth float64) (float64, float64) {
			f := th.styleFont(style)
			lines := wrapWords(text, maxWidth, f.width)
			w := 0.0
			for _, s := range lines {
				w = max(w, f.width(s))
			}
			return w, float64(len(lines)) * f.pitch()
		},
		MeasureRuns: func(runs []layout.Run, maxWidth float64) (float64, float64) {
			rt := th.richText(runs)
			w, h := 0.0, 0.0
			for _, sp := range rt.lines(maxWidth) {
				w = max(w, rt.width(sp.start, sp.end))
				h += rt.metrics(sp).pitch
			}
			return w, h
		},
		RunRects:     th.runRects,
		MeasureProse: th.measureProse,
	}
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

// painter draws a scene into a CoreGraphics context whose user space is
// top-left origin points (a flipped view, or a flipped bitmap).
type painter struct {
	ctx uintptr
	m   layout.Metrics
	th  theme
	// animated reports an animated icon drawn: the view draws again soon.
	animated bool
	// translucent leaves the background unpainted, for the blur behind.
	translucent bool
	// scale is device pixels per point, for snapping the cell grid.
	scale float64
	// marked is the input method's uncommitted text, shown at the focused
	// input's caret.
	marked string
	// caret is where the focused input's caret goes (for the input
	// method's candidate window, and paintCaret); ok reports whether there
	// is one; caretClip is the field it must stay inside.
	caret     CGRect
	caretOK   bool
	caretClip layout.PointRect
	// extra are further carets (layout.CaretOp) and extraClip their clips;
	// they blink with the caret.
	extra     []CGRect
	extraClip []layout.PointRect
	// cellCaret shapes and colors the carets of cell grids (a Text's,
	// Frame.CursorStyle; nil: bars); caretAlpha is the primary caret's
	// opacity and extraAlpha the further carets' (a block's is partial, so
	// its character shows).
	cellCaret              *flatte.CursorStyle
	caretAlpha, extraAlpha float64
	caretCell              bool // the primary caret is a cell grid's
	// clip is the clip of the op being drawn.
	clip layout.PointRect
	// presentation is what the host draws itself: hovered and pressed
	// controls, selected label text.
	presentation
	// layer is the rect of the overlay layer just started: its box, the
	// next op, is a raised surface.
	layer   layout.PointRect
	inLayer bool
	// dirty is the part of the frame being repainted (nil: all of it); ops
	// outside it are not drawn.
	dirty []layout.PointRect
}

// visible reports whether r reaches the part of the frame being repainted.
func (p *painter) visible(r layout.PointRect) bool {
	if p.dirty == nil {
		return true
	}
	for _, d := range p.dirty {
		if in := intersect(d, r); in.W > 0 && in.H > 0 {
			return true
		}
	}
	return false
}

func (p *painter) fill(c rgba)   { cgContextSetRGBFillColor(p.ctx, c.R, c.G, c.B, c.A) }
func (p *painter) stroke(c rgba) { cgContextSetRGBStrokeColor(p.ctx, c.R, c.G, c.B, c.A) }

func rectOf(r layout.PointRect) CGRect { return cgRect(r.X, r.Y, r.W, r.H) }

// clipped runs f with drawing clipped to r.
func (p *painter) clipped(r layout.PointRect, f func()) {
	cgContextSaveGState(p.ctx)
	cgContextClipToRect(p.ctx, rectOf(r))
	f()
	cgContextRestoreGState(p.ctx)
}

func (p *painter) draw(s layout.Scene, width, height float64) {
	p.clip = layout.PointRect{W: width, H: height}
	background := []layout.PointRect{p.clip}
	if p.dirty != nil {
		background = p.dirty
	}
	for _, r := range background {
		if p.translucent {
			if p.dirty != nil { // what was drawn there, over the blur
				cgContextClearRect(p.ctx, rectOf(r))
			}
			continue
		}
		p.fill(p.th.bg)
		cgContextFillRect(p.ctx, rectOf(r))
	}
	// The space is flipped; flip glyphs back.
	cgContextSetTextMatrix(p.ctx, CGAffineTransform{A: 1, D: -1})
	beginImages()
	defer endImages()
	for i, op := range s.Ops {
		_, layer := op.(layout.LayerOp)
		_, box := op.(layout.BoxOp)
		if !layer && !box {
			p.inLayer = false
		}
		if !p.visible(opBounds(op)) {
			switch op := op.(type) {
			case layout.LayerOp, layout.InputOp, layout.CaretOp: // layer state and carets are wanted
			case layout.CellsOp:
				p.cellsCaret(op)
				continue
			default:
				continue
			}
		}
		switch op := op.(type) {
		case layout.LayerOp:
			// A decorated overlay paints its own raised surface. Clearing its
			// bounding rectangle first would erase the page outside rounded
			// corners (and outside a clipped surface). Plain overlays still
			// need the legacy rectangular clear behind their content; a
			// see-through one lets the page show under its content.
			raisedBox := false
			if i+1 < len(s.Ops) {
				if next, ok := s.Ops[i+1].(layout.BoxOp); ok {
					raisedBox = next.Rect == op.Rect
				}
			}
			if !raisedBox && !op.SeeThrough {
				p.fill(p.th.bg)
				cgContextFillRect(p.ctx, rectOf(op.Rect))
			}
			p.layer, p.inLayer = op.Rect, true
		case layout.BoxOp:
			p.clipped(op.Clip, func() { p.box(op) })
		case layout.TextOp:
			from, to := p.sel.in(i, op)
			p.clipped(intersect(op.Rect, op.Clip), func() { p.text(op, from, to) })
		case layout.InputOp:
			p.clip = intersect(op.Rect, op.Clip)
			p.input(op)
		case layout.IconOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.icon(op) })
		case layout.ImageOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.image(op) })
		case layout.MeterOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.meter(op) })
		case layout.ControlOp:
			// Not clipped to its rect: a focus ring draws just outside it.
			p.clip = op.Clip
			p.clipped(op.Clip, func() { p.control(op) })
		case layout.ScrollBarOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.scrollBar(op) })
		case layout.CellsOp:
			p.clipped(intersect(op.Rect, op.Clip), func() { p.cells(op) })
		case layout.CaretOp:
			r, a := p.cellCaretRect(op.Cell.X, op.Cell.Y, op.Cell.W, op.Cell.H, p.th.font(fontKey{mono: true}))
			p.extra, p.extraAlpha = append(p.extra, r), a
			p.extraClip = append(p.extraClip, op.Clip)
		}
	}
}

func (p *painter) roundedPath(r CGRect, rad float64, f func()) {
	path := cgPathCreateWithRoundedRect(r, rad, rad, nil)
	cgContextAddPath(p.ctx, path)
	f()
	cgPathRelease(path)
}

// boxPath is roundedPath for a Round box: with Box.Flat, the corners along
// that side stay square (the path runs past the side, clipped at it).
func (p *painter) boxPath(box layout.Box, r CGRect, rad float64, f func()) {
	ext, ok := flatExtend(layout.PointRect{X: r.Origin.X, Y: r.Origin.Y, W: r.Size.Width, H: r.Size.Height}, box.Flat, rad)
	if !ok {
		p.roundedPath(r, rad, f)
		return
	}
	cgContextSaveGState(p.ctx)
	cgContextClipToRect(p.ctx, r)
	p.roundedPath(rectOf(ext), rad, f)
	cgContextRestoreGState(p.ctx)
}

// boxRadius is the corner radius a Round box's fill takes: up to a pill's
// for a plain box, but in proportion to its size for a picture (an Image,
// or a box with a Backdrop) — a pill-like radius makes a small thumbnail
// look like a squircle.
func boxRadius(r CGRect, picture bool) float64 {
	if picture {
		return min(min(r.Size.Width, r.Size.Height)*pictureRound, 10)
	}
	return min(r.Size.Height/2, r.Size.Width/2, 10)
}

func selectionRadius(r CGRect, th theme) float64 {
	return min(th.radiusOf(layout.BorderNormal), r.Size.Width/2, r.Size.Height/2)
}

func boxFillRadius(box layout.Box, r CGRect, th theme) float64 {
	if box.Pill { // a round button
		return max(min(r.Size.Width/2, r.Size.Height/2), 0)
	}
	if box.Flat != layout.SideNone || box.Tight { // a tab or pane: the control radius
		return max(min(th.lk.radius, r.Size.Width/2, r.Size.Height/2), 0)
	}
	if box.Backdrop != nil {
		return boxRadius(r, true)
	}
	if box.Interactive {
		return selectionRadius(r, th)
	}
	return boxRadius(r, false)
}

// backdrop draws bd's picture covering op's box (rounded like its fill),
// blurred and at its opacity.
func (p *painter) backdrop(op layout.BoxOp, bd layout.Backdrop) {
	r := rectOf(op.Rect)
	cgContextSaveGState(p.ctx)
	defer cgContextRestoreGState(p.ctx)
	if op.Box.Round {
		p.roundedPath(r, boxRadius(r, true), func() { cgContextClip(p.ctx) })
	} else {
		cgContextClipToRect(p.ctx, r)
	}
	if bd.Opacity > 0 && bd.Opacity < 1 {
		cgContextSetAlpha(p.ctx, bd.Opacity)
	}
	src := blurred(bd.Source, op.Rect.W, op.Rect.H, bd.Blur)
	p.image(layout.ImageOp{Rect: op.Rect, Clip: intersect(op.Rect, op.Clip), Source: src, Fit: layout.ImageCover})
}

// hoverFill draws a box's hover feedback at its node's hover and press
// levels: its Hover color, or for an Interactive box the theme's hover
// wash turning into the pressed wash.
func (p *painter) hoverFill(op layout.BoxOp) {
	if op.ID == "" || op.Box.Hover == nil && !op.Box.Interactive {
		return
	}
	hot, down := p.hovers[op.ID], p.presses[op.ID]
	if hot <= 0 && down <= 0 {
		return
	}
	c := p.th.lk.wash(hot, down)
	if op.Box.Hover != nil {
		c = rgbaOf(op.Box.Hover)
		c.A *= min(hot+0.5*down, 1.5)
	}
	r := rectOf(op.Rect)
	p.fill(c)
	if op.Box.Round {
		p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), func() { cgContextFillPath(p.ctx) })
		return
	}
	p.cellFill(c, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H)
}

// edge draws a Box.Edge: a band of the accent, the focus stroke thick.
func (p *painter) edge(op layout.BoxOp) {
	r, ok := edgeRect(op.Rect, op.Box.Edge, p.th.lk.focusWidth)
	if !ok {
		return
	}
	p.clipped(op.Clip, func() {
		if op.Box.Round { // inside the box's rounded corners
			b := rectOf(op.Rect)
			rad := boxFillRadius(op.Box, b, p.th)
			ext, flat := flatExtend(op.Rect, op.Box.Flat, rad)
			if flat {
				cgContextClipToRect(p.ctx, b)
				b = rectOf(ext)
			}
			p.roundedPath(b, rad, func() { cgContextClip(p.ctx) })
		}
		p.edgeBand(op.Box, r)
	})
}

// edgeColor is a Box.Edge's color: its EdgeFill role, else the accent.
func (th theme) edgeColor(b layout.Box) rgba {
	if b.EdgeFill != layout.FillNone {
		if c, ok := th.fill(b.EdgeFill); ok {
			return c
		}
	}
	return th.lk.accent
}

// box draws a Box. A border is a rounded stroke down the middle of its
// band, with the background filling inside it; the first box of an overlay
// layer is a raised surface; a selected box is highlighted first.
func (p *painter) box(op layout.BoxOp) {
	raised := p.inLayer && op.Rect == p.layer
	p.inLayer = false
	if bd := op.Box.Backdrop; bd != nil && bd.Source != nil {
		p.backdrop(op, *bd)
	}
	defer p.hoverFill(op)
	defer p.edge(op)
	if op.Box.Selected {
		r := rectOf(op.Rect)
		p.fill(p.th.selection)
		p.roundedPath(r, selectionRadius(r, p.th), func() { cgContextFillPath(p.ctx) })
	}
	bg, hasBg := rgba{}, false
	if op.Box.Background != nil && op.Box.Background != color.Transparent {
		bg, hasBg = rgbaOf(op.Box.Background), true
	} else if c, ok := p.th.fill(op.Box.Fill); ok {
		bg, hasBg = c, true
	} else if raised {
		bg, hasBg = p.th.surface, true
	}
	if op.Box.Border == layout.BorderNone {
		switch {
		case hasBg && op.Box.Round && op.Box.Fill == layout.FillLift && op.Box.Background == nil:
			r := rectOf(op.Rect) // a lifted control's surface (a chip, a segmented track)
			p.lifted(bg, func(f func()) { p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), f) })
		case hasBg && op.Box.Round:
			r := rectOf(op.Rect)
			p.fill(bg)
			p.boxPath(op.Box, r, boxFillRadius(op.Box, r, p.th), func() { cgContextFillPath(p.ctx) })
		case hasBg:
			// Snapped like cell fills: adjacent filled boxes meet on whole
			// pixels, with no seam at fractional edges.
			p.cellFill(bg, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H)
		}
		return
	}
	in := strokeRect(op.Rect, strokeWidth)
	rad := min(p.th.radiusOf(op.Box.Border), in.Size.Width/2, in.Size.Height/2)
	if hasBg {
		p.fill(bg)
		p.roundedPath(in, rad, func() { cgContextFillPath(p.ctx) })
	}
	c := p.th.border
	if raised && p.th.lk.filled { // a popover's edge is a hairline, its shadow the elevation
		c = p.th.lk.edge.over(bg)
	}
	if op.Box.BorderColor != nil {
		c = rgbaOf(op.Box.BorderColor)
	}
	stroke := func() {
		p.stroke(c)
		cgContextSetLineWidth(p.ctx, strokeWidth)
		p.roundedPath(in, rad, func() { cgContextStrokePath(p.ctx) })
	}
	if op.Box.Title == "" {
		stroke()
		return
	}
	p.legend(op, in, rad, stroke)
}

// titleGap is the space between a box title and the stroke broken around it.
const titleGap = 4.0

// legend draws a titled border: the title on the top stroke, past the
// corner, with the stroke broken around it (cut to fit the box).
func (p *painter) legend(op layout.BoxOp, in CGRect, rad float64, stroke func()) {
	f := p.th.styleFont(op.Box.TitleStyle)
	pitch := f.pitch()
	right := in.Origin.X + in.Size.Width - rad - titleGap
	gap0 := in.Origin.X + max(rad, titleGap) + titleGap
	gap1 := min(gap0+titleGap+f.width(op.Box.Title)+titleGap, right)
	if gap1 <= gap0+2*titleGap {
		stroke()
		return
	}
	r := op.Rect
	keep := [3]CGRect{
		cgRect(r.X, r.Y, gap0-r.X, r.H),
		cgRect(gap1, r.Y, r.X+r.W-gap1, r.H),
		cgRect(r.X, in.Origin.Y+strokeWidth, r.W, r.H),
	}
	cgContextSaveGState(p.ctx)
	cgContextClipToRects(p.ctx, &keep[0], uintptr(len(keep)))
	stroke()
	cgContextRestoreGState(p.ctx)
	p.clipped(layout.PointRect{X: gap0, Y: in.Origin.Y - pitch/2, W: gap1 - gap0, H: pitch}, func() {
		st := op.Box.TitleStyle
		p.line(op.Box.Title, f, gap0+titleGap, in.Origin.Y-pitch/2, pitch, p.roleColor(st), nil, st.Underline, st.Strikethrough)
	})
}

// strokeRect is the centerline of a border stroke: half its width inside r,
// on half points so a 1pt stroke covers whole pixels at 1× and 2×.
func strokeRect(r layout.PointRect, width float64) CGRect {
	x0, y0 := math.Floor(r.X+width/2)+0.5, math.Floor(r.Y+width/2)+0.5
	x1, y1 := math.Ceil(r.X+r.W-width/2)-0.5, math.Ceil(r.Y+r.H-width/2)-0.5
	if x1 <= x0 || y1 <= y0 {
		return cgRect(r.X+0.5, r.Y+0.5, max(r.W-1, 0), max(r.H-1, 0))
	}
	return cgRect(x0, y0, x1-x0, y1-y0)
}

func (p *painter) roleColor(s layout.TextStyle) rgba {
	s = resolveStyle(s, p.th.pal, p.th.ts)
	return roleRGBA(s, p.th.text, p.th.subtle, p.th.title)
}

// line draws one line of text from x in the row of height h at y, centered
// vertically; a background fills the row behind it.
func (p *painter) line(text string, f font, x, y, h float64, fg rgba, bg color.Color, underline, strike bool) float64 { //nolint:unparam // the run's end, for callers that chain runs
	return p.lineOn(text, f, x, y+(h-f.lineHeight())/2+f.ascent, y, h, fg, bg, underline, strike)
}

// lineOn draws one line of text from x on the baseline base, in the row of
// height h at y (which a background fills).
func (p *painter) lineOn(text string, f font, x, base, y, h float64, fg rgba, bg color.Color, underline, strike bool) float64 {
	l := shape(text, f)
	defer l.release()
	if bg != nil {
		p.fill(rgbaOf(bg))
		cgContextFillRect(p.ctx, cgRect(x, y, l.width, h))
	}
	p.fill(fg)
	cgContextSetTextPosition(p.ctx, x, base)
	ctLineDraw(l.ref, p.ctx)
	if underline {
		t := max(ctFontGetUnderlineThickness(f.ref), 1)
		cgContextFillRect(p.ctx, cgRect(x, base-ctFontGetUnderlinePosition(f.ref), l.width, t))
	}
	if strike {
		t := max(ctFontGetUnderlineThickness(f.ref), 1)
		cgContextFillRect(p.ctx, cgRect(x, base-ctFontGetXHeight(f.ref)/2-t/2, l.width, t))
	}
	return l.width
}

// text draws a Label's text — plain, or its runs — wrapped as MeasureText
// and MeasureRuns wrap it; each line's runs share the baseline of its
// tallest font. sel (from < to) is the selected bytes, highlighted behind.
func (p *painter) text(op layout.TextOp, from, to int) {
	rt := p.th.opText(op)
	hover := p.levelOf(p.hovers, op.ID, op.ID != "" && op.ID == p.hovered, false)
	hoverFg := rgba{}
	if op.HoverFg != nil && hover > 0 {
		hoverFg = rgbaOf(op.HoverFg)
	}
	for _, ln := range rt.layout(op) {
		if a, b := max(from, ln.start), min(to, ln.end); a < b || (from <= ln.end && to > ln.end && ln.end < len(rt.text)) {
			x0, x1 := rt.width(ln.start, a), rt.width(ln.start, b)
			if b < to { // the selected line break
				x1 += rt.fonts[0].width(" ")
			}
			p.fill(p.th.selection)
			cgContextFillRect(p.ctx, cgRect(ln.x+x0, ln.y, x1-x0, ln.pitch))
		}
		base := ln.y + (ln.pitch-ln.height)/2 + ln.ascent
		x := ln.x
		end, ellipsis, tail := ln.end, -1, ln.end
		// A text measured to its own width fits it: the layout's sums may
		// land a hair under the measured width (fitSlack).
		if w := rt.width(ln.start, ln.end); op.Truncate && overflows(w, op.Rect.W) {
			off, more := p.scroll.offset(op, w-op.Rect.W, p.now)
			p.animated = p.animated || more
			if x -= off; off == 0 {
				end, ellipsis, tail = rt.truncatedKeeping(ln.span, op.Rect.W, op.KeepEnd)
			}
		}
		rt.pieces(ln.start, end, func(i, a, b int) {
			st := rt.runs[i].Style
			fg := p.roleColor(st)
			if op.HoverFg != nil && hover > 0 {
				fg = mix(fg, hoverFg, hover)
			}
			x += p.lineOn(rt.text[a:b], rt.fonts[i], x, base, ln.y, ln.pitch, fg, st.Bg, st.Underline, st.Strikethrough)
		})
		if ellipsis >= 0 {
			st := rt.runs[ellipsis].Style
			fg := p.roleColor(st)
			if op.HoverFg != nil && hover > 0 {
				fg = mix(fg, hoverFg, hover)
			}
			x += p.lineOn("…", rt.fonts[ellipsis], x, base, ln.y, ln.pitch, fg, st.Bg, false, false)
			rt.pieces(tail, ln.end, func(i, a, b int) {
				st := rt.runs[i].Style
				fg := p.roleColor(st)
				if op.HoverFg != nil && hover > 0 {
					fg = mix(fg, hoverFg, hover)
				}
				x += p.lineOn(rt.text[a:b], rt.fonts[i], x, base, ln.y, ln.pitch, fg, st.Bg, st.Underline, st.Strikethrough)
			})
		}
	}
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

// input draws a text field: a filled rounded rect — the Tint wash
// with no outline (filled controls), or the Field color outlined in the
// control border — that turns the Field color in a focus ring when
// focused (none for a Bare one), with its text laid out by field — rows,
// scroll, selection, input-method text — and the caret when focused.
func (p *painter) input(op layout.InputOp) {
	r := op.Rect
	if !op.Bare {
		p.clipped(op.Clip, func() {
			outer := op.Field
			if outer.W == 0 && outer.H == 0 {
				outer = r
			}
			field := cgRect(outer.X+0.5, outer.Y+0.5, max(outer.W-1, 0), max(outer.H-1, 0))
			if !op.Multiline {
				field = controlBezel(outer)
			}
			lk := p.th.lk
			rad := min(lk.radius, field.Size.Height/2)
			hot := p.hovered == op.ID || p.hovered == clearHoverID(op.ID)
			fill, outline, width := lk.fieldLook(op.Focused, hot, p.th.text)
			if op.Focused {
				p.fill(fill)
				p.roundedPath(field, rad, func() { cgContextFillPath(p.ctx) })
			} else { // a lifted control at rest
				p.lifted(fill, func(f func()) { p.roundedPath(field, rad, f) })
			}
			if op.Focused && lk.filled {
				p.halo(field, rad)
			}
			if width > 0 {
				p.stroke(outline)
				cgContextSetLineWidth(p.ctx, width)
				stroke := func() { p.roundedPath(field, rad, func() { cgContextStrokePath(p.ctx) }) }
				if op.Focused && !lk.filled { // an outlined field's focus ring glows (a filled one's halo does)
					p.glowing(stroke)
				} else {
					stroke()
				}
			}
		})
	}
	p.clipped(intersect(inputTextRect(op), op.Clip), func() { p.inputText(op) })
	if clear, ok := inputClearRect(op); ok {
		p.clipped(op.Clip, func() { p.inputClear(op, clear) })
	}
}

// halo is a focused field's soft ring: the focus color, faint, spread
// round the field outside its edge stroke.
func (p *painter) halo(r CGRect, rad float64) {
	c := p.th.lk.focus
	c.A *= haloAlpha
	p.stroke(c)
	cgContextSetLineWidth(p.ctx, haloWidth)
	o := haloWidth / 2
	p.glowing(func() {
		p.roundedPath(cgRect(r.Origin.X-o, r.Origin.Y-o, r.Size.Width+2*o, r.Size.Height+2*o), rad+o, func() { cgContextStrokePath(p.ctx) })
	})
}

func (p *painter) inputClear(op layout.InputOp, r layout.PointRect) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(7.0, r.H/2-1)
	hot := p.hovered == clearHoverID(op.ID)
	if hot {
		color := p.th.text
		color.A *= 0.12
		p.fill(color)
		cgContextAddEllipseInRect(p.ctx, cgRect(cx-radius, cy-radius, 2*radius, 2*radius))
		cgContextFillPath(p.ctx)
	}
	color := p.th.subtle
	if hot {
		color = p.th.text
	}
	p.stroke(color)
	cgContextSetLineWidth(p.ctx, 1.4)
	arm := min(3.5, radius-2)
	cgContextMoveToPoint(p.ctx, cx-arm, cy-arm)
	cgContextAddLineToPoint(p.ctx, cx+arm, cy+arm)
	cgContextMoveToPoint(p.ctx, cx-arm, cy+arm)
	cgContextAddLineToPoint(p.ctx, cx+arm, cy-arm)
	cgContextStrokePath(p.ctx)
}

func (p *painter) inputText(op layout.InputOp) {
	r := inputTextRect(op)

	fl := p.th.layoutField(op, p.marked)
	if fl.text == "" {
		p.line(op.Placeholder, fl.f, fl.x0, fl.y0, fl.pitch, p.th.subtle, nil, false, false)
		if op.Focused {
			p.caretAt(fl.x0, fl.y0, fl.pitch, fl.f)
		}
		return
	}
	selStart, selEnd := fl.shift(min(op.SelStart, op.SelEnd)), fl.shift(max(op.SelStart, op.SelEnd))
	space := fl.f.width(" ")
	cr := caretRow(fl.rows, fl.at)
	for i := fl.first; i < len(fl.rows) && float64(i-fl.first)*fl.pitch < r.H; i++ {
		row, y := fl.rows[i], fl.y0+float64(i-fl.first)*fl.pitch
		s := fl.text[row.start:row.end]
		l := shape(s, fl.f)
		x := func(b int) float64 { return fl.x0 - fl.scroll + l.offset(s, b-row.start) }
		if a, b := max(selStart, row.start), min(selEnd, row.end); a < b || (row.lineEnd && selStart <= row.end && selEnd > row.end) {
			w := x(b) - x(a)
			if row.lineEnd && selEnd > row.end {
				w += space // the selected line break
			}
			p.fill(p.th.selection)
			cgContextFillRect(p.ctx, cgRect(x(a), y, w, fl.pitch))
		}
		p.line(s, fl.f, fl.x0-fl.scroll, y, fl.pitch, p.roleColor(op.Style), nil, op.Style.Underline, op.Style.Strikethrough)
		if a, b := max(fl.caret, row.start), min(fl.at, row.end); fl.mark > 0 && a < b {
			p.fill(p.th.marked)
			cgContextFillRect(p.ctx, cgRect(x(a), y+(fl.pitch+fl.f.lineHeight())/2-1.5, x(b)-x(a), 1.5))
		}
		if op.Focused && i == cr {
			p.caretAt(x(fl.at), y, fl.pitch, fl.f)
		}
		l.release()
	}
}

// fieldText is a field's text as the window lays it out — the one layout
// painting and caret hit-testing share. Rows are visual rows of text (one
// for a single-line field); rows from first show from (x0, y0), pitch
// apart, shifted left by scroll.
type fieldText struct {
	f           font
	pitch       float64
	text        string // the value, with any input-method text at the caret
	rows        []areaRow
	first       int
	scroll      float64
	x0, y0      float64
	caret, mark int // the caret in the value; the input-method text's length
	at          int // the caret in text: after the input-method text
	single      bool
}

// shift maps a byte offset into the value to one into text.
func (fl fieldText) shift(i int) int {
	if i > fl.caret {
		return i + fl.mark
	}
	return i
}

// x is the x of byte b of text in row i, from the row's start.
func (fl fieldText) x(i, b int) float64 {
	row := fl.rows[i]
	s := fl.text[row.start:row.end]
	l := shape(s, fl.f)
	defer l.release()
	return l.offset(s, b-row.start)
}

// index is the byte offset into text of the caret position in row i
// nearest x (from the row's start).
func (fl fieldText) index(i int, x float64) int {
	row := fl.rows[i]
	s := fl.text[row.start:row.end]
	l := shape(s, fl.f)
	defer l.release()
	return row.start + byteOfUTF16(s, ctLineGetStringIndexForPosition(l.ref, CGPoint{X: x}))
}

// byteOfUTF16 is the byte offset in s of UTF-16 index u, clamped into s.
func byteOfUTF16(s string, u int) int {
	n := 0
	for i, r := range s {
		if n >= u {
			return i
		}
		n += utf16.RuneLen(r)
	}
	return len(s)
}

// layoutField lays out op's text in th's type, with marked input-method
// text at a focused field's caret.
func (th theme) layoutField(op layout.InputOp, marked string) fieldText {
	r := inputTextRect(op)
	inset := fieldInset
	if op.Field.W > 0 || op.Field.H > 0 {
		inset = 0
	}
	fl := fieldText{f: th.styleFont(op.Style), x0: r.X + inset, y0: r.Y, single: !op.Multiline}
	avail := max(r.W-2*inset, 1)
	caret := min(max(op.Caret, 0), len(op.Value))
	for caret > 0 && caret < len(op.Value) && !runeStart(op.Value, caret) {
		caret--
	}
	fl.text, fl.caret, fl.at = op.Value, caret, caret
	if op.Focused && marked != "" {
		fl.text, fl.mark = op.Value[:caret]+marked+op.Value[caret:], len(marked)
		fl.at = caret + fl.mark
	}
	if fl.single {
		fl.pitch = r.H
		fl.rows = []areaRow{{start: 0, end: len(fl.text), lineEnd: true}}
	} else {
		fl.pitch = fl.f.pitch()
		fl.rows = areaRows(fl.text, avail, op.Wrap, fl.f.width)
		fl.first = firstRow(op.OffsetY, caretRow(fl.rows, fl.at), int(r.H/fl.pitch), len(fl.rows))
	}
	// Unwrapped text scrolls sideways to keep a focused caret visible.
	if op.Focused && (fl.single || !op.Wrap) {
		if x := fl.x(caretRow(fl.rows, fl.at), fl.at); x > avail-2 {
			fl.scroll = x - avail + 2
		}
	}
	return fl
}

// windowText is the window's textLayout: carets in fields as the painter
// lays them out, in the window's current theme.
type windowText struct{ th func() theme }

func (w windowText) caretAt(op layout.InputOp, x, y float64) int {
	fl := w.th().layoutField(op, "")
	i := 0
	if !fl.single {
		i = min(max(fl.first+int(math.Floor((y-fl.y0)/fl.pitch)), 0), len(fl.rows)-1)
	}
	return fl.index(i, x-fl.x0+fl.scroll)
}

func (w windowText) textOffset(op layout.TextOp, x, y float64) int {
	rt := w.th().opText(op)
	lines := rt.layout(op)
	for i, ln := range lines {
		if y < ln.y+ln.pitch || i == len(lines)-1 {
			return rt.nearest(ln.span, x-ln.x)
		}
	}
	return 0
}

func (w windowText) caretX(op layout.InputOp, caret int) float64 {
	fl := w.th().layoutField(op, "")
	return fl.x(caretRow(fl.rows, caret), caret)
}

func (w windowText) caretStep(op layout.InputOp, caret, dir int, x float64) int {
	fl := w.th().layoutField(op, "")
	from := caretRow(fl.rows, caret)
	to := min(max(from+dir, 0), len(fl.rows)-1)
	if to == from {
		return caret
	}
	return fl.index(to, x)
}

// caretAt draws the caret at x in the row of height h at y, as tall as f's
// text and centered like it.
func (p *painter) caretAt(x, y, h float64, f font) {
	p.caret = cgRect(x, y+(h-f.lineHeight())/2, 1.5, f.lineHeight())
	p.caretOK, p.caretClip, p.caretAlpha, p.caretCell = true, p.clip, 1, false
}

// blockCaretAlpha is a block caret's opacity: its character shows through.
const blockCaretAlpha = 0.45

// cellCaretRect is the caret of the w×h cell at (x, y) in a grid set in f,
// shaped as p.cellCaret says, and its opacity.
func (p *painter) cellCaretRect(x, y, w, h float64, f font) (CGRect, float64) {
	shape := flatte.CursorShapeDefault
	if p.cellCaret != nil {
		shape = p.cellCaret.Shape
	}
	switch shape {
	case flatte.CursorShapeBlock:
		return cgRect(x, y, w, h), blockCaretAlpha
	case flatte.CursorShapeUnderline:
		return cgRect(x, y+h-2, w, 2), 1
	}
	return cgRect(x, y+(h-f.lineHeight())/2, 1.5, f.lineHeight()), 1
}

// caretFill is the caret color at opacity a; a cell grid's caret takes
// cellCaret's color when it has one.
func (p *painter) caretFill(a float64, cell bool) rgba {
	c := p.th.caret
	if cell && p.cellCaret != nil && p.cellCaret.Color != nil {
		c = rgbaOf(p.cellCaret.Color)
	}
	c.A *= a
	return c
}

// paintCaret draws the caret placed while drawing, clipped to its field. It
// is separate so a window can blink it.
func (p *painter) paintCaret() {
	// An opaque caret (a bar, an underline) glows; a block's glow would
	// tint the character it shows through.
	fill := func(r CGRect, a float64, cell bool) {
		p.fill(p.caretFill(a, cell))
		if a < 1 {
			cgContextFillRect(p.ctx, r)
			return
		}
		p.glowing(func() { cgContextFillRect(p.ctx, r) })
	}
	if p.caretOK {
		p.clipped(p.caretClip, func() { fill(p.caret, p.caretAlpha, p.caretCell) })
	}
	for i, r := range p.extra {
		p.clipped(p.extraClip[i], func() { fill(r, p.extraAlpha, true) })
	}
}

// cells draws terminal content as a monospace grid: runs of same-styled
// cells as one shaped line each, wide cells on their own so the grid stays
// aligned whatever the font's advance for them. A line the grid scales
// (CellsOp.Scale) is set in the font at that size, as tall and as wide as
// its scale; a line left without room below a taller one is not drawn.
func (p *painter) cells(op layout.CellsOp) {
	defer p.cellsCaret(op)
	g := p.gridOf(op.Face)
	buf := uv.NewScreenBuffer(op.Cols, op.Lines)
	uv.NewStyledString(op.Content).Draw(buf, buf.Bounds())
	for y := range op.Lines {
		top, _ := op.Row(y, g.cell)
		if top >= op.Rect.Y+op.Rect.H {
			break
		}
		split := op.Cols // a run never crosses into the scaled columns
		switch {
		case op.Prose(y):
			split = op.ScaleFrom()
		case op.ScaleAt(y) != 1:
			split = scaleStart(op, y, g.cell)
		}
		x := 0
		for x < op.Cols {
			c := buf.CellAt(x, y)
			if c == nil || c.Width == 0 {
				x++
				continue
			}
			at, s := op.Cell(x, y, g.cell)
			row := p.scaledGrid(g, s)
			cw := float64(max(c.Width, 1)) * at.W
			if sh, ok := gridGlyph(c, at.X, at.Y, cw, at.H); ok {
				p.cellShape(sh, c.Style, at.X, at.Y, cw, at.H)
				x += max(c.Width, 1)
				continue
			}
			start, style := x, c.Style
			prose := op.InProse(x, y)
			var run strings.Builder
			for x < op.Cols {
				cc := buf.CellAt(x, y)
				if cc == nil || !cc.Style.Equal(&style) || (cc.Width > 1 && x > start) || x == split && x > start || op.InProse(x, y) != prose {
					break
				}
				if _, ok := gridGlyph(cc, 0, 0, 1, 1); ok {
					break
				}
				if cc.Width == 0 {
					x++
					continue
				}
				run.WriteString(cellText(cc))
				x += max(cc.Width, 1)
				if cc.Width > 1 {
					break
				}
			}
			if op.Prose(y) && start >= op.ScaleFrom() {
				p.proseRun(op, run.String(), style, start, x, y, g, !prose)
				continue
			}
			p.cellRun(run.String(), style, at.X, at.Y, float64(x-start)*at.W, row)
		}
	}
}

// scaledGrid is g's line at zoom s: its font at s times the size (a face
// without one of its own: the code size), and its cell grown to match.
func (p *painter) scaledGrid(g grid, s float64) grid {
	if s == 1 {
		return g
	}
	size := g.font.size
	if size <= 0 {
		size = p.th.monoSize
	}
	return grid{
		cell: layout.CellSize{Column: g.cell.Column * s, Line: g.cell.Line * s},
		font: fontKey{role: g.font.role, bold: g.font.bold, italic: g.font.italic, mono: g.font.mono, size: size * s, leading: g.font.leading, family: g.font.family},
	}
}

// grid is a cell grid's face in drawing terms: its cell and its regular
// font.
type grid struct {
	cell layout.CellSize
	font fontKey
}

func (p *painter) gridOf(f layout.Face) grid {
	return grid{cell: p.m.Cell(f), font: p.th.faceFont(f)}
}

func cellText(c *uv.Cell) string {
	if c.Content == "" {
		return " "
	}
	return c.Content
}

// cellColors resolves a cell style's colors over the theme.
func (p *painter) cellColors(st uv.Style) (fg, bg rgba, hasBg bool) {
	fg = p.th.text
	if st.Fg != nil {
		fg = rgbaOf(ansiColor(&p.th.ansi, st.Fg))
	}
	if st.Bg != nil {
		bg, hasBg = rgbaOf(ansiColor(&p.th.ansi, st.Bg)), true
	}
	if st.Attrs&uv.AttrReverse != 0 {
		if !hasBg {
			bg = p.th.bg
		}
		fg, bg, hasBg = bg, fg, true
	}
	if st.Attrs&uv.AttrFaint != 0 {
		fg.A *= 0.6
	}
	return fg, bg, hasBg
}

// cellFill fills a cell-grid rect with its edges snapped to device pixels.
// Columns are fractional, so unsnapped fills would leave each shared edge
// pixel half-covered twice: a visible seam between neighboring cells.
func (p *painter) cellFill(c rgba, x, y, w, h float64) {
	x0, y0, x1, y1 := p.snap(x), p.snap(y), p.snap(x+w), p.snap(y+h)
	p.fill(c)
	cgContextFillRect(p.ctx, cgRect(x0, y0, x1-x0, y1-y0))
}

// snap rounds v (points) to the nearest device pixel.
func (p *painter) snap(v float64) float64 {
	s := p.scale
	if !(s > 0) {
		s = 1
	}
	return math.Round(v*s) / s
}

func (p *painter) cellRun(text string, st uv.Style, x, y, w float64, g grid) {
	k := g.font
	k.bold, k.italic = st.Attrs&uv.AttrBold != 0, st.Attrs&uv.AttrItalic != 0
	f := p.th.font(k)
	p.cellRunIn(text, st, x, y, w, g.cell.Line, f, y+(g.cell.Line-f.lineHeight())/2+f.ascent)
}

// cellRunIn draws a run of cells w wide in the row of height h at y, its
// text set in f on baseline base.
func (p *painter) cellRunIn(text string, st uv.Style, x, y, w, h float64, f font, base float64) {
	fg, bg, hasBg := p.cellColors(st)
	if hasBg {
		p.cellFill(bg, x, y, w, h)
	}
	if st.Attrs&uv.AttrConceal != 0 {
		return
	}
	if strings.TrimSpace(text) != "" {
		p.lineOn(text, f, x, base, y, h, fg, nil, false, st.Attrs&uv.AttrStrikethrough != 0)
	}
	if st.Underline != uv.UnderlineNone {
		// Spaces carry their underline too (a misspelt phrase, a link).
		under := fg
		if st.UnderlineColor != nil {
			under = rgbaOf(ansiColor(&p.th.ansi, st.UnderlineColor))
		}
		th := max(ctFontGetUnderlineThickness(f.ref), 1)
		p.shape(underlineShape(st.Underline, x, w, base-ctFontGetUnderlinePosition(f.ref), th, y+h), under)
	}
}

// proseRun draws cells [from, to) of prose line y (layout.Text.Prose) at
// the points op places them, in the UI font (code: the code font) at the
// line's size, on the baseline of the grid's own font, so code and prose
// in one line share it.
func (p *painter) proseRun(op layout.CellsOp, text string, st uv.Style, from, to, y int, g grid, code bool) {
	at, s := op.Cell(from, y, g.cell)
	end, _ := op.Cell(to, y, g.cell)
	f := p.th.proseFont(st.Attrs&uv.AttrBold != 0, st.Attrs&uv.AttrItalic != 0, code, s)
	grid := p.th.font(p.scaledGrid(g, s).font)
	base := at.Y + (at.H-grid.lineHeight())/2 + grid.ascent
	p.cellRunIn(text, st, at.X, at.Y, end.X-at.X, at.H, f, base)
}

// gridGlyph is the shape of a grid cell drawn as one (see cellGlyph).
func gridGlyph(c *uv.Cell, x, y, w, h float64) (cellShape, bool) {
	r, size := utf8.DecodeRuneInString(c.Content)
	if size == 0 || size != len(c.Content) {
		return cellShape{}, false
	}
	return cellGlyph(r, x, y, w, h)
}

// cellShape draws a line-drawing or block cell in its colors.
func (p *painter) cellShape(g cellShape, st uv.Style, x, y, w, h float64) {
	fg, bg, hasBg := p.cellColors(st)
	if hasBg {
		p.cellFill(bg, x, y, w, h)
	}
	if st.Attrs&uv.AttrConceal != 0 {
		return
	}
	p.shape(g, fg)
}

// meterThickness is a Meter bar's height in points.
const meterThickness = 6.0

// meter draws a Meter: a thin rounded track across the rect, centered on the
// line, with the filled part over it.
func (p *painter) meter(op layout.MeterOp) {
	r := op.Rect
	h := min(meterThickness, r.H)
	bar := cgRect(r.X, r.Y+(r.H-h)/2, r.W, h)
	track, fill := p.th.track, p.th.caret
	if op.Track != nil {
		track = rgbaOf(op.Track)
	}
	if op.Fill != nil {
		fill = rgbaOf(op.Fill)
	}
	p.fill(track)
	p.roundedPath(bar, h/2, func() { cgContextFillPath(p.ctx) })
	if w := r.W * min(max(op.Value, 0), 1); w > 0 {
		filled := cgRect(bar.Origin.X, bar.Origin.Y, w, h)
		p.fill(fill)
		p.roundedPath(filled, min(h/2, w/2), func() { cgContextFillPath(p.ctx) })
	}
}

// icon draws an Icon's shape in its style's color, or its text when the
// name has no shape.
// Scroll bar thumb sizes in points: its width, and its shortest length.
const (
	thumbWidth = 5.0
	thumbMin   = 16.0
)

// scrollBar draws a thin rounded thumb centered in the bar's column, in
// the bar's color or a translucent subtle grey, and nothing when the
// content fits.
func (p *painter) scrollBar(op layout.ScrollBarOp) {
	if !op.Show {
		return
	}
	r := op.Rect
	w := min(thumbWidth, r.W)
	h := min(max(op.Length*r.H, thumbMin), r.H)
	// The thumb moves over the track less its length, as the content
	// moves under the window.
	y := r.Y
	if op.Length < 1 {
		y += op.Start / (1 - op.Length) * (r.H - h)
	}
	c := p.th.subtle
	c.A *= 0.6
	if op.Color != nil {
		c = rgbaOf(op.Color)
	}
	p.fill(c)
	p.roundedPath(cgRect(r.X+(r.W-w)/2, y, w, h), w/2, func() { cgContextFillPath(p.ctx) })
}

func (p *painter) icon(op layout.IconOp) {
	if op.Animate && op.Name == layout.IconEqualizer {
		p.animated = true
		s := min(0.7*op.Rect.H, op.Rect.W)
		p.shape(equalizer(op.Rect.X+op.Rect.W/2, op.Rect.Y+op.Rect.H/2, s, p.now), p.roleColor(op.Style))
		return
	}
	if g, ok := iconShape(op.Name, op.Rect.X, op.Rect.Y, op.Rect.W, op.Rect.H, p.m.Column); ok {
		p.shape(g, p.roleColor(op.Style))
		return
	}
	f := p.th.styleFont(op.Style)
	p.line(op.Text, f, op.Rect.X, op.Rect.Y, f.pitch(), p.roleColor(op.Style), op.Style.Bg, op.Style.Underline, op.Style.Strikethrough)
}

// shape fills and strokes g in fg.
func (p *painter) shape(g cellShape, fg rgba) {
	for _, r := range g.rects {
		c := fg
		c.A *= r.Alpha
		p.cellFill(c, r.X, r.Y, r.W, r.H)
	}
	p.fill(fg)
	p.stroke(fg)
	cgContextSetLineWidth(p.ctx, strokeWidth)
	for _, c := range g.circles {
		cgContextAddEllipseInRect(p.ctx, cgRect(c.c.X-c.r, c.c.Y-c.r, 2*c.r, 2*c.r))
		if c.fill {
			cgContextFillPath(p.ctx)
		} else {
			cgContextSetLineWidth(p.ctx, max(c.width, strokeWidth))
			cgContextStrokePath(p.ctx)
			cgContextSetLineWidth(p.ctx, strokeWidth)
		}
	}
	for _, a := range g.arcs {
		cgContextMoveToPoint(p.ctx, a.from.X, a.from.Y)
		cgContextAddArcToPoint(p.ctx, a.corner.X, a.corner.Y, a.to.X, a.to.Y, a.r)
		cgContextAddLineToPoint(p.ctx, a.to.X, a.to.Y)
		cgContextStrokePath(p.ctx)
	}
	for _, pl := range g.polys {
		cgContextMoveToPoint(p.ctx, pl.pts[0].X, pl.pts[0].Y)
		for _, pt := range pl.pts[1:] {
			cgContextAddLineToPoint(p.ctx, pt.X, pt.Y)
		}
		if pl.fill {
			cgContextClosePath(p.ctx)
			cgContextFillPath(p.ctx)
		} else {
			cgContextSetLineWidth(p.ctx, max(pl.width, strokeWidth))
			if pl.round {
				cgContextSetLineCap(p.ctx, cgLineCapRound)
				cgContextSetLineJoin(p.ctx, cgLineJoinRound)
			}
			cgContextStrokePath(p.ctx)
			cgContextSetLineWidth(p.ctx, strokeWidth)
			cgContextSetLineCap(p.ctx, cgLineCapButt)
			cgContextSetLineJoin(p.ctx, cgLineJoinMiter)
		}
	}
}

// cellsCaret places a cell grid's text caret (CellsOp.Caret) as the
// window's caret: a bar at the cell's left edge, as tall as the grid's
// font, clipped to the grid and blinking like an Input's.
func (p *painter) cellsCaret(op layout.CellsOp) {
	c := op.Caret
	if c == nil || c.X < 0 || c.Y < 0 || c.X >= op.Cols || c.Y >= op.Lines {
		return
	}
	p.clip = intersect(op.Rect, op.Clip)
	g := p.gridOf(op.Face)
	at, s := op.Cell(c.X, c.Y, g.cell)
	g = p.scaledGrid(g, s)
	p.caret, p.caretAlpha = p.cellCaretRect(at.X, at.Y, at.W, at.H, p.th.font(g.font))
	p.caretOK, p.caretClip, p.caretCell = true, p.clip, true
}

// secondaryFill is a filled secondary button's fill (secondaryFillOf).
func (th theme) secondaryFill(st layout.TextStyle) rgba { return secondaryFillOf(th.lk, th.pal, st) }
