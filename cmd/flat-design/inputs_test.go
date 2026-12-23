package main

import (
	"strings"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
)

func send(d *flatest.Driver[State], k flatte.Key, mod flatte.Mod) {
	d.Send(flatte.KeyEvent{Key: k, Mod: mod})
}

func chordKey(d *flatest.Driver[State], r rune, mod flatte.Mod) {
	d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r, Mod: mod})
}

// mouseAt sends a left-button event at cell x of the laid-out node id's
// first row.
func mouseAt(t *testing.T, d *flatest.Driver[State], id string, x int, action flatte.MouseAction, clicks int) {
	t.Helper()
	r, ok := d.State().rects[id]
	if !ok {
		t.Fatalf("%s is not laid out", id)
	}
	d.Send(flatte.MouseEvent{X: r.X + x, Y: r.Y, Button: flatte.MouseLeft, Action: action, Clicks: clicks})
}

// The live text field is flatui's: a click focuses it, it types, ⌥⇧←
// selects a word (shown), ⌘C copies it, and ⌘V pastes it back, undoably.
func TestLiveTextFieldEditsNatively(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5') // the Components page
	pressShown(t, d, idQuery)
	if d.State().focus != idQuery {
		t.Fatalf("a click focused %q", d.State().focus)
	}
	for _, r := range "flatui kit" {
		char(d, r)
	}
	send(d, flatte.KeyLeft, flatte.ModAlt|flatte.ModShift)
	if got := d.State().query.SelectedText(); got != "kit" {
		t.Fatalf("⌥⇧← selected %q", got)
	}
	if frame := d.Frame().Content; !strings.Contains(frame, "\x1b[7mkit") && !strings.Contains(frame, ";7mkit") {
		t.Errorf("the selection is not drawn: %q", frame)
	}
	chordKey(d, 'c', flatte.ModSuper)
	if got := d.Clipboard(); got != "kit" {
		t.Fatalf("⌘C copied %q", got)
	}
	send(d, flatte.KeyRight, 0) // the selection collapses to its end
	chordKey(d, 'v', flatte.ModSuper)
	d.Settle() // the clipboard answers
	if got := d.State().query.Value; got != "flatui kitkit" {
		t.Fatalf("⌘V: %q", got)
	}
	send(d, flatte.KeyLeft, flatte.ModSuper)
	send(d, flatte.KeyRight, flatte.ModAlt)
	if got := d.State().query.Cursor; got != len("flatui") {
		t.Fatalf("⌘← then ⌥→: cursor %d", got)
	}
	chordKey(d, 'z', flatte.ModSuper)
	if got := d.State().query.Value; got != "flatui kit" {
		t.Fatalf("⌘Z: %q", got)
	}
	// The pointer: a double click selects the word under it; dragging
	// from a click selects to the pointer.
	mouseAt(t, d, idQuery, 2, flatte.MousePress, 2)
	mouseAt(t, d, idQuery, 2, flatte.MouseRelease, 0)
	if got := d.State().query.SelectedText(); got != "flatui" {
		t.Fatalf("double click selected %q", got)
	}
	mouseAt(t, d, idQuery, 0, flatte.MousePress, 1)
	mouseAt(t, d, idQuery, 4, flatte.MouseMotion, 0)
	mouseAt(t, d, idQuery, 4, flatte.MouseRelease, 0)
	if got := d.State().query.SelectedText(); got != "flat" {
		t.Fatalf("drag selected %q", got)
	}
	// Typing replaces it; the dial keys are text while the field has focus.
	char(d, 'd')
	if s := d.State(); s.query.Value != "dui kit" || s.dial(dialDensity) != 1 {
		t.Fatalf("typing over the selection: %q, density %d", s.query.Value, s.dial(dialDensity))
	}
	// Its context menu is the Edit menu, and works it.
	if menu := ContextMenu(d.State(), idQuery); len(menu) == 0 {
		t.Fatal("no context menu on the field")
	}
	key(d, flatte.KeyEscape)
	if d.State().focus != "" {
		t.Fatal("Esc kept the field focused")
	}
}

// The live text area takes its rows itself: ↑/↓ with the goal column,
// ⇧↓ selecting, ⌘↓ to the end, ↩ a line break; Tab still moves on.
func TestLiveTextAreaEditsNatively(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5') // the Components page
	pressShown(t, d, idNotes)
	if d.State().focus != idNotes {
		t.Fatalf("a click focused %q", d.State().focus)
	}
	send(d, flatte.KeyUp, flatte.ModSuper)
	send(d, flatte.KeyDown, flatte.ModShift)
	if got := d.State().notes.SelectedText(); got != "A commit message:\n" {
		t.Fatalf("⇧↓ selected %q", got)
	}
	send(d, flatte.KeyDown, flatte.ModSuper)
	send(d, flatte.KeyEnter, 0)
	char(d, 'x')
	if got := d.State().notes.Value(); !strings.HasSuffix(got, "why.\nx") {
		t.Fatalf("⌘↓ ↩ x: %q", got)
	}
	page := d.State().page
	send(d, flatte.KeyUp, 0)
	if s := d.State(); s.page != page || s.notes.Row() != 1 {
		t.Fatalf("↑ in the text area: page %d, row %d", s.page, s.notes.Row())
	}
	key(d, flatte.KeyTab)
	if got := d.State().focus; got != idSelect {
		t.Fatalf("Tab from the text area focused %q", got)
	}
}

// The live dropdown is flatui's Select, worked through its Handle alone:
// a click opens it; a click outside closes it and does not reach the
// checkbox it lands on; typing picks by name; Esc closes without choosing.
func TestLiveDropdownBehavesNatively(t *testing.T) {
	d := start(t, 120, 40)
	char(d, '5')
	pressShown(t, d, idSelect)
	if s := d.State(); !s.dropdown.IsOpen() || s.focus != idSelect {
		t.Fatalf("a click: open %v focus %q", s.dropdown.IsOpen(), s.focus)
	}
	format := d.State().format.Checked
	press(t, d, idFormat)
	if s := d.State(); s.dropdown.IsOpen() || s.format.Checked != format {
		t.Fatalf("a click outside: open %v, checkbox toggled %v", s.dropdown.IsOpen(), s.format.Checked != format)
	}
	char(d, 'd') // closed and focused: chooses by name
	if v := d.State().dropdown.Value(); v != "Dark" {
		t.Fatalf("typing d chose %q", v)
	}
	send(d, flatte.KeyDown, 0)
	send(d, flatte.KeyUp, 0)
	send(d, flatte.KeyEscape, 0)
	if s := d.State(); s.dropdown.IsOpen() || s.dropdown.Value() != "Dark" {
		t.Fatalf("↓ ↑ Esc: open %v value %q", s.dropdown.IsOpen(), s.dropdown.Value())
	}
	send(d, flatte.KeyEnter, 0)
	key(d, flatte.KeyTab)
	if s := d.State(); s.dropdown.IsOpen() || s.focus == idSelect {
		t.Fatalf("Tab: open %v focus %q", s.dropdown.IsOpen(), s.focus)
	}
}
