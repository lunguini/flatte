package flatui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

func char(r rune, mod flatte.Mod) flatte.KeyEvent {
	return flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r, Mod: mod}
}

func pressMod(target string, mod flatte.Mod) flatte.MouseEvent {
	return flatte.MouseEvent{Target: target, Button: flatte.MouseLeft, Action: flatte.MousePress, Mod: mod}
}

// A popover opened from a button closes on Esc and on a press outside,
// which (with its release) goes no further; presses on it are the app's.
func TestPopupDismissal(t *testing.T) {
	var p Popup
	if !p.Handle("open", pressOn("open", 1)) || !p.IsOpen() {
		t.Fatal("a press on the trigger did not open it")
	}
	p.Handle("open", flatte.MouseEvent{Target: "open", Button: flatte.MouseLeft, Action: flatte.MouseRelease})
	if p.Handle("open", pressOn("open:menu:row", 1)) {
		t.Fatal("took a press on its own rows")
	}
	if !p.Handle("open", wheelOn("page", 1)) || !p.IsOpen() {
		t.Fatal("the wheel outside should be taken, leaving it open")
	}
	if !p.Handle("open", pressOn("page", 1)) || p.IsOpen() {
		t.Fatal("a press outside should close it and be taken")
	}
	if !p.Handle("open", flatte.MouseEvent{Target: "page", Button: flatte.MouseLeft, Action: flatte.MouseRelease}) {
		t.Fatal("the dismissing press's release reached the page")
	}
	if p.Handle("open", pressOn("page", 1)) {
		t.Fatal("a closed popover took a press elsewhere")
	}
	p.Open()
	if !p.Handle("open", key(flatte.KeyEscape, 0)) || p.IsOpen() {
		t.Fatal("Esc did not close it")
	}
	if p.Handle("open", key(flatte.KeyEscape, 0)) {
		t.Fatal("a closed popover took Esc")
	}
	p.Open()
	p.Handle("open", flatte.FocusEvent{})
	if p.IsOpen() {
		t.Fatal("the window losing focus left it open")
	}
}

// segApp shows an inline select as a segmented control (or, narrow, its
// pop-up) over a radio group of another, with a button under them.
type segApp struct {
	seg, radio Select
	under      int
	rects      map[string]layout.Rect
}

func startSeg(t *testing.T, width int) *flatest.Driver[segApp] {
	t.Helper()
	s := &segApp{}
	for _, sel := range []*Select{&s.seg, &s.radio} {
		sel.SetOptions([]string{"Compact", "Regular", "Comfortable"})
		sel.SetInline(true)
	}
	d := flatest.StartWith(flatte.App[segApp]{State: s,
		Handle: func(s *segApp, ev flatte.Event, _ flatte.Effects[segApp]) {
			if l, ok := ev.(flatte.LayoutEvent); ok {
				s.rects = l.Rects
			}
			if s.seg.Handle("seg", ev) || s.radio.Handle("radio", ev) {
				return
			}
			if m, ok := ev.(flatte.MouseEvent); ok && m.Action == flatte.MousePress && m.Target == "under" {
				s.under++
			}
		},
		View: func(s *segApp, _ flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Root: layout.Col{Children: []layout.Node{
				s.seg.LayoutSegmented(kit.Segmented{ID: "seg"}),
				s.radio.LayoutRadios("radio", false, false),
				layout.Button{NodeBase: layout.NodeBase{ID: "under", W: layout.Fixed(width)}, Label: "Under"},
				layout.NewSpacer(),
			}}}
		},
	}, flatest.Options{Width: width, Height: 14})
	t.Cleanup(d.Close)
	return d
}

func pressAt(t *testing.T, rects map[string]layout.Rect, d interface {
	Send(flatte.Event) flatte.Frame
}, id string, dx int) {
	t.Helper()
	r, ok := rects[id]
	if !ok {
		t.Fatalf("%s is not shown", id)
	}
	for _, a := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
		d.Send(flatte.MouseEvent{X: r.X + dx, Y: r.Y + r.H/2, Button: flatte.MouseLeft, Action: a})
	}
}

// A segmented control and a radio group are inline selects: a click on a
// segment or radio chooses it, the arrows and Home/End step the choice,
// and Space leaves no hidden list open.
func TestInlineSelectSegmentsAndRadios(t *testing.T) {
	d := startSeg(t, 60)
	pressAt(t, d.State().rects, d, kit.OptionID("seg", 2), 1)
	pressAt(t, d.State().rects, d, kit.OptionID("radio", 1), 0)
	if s := d.State(); s.seg.Value() != "Comfortable" || s.radio.Value() != "Regular" {
		t.Fatalf("clicks chose %q and %q", s.seg.Value(), s.radio.Value())
	}
	sel := &d.State().seg
	for _, step := range []struct {
		k    flatte.Key
		want int
	}{{flatte.KeyLeft, 1}, {flatte.KeyUp, 0}, {flatte.KeyLeft, 0}, {flatte.KeyEnd, 2}, {flatte.KeyHome, 0}, {flatte.KeyDown, 1}} {
		if !sel.Handle("seg", key(step.k, 0)) || sel.Selected() != step.want {
			t.Fatalf("%v: chose %d, want %d", step.k, sel.Selected(), step.want)
		}
	}
	if sel.Handle("seg", char(' ', 0)) || sel.IsOpen() {
		t.Fatal("Space opened an inline select")
	}
	if !strings.Contains(flatest.CleanFrame(d.Frame().Content), "Regular") {
		t.Fatal("the segmented control is not shown")
	}
}

// Wide, the segments' track and the radio group carry their own IDs, not
// the select's: a press between options opens no hidden pop-up list, and
// letters no option starts with are the app's.
func TestInlineSelectFramesAreNoPopupButton(t *testing.T) {
	d := startSeg(t, 60)
	for _, id := range []string{"seg:track", "radio:group"} {
		if _, ok := d.State().rects[id]; !ok {
			t.Fatalf("%s is not laid out", id)
		}
		sel := &d.State().seg
		if id == "radio:group" {
			sel = &d.State().radio
		}
		owner := id[:strings.IndexByte(id, ':')]
		press := flatte.MouseEvent{Target: id, Button: flatte.MouseLeft, Action: flatte.MousePress}
		if sel.Handle(owner, press) || sel.IsOpen() {
			t.Fatalf("a press on %s opened the select", id)
		}
		if sel.Handle(owner, char('q', 0)) {
			t.Fatalf("%s took a letter no option starts with", owner)
		}
	}
}

// Narrow, the segmented control is a pop-up: a click opens it, a click
// outside closes it, a click on a row chooses.
func TestNarrowSegmentedIsAPopup(t *testing.T) {
	d := startSeg(t, 16)
	pressAt(t, d.State().rects, d, "seg", 1)
	if !d.State().seg.IsOpen() {
		t.Fatalf("a click did not open it:\n%s", flatest.CleanFrame(d.Frame().Content))
	}
	for _, a := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
		d.Send(flatte.MouseEvent{X: 15, Y: 13, Button: flatte.MouseLeft, Action: a}) // the empty frame under it all
	}
	if d.State().seg.IsOpen() {
		t.Fatal("a click outside left it open")
	}
	pressAt(t, d.State().rects, d, "seg", 1)
	pressAt(t, d.State().rects, d, kit.OptionID("seg", 2), 3)
	if s := d.State().seg; s.IsOpen() || s.Value() != "Comfortable" {
		t.Fatalf("row click: open %v value %q", s.IsOpen(), s.Value())
	}
}

// A disabled select, toggle or slider takes no input and draws disabled.
func TestDisabledControlsIgnoreInput(t *testing.T) {
	var s Select
	s.SetOptions([]string{"a", "b"})
	s.SetDisabled(true)
	for _, ev := range []flatte.Event{pressOn("pick", 1), key(flatte.KeyDown, 0), char('b', 0), key(flatte.KeyEnter, 0)} {
		if s.Handle("pick", ev) || s.IsOpen() || s.Selected() != 0 {
			t.Fatalf("disabled select took %+v", ev)
		}
	}
	if b, ok := s.Layout("pick", true).(layout.Button); !ok || !b.Disabled {
		t.Fatalf("disabled select drew %+v", s.Layout("pick", true))
	}
	tg := Toggle{Disabled: true}
	sl := Slider{Value: 0.5, Disabled: true}
	for _, ev := range []flatte.Event{char(' ', 0), pressOn("c", 1), key(flatte.KeyRight, 0), flatte.MouseEvent{Target: "c", HasValue: true, Value: 1}} {
		if tg.Handle("c", ev) || tg.Checked || sl.Handle("c", ev) || sl.Value != 0.5 {
			t.Fatalf("disabled toggle/slider took %+v", ev)
		}
	}
	if !tg.Layout("c", layout.ToggleCheckbox, "x", true).Disabled || tg.Layout("c", layout.ToggleCheckbox, "x", true).Focused {
		t.Fatal("a disabled toggle draws enabled or ringed")
	}
}

// A checkbox or switch flips on Space and a click; a slider steps with the
// arrows and Page keys, goes to its ends, and follows a window's drag.
func TestToggleAndSliderHandle(t *testing.T) {
	var tg Toggle
	if !tg.Handle("c", char(' ', 0)) || !tg.Checked || !tg.Handle("c", pressOn("c", 1)) || tg.Checked {
		t.Fatalf("Space then a click: %v", tg.Checked)
	}
	if tg.Handle("c", pressOn("other", 1)) || tg.Handle("c", key(flatte.KeyEnter, 0)) {
		t.Fatal("took a foreign press or Enter")
	}
	sl := Slider{Steps: 5, Value: 0.5}
	for _, step := range []struct {
		ev   flatte.Event
		want float64
	}{
		{key(flatte.KeyRight, 0), 0.75}, {key(flatte.KeyUp, 0), 1}, {key(flatte.KeyRight, 0), 1},
		{key(flatte.KeyPageDown, 0), 0.75}, {key(flatte.KeyHome, 0), 0}, {key(flatte.KeyEnd, 0), 1}, {key(flatte.KeyLeft, 0), 0.75},
		{flatte.MouseEvent{Target: "v", HasValue: true, Value: 0.25, Action: flatte.MouseMotion}, 0.25},
	} {
		if !sl.Handle("v", step.ev) || sl.Value != step.want {
			t.Fatalf("%+v: %v, want %v", step.ev, sl.Value, step.want)
		}
	}
	free := Slider{Value: 0.5}
	free.Handle("v", key(flatte.KeyPageUp, 0))
	if free.Value < 0.69 || free.Value > 0.71 {
		t.Fatalf("Page Up on a free slider: %v", free.Value)
	}
}

// Focus from a click shows no ring; focus from the keyboard does.
func TestFocusRingOnKeyboardFocusOnly(t *testing.T) {
	var f FocusRing
	f.SetCount(3)
	f.Point(1)
	if !f.Focused(1) || f.Ring(1) {
		t.Fatal("a click's focus should show no ring")
	}
	f.Next()
	if !f.Ring(2) {
		t.Fatal("Tab's focus should ring")
	}
	f.Point(0)
	f.Select(0)
	if !f.Ring(0) {
		t.Fatal("Select is the keyboard's")
	}
}

// A multiple list selects as a native one: a click picks one, ⇧-click a
// range, ⌘-click toggles, ⇧↓ extends, ⌘A all; the rows show the set;
// typing picks by Label.
func TestListSelectionSet(t *testing.T) {
	var l List
	l.SetCount(6)
	l.SetHeight(6)
	l.SetMultiple(true)
	names := []string{"alpha", "beta", "gamma", "delta", "bravo", "echo"}
	l.Label = func(i int) string { return names[i] }
	steps := []struct {
		ev   flatte.Event
		want []int
	}{
		{pressMod("l:1", 0), []int{1}},
		{pressMod("l:3", flatte.ModShift), []int{1, 2, 3}},
		{pressMod("l:5", flatte.ModSuper), []int{1, 2, 3, 5}},
		{pressMod("l:2", flatte.ModSuper), []int{1, 3, 5}},
		{key(flatte.KeyDown, flatte.ModShift), []int{2, 3}}, // from the anchor (2) to 3
		{key(flatte.KeyDown, 0), []int{4}},
		{char('a', flatte.ModSuper), []int{0, 1, 2, 3, 4, 5}},
		{char('b', 0), []int{1}},
		{char('b', 0), []int{4}},
	}
	for i, s := range steps {
		if !l.Handle("l", s.ev) || !slices.Equal(l.Selection(), s.want) {
			t.Fatalf("step %d %+v: %v, want %v", i, s.ev, l.Selection(), s.want)
		}
	}
	l.Handle("l", pressMod("l:0", flatte.ModShift))
	rows := l.Rows("l", func(int, bool) layout.Node { return layout.Label{} })
	var marked []int
	for i, c := range rows.Children {
		if c.(layout.Row).Box.Selected {
			marked = append(marked, i)
		}
	}
	if !slices.Equal(marked, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("rows marked %v", marked)
	}
	var single List
	single.SetCount(3)
	if single.Handle("l", char('a', flatte.ModSuper)) || single.Handle("l", char('x', 0)) {
		t.Fatal("a single list without labels took ⌘A or a letter")
	}
}

// A list's or viewport's scroll bar follows a press and a drag that
// began on it to the release, wherever the pointer goes.
func TestScrollBarDrag(t *testing.T) {
	var l List
	l.SetCount(100)
	l.SetHeight(10)
	bar := layout.Rect{X: 20, Y: 0, W: 1, H: 10}
	ev := func(a flatte.MouseAction, y int, target string) flatte.MouseEvent {
		return flatte.MouseEvent{Button: flatte.MouseLeft, Action: a, Y: y, Target: target, TargetRect: bar}
	}
	if !l.Handle("l", ev(flatte.MousePress, 9, "l:bar")) || l.Offset() != 90 {
		t.Fatalf("a press at the bottom: offset %d", l.Offset())
	}
	if !l.Handle("l", ev(flatte.MouseMotion, 0, "elsewhere")) || l.Offset() != 0 {
		t.Fatalf("a drag to the top: offset %d", l.Offset())
	}
	if !l.Handle("l", ev(flatte.MouseRelease, 0, "elsewhere")) || l.Handle("l", ev(flatte.MouseMotion, 9, "elsewhere")) {
		t.Fatal("the drag outlived its release")
	}
	if b := l.Bar("l"); b.ID != "l:bar" || b.Total != 100 || b.Visible != 10 {
		t.Fatalf("bar %+v", b)
	}
	var v Viewport
	v.SetLines(make([]string, 50))
	v.SetSize(10, 10)
	v.Handle("v", ev(flatte.MousePress, 9, "v:bar"))
	if v.Offset() != 40 || !v.AtBottom() {
		t.Fatalf("viewport bar press: offset %d", v.Offset())
	}
	v.Handle("v", ev(flatte.MouseRelease, 9, "v:bar"))
}

// Tabs: ←/→ and Home/End with focus, ⇧⌘[ ] and ⌃⇥ wrapping, a press on a
// tab; a paginator: ←/→, Page keys, Home/End.
func TestTabBarAndPaginatorHandle(t *testing.T) {
	tb := NewTabBar(TabItem{ID: "a", Label: "a"}, TabItem{ID: "b", Label: "b"}, TabItem{ID: "c", Label: "c"}).WithID("tabs")
	for i, s := range []struct {
		ev   flatte.Event
		want int
	}{
		{key(flatte.KeyRight, 0), 1}, {key(flatte.KeyEnd, 0), 2}, {key(flatte.KeyRight, 0), 2},
		{char(']', flatte.ModShift|flatte.ModSuper), 0}, {char('[', flatte.ModShift|flatte.ModSuper), 2},
		{key(flatte.KeyTab, flatte.ModCtrl), 0}, {key(flatte.KeyHome, 0), 0}, {pressOn("tabs:b", 1), 1},
	} {
		if !tb.Handle(s.ev) || tb.Active() != s.want {
			t.Fatalf("step %d: tab %d, want %d", i, tb.Active(), s.want)
		}
	}
	var p Paginator
	p.SetPageSize(10)
	p.SetTotal(45)
	for i, s := range []struct {
		k    flatte.Key
		want int
	}{{flatte.KeyRight, 1}, {flatte.KeyPageDown, 2}, {flatte.KeyEnd, 4}, {flatte.KeyLeft, 3}, {flatte.KeyHome, 0}} {
		if !p.Handle(key(s.k, 0)) || p.Page() != s.want {
			t.Fatalf("step %d: page %d, want %d", i, p.Page(), s.want)
		}
	}
}

// Type-to-select is a Mac's: the first item with the prefix, letters a
// second apart building it, the same letter again stepping, and a pause
// starting over.
func TestTypeAheadFirstMatchAndPause(t *testing.T) {
	at := time.Unix(0, 0)
	typeAheadNow = func() time.Time { return at }
	t.Cleanup(func() { typeAheadNow = time.Now })
	names := []string{"Sepia", "Light", "System", "Solar", "Dim"}
	label := func(i int) string { return names[i] }
	var b typeBuffer
	steps := []struct {
		r       rune
		pause   bool
		current int
		want    int
	}{
		{'s', false, 1, 0}, // the first from the top, not the next after Light
		{'s', false, 0, 2}, // the same letter again steps
		{'s', false, 2, 3},
		{'s', false, 3, 0}, // and wraps
		{'s', true, 3, 0},  // after a pause: the first again
		{'y', false, 0, 2}, // "sy"
		{'x', false, 2, -1},
		{'d', true, 2, 4},
	}
	for k, st := range steps {
		if st.pause {
			at = at.Add(typeAheadPause)
		} else {
			at = at.Add(typeAheadPause / 4)
		}
		if got := typeAhead(&b, st.r, st.current, len(names), label); got != st.want {
			t.Fatalf("step %d %q: %d, want %d", k, st.r, got, st.want)
		}
	}
}

// A terminal's drag on a slider follows the pointer off it, to the
// release, by the rect it was pressed in.
func TestSliderFollowsATerminalDrag(t *testing.T) {
	var s Slider
	rect := layout.Rect{X: 10, Y: 2, W: 11, H: 1}
	ev := func(a flatte.MouseAction, x int, target string) bool {
		return s.Handle("vol", flatte.MouseEvent{X: x, Y: 2, Button: flatte.MouseLeft, Action: a, Target: target, TargetRect: rect})
	}
	if !ev(flatte.MousePress, 10, "vol") || s.Value != 0 {
		t.Fatalf("a press at the start: %v", s.Value)
	}
	if !ev(flatte.MouseMotion, 40, "") || s.Value != 1 {
		t.Fatalf("a drag past the end: %v", s.Value)
	}
	if !ev(flatte.MouseRelease, 40, "") || ev(flatte.MouseMotion, 12, "") || s.Value != 1 {
		t.Fatalf("after the release: %v", s.Value)
	}
}

func TestClearSelectionWaitsForCommit(t *testing.T) {
	var s Select
	opts := []string{"One", "Two"}
	s.SetOptions(opts)
	s.Select(1)
	s.ClearSelection()
	s.SetOptions(opts)
	s.Open()
	if s.Highlighted() != 0 || s.Selected() != -1 || s.Value() != "" {
		t.Fatalf("open: %d / %d / %q", s.Highlighted(), s.Selected(), s.Value())
	}
	s.Handle("x", key(flatte.KeyEscape, 0))
	if s.Selected() != -1 {
		t.Fatal("cancel chose a value")
	}
	s.Open()
	s.Handle("x", key(flatte.KeyEnter, 0))
	if s.Selected() != 0 || s.Value() != "One" {
		t.Fatal("first option was not committed")
	}
}

func TestListShrinkClampsAnchor(t *testing.T) {
	var l List
	l.SetHeight(3)
	l.SetCount(8)
	l.SetMultiple(true)
	l.Select(7)
	l.SetCount(3)
	l.Handle("x", key(flatte.KeyUp, flatte.ModShift))
	l.SetCount(8)
	if got := l.Selection(); !slices.Equal(got, []int{1, 2}) {
		t.Fatal(got)
	}
	l.SetCount(0)
	l.Select(0)
	l.SetCount(4)
	if len(l.Selection()) != 0 {
		t.Fatal("empty list retained a selection")
	}
	l.Handle("x", pressMod("x:7", flatte.ModSuper))
	l.SetCount(8)
	if len(l.Selection()) != 0 {
		t.Fatal("stale click selected a missing row")
	}
}

func TestDisabledSegmentedBothWidths(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "Two"})
	s.SetDisabled(true)
	fit := s.LayoutSegmented(kit.Segmented{ID: "x", Focused: true}).(layout.Fit)
	row := fit.Preferred.(layout.Row)
	for _, n := range append(row.Children, fit.Fallback) {
		b := n.(layout.Button)
		if !b.Disabled || b.Focused || b.Box.Interactive || row.Box.Focused {
			t.Errorf("enabled or focused %q", b.ID)
		}
	}
}

func TestUnfocusedRowsKeepSelection(t *testing.T) {
	var l List
	l.SetCount(2)
	l.SetHeight(2)
	var table Table
	table.SetRows([][]string{{"one"}, {"two"}})
	table.SetHeight(2)
	var tree Tree
	tree.SetNodes([]TreeNode{{ID: "one"}, {ID: "two"}})
	tree.SetHeight(2)
	row := func(selected bool) layout.Node {
		if selected {
			return layout.Label{Text: "selected"}
		}
		return layout.Label{}
	}
	for _, inactive := range []bool{false, true} {
		l.Unfocused, table.Unfocused, tree.Unfocused = inactive, inactive, inactive
		for _, col := range []layout.Col{
			l.Rows("list", func(_ int, s bool) layout.Node { return row(s) }),
			table.Rows("table", func(_ []string, s bool) layout.Node { return row(s) }),
			tree.Rows("tree", func(_ TreeRow, s bool) layout.Node { return row(s) }),
		} {
			for i, n := range col.Children {
				r := n.(layout.Row)
				if r.Box.Selected != (i == 0 && !inactive) || (r.Box.Fill == layout.FillSelectionInactive) != (i == 0 && inactive) || (r.Box.Selected || r.Access.Selected) != (i == 0) || (r.Children[0].(layout.Label).Text != "") != (i == 0) {
					t.Errorf("%s unfocused=%v lost its selection state", r.ID, inactive)
				}
			}
		}
	}
}

func TestPopupCapturesDismissalGesture(t *testing.T) {
	var p Popup
	var s Select
	s.SetOptions([]string{"One", "Two"})
	for _, c := range []interface {
		Open()
		IsOpen() bool
		Captures(flatte.MouseEvent) bool
		Handle(string, flatte.Event) bool
	}{&p, &s} {
		for _, cancel := range []bool{false, true} {
			c.Open()
			m := pressMod("under", 0)
			if !c.Captures(m) || !c.Handle("popup", m) || c.IsOpen() {
				t.Fatal("outside press should dismiss")
			}
			m.Action = flatte.MouseMotion
			if !c.Captures(m) || !c.Handle("popup", m) {
				t.Fatal("drag leaked through dismissal")
			}
			if cancel {
				c.Handle("popup", flatte.FocusEvent{})
			} else {
				m.Action = flatte.MouseRelease
				if !c.Captures(m) || !c.Handle("popup", m) {
					t.Fatal("release leaked through dismissal")
				}
			}
			if c.Captures(m) {
				t.Fatal("gesture still captured")
			}
		}
	}
}

// SetMultiple before the rows arrive starts the set as the selected item
// once they do, as SetMultiple after them does; the app's own empty set
// afterwards stays empty.
func TestSetMultipleBeforeTheRows(t *testing.T) {
	var l List
	l.SetMultiple(true)
	l.SetCount(0) // still no rows
	if len(l.Selection()) != 0 {
		t.Fatal("an empty list has a selection")
	}
	l.SetCount(3)
	if got := l.Selection(); !slices.Equal(got, []int{0}) || !l.IsSelected(l.Cursor()) {
		t.Fatalf("list: selection %v, cursor %d", got, l.Cursor())
	}
	l.Handle("l", pressMod("l:0", flatte.ModSuper)) // ⌘-click takes it out
	l.SetCount(5)
	if got := l.Selection(); len(got) != 0 {
		t.Fatalf("new rows brought back a cleared selection: %v", got)
	}

	var tb Table
	tb.SetMultiple(true)
	tb.SetRows([][]string{{"a"}, {"b"}})
	if got := tb.Selection(); !slices.Equal(got, []int{0}) {
		t.Fatalf("table: selection %v", got)
	}

	var off List
	off.SetMultiple(true)
	off.SetMultiple(false)
	off.SetCount(2)
	off.Select(1)
	if got := off.Selection(); !slices.Equal(got, []int{1}) {
		t.Fatalf("single again: selection %v", got)
	}
}

// Motion over an open popover's own rows is the app's (its hover), also
// while the press that opened it is held; elsewhere it is the gesture's.
func TestPopupLeavesMotionOnItsRowsToTheApp(t *testing.T) {
	var p Popup
	p.Handle("open", pressMod("open", 0))
	drag := flatte.MouseEvent{Button: flatte.MouseLeft, Action: flatte.MouseMotion}
	for target, want := range map[string]bool{"open:menu:row": false, "open": true, "page": true, "openother": true} {
		drag.Target = target
		if got := p.Handle("open", drag); got != want {
			t.Errorf("motion over %q taken %v, want %v", target, got, want)
		}
	}
	if !p.Handle("open", flatte.MouseEvent{Target: "open", Button: flatte.MouseLeft, Action: flatte.MouseRelease}) {
		t.Error("the opening press's release was not taken")
	}
}

// A gesture whose release never came (the app stopped forwarding once
// closed, or the window lost it) ends at the next press or at a motion
// with no button held: later events are not swallowed.
func TestPopupGestureEndsWithoutItsRelease(t *testing.T) {
	var p Popup
	var s Select
	s.SetOptions([]string{"One", "Two"})
	hover := flatte.MouseEvent{Target: "page", Action: flatte.MouseMotion}
	release := flatte.MouseEvent{Target: "pop:menu:row", Button: flatte.MouseLeft, Action: flatte.MouseRelease}
	for name, c := range map[string]interface {
		Open()
		Captures(flatte.MouseEvent) bool
		Handle(string, flatte.Event) bool
	}{"popup": &p, "select": &s} {
		c.Open()
		c.Handle("pop", pressMod("page", 0)) // dismissed; its release is lost
		if c.Handle("pop", hover) {
			t.Errorf("%s: a hover after the gesture was taken", name)
		}
		if c.Captures(release) || c.Handle("pop", release) {
			t.Errorf("%s: a release after the gesture was taken", name)
		}
		c.Open()
		c.Handle("pop", pressMod("page", 0))
		// The next press is routed here, ends the old gesture and is the
		// app's, with its release.
		if next := pressMod("page", 0); !c.Captures(next) || c.Handle("pop", next) || c.Captures(release) {
			t.Errorf("%s: the next press did not end the gesture", name)
		}
		c.Open()
		c.Handle("pop", pressMod("page", 0))
		c.Open() // from a key, say
		if c.Handle("pop", release) && name == "popup" {
			t.Errorf("%s: reopened, a release on its own rows was taken", name)
		}
	}
	p.Open()
	p.Handle("pop", pressMod("page", 0))
	p.Handle("pop", pressMod("pop:menu:row", 0)) // the app's press
	if p.Handle("pop", release) {
		t.Error("the release of the app's own press was taken")
	}
}
