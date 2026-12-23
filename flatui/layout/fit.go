package layout

// Fit uses Preferred when its measured width fits the space it gets, and
// Fallback otherwise. A points backend measures text in its active font; a
// cell backend measures it in cells. Measure can supply a different tree for
// that choice when the rendered Preferred has flexible children. Put IDs on
// the nodes in each branch.
type Fit struct {
	// Preferred is used when its measured width fits.
	Preferred Node
	// Fallback is used when Preferred is too wide. A nil fallback keeps Preferred.
	Fallback Node
	// Measure, when set, supplies the tree whose measured width decides
	// whether Preferred fits. Preferred remains the tree that is laid out.
	// This is useful when the rendered tree has flexible children that should
	// expand after the choice is made.
	Measure Node
	// MinWidth, when set, is the least width Preferred needs besides its
	// measured one: the width a Preferred that grows (and so has no
	// measured width) fits in, or one below which a truncated Preferred is
	// not worth showing. Points(80).Cells(10) says it for both backends.
	MinWidth Size
}

func (f Fit) Size() (Size, Size) {
	n := f.Preferred
	if n == nil {
		n = f.Fallback
	}
	if n == nil {
		return Size{}, Size{}
	}
	return n.Size()
}

func (f Fit) Render(r Rect) string {
	n := fittedChild(cells{}, f, r.W)
	if n == nil {
		return ""
	}
	return n.Render(r)
}

func fittedChild[T unit](m metric[T], f Fit, width T) Node {
	if f.Preferred == nil {
		return f.Fallback
	}
	if f.Fallback == nil || width < 0 {
		return f.Preferred
	}
	if f.MinWidth.Kind != SizeAuto && toSized(m, f.MinWidth, true).Value > width {
		return f.Fallback
	}
	measured := f.Measure
	if measured == nil {
		measured = f.Preferred
	}
	w, _ := measure(m, measured, noWidth[T]())
	switch w = w.normalized(); w.Kind {
	case SizeFixed, SizeContent:
		if w.Value <= width {
			return f.Preferred
		}
	case SizeGrow:
		if f.MinWidth.Kind != SizeAuto {
			return f.Preferred
		}
	}
	return f.Fallback
}
