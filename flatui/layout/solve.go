package layout

import (
	"image/color"
	"maps"
	"math"
	"slices"
)

// The solver is generic over its length unit so the terminal (int cells) and
// a GUI (float64 points) share one implementation of the distribution,
// clipping, and hit-testing rules and cannot drift. The cell instantiation is
// what Compose and Solve run; it is pinned to the historical behavior by the
// solver corpus test.

// unit is a solver length: terminal cells or GUI points.
type unit interface{ ~int | ~float64 }

// metric turns the layout vocabulary into lengths (design units: sizes are
// columns and lines, Pad and Gap are spacing steps) and supplies the
// arithmetic, which saturates for cells and is exact for points.
type metric[T unit] interface {
	cols(n int) T  // a column count (widths)
	lines(n int) T // a line count (heights)
	steps(n int) T // spacing steps (Pad, Gap)
	// points is a Points size: exact in points, rounded up to cells.
	points(n int, horizontal bool) T
	// token is a SizeToken length.
	token(t Token, horizontal bool) T
	// inCells is a size's terminal length (Size.Cells); ok is false for a
	// GUI, or a size without one.
	inCells(s Size) (n T, ok bool)
	border() T // one border edge
	// anchorPull is how far a bordered overlay moves left and up toward
	// its anchor so its drawn border, not its band, sits by the anchor: a
	// GUI strokes a border in the middle of its band; cells draw it at the
	// edge (zero).
	anchorPull() (x, y T)
	// at is a NodeBase.At coordinate: v columns (horizontal) or lines,
	// exact in points, rounded down to cells; zero when not finite.
	at(v float64, horizontal bool) T
	// grip is how far a splitter's (Box.Resize) hit area reaches past each
	// side of its box across its axis: a GUI's hairline splitter stays easy
	// to grab; a cell is grabbable already (zero).
	grip() T
	// fine is a length in points where the backend has them (a window's
	// smooth scrolling), zero in cells.
	fine(p float64) T
	padding(n Node) sidesOf[T]

	add(a, b T) T
	sub(a, b T) T
	times(a T, k int) T
	share(total T, ratio float64) T
	half(a T) T
	// spread splits a distribution remainder over n grow children: each
	// gets per, and the first extra get one more unit.
	spread(rem T, n int) (per T, extra int)
	one() T

	// leaf reports a leaf's own size claims (not a known container's) when
	// laid out width wide; width < 0 means the width is not known yet. Only
	// a wrapping Label's or an aspect Image's height depends on it.
	leaf(n Node, width T) (w, h sized[T])

	// memo is the solve's measurement memo (nil outside a solve);
	// withMemo is the metric carrying memo.
	memo() *measureMemo[T]
	withMemo(memo *measureMemo[T]) metric[T]
}

// noWidth is the width passed when measuring before a width is known.
func noWidth[T unit]() T { return T(-1) }

// sized is a Size in solver units.
type sized[T unit] struct {
	Kind   SizeKind
	Value  T
	Weight float64
}

func toSized[T unit](m metric[T], s Size, horizontal bool) sized[T] {
	z := toSizedUncapped(m, s, horizontal)
	return capSized(m, s, z, horizontal)
}

// capSized caps an exact length (Fixed or Content) at s.Max points, which
// only the metric can read; Auto and Grow pass through. An aspect Image
// applies it to the height it derives for an Auto H.
func capSized[T unit](m metric[T], s Size, z sized[T], horizontal bool) sized[T] {
	if s.Max > 0 && (z.Kind == SizeFixed || z.Kind == SizeContent) {
		z.Value = min(z.Value, m.points(s.Max, horizontal))
	}
	return z
}

func toSizedUncapped[T unit](m metric[T], s Size, horizontal bool) sized[T] {
	if n, ok := m.inCells(s); ok {
		return sized[T]{Kind: SizeFixed, Value: n}
	}
	if s.Kind == SizePoints {
		return sized[T]{Kind: SizeFixed, Value: m.points(max(s.Value, 0), horizontal)}
	}
	if s.Kind == SizeSteps {
		return sized[T]{Kind: SizeFixed, Value: m.steps(max(s.Value, 0))}
	}
	if s.Kind == SizeToken {
		if s.Value <= 0 || s.Value >= int(tokenEnd) {
			return sized[T]{Kind: SizeAuto}
		}
		return sized[T]{Kind: SizeFixed, Value: m.token(Token(s.Value), horizontal)}
	}
	v := m.lines(s.Value)
	if horizontal {
		v = m.cols(s.Value)
	}
	return sized[T]{Kind: s.Kind, Value: v, Weight: s.Weight}
}

// bleedOf is how far b reaches past its node's rect left and right
// (Box.Bleed): none in a terminal.
func bleedOf[T unit](m metric[T], b Box) T {
	var zero T
	if b.Bleed == (Size{}) {
		return zero
	}
	if z := toSizedUncapped(m, b.Bleed.Cells(0), true); z.Kind == SizeFixed && z.Value > zero {
		return z.Value
	}
	return zero
}

func fromSized(s sized[int]) Size { return Size{Kind: s.Kind, Value: s.Value, Weight: s.Weight} }

// normalized gives malformed sizes the same deterministic fallbacks as
// normalizeSize (see there).
func (s sized[T]) normalized() sized[T] {
	switch s.Kind {
	case SizeAuto:
		return s
	case SizeFixed, SizeContent:
		s.Value = max(s.Value, 0)
		return s
	case SizeGrow:
		if s.Weight < 0 || math.IsNaN(s.Weight) || math.IsInf(s.Weight, 0) {
			s.Weight = 0
		}
		return s
	default:
		return sized[T]{Kind: SizeAuto}
	}
}

func growSized[T unit]() sized[T] { return sized[T]{Kind: SizeGrow, Weight: 1} }

// --- cell metric ---

// cells is the terminal metric: every unit is one cell, and arithmetic
// saturates so malformed caller geometry stays representable.
type cells struct{ measured *measureMemo[int] }

func (c cells) memo() *measureMemo[int] { return c.measured }
func (c cells) withMemo(memo *measureMemo[int]) metric[int] {
	c.measured = memo
	return c
}

func (cells) cols(n int) int { return n }
func (cells) inCells(s Size) (int, bool) {
	if s.hasCells {
		return s.cells, true
	}
	return 0, false
}
func (cells) lines(n int) int { return n }
func (cells) steps(n int) int { return n }
func (cells) points(n int, horizontal bool) int {
	per := PointsPerLine
	if horizontal {
		per = PointsPerColumn
	}
	return (n + per - 1) / per
}
func (c cells) token(t Token, horizontal bool) int {
	if !horizontal {
		return 1
	}
	return c.points(int(t.regularPoints()), true)
}
func (cells) border() int { return 1 }

func (cells) anchorPull() (x, y int) { return 0, 0 }
func (cells) at(v float64, _ bool) int {
	if v != v || math.IsInf(v, 0) {
		return 0
	}
	return int(max(min(math.Floor(v), float64(maxInt/2)), -float64(maxInt/2)))
}
func (cells) grip() int        { return 0 }
func (cells) fine(float64) int { return 0 }
func (cells) padding(n Node) sidesOf[int] {
	p := getPadSides(n)
	return sidesOf[int](p)
}
func (cells) add(a, b int) int {
	return satAdd(a, b)
}
func (cells) sub(a, b int) int { return satSub(a, b) }
func (cells) times(a, k int) int {
	if k <= 0 || a <= 0 {
		return 0
	}
	if a > maxInt/k {
		return maxInt
	}
	return a * k
}
func (cells) share(total int, ratio float64) int { return fractionOf(total, ratio) }
func (cells) half(a int) int                     { return a / 2 }
func (cells) spread(rem, n int) (int, int)       { return rem / n, rem % n }
func (cells) one() int                           { return 1 }
func (cells) leaf(n Node, width int) (w, h sized[int]) {
	nw, nh := n.Size()
	w, h = toSized[int](cells{}, nw, true), toSized[int](cells{}, nh, false)
	// A terminal-only length on H (Cells) is not Auto here, so Aspect leaves it.
	if img, ok := imageNode(n); ok && !img.H.hasCells {
		if ratio, hasAspect := img.aspectHeight(); hasAspect && width >= 0 {
			inset := insetsOf[int](cells{}, img)
			contentWidth := max(width-horizOf[int](cells{}, inset), 0)
			contentHeight := aspectCells(contentWidth, ratio)
			h = capSized(cells{}, img.H, sized[int]{Kind: SizeContent, Value: satAdd(contentHeight, vertOf[int](cells{}, inset))}, false)
		}
	}
	if l, ok := wrapping(n); ok {
		h = toSized[int](cells{}, l.wrapHeight(nh, width), false)
	}
	return w, h
}

func imageNode(n Node) (Image, bool) {
	switch img := n.(type) {
	case Image:
		return img, true
	case *Image:
		if img != nil {
			return *img, true
		}
	}
	return Image{}, false
}

// dependsOnWidth reports whether n's height can depend on its width: it is, or
// holds in its layout, a wrapping Label, an Image whose Aspect derives its
// height, or a Fit, whose width picks which of two trees it is. A container
// of a set height does not, whatever it holds. Only nodes that do are
// measured again once a width is known.
func dependsOnWidth(n Node) bool {
	switch c := n.(type) {
	case Label:
		return c.Wrap
	case Row:
		return !setsLength(c.H) && anyDependsOnWidth(c.Children)
	case Col:
		return !setsLength(c.H) && (c.Rows.count() > 0 || anyDependsOnWidth(c.Children)) // which rows do is known once they are built
	case Fit:
		return c.dependsOnWidth()
	case *Fit:
		return c != nil && c.dependsOnWidth()
	case Scroll:
		// Its height is the space it gets, unless MaxH asks for its child's.
		return !setsLength(c.H) && c.MaxH.Kind != SizeAuto && c.Child != nil && dependsOnWidth(c.Child)
	}
	if _, ok := wrapping(n); ok {
		return true
	}
	if img, ok := imageNode(n); ok {
		_, hasAspect := img.aspectHeight()
		return hasAspect
	}
	if sc, ok := n.(scroller); ok {
		child, _ := sc.scroll()
		return child != nil && dependsOnWidth(child)
	}
	if c, ok := n.(childContainer); ok {
		return anyDependsOnWidth(c.GetChildren())
	}
	return false
}

// dependsOnWidth: with two branches the choice itself does, even when
// neither branch's own height would.
func (f Fit) dependsOnWidth() bool {
	if f.Preferred != nil && f.Fallback != nil {
		return true
	}
	n := f.Preferred
	if n == nil {
		n = f.Fallback
	}
	return n != nil && dependsOnWidth(n)
}

// setsLength reports whether s decides an axis by itself, so what is inside
// is not measured for it. An unknown token counts as Auto (toSized).
func setsLength(s Size) bool {
	return s.Kind != SizeAuto && (s.Kind != SizeToken || s.Value > 0 && s.Value < int(tokenEnd))
}

// anyDependsOnWidth reports whether a non-overlay child depends on width.
func anyDependsOnWidth(children []Node) bool {
	for _, c := range children {
		if !isOverlay(c) && dependsOnWidth(c) {
			return true
		}
	}
	return false
}

// wrapping reports whether n is a Label that wraps.
func wrapping(n Node) (Label, bool) {
	switch l := n.(type) {
	case Label:
		return l, l.Wrap
	case *Label:
		if l != nil {
			return *l, l.Wrap
		}
	}
	return Label{}, false
}
func sizedOf[T unit](m metric[T], n Node) (w, h sized[T]) {
	sw, sh := n.Size()
	return toSized(m, sw, true), toSized(m, sh, false)
}

// --- geometry in solver units ---

type rect[T unit] struct{ X, Y, W, H T }

type sidesOf[T unit] struct{ top, right, bottom, left T }

func horizOf[T unit](m metric[T], s sidesOf[T]) T {
	return m.add(max(s.left, 0), max(s.right, 0))
}

func vertOf[T unit](m metric[T], s sidesOf[T]) T {
	return m.add(max(s.top, 0), max(s.bottom, 0))
}

func endOf[T unit](m metric[T], origin, size T) T { return m.add(origin, max(size, 0)) }

func insetOf[T unit](m metric[T], r rect[T], s sidesOf[T]) rect[T] {
	w, h := max(r.W, 0), max(r.H, 0)
	left := min(max(s.left, 0), w)
	right := min(max(s.right, 0), w-left)
	top := min(max(s.top, 0), h)
	bottom := min(max(s.bottom, 0), h-top)
	return rect[T]{m.add(r.X, left), m.add(r.Y, top), w - left - right, h - top - bottom}
}

func containsOf[T unit](m metric[T], r rect[T], x, y T) bool {
	return x >= r.X && x < endOf(m, r.X, r.W) && y >= r.Y && y < endOf(m, r.Y, r.H)
}

// intersectOf is Rect.Intersect in solver units (see there for the
// no-overlap convention).
func intersectOf[T unit](m metric[T], r, s rect[T]) rect[T] {
	x0 := max(r.X, s.X)
	y0 := max(r.Y, s.Y)
	x1 := min(endOf(m, r.X, r.W), endOf(m, s.X, s.W))
	y1 := min(endOf(m, r.Y, r.H), endOf(m, s.Y, s.H))
	if x0 > x1 {
		x0 = min(max(x1, s.X), endOf(m, s.X, s.W))
		x1 = x0
	}
	if y0 > y1 {
		y0 = min(max(y1, s.Y), endOf(m, s.Y, s.H))
		y1 = y0
	}
	return rect[T]{x0, y0, max(m.sub(x1, x0), 0), max(m.sub(y1, y0), 0)}
}

// --- node introspection in solver units ---

// insetsOf is a node's full per-side inset: padding steps plus the border.
func insetsOf[T unit](m metric[T], n Node) sidesOf[T] {
	s := m.padding(n)
	if getBox(n).hasBorder() {
		b := m.border()
		s = sidesOf[T]{m.add(s.top, b), m.add(s.right, b), m.add(s.bottom, b), m.add(s.left, b)}
	}
	return s
}

func insetsBase[T unit](m metric[T], nb NodeBase) sidesOf[T] {
	return insetsFrom(m, nb.padSides(), nb.box())
}

func insetsFrom[T unit](m metric[T], p sides, box Box) sidesOf[T] {
	s := sidesOf[T]{m.steps(p.top), m.steps(p.right), m.steps(p.bottom), m.steps(p.left)}
	if box.hasBorder() {
		b := m.border()
		s = sidesOf[T]{m.add(s.top, b), m.add(s.right, b), m.add(s.bottom, b), m.add(s.left, b)}
	}
	return s
}

// intrinsic is a node's size claims in solver units before its width is
// known. Known containers are measured here, in the metric's units; every
// other node reports through the metric's leaf rule.
func intrinsic[T unit](m metric[T], n Node) (w, h sized[T]) { return measure(m, n, noWidth[T]()) }

// measure is intrinsic for a node laid out width wide (width < 0: not
// known): heights that depend on width — wrapped text, an aspect Image —
// are measured at it.
func measure[T unit](m metric[T], n Node, width T) (w, h sized[T]) {
	switch c := n.(type) {
	case Fit:
		if child := fittedChild(m, c, width); child != nil {
			return measure(m, child, width)
		}
		return sized[T]{}, sized[T]{}
	case *Fit:
		if c != nil {
			if child := fittedChild(m, *c, width); child != nil {
				return measure(m, child, width)
			}
		}
		return sized[T]{}, sized[T]{}
	case Row:
		return measureContainer(m, n, &c.NodeBase, listed{children: c.Children}, true, width)
	case *Row:
		if c != nil {
			return measureContainer(m, n, &c.NodeBase, listed{children: c.Children}, true, width)
		}
	case Col:
		return measureContainer(m, n, &c.NodeBase, c.listed(), false, width)
	case *Col:
		if c != nil {
			return measureContainer(m, n, &c.NodeBase, c.listed(), false, width)
		}
	case Scroll:
		return measureScroll(m, c, width)
	case *Scroll:
		if c != nil {
			return measureScroll(m, *c, width)
		}
	}
	return m.leaf(n, width)
}

// measureContainer is Row/Col sizing: on an Auto axis, prefer measured
// content; if there is none but a child grows on that axis, grow. nb is n's.
func measureContainer[T unit](m metric[T], n Node, nb *NodeBase, children listed, horizontal bool, width T) (w, h sized[T]) {
	w, h = toSized(m, nb.W, true), toSized(m, nb.H, false)
	if w.Kind != SizeAuto && h.Kind != SizeAuto {
		return w, h
	}
	inset := insetsOf(m, n)
	if w.Kind == SizeFixed {
		width = w.Value
	}
	if width >= 0 {
		width = max(m.sub(width, horizOf(m, inset)), 0)
	}
	mainSize, crossSize, mainGrow, crossGrow := measureChildrenOf(m, children, horizontal, m.steps(max(nb.Gap, 0)), width)
	mainInset, crossInset := horizOf(m, inset), vertOf(m, inset)
	mainAxis, crossAxis := &w, &h
	if !horizontal {
		mainInset, crossInset = crossInset, mainInset
		mainAxis, crossAxis = &h, &w
	}
	if mainAxis.Kind == SizeAuto {
		if mainSize > 0 {
			*mainAxis = sized[T]{Kind: SizeContent, Value: m.add(mainSize, mainInset)}
		} else if mainGrow {
			*mainAxis = growSized[T]()
		}
	}
	if crossAxis.Kind == SizeAuto {
		if crossSize > 0 {
			*crossAxis = sized[T]{Kind: SizeContent, Value: m.add(crossSize, crossInset)}
		} else if crossGrow {
			*crossAxis = growSized[T]()
		}
	}
	return w, h
}

// measureChildrenOf sums main-axis claims (with gaps) and takes the largest
// cross-axis claim, reporting whether any child grows on either axis. With
// a known inner width, heights are measured at the width each child gets:
// a Col's children get its width, a Row's the widths it distributes.
func measureChildrenOf[T unit](m metric[T], children listed, horizontal bool, gap, width T) (main, cross T, mainGrow, crossGrow bool) {
	if children.len() == 0 {
		return
	}
	l := listOf(m, children)
	for _, got := range l.sums {
		if got.horizontal == horizontal && got.gap == gap && got.width == width {
			return got.main, got.cross, got.mainGrow, got.crossGrow
		}
	}
	defer func() {
		l.sums = append(l.sums, childrenSize[T]{horizontal, gap, width, main, cross, mainGrow, crossGrow})
	}()
	gap = max(gap, 0)
	var rowWidths []T
	if horizontal && width >= 0 && l.anyTall() {
		rowWidths = distribute(m, l, true, gap, width, noWidth[T]())
	}
	for i := range l.flow {
		mn, cr := l.claims(m, i, horizontal, width)
		if rowWidths != nil {
			cr = l.heightAt(m, i, rowWidths[i]).normalized()
		}
		if mn.Kind == SizeFixed || mn.Kind == SizeContent {
			main = m.add(main, mn.Value)
		}
		if mn.Kind == SizeGrow {
			mainGrow = true
		}
		if i > 0 {
			main = m.add(main, gap)
		}
		if cr.Kind == SizeGrow {
			crossGrow = true
		}
		if (cr.Kind == SizeFixed || cr.Kind == SizeContent) && cr.Value > cross {
			cross = cr.Value
		}
	}
	if l.rows != nil { // not every row was measured across: they fill the width
		cross, crossGrow = 0, true
	}
	return
}

// measureMemo remembers, for one solve, what each list of children measured
// to, so a node is measured once per width it is asked at: not again by its
// parent's distribution and placement, nor once per path through its
// ancestors (which measure their children for every width they try). The key
// is the list itself: the same backing array and length are the same
// children, and measuring them is a pure function of them and the width.
type measureMemo[T unit] struct {
	lists map[listKey]*childList[T]
	// Lists and their sizes are cut from blocks, which live as long as the
	// solve.
	freeLists []childList[T]
	freeSizes []childSize[T]
}

type listKey struct {
	first *Node
	n     int
	rows  *Rows
}

// listed is what a container lays out: its children, then a Col's Rows.
type listed struct {
	children []Node
	rows     *Rows // nil: none
}

// len counts every child and row.
func (c listed) len() int { return len(c.children) + c.rows.count() }

// listedIn is container n's.
func listedIn(n childContainer) listed {
	switch c := n.(type) {
	case Col:
		return c.listed()
	case *Col:
		return c.listed()
	}
	return listed{children: n.GetChildren()}
}

func newMeasureMemo[T unit]() *measureMemo[T] {
	return &measureMemo[T]{lists: map[listKey]*childList[T]{}}
}

// childList is a container's children and what they measured to.
type childList[T unit] struct {
	flow  []Node         // the children without overlays, which take no room; then rows, nil until built
	sizes []childSize[T] // flow's
	rows  *Rows
	first int // rows' first index in flow
	sums  []childrenSize[T]
	bears answer // whether any child bearsInside or carries an ID
}

// childSize is one child's measurements, each made when first asked for.
type childSize[T unit] struct {
	w, h     sized[T] // its claims before its width is known
	at       T        // the last width its height was measured at (atH)
	atH      sized[T]
	measured bool
	atOK     bool
	tall     answer // dependsOnWidth
}

// childrenSize is a list's sum along an axis at a gap and a width.
type childrenSize[T unit] struct {
	horizontal          bool
	gap, width          T
	main, cross         T
	mainGrow, crossGrow bool
}

// answer is a yes or no worked out when first asked.
type answer uint8

const (
	unasked answer = iota
	no
	yes
)

func answerOf(b bool) answer {
	if b {
		return yes
	}
	return no
}

// listOf is the entry of what in the solve's memo; outside a solve, a new one.
func listOf[T unit](m metric[T], what listed) *childList[T] {
	mm := m.memo()
	if mm == nil {
		mm = &measureMemo[T]{}
	}
	key := listKey{n: len(what.children), rows: what.rows}
	if key.n > 0 {
		key.first = &what.children[0]
	}
	if l, ok := mm.lists[key]; ok {
		return l
	}
	flow := nonOverlayChildren(what.children)
	first := len(flow)
	if rows := what.rows.count(); rows > 0 {
		flow = append(make([]Node, 0, first+rows), flow...)[:first+rows]
	}
	n := len(flow)
	if len(mm.freeLists) == 0 {
		mm.freeLists = make([]childList[T], 32)
	}
	l := &mm.freeLists[0]
	mm.freeLists = mm.freeLists[1:]
	if n > len(mm.freeSizes) {
		mm.freeSizes = make([]childSize[T], max(n, 64))
	}
	l.flow, l.sizes, l.rows, l.first = flow, mm.freeSizes[:n:n], what.rows, first
	mm.freeSizes = mm.freeSizes[n:]
	if mm.lists != nil {
		mm.lists[key] = l
	}
	return l
}

// node is child i, a row built when first asked for.
func (l *childList[T]) node(i int) Node {
	if l.flow[i] == nil && i >= l.first && l.rows != nil {
		l.flow[i] = l.rows.build(i - l.first)
	}
	return l.flow[i]
}

// setHeight is the height Rows gives child i; ok is false for a child that
// has to be measured for it.
func (l *childList[T]) setHeight(m metric[T], i int) (h sized[T], ok bool) {
	if i < l.first || l.rows == nil || l.rows.Height == nil {
		return h, false
	}
	h = toSized(m, l.rows.Height(i-l.first), false)
	return h, h.normalized().Kind != SizeAuto
}

// claims is child i's claim along the container's axis, for the cross
// width cross in a column (< 0: not known), and its claim across.
func (l *childList[T]) claims(m metric[T], i int, horizontal bool, cross T) (main, across sized[T]) {
	if h, ok := l.setHeight(m, i); ok {
		return h.normalized(), growSized[T]() // a row not built fills the width
	}
	w, h := l.size(m, i)
	if horizontal {
		return w.normalized(), h.normalized()
	}
	if cross >= 0 {
		h = l.heightAt(m, i, crossOf(w, cross))
	}
	return h.normalized(), w.normalized()
}

// size is child i's intrinsic size claims.
func (l *childList[T]) size(m metric[T], i int) (w, h sized[T]) {
	c := &l.sizes[i]
	if !c.measured {
		c.w, c.h = intrinsic(m, l.node(i))
		c.measured = true
	}
	return c.w, c.h
}

// heightAt is child i's height claim laid out width wide.
func (l *childList[T]) heightAt(m metric[T], i int, width T) sized[T] {
	if !l.tall(i) {
		_, h := l.size(m, i)
		return h
	}
	c := &l.sizes[i]
	if !c.atOK || c.at != width {
		_, h := measure(m, l.node(i), width)
		c.at, c.atH, c.atOK = width, h, true
	}
	return c.atH
}

// tall reports whether child i's height depends on its width.
func (l *childList[T]) tall(i int) bool {
	c := &l.sizes[i]
	if c.tall == unasked {
		c.tall = answerOf(dependsOnWidth(l.node(i)))
	}
	return c.tall == yes
}

func (l *childList[T]) anyTall() bool {
	for i := range l.flow {
		if l.tall(i) {
			return true
		}
	}
	return false
}

// measureScroll: an Auto width measures the child's; an Auto height grows
// (a Scroll exists to be smaller than its content).
func measureScroll[T unit](m metric[T], s Scroll, width T) (w, h sized[T]) {
	w, h = toSized(m, s.W, true), toSized(m, s.H, false)
	if w.Kind == SizeAuto && s.Child != nil && !isOverlay(s.Child) {
		cw, _ := intrinsic(m, s.Child)
		switch cw = cw.normalized(); cw.Kind {
		case SizeFixed, SizeContent:
			w = sized[T]{Kind: SizeContent, Value: m.add(cw.Value, horizOf(m, insetsBase(m, s.NodeBase)))}
		case SizeGrow:
			w = growSized[T]()
		}
	}
	if h.Kind == SizeAuto {
		h = growSized[T]()
		if limit := toSized(m, s.MaxH, false); s.Child != nil && !isOverlay(s.Child) && (limit.Kind == SizeFixed || limit.Kind == SizeContent) {
			inset := insetsBase(m, s.NodeBase)
			if w.Kind == SizeFixed {
				width = w.Value
			}
			if width >= 0 {
				width = max(m.sub(width, horizOf(m, inset)), 0)
			}
			if _, ch := measure(m, s.Child, width); ch.Kind == SizeFixed || ch.Kind == SizeContent {
				h = sized[T]{Kind: SizeContent, Value: min(m.add(ch.Value, vertOf(m, inset)), limit.Value)}
			}
		}
	}
	return w, h
}

// --- distribution ---

// distribute computes main-axis sizes for children in avail, with gap
// between them: fixed and content claims first (in order, until avail runs
// out), then grow children share the remainder by weight.
func distribute[T unit](m metric[T], l *childList[T], horizontal bool, gap, avail, cross T) []T {
	n := len(l.flow)
	if n == 0 {
		return nil
	}
	gap, avail = max(gap, 0), max(avail, 0)
	if n > 1 {
		if total := m.times(gap, n-1); total > avail {
			avail = 0
		} else {
			avail -= total
		}
	}

	sizes := make([]sized[T], n)
	var fixedSum T
	growSum, maxGrow := 0.0, 0.0
	growCount := 0
	for i := range l.flow {
		sizes[i], _ = l.claims(m, i, horizontal, cross)
		switch sizes[i].Kind {
		case SizeFixed, SizeContent:
			fixedSum = m.add(fixedSum, sizes[i].Value)
		case SizeGrow:
			growSum += sizes[i].Weight
			maxGrow = max(maxGrow, sizes[i].Weight)
			growCount++
		}
	}
	if horizontal && fixedSum > avail {
		for i, c := range l.flow {
			fallback := fitFallback(c)
			if fallback == nil || (sizes[i].Kind != SizeFixed && sizes[i].Kind != SizeContent) {
				continue
			}
			fw, _ := intrinsic(m, fallback)
			fw = fw.normalized()
			if (fw.Kind == SizeFixed || fw.Kind == SizeContent) && fw.Value < sizes[i].Value {
				fixedSum -= sizes[i].Value
				sizes[i] = fw
				fixedSum = m.add(fixedSum, fw.Value)
			}
		}
	}

	// Grow children whose weights sum to zero share equally.
	equalGrow := growCount > 0 && growSum == 0
	if equalGrow {
		growSum = float64(growCount)
	}
	fixedBudget := min(fixedSum, avail)
	remaining := avail - fixedBudget
	// Finite weights can still overflow their sum; normalize by the largest.
	useScaledGrow := math.IsInf(growSum, 0)
	if useScaledGrow {
		growSum = 0
		for _, s := range sizes {
			if s.Kind == SizeGrow && maxGrow > 0 {
				growSum += s.Weight / maxGrow
			}
		}
	}

	result := make([]T, n)
	var growUsed, fixedUsed T
	for i, s := range sizes {
		switch s.Kind {
		case SizeFixed, SizeContent:
			claim := s.Value
			if fixedUsed >= fixedBudget {
				claim = 0
			} else {
				claim = min(claim, fixedBudget-fixedUsed)
			}
			result[i] = claim
			fixedUsed += claim
		case SizeGrow:
			w := s.Weight
			if equalGrow {
				w = 1
			}
			if useScaledGrow && maxGrow > 0 {
				w /= maxGrow
			}
			if growSum > 0 && remaining > 0 {
				result[i] = m.share(remaining, w/growSum)
			}
			growUsed = min(remaining, m.add(growUsed, result[i]))
		}
	}

	// Hand out what rounding left over in one pass (cells) — never one unit
	// at a time, which with a huge avail would effectively never finish.
	if rem := remaining - growUsed; rem > 0 && growCount > 0 {
		per, extra := m.spread(rem, growCount)
		for i, s := range sizes {
			if s.Kind != SizeGrow {
				continue
			}
			result[i] = m.add(result[i], per)
			if extra > 0 {
				result[i] = m.add(result[i], m.one())
				extra--
			}
		}
	}
	return result
}

func fitFallback(n Node) Node {
	switch f := n.(type) {
	case Fit:
		return f.Fallback
	case *Fit:
		if f != nil {
			return f.Fallback
		}
	}
	return nil
}

// crossOf is a child's cross-axis length: Fixed pins, everything else
// stretches to fill.
// alignedCross is a child's cross size of avail under align: crossOf when
// stretching, else its Fixed or content size (all of avail when it grows).
func alignedCross[T unit](align Align, s sized[T], avail T) T {
	if align == AlignStretch {
		return crossOf(s, avail)
	}
	s = s.normalized()
	avail = max(avail, 0)
	if (s.Kind == SizeFixed || s.Kind == SizeContent) && s.Value < avail {
		return s.Value
	}
	return avail
}

// crossOffset is where a child of cross size size starts in avail.
func crossOffset[T unit](m metric[T], align Align, size, avail T) T {
	switch align {
	case AlignCenter:
		return m.half(m.sub(avail, size))
	case AlignEnd:
		return m.sub(avail, size)
	}
	var zero T
	return zero
}

func crossOf[T unit](s sized[T], avail T) T {
	s = s.normalized()
	avail = max(avail, 0)
	if s.Kind == SizeFixed && s.Value < avail {
		return s.Value
	}
	return avail
}

// layerLength maps an overlay's one-axis size into the viewport: Fixed and
// Content are exact (clamped), Auto fills, Grow is a fraction of the
// viewport (Weight >= 1 fills).
// layerLength is an overlay's length on one axis: Fixed and Content are
// exact up to the frame's viewport; Grow (a fraction below 1) and Auto
// share fill, the frame's or, for an overlay placed At its anchor, the
// anchor's.
func layerLength[T unit](m metric[T], s sized[T], fill, viewport T) T {
	s = s.normalized()
	viewport = max(viewport, 0)
	fill = min(max(fill, 0), viewport)
	switch s.Kind {
	case SizeFixed, SizeContent:
		return min(s.Value, viewport)
	case SizeGrow:
		if s.Weight >= 1 {
			return fill
		}
		return m.share(fill, s.Weight)
	default:
		return fill
	}
}

// centeredOf is an overlay's layer centered on the frame vpW×vpH, its Grow
// and Auto lengths sharing fillW×fillH (see layerLength).
func centeredOf[T unit](m metric[T], n Node, fillW, fillH, vpW, vpH T) rect[T] {
	w, _ := intrinsic(m, n)
	lw := layerLength(m, w, fillW, vpW)
	_, h := measure(m, n, lw)
	lh := layerLength(m, h, fillH, vpH)
	return rect[T]{m.half(vpW - lw), m.half(vpH - lh), lw, lh}
}

// anchoredOf places a layer of r's size just below anchor, left-aligned to
// it — above it when there is no room below — and inside the frame.
func anchoredOf[T unit](r, anchor rect[T], vpW, vpH, pullX, pullY T) rect[T] {
	r.X = min(max(anchor.X-pullX, 0), max(vpW-r.W, 0))
	r.Y = anchor.Y + anchor.H - pullY
	if r.Y+r.H > vpH && anchor.Y-r.H+pullY >= 0 {
		r.Y = anchor.Y - r.H + pullY
	}
	r.Y = min(max(r.Y, 0), max(vpH-r.H, 0))
	return r
}

// besideOf places a layer of r's size beside anchor, top-aligned to it:
// on its right, on its left when only that side has room, else on the
// side with more; inside the frame. pull moves a bordered layer's band
// over the anchor's edge, so its drawn border keeps a band's half apart.
func besideOf[T unit](r, anchor rect[T], vpW, vpH, pull T) rect[T] {
	right, left := anchor.X+anchor.W-pull, anchor.X-r.W+pull
	r.X = right
	if roomR, roomL := vpW-(anchor.X+anchor.W), anchor.X; right+r.W > vpW && (left >= 0 || roomL > roomR) {
		r.X = left
	}
	r.X = min(max(r.X, 0), max(vpW-r.W, 0))
	r.Y = min(max(anchor.Y, 0), max(vpH-r.H, 0))
	return r
}

// overOf places a layer of r's size over anchor: centered on it across,
// its top pull above the anchor's, inside the frame.
func overOf[T unit](m metric[T], r, anchor rect[T], vpW, vpH, pull T) rect[T] {
	r.X = m.sub(m.add(anchor.X, m.half(anchor.W)), m.half(r.W))
	r.X = min(max(r.X, 0), max(vpW-r.W, 0))
	r.Y = min(max(anchor.Y-pull, 0), max(vpH-r.H, 0))
	return r
}

// placedOf places a layer of r's size with its top-left at (x, y), inside
// the frame.
func placedOf[T unit](r rect[T], x, y, vpW, vpH T) rect[T] {
	r.X = min(max(x, 0), max(vpW-r.W, 0))
	r.Y = min(max(y, 0), max(vpH-r.H, 0))
	return r
}

// seeThrough reports an overlay whose root Box is explicitly
// color.Transparent: its layer is not cleared, so the page shows through.
func seeThrough(o Node) bool { return getBox(o).Background == color.Transparent }

// clampScrollOf is ClampScroll in solver units.
func clampScrollOf[T unit](m metric[T], offset, viewport, content T) T {
	return min(max(offset, 0), max(m.sub(max(content, 0), max(viewport, 0)), 0))
}

// scrollContentOf is the height a Scroll's child is laid out at for a
// window viewport tall: Fixed exactly, Content at least the window,
// Grow/Auto the window.
func scrollContentOf[T unit](h sized[T], viewport T) T {
	switch h = h.normalized(); h.Kind {
	case SizeFixed:
		return h.Value
	case SizeContent:
		return max(h.Value, viewport)
	default:
		return viewport
	}
}

// --- the walk ---

// painter receives what the walk decides, in paint order. The cell painter
// composes a terminal frame; geometry-only solves pass none.
type painter[T unit] interface {
	leaf(n Node, r, clip rect[T]) []hitOf[T]
	chrome(n Node, r, clip rect[T])
	// exit follows a container's children (chrome came before them).
	exit(n Node)
	// layer starts an overlay layer at r: cleared, unless seeThrough.
	layer(r rect[T], seeThrough bool)
}

type hitOf[T unit] struct {
	id         string
	rect, area rect[T]
}

type dupOf[T unit] struct {
	id          string
	first, dupe rect[T]
}

type solver[T unit] struct {
	m     metric[T]
	paint painter[T] // nil: geometry only
	rects map[string]rect[T]
	first map[string]rect[T] // where an ID that repeats was first
	dups  []dupOf[T]
	hits  []hitOf[T]
	// grips are the widened hit areas of the current layer's splitters,
	// appended to hits when the layer ends so they win over the panes
	// beside them (and stay under any later overlay layer).
	grips []hitOf[T]
	// overlays are collected only from branches the solve actually chose.
	overlays []Node
	// clip is the visible region: the frame, narrowed by each enclosing
	// Scroll's window. Painting and hit areas are confined to it.
	clip rect[T]
}

// solveTree runs the single solve(+paint) walk over root in a frame w×h:
// the base pass, then each overlay layer centered on the frame.
func solveTree[T unit](m metric[T], root Node, w, h T, p painter[T]) *solver[T] {
	frame := rect[T]{0, 0, w, h}
	m = m.withMemo(newMeasureMemo[T]())
	s := &solver[T]{m: m, paint: p, rects: map[string]rect[T]{}, clip: frame}
	// An overlay root is resolved only at its centered layer rect, never once
	// as a frame-sized base node.
	if isOverlay(root) {
		s.overlays = append(s.overlays, root)
	} else {
		s.walk(root, frame)
		s.flushGrips()
	}
	overlays := s.overlays
	s.overlays = nil
	for _, o := range overlays {
		s.walkOverlay(o, w, h)
	}
	return s
}

func (s *solver[T]) walkOverlay(o Node, w, h T) {
	m := s.m
	r := centeredOf(m, o, w, h, w, h)
	a, anchored := s.rects[getAnchor(o)]
	switch at := getAt(o); {
	case at != nil:
		origin := rect[T]{W: w, H: h}
		if anchored {
			origin = a
			r = centeredOf(m, o, a.W, a.H, w, h) // Grow and Auto fill the anchor
		}
		r = placedOf(r, m.add(origin.X, m.at(at.X, true)), m.add(origin.Y, m.at(at.Y, false)), w, h)
	case anchored && getBeside(o):
		var px T
		if getBox(o).hasBorder() {
			px, _ = m.anchorPull()
		}
		r = besideOf(r, a, w, h, px)
	case anchored && getOver(o):
		var py T
		if getBox(o).hasBorder() {
			py, _ = m.anchorPull() // the band's half: its stroke on the anchor's top
		}
		r = overOf(m, r, a, w, h, py)
	case anchored:
		var px, py T
		if getBox(o).hasBorder() {
			px, py = m.anchorPull()
		}
		r = anchoredOf(r, a, w, h, px, py)
	}
	if s.paint != nil {
		s.paint.layer(r, seeThrough(o))
	}
	// The layer is a hit barrier: above everything painted before it, below
	// its own nodes.
	s.hits = append(s.hits, hitOf[T]{rect: r, area: intersectOf(m, r, s.clip)})
	s.walk(o, r)
	s.flushGrips()
	nested := s.overlays
	s.overlays = nil
	for _, child := range nested {
		s.walkOverlay(child, w, h)
	}
}

// walkBelow lays a Text's Below nodes out under their lines, clipped to
// the Text, in a GUI (points); a terminal's grid has no room for them.
func (s *solver[T]) walkBelow(n Node, r rect[T]) {
	t, ok := n.(Text)
	if !ok || len(t.Below) == 0 {
		return
	}
	mp, ok := any(s.m).(*pointMetric)
	if !ok {
		return
	}
	pm := *mp
	pr := any(r).(rect[float64])
	clip := s.clip
	s.clip = intersectOf(s.m, r, clip)
	rects := textBelowRects(pm, t, textGridRect(pm, t, pr))
	for _, line := range slices.Sorted(maps.Keys(rects)) { // in line order, as painted
		s.walk(t.Below[line], any(rects[line]).(rect[T]))
	}
	s.clip = clip
}

func (s *solver[T]) flushGrips() {
	s.hits = append(s.hits, s.grips...)
	s.grips = s.grips[:0]
}

// walk distributes rects top-down, records every ID'd node's rect and hit
// area, and hands leaves and container chrome to the painter. Containers are
// never Render'd here, so Row/Col may delegate their Render back to Compose.
func (s *solver[T]) walk(n Node, r rect[T]) {
	m := s.m
	if id := getID(n); id != "" {
		if prev, dup := s.rects[id]; dup {
			first, again := s.first[id]
			if !again {
				if s.first == nil {
					s.first = map[string]rect[T]{}
				}
				first = prev
				s.first[id] = first
			}
			s.dups = append(s.dups, dupOf[T]{id, first, r})
		}
		s.rects[id] = r
		hit := r
		if b := bleedOf(m, getBox(n)); b > 0 { // the box reaches past the rect: so does the pointer
			hit.X, hit.W = m.sub(r.X, b), m.add(r.W, m.add(b, b))
		}
		if area := intersectOf(m, hit, s.clip); area.W > 0 && area.H > 0 {
			s.hits = append(s.hits, hitOf[T]{id: id, rect: r, area: area})
		}
		if g := m.grip(); g > 0 {
			// Only the strips past the box's edges: inside it, the box's own
			// hit (under its children) keeps a draggable bar's controls
			// clickable.
			var strips [2]rect[T]
			switch getBox(n).Resize {
			case ResizeColumns:
				strips = [2]rect[T]{{m.sub(r.X, g), r.Y, g, r.H}, {m.add(r.X, r.W), r.Y, g, r.H}}
			case ResizeRows:
				strips = [2]rect[T]{{r.X, m.sub(r.Y, g), r.W, g}, {r.X, m.add(r.Y, r.H), r.W, g}}
			}
			if getBox(n).Resize != ResizeNone {
				for _, a := range strips {
					if area := intersectOf(m, a, s.clip); area.W > 0 && area.H > 0 {
						s.grips = append(s.grips, hitOf[T]{id: id, rect: r, area: area})
					}
				}
			}
		}
	}
	if !s.near(r) && !s.bearsInside(n) {
		return // scrolled out of view, and nothing in it is asked for by name
	}
	if fit, ok := n.(Fit); ok {
		child := fittedChild(m, fit, r.W)
		if child != nil {
			if isOverlay(child) {
				s.overlays = append(s.overlays, child)
			} else {
				s.walk(child, r)
			}
		}
		return
	}
	if fit, ok := n.(*Fit); ok {
		if fit != nil {
			child := fittedChild(m, *fit, r.W)
			if child != nil {
				if isOverlay(child) {
					s.overlays = append(s.overlays, child)
				} else {
					s.walk(child, r)
				}
			}
		}
		return
	}

	if sc, ok := n.(scroller); ok {
		s.walkScroll(n, sc, r)
		return
	}

	container, isContainer := n.(childContainer)
	if !isContainer {
		in, trailing := n.(Input)
		var row Node
		var at rect[T]
		if trailing {
			if row = in.trailingRow(); row != nil {
				var reserve T
				at, reserve = trailingOf(m, in, row, r)
				in.reserve = float64(reserve)
				n = in
			}
		}
		if s.paint != nil {
			s.hits = append(s.hits, s.paint.leaf(n, r, s.clip)...)
		}
		s.walkBelow(n, r)
		if row != nil { // after the field: above it, for drawing and clicks
			s.walk(row, intersectOf(m, at, r))
		}
		return
	}
	if s.paint != nil {
		s.paint.chrome(n, r, s.clip)
		defer s.paint.exit(n)
	}
	all := listedIn(container)
	list := listOf(m, all)
	if len(list.flow) == 0 {
		for _, child := range all.children {
			if isOverlay(child) {
				s.overlays = append(s.overlays, child)
			}
		}
		return
	}
	horizontal := container.IsHorizontal()
	inner := insetOf(m, r, insetsOf[T](m, n))
	avail := inner.H
	pos := inner.Y
	if horizontal {
		avail, pos = inner.W, inner.X
	}
	gap := m.steps(getGap(n))
	cross := inner.W
	if horizontal {
		cross = noWidth[T]()
	}
	mainSizes := distribute(m, list, horizontal, gap, avail, cross)
	innerEnd := endOf(m, pos, avail)
	align := getAlign(n)
	place := func(i int) {
		c := list.node(i)
		if isOverlay(c) { // one of Rows, whose place was already kept
			s.overlays = append(s.overlays, c)
			return
		}
		cw, ch := list.size(m, i)
		var cr rect[T]
		if horizontal {
			if align != AlignStretch {
				// Height for the width it got: a wrapping Label inside
				// takes the lines it wraps to, as the row's own height does.
				ch = list.heightAt(m, i, mainSizes[i])
			}
			size := alignedCross(align, ch, inner.H)
			cr = rect[T]{pos, m.add(inner.Y, crossOffset(m, align, size, inner.H)), mainSizes[i], size}
		} else {
			size := alignedCross(align, cw, inner.W)
			cr = rect[T]{m.add(inner.X, crossOffset(m, align, size, inner.W)), pos, size, mainSizes[i]}
		}
		// Fixed/Content children are not shrunk by distribution; clamp so an
		// overflowing row/col cannot place a child past its parent.
		s.walk(c, intersectOf(m, cr, inner))
	}
	next := func(i int) { pos = min(innerEnd, m.add(pos, m.add(mainSizes[i], gap))) }
	i := 0
	for _, c := range all.children {
		if isOverlay(c) {
			s.overlays = append(s.overlays, c)
			continue
		}
		place(i)
		next(i)
		i++
	}
	if list.rows == nil {
		return
	}
	// Rows out of view are passed over unbuilt.
	keep := slices.Clone(list.rows.Keep)
	slices.Sort(keep)
	for ; i < len(list.flow); i++ {
		for len(keep) > 0 && keep[0] < i-list.first {
			keep = keep[1:]
		}
		kept := len(keep) > 0 && keep[0] == i-list.first
		if kept || s.near(rect[T]{inner.X, pos, inner.W, mainSizes[i]}) {
			place(i)
		}
		next(i)
	}
}

// near reports whether r is in view or touches it, within a grip's reach: a
// splitter just out of view can still be grabbed in it.
func (s *solver[T]) near(r rect[T]) bool {
	m, c, g := s.m, s.clip, s.m.grip()
	return m.add(endOf(m, r.X, r.W), g) >= c.X && r.X <= m.add(endOf(m, c.X, c.W), g) &&
		m.add(endOf(m, r.Y, r.H), g) >= c.Y && r.Y <= m.add(endOf(m, c.Y, c.H), g)
}

// bearsInside reports whether something inside n matters even where n is
// clipped away: a node with an ID, whose rect is reported wherever it is,
// or an overlay, which is laid out on a layer of its own.
func (s *solver[T]) bearsInside(n Node) bool {
	bears := func(c Node) bool { return c != nil && (isOverlay(c) || getID(c) != "" || s.bearsInside(c)) }
	switch c := n.(type) {
	case Label, Button, Toggle, Icon, Rule: // the common leaves
		return false
	case Text:
		for _, below := range c.Below {
			if bears(below) {
				return true
			}
		}
		return false
	case Input:
		return c.ID != "" || slices.ContainsFunc(c.Trailing, bears) // CaretIn reaches it out of view
	case Fit:
		return bears(c.Preferred) || bears(c.Fallback)
	case *Fit:
		return c != nil && (bears(c.Preferred) || bears(c.Fallback))
	}
	if sc, ok := n.(scroller); ok {
		child, _ := sc.scroll()
		return bears(child)
	}
	c, ok := n.(childContainer)
	if !ok {
		return false
	}
	all := listedIn(c)
	if all.len() == 0 {
		return false
	}
	l := listOf(s.m, all)
	if l.bears == unasked {
		l.bears = answerOf(all.rows != nil && len(all.rows.Keep) > 0 || slices.ContainsFunc(all.children, bears))
	}
	return l.bears == yes
}

// walkScroll lays a Scroll's child out at its natural height (and, with
// ScrollX, width) behind the
// Scroll's inner box and walks it with the clip narrowed to that box.
func (s *solver[T]) walkScroll(n Node, sc scroller, r rect[T]) {
	m := s.m
	if s.paint != nil {
		s.paint.chrome(n, r, s.clip)
		defer s.paint.exit(n)
	}
	child, offset := sc.scroll()
	if child == nil {
		return
	}
	if isOverlay(child) {
		s.overlays = append(s.overlays, child)
		return
	}
	inner := insetOf(m, r, insetsOf[T](m, n))
	cw, _ := intrinsic(m, child)
	contentW, left := crossOf(cw, inner.W), T(0)
	if offX, ok := sc.across(); ok {
		contentW = scrollContentOf(cw, inner.W)
		left = clampScrollOf(m, m.cols(offX), inner.W, contentW)
	}
	_, ch := measure(m, child, contentW)
	contentH := scrollContentOf(ch, inner.H)
	start := m.lines(offset)
	if unit := toSized(m, sc.scrollUnit(), false); unit.Kind == SizeFixed || unit.Kind == SizeContent {
		start = m.times(unit.Value, offset)
	}
	off := clampScrollOf(m, m.add(start, m.fine(sc.scrollPoints())), inner.H, contentH)
	cr := rect[T]{m.sub(inner.X, left), m.sub(inner.Y, off), contentW, contentH}

	saved := s.clip
	s.clip = intersectOf(m, saved, inner)
	s.walk(child, cr)
	s.clip = saved
}

// trailingInset is how far, in points, an Input's Trailing controls sit
// inside its outline (a terminal's field has none).
const trailingInset = 3

// trailingOf is where the Trailing controls (row) of in, solved at r, go:
// at the field's trailing edge, inside its outline, as wide as they are;
// and reserve, how much of the content box's width the text gives up for
// them, a gap included.
func trailingOf[T unit](m metric[T], in Input, row Node, r rect[T]) (at rect[T], reserve T) {
	w, _ := intrinsic(m, row)
	w = w.normalized()
	var width T
	if w.Kind == SizeFixed || w.Kind == SizeContent {
		width = min(w.Value, r.W)
	}
	inset := m.fine(trailingInset)
	at = rect[T]{m.sub(m.sub(endOf(m, r.X, r.W), inset), width), m.add(r.Y, inset), width, m.sub(r.H, m.times(inset, 2))}
	inner := insetOf(m, r, insetsOf[T](m, in))
	textEnd := m.sub(at.X, m.steps(1))
	reserve = max(m.sub(endOf(m, inner.X, inner.W), textEnd), 0)
	return at, reserve
}
