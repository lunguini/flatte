package flatui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

func manyOptions() []string {
	options := make([]string, 30)
	for i := range options {
		options[i] = fmt.Sprintf("Item%02d", i)
	}
	return options
}

func TestSelectLongMenuKeyboardWheelAndResize(t *testing.T) {
	d := startPick(t, manyOptions()...)
	d.Resize(25, 8)
	keyIn(d, flatte.KeyEnter, 0)
	if !strings.Contains(shown(d), "> Item00") || strings.Contains(shown(d), "Item29") {
		t.Fatalf("initial page:\n%s", shown(d))
	}
	keyIn(d, flatte.KeyPageDown, 0)
	if h := d.State().sel.Highlighted(); h != 6 || !strings.Contains(shown(d), "> Item06") {
		t.Fatalf("PageDown highlighted %d:\n%s", h, shown(d))
	}
	keyIn(d, flatte.KeyEnd, 0)
	if !strings.Contains(shown(d), "> Item29") {
		t.Fatalf("End did not reveal last option:\n%s", shown(d))
	}
	d.Resize(25, 5)
	if !strings.Contains(shown(d), "> Item29") {
		t.Fatalf("resize hid highlighted option:\n%s", shown(d))
	}
	keyIn(d, flatte.KeyHome, 0)
	at(t, d, "pick:option:0", flatte.MouseWheelDown, flatte.MousePress)
	if strings.Contains(shown(d), "Item00") || !strings.Contains(shown(d), "Item03") {
		t.Fatalf("wheel did not scroll the page:\n%s", shown(d))
	}
	click(t, d, "pick:option:3")
	if s := d.State().sel; s.Value() != "Item03" || s.IsOpen() {
		t.Fatalf("scrolled click chose %q, open %v", s.Value(), s.IsOpen())
	}
}

func TestSelectLongMenuWithoutLayoutEvents(t *testing.T) {
	var s Select
	s.SetOptions(manyOptions())
	s.Open()
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyEnd})
	c := layout.Compose(s.Layout("pick", true), 25, 8)
	if !strings.Contains(c.Frame, "Item29") {
		t.Fatalf("End without measured layout hid highlight:\n%s", c.Frame)
	}
	r := c.Rects["pick:option:29"]
	if id, _ := c.HitTest(r.X+1, r.Y); id != "pick:option:29" {
		t.Fatalf("last option is not hittable: %q, %v", id, r)
	}
}

func TestSelectLongNativeSearchMenu(t *testing.T) {
	var s Select
	s.SetOptions(manyOptions())
	s.SetSearchable(true)
	s.Open()
	m := layout.Metrics{Column: 8, Line: 17, Step: 4, Border: 1}
	view := func() layout.Scene { return layout.LayoutScene(s.Layout("pick", true), 250, 180, m) }
	adopt := func(scene layout.Scene) {
		s.Handle("pick", flatte.LayoutEvent{PointRects: scene.Rects})
	}
	adopt(view())
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyDown, Mod: flatte.ModSuper})
	scene := view()
	r := scene.Rects["pick:option:29"]
	if id, _ := scene.HitTest(r.X+1, r.Y+r.H/2); id != "pick:option:29" {
		t.Fatalf("native last option hit=%q rect=%v", id, r)
	}
	field := scene.Rects["pick:search"]
	if id, _ := scene.HitTest(field.X+1, field.Y+field.H/2); id != "pick:search" {
		t.Fatalf("search field clipped or obscured: %q", id)
	}
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: '2'})
	adopt(view())
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyDown, Mod: flatte.ModSuper})
	scene = view()
	last := len(s.Shown()) - 1
	id := fmt.Sprintf("pick:option:%d", last)
	r = scene.Rects[id]
	if target, _ := scene.HitTest(r.X+1, r.Y+r.H/2); target != id || !s.Click(target, "pick") || s.Value() != "Item29" {
		t.Fatalf("filtered last row hit=%q want %q; value=%q", target, id, s.Value())
	}
}

func TestSelectLongSegmentedFallbackKeepsOptionIDs(t *testing.T) {
	var s Select
	s.SetOptions(manyOptions())
	s.SetInline(true)
	s.Open()
	s.Handle("segments", flatte.KeyEvent{Key: flatte.KeyEnd})
	c := layout.Compose(s.LayoutSegmented(kit.Segmented{ID: "segments"}), 25, 8)
	r := c.Rects[kit.OptionID("segments", 29)]
	id, _ := c.HitTest(r.X+1, r.Y)
	if id != "segments:29" || !s.Handle("segments", flatte.MouseEvent{Action: flatte.MousePress, Button: flatte.MouseLeft, Target: id}) || s.Value() != "Item29" {
		t.Fatalf("fallback option hit %q, chose %q, frame:\n%s", id, s.Value(), c.Frame)
	}
}

func TestSegmentedResizeReleasesHiddenMenu(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "Two"})
	s.SetInline(true)
	s.Open()
	s.MoveDown()
	c := layout.Compose(s.LayoutSegmented(kit.Segmented{ID: "width"}), 60, 8)
	s.Handle("width", flatte.LayoutEvent{Rects: c.Rects})
	if s.IsOpen() || s.Selected() != 0 {
		t.Fatal("restoring the wide track should dismiss the fallback without choosing")
	}
}

// An app that forwards no LayoutEvent still gets a page of options: the
// arrows move the highlight inside it before the page scrolls, and the
// wheel leaves the highlight alone while it stays in the page.
func TestSelectUnmeasuredKeepsItsPage(t *testing.T) {
	open := func(options []string) *Select {
		s := &Select{}
		s.SetOptions(options)
		s.Open()
		return s
	}
	offset := func(s *Select) int { return s.list.Offset() }

	short := open(manyOptions()[:5])
	for i := 1; i < 5; i++ {
		short.Handle("pick", key(flatte.KeyDown, 0))
		if offset(short) != 0 || short.Highlighted() != i {
			t.Fatalf("short menu, ↓ %d: offset %d, highlight %d", i, offset(short), short.Highlighted())
		}
	}
	short.Handle("pick", wheelOn("pick:option:2", 1))
	if offset(short) != 0 || short.Highlighted() != 4 {
		t.Fatalf("short menu, wheel: offset %d, highlight %d", offset(short), short.Highlighted())
	}

	long := open(manyOptions())
	for i := 1; i < selectPage; i++ {
		long.Handle("pick", key(flatte.KeyDown, 0))
		if offset(long) != 0 || long.Highlighted() != i {
			t.Fatalf("long menu, ↓ %d: offset %d, highlight %d", i, offset(long), long.Highlighted())
		}
	}
	long.Handle("pick", key(flatte.KeyDown, 0))
	if offset(long) != 1 {
		t.Fatalf("past the page: offset %d, want 1", offset(long))
	}
	long.Handle("pick", wheelOn("pick:option:5", 1))
	if offset(long) <= 1 || long.Highlighted() != selectPage {
		t.Fatalf("long menu, wheel: offset %d, highlight %d", offset(long), long.Highlighted())
	}
	// A search narrows it without shrinking the page.
	long.SetSearchable(true)
	long.Open()
	long.Handle("pick", char('1', 0))
	long.Handle("pick", key(flatte.KeyDown, 0))
	if offset(long) != 0 {
		t.Fatalf("filtered: offset %d", offset(long))
	}
}

// Hover highlights the option under the pointer without moving the page,
// even for a row only partly inside it, where moving the highlight alone
// would scroll the option away from under the pointer.
func TestSelectHoverKeepsThePage(t *testing.T) {
	var s Select
	s.SetOptions(manyOptions())
	s.Open()
	rects := map[string]layout.Rect{"pick:option": {W: 20, H: 6}}
	for i := range 30 {
		rects[optionPrefix("pick")+strconv.Itoa(i)] = layout.Rect{Y: i, W: 20, H: 1}
	}
	s.Handle("pick", flatte.LayoutEvent{Rects: rects})
	s.Handle("pick", key(flatte.KeyDown, flatte.ModSuper))
	s.Handle("pick", key(flatte.KeyUp, flatte.ModSuper))
	s.Handle("pick", wheelOn("pick:option:2", 1))
	at := s.list.Offset()
	if at == 0 || s.list.Height() != 6 {
		t.Fatalf("setup: offset %d, page %d", at, s.list.Height())
	}
	for _, row := range []int{at + 6, at - 1, at + 2} { // below, above and inside the page
		s.Handle("pick", flatte.MouseEvent{Target: optionPrefix("pick") + strconv.Itoa(row), Action: flatte.MouseMotion})
		if s.Highlighted() != row || s.list.Offset() != at {
			t.Errorf("hover on %d: highlight %d, offset %d, want offset %d", row, s.Highlighted(), s.list.Offset(), at)
		}
	}
}
