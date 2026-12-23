package flatui

import (
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// TextField is a single-line editable string. Cursor is a byte offset into
// Value; the movement and edit methods keep it on a grapheme-cluster boundary
// so multi-rune clusters (combining marks, ZWJ emoji, regional-indicator flags)
// are treated as indivisible units and never split. SetCursor and the edit
// methods preserve the byte-offset API while normalizing offsets to grapheme
// boundaries; clampCursor additionally guards against a manually-set offset
// landing inside a UTF-8 rune. Changing the text outside Handle or Do starts
// a new undo history.
type TextField struct {
	Value                string
	Cursor               int
	selectionActive      bool
	selectionAnchor      int
	mouseSelecting       bool
	mouseMode            int
	mouseStart, mouseEnd int
	history              editHistory
	killed               string // what ⌃K, ⌃U, or ⌃W last deleted, for ⌃Y
}

func (f *TextField) Insert(r rune) {
	f.clampCursor()
	f.deleteSelection()
	text := string(r)
	f.setValue(f.Value[:f.Cursor] + text + f.Value[f.Cursor:])
	f.Cursor += len(text)
}

// InsertText inserts s at the cursor, replacing the selection. Newlines and
// carriage returns are dropped because TextField is single-line.
func (f *TextField) InsertText(s string) {
	f.clampCursor()
	f.deleteSelection()
	clean := make([]rune, 0, len(s))
	for _, r := range s {
		if r != '\n' && r != '\r' {
			clean = append(clean, r)
		}
	}
	text := string(clean)
	f.setValue(f.Value[:f.Cursor] + text + f.Value[f.Cursor:])
	f.Cursor += len(text)
}

func (f *TextField) Backspace() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	if f.Cursor == 0 {
		return
	}
	start := prevGraphemeBoundary(f.Value, f.Cursor)
	f.setValue(f.Value[:start] + f.Value[f.Cursor:])
	f.Cursor = start
}

func (f *TextField) Delete() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	if f.Cursor >= len(f.Value) {
		return
	}
	end := nextGraphemeBoundary(f.Value, f.Cursor)
	f.setValue(f.Value[:f.Cursor] + f.Value[end:])
}

func (f *TextField) MoveLeft() {
	f.clampCursor()
	f.Cursor = prevGraphemeBoundary(f.Value, f.Cursor)
	f.ClearSelection()
}

func (f *TextField) MoveRight() {
	f.clampCursor()
	f.Cursor = nextGraphemeBoundary(f.Value, f.Cursor)
	f.ClearSelection()
}

func (f *TextField) MoveLeftSelecting() {
	f.startSelection()
	f.clampCursor()
	f.Cursor = prevGraphemeBoundary(f.Value, f.Cursor)
}

func (f *TextField) MoveRightSelecting() {
	f.startSelection()
	f.clampCursor()
	f.Cursor = nextGraphemeBoundary(f.Value, f.Cursor)
}

func (f *TextField) MoveWordLeft() {
	f.clampCursor()
	f.Cursor = prevWordBoundary(f.Value, f.Cursor)
	f.ClearSelection()
}

func (f *TextField) MoveWordRight() {
	f.clampCursor()
	f.Cursor = nextWordBoundary(f.Value, f.Cursor)
	f.ClearSelection()
}

func (f *TextField) MoveWordLeftSelecting() {
	f.startSelection()
	f.clampCursor()
	f.Cursor = prevWordBoundary(f.Value, f.Cursor)
}

func (f *TextField) MoveWordRightSelecting() {
	f.startSelection()
	f.clampCursor()
	f.Cursor = nextWordBoundary(f.Value, f.Cursor)
}

func (f *TextField) DeleteWordLeft() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	if f.Cursor == 0 {
		return
	}
	start := prevWordBoundary(f.Value, f.Cursor)
	f.setValue(f.Value[:start] + f.Value[f.Cursor:])
	f.Cursor = start
}

func (f *TextField) DeleteWordRight() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	if f.Cursor >= len(f.Value) {
		return
	}
	end := nextWordBoundary(f.Value, f.Cursor)
	f.setValue(f.Value[:f.Cursor] + f.Value[end:])
}

// MoveStart and MoveEnd put the cursor at the start or end of the value;
// the Selecting forms extend the selection there.
func (f *TextField) MoveStart() { f.SetCursor(0) }
func (f *TextField) MoveEnd()   { f.SetCursor(len(f.Value)) }

func (f *TextField) MoveStartSelecting() {
	f.startSelection()
	f.Cursor = 0
}

func (f *TextField) MoveEndSelecting() {
	f.startSelection()
	f.Cursor = len(f.Value)
}

// SelectAll selects the whole value, the cursor at its end.
func (f *TextField) SelectAll() {
	f.selectionAnchor, f.selectionActive = 0, true
	f.Cursor = len(f.Value)
}

// DeleteToStart and DeleteToEnd delete from the cursor to the start or end
// (or the selection, when there is one).
func (f *TextField) DeleteToStart() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	f.setValue(f.Value[f.Cursor:])
	f.Cursor = 0
}

func (f *TextField) DeleteToEnd() {
	f.clampCursor()
	if f.deleteSelection() {
		return
	}
	f.setValue(f.Value[:f.Cursor])
}

// Edit applies key as a native one-line text field does, and reports
// whether it was an editing key. Handle adds the clipboard, undo, and the
// pointer; the table of what each key does is on Handle.
func (f *TextField) Edit(key flatte.KeyEvent) bool {
	shift := key.Mod.Contains(flatte.ModShift)
	super := key.Mod.Contains(flatte.ModSuper)
	word := key.Mod.Contains(flatte.ModAlt) || key.Mod.Contains(flatte.ModCtrl)
	switch key.Key {
	case flatte.KeyCharacter:
		switch {
		case key.Mod&^flatte.ModShift == 0:
			f.Insert(key.Rune)
		case super && (key.Rune == 'a' || key.Rune == 'A') && key.Mod&^(flatte.ModSuper|flatte.ModShift) == 0:
			f.SelectAll()
		case key.Mod == flatte.ModCtrl:
			return f.control(unicode.ToLower(key.Rune))
		case key.Mod == flatte.ModAlt:
			// Readline's word keys; macOS terminals send Option+Left and
			// Option+Right as Alt+B and Alt+F by default.
			switch key.Rune {
			case 'b':
				f.MoveWordLeft()
			case 'f':
				f.MoveWordRight()
			case 'd':
				f.DeleteWordRight()
			default:
				return false
			}
		default:
			return false
		}
	case flatte.KeyUp, flatte.KeyDown:
		// A Mac field's ⇧↑, ⌘↑ and ⌥↑ go to its start (↓: its end); plain
		// ↑/↓ and Ctrl stay the app's (a list under a search field).
		if !shift && !super && !key.Mod.Contains(flatte.ModAlt) {
			return false
		}
		up := key.Key == flatte.KeyUp
		switch {
		case shift && up:
			f.MoveStartSelecting()
		case shift:
			f.MoveEndSelecting()
		case up:
			f.MoveStart()
		default:
			f.MoveEnd()
		}
	case flatte.KeyLeft, flatte.KeyRight:
		left := key.Key == flatte.KeyLeft
		switch {
		case super && shift && left:
			f.MoveStartSelecting()
		case super && shift:
			f.MoveEndSelecting()
		case super && left:
			f.MoveStart()
		case super:
			f.MoveEnd()
		case word && shift && left:
			f.MoveWordLeftSelecting()
		case word && shift:
			f.MoveWordRightSelecting()
		case word && left:
			f.MoveWordLeft()
		case word:
			f.MoveWordRight()
		case shift && left:
			f.MoveLeftSelecting()
		case shift:
			f.MoveRightSelecting()
		default:
			// A selection collapses to the edge the arrow points at.
			if start, end, ok := f.Selection(); ok && left {
				f.SetCursor(start)
			} else if ok {
				f.SetCursor(end)
			} else if left {
				f.MoveLeft()
			} else {
				f.MoveRight()
			}
		}
	case flatte.KeyHome, flatte.KeyEnd:
		home := key.Key == flatte.KeyHome
		switch {
		case shift && home:
			f.MoveStartSelecting()
		case shift:
			f.MoveEndSelecting()
		case home:
			f.MoveStart()
		default:
			f.MoveEnd()
		}
	case flatte.KeyBackspace:
		switch {
		case super:
			f.DeleteToStart()
		case word:
			f.DeleteWordLeft()
		default:
			f.Backspace()
		}
	case flatte.KeyDelete:
		switch {
		case super:
			f.DeleteToEnd()
		case word:
			f.DeleteWordRight()
		default:
			f.Delete()
		}
	default:
		return false
	}
	return true
}

// control applies Ctrl with r: the terminal's line keys everywhere, and on
// a Mac the text system's ⌃ keys (⌃N and ⌃P, a field's ↓ and ↑, stay the
// app's, as the arrows do).
func (f *TextField) control(r rune) bool {
	switch r {
	case 'a':
		f.MoveStart()
	case 'e':
		f.MoveEnd()
	case 'u':
		f.kill(f.DeleteToStart)
	case 'k':
		f.kill(f.DeleteToEnd)
	case 'w':
		f.kill(f.DeleteWordLeft)
	default:
		if !macKeys {
			return false
		}
		switch r {
		case 'f', 'b', 'd', 'h':
			return f.Edit(flatte.KeyEvent{Key: macControlKeys[r]})
		case 't':
			f.clampCursor()
			f.ClearSelection()
			if value, at, ok := transposed(f.Value, f.Cursor); ok {
				f.setValue(value)
				f.Cursor = at
			}
		case 'y':
			if f.killed != "" {
				f.InsertText(f.killed)
			}
		default:
			return false
		}
	}
	return true
}

// kill runs del and keeps what it deleted for ⌃Y.
func (f *TextField) kill(del func()) {
	before := f.Value
	del()
	if gone := removedText(before, f.Value); gone != "" {
		f.killed = gone
	}
}

func (f *TextField) SetCursor(cursor int) {
	f.Cursor = cursor
	f.clampCursor()
	f.ClearSelection()
}

// Selection returns the selected byte range, normalized as [start,end). The
// range is false when no non-empty selection is active.
func (f TextField) Selection() (start, end int, ok bool) {
	if !f.selectionActive {
		return 0, 0, false
	}
	cursor := f.clampedOffset(f.Cursor)
	anchor := f.clampedOffset(f.selectionAnchor)
	if cursor == anchor {
		return 0, 0, false
	}
	if anchor < cursor {
		return anchor, cursor, true
	}
	return cursor, anchor, true
}

func (f TextField) SelectedText() string {
	start, end, ok := f.Selection()
	if !ok {
		return ""
	}
	return f.Value[start:end]
}

func (f *TextField) ClearSelection() {
	f.selectionActive = false
	f.selectionAnchor = 0
}

// CursorColumn returns the cursor offset in display cells within the
// rendered value (wide runes count their terminal width, not their byte
// or rune count).
func (f TextField) CursorColumn() int {
	f.clampCursor()
	return lipgloss.Width(f.Value[:f.Cursor])
}

// Layout returns the field as a layout.Input node with the given ID, showing
// the value, caret, and selection. focused is the app's focus decision: the
// focused Input's caret places the frame cursor.
func (f TextField) Layout(id string, focused bool) layout.Input {
	f.clampCursor()
	in := layout.Input{NodeBase: layout.NodeBase{ID: id}, Value: f.Value, Caret: f.Cursor, Focused: focused}
	if start, end, ok := f.Selection(); ok {
		in.SelStart, in.SelEnd = start, end
	}
	return in
}

func (f *TextField) startSelection() {
	f.clampCursor()
	if !f.selectionActive {
		f.selectionAnchor = f.Cursor
		f.selectionActive = true
	}
}

func (f *TextField) setValue(value string) {
	if f.Value != value {
		f.history.changed()
	}
	f.Value = value
}

func (f *TextField) deleteSelection() bool {
	start, end, ok := f.Selection()
	if !ok {
		f.ClearSelection() // a collapsed selection must not outlive an edit
		return false
	}
	f.setValue(f.Value[:start] + f.Value[end:])
	f.Cursor = start
	f.ClearSelection()
	return true
}

func (f TextField) clampedOffset(offset int) int {
	f.Cursor = offset
	f.clampCursor()
	return f.Cursor
}

func (f *TextField) clampCursor() {
	if f.Cursor < 0 {
		f.Cursor = 0
	}
	if f.Cursor > len(f.Value) {
		f.Cursor = len(f.Value)
	}
	for f.Cursor > 0 && f.Cursor < len(f.Value) && !utf8.RuneStart(f.Value[f.Cursor]) {
		f.Cursor--
	}
	f.Cursor = graphemeBoundaryAtOrBefore(f.Value, f.Cursor)
}

// graphemeBoundaryAtOrBefore returns pos when it is a grapheme boundary, or
// the start of the containing cluster when pos falls inside one. The result
// is always a byte offset into s and is clamped to [0,len(s)].
func graphemeBoundaryAtOrBefore(s string, pos int) int {
	if pos <= 0 {
		return 0
	}
	if pos >= len(s) {
		return len(s)
	}
	// nextGraphemeBoundary is strict (it returns the end of the cluster that
	// contains pos), so asking about the preceding byte distinguishes an exact
	// boundary from an offset inside the preceding cluster.
	if nextGraphemeBoundary(s, pos-1) == pos {
		return pos
	}
	return prevGraphemeBoundary(s, pos)
}

// prevGraphemeBoundary returns the byte offset of the grapheme-cluster boundary
// immediately before pos (0 when pos is at or before the start).
func prevGraphemeBoundary(s string, pos int) int {
	prev := 0
	state := -1
	rest := s
	at := 0
	for rest != "" && at < pos {
		var cluster string
		cluster, rest, _, state = uniseg.StepString(rest, state)
		next := at + len(cluster)
		if next >= pos {
			return at
		}
		at = next
		prev = at
	}
	return prev
}

// nextGraphemeBoundary returns the byte offset of the grapheme-cluster boundary
// immediately after pos (len(s) when pos is at or past the end).
func nextGraphemeBoundary(s string, pos int) int {
	state := -1
	rest := s
	at := 0
	for rest != "" {
		var cluster string
		cluster, rest, _, state = uniseg.StepString(rest, state)
		next := at + len(cluster)
		if next > pos {
			return next
		}
		at = next
	}
	return len(s)
}

type textCluster struct {
	start int
	end   int
	word  bool
}

func wordClusters(s string) []textCluster {
	var clusters []textCluster
	state := -1
	rest := s
	at := 0
	for rest != "" {
		cluster, next, _, nextState := uniseg.StepString(rest, state)
		end := at + len(cluster)
		clusters = append(clusters, textCluster{
			start: at,
			end:   end,
			word:  isWordCluster(cluster),
		})
		rest, state, at = next, nextState, end
	}
	return clusters
}

func isWordCluster(cluster string) bool {
	for _, r := range cluster {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_' {
			return true
		}
	}
	return false
}

func prevWordBoundary(s string, pos int) int {
	if pos <= 0 {
		return 0
	}
	if pos > len(s) {
		pos = len(s)
	}
	clusters := wordClusters(s)
	i := len(clusters) - 1
	for i >= 0 && clusters[i].start >= pos {
		i--
	}
	for i >= 0 && !clusters[i].word {
		i--
	}
	if i < 0 {
		return 0
	}
	for i >= 0 && clusters[i].word {
		i--
	}
	return clusters[i+1].start
}

func nextWordBoundary(s string, pos int) int {
	if pos >= len(s) {
		return len(s)
	}
	if pos < 0 {
		pos = 0
	}
	clusters := wordClusters(s)
	i := 0
	for i < len(clusters) && clusters[i].end <= pos {
		i++
	}
	for i < len(clusters) && !clusters[i].word {
		i++
	}
	if i >= len(clusters) {
		return len(s)
	}
	for i < len(clusters) && clusters[i].word {
		i++
	}
	return clusters[i-1].end
}

// HandleMouse applies pointer editing for the input laid out with id. It
// handles normal/Shift placement and drag, double-click word selection
// (a drag extends it by words), triple-click SelectAll, and the native
// clear affordance. A release, or a motion with no button down, ends a
// drag wherever it lands. It reports whether the event belonged to this
// field. Apps still own focus policy.
func (f *TextField) HandleMouse(id string, e flatte.MouseEvent) bool {
	if f.mouseSelecting && dragEnds(e) {
		f.mouseSelecting = false
		return e.Target == id
	}
	if e.Target != id || e.Button != flatte.MouseLeft {
		return false
	}
	if e.Action == flatte.MousePress && e.Clear {
		f.setValue("")
		f.SetCursor(0)
		f.mouseSelecting = false
		return true
	}
	if !e.HasCaret {
		return false
	}
	at := f.clampedOffset(e.Caret)
	switch e.Action {
	case flatte.MousePress:
		f.mouseSelecting = true
		f.mouseMode = max(e.Clicks, 1)
		switch {
		case e.Clicks >= 3:
			f.SelectAll()
		case e.Clicks == 2:
			a, b := fieldWordRange(f.Value, at)
			f.selectionAnchor, f.selectionActive, f.Cursor = a, true, b
			f.mouseStart, f.mouseEnd = a, b
		case e.Mod.Contains(flatte.ModShift):
			f.startSelection()
			f.Cursor = at
		default:
			f.SetCursor(at)
		}
	case flatte.MouseMotion:
		if !f.mouseSelecting {
			return false
		}
		if f.mouseMode >= 3 {
			return true
		}
		if f.mouseMode == 2 {
			a, b := fieldWordRange(f.Value, at)
			f.selectionActive = true
			if a < f.mouseStart {
				f.selectionAnchor, f.Cursor = f.mouseEnd, a
			} else {
				f.selectionAnchor, f.Cursor = f.mouseStart, b
			}
		} else {
			f.startSelection()
			f.Cursor = at
		}
	case flatte.MouseRelease:
		f.mouseSelecting = false
	default:
		return false
	}
	return true
}

func fieldWordRange(value string, at int) (int, int) {
	if value == "" {
		return 0, 0
	}
	if at >= len(value) {
		at = len(value) - 1
	}
	offset, state := 0, -1
	rest := value
	for rest != "" {
		word, next, nextState := uniseg.FirstWordInString(rest, state)
		end := offset + len(word)
		if at < end {
			return offset, end
		}
		offset, rest, state = end, next, nextState
	}
	return len(value), len(value)
}
