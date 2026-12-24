package layout

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/lunguini/flatte/theme"
)

// Metrics sizes the layout vocabulary for a backend that lays out in points,
// such as a GUI: Fixed sizes are columns and lines, Pad and Gap are spacing
// steps, and Border is the space a border takes on each side (the backend
// draws its stroke within that band, as a terminal draws a border within a
// cell). MeasureText reports the size of a
// Label's text in the backend's font for its style, wrapped by words at
// maxWidth points when maxWidth > 0 (a wrapping Label); nil measures text
// as cells (one column per cell of width, one line per line). MeasureRuns
// does the same for a rich-text Label's runs (styles resolved), wrapped as
// one text; nil measures their text in the Label's style.
type Metrics struct {
	Column, Line float64
	Step         float64
	Border       float64
	MeasureText  func(text string, style TextStyle, maxWidth float64) (w, h float64)
	MeasureRuns  func(runs []Run, maxWidth float64) (w, h float64)
	// DefaultPadding supplies GUI component defaults: controls get 8pt
	// horizontally/4pt vertically; decorated Row/Col containers get 12pt.
	// Explicit Pad fields replace these defaults; NodeBase.NoPadding opts out.
	// The window host enables this; custom point backends may opt in.
	DefaultPadding bool
	// ControlHeight is the minimum Auto height of buttons, toggles, and
	// non-Bare single-line inputs, in points. Zero or negative means no
	// minimum; explicit H values, Bare inputs and text areas are unchanged.
	ControlHeight float64
	// Insets are the component insets DefaultPadding gives, in points
	// (a zero field: 4pt vertical and 8pt horizontal for controls and
	// item rows, 12pt for decorated panels).
	Insets Insets
	// Sizes are the design system's lengths SizeToken reads, in points (a
	// zero field: its regular size — row 26, control 34, bar 42, header 48).
	// A host fits them to its body font's line first (theme.Sizes.Fit), so
	// a row is never too short for its text.
	Sizes theme.Sizes
	// Faces are the cells of the faces other than FaceCode, whose cell is
	// Column by Line; a face missing here is set in that cell (Cell).
	Faces map[Face]CellSize
	// RunRects gives exact hit rectangles for ID'd rich-text runs, in
	// coordinates relative to the text origin. A point host should use its
	// own text shaper here; nil falls back to cell-sized text geometry.
	RunRects func(runs []Run, width float64, wrap bool, align Align) map[string][]PointRect
	// MeasureProse sets text as the backend draws a grid's prose lines
	// (Text.Prose); nil where it draws none (a terminal).
	MeasureProse ProseMeasure
	// Access builds the scene's accessibility tree (Scene.Access). A GUI
	// host sets it once an assistive app (VoiceOver) asks for the tree, so
	// frames cost nothing for it before.
	Access bool
}

// tokenPoints is t's length in s, or its regular length where s has none.
func tokenPoints(s theme.Sizes, t Token) float64 {
	if v := t.of(s); v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
		return v
	}
	return t.regularPoints()
}

// Insets are a points backend's default component insets: Vertical and
// Horizontal for controls, inputs and ItemPadding rows, Panel on every
// side of a decorated Row or Col. A design system's density sets them.
type Insets struct{ Vertical, Horizontal, Panel float64 }

// orDefault is i with its zero fields at the built-in insets.
func (i Insets) orDefault() Insets {
	if i.Vertical <= 0 {
		i.Vertical = 4
	}
	if i.Horizontal <= 0 {
		i.Horizontal = 8
	}
	if i.Panel <= 0 {
		i.Panel = 12
	}
	return i
}

// PointRect is a rect in points.
type PointRect struct{ X, Y, W, H float64 }

// Cells converts r to whole columns and lines under m, rounding each field
// down (a viewport n lines tall shows n whole lines). Apps that read
// geometry in cells — LayoutEvent rects, MouseEvent coordinates — get it
// this way from a points backend. Values just below a boundary because of
// floating-point noise count as the boundary.
func (r PointRect) Cells(m Metrics) Rect {
	return Rect{cellsOf(r.X, m.Column), cellsOf(r.Y, m.Line), cellsOf(r.W, m.Column), cellsOf(r.H, m.Line)}
}

func cellsOf(v, unit float64) int {
	if unit <= 0 || math.IsNaN(v) {
		return 0
	}
	f := math.Floor(v/unit + 1e-9)
	switch {
	case f >= float64(maxInt):
		return maxInt
	case f <= float64(-maxInt-1):
		return -maxInt - 1
	}
	return int(f)
}

// Op is one drawing operation of a Scene, in paint order. The set is closed:
// a backend draws these ten and nothing else. Every op's Clip is the visible
// region (the frame narrowed by enclosing Scrolls); draw only inside it.
type Op interface{ isOp() }

// BoxOp draws a node's Box: its border within the Metrics.Border band
// around the inside of Rect, Box.Background behind the content, and a
// selection highlight when Box.Selected.
type BoxOp struct {
	Rect, Clip PointRect
	Box        Box
	ID         string // the node's (for Box.Hover)
}

// TextOp draws a Label's text in Rect (the label's content box), one line per
// "\n" — and, when Wrap, wrapped by words at Rect's width as MeasureText
// wraps it. Align positions each line at its start, center, or end. For a
// rich-text Label, Runs holds its runs
// with their styles resolved (Text is their text, Style the Label's), wrapped
// as MeasureRuns wraps them. Selectable is the Label's: the backend lets
// the user select and copy the text.
type TextOp struct {
	Rect, Clip PointRect
	Text       string
	Style      TextStyle
	Wrap       bool
	Runs       []Run
	Selectable bool
	Truncate   bool // a line too long for Rect ends in "…" (not with Wrap)
	KeepEnd    int  // but keeps this many bytes at its end after it (TruncatedTail)
	ShowWhole  bool // cut off, it is shown whole under the pointer at once (Label.ShowWhole)
	ID         string
	HoverFg    color.Color
	Align      Align
}

// InputOp draws a text field in Rect (the input's content box). Caret is a
// byte offset into Value; a focused field shows it and receives text input.
// Scrolling a long value to keep the caret visible is the backend's job.
// A Multiline field breaks lines at "\n" (and wraps them at its width when
// Wrap), highlights the bytes SelStart..SelEnd, and scrolls from line
// OffsetY (the app's, in terminal rows: a hint) as little as keeps the
// caret's line visible.
type InputOp struct {
	ID          string
	Rect, Clip  PointRect
	Value       string
	Caret       int
	Placeholder string
	Focused     bool
	Style       TextStyle

	Multiline, Wrap  bool
	SelStart, SelEnd int
	OffsetY          int
	Bare             bool // no field chrome: the text and caret only
	Clearable        bool // native clear affordance; edit is delivered to the app
	// Field is the outer field bezel; Rect remains its text/caret area.
	// A zero Field uses Rect, for backends without component padding.
	Field PointRect
}

// IconOp draws an Icon's named shape in Rect (the icon's content box), in
// Style's color; IconNone or an unknown name draws Text instead.
type IconOp struct {
	Rect, Clip PointRect
	Name       IconName
	Text       string
	Style      TextStyle
	Animate    bool // the shape moves (Icon.Animate)
}

// MeterOp draws a Meter's gauge in Rect (its content box) filled to Value
// (0..1); nil colors are the backend's default.
type MeterOp struct {
	Rect, Clip  PointRect
	Value       float64
	Fill, Track color.Color
}

// ScrollBarOp draws a ScrollBar's thumb in Rect (its content box): it
// starts Start of the way down the track and is Length of it long (both
// fractions of Rect's height). Show reports whether there is anything to
// scroll; when false, draw nothing. A nil Color is the backend's default.
type ScrollBarOp struct {
	Rect, Clip    PointRect
	Start, Length float64
	Show          bool
	Color         color.Color
}

// ControlKind is the control a ControlOp draws.
type ControlKind int

const (
	ControlButton ControlKind = iota
	ControlCheckbox
	ControlSwitch
	ControlRadio
	ControlSlider
)

// ControlOp draws a control in Rect (its content box): a Button, a Toggle
// (checkbox, switch, or radio, with its Label), or a Slider at Value. A
// backend draws hover and press itself, for controls with an ID.
type ControlOp struct {
	ID                         string
	Kind                       ControlKind
	Rect, Clip                 PointRect
	Label                      string
	Style                      TextStyle
	Checked                    bool
	Value                      float64
	Steps                      int // a Slider's stops (Slider.Steps; 0: none)
	Fill                       color.Color
	Default, Disabled, Focused bool
	Icon                       IconName // a Button's icon (IconNone: its Label)
	Plain                      bool     // a Button without a bezel until hovered
	// Content is the padded label/indicator area. A zero value uses Rect.
	// Rect retains the outer bezel and full-size centered icon geometry.
	Content PointRect
	// Chevron is a menu button's mark (Button.Chevron: IconChevronDown or
	// IconChevronUp; IconNone: none), drawn in the label's color with its
	// ink filling ChevronRect across and centered in it down. Content then
	// excludes it and the gap before it.
	Chevron     IconName
	ChevronRect PointRect
}

// MenuChevronPoints is the width of a menu button's chevron ink
// (ControlOp.ChevronRect), in points: about half a 13pt line, as a
// stroked chevron draws in an icon's box.
//
// The spacing rule for a trailing chevron (a Select, a menu button,
// kit.MenuChevron): it has a slot of its own after the label, the
// control's side inset (theme Sizes.ControlInset) before its ink and the
// same after it, so it sits centered between the label and the edge.
const MenuChevronPoints = 8.5

// ToggleIndicator is the width and height in points of a toggle's
// indicator in a window at the sizes s (theme.Sizes.Check, SwitchWidth,
// SwitchHeight; the regular sizes where s has none): a checkbox's or a
// radio's square, a switch's track. A GUI draws it from its content
// box's left edge (a toggle has no side inset: its glyph lines up with
// the text above and below it), its label a step after it.
func ToggleIndicator(s theme.Sizes, k ToggleKind) (w, h float64) {
	if k == ToggleSwitch {
		return tokenPoints(s, TokenSwitchWidth), tokenPoints(s, TokenSwitchHeight)
	}
	c := tokenPoints(s, TokenCheck)
	return c, c
}

// CellsOp draws terminal content — a Text leaf's ANSI string, a container's
// Chrome, or any node the scene does not know — as a grid of Cols×Lines
// monospace cells from the top-left of Rect. It is how every existing node
// still shows in a GUI.
type CellsOp struct {
	Rect, Clip  PointRect
	Cols, Lines int
	Content     string
	// Caret is a text caret's cell in the grid (a Text's Caret, padding
	// included); nil for none.
	Caret *Caret
	// Face is the type the grid is set in (a Text's Face): its cells are
	// that face's (Metrics.Cell).
	Face Face
	// Scale is the grid's per-line zoom (a Text's Scale; nil: every line
	// one cell). Row and ScaleAt read it.
	Scale *LineScale
}

// ScaleAt is line y's zoom (1 without a Scale).
func (op CellsOp) ScaleAt(y int) float64 { return op.Scale.At(y) }

// Row is line y's top in the grid and its height for cells of cell: each
// line is as tall as its scale, one below another from the grid's top.
func (op CellsOp) Row(y int, cell CellSize) (top, height float64) {
	return op.Scale.row(y, op.Rect.Y, cell)
}

// Cell is cell (x, y)'s rect for cells of cell, and the zoom it is drawn
// at: on a scaled line, a column from the scale's first (ScaleFrom) is the
// line's scale wide and the line tall; one before it is a base cell
// centred in the line.
func (op CellsOp) Cell(x, y int, cell CellSize) (PointRect, float64) {
	top, h := op.Row(y, cell)
	s := op.ScaleAt(y)
	from := op.Scale.first()
	if l := op.Scale.prose(y); l.on() && x >= from {
		c, n := x-from, len(l.X)-1
		w := cell.Column * s
		left := l.X[n] + float64(c-n)*w // past X: cells on
		if c < n {
			left, w = l.X[c], max(l.X[c+1]-l.X[c], 0)
		}
		return PointRect{X: op.Rect.X + float64(from)*cell.Column + left, Y: top, W: w, H: h}, s
	}
	if s == 1 || x < from {
		return PointRect{X: op.Rect.X + float64(x)*cell.Column, Y: top + (h-cell.Line)/2, W: cell.Column, H: cell.Line}, 1
	}
	col := cell.Column * s
	return PointRect{X: op.Rect.X + float64(from)*cell.Column + float64(x-from)*col, Y: top, W: col, H: h}, s
}

// InProse reports whether cell (x, y) is set in the UI font: on a prose
// line (Text.Prose), from ScaleFrom, outside the line's Code.
func (op CellsOp) InProse(x, y int) bool {
	from := op.Scale.first()
	l := op.Scale.prose(y)
	return l.on() && x >= from && !l.code(x-from)
}

// Prose reports whether line y is a prose line (Text.Prose).
func (op CellsOp) Prose(y int) bool { return op.Scale.prose(y).on() }

// ScaleFrom is the first column a scaled or prose line sets at its own
// size and advances (Text.ScaleFrom); the columns before it are base cells.
func (op CellsOp) ScaleFrom() int { return op.Scale.first() }

// LineScale is a cell grid's per-line zoom, from a Text's Scale and
// ScaleFrom: line y is At(y) cells tall and its columns from the first
// scaled one At(y) cells wide, so a grid can mix sizes (a heading set
// larger in a Markdown editor, beside line numbers at size 1). A pointer,
// so CellsOp stays comparable; nil is every line at 1. Lines past the
// slice, and a value that is not positive and finite, are 1.
type LineScale struct {
	lines  []float64
	from   int
	below  []float64   // the room under each line, in points (Text.Below)
	prosed []ProseLine // the prose lines (Text.Prose)
}

// NewLineScale is lines as a grid's zoom, from column from on; none when
// empty or all 1.
func NewLineScale(lines []float64, from int) *LineScale {
	for _, s := range lines {
		if s != 1 {
			return &LineScale{lines: lines, from: max(from, 0)}
		}
	}
	return nil
}

// At is line y's zoom.
func (s *LineScale) At(y int) float64 {
	if s == nil || y < 0 || y >= len(s.lines) {
		return 1
	}
	v := s.lines[y]
	if !(v > 0) || math.IsInf(v, 0) || math.IsNaN(v) {
		return 1
	}
	return v
}

// first is the first scaled column.
func (s *LineScale) first() int {
	if s == nil {
		return 0
	}
	return s.from
}

// row is line y's top in a grid at top y0 and its height for cells of cell.
func (s *LineScale) row(y int, y0 float64, cell CellSize) (top, height float64) {
	h := 0.0
	for i := 0; i < y; i++ {
		h += cell.Line*s.At(i) + s.room(i)
	}
	return y0 + h, cell.Line * s.At(y)
}

// prose is line y's prose placement (none: not a prose line).
func (s *LineScale) prose(y int) ProseLine {
	if s == nil || y < 0 || y >= len(s.prosed) {
		return ProseLine{}
	}
	return s.prosed[y]
}

// room is the room under line y, in points.
func (s *LineScale) room(y int) float64 {
	if s == nil || y < 0 || y >= len(s.below) {
		return 0
	}
	return s.below[y]
}

// lineScaleOf is a grid's zoom, room under its lines and prose lines; nil
// when every line is one cell of the grid's face with nothing under it.
func lineScaleOf(lines []float64, from int, below []float64, prose []ProseLine) *LineScale {
	ls := NewLineScale(lines, from)
	if !slices.ContainsFunc(prose, ProseLine.on) {
		prose = nil
	}
	if len(below) == 0 && prose == nil {
		return ls
	}
	if ls == nil {
		ls = &LineScale{lines: lines, from: max(from, 0)}
	}
	ls.below, ls.prosed = below, prose
	return ls
}

// textBelow is the room under each line of t's grid (Text.Below), in
// points, for nodes laid out width wide; nil without any.
func textBelow(m pointMetric, t Text, width float64) []float64 {
	if len(t.Below) == 0 {
		return nil
	}
	var room []float64
	for line, n := range t.Below {
		if line < 0 || n == nil {
			continue
		}
		_, h := measure[float64](m, n, width)
		if h.Value <= 0 {
			continue
		}
		for len(room) <= line {
			room = append(room, 0)
		}
		room[line] = h.Value
	}
	return room
}

// textBelowRects lays t's Below nodes out under their lines of the grid
// drawn in r (the text's grid rect, after any OffsetY shift).
func textBelowRects(m pointMetric, t Text, r rect[float64]) map[int]rect[float64] {
	cell := m.Cell(t.Face)
	x := cell.Column * float64(max(t.ScaleFrom, 0))
	width := max(r.W-x, 0)
	ls := lineScaleOf(t.Scale, t.ScaleFrom, textBelow(m, t, width), nil)
	out := map[int]rect[float64]{}
	for line := range t.Below {
		if room := ls.room(line); room > 0 {
			top, h := ls.row(line, r.Y, cell)
			out[line] = rect[float64]{X: r.X + x, Y: top + h, W: width, H: room}
		}
	}
	return out
}

// textGridRect is where t's grid is drawn for its node rect r: a fraction
// of a line higher when it is shifted (OffsetY), with a line more below.
func textGridRect(m pointMetric, t Text, r rect[float64]) rect[float64] {
	if t.shift() > 0 {
		cell := m.Cell(t.Face)
		r.Y -= t.shift() * cell.Line
		r.H += cell.Line
	}
	return r
}

// ImageOp draws an Image's Source in Rect (its content box) as Fit says.
type ImageOp struct {
	Rect, Clip PointRect
	Source     image.Image
	Fit        ImageFit
	Round      bool // corners rounded as a Round box's
}

// LayerOp starts a logical overlay layer. A native backend lets an
// immediately following root BoxOp paint its own surface, preserving the
// page outside rounded corners; undecorated overlays clear their rectangle,
// unless SeeThrough (the overlay's root Box is color.Transparent), which
// leaves the page showing under the layer's content.
// Input/tooltip barriers are independent of this painting behavior.
type LayerOp struct {
	Rect       PointRect
	SeeThrough bool
}

// CaretOp is a further caret of a Text (Text.Carets): a GUI draws its
// blinking caret bar at Cell's left edge, clipped to Clip, alongside the
// primary caret.
type CaretOp struct{ Cell, Clip PointRect }

func (CaretOp) isOp() {}

func (BoxOp) isOp()       {}
func (TextOp) isOp()      {}
func (ImageOp) isOp()     {}
func (InputOp) isOp()     {}
func (IconOp) isOp()      {}
func (MeterOp) isOp()     {}
func (ScrollBarOp) isOp() {}
func (ControlOp) isOp()   {}
func (CellsOp) isOp()     {}
func (LayerOp) isOp()     {}

// Scene is a frame solved in points: its drawing operations, the rect of
// every ID'd node, its accessibility tree, and the paint-order hit list.
type Scene struct {
	Ops   []Op
	Rects map[string]PointRect
	// Access is the frame's accessibility tree, parents before their
	// children (see AccessNode); a GUI host exposes it to VoiceOver.
	Access []AccessNode
	hits   []hitOf[float64]
	tips   []tip
}

// tip is a node's tooltip over its visible area, in paint order; an empty
// text is an overlay layer, which hides the tips under it.
type tip struct {
	area PointRect
	text string
}

// TooltipAt is the tooltip of the innermost (last painted) node at (x, y)
// that has one, or "" — also under an overlay that has none of its own.
func (s Scene) TooltipAt(x, y float64) string {
	for i := len(s.tips) - 1; i >= 0; i-- {
		if a := s.tips[i].area; x >= a.X && x < a.X+a.W && y >= a.Y && y < a.Y+a.H {
			return s.tips[i].text
		}
	}
	return ""
}

// HitTest returns the ID and rect of the topmost ID'd node at (x, y), with
// the same rules as Composition.HitTest.
func (s Scene) HitTest(x, y float64) (string, PointRect) {
	var m pointMetric
	for i := len(s.hits) - 1; i >= 0; i-- {
		if h := s.hits[i]; containsOf[float64](m, h.area, x, y) {
			if h.id == "" {
				return "", PointRect{}
			}
			return h.id, PointRect(h.rect)
		}
	}
	return "", PointRect{}
}

// IDsAt returns the visible IDs at (x, y), innermost first. Unlike Rects,
// it respects Scroll clipping and stops at the topmost overlay layer,
// including an overlay area without an ID. Hosts use it to hover nested
// nodes together without highlighting content covered by a modal.
func (s Scene) IDsAt(x, y float64) []string {
	var ids []string
	var m pointMetric
	for i := len(s.hits) - 1; i >= 0; i-- {
		h := s.hits[i]
		if !containsOf[float64](m, h.area, x, y) {
			continue
		}
		if h.id == "" {
			break
		}
		ids = append(ids, h.id)
	}
	return ids
}

// LayoutScene solves root in a width×height-point frame with m. It runs the
// same walk as Compose — distribution, clipping, overlays, hit order — in
// points instead of cells.
func LayoutScene(root Node, width, height float64, m Metrics) Scene {
	if !(width > 0) || !(height > 0) {
		return Scene{Rects: map[string]PointRect{}}
	}
	pm := pointMetric{Metrics: m}
	p := &scenePainter{m: pm}
	s := solveTree[float64](pm, root, width, height, p)
	rects := make(map[string]PointRect, len(s.rects))
	for id, r := range s.rects {
		rects[id] = PointRect(r)
	}
	return Scene{Ops: p.ops, Rects: rects, Access: p.access.nodes, hits: s.hits, tips: p.tips}
}

// pointMetric is the metric for Metrics.
type pointMetric struct {
	Metrics
	measured *measureMemo[float64]
	// solving is this metric as the solve holds it, so that measuring a
	// leaf does not copy it to the heap for every generic call (see any).
	solving *pointMetric
}

// any is p as the interface the generic solver code takes.
func (p pointMetric) any() metric[float64] {
	if p.solving != nil {
		return p.solving
	}
	return p
}

func (p pointMetric) memo() *measureMemo[float64] { return p.measured }
func (p pointMetric) withMemo(memo *measureMemo[float64]) metric[float64] {
	p.measured = memo
	p.solving = &p
	return &p
}

func (p pointMetric) cols(n int) float64           { return float64(n) * p.Column }
func (p pointMetric) lines(n int) float64          { return float64(n) * p.Line }
func (p pointMetric) steps(n int) float64          { return float64(n) * p.Step }
func (p pointMetric) points(n int, _ bool) float64 { return float64(n) }
func (pointMetric) inCells(Size) (float64, bool)   { return 0, false }
func (p pointMetric) border() float64              { return p.Border }

// anchorGap is the space between an anchor and a bordered overlay's drawn
// border, in points.
const anchorGap = 3.0

// splitterGrip is how far past each side of a splitter's box a GUI's
// pointer still grabs it, in points.
const splitterGrip = 3.0

func (p pointMetric) grip() float64 { return splitterGrip }

func (p pointMetric) fine(v float64) float64 {
	if v != v || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func (p pointMetric) at(v float64, horizontal bool) float64 {
	if v != v || math.IsInf(v, 0) {
		return 0
	}
	if horizontal {
		return v * p.Column
	}
	return v * p.Line
}
func (p pointMetric) anchorPull() (x, y float64) {
	return p.Border / 2, max(p.Border/2-anchorGap, 0)
}
func (p pointMetric) token(t Token, _ bool) float64 { return tokenPoints(p.Sizes, t) }
func (pointMetric) add(a, b float64) float64        { return a + b }
func (pointMetric) sub(a, b float64) float64        { return a - b }
func (pointMetric) times(a float64, k int) float64  { return a * float64(k) }
func (pointMetric) half(a float64) float64          { return a / 2 }
func (pointMetric) one() float64                    { return 0 }
func (pointMetric) spread(rem float64, n int) (float64, int) {
	return rem / float64(n), 0
}
func (pointMetric) share(total, ratio float64) float64 {
	if total <= 0 || !(ratio > 0) {
		return 0
	}
	return total * min(ratio, 1)
}

// padding resolves a host's default component insets in points. A node
// whose box bleeds out past its rect (Box.Bleed) gives up as much of its
// side insets, so its content stays where it was drawn and its box
// reaches out.
func (p pointMetric) padding(n Node) sidesOf[float64] {
	s := p.insets(n)
	if bl := bleedOf[float64](p.any(), getBox(n)); bl > 0 {
		s.left, s.right = max(s.left-bl, 0), max(s.right-bl, 0)
	}
	return s
}

// insets is padding before a bleed takes its share.
func (p pointMetric) insets(n Node) sidesOf[float64] {
	if pp, ok := n.(interface {
		panePadding() bool
		paneSides() sides
	}); ok && pp.panePadding() {
		side := func(v int) float64 { // a side set explicitly, else one step
			return p.steps(max(v, 1))
		}
		set := pp.paneSides()
		return sidesOf[float64]{side(set.top), side(set.right), side(set.bottom), side(set.left)}
	}
	pad := getPadSides(n)
	s := sidesOf[float64]{p.steps(pad.top), p.steps(pad.right), p.steps(pad.bottom), p.steps(pad.left)}
	if !p.DefaultPadding || pad.any() {
		return s
	}
	if np, ok := n.(interface{ noPadding() bool }); ok && np.noPadding() {
		return s
	}
	in := p.Insets.orDefault()
	item := sidesOf[float64]{in.Vertical, in.Horizontal, in.Vertical, in.Horizontal}
	switch l := n.(type) {
	case Button:
		return item
	case Toggle:
		// Boxless: no bezel to stand in from, so its glyph starts at the
		// content edge the text above and below it starts at, and its
		// line is as tall as the glyph or the label.
		return s
	case Input:
		if l.Multiline && !l.Bare {
			// A text area's lines stand the room a single line has above
			// and below it in a field, at the field's side inset.
			v := p.controlRoom(l.Style)
			return sidesOf[float64]{v, in.Horizontal, v, in.Horizontal}
		}
		if !l.Bare {
			return item
		}
	case Row, Col, *Row, *Col:
		if it, ok := n.(interface{ itemPadding() bool }); ok && it.itemPadding() {
			return item
		}
		box := getBox(n)
		if box.Backdrop == nil && (box.hasBorder() || box.hasBackground()) {
			return sidesOf[float64]{in.Panel, in.Panel, in.Panel, in.Panel}
		}
	}
	return s
}

// controlRoom is the room above and below a single line of text in
// style in a control (ControlHeight tall), centered: what a text area
// keeps above its first line and below its last. Without a control
// height it is the vertical inset.
func (p pointMetric) controlRoom(style TextStyle) float64 {
	v := p.Insets.orDefault().Vertical
	if c := p.ControlHeight; c > 0 && !math.IsInf(c, 0) {
		_, line := p.text("M", style, 0)
		v = max((c-line)/2, v)
	}
	return v
}

func (p pointMetric) paddedContent(n Node, nb NodeBase, w, h float64) (sw, sh sized[float64]) {
	sw, sh = toSized[float64](p.any(), nb.W, true), toSized[float64](p.any(), nb.H, false)
	inset := insetsOf[float64](p.any(), n)
	if sw.Kind == SizeAuto {
		sw = sized[float64]{Kind: SizeContent, Value: w + horizOf[float64](p.any(), inset)}
	}
	if sh.Kind == SizeAuto {
		sh = sized[float64]{Kind: SizeContent, Value: h + vertOf[float64](p.any(), inset)}
	}
	return sw, sh
}

// controlContent keeps Auto controls large enough for their contents and
// the backend's shared minimum, without changing caller-sized axes.
func (p pointMetric) controlContent(n Node, nb NodeBase, width, height float64) (w, h sized[float64]) {
	w, h = p.paddedContent(n, nb, width, height)
	minimum := p.ControlHeight
	if nb.H.Kind == SizeAuto && minimum > 0 && !math.IsInf(minimum, 0) {
		h.Value = max(h.Value, minimum)
	}
	return w, h
}

// leaf measures the known leaves in points: text by the backend's font,
// inputs as one line (a multi-line one grows), and padding and borders in
// steps and strokes rather than cells. Other nodes report their Size, read
// as columns and lines.
func (p pointMetric) leaf(n Node, width float64) (w, h sized[float64]) {
	switch l := n.(type) {
	case Button:
		if !p.DefaultPadding && !(p.ControlHeight > 0 && !math.IsInf(p.ControlHeight, 0)) {
			return sizedOf[float64](p.any(), n)
		}
		tw, th := p.text(l.Label, l.Style, 0)
		if l.Icon != IconNone {
			tw, th = p.Line, p.Line
		}
		if l.chevron() != IconNone { // the chevron's slot: its side inset, then the chevron
			tw += p.insets(l).right + MenuChevronPoints
		}
		w, h = p.controlContent(n, l.NodeBase, tw, th)
		if l.Icon != IconNone && l.W.Kind == SizeAuto && l.H.Kind == SizeAuto {
			w.Value = h.Value
		}
		return w, h
	case Toggle:
		if !p.DefaultPadding && !(p.ControlHeight > 0 && !math.IsInf(p.ControlHeight, 0)) {
			return sizedOf[float64](p.any(), n)
		}
		iw, ih := ToggleIndicator(p.Sizes, l.Kind)
		var tw, th float64
		if l.Label != "" {
			tw, th = p.text(l.Label, l.Style, 0)
			tw += p.Step // a step between the glyph and its label
		}
		return p.paddedContent(n, l.NodeBase, iw+tw, max(th, ih))
	case Label:
		if l.Wrap {
			maxWidth := 0.0 // not known yet: unwrapped
			if width >= 0 {
				maxWidth = max(width-horizOf[float64](p.any(), insetsBase[float64](p.any(), l.NodeBase)), 1e-9)
			}
			tw, th := p.label(l, maxWidth)
			w, h = p.content(l.NodeBase, tw, th)
			if l.W.Kind == SizeAuto {
				w = growSized[float64]()
			}
			return w, h
		}
		tw, th := p.label(l, 0)
		for _, r := range l.reserved() {
			rw, _ := p.text(r.Text, r.Style, 0)
			tw = max(tw, rw)
		}
		return p.content(l.NodeBase, tw, th)
	case Text:
		cw, ch := measureString(l.String)
		return p.content(l.NodeBase, p.cols(cw), p.lines(ch))
	case Image:
		if pw, ph := l.pixels(); pw > 0 && ph > 0 {
			w, h = p.content(l.NodeBase, float64(pw), float64(ph))
			if ratio, hasAspect := l.aspectHeight(); hasAspect {
				if width >= 0 {
					inset := insetsOf[float64](p.any(), l)
					contentWidth := max(width-horizOf[float64](p.any(), inset), 0)
					h = sized[float64]{Kind: SizeContent, Value: contentWidth*ratio + vertOf[float64](p.any(), inset)}
				}
				h = capSized[float64](p.any(), l.H, h, false)
			}
			return w, h
		}
		// No picture: its text, drawn as a Label's.
		tw, th := p.label(l.label(), 0)
		return p.content(l.NodeBase, tw, th)
	case Icon:
		// Columns, not the GUI font: an icon lines up with the terminal.
		cw, ch := measureString(l.Style.Render(cased(l.Text, l.Style)))
		return p.content(l.NodeBase, p.cols(cw), p.lines(ch))
	case Meter:
		w, h = p.content(l.NodeBase, 0, p.Line)
		if l.W.Kind == SizeAuto {
			w = growSized[float64]()
		}
		return w, h
	case Input:
		height := p.Line
		if l.Bare && !l.Multiline { // its text alone: its own line, not the grid's
			_, height = p.text("M", l.Style, 0)
		}
		if !l.Bare && !l.Multiline && p.ControlHeight > 0 {
			_, textHeight := p.text("M", l.Style, 0)
			height = max(height, textHeight)
			w, h = p.controlContent(n, l.NodeBase, 0, height)
		} else {
			w, h = p.paddedContent(n, l.NodeBase, 0, height)
		}
		if l.W.Kind == SizeAuto {
			w = growSized[float64]()
		}
		if l.Multiline && l.H.Kind == SizeAuto {
			h = growSized[float64]()
		}
		if rows := l.H.Value; l.Multiline && !l.Bare && l.H.Kind == SizeFixed && rows >= 1 &&
			p.DefaultPadding && p.ControlHeight > 0 && !math.IsInf(p.ControlHeight, 0) {
			// H lines of text, as in a terminal, with a field's room above
			// the first and below the last: a field's height, and a line
			// more for each further one. (Lines of cells would leave the
			// last line cut short or the room below it larger.)
			_, pitch := p.text("M", l.Style, 0)
			h.Value = capSized[float64](p.any(), l.H, sized[float64]{Kind: SizeFixed, Value: float64(rows)*pitch + 2*p.controlRoom(l.Style)}, false).Value
		}
		return w, h
	}
	return sizedOf[float64](p.any(), n)
}

// content sizes a leaf whose Auto axes hold w×h of content inside its
// padding and border.
func (p pointMetric) content(nb NodeBase, w, h float64) (sw, sh sized[float64]) {
	sw, sh = toSized[float64](p.any(), nb.W, true), toSized[float64](p.any(), nb.H, false)
	inset := insetsBase[float64](p.any(), nb)
	if sw.Kind == SizeAuto {
		sw = sized[float64]{Kind: SizeContent, Value: w + horizOf[float64](p.any(), inset)}
	}
	if sh.Kind == SizeAuto {
		sh = sized[float64]{Kind: SizeContent, Value: h + vertOf[float64](p.any(), inset)}
	}
	return sw, sh
}

// label measures a Label's text (see text).
func (p pointMetric) label(l Label, maxWidth float64) (float64, float64) {
	if len(l.Runs) == 0 {
		return p.text(cased(l.Text, l.Style), l.Style, maxWidth)
	}
	if p.MeasureRuns != nil {
		return p.MeasureRuns(l.runs(), maxWidth)
	}
	if p.MeasureText != nil {
		return p.MeasureText(l.plain(), l.Style, maxWidth)
	}
	text := l.plain()
	if maxWidth > 0 {
		text = wrapCells(text, max(int(maxWidth/p.Column), 1))
	}
	w, h := measureString(l.styled(text))
	return p.cols(w), p.lines(h)
}

func (p pointMetric) text(text string, style TextStyle, maxWidth float64) (float64, float64) {
	if p.MeasureText != nil {
		return p.MeasureText(text, style, maxWidth)
	}
	if maxWidth > 0 {
		text = wrapCells(text, max(int(maxWidth/p.Column), 1))
	}
	w, h := measureString(style.Render(text))
	return p.cols(w), p.lines(h)
}

// scenePainter records a Scene's ops. Nodes wholly outside the visible
// region produce none.
type scenePainter struct {
	m         pointMetric
	ops       []Op
	tips      []tip
	access    accessTree
	id        string      // the node being painted's ID, for its BoxOp
	scale     []float64   // the Text being painted's per-line zoom (its CellsOp's)
	scaleFrom int         // and its first scaled column
	below     []float64   // and the room under its lines (Text.Below)
	prose     []ProseLine // and its prose lines (Text.Prose)
	wide      int         // and the columns its widest line takes, with prose lines (which may hold more than fit)
	// focus is, for each container being painted, whether its box is
	// Focused: controls inside a focused box draw no ring of their own.
	focus []bool
}

// inFocus reports whether a container being painted has a Focused box.
func (p *scenePainter) inFocus() bool {
	for _, f := range p.focus {
		if f {
			return true
		}
	}
	return false
}

// tooltip records n's tooltip over its visible area.
func (p *scenePainter) tooltip(n Node, r, clip rect[float64]) {
	if t, ok := n.(tooltipNode); ok && t.tooltip() != "" {
		p.tips = append(p.tips, tip{area: PointRect(intersectOf[float64](p.m, r, clip)), text: t.tooltip()})
	}
}

func (p *scenePainter) visible(r, clip rect[float64]) bool {
	v := intersectOf[float64](p.m, r, clip)
	return v.W > 0 && v.H > 0
}

func (p *scenePainter) content(n Node, r rect[float64]) PointRect {
	return PointRect(insetOf[float64](p.m, r, insetsOf[float64](p.m, n)))
}

func (p *scenePainter) box(r, clip rect[float64], b Box) {
	if bl := bleedOf[float64](p.m, b); bl > 0 {
		r.X, r.W = r.X-bl, r.W+2*bl
	}
	if in := b.InsetY; in > 0 && !math.IsInf(in, 1) {
		in = min(in, r.H/2)
		r.Y, r.H = r.Y+in, r.H-2*in
	}
	if in := b.InsetRight; in > 0 && !math.IsInf(in, 1) {
		r.W = max(r.W-in, 0)
	}
	if in := b.InsetX; in > 0 && !math.IsInf(in, 1) {
		in = min(in, r.W/2)
		r.X, r.W = r.X+in, r.W-2*in
	}
	if b.hasBorder() || b.hasBackground() || b.Fill != FillNone || b.Selected || b.Hover != nil || b.Interactive || b.Backdrop != nil || b.Resize != ResizeNone || b.ReportLeave || b.Edge != SideNone || b.Focused {
		p.ops = append(p.ops, BoxOp{Rect: PointRect(r), Clip: PointRect(clip), Box: b, ID: p.id})
	}
	if b.Wash != FillNone { // a second box of the same shape, drawn over the first
		p.ops = append(p.ops, BoxOp{Rect: PointRect(r), Clip: PointRect(clip), Box: Box{Fill: b.Wash, Round: b.Round, Flat: b.Flat, Tight: b.Tight, Pill: b.Pill}, ID: p.id})
	}
}

func (p *scenePainter) cells(r, clip rect[float64], face Face, render func(Rect) string) {
	c := p.m.Cell(face).Cells(PointRect(r))
	if c.W <= 0 || c.H <= 0 {
		return
	}
	c.W = max(c.W, p.wide) // a prose line's narrow letters: more columns than the rect's cells
	p.ops = append(p.ops, CellsOp{Rect: PointRect(r), Clip: PointRect(clip), Cols: c.W, Lines: c.H, Content: render(Rect{W: c.W, H: c.H}), Face: face, Scale: lineScaleOf(p.scale, p.scaleFrom, p.below, p.prose)})
}

// bands draws t's Bands behind its grid, drawn in r: each line range at
// the lines' real heights, clipped to the grid.
func (p *scenePainter) bands(t Text, r, clip rect[float64]) {
	if len(t.Bands) == 0 {
		return
	}
	cell := p.m.Cell(t.Face)
	lines := cell.Cells(PointRect(r)).H
	ls := lineScaleOf(p.scale, p.scaleFrom, p.below, nil)
	edge := func(y int) float64 { // line y's top; past the grid, whole lines on
		switch {
		case y <= 0:
			return r.Y + float64(y)*cell.Line
		case y >= lines:
			top, h := ls.row(lines-1, r.Y, cell)
			return top + h + ls.room(lines-1) + float64(y-lines)*cell.Line
		}
		top, _ := ls.row(y, r.Y, cell)
		return top
	}
	in := intersectOf[float64](p.m, r, clip)
	for _, b := range t.Bands {
		if b.To <= b.From || b.Fill == nil || b.To <= 0 || b.From >= lines {
			continue
		}
		top, bottom := edge(b.From)-max(b.Rise, 0), edge(b.To)
		if b.To-1 >= 0 && b.To-1 < lines { // the last line's own height, not the room under it
			t, h := ls.row(b.To-1, r.Y, cell)
			bottom = t + h
		}
		x := r.X + float64(max(b.Col, 0))*cell.Column - max(b.Pad, 0)
		box := rect[float64]{X: x, Y: top, W: r.X + r.W - x, H: bottom - top}
		if box.W <= 0 || box.H <= 0 || !p.visible(box, in) {
			continue
		}
		p.ops = append(p.ops, BoxOp{Rect: PointRect(box), Clip: PointRect(in), Box: Box{Background: b.Fill, Round: true}, ID: p.id})
	}
}

func (p *scenePainter) leaf(n Node, r, clip rect[float64]) []hitOf[float64] {
	if !p.visible(r, clip) {
		return nil
	}
	opsFrom := len(p.ops)
	defer func() { p.accessLeaf(n, r, clip, opsFrom) }()
	var hits []hitOf[float64]
	p.id = getID(n)
	p.tooltip(n, r, clip)
	control := func(op ControlOp, b Box) {
		p.box(r, clip, b)
		op.Rect, op.Clip = p.content(n, r), PointRect(clip)
		op.Focused = op.Focused && !p.inFocus() // the box around it is ringed
		if p.m.DefaultPadding && op.Kind != ControlSlider {
			op.Content, op.Rect = op.Rect, PointRect(r)
		}
		if bl := bleedOf[float64](p.m, b); bl > 0 { // the bezel reaches into the gutter
			op.Rect.X, op.Rect.W = op.Rect.X-bl, op.Rect.W+2*bl
		}
		p.ops = append(p.ops, op)
	}
	switch l := n.(type) {
	case Button:
		control(ControlOp{ID: l.ID, Kind: ControlButton, Label: l.Label, Icon: l.Icon, Style: l.Style, Default: l.Default, Disabled: l.Disabled, Focused: l.Focused, Plain: l.Plain}, l.box())
		if c := l.chevron(); c != IconNone {
			// The chevron has a slot of its own (MenuChevronPoints): its ink
			// ends where the label's inset begins on the right, and as much
			// room parts it from the label, so it sits centered between the
			// label and the edge. The label starts at its inset, as a
			// macOS pop-up button's does, however wide the button.
			op := p.ops[len(p.ops)-1].(ControlOp)
			in := op.Content
			if in == (PointRect{}) {
				in = op.Rect
			}
			gap := p.m.insets(l).right
			if !p.m.DefaultPadding {
				gap = p.m.Step
			}
			op.Content = in
			op.Chevron = c
			op.ChevronRect = PointRect{X: in.X + in.W - MenuChevronPoints, Y: in.Y, W: MenuChevronPoints, H: in.H}
			op.Content.W = max(in.W-MenuChevronPoints-gap, 0)
			if tw, _ := p.m.text(l.Label, l.Style, 0); tw < op.Content.W {
				op.Content.W = tw
			}
			p.ops[len(p.ops)-1] = op
		}
	case Toggle:
		kind := ControlCheckbox
		switch l.Kind {
		case ToggleSwitch:
			kind = ControlSwitch
		case ToggleRadio:
			kind = ControlRadio
		}
		control(ControlOp{ID: l.ID, Kind: kind, Label: l.Label, Style: l.Style, Checked: l.Checked, Disabled: l.Disabled, Focused: l.Focused}, l.box())
	case Slider:
		control(ControlOp{ID: l.ID, Kind: ControlSlider, Value: l.value(), Steps: max(l.Steps, 0), Fill: l.Fill, Disabled: l.Disabled, Focused: l.Focused}, l.box())
	case Label:
		p.box(r, clip, l.box())
		content := p.content(n, r)
		op := TextOp{Rect: content, Clip: PointRect(clip), Text: cased(l.Text, l.Style), Style: l.Style, Wrap: l.Wrap, Selectable: l.Selectable, Truncate: l.Truncate && !l.Wrap, KeepEnd: l.KeepEnd, ShowWhole: l.ShowWhole && l.Truncate && !l.Wrap, ID: l.ID, HoverFg: l.HoverFg, Align: l.Align}
		if len(l.Runs) > 0 {
			op.Text, op.Runs = l.plain(), l.runs()
			hits = p.runHits(l, content, clip)
		}
		p.ops = append(p.ops, op)
	case Rule:
		p.box(r, clip, l.box())
		in := p.content(n, r)
		line := rect[float64]{in.X, in.Y + math.Floor(in.H/2), in.W, min(in.H, 1)}
		p.box(line, clip, Box{Fill: FillPressed}) // a wash: seen on any surface
	case Meter:
		p.box(r, clip, l.box())
		p.ops = append(p.ops, MeterOp{Rect: p.content(n, r), Clip: PointRect(clip), Value: l.value(), Fill: l.Fill, Track: l.Track})
	case Image:
		p.box(r, clip, l.box())
		if l.Source == nil {
			p.ops = append(p.ops, TextOp{Rect: p.content(n, r), Clip: PointRect(clip), Text: l.Text, Style: l.label().Style, Wrap: true})
		} else {
			p.ops = append(p.ops, ImageOp{Rect: p.content(n, r), Clip: PointRect(clip), Source: l.Source, Fit: l.Fit, Round: l.box().Round})
		}
	case Icon:
		p.box(r, clip, l.box())
		p.ops = append(p.ops, IconOp{Rect: p.content(n, r), Clip: PointRect(clip), Name: l.Name, Text: l.Text, Style: l.Style, Animate: l.Animate})
	case ScrollBar:
		p.box(r, clip, l.box())
		start, length, show := l.fraction()
		p.ops = append(p.ops, ScrollBarOp{Rect: p.content(n, r), Clip: PointRect(clip), Start: start, Length: length, Show: show, Color: l.Color})
	case Input:
		field := PointRect{}
		if (p.m.DefaultPadding || l.reserve > 0) && !l.Bare {
			field = PointRect(r)
		}
		text := p.content(n, r)
		text.W = max(text.W-l.reserve, 0) // the Trailing controls' room
		p.box(r, clip, l.box())
		p.ops = append(p.ops, InputOp{
			ID: l.ID, Rect: text, Clip: PointRect(clip), Field: field,
			Value: l.Value, Caret: l.Caret, Placeholder: l.Placeholder, Focused: l.Focused, Style: l.Style,
			Multiline: l.Multiline, Wrap: l.Wrap, SelStart: l.SelStart, SelEnd: l.SelEnd, OffsetY: l.OffsetY, Bare: l.Bare, Clearable: l.Clearable,
		})
	case *Spacer:
		bg := l.bg
		if bg == nil {
			bg = l.Box.Background
		}
		p.box(r, clip, Box{Background: bg})
	default:
		before := len(p.ops)
		t, isText := n.(Text)
		cell := p.m.Cell(t.Face)
		if isText && t.shift() > 0 {
			// A fraction of a line higher, with a line more below, clipped
			// to the node.
			clip = intersectOf[float64](p.m, r, clip)
			r = textGridRect(p.m, t, r)
		}
		p.scale, p.scaleFrom, p.prose = t.Scale, t.ScaleFrom, t.Prose
		if isText && slices.ContainsFunc(t.Prose, ProseLine.on) {
			w, _ := measureString(t.String)
			p.wide = satAdd(w, t.insetSides().horiz())
		}
		if isText {
			p.below = textBelow(p.m, t, max(r.W-cell.Column*float64(max(t.ScaleFrom, 0)), 0))
		}
		if isText {
			p.bands(t, r, clip)
		}
		p.cells(r, clip, t.Face, n.Render)
		p.scale, p.scaleFrom, p.below, p.prose, p.wide = nil, 0, nil, nil, 0
		if isText && (t.Caret != nil || len(t.Carets) > 0) && len(p.ops) > before {
			op := p.ops[len(p.ops)-1].(CellsOp)
			grid := Rect{W: op.Cols, H: op.Lines}
			if x, y, ok := t.caret(grid); ok {
				op.Caret = &Caret{X: x, Y: y}
			}
			p.ops[len(p.ops)-1] = op
			for _, c := range t.Carets {
				if x, y, ok := t.place(c, grid); ok {
					at, _ := op.Cell(x, y, cell)
					p.ops = append(p.ops, CaretOp{Cell: at, Clip: PointRect(intersectOf[float64](p.m, r, clip))})
				}
			}
		}
	}
	return hits
}

func (p *scenePainter) runHits(l Label, content PointRect, clip rect[float64]) []hitOf[float64] {
	if l.Truncate && !l.Wrap {
		textWidth, _ := p.m.label(l, 0)
		if textWidth > content.W {
			return nil
		}
	}
	areas := map[string][]PointRect{}
	if p.m.RunRects != nil {
		areas = p.m.RunRects(l.runs(), content.W, l.Wrap, l.Align)
	} else {
		column, line := p.m.Column, p.m.Line
		if column <= 0 || math.IsNaN(column) {
			column = 1
		}
		if line <= 0 || math.IsNaN(line) {
			line = 1
		}
		cols := max(int(math.Floor(content.W/column)), 0)
		cellLabel := l
		cellLabel.NodeBase = NodeBase{}
		for _, h := range cellLabel.runCellHits(Rect{W: cols}, l.Align) {
			areas[h.id] = append(areas[h.id], PointRect{X: float64(h.rect.X) * column, Y: float64(h.rect.Y) * line, W: float64(h.rect.W) * column, H: float64(h.rect.H) * line})
		}
	}
	var hits []hitOf[float64]
	for id, rects := range areas {
		if id == "" {
			continue
		}
		for _, rr := range rects {
			full := rect[float64]{X: content.X + rr.X, Y: content.Y + rr.Y, W: rr.W, H: rr.H}
			area := intersectOf[float64](p.m, intersectOf[float64](p.m, full, rect[float64](content)), clip)
			if area.W > 0 && area.H > 0 {
				hits = append(hits, hitOf[float64]{id: id, rect: full, area: area})
			}
		}
	}
	return hits
}

// accessLeaf records leaf n in the accessibility tree; its ops start at
// index from.
func (p *scenePainter) accessLeaf(n Node, r, clip rect[float64], from int) {
	if !p.m.Access {
		return
	}
	var grid *CellsOp
	for _, op := range p.ops[from:] {
		if c, ok := op.(CellsOp); ok {
			grid = &c
			break
		}
	}
	p.access.leaf(n, PointRect(intersectOf[float64](p.m, r, clip)), grid)
}

func (p *scenePainter) exit(Node) {
	if n := len(p.focus); n > 0 {
		p.focus = p.focus[:n-1]
	}
	if p.m.Access {
		p.access.exit()
	}
}

func (p *scenePainter) chrome(n Node, r, clip rect[float64]) {
	p.focus = append(p.focus, getBox(n).Focused)
	if p.m.Access {
		p.access.enter(n, PointRect(intersectOf[float64](p.m, r, clip)))
	}
	if !p.visible(r, clip) {
		return
	}
	p.id = getID(n)
	p.tooltip(n, r, clip)
	if ch := getChrome(n); ch != nil {
		p.cells(r, clip, FaceCode, ch)
		return
	}
	p.box(r, clip, getBox(n))
}

func (p *scenePainter) layer(r rect[float64], seeThrough bool) {
	p.access.layer++
	p.ops = append(p.ops, LayerOp{Rect: PointRect(r), SeeThrough: seeThrough})
	p.tips = append(p.tips, tip{area: PointRect(r)})
}
