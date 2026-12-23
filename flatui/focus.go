package flatui

// FocusRing is app-owned focus index state for cycling among focusable regions.
// It owns no key policy; apps decide whether Tab, Shift-Tab, mouse, or another
// command calls Next, Prev, Select, or Point.
//
// Focus comes from the keyboard (Next, Prev, Select) or the pointer
// (Point): Ring reports whether the focused control draws its focus ring,
// which on a Mac it does only for keyboard focus — a clicked button,
// checkbox or slider shows none, while a text input (Focused) always shows
// its caret and ring.
type FocusRing struct {
	count   int
	index   int
	pointer bool // focus came from a click (Point)
}

// Point focuses index i, as a click on it does: Ring is false until the
// keyboard moves focus.
func (f *FocusRing) Point(i int) {
	f.Select(i)
	f.pointer = true
}

// Ring reports whether i is focused from the keyboard: whether its
// control draws a focus ring (a text input draws one whenever Focused).
func (f FocusRing) Ring(i int) bool { return f.Focused(i) && !f.pointer }

// SetCount sets the number of focusable regions, clamping the focused index.
func (f *FocusRing) SetCount(n int) {
	f.count = max(n, 0)
	f.clamp()
}

// Count is the number of focusable regions.
func (f FocusRing) Count() int { return f.count }

// Index is the focused index, or 0 when the ring is empty.
func (f FocusRing) Index() int { return f.index }

// Select focuses index i, clamped to the available region count.
func (f *FocusRing) Select(i int) {
	f.index, f.pointer = i, false
	f.clamp()
}

// Next moves focus forward, wrapping at the end.
func (f *FocusRing) Next() {
	f.pointer = false
	if f.count == 0 {
		f.index = 0
		return
	}
	f.index = (f.index + 1) % f.count
}

// Prev moves focus backward, wrapping at the beginning.
func (f *FocusRing) Prev() {
	f.pointer = false
	if f.count == 0 {
		f.index = 0
		return
	}
	f.index = (f.index - 1 + f.count) % f.count
}

// Focused reports whether i is the focused index.
func (f FocusRing) Focused(i int) bool {
	return f.count > 0 && f.index == i
}

func (f *FocusRing) clamp() {
	if f.count == 0 {
		f.index = 0
		return
	}
	f.index = min(max(f.index, 0), f.count-1)
}
