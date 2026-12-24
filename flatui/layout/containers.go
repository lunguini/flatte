package layout

// Row lays children out horizontally (main axis = width).
// Embed NodeBase for geometry. Children participate in distribution
// via their Size() constraints. Align places them vertically.
type Row struct {
	NodeBase
	Children []Node
	Align    Align
}

// Align is how a container places its children across its main axis: a
// Row's vertically, a Col's horizontally. A child with a Fixed or content
// size keeps it, and the rest of the space goes before it (AlignEnd),
// around it (AlignCenter), or after it (AlignStart). AlignStretch, the
// default, keeps Fixed sizes at the start and stretches the rest; a Grow
// child fills the space under every Align.
type Align int

const (
	AlignStretch Align = iota
	AlignStart
	AlignCenter
	AlignEnd
)

// Size declares the row's claims: explicit W/H as set, and on an Auto axis
// the measured content of its children (or Grow(1) when the only claim on
// that axis is a growing child).
func (r Row) Size() (Size, Size) {
	w, h := intrinsic[int](cells{}, r)
	return fromSized(w), fromSized(h)
}

// Render composes the row into a self-contained block sized to rect. It
// delegates to the single walk via SolveAndCompose (using rect's dimensions at
// a local origin) so container distribution, chrome, clipping, and overlay
// compositing all follow one code path. Only the childless case takes the
// direct fillBox path — which also prevents the walk (whose leaf branch would
// otherwise Render a container) from recursing.
func (r Row) Render(rect Rect) string {
	if len(r.Children) == 0 {
		if r.Chrome != nil {
			return r.Chrome(rect)
		}
		return fillBox("", rect, r.padSides(), r.box())
	}
	frame, _ := SolveAndCompose(r, rect.W, rect.H)
	return frame
}

// Introspection for Solve and overlay pass.
func (r Row) GetChildren() []Node { return r.Children }
func (r Row) IsHorizontal() bool  { return true }
func (r Row) GetGap() int         { return r.Gap }
func (r Row) GetAlign() Align     { return r.Align }

// Col lays children out vertically (main axis = height). Align places
// them horizontally. Rows, when set, are more children after Children,
// built only when they are in view: a long page's.
type Col struct {
	NodeBase
	Children []Node
	Align    Align
	Rows     *Rows
}

// Rows are a Col's children by index, for a long page in a Scroll: Row(i)
// is called only for the rows in view, and the result is what the same
// nodes in Children would show, down to the scroll position and the Col's
// own height.
//
//	layout.Scroll{OffsetY: s.scroll, Child: layout.Col{
//		Children: []layout.Node{header},
//		Rows: &layout.Rows{
//			Count:  len(s.files),
//			Height: func(int) layout.Size { return layout.Points(24).Cells(1) },
//			Row:    func(i int) layout.Node { return fileRow(s.files[i]) },
//		},
//	}}
//
// Height is row i's height, asked of every row each frame, so it should
// only look at state. It is the row's H (which it replaces), known without
// building it. Auto says it is not known (wrapped text): that row is built
// and measured every frame, in view or not, as no guess at it can keep the
// rows below in place. A nil Height is Auto for every row.
//
// The Col fills the width it gets unless W is set, as rows not built have
// no width to measure.
//
// A row out of view is not in the frame at all: it reports no rects, an
// Input in it takes no keys or drags, and an overlay in it does not show.
// Keep lists the rows (in any order) that are laid out wherever they are,
// as Children's are: the selected one, whose rect says how far to scroll to
// reveal it, one being dragged or edited, the headers a sticky one follows.
type Rows struct {
	Count  int
	Height func(i int) Size
	Row    func(i int) Node
	Keep   []int
}

func (r *Rows) count() int {
	if r == nil || r.Row == nil {
		return 0
	}
	return max(r.Count, 0)
}

// build is row i; a nil node is an empty one.
func (r *Rows) build(i int) Node {
	if n := r.Row(i); n != nil {
		return n
	}
	return Text{NodeBase: NodeBase{H: Fixed(0)}}
}

func (c Col) listed() listed {
	if c.Rows.count() == 0 {
		return listed{children: c.Children}
	}
	return listed{c.Children, c.Rows}
}

// Size declares the column's claims; see Row.Size.
func (c Col) Size() (Size, Size) {
	w, h := intrinsic[int](cells{}, c)
	return fromSized(w), fromSized(h)
}

// Render composes the column into a self-contained block sized to rect,
// delegating to the single walk via SolveAndCompose. See Row.Render for the
// rationale, including why the childless case stays on the direct path.
func (c Col) Render(rect Rect) string {
	if c.listed().len() == 0 {
		if c.Chrome != nil {
			return c.Chrome(rect)
		}
		return fillBox("", rect, c.padSides(), c.box())
	}
	frame, _ := SolveAndCompose(c, rect.W, rect.H)
	return frame
}

// GetChildren is every child, Rows built and all (layout itself builds only
// those in view).
func (c Col) GetChildren() []Node {
	n := c.Rows.count()
	if n == 0 {
		return c.Children
	}
	out := append(make([]Node, 0, len(c.Children)+n), c.Children...)
	for i := range n {
		out = append(out, c.Rows.build(i))
	}
	return out
}
func (c Col) IsHorizontal() bool { return false }
func (c Col) GetGap() int        { return c.Gap }
func (c Col) GetAlign() Align    { return c.Align }
