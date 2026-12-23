package flatui

import (
	"unicode"

	"github.com/lunguini/flatte"
)

// Edit applies key as a native multi-line text area does, and reports
// whether it was an editing key. Handle adds the clipboard, undo, and the
// pointer; the table of what each key does is on Handle.
func (t *Textarea) Edit(key flatte.KeyEvent) bool {
	shift := key.Mod.Contains(flatte.ModShift)
	super := key.Mod.Contains(flatte.ModSuper)
	word := key.Mod.Contains(flatte.ModAlt) || key.Mod.Contains(flatte.ModCtrl)
	switch key.Key {
	case flatte.KeyCharacter:
		switch {
		case key.Mod&^flatte.ModShift == 0:
			t.Insert(key.Rune)
		case super && (key.Rune == 'a' || key.Rune == 'A') && key.Mod&^(flatte.ModSuper|flatte.ModShift) == 0:
			t.SelectAll()
		case key.Mod == flatte.ModCtrl:
			return t.control(unicode.ToLower(key.Rune))
		case key.Mod == flatte.ModAlt:
			// Readline's word keys, as TextField.Edit.
			switch key.Rune {
			case 'b':
				t.MoveWordLeft()
			case 'f':
				t.MoveWordRight()
			case 'd':
				t.DeleteWordRight()
			default:
				return false
			}
		default:
			return false
		}
	case flatte.KeyEnter:
		if key.Mod&^(flatte.ModShift|flatte.ModAlt) != 0 {
			return false // ⌘↩ and Ctrl+Enter are the app's (send, apply)
		}
		t.InsertNewline()
	case flatte.KeyUp, flatte.KeyDown:
		t.vertical(key)
	case flatte.KeyPageUp, flatte.KeyPageDown:
		t.page(key.Key == flatte.KeyPageUp, shift)
	case flatte.KeyLeft, flatte.KeyRight:
		left := key.Key == flatte.KeyLeft
		switch {
		case super && shift && left:
			t.MoveLineStartSelecting()
		case super && shift:
			t.MoveLineEndSelecting()
		case super && left:
			t.MoveLineStart()
		case super:
			t.MoveLineEnd()
		case word && shift && left:
			t.MoveWordLeftSelecting()
		case word && shift:
			t.MoveWordRightSelecting()
		case word && left:
			t.MoveWordLeft()
		case word:
			t.MoveWordRight()
		case shift && left:
			t.MoveLeftSelecting()
		case shift:
			t.MoveRightSelecting()
		default:
			if selection, ok := t.Selection(); ok {
				to := selection.End
				if left {
					to = selection.Start
				}
				t.MoveTo(t.offsetOf(to))
			} else if left {
				t.MoveLeft()
			} else {
				t.MoveRight()
			}
		}
	case flatte.KeyHome, flatte.KeyEnd:
		start := key.Key == flatte.KeyHome
		switch {
		case super || key.Mod.Contains(flatte.ModCtrl): // Ctrl+Home: the document's start
			t.jump(t.boundary(start), shift)
		case shift && start:
			t.MoveLineStartSelecting()
		case shift:
			t.MoveLineEndSelecting()
		case start:
			t.MoveLineStart()
		default:
			t.MoveLineEnd()
		}
	case flatte.KeyBackspace:
		switch {
		case super:
			t.deleteToLineStart()
		case word:
			t.DeleteWordLeft()
		default:
			t.Backspace()
		}
	case flatte.KeyDelete:
		switch {
		case super:
			t.deleteToLineEnd()
		case word:
			t.DeleteWordRight()
		default:
			t.Delete()
		}
	default:
		return false
	}
	return true
}

// control applies Ctrl with r: the terminal's line keys everywhere, and on
// a Mac the text system's ⌃ keys.
func (t *Textarea) control(r rune) bool {
	switch r {
	case 'a':
		t.MoveLineStart()
	case 'e':
		t.MoveLineEnd()
	case 'u':
		t.kill(t.deleteToLineStart)
	case 'k':
		t.kill(t.killLine)
	case 'w':
		t.kill(t.DeleteWordLeft)
	default:
		if !macKeys {
			return false
		}
		switch r {
		case 'f', 'b', 'n', 'p', 'd', 'h':
			return t.Edit(flatte.KeyEvent{Key: macControlKeys[r]})
		case 't':
			t.transpose()
		case 'o':
			t.InsertNewline()
			t.MoveLeft()
		case 'y':
			if t.killed != "" {
				t.InsertText(t.killed)
			}
		default:
			return false
		}
	}
	return true
}

// vertical is ↑ or ↓: a row (keeping the goal column), ⌘ to the
// document's start or end, ⌥ (or Ctrl) to the paragraph's; Shift selects.
func (t *Textarea) vertical(key flatte.KeyEvent) {
	up, shift := key.Key == flatte.KeyUp, key.Mod.Contains(flatte.ModShift)
	switch {
	case key.Mod.Contains(flatte.ModSuper):
		t.jump(t.boundary(up), shift)
	case key.Mod.Contains(flatte.ModAlt) || key.Mod.Contains(flatte.ModCtrl):
		t.jump(t.paragraph(up), shift)
	case key.HasCaret: // the host's row, in the text as it laid it out
		t.jump(key.Caret, shift)
	case shift && up:
		t.MoveUpSelecting()
	case shift:
		t.MoveDownSelecting()
	default:
		// A selection collapses to the edge the arrow points at first.
		if rng, ok := t.Selection(); ok {
			edge := rng.End
			if up {
				edge = rng.Start
			}
			t.row, t.col = edge.Row, edge.Col
			t.syncGoal()
		}
		if up {
			t.MoveUp()
		} else {
			t.MoveDown()
		}
	}
}

// page moves a screenful of rows (the height SetSize gave), to the start
// or end when there is no height; Shift selects.
func (t *Textarea) page(up, shift bool) {
	if t.height <= 0 {
		t.jump(t.boundary(up), shift)
		return
	}
	if shift {
		t.startSelection()
	}
	for range t.height {
		if up {
			t.moveUp()
		} else {
			t.moveDown()
		}
	}
	if !shift {
		t.ClearSelection()
	}
}

// jump moves the cursor to byte offset, extending the selection with
// selecting.
func (t *Textarea) jump(offset int, selecting bool) {
	if selecting {
		t.MoveToSelecting(offset)
	} else {
		t.MoveTo(offset)
	}
}

// boundary is the offset of the text's start, or its end.
func (t *Textarea) boundary(start bool) int {
	t.ensure()
	if start {
		return 0
	}
	last := len(t.lines) - 1
	return t.offsetOf(TextPosition{Row: last, Col: len(t.lines[last])})
}

// paragraph is where ⌥↑ or ⌥↓ goes: the start (end) of the cursor's line,
// or of the one before (after) when the cursor is there already.
func (t *Textarea) paragraph(up bool) int {
	t.ensure()
	row := t.row
	if up {
		if t.col == 0 && row > 0 {
			row--
		}
		return t.offsetOf(TextPosition{Row: row})
	}
	if t.col == len(t.lines[row]) && row < len(t.lines)-1 {
		row++
	}
	return t.offsetOf(TextPosition{Row: row, Col: len(t.lines[row])})
}

func (t *Textarea) deleteToLineStart() {
	if _, selected := t.Selection(); selected {
		t.Backspace()
		return
	}
	t.ensure()
	t.setLine(t.row, t.lines[t.row][t.col:])
	t.col = 0
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) deleteToLineEnd() {
	if _, selected := t.Selection(); selected {
		t.Backspace()
		return
	}
	t.ensure()
	t.setLine(t.row, t.lines[t.row][:t.col])
	t.syncGoal()
	t.keepVisible()
}

// killLine is ⌃K: to the line's end, or the line break when the cursor is
// at the end already.
func (t *Textarea) killLine() {
	t.ensure()
	if _, selected := t.Selection(); !selected && t.col == len(t.lines[t.row]) {
		t.Delete()
		return
	}
	t.deleteToLineEnd()
}

// kill runs del and keeps what it deleted for ⌃Y.
func (t *Textarea) kill(del func()) {
	before := t.Value()
	del()
	if gone := removedText(before, t.Value()); gone != "" {
		t.killed = gone
	}
}

// transpose is ⌃T: the graphemes either side of the cursor swap, the last
// two at the end of a line.
func (t *Textarea) transpose() {
	t.ensure()
	t.ClearSelection()
	if line, at, ok := transposed(t.lines[t.row], t.col); ok {
		t.setLine(t.row, line)
		t.col = at
		t.syncGoal()
		t.keepVisible()
	}
}
