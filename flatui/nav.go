package flatui

import (
	"strings"
	"time"
	"unicode"

	"github.com/lunguini/flatte"
)

// navTo is where a list-like widget's key moves its cursor (at, of count
// items, page rows a screenful), and whether the key is a move:
//
//	↑/↓                the previous or next item
//	Home/End, ⌘↑/⌘↓    the first or last
//	Page Up/Down       a page
//
// The result is clamped to the items.
func navTo(e flatte.KeyEvent, at, count, page int) (int, bool) {
	page = max(page, 1)
	var to int
	switch {
	case e.Key == flatte.KeyUp && e.Mod == flatte.ModSuper, e.Key == flatte.KeyHome && e.Mod&^flatte.ModCtrl == 0:
		to = 0
	case e.Key == flatte.KeyDown && e.Mod == flatte.ModSuper, e.Key == flatte.KeyEnd && e.Mod&^flatte.ModCtrl == 0:
		to = count - 1
	case e.Mod != 0:
		return at, false
	case e.Key == flatte.KeyUp:
		to = at - 1
	case e.Key == flatte.KeyDown:
		to = at + 1
	case e.Key == flatte.KeyPageUp:
		to = at - page
	case e.Key == flatte.KeyPageDown:
		to = at + page
	default:
		return at, false
	}
	return min(max(to, 0), max(count-1, 0)), true
}

// isWheel reports whether e is a wheel or trackpad scroll.
func isWheel(e flatte.MouseEvent) bool {
	return e.Button >= flatte.MouseWheelUp && e.Button <= flatte.MouseWheelRight || e.Scroll != 0
}

// wheelRows adds a wheel event's lines to what is left over in acc (a
// trackpad sends fractions) and returns the whole rows to scroll.
func wheelRows(acc *float64, e flatte.MouseEvent) int {
	*acc += e.ScrollLines()
	rows := int(*acc)
	*acc -= float64(rows)
	return rows
}

// typedRune is the printable rune e types, if it types one (no ⌘, ⌃ or ⌥).
func typedRune(e flatte.KeyEvent) (rune, bool) {
	if e.Key != flatte.KeyCharacter || e.Mod&^flatte.ModShift != 0 || !unicode.IsPrint(e.Rune) {
		return 0, false
	}
	return e.Rune, true
}

// typeAheadPause is how long type-to-select keeps what was typed: a
// letter within it extends the prefix, one after it starts a new one.
const typeAheadPause = time.Second

// typeAheadNow is type-to-select's clock (a test's to set).
var typeAheadNow = time.Now

// typeBuffer is a widget's type-to-select prefix and when it was last
// typed into.
type typeBuffer struct {
	text string
	at   time.Time
}

// typeAhead adds r to b and returns the item it picks among count
// labelled by label, -1 for none, as a Mac's lists and menus do: the first
// item (from the top) whose label starts with the prefix, case-blind. The
// same letter typed again steps through the items with that initial after
// current; a prefix no item starts with starts again at r. The prefix
// lasts typeAheadPause after each letter; the widget also clears it on any
// other key.
func typeAhead(b *typeBuffer, r rune, current, count int, label func(int) string) int {
	now := typeAheadNow()
	letter := string(unicode.ToLower(r))
	prefix := letter
	if b.text != "" && now.Sub(b.at) < typeAheadPause {
		prefix = b.text + letter
	}
	b.at = now
	starts := func(i int, p string) bool { return strings.HasPrefix(strings.ToLower(label(i)), p) }
	first := func(p string) int {
		for i := range count {
			if starts(i, p) {
				return i
			}
		}
		return -1
	}
	if prefix != letter && strings.Trim(prefix, letter) == "" { // the same letter again
		b.text = prefix
		for k := 1; k <= count; k++ {
			if i := (max(current, -1) + k) % count; starts(i, letter) {
				return i
			}
		}
		return -1
	}
	if i := first(prefix); i >= 0 {
		b.text = prefix
		return i
	}
	b.text = letter
	return first(letter)
}
