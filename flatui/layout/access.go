package layout

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// AccessRole is what a node is to assistive technology (VoiceOver): a
// GUI exposes each node with a role as one element, with its label, value
// and state, so a screen reader can read and press it. A terminal ignores
// it.
type AccessRole int

const (
	// AccessAuto (the zero value) derives the role from the node: a
	// Button is a button, a Toggle a checkbox, switch or radio button, a
	// Slider a slider, an Input a text field (a text area when
	// Multiline), a Label a static text, a Text with a caret a text area
	// (without one, static text), a Meter a progress indicator, an Image
	// or an Icon with a Tooltip an image, and a container with an ID and
	// an Interactive Box a button. Anything else is not an element of its
	// own; its text is read with the element around it.
	AccessAuto AccessRole = iota
	// AccessHidden leaves the node and everything inside it out.
	AccessHidden
	// AccessGroup groups the elements inside it under its label.
	AccessGroup
	AccessButton
	AccessCheckbox
	AccessSwitch
	AccessRadio
	AccessSlider
	AccessTextField
	AccessTextArea
	AccessText
	AccessImage
	AccessProgress
	AccessList
	AccessRow
	AccessTabGroup
	AccessTab
	AccessMenu
	AccessMenuItem
)

// Access describes a node to assistive technology where its kind alone
// does not (NodeBase.Access): a container that is a list row, a tab or a
// menu item, or a label for an icon-only control. Every field is
// optional. Label replaces the derived label: a control's Label text,
// else its Tooltip, else (for a button, row, tab, menu item or toggle)
// the text inside it. Value replaces the derived value (an input's text,
// a slider's or meter's percentage). Selected marks the node chosen (a
// Box that is Selected already is); Checked, a container toggle on.
//
// Level is how deep a row of a tree is, 1 for the outermost (0: not a
// tree's); Expandable says the row opens and closes, and Expanded that it
// is open. flatui.Tree.Rows and a kit.ListRow with a Disclosure set them.
type Access struct {
	Role       AccessRole
	Label      string
	Value      string
	Selected   bool
	Checked    bool
	Level      int
	Expandable bool
	Expanded   bool
}

// AccessNode is one element of a Scene's accessibility tree (Scene.Access),
// in paint order: a parent always comes before its children. Parent is the
// index of the element it sits in (-1: the window). Rect is the node's
// visible part, in the scene's points. Layer is the overlay layer it is in
// (0: the page; later layers are drawn over earlier ones). Caret is the
// caret's byte offset into Value for a text field or text area (-1: none),
// and CaretLine its line (0-based) in Value; SelStart and SelEnd are the
// selection's bytes there, in order (equal: none). Level, Expandable and
// Expanded are a tree row's (Access).
type AccessNode struct {
	Role                                 AccessRole
	ID                                   string
	Label, Value, Help                   string
	Rect                                 PointRect
	Parent, Layer                        int
	Checked, Selected, Disabled, Focused bool
	Caret, CaretLine                     int
	SelStart, SelEnd                     int
	Level                                int
	Expandable, Expanded                 bool
}

// Pressable reports whether assistive technology can press an element of
// the role (a button, a toggle, a row, a tab, a menu item): a host
// delivers the press to the element's own node. A group, a list, a field
// or text is not pressed; the elements inside it are.
func (r AccessRole) Pressable() bool {
	switch r {
	case AccessButton, AccessCheckbox, AccessSwitch, AccessRadio, AccessRow, AccessTab, AccessMenuItem:
		return true
	}
	return false
}

// absorbs reports whether an element of the role reads the plain text
// inside it as its own label (a row, a tab), instead of that text being
// elements of its own: the pressable roles.
func (r AccessRole) absorbs() bool { return r.Pressable() }

func (n NodeBase) access() Access { return n.Access }

type accessor interface{ access() Access }

func getAccess(n Node) Access {
	if a, ok := n.(accessor); ok {
		return a.access()
	}
	return Access{}
}

// accessFrame is an element being painted, or a node that is none but
// whose children are.
type accessFrame struct {
	index  int  // the element's (-1: not one)
	hidden bool // AccessHidden: nothing inside is an element
}

// accessTree builds a Scene's accessibility tree as the painter walks.
type accessTree struct {
	nodes []AccessNode
	stack []accessFrame
	layer int
	// derived marks the nodes whose Label is gathered from the text
	// inside them (no Label of their own).
	derived map[int]bool
}

func (t *accessTree) top() accessFrame {
	if len(t.stack) == 0 {
		return accessFrame{index: -1}
	}
	return t.stack[len(t.stack)-1]
}

// parent is the index of the nearest enclosing element (-1: none).
func (t *accessTree) parent() int {
	for i := len(t.stack) - 1; i >= 0; i-- {
		if t.stack[i].index >= 0 {
			return t.stack[i].index
		}
	}
	return -1
}

func (t *accessTree) hidden() bool { return t.top().hidden }

// absorbing is the enclosing element that reads plain text as its label
// (-1: none).
func (t *accessTree) absorbing() int {
	p := t.parent()
	if p >= 0 && t.nodes[p].Role.absorbs() && t.derived[p] {
		return p
	}
	return -1
}

func (t *accessTree) add(n AccessNode, derived bool) int {
	n.Parent, n.Layer = t.parent(), t.layer
	t.nodes = append(t.nodes, n)
	i := len(t.nodes) - 1
	if derived {
		if t.derived == nil {
			t.derived = map[int]bool{}
		}
		t.derived[i] = true
	}
	return i
}

// text adds plain text: to the label of the element around it that reads
// its text, or as a static text element.
func (t *accessTree) text(s string, r PointRect, id string) {
	s = strings.TrimSpace(s)
	if s == "" || t.hidden() {
		return
	}
	if p := t.absorbing(); p >= 0 {
		if t.nodes[p].Label != "" {
			t.nodes[p].Label += " "
		}
		t.nodes[p].Label += s
		return
	}
	t.add(AccessNode{Role: AccessText, ID: id, Label: s, Rect: r, Caret: -1}, false)
}

// enter opens container n (painted at the visible rect r) and records it
// when it is an element.
func (t *accessTree) enter(n Node, r PointRect) {
	a := getAccess(n)
	if t.hidden() || a.Role == AccessHidden {
		t.stack = append(t.stack, accessFrame{index: -1, hidden: true})
		return
	}
	role := a.Role
	b := getBox(n)
	id := getID(n)
	if role == AccessAuto && id != "" && b.Interactive {
		role = AccessButton
	}
	if role == AccessAuto || r.W <= 0 || r.H <= 0 {
		t.stack = append(t.stack, accessFrame{index: -1})
		return
	}
	tip := ""
	if tn, ok := n.(tooltipNode); ok {
		tip = tn.tooltip()
	}
	if p := t.absorbing(); p >= 0 && role == AccessRow && id == "" && a.Label == "" && t.nodes[p].Role == AccessRow {
		// A row drawn as a list's row (a kit.ListRow in flatui.Tree.Rows) is
		// that row: its text is the list row's.
		row := &t.nodes[p]
		row.Selected = row.Selected || a.Selected || b.Selected
		if row.Level == 0 {
			row.Level, row.Expandable, row.Expanded = max(a.Level, 0), a.Expandable, a.Expanded
		}
		if row.Help == "" {
			row.Help = tip
		}
		t.stack = append(t.stack, accessFrame{index: -1})
		return
	}
	label, derived := a.Label, false
	if label == "" && role.absorbs() {
		label, derived = tip, tip == ""
	} else if label == "" {
		label = tip
	}
	help := ""
	if !strings.HasPrefix(label, tip) { // "Close" says nothing more of "Close main.go"
		help = tip
	}
	i := t.add(AccessNode{Role: role, ID: id, Label: label, Value: a.Value, Help: help, Rect: r, Selected: a.Selected || b.Selected, Checked: a.Checked, Caret: -1,
		Level: max(a.Level, 0), Expandable: a.Expandable, Expanded: a.Expanded}, derived)
	t.stack = append(t.stack, accessFrame{index: i})
}

func (t *accessTree) exit() {
	if len(t.stack) > 0 {
		t.stack = t.stack[:len(t.stack)-1]
	}
}

// leaf records leaf n, painted at the visible rect r; grid is the CellsOp
// a Text drew (nil for other leaves).
func (t *accessTree) leaf(n Node, r PointRect, grid *CellsOp) {
	a := getAccess(n)
	if t.hidden() || a.Role == AccessHidden || r.W <= 0 || r.H <= 0 {
		return
	}
	e := AccessNode{ID: getID(n), Rect: r, Selected: a.Selected || getBox(n).Selected, Checked: a.Checked, Caret: -1}
	tip := ""
	if tn, ok := n.(tooltipNode); ok {
		tip = tn.tooltip()
	}
	text := ""
	switch l := n.(type) {
	case Button:
		e.Role, text, e.Disabled, e.Focused = AccessButton, l.Label, l.Disabled, l.Focused
	case Toggle:
		e.Role, text, e.Disabled, e.Focused, e.Checked = AccessCheckbox, l.Label, l.Disabled, l.Focused, l.Checked || a.Checked
		switch l.Kind {
		case ToggleSwitch:
			e.Role = AccessSwitch
		case ToggleRadio:
			e.Role = AccessRadio
		}
	case Slider:
		e.Role, e.Disabled, e.Focused, e.Value = AccessSlider, l.Disabled, l.Focused, percent(l.value())
	case Meter:
		e.Role, e.Value = AccessProgress, percent(l.value())
	case Input:
		e.Role, e.Value, e.Focused, text = AccessTextField, l.Value, l.Focused, l.Placeholder
		if l.Multiline {
			e.Role = AccessTextArea
		}
		e.Caret = min(max(l.Caret, 0), len(l.Value))
		e.CaretLine = strings.Count(l.Value[:e.Caret], "\n")
		e.SelStart, e.SelEnd = l.selection()
	case Label:
		if a.Role == AccessAuto && a.Label == "" {
			s := l.Text
			if len(l.Runs) > 0 {
				s = l.plain()
			}
			t.text(s, r, e.ID)
			return
		}
		e.Role, text = AccessText, l.Text
	case Image:
		e.Role, text = AccessImage, l.Text
	case Icon:
		if tip == "" && a.Role == AccessAuto && a.Label == "" {
			return // decorative
		}
		e.Role = AccessImage
	case Text:
		if grid == nil {
			return
		}
		value := ansi.Strip(grid.Content)
		selected := l.SelStart != l.SelEnd
		if l.Caret == nil && !l.Focused && !selected && a.Role == AccessAuto && a.Label == "" {
			t.text(value, r, e.ID)
			return
		}
		e.Role, e.Value, e.Focused = AccessText, value, l.Focused
		if l.Focused || selected || grid.Caret != nil {
			e.Role = AccessTextArea
		}
		if grid.Caret != nil {
			e.Caret, e.CaretLine = gridOffset(value, *grid.Caret), grid.Caret.Y
		}
		if selected {
			in := l.insetSides()
			from, to := gridOffset(value, l.SelStart.within(in)), gridOffset(value, l.SelEnd.within(in))
			e.SelStart, e.SelEnd = min(from, to), max(from, to)
		}
	default:
		if a.Role == AccessAuto {
			return
		}
	}
	if a.Role != AccessAuto {
		e.Role = a.Role
	}
	if a.Value != "" {
		e.Value = a.Value
	}
	e.Label = a.Label
	if e.Label == "" {
		e.Label = strings.TrimSpace(text)
	}
	if e.Label == "" {
		e.Label = tip
	} else if tip != "" && tip != e.Label {
		e.Help = tip
	}
	if e.Role == AccessText && e.Label == "" && e.Value == "" {
		return
	}
	if p := t.absorbing(); p >= 0 && !interactive(e.Role) {
		t.text(e.Label, r, e.ID)
		return
	}
	t.add(e, false)
}

// interactive reports whether an element of the role is one a user acts
// on, so it stays an element of its own inside a row or a tab (a tab's
// close button).
func interactive(r AccessRole) bool {
	switch r {
	case AccessText, AccessImage, AccessProgress:
		return false
	}
	return true
}

func percent(v float64) string { return fmt.Sprintf("%.0f%%", v*100) }

// gridOffset is the byte offset of cell c in text, a grid's plain lines
// (one per "\n"): the line's start plus its first c.X cells' bytes.
func gridOffset(text string, c Caret) int {
	off := 0
	lines := strings.Split(text, "\n")
	for y := 0; y < c.Y && y < len(lines); y++ {
		off += len(lines[y]) + 1
	}
	if c.Y >= len(lines) {
		return len(text)
	}
	line := lines[c.Y]
	cells := 0
	for i, r := range line {
		if cells >= c.X {
			return off + i
		}
		cells += max(ansi.StringWidth(string(r)), 1)
	}
	return off + len(line)
}
