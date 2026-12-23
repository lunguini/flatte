package flatui

import (
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/lunguini/flatte"
)

// The editing commands every text input has: the IDs of its context menu's
// items (EditMenu), and what Do runs — an app's own Edit menu may use them
// too.
const (
	EditUndo      = "flatui.edit.undo"
	EditRedo      = "flatui.edit.redo"
	EditCut       = "flatui.edit.cut"
	EditCopy      = "flatui.edit.copy"
	EditPaste     = "flatui.edit.paste"
	EditDelete    = "flatui.edit.delete"
	EditSelectAll = "flatui.edit.selectAll"
)

// Clipboard is what an input needs to cut, copy, and paste: flatte.Effects.
// ReadClipboard's answer comes back as a ClipboardEvent, for Handle.
type Clipboard interface {
	SetClipboard(text string)
	ReadClipboard()
}

// EditCommand is the editing command key asks for, "" for none: ⌘ (or Ctrl)
// with X, C, V, Z, or ⇧Z, Ctrl+Y (redo, except on a Mac, where ⌃Y yanks),
// and ⌘A.
func EditCommand(key flatte.KeyEvent) string {
	if key.Key == flatte.KeyCtrlC && key.Mod&^flatte.ModCtrl == 0 {
		return EditCopy
	}
	if key.Key != flatte.KeyCharacter {
		return ""
	}
	shift := key.Mod.Contains(flatte.ModShift)
	mod := key.Mod &^ flatte.ModShift
	if mod != flatte.ModSuper && mod != flatte.ModCtrl {
		return ""
	}
	switch r := key.Rune | 0x20; { // either case
	case r == 'z' && shift:
		return EditRedo
	case shift:
		return ""
	case r == 'z':
		return EditUndo
	case r == 'y' && mod == flatte.ModCtrl && !macKeys: // a Mac's ⌃Y yanks
		return EditRedo
	case r == 'x':
		return EditCut
	case r == 'c':
		return EditCopy
	case r == 'v':
		return EditPaste
	case r == 'a' && mod == flatte.ModSuper: // Ctrl+A goes to the line's start
		return EditSelectAll
	}
	return ""
}

// macKeys is whether the ⌃ keys are the Mac text system's (⌃F, ⌃B, ⌃N,
// ⌃P, ⌃D, ⌃H, ⌃T, ⌃O, ⌃Y): a Mac's commands use ⌘, so ⌃ is the text's.
// Elsewhere Ctrl+F, Ctrl+N and the like are the app's commands (find, new).
var macKeys = runtime.GOOS == "darwin"

// macControlKeys are the ⌃ keys that are a plain key in another name.
var macControlKeys = map[rune]flatte.Key{
	'f': flatte.KeyRight, 'b': flatte.KeyLeft, 'n': flatte.KeyDown, 'p': flatte.KeyUp,
	'd': flatte.KeyDelete, 'h': flatte.KeyBackspace,
}

// removedText is what a deletion took out of before to leave after.
func removedText(before, after string) string {
	p := 0
	for p < len(after) && before[p] == after[p] {
		p++
	}
	s := 0
	for s < len(after)-p && before[len(before)-1-s] == after[len(after)-1-s] {
		s++
	}
	return before[p : len(before)-s]
}

// transposed is line with the graphemes either side of byte at swapped
// (the last two when at is the end), and the cursor after them; ok is
// false when there are not two.
func transposed(line string, at int) (string, int, bool) {
	if at >= len(line) {
		at = prevGraphemeBoundary(line, len(line))
	}
	if at <= 0 {
		return line, at, false
	}
	a, b := prevGraphemeBoundary(line, at), nextGraphemeBoundary(line, at)
	return line[:a] + line[at:b] + line[a:at] + line[b:], b, true
}

// editMenu is an input's context menu.
func editMenu(undo, redo, selected, text bool) []flatte.MenuItem {
	item := func(id, label string, r rune, mod flatte.Mod, on bool) flatte.MenuItem {
		return flatte.MenuItem{ID: id, Label: label, Disabled: !on, Keys: []flatte.KeyEvent{{Key: flatte.KeyCharacter, Rune: r, Mod: flatte.ModSuper | mod}}}
	}
	del := item(EditDelete, "Delete", 0, 0, selected)
	del.Keys = nil
	return []flatte.MenuItem{
		item(EditUndo, "Undo", 'z', 0, undo),
		item(EditRedo, "Redo", 'z', flatte.ModShift, redo),
		{Separator: true},
		item(EditCut, "Cut", 'x', 0, selected),
		item(EditCopy, "Copy", 'c', 0, selected),
		item(EditPaste, "Paste", 'v', 0, true),
		del,
		{Separator: true},
		item(EditSelectAll, "Select All", 'a', 0, text),
	}
}

// editState is an input's text, cursor, and selection, as it was.
type editState struct {
	value    string
	at, from int // cursor and, when selected, the selection's other end
	selected bool
	before   *editState
	n        int // states, this one included
}

// editHistory is what can be undone and redone. It is a value whose states
// are never changed, so a copied input has its own.
type editHistory struct {
	undo, redo *editState
	value      string // the text these states belong to
	typedAt    int    // where the last typed rune ended; -1: not typing
	recording  bool
}

const maxUndo = 200

func (h *editHistory) changed() {
	if !h.recording {
		*h = editHistory{}
	}
}

func push(list *editState, s editState) *editState {
	s.before, s.n = list, 1
	if list != nil {
		s.n = list.n + 1
	}
	if s.n > 2*maxUndo { // keep the newest half
		var kept []editState
		for e := &s; e != nil && len(kept) < maxUndo; e = e.before {
			kept = append(kept, *e)
		}
		list = nil
		for i := len(kept) - 1; i >= 0; i-- {
			list = push(list, kept[i])
		}
		return list
	}
	return &s
}

// input is what TextField and Textarea share.
type input interface {
	SelectedText() string
	InsertText(string)
	SelectAll()
	Edit(flatte.KeyEvent) bool
	HandleMouse(id string, e flatte.MouseEvent) bool
	removeSelection()
	edits() *editHistory
	state() editState
	restore(editState)
}

// editing runs fn and remembers what it changed. typed is text typed, which
// undoes together with what was typed just before it, word by word.
func editing(in input, typed string, fn func()) {
	was, h := in.state(), in.edits()
	h.recording = true
	fn()
	h.recording = false
	now := in.state()
	if now.value == was.value {
		return
	}
	joins := typed != "" && !was.selected && h.undo != nil && h.typedAt == was.at && h.value == was.value &&
		(strings.TrimSpace(typed) != "" || !endsInWord(was.value[:was.at]))
	if !joins {
		h.undo = push(h.undo, was)
	}
	h.redo = nil
	h.typedAt, h.value = -1, now.value
	if typed != "" {
		h.typedAt = now.at
	}
}

func endsInWord(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return s != "" && strings.TrimSpace(string(r)) != ""
}

// do runs an editing command; it reports whether cmd is one.
func do(in input, cmd string, clip Clipboard) bool {
	h := in.edits()
	step := func(from, to **editState) {
		if *from == nil {
			return
		}
		was, now := **from, in.state()
		*from, *to = was.before, push(*to, now)
		h.typedAt, h.value = -1, was.value
		in.restore(was)
	}
	switch cmd {
	case EditUndo:
		step(&h.undo, &h.redo)
	case EditRedo:
		step(&h.redo, &h.undo)
	case EditCut, EditCopy:
		text := in.SelectedText()
		if text == "" {
			return true
		}
		clip.SetClipboard(text)
		if cmd == EditCut {
			editing(in, "", in.removeSelection)
		}
	case EditPaste:
		clip.ReadClipboard()
	case EditDelete:
		editing(in, "", in.removeSelection)
	case EditSelectAll:
		in.SelectAll()
	default:
		return false
	}
	return true
}

// Only text-changing keys in Edit need undo snapshots.
func keyEditsText(e flatte.KeyEvent) bool {
	switch e.Key {
	case flatte.KeyBackspace, flatte.KeyDelete, flatte.KeyEnter:
		return true
	case flatte.KeyCharacter:
		switch e.Mod {
		case 0, flatte.ModShift:
			return true
		case flatte.ModCtrl:
			switch e.Rune | 0x20 { // either case
			case 'u', 'k', 'w', 'd', 'h', 't', 'o', 'y':
				return true
			}
		case flatte.ModAlt:
			return e.Rune == 'd'
		}
	}
	return false
}

func handle(in input, id string, ev flatte.Event, clip Clipboard) (used bool) {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		if do(in, EditCommand(e), clip) {
			return true
		}
		if !keyEditsText(e) {
			return in.Edit(e)
		}
		typed := ""
		if e.Key == flatte.KeyCharacter && e.Mod&^flatte.ModShift == 0 {
			typed = string(e.Rune)
		}
		editing(in, typed, func() { used = in.Edit(e) })
	case flatte.PasteEvent:
		paste(in, e.Text)
		return true
	case flatte.ClipboardEvent:
		paste(in, e.Text)
		return true
	case flatte.MouseEvent:
		if e.Action != flatte.MousePress || !e.Clear || e.Target != id || e.Button != flatte.MouseLeft {
			return in.HandleMouse(id, e)
		}
		editing(in, "", func() { used = in.HandleMouse(id, e) })
	case flatte.MenuEvent:
		return e.Target == id && do(in, e.ID, clip)
	}
	return used
}

func paste(in input, text string) {
	if text != "" {
		editing(in, "", func() { in.InsertText(text) })
	}
}

// Handle applies ev to the field laid out with id, and reports whether it
// used it. It is the whole of a one-line text input: give it the field's
// keys while it has focus (after the app's own: Enter, Esc, Tab, and ↑/↓
// when they move a list), pastes and clipboard answers, the pointer events
// that target id, and choices from its context menu (EditMenu). clip is
// the app's Effects. What it changes can be undone. In a terminal app
// where Ctrl+C quits, take that first.
//
// The keys are the platforms' standard text bindings (⌘ is Super: the
// Command key on a Mac, the Windows key elsewhere; ⌥ is Alt):
//
//	←/→                  a grapheme; a selection collapses to that edge
//	⌥←/⌥→, Ctrl+←/→      a word
//	⌘←/⌘→, Home/End      the start or end (Ctrl+Home/End too)
//	⇧↑/⇧↓, ⌘↑/↓, ⌥↑/↓    the start or end, as a Mac field; plain ↑/↓ are the app's
//	Shift with any move  selects
//	⌫/⌦                  a grapheme or the selection
//	⌥⌫/⌥⌦, Ctrl+⌫/⌦      a word
//	⌘⌫/⌘⌦                to the start or end
//	⌘A                   selects everything
//	⌘X/C/V, Ctrl+X/C/V   cut, copy, paste (EditCommand)
//	⌘Z, ⇧⌘Z              undo, redo (Ctrl+Z, Ctrl+⇧Z, and Ctrl+Y off a Mac)
//	Ctrl+A/E             the start or end (a terminal's line keys)
//	Ctrl+U/K/W           delete to the start, to the end, a word back
//	Alt+B/F/D            a word back, forward, delete forward (a terminal's ⌥←/→)
//	⌃F/B/D/H/T/Y (Mac)   →, ←, ⌦, ⌫, transpose, yank what ⌃K/U/W deleted
//
// ⌃N and ⌃P stay the app's, as ↑/↓ do. Off a Mac, the other Ctrl letters
// stay the app's commands (Ctrl+F is find). The pointer: a click places
// the caret, Shift+click extends the selection, a drag selects, a double
// click selects a word (a drag then extends by words), a triple click
// selects everything; a drag that leaves the field keeps selecting (the
// host keeps it targeted) and the field scrolls to follow. To give a key
// another meaning, take it before calling Handle.
func (f *TextField) Handle(id string, ev flatte.Event, clip Clipboard) bool {
	f.discardStaleHistory()
	return handle(f, id, ev, clip)
}

// Do runs an editing command (EditCopy and the like, from a menu of the
// app's own); it reports whether cmd is one.
func (f *TextField) Do(cmd string, clip Clipboard) bool {
	f.discardStaleHistory()
	return do(f, cmd, clip)
}

// EditMenu is the field's context menu, for App.ContextMenu to return for
// its ID; Handle takes the choice.
func (f *TextField) EditMenu() []flatte.MenuItem {
	return editMenu(f.CanUndo(), f.CanRedo(), f.SelectedText() != "", f.Value != "")
}

// CanUndo and CanRedo report whether Handle or Do changed the field in a
// way to undo, or to redo.
func (f *TextField) CanUndo() bool { return f.history.undo != nil && f.history.value == f.Value }
func (f *TextField) CanRedo() bool { return f.history.redo != nil && f.history.value == f.Value }

func (f *TextField) removeSelection()    { f.clampCursor(); f.deleteSelection() }
func (f *TextField) edits() *editHistory { return &f.history }

func (f *TextField) discardStaleHistory() {
	// Apps can assign Value directly.
	if (f.history.undo != nil || f.history.redo != nil) && f.history.value != f.Value {
		f.history = editHistory{}
	}
}

func (f *TextField) state() editState {
	f.clampCursor()
	s := editState{value: f.Value, at: f.Cursor}
	if _, _, ok := f.Selection(); ok {
		s.from, s.selected = f.selectionAnchor, true
	}
	return s
}

func (f *TextField) restore(s editState) {
	f.Value = s.value
	f.SetCursor(s.at)
	f.selectionAnchor, f.selectionActive = s.from, s.selected
}

// Handle applies ev to the textarea laid out with id, as TextField.Handle
// does: the whole of a multi-line text input, given its keys while it has
// focus, pastes and clipboard answers, pointer events, and menu choices.
// The keys are TextField's, by line where a field goes to its start or
// end, plus the rows:
//
//	↑/↓                  a row, keeping the goal column (the host's row
//	                     when the event HasCaret); a selection collapses first
//	⌘↑/⌘↓, Ctrl+Home/End the text's start or end
//	⌥↑/⌥↓, Ctrl+↑/↓      the paragraph's start or end, then the one before or after
//	Page Up/Down         a screenful of rows (the height SetSize gave)
//	⌘←/⌘→, Home/End      the line's start or end
//	Shift with any move  selects
//	↩, ⇧↩, ⌥↩            a line break; ⌘↩ and Ctrl+Enter stay the app's
//	Ctrl+A/E             the line's start or end
//	Ctrl+K               to the line's end, or the line break at its end
//	⌃F/B/N/P (Mac)       →, ←, ↓, ↑
//	⌃D/H/T/O/Y (Mac)     ⌦, ⌫, transpose, a line break after the cursor, yank
//
// Tab stays the app's (focus moves on), Esc too. An app that wants ↑/↓
// for itself — a history, a completion list — takes them before calling
// Handle:
//
//	if key.Key == flatte.KeyUp && s.ta.Row() == 0 {
//		s.history.Back()
//		return
//	}
//	s.ta.Handle("message", key, fx)
//
// The pointer is HandleMouse's. Size the textarea from its node's rect
// (SetSize, from the LayoutEvent) so rows, soft-wrap, and Page Up/Down
// follow what is shown.
func (t *Textarea) Handle(id string, ev flatte.Event, clip Clipboard) bool {
	return handle(t, id, ev, clip)
}

// Do, EditMenu, CanUndo, and CanRedo are TextField's.
func (t *Textarea) Do(cmd string, clip Clipboard) bool { return do(t, cmd, clip) }

func (t *Textarea) EditMenu() []flatte.MenuItem {
	return editMenu(t.CanUndo(), t.CanRedo(), t.SelectedText() != "", t.Value() != "")
}

func (t *Textarea) CanUndo() bool { return t.history.undo != nil }
func (t *Textarea) CanRedo() bool { return t.history.redo != nil }

// HandleMouse applies pointer editing for the textarea laid out with id: a
// press places the cursor (Shift selects to it), a drag selects, a double
// click selects a word and a triple click a line, and dragging after
// either extends the selection by words or lines. A release, or a motion
// with no button down, ends a drag wherever it lands. It reports whether
// the event belonged to this textarea; focus is the app's.
func (t *Textarea) HandleMouse(id string, e flatte.MouseEvent) bool {
	if t.mouseClicks > 0 && dragEnds(e) {
		t.mouseClicks = 0
		return e.Target == id
	}
	if e.Target != id || e.Button != flatte.MouseLeft || !e.HasCaret {
		return false
	}
	switch e.Action {
	case flatte.MousePress:
		t.mouseClicks = min(max(e.Clicks, 1), 3)
		switch {
		case t.mouseClicks > 1:
			t.mouseFrom, t.mouseTo = t.unitAt(e.Caret, t.mouseClicks)
			t.MoveTo(t.mouseFrom)
			t.MoveToSelecting(t.mouseTo)
		case e.Mod.Contains(flatte.ModShift):
			t.MoveToSelecting(e.Caret)
		default:
			t.MoveTo(e.Caret)
		}
	case flatte.MouseMotion:
		switch t.mouseClicks {
		case 0:
			return false
		case 1:
			t.MoveToSelecting(e.Caret)
		default:
			// The first word (line) stays selected; the selection grows a
			// whole word (line) at a time towards the pointer.
			a, b := t.unitAt(e.Caret, t.mouseClicks)
			if a < t.mouseFrom {
				t.MoveTo(t.mouseTo)
				t.MoveToSelecting(a)
			} else {
				t.MoveTo(t.mouseFrom)
				t.MoveToSelecting(max(b, t.mouseTo))
			}
		}
	case flatte.MouseRelease:
		t.mouseClicks = 0
	default:
		return false
	}
	return true
}

// unitAt is the word (clicks 2) or line (3) at byte offset, as offsets.
func (t *Textarea) unitAt(offset, clicks int) (from, to int) {
	t.moveTo(offset)
	line := t.lines[t.row]
	a, b := 0, len(line)
	if clicks == 2 {
		a, b = fieldWordRange(line, t.col)
	}
	start := t.offsetOf(TextPosition{Row: t.row})
	return start + a, start + b
}

// dragEnds reports that e ends a pointer drag: the button's release (a
// terminal may report it outside the input, with no button), or motion
// with no button down (the release was lost).
func dragEnds(e flatte.MouseEvent) bool {
	return e.Action == flatte.MouseRelease || e.Action == flatte.MouseMotion && e.Button == flatte.MouseNone
}

func (t *Textarea) removeSelection()    { t.ensure(); t.deleteSelection(); t.keepVisible() }
func (t *Textarea) edits() *editHistory { return &t.history }

func (t *Textarea) state() editState {
	t.ensure()
	s := editState{value: t.Value(), at: t.offsetOf(TextPosition{Row: t.row, Col: t.col})}
	if _, ok := t.Selection(); ok {
		s.from, s.selected = t.offsetOf(TextPosition{Row: t.anchorRow, Col: t.anchorCol}), true
	}
	return s
}

func (t *Textarea) restore(s editState) {
	t.lines = strings.Split(s.value, "\n")
	t.ClearSelection()
	if s.selected {
		t.MoveTo(s.from)
		t.MoveToSelecting(s.at)
		return
	}
	t.MoveTo(s.at)
}
