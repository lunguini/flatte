package flatui

import (
	"strings"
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

// typeAhead adds r to typed (a widget's prefix so far) and returns the
// item it picks among count labelled by label, -1 for none: the first,
// after from, starting with the prefix, case-blind. One letter typed again
// steps through the items with that initial, as a native list does; a
// prefix no item starts with starts again at r. The widget clears typed on
// any other key, so a pause needs no clock: the next letter that matches
// nothing begins a new prefix.
func typeAhead(typed *string, r rune, from, count int, label func(int) string) int {
	letter := string(unicode.ToLower(r))
	prefix := *typed + letter
	if strings.Trim(prefix, letter) == "" {
		prefix = letter
	}
	find := func(prefix string, after int) int {
		for k := 1; k <= count; k++ {
			if i := (after + k) % count; strings.HasPrefix(strings.ToLower(label(i)), prefix) {
				return i
			}
		}
		return -1
	}
	after := max(from, -1) + count
	if prefix != letter { // a longer prefix may still be the current item
		after--
	}
	i := find(prefix, after)
	if i < 0 && prefix != letter {
		prefix = letter
		i = find(prefix, max(from, -1)+count)
	}
	*typed = prefix
	return i
}
