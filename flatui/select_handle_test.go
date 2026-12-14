package flatui

import (
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/layout"
)

// pickApp is an app with a select over a button: the select's Handle is
// its only wiring; a click that reaches the button counts.
type pickApp struct {
	sel   Select
	under int // clicks the button under the list took
	rects map[string]layout.Rect
}

func startPick(t *testing.T, options ...string) *flatest.Driver[pickApp] {
	t.Helper()
	s := &pickApp{}
	s.sel.SetOptions(options)
	d := flatest.StartWith(flatte.App[pickApp]{State: s,
		Handle: func(s *pickApp, ev flatte.Event, _ flatte.Effects[pickApp]) {
			if l, ok := ev.(flatte.LayoutEvent); ok {
				s.rects = l.Rects
			}
			if s.sel.Handle("pick", ev) {
				return
			}
			if m, ok := ev.(flatte.MouseEvent); ok && m.Action == flatte.MousePress && m.Target == "under" {
				s.under++
			}
		},
		View: func(s *pickApp, _ flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Root: layout.Col{Children: []layout.Node{
				s.sel.Layout("pick", true),
				layout.Button{NodeBase: layout.NodeBase{ID: "under", W: layout.Fixed(40)}, Label: "Under"},
				layout.NewSpacer(),
			}}}
		},
	}, flatest.Options{Width: 60, Height: 16})
	t.Cleanup(d.Close)
	return d
}

// at sends a mouse event at the middle of the node id as last shown.
func at(t *testing.T, d *flatest.Driver[pickApp], id string, b flatte.MouseButton, a flatte.MouseAction) {
	t.Helper()
	r, ok := d.State().rects[id]
	if !ok {
		t.Fatalf("%s is not shown", id)
	}
	d.Send(flatte.MouseEvent{X: r.X + r.W/2, Y: r.Y + r.H/2, Button: b, Action: a})
}

// click presses and releases at the middle of id as shown before the press.
func click(t *testing.T, d *flatest.Driver[pickApp], id string) {
	t.Helper()
	r, ok := d.State().rects[id]
	if !ok {
		t.Fatalf("%s is not shown", id)
	}
	for _, a := range []flatte.MouseAction{flatte.MousePress, flatte.MouseRelease} {
		d.Send(flatte.MouseEvent{X: r.X + r.W/2, Y: r.Y + r.H/2, Button: flatte.MouseLeft, Action: a})
	}
}

func keyIn(d *flatest.Driver[pickApp], k flatte.Key, mod flatte.Mod) {
	d.Send(flatte.KeyEvent{Key: k, Mod: mod})
}

func pickType(d *flatest.Driver[pickApp], text string) {
	for _, r := range text {
		d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r})
	}
}

func shown(d *flatest.Driver[pickApp]) string { return flatest.CleanFrame(d.Frame().Content) }

// A click outside an open select closes it and goes no further, as a
// macOS menu takes the click that dismisses it: the button it lands on
// never hears it, nor its release; the next click does reach it.
func TestSelectClickOutsideClosesAndIsTaken(t *testing.T) {
	d := startPick(t, "Light", "Dark", "System")
	click(t, d, "pick")
	if !d.State().sel.IsOpen() || !strings.Contains(shown(d), "Dark") {
		t.Fatalf("a click did not open it:\n%s", shown(d))
	}
	r := d.State().rects["under"]
	d.Send(flatte.MouseEvent{X: r.X + r.W - 2, Y: r.Y, Button: flatte.MouseLeft, Action: flatte.MousePress})
	d.Send(flatte.MouseEvent{X: r.X + r.W - 2, Y: r.Y, Button: flatte.MouseLeft, Action: flatte.MouseRelease})
	if d.State().sel.IsOpen() || strings.Contains(shown(d), "Dark") {
		t.Fatalf("a click outside left it open:\n%s", shown(d))
	}
	if d.State().under != 0 {
		t.Fatal("the dismissing click reached the button under it")
	}
	if d.State().sel.Value() != "Light" {
		t.Fatalf("dismissing chose %q", d.State().sel.Value())
	}
	click(t, d, "under")
	if d.State().under != 1 {
		t.Fatal("a click with the list closed did not reach the button")
	}
}

// A click on an option chooses it and closes the list; pressing the
// button and releasing on an option chooses it too; hovering highlights.
func TestSelectPointerChooses(t *testing.T) {
	d := startPick(t, "Light", "Dark", "System")
	click(t, d, "pick")
	at(t, d, "pick:option:2", flatte.MouseNone, flatte.MouseMotion)
	if d.State().sel.Highlighted() != 2 {
		t.Fatalf("hover highlighted %d", d.State().sel.Highlighted())
	}
	click(t, d, "pick:option:1")
	if s := d.State().sel; s.IsOpen() || s.Value() != "Dark" {
		t.Fatalf("clicking an option: open %v value %q", s.IsOpen(), s.Value())
	}
	if !strings.Contains(shown(d), "Dark ▾") {
		t.Fatalf("the button does not show the choice:\n%s", shown(d))
	}
	at(t, d, "pick", flatte.MouseLeft, flatte.MousePress)
	at(t, d, "pick:option:2", flatte.MouseLeft, flatte.MouseMotion)
	at(t, d, "pick:option:2", flatte.MouseLeft, flatte.MouseRelease)
	if s := d.State().sel; s.IsOpen() || s.Value() != "System" {
		t.Fatalf("press, drag, release: open %v value %q", s.IsOpen(), s.Value())
	}
	click(t, d, "pick")
	click(t, d, "pick")
	if d.State().sel.IsOpen() {
		t.Fatal("a second click on the button did not close it")
	}
}

// The keyboard: Space, Enter or an arrow opens it on the chosen option;
// arrows, Home/End move; Enter chooses; Esc closes without choosing.
func TestSelectKeys(t *testing.T) {
	d := startPick(t, "Light", "Dark", "System")
	keyIn(d, flatte.KeyDown, 0)
	if s := d.State().sel; !s.IsOpen() || s.Highlighted() != 0 {
		t.Fatalf("↓ open %v highlight %d", s.IsOpen(), s.Highlighted())
	}
	keyIn(d, flatte.KeyEnd, 0)
	if h := d.State().sel.Highlighted(); h != 2 {
		t.Fatalf("End highlighted %d", h)
	}
	keyIn(d, flatte.KeyUp, flatte.ModSuper)
	keyIn(d, flatte.KeyDown, 0)
	keyIn(d, flatte.KeyEscape, 0)
	if s := d.State().sel; s.IsOpen() || s.Value() != "Light" {
		t.Fatalf("Esc: open %v value %q", s.IsOpen(), s.Value())
	}
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: ' '})
	keyIn(d, flatte.KeyDown, 0)
	keyIn(d, flatte.KeyEnter, 0)
	if s := d.State().sel; s.IsOpen() || s.Value() != "Dark" {
		t.Fatalf("Space ↓ Enter: open %v value %q", s.IsOpen(), s.Value())
	}
	keyIn(d, flatte.KeyEnter, 0) // reopens on the choice
	if h := d.State().sel.Highlighted(); h != 1 {
		t.Fatalf("reopened on %d", h)
	}
	if d.State().sel.Handle("pick", flatte.KeyEvent{Key: flatte.KeyTab}) || d.State().sel.IsOpen() {
		t.Fatal("Tab should close the list and stay the app's")
	}
}

// Typing picks by name: closed it chooses, open it highlights; a letter
// again steps through the names with it; a longer prefix narrows.
func TestSelectTypeAhead(t *testing.T) {
	d := startPick(t, "Light", "Dark", "Dim", "System", "Sepia")
	pickType(d, "s")
	if v := d.State().sel.Value(); v != "System" {
		t.Fatalf("s chose %q", v)
	}
	pickType(d, "s")
	if v := d.State().sel.Value(); v != "Sepia" {
		t.Fatalf("s again chose %q", v)
	}
	keyIn(d, flatte.KeyDown, 0) // open; typing starts again
	pickType(d, "di")
	if s := d.State().sel; !s.IsOpen() || s.Highlighted() != 2 {
		t.Fatalf("di highlighted %d (open %v)", s.Highlighted(), s.IsOpen())
	}
	pickType(d, "x") // no name starts "dix" or "x": the highlight stays
	if h := d.State().sel.Highlighted(); h != 2 {
		t.Fatalf("x moved the highlight to %d", h)
	}
	pickType(d, "l")
	keyIn(d, flatte.KeyEnter, 0)
	if v := d.State().sel.Value(); v != "Light" {
		t.Fatalf("l Enter chose %q", v)
	}
}

// Focus leaving the window closes an open list and stays the app's
// event; a resize leaves it open; the wheel under an open list scrolls
// nothing.
func TestSelectClosesOnBlurResizeAndTakesTheWheel(t *testing.T) {
	var s Select
	s.SetOptions([]string{"a", "b"})
	s.Open()
	if s.Handle("pick", flatte.FocusEvent{Focused: false}) || s.IsOpen() {
		t.Errorf("blur: open %v", s.IsOpen())
	}
	s.Open()
	if s.Handle("pick", flatte.ResizeEvent{Width: 10, Height: 5}) || !s.IsOpen() {
		t.Errorf("a resize closed it")
	}
	if !s.Handle("pick", flatte.MouseEvent{Button: flatte.MouseWheelDown, Target: "page"}) || !s.IsOpen() {
		t.Error("the wheel outside an open list should be taken and leave it open")
	}
	s.Close()
	if s.Handle("pick", flatte.MouseEvent{Button: flatte.MouseWheelDown, Target: "page"}) {
		t.Error("a closed select took the wheel")
	}
	if s.Handle("pick", flatte.MouseEvent{Button: flatte.MouseLeft, Action: flatte.MousePress, Target: "page"}) {
		t.Error("a closed select took a click elsewhere")
	}
}

// A searchable select's open list types into its query.
func TestSelectSearchableTypesIntoItsQuery(t *testing.T) {
	var s Select
	s.SetOptions([]string{"English", "Deutsch"})
	s.SetSearchable(true)
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyEnter})
	for _, r := range "deu " {
		s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r})
	}
	if s.Query() != "deu " || len(s.Shown()) != 1 {
		t.Fatalf("query %q shown %v", s.Query(), s.Shown())
	}
	s.Handle("pick", flatte.KeyEvent{Key: flatte.KeyEnter})
	if s.Value() != "Deutsch" {
		t.Fatalf("chose %q", s.Value())
	}
}
