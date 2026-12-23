package flatui

import (
	"testing"

	"github.com/lunguini/flatte"
)

// onMac runs the test with the Mac's ⌃ keys on (or off), whatever the
// machine.
func onMac(t *testing.T, on bool) {
	t.Helper()
	was := macKeys
	macKeys = on
	t.Cleanup(func() { macKeys = was })
}

func areaAt(value string, at int) *Textarea {
	a := &Textarea{}
	a.SetValue(value)
	a.MoveTo(at)
	return a
}

func wantCursor(t *testing.T, a *Textarea, row, col int, what string) {
	t.Helper()
	if a.Row() != row || a.Col() != col {
		t.Fatalf("%s: cursor %d:%d, want %d:%d", what, a.Row(), a.Col(), row, col)
	}
}

func TestTextareaArrowRowsKeepGoalColumn(t *testing.T) {
	a := areaAt("abcdef\nab\nabcdef", 5)
	for _, step := range []struct {
		key      flatte.Key
		row, col int
	}{{flatte.KeyDown, 1, 2}, {flatte.KeyDown, 2, 5}, {flatte.KeyUp, 1, 2}, {flatte.KeyUp, 0, 5}} {
		if !a.Handle("x", k(step.key, 0), nil) {
			t.Fatalf("%v not taken", step.key)
		}
		wantCursor(t, a, step.row, step.col, "arrow")
	}
}

func TestTextareaShiftArrowRowsSelect(t *testing.T) {
	a := areaAt("abcd\nefgh\nijkl", 2)
	a.Handle("x", k(flatte.KeyDown, flatte.ModShift), nil)
	if got := a.SelectedText(); got != "cd\nef" {
		t.Fatalf("⇧↓ selected %q", got)
	}
	a.Handle("x", k(flatte.KeyDown, flatte.ModShift), nil)
	a.Handle("x", k(flatte.KeyUp, flatte.ModShift), nil)
	if got := a.SelectedText(); got != "cd\nef" {
		t.Fatalf("⇧↓⇧↓⇧↑ selected %q", got)
	}
}

func TestTextareaArrowRowCollapsesSelectionFirst(t *testing.T) {
	a := areaAt("abc\ndef\nghi", 5) // d|ef
	a.Handle("x", k(flatte.KeyRight, flatte.ModShift), nil)
	a.Handle("x", k(flatte.KeyRight, flatte.ModShift), nil)
	a.Handle("x", k(flatte.KeyUp, 0), nil)
	wantCursor(t, a, 0, 1, "↑ from a selection")
	if a.SelectedText() != "" {
		t.Fatal("↑ kept the selection")
	}
	a = areaAt("abc\ndef\nghi", 5)
	a.Handle("x", k(flatte.KeyRight, flatte.ModShift), nil)
	a.Handle("x", k(flatte.KeyDown, 0), nil)
	wantCursor(t, a, 2, 2, "↓ from a selection")
}

func TestTextareaHostCaretRows(t *testing.T) {
	a := areaAt("one two three", 2)
	a.Handle("x", flatte.KeyEvent{Key: flatte.KeyDown, HasCaret: true, Caret: 10}, nil)
	wantCursor(t, a, 0, 10, "host ↓")
	a.Handle("x", flatte.KeyEvent{Key: flatte.KeyUp, Mod: flatte.ModShift, HasCaret: true, Caret: 4}, nil)
	if got := a.SelectedText(); got != "two th" {
		t.Fatalf("host ⇧↑ selected %q", got)
	}
}

func TestTextareaDocumentKeys(t *testing.T) {
	const text = "one\ntwo\nthree"
	for _, c := range []struct {
		name     string
		key      flatte.KeyEvent
		row, col int
		selected string
	}{
		{"⌘↓", k(flatte.KeyDown, flatte.ModSuper), 2, 5, ""},
		{"⌘↑", k(flatte.KeyUp, flatte.ModSuper), 0, 0, ""},
		{"⇧⌘↓", k(flatte.KeyDown, flatte.ModSuper|flatte.ModShift), 2, 5, "o\nthree"},
		{"⇧⌘↑", k(flatte.KeyUp, flatte.ModSuper|flatte.ModShift), 0, 0, "one\ntw"},
		{"Ctrl+End", k(flatte.KeyEnd, flatte.ModCtrl), 2, 5, ""},
		{"Ctrl+Home", k(flatte.KeyHome, flatte.ModCtrl), 0, 0, ""},
		{"Ctrl+⇧End", k(flatte.KeyEnd, flatte.ModCtrl|flatte.ModShift), 2, 5, "o\nthree"},
		{"⌘Home", k(flatte.KeyHome, flatte.ModSuper), 0, 0, ""},
		{"Home", k(flatte.KeyHome, 0), 1, 0, ""},
		{"End", k(flatte.KeyEnd, 0), 1, 3, ""},
	} {
		a := areaAt(text, 6) // tw|o
		if !a.Handle("x", c.key, nil) {
			t.Fatalf("%s not taken", c.name)
		}
		wantCursor(t, a, c.row, c.col, c.name)
		if got := a.SelectedText(); got != c.selected {
			t.Fatalf("%s selected %q, want %q", c.name, got, c.selected)
		}
	}
}

func TestTextareaParagraphKeys(t *testing.T) {
	a := areaAt("one\ntwo\nthree", 6) // tw|o
	for _, step := range []struct {
		key      flatte.KeyEvent
		row, col int
	}{
		{k(flatte.KeyUp, flatte.ModAlt), 1, 0},
		{k(flatte.KeyUp, flatte.ModAlt), 0, 0},
		{k(flatte.KeyUp, flatte.ModAlt), 0, 0},
		{k(flatte.KeyDown, flatte.ModAlt), 0, 3},
		{k(flatte.KeyDown, flatte.ModAlt), 1, 3},
		{k(flatte.KeyDown, flatte.ModCtrl), 2, 5},
		{k(flatte.KeyUp, flatte.ModCtrl), 2, 0},
	} {
		a.Handle("x", step.key, nil)
		wantCursor(t, a, step.row, step.col, "paragraph")
	}
	a = areaAt("one\ntwo", 1)
	a.Handle("x", k(flatte.KeyDown, flatte.ModAlt|flatte.ModShift), nil)
	if got := a.SelectedText(); got != "ne" {
		t.Fatalf("⌥⇧↓ selected %q", got)
	}
}

func TestTextareaPageKeys(t *testing.T) {
	a := areaAt("a\nb\nc\nd\ne\nf", 0)
	a.SetSize(10, 2)
	a.Handle("x", k(flatte.KeyPageDown, 0), nil)
	wantCursor(t, a, 2, 0, "Page Down")
	a.Handle("x", k(flatte.KeyPageDown, flatte.ModShift), nil)
	wantCursor(t, a, 4, 0, "⇧Page Down")
	if got := a.SelectedText(); got != "c\nd\n" {
		t.Fatalf("⇧Page Down selected %q", got)
	}
	if a.Offset() == 0 {
		t.Fatal("Page Down did not scroll")
	}
	a.Handle("x", k(flatte.KeyPageUp, 0), nil)
	wantCursor(t, a, 2, 0, "Page Up")
	if a.SelectedText() != "" {
		t.Fatal("Page Up kept the selection")
	}
	b := areaAt("a\nb\nc", 2) // no height: the ends
	b.Handle("x", k(flatte.KeyPageDown, 0), nil)
	wantCursor(t, b, 2, 1, "Page Down without a height")
}

func TestTextareaEnterBreaksLines(t *testing.T) {
	a, clip := &Textarea{}, &fakeClipboard{}
	typeIn(a, clip, "ab")
	a.Handle("x", k(flatte.KeyLeft, 0), clip)
	if !a.Handle("x", k(flatte.KeyEnter, 0), clip) || a.Value() != "a\nb" {
		t.Fatalf("↩ = %q", a.Value())
	}
	a.Handle("x", k(flatte.KeyEnter, flatte.ModShift), clip)
	if a.Value() != "a\n\nb" {
		t.Fatalf("⇧↩ = %q", a.Value())
	}
	for _, mod := range []flatte.Mod{flatte.ModSuper, flatte.ModCtrl} {
		if a.Handle("x", k(flatte.KeyEnter, mod), clip) {
			t.Errorf("took Enter with %v: it is the app's", mod)
		}
	}
	a.Handle("x", chord('z', flatte.ModSuper), clip)
	if a.Value() != "a\nb" {
		t.Fatalf("undoing ⇧↩ left %q", a.Value())
	}
}

func TestTextareaMacControlKeys(t *testing.T) {
	onMac(t, true)
	ctrl := func(r rune) flatte.KeyEvent { return chord(r, flatte.ModCtrl) }
	a := areaAt("abc\ndef", 1)
	for _, step := range []struct {
		key      flatte.KeyEvent
		row, col int
	}{{ctrl('f'), 0, 2}, {ctrl('b'), 0, 1}, {ctrl('n'), 1, 1}, {ctrl('p'), 0, 1}} {
		if !a.Handle("x", step.key, nil) {
			t.Fatalf("⌃%c not taken", step.key.Rune)
		}
		wantCursor(t, a, step.row, step.col, string(step.key.Rune))
	}
	clip := &fakeClipboard{}
	for _, c := range []struct {
		key  rune
		want string
	}{
		{'d', "ac\ndef"},
		{'h', "c\ndef"},
		{'t', "c\ndef"}, // at the line's start: nothing to swap
		{'o', "\nc\ndef"},
	} {
		a.Handle("x", ctrl(c.key), clip)
		if a.Value() != c.want {
			t.Fatalf("⌃%c = %q, want %q", c.key, a.Value(), c.want)
		}
	}
	wantCursor(t, a, 0, 0, "⌃O leaves the cursor before the break")

	b := areaAt("ab\ncd", 1)
	b.Handle("x", ctrl('t'), clip)
	if b.Value() != "ba\ncd" || b.Col() != 2 {
		t.Fatalf("⌃T = %q at %d", b.Value(), b.Col())
	}
	b.Handle("x", ctrl('t'), clip) // at the end: the last two
	if b.Value() != "ab\ncd" {
		t.Fatalf("⌃T at the end = %q", b.Value())
	}
	b.Handle("x", ctrl('k'), clip) // at the end: the line break
	if b.Value() != "abcd" {
		t.Fatalf("⌃K at the line's end = %q", b.Value())
	}
	b.Handle("x", ctrl('k'), clip)
	if b.Value() != "ab" {
		t.Fatalf("⌃K = %q", b.Value())
	}
	b.Handle("x", ctrl('a'), clip)
	b.Handle("x", ctrl('y'), clip)
	if b.Value() != "cdab" {
		t.Fatalf("⌃Y = %q", b.Value())
	}
	b.Handle("x", chord('z', flatte.ModSuper), clip)
	if b.Value() != "ab" {
		t.Fatalf("undoing ⌃Y left %q", b.Value())
	}
}

func TestControlLettersOffAMacAreTheApps(t *testing.T) {
	onMac(t, false)
	for name, newInput := range inputs() {
		in := newInput()
		typeIn(in, &fakeClipboard{}, "abc")
		for _, r := range "fbnpdhto" {
			if in.Handle("x", chord(r, flatte.ModCtrl), nil) {
				t.Errorf("%s took Ctrl+%c off a Mac", name, r)
			}
		}
	}
	if EditCommand(chord('y', flatte.ModCtrl)) != EditRedo {
		t.Error("Ctrl+Y is not redo off a Mac")
	}
}

func TestTextFieldMacControlKeys(t *testing.T) {
	onMac(t, true)
	if EditCommand(chord('y', flatte.ModCtrl)) != "" {
		t.Fatal("⌃Y is a command on a Mac: it yanks")
	}
	f, clip := &TextField{}, &fakeClipboard{}
	typeIn(f, clip, "hello world")
	ctrl := func(r rune) { f.Handle("x", chord(r, flatte.ModCtrl), clip) }
	ctrl('b')
	ctrl('b')
	if f.Cursor != 9 {
		t.Fatalf("⌃B⌃B cursor %d", f.Cursor)
	}
	ctrl('f')
	ctrl('t')
	if f.Value != "hello wordl" || f.Cursor != 11 {
		t.Fatalf("⌃T = %q at %d", f.Value, f.Cursor)
	}
	ctrl('a')
	ctrl('d')
	ctrl('f')
	ctrl('h')
	if f.Value != "llo wordl" {
		t.Fatalf("⌃D, ⌃H = %q", f.Value)
	}
	ctrl('k')
	if f.Value != "" {
		t.Fatalf("⌃K = %q", f.Value)
	}
	ctrl('y')
	ctrl('y')
	if f.Value != "llo wordlllo wordl" {
		t.Fatalf("⌃Y⌃Y = %q", f.Value)
	}
	for _, r := range "np" {
		if f.Handle("x", chord(r, flatte.ModCtrl), clip) {
			t.Errorf("a field took ⌃%c: it is the app's, as ↑/↓", r)
		}
	}
}

func TestTextFieldVerticalKeys(t *testing.T) {
	for _, c := range []struct {
		name     string
		key      flatte.KeyEvent
		taken    bool
		cursor   int
		selected string
	}{
		{"↑", k(flatte.KeyUp, 0), false, 3, ""},
		{"↓", k(flatte.KeyDown, 0), false, 3, ""},
		{"Ctrl+↑", k(flatte.KeyUp, flatte.ModCtrl), false, 3, ""},
		{"⇧↑", k(flatte.KeyUp, flatte.ModShift), true, 0, "abc"},
		{"⇧↓", k(flatte.KeyDown, flatte.ModShift), true, 6, "def"},
		{"⌘↑", k(flatte.KeyUp, flatte.ModSuper), true, 0, ""},
		{"⌘↓", k(flatte.KeyDown, flatte.ModSuper), true, 6, ""},
		{"⌥↑", k(flatte.KeyUp, flatte.ModAlt), true, 0, ""},
		{"⌥⇧↓", k(flatte.KeyDown, flatte.ModAlt|flatte.ModShift), true, 6, "def"},
		{"Ctrl+End", k(flatte.KeyEnd, flatte.ModCtrl), true, 6, ""},
		{"Ctrl+⇧Home", k(flatte.KeyHome, flatte.ModCtrl|flatte.ModShift), true, 0, "abc"},
	} {
		f := &TextField{Value: "abcdef", Cursor: 3}
		if got := f.Handle("x", c.key, nil); got != c.taken {
			t.Fatalf("%s taken = %v", c.name, got)
		}
		if f.Cursor != c.cursor || f.SelectedText() != c.selected {
			t.Fatalf("%s: cursor %d selected %q", c.name, f.Cursor, f.SelectedText())
		}
	}
}

func TestKillsAreRemembered(t *testing.T) {
	onMac(t, true)
	f, clip := &TextField{}, &fakeClipboard{}
	typeIn(f, clip, "one two")
	f.Handle("x", chord('w', flatte.ModCtrl), clip)
	f.Handle("x", chord('u', flatte.ModCtrl), clip)
	f.Handle("x", chord('y', flatte.ModCtrl), clip)
	if f.Value != "one " {
		t.Fatalf("⌃W ⌃U ⌃Y = %q: ⌃Y is the last kill", f.Value)
	}
	if clip.text != "" {
		t.Fatal("a kill went to the clipboard")
	}
}

func TestRemovedText(t *testing.T) {
	for _, c := range []struct{ before, after, want string }{
		{"hello", "hel", "lo"}, {"hello", "llo", "he"}, {"aab", "ab", "a"}, {"ab\ncd", "abcd", "\n"}, {"x", "x", ""},
	} {
		if got := removedText(c.before, c.after); got != c.want {
			t.Errorf("removedText(%q, %q) = %q, want %q", c.before, c.after, got, c.want)
		}
	}
}

func TestTextareaWordAndLineDrags(t *testing.T) {
	a, clip := &Textarea{}, &fakeClipboard{}
	a.SetValue("one two three\nfour five\nsix")
	mouse := func(action flatte.MouseAction, at, clicks int) {
		a.Handle("x", flatte.MouseEvent{Target: "x", Button: flatte.MouseLeft, Action: action, HasCaret: true, Caret: at, Clicks: clicks}, clip)
	}
	mouse(flatte.MousePress, 5, 2) // "two"
	if got := a.SelectedText(); got != "two" {
		t.Fatalf("double click selected %q", got)
	}
	mouse(flatte.MouseMotion, 10, 0) // into "three"
	if got := a.SelectedText(); got != "two three" {
		t.Fatalf("word drag forward selected %q", got)
	}
	mouse(flatte.MouseMotion, 1, 0) // back into "one"
	if got := a.SelectedText(); got != "one two" {
		t.Fatalf("word drag back selected %q", got)
	}
	mouse(flatte.MouseRelease, 1, 0)

	mouse(flatte.MousePress, 16, 3) // "four five"
	if got := a.SelectedText(); got != "four five" {
		t.Fatalf("triple click selected %q", got)
	}
	mouse(flatte.MouseMotion, 25, 0) // "six"
	if got := a.SelectedText(); got != "four five\nsix" {
		t.Fatalf("line drag selected %q", got)
	}
	mouse(flatte.MouseRelease, 25, 0)
}

// A release outside the input (a terminal's, with no button or caret), or
// motion with no button down, ends the drag: hovering afterwards selects
// nothing.
func TestDragEndsWhereverItIsReleased(t *testing.T) {
	press := flatte.MouseEvent{Target: "x", Button: flatte.MouseLeft, Action: flatte.MousePress, HasCaret: true, Caret: 1, Clicks: 1}
	hover := flatte.MouseEvent{Target: "x", Action: flatte.MouseMotion, HasCaret: true, Caret: 4}
	for _, end := range []flatte.MouseEvent{
		{Target: "other", Action: flatte.MouseRelease},
		{Target: "x", Action: flatte.MouseMotion, HasCaret: true, Caret: 2},
	} {
		for name, newInput := range inputs() {
			in := newInput()
			typeIn(in, nil, "abcdef")
			in.Handle("x", press, nil)
			in.Handle("x", end, nil)
			drag := hover
			drag.Button = flatte.MouseLeft
			in.Handle("x", drag, nil)
			if got := in.SelectedText(); got != "" {
				t.Errorf("%s: after %+v a drag motion selected %q", name, end, got)
			}
		}
	}
}
