package flatui

import (
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"

	"github.com/lunguini/flatte/flatui/internal/textedit"
	"github.com/lunguini/flatte/flatui/layout"
)

type TextPosition struct {
	Row int
	Col int
}

type TextRange struct {
	Start TextPosition
	End   TextPosition
}

// Textarea is a multi-line editable text buffer. The app owns it (like
// TextField): no goroutines, no key policy. Content is kept as logical lines;
// the cursor is a (row, byte-col) pair that the movement and edit methods keep
// on a grapheme-cluster boundary, so multi-rune clusters are never split.
// Vertical movement preserves a display "goal column"; the visible window
// scrolls to keep the cursor row in view. Width, when positive, horizontally
// scrolls long lines to keep the cursor cell visible unless soft-wrap is
// enabled.
type Textarea struct {
	lines      []string
	row        int // cursor line
	col        int // cursor byte offset within lines[row]
	goalCol    int // desired display column, preserved across vertical moves
	width      int // visible columns (0 = no horizontal window)
	height     int // visible rows (0 = show all)
	offset     int // index of the first visible line
	xOffset    int // display-cell offset of the first visible column
	softWrap   bool
	wrapOffset int // visual row offset when soft-wrap is enabled

	selectionActive bool
	anchorRow       int
	anchorCol       int

	mouseClicks        int // of the press being dragged; 0: none
	mouseFrom, mouseTo int // the word or line a double or triple click took
	history            editHistory
	killed             string // what ⌃K, ⌃U, or ⌃W last deleted, for ⌃Y
}

// SetValue replaces the content (split on newlines) and resets the cursor.
func (t *Textarea) SetValue(s string) {
	t.lines = strings.Split(s, "\n")
	t.history = editHistory{}
	t.row, t.col, t.goalCol, t.offset, t.xOffset, t.wrapOffset = 0, 0, 0, 0, 0, 0
	t.ClearSelection()
	t.ensure()
	t.keepVisible()
}

// Value returns the content joined by newlines.
func (t Textarea) Value() string {
	if len(t.lines) == 0 {
		return ""
	}
	return strings.Join(t.lines, "\n")
}

// SetSize sets the visible window. Width caps the columns View emits and drives
// horizontal scrolling; height caps the rows View emits and drives vertical
// scrolling.
func (t *Textarea) SetSize(width, height int) {
	t.width, t.height = clampWidgetDimension(width), clampWidgetDimension(height)
	t.ensure()
	t.keepVisible()
}

// SetSoftWrap controls whether View wraps long logical lines to the textarea
// width. Soft-wrap is opt-in; the default keeps long lines horizontally
// windowed.
func (t *Textarea) SetSoftWrap(enabled bool) {
	t.softWrap = enabled
	t.ensure()
	t.keepVisible()
}

// SoftWrap reports whether visual soft-wrapping is enabled.
func (t Textarea) SoftWrap() bool { return t.softWrap }

// Row and Col expose the cursor position (line index, byte offset) for tests.
func (t Textarea) Row() int { return t.row }
func (t Textarea) Col() int { return t.col }

// Offset is the index of the first visible line.
func (t Textarea) Offset() int { return t.offset }

// Selection returns the selected logical range, normalized as [Start,End). Col
// values are byte offsets into their rows. The range is false when no non-empty
// selection is active.
func (t Textarea) Selection() (TextRange, bool) {
	if !t.selectionActive || len(t.lines) == 0 {
		return TextRange{}, false
	}
	cursor := t.clampedPosition(TextPosition{Row: t.row, Col: t.col})
	anchor := t.clampedPosition(TextPosition{Row: t.anchorRow, Col: t.anchorCol})
	if compareTextPosition(cursor, anchor) == 0 {
		return TextRange{}, false
	}
	if compareTextPosition(anchor, cursor) < 0 {
		return TextRange{Start: anchor, End: cursor}, true
	}
	return TextRange{Start: cursor, End: anchor}, true
}

func (t Textarea) SelectedText() string {
	rng, ok := t.Selection()
	if !ok {
		return ""
	}
	if rng.Start.Row == rng.End.Row {
		line := t.lines[rng.Start.Row]
		return line[rng.Start.Col:rng.End.Col]
	}
	parts := make([]string, 0, rng.End.Row-rng.Start.Row+1)
	parts = append(parts, t.lines[rng.Start.Row][rng.Start.Col:])
	for row := rng.Start.Row + 1; row < rng.End.Row; row++ {
		parts = append(parts, t.lines[row])
	}
	parts = append(parts, t.lines[rng.End.Row][:rng.End.Col])
	return strings.Join(parts, "\n")
}

func (t *Textarea) ClearSelection() {
	t.selectionActive = false
	t.anchorRow, t.anchorCol = 0, 0
}

func (t *Textarea) Insert(r rune) {
	t.ensure()
	t.deleteSelection()
	s := string(r)
	line := t.lines[t.row]
	t.setLine(t.row, line[:t.col]+s+line[t.col:])
	t.col += len(s)
	t.syncGoal()
	t.keepVisible()
}

// InsertText inserts s at the cursor, replacing the selection: "\n" (and
// "\r\n" or "\r") break lines, so a paste lands as typed. The cursor ends
// after the inserted text.
func (t *Textarea) InsertText(s string) {
	t.ensure()
	t.deleteSelection()
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	parts := strings.Split(s, "\n")
	line := t.lines[t.row]
	left, right := line[:t.col], line[t.col:]
	if len(parts) == 1 {
		t.setLine(t.row, left+s+right)
		t.col += len(s)
	} else {
		last := len(parts) - 1
		next := make([]string, 0, len(t.lines)+last)
		next = append(next, t.lines[:t.row]...)
		next = append(next, left+parts[0])
		next = append(next, parts[1:last]...)
		next = append(next, parts[last]+right)
		next = append(next, t.lines[t.row+1:]...)
		t.setLines(next)
		t.row += last
		t.col = len(parts[last])
	}
	t.syncGoal()
	t.keepVisible()
}

// MoveTo puts the cursor at byte offset into Value — clamped, and backed off
// to a grapheme boundary — and clears the selection: for a click (a
// MouseEvent's Caret) or a host's row move (a KeyEvent's Caret).
func (t *Textarea) MoveTo(offset int) {
	t.moveTo(offset)
	t.ClearSelection()
}

// MoveToSelecting is MoveTo extending the selection, for a drag or a
// selecting row move.
func (t *Textarea) MoveToSelecting(offset int) {
	t.startSelection()
	t.moveTo(offset)
}

// SelectAll selects the whole value, with the cursor at its end.
func (t *Textarea) SelectAll() {
	t.ensure()
	t.anchorRow, t.anchorCol, t.selectionActive = 0, 0, true
	t.row = len(t.lines) - 1
	t.col = len(t.lines[t.row])
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) moveTo(offset int) {
	t.ensure()
	offset = max(offset, 0)
	row := 0
	for row < len(t.lines)-1 && offset > len(t.lines[row]) {
		offset -= len(t.lines[row]) + 1
		row++
	}
	line := t.lines[row]
	col, at := min(offset, len(line)), 0
	// The last grapheme boundary at or before col.
	g := uniseg.NewGraphemes(line)
	for g.Next() {
		_, to := g.Positions()
		if to > col {
			break
		}
		at = to
	}
	t.row, t.col = row, at
	t.syncGoal()
	t.keepVisible()
}

// InsertNewline splits the current line at the cursor.
func (t *Textarea) InsertNewline() {
	t.ensure()
	t.deleteSelection()
	line := t.lines[t.row]
	left, right := line[:t.col], line[t.col:]
	next := make([]string, 0, len(t.lines)+1)
	next = append(next, t.lines[:t.row]...)
	next = append(next, left, right)
	next = append(next, t.lines[t.row+1:]...)
	t.setLines(next)
	t.row++
	t.col = 0
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) Backspace() {
	t.ensure()
	if t.deleteSelection() {
		return
	}
	if t.col > 0 {
		line := t.lines[t.row]
		start := prevGraphemeBoundary(line, t.col)
		t.setLine(t.row, line[:start]+line[t.col:])
		t.col = start
	} else if t.row > 0 {
		prev := t.lines[t.row-1]
		merged := prev + t.lines[t.row]
		t.setLines(removeLineMerging(t.lines, t.row-1, merged))
		t.row--
		t.col = len(prev)
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) Delete() {
	t.ensure()
	if t.deleteSelection() {
		return
	}
	line := t.lines[t.row]
	if t.col < len(line) {
		end := nextGraphemeBoundary(line, t.col)
		t.setLine(t.row, line[:t.col]+line[end:])
	} else if t.row < len(t.lines)-1 {
		merged := line + t.lines[t.row+1]
		t.setLines(removeLineMerging(t.lines, t.row, merged))
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) MoveLeft() {
	t.moveLeft()
	t.ClearSelection()
}

func (t *Textarea) MoveRight() {
	t.moveRight()
	t.ClearSelection()
}

func (t *Textarea) MoveLeftSelecting() {
	t.startSelection()
	t.moveLeft()
}

func (t *Textarea) MoveRightSelecting() {
	t.startSelection()
	t.moveRight()
}

func (t *Textarea) MoveLineStart() {
	t.moveLineStart()
	t.ClearSelection()
}

func (t *Textarea) MoveLineEnd() {
	t.moveLineEnd()
	t.ClearSelection()
}

func (t *Textarea) MoveLineStartSelecting() {
	t.startSelection()
	t.moveLineStart()
}

func (t *Textarea) MoveLineEndSelecting() {
	t.startSelection()
	t.moveLineEnd()
}

func (t *Textarea) moveLeft() {
	t.ensure()
	if t.col > 0 {
		t.col = prevGraphemeBoundary(t.lines[t.row], t.col)
	} else if t.row > 0 {
		t.row--
		t.col = len(t.lines[t.row])
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) moveRight() {
	t.ensure()
	if t.col < len(t.lines[t.row]) {
		t.col = nextGraphemeBoundary(t.lines[t.row], t.col)
	} else if t.row < len(t.lines)-1 {
		t.row++
		t.col = 0
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) moveLineStart() {
	t.ensure()
	t.col = 0
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) moveLineEnd() {
	t.ensure()
	t.col = len(t.lines[t.row])
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) MoveWordLeft() {
	t.moveWordLeft()
	t.ClearSelection()
}

func (t *Textarea) MoveWordRight() {
	t.moveWordRight()
	t.ClearSelection()
}

func (t *Textarea) MoveWordLeftSelecting() {
	t.startSelection()
	t.moveWordLeft()
}

func (t *Textarea) MoveWordRightSelecting() {
	t.startSelection()
	t.moveWordRight()
}

func (t *Textarea) moveWordLeft() {
	t.ensure()
	if t.col == 0 && t.row > 0 {
		t.row--
		t.col = len(t.lines[t.row])
	}
	t.col = prevWordBoundary(t.lines[t.row], t.col)
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) moveWordRight() {
	t.ensure()
	if t.col >= len(t.lines[t.row]) && t.row < len(t.lines)-1 {
		t.row++
		t.col = 0
	}
	t.col = nextWordBoundary(t.lines[t.row], t.col)
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) DeleteWordLeft() {
	t.ensure()
	if t.deleteSelection() {
		return
	}
	if t.col > 0 {
		line := t.lines[t.row]
		start := prevWordBoundary(line, t.col)
		t.setLine(t.row, line[:start]+line[t.col:])
		t.col = start
	} else if t.row > 0 {
		prev := t.lines[t.row-1]
		start := prevWordBoundary(prev, len(prev))
		merged := prev[:start] + t.lines[t.row]
		t.setLines(removeLineMerging(t.lines, t.row-1, merged))
		t.row--
		t.col = start
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) DeleteWordRight() {
	t.ensure()
	if t.deleteSelection() {
		return
	}
	line := t.lines[t.row]
	if t.col < len(line) {
		end := nextWordBoundary(line, t.col)
		t.setLine(t.row, line[:t.col]+line[end:])
	} else if t.row < len(t.lines)-1 {
		next := t.lines[t.row+1]
		end := nextWordBoundary(next, 0)
		merged := line + next[end:]
		t.setLines(removeLineMerging(t.lines, t.row, merged))
	}
	t.syncGoal()
	t.keepVisible()
}

func (t *Textarea) MoveUp() {
	t.moveUp()
	t.ClearSelection()
}

func (t *Textarea) MoveDown() {
	t.moveDown()
	t.ClearSelection()
}

func (t *Textarea) MoveUpSelecting() {
	t.startSelection()
	t.moveUp()
}

func (t *Textarea) MoveDownSelecting() {
	t.startSelection()
	t.moveDown()
}

func (t *Textarea) moveUp() {
	t.ensure()
	if t.softWrap && t.width > 0 {
		visualRow := textedit.VisualCursorRow(t.lines, t.row, t.col, t.width)
		if visualRow > 0 {
			t.row, t.col = textedit.PositionForVisualCell(t.lines, visualRow-1, t.goalCol, t.width)
		}
		t.keepVisible()
		return
	}
	if t.row > 0 {
		t.row--
		t.col = textedit.ByteOffsetForColumn(t.lines[t.row], t.goalCol)
	}
	t.keepVisible()
}

func (t *Textarea) moveDown() {
	t.ensure()
	if t.softWrap && t.width > 0 {
		visualRow := textedit.VisualCursorRow(t.lines, t.row, t.col, t.width)
		if visualRow < textedit.TotalWrappedRows(t.lines, t.width)-1 {
			t.row, t.col = textedit.PositionForVisualCell(t.lines, visualRow+1, t.goalCol, t.width)
		}
		t.keepVisible()
		return
	}
	if t.row < len(t.lines)-1 {
		t.row++
		t.col = textedit.ByteOffsetForColumn(t.lines[t.row], t.goalCol)
	}
	t.keepVisible()
}

// CursorCell is the cursor's display position relative to the visible window:
// x in display cells from the left of its line, y in rows from the top of the
// window. Pair with a frame origin to place Frame.Cursor.
func (t Textarea) CursorCell() (x, y int) {
	return t.area().CursorCell(t.scroll())
}

// View returns the visible lines joined by newlines (windowed to height).
func (t Textarea) View() string {
	return t.ViewWithSelection(func(text string, _ bool) string { return text })
}

// ViewWithSelection renders the visible textarea window and calls render for
// selected and unselected runs. The callback owns style policy.
func (t Textarea) ViewWithSelection(render func(text string, selected bool) string) string {
	if render == nil {
		return t.View()
	}
	rng, hasSelection := t.Selection()
	return t.area().Render(t.scroll(), func(row int) (int, int, bool) {
		return selectionColumnsForLine(t.lines[row], row, rng, hasSelection)
	}, render)
}

// Layout returns the textarea as a multi-line layout.Input with the given
// ID: its value, cursor, selection, soft-wrap, and scroll. In the terminal
// it draws exactly what ViewWithSelection draws when the node is the
// textarea's size (set SelectionStyle for the look of the selection; zero
// is reverse video); a GUI draws a native text area. Size the textarea from
// the node's rect (LayoutEvent) so cursor movement and the node agree.
func (t Textarea) Layout(id string, focused bool) layout.Input {
	in := layout.Input{
		NodeBase:  layout.NodeBase{ID: id},
		Value:     t.Value(),
		Caret:     t.offsetOf(TextPosition{Row: t.row, Col: t.col}),
		Focused:   focused,
		Multiline: true,
		Wrap:      t.softWrap,
		OffsetX:   t.xOffset,
		OffsetY:   t.offset,
	}
	if t.softWrap {
		in.OffsetY = t.wrapOffset
	}
	if rng, ok := t.Selection(); ok {
		in.SelStart, in.SelEnd = t.offsetOf(rng.Start), t.offsetOf(rng.End)
	}
	return in
}

// offsetOf is pos as a byte offset into Value.
func (t Textarea) offsetOf(pos TextPosition) int {
	at := 0
	for i := 0; i < pos.Row && i < len(t.lines); i++ {
		at += len(t.lines[i]) + 1
	}
	return at + pos.Col
}

// area is the textarea as textedit lays it out.
func (t Textarea) area() textedit.Area {
	return textedit.Area{Lines: t.lines, Row: t.row, Col: t.col, Width: t.width, Height: t.height, Wrap: t.softWrap}
}

func (t Textarea) scroll() textedit.Scroll {
	return textedit.Scroll{Offset: t.offset, XOffset: t.xOffset, WrapOffset: t.wrapOffset}
}

// syncGoal records the cursor's current display column as the goal for
// subsequent vertical moves.
func (t *Textarea) syncGoal() {
	if t.softWrap && t.width > 0 {
		x, _ := textedit.WrappedCursorCell(t.lines[t.row], t.col, t.width)
		t.goalCol = x
		return
	}
	t.goalCol = lipgloss.Width(t.lines[t.row][:t.col])
}

// keepVisible scrolls the window so the cursor row and column stay inside it.
func (t *Textarea) keepVisible() {
	s := t.area().KeepVisible(t.scroll())
	t.offset, t.xOffset, t.wrapOffset = s.Offset, s.XOffset, s.WrapOffset
}

// ensure guarantees at least one line and a cursor on a valid rune boundary.
func (t *Textarea) ensure() {
	if len(t.lines) == 0 {
		t.lines = []string{""}
	}
	t.row = min(max(t.row, 0), len(t.lines)-1)
	t.col = min(max(t.col, 0), len(t.lines[t.row]))
	for t.col > 0 && t.col < len(t.lines[t.row]) && !utf8.RuneStart(t.lines[t.row][t.col]) {
		t.col--
	}
}

func (t *Textarea) startSelection() {
	t.ensure()
	if !t.selectionActive {
		t.anchorRow = t.row
		t.anchorCol = t.col
		t.selectionActive = true
	}
}

func (t *Textarea) setLine(row int, line string) {
	if t.lines[row] != line {
		t.history.changed()
	}
	t.lines[row] = line
}

func (t *Textarea) setLines(lines []string) {
	t.history.changed()
	t.lines = lines
}

func (t *Textarea) deleteSelection() bool {
	rng, ok := t.Selection()
	if !ok {
		t.ClearSelection() // a collapsed selection must not outlive an edit
		return false
	}
	if rng.Start.Row == rng.End.Row {
		line := t.lines[rng.Start.Row]
		t.setLine(rng.Start.Row, line[:rng.Start.Col]+line[rng.End.Col:])
	} else {
		merged := t.lines[rng.Start.Row][:rng.Start.Col] + t.lines[rng.End.Row][rng.End.Col:]
		next := make([]string, 0, len(t.lines)-(rng.End.Row-rng.Start.Row))
		next = append(next, t.lines[:rng.Start.Row]...)
		next = append(next, merged)
		next = append(next, t.lines[rng.End.Row+1:]...)
		t.setLines(next)
	}
	t.row = rng.Start.Row
	t.col = rng.Start.Col
	t.ClearSelection()
	t.syncGoal()
	t.keepVisible()
	return true
}

func (t Textarea) clampedPosition(pos TextPosition) TextPosition {
	if len(t.lines) == 0 {
		return TextPosition{}
	}
	row := min(max(pos.Row, 0), len(t.lines)-1)
	col := min(max(pos.Col, 0), len(t.lines[row]))
	for col > 0 && col < len(t.lines[row]) && !utf8.RuneStart(t.lines[row][col]) {
		col--
	}
	return TextPosition{Row: row, Col: col}
}

// removeLineMerging replaces lines[at] and lines[at+1] with a single merged
// line, returning the new slice.
func removeLineMerging(lines []string, at int, merged string) []string {
	next := make([]string, 0, len(lines)-1)
	next = append(next, lines[:at]...)
	next = append(next, merged)
	next = append(next, lines[at+2:]...)
	return next
}

func selectionColumnsForLine(line string, row int, rng TextRange, hasSelection bool) (start, end int, selected bool) {
	if !hasSelection || row < rng.Start.Row || row > rng.End.Row {
		return 0, 0, false
	}
	switch {
	case rng.Start.Row == rng.End.Row:
		return rng.Start.Col, rng.End.Col, rng.Start.Col != rng.End.Col
	case row == rng.Start.Row:
		return rng.Start.Col, len(line), rng.Start.Col != len(line)
	case row == rng.End.Row:
		return 0, rng.End.Col, rng.End.Col != 0
	default:
		return 0, len(line), line != ""
	}
}

func compareTextPosition(a, b TextPosition) int {
	if a.Row < b.Row {
		return -1
	}
	if a.Row > b.Row {
		return 1
	}
	if a.Col < b.Col {
		return -1
	}
	if a.Col > b.Col {
		return 1
	}
	return 0
}
