package window

import (
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/lunguini/flatte/flatui/layout"
)

// axRole is the NSAccessibility role (and subrole, "" for none) a
// layout.AccessRole is exposed as. A tab is a radio button in a tab group,
// as AppKit's own tabs are; a switch a checkbox with the switch subrole.
func axRole(r layout.AccessRole) (role, subrole string) {
	switch r {
	case layout.AccessButton:
		return "AXButton", ""
	case layout.AccessCheckbox:
		return "AXCheckBox", ""
	case layout.AccessSwitch:
		return "AXCheckBox", "AXSwitch"
	case layout.AccessRadio:
		return "AXRadioButton", ""
	case layout.AccessSlider:
		return "AXSlider", ""
	case layout.AccessTextField:
		return "AXTextField", ""
	case layout.AccessTextArea:
		return "AXTextArea", ""
	case layout.AccessText:
		return "AXStaticText", ""
	case layout.AccessImage:
		return "AXImage", ""
	case layout.AccessProgress:
		return "AXProgressIndicator", ""
	case layout.AccessList:
		return "AXList", ""
	case layout.AccessRow:
		return "AXRow", ""
	case layout.AccessTabGroup:
		return "AXTabGroup", ""
	case layout.AccessTab:
		return "AXRadioButton", "AXTabButton"
	case layout.AccessMenu:
		return "AXMenu", ""
	case layout.AccessMenuItem:
		return "AXMenuItem", ""
	}
	return "AXGroup", ""
}

// axRoleOf is axRole for n: a row with a level is an outline's.
func axRoleOf(n layout.AccessNode) (role, subrole string) {
	if n.Role == layout.AccessRow && n.Level > 0 {
		return "AXRow", "AXOutlineRow"
	}
	return axRole(n.Role)
}

// axToggles reports whether an element of the role has an on/off value
// (AppKit's checkbox and radio values are numbers, 0 or 1).
func axToggles(r layout.AccessRole) bool {
	switch r {
	case layout.AccessCheckbox, layout.AccessSwitch, layout.AccessRadio, layout.AccessTab:
		return true
	}
	return false
}

// axText reports whether an element of the role is editable text with a
// caret.
func axText(r layout.AccessRole) bool {
	return r == layout.AccessTextField || r == layout.AccessTextArea
}

// axPressable reports whether n takes a press: an enabled element of a
// pressable role with a node to deliver it to.
func axPressable(n layout.AccessNode) bool {
	return n.Role.Pressable() && !n.Disabled && n.ID != ""
}

// axLabel is what an element is read as when its label is empty: a static
// text's own words are its value.
func axLabel(n layout.AccessNode) string {
	if n.Label == "" && n.Role == layout.AccessText {
		return n.Value
	}
	return n.Label
}

// axCaret is n's caret as a UTF-16 index into its Value (AppKit's text
// ranges count UTF-16 units), and false without a caret.
func axCaret(n layout.AccessNode) (int, bool) {
	if !axText(n.Role) || n.Caret < 0 {
		return 0, false
	}
	return axUnits(n.Value, n.Caret), true
}

// axUnits is byte offset at of text as a UTF-16 index.
func axUnits(text string, at int) int {
	return len(utf16.Encode([]rune(text[:min(max(at, 0), len(text))])))
}

// axSelection is n's selected text as a UTF-16 start and length: the
// caret, 0 long, without a selection; false with neither.
func axSelection(n layout.AccessNode) (start, length int, ok bool) {
	if axText(n.Role) && n.SelStart < n.SelEnd {
		start = axUnits(n.Value, n.SelStart)
		return start, axUnits(n.Value, n.SelEnd) - start, true
	}
	start, ok = axCaret(n)
	return start, 0, ok
}

// axSubstring is the length UTF-16 units of text from start on, cut to it.
func axSubstring(text string, start, length uint) string {
	u := utf16.Encode([]rune(text))
	from := min(start, uint(len(u)))
	return string(utf16.Decode(u[from : from+min(length, uint(len(u))-from)]))
}

// axLineAt is the line (0-based) of text that UTF-16 index at is on.
func axLineAt(text string, at int) int {
	u := utf16.Encode([]rune(text))
	line := 0
	for _, c := range u[:min(max(at, 0), len(u))] {
		if c == '\n' {
			line++
		}
	}
	return line
}

// axLineRange is line's UTF-16 start and length in text, its line break
// included; false past the last line.
func axLineRange(text string, line int) (start, length int, ok bool) {
	i := 0
	for l := range strings.Lines(text) {
		n := axUnits(l, len(l))
		if i == line {
			return start, n, true
		}
		start += n
		i++
	}
	// The empty line after a last break, or of an empty text.
	return start, 0, line == i && (text == "" || strings.HasSuffix(text, "\n"))
}

// axKeys are stable identities for nodes' elements across frames, so a
// screen reader keeps its place while the app redraws: its ID, else its
// parent's key with its role and its place among that parent's children.
func axKeys(nodes []layout.AccessNode) []string {
	keys := make([]string, len(nodes))
	seen := map[string]int{}
	for i, n := range nodes {
		parent := ""
		if n.Parent >= 0 && n.Parent < i {
			parent = keys[n.Parent]
		}
		k := "#" + n.ID
		if n.ID == "" {
			base := parent + "/" + strconv.Itoa(int(n.Role)) + "." + strconv.Itoa(n.Layer)
			k = base + ":" + strconv.Itoa(seen[base])
			seen[base]++
		} else if c := seen[k]; c > 0 { // a repeated ID: its own key
			seen[k]++
			k += ":" + strconv.Itoa(c)
		} else {
			seen[k] = 1
		}
		keys[i] = k
	}
	return keys
}

// axHit is the index of the element a screen reader means at (x, y)
// points in the view: the last painted one whose rect holds the point —
// children come after their parents, and overlay layers after the page —
// or -1 for none.
func axHit(nodes []layout.AccessNode, x, y float64) int {
	for i := len(nodes) - 1; i >= 0; i-- {
		if r := nodes[i].Rect; x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
			return i
		}
	}
	return -1
}

// axFocused is the index of the focused element (-1: none): the last
// focused one, as the topmost.
func axFocused(nodes []layout.AccessNode) int {
	for i := len(nodes) - 1; i >= 0; i-- {
		if nodes[i].Focused {
			return i
		}
	}
	return -1
}
