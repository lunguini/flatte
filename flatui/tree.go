package flatui

import (
	"maps"
	"slices"
	"strings"

	"github.com/lunguini/flatte/flatui/layout"
)

// TreeNode is one node in an app-owned tree.
type TreeNode struct {
	ID       string
	Label    string
	Children []TreeNode
}

// TreeRow is a visible tree row after expansion state has been applied.
type TreeRow struct {
	ID         string
	Label      string
	Depth      int
	Expandable bool
	Expanded   bool
}

// Tree is expandable tree state. The app owns it and decides styling and
// node data; Tree tracks expansion, cursor, and scroll. Handle gives it a
// native outline's keys and pointer; the methods are there for an app
// that binds its own.
type Tree struct {
	// Unfocused gives selected rows the quieter fill in Rows. Set it on
	// a view copy when another pane has the keyboard.
	Unfocused bool

	nodes    []TreeNode
	expanded map[string]bool
	cursor   int
	offset   int
	height   int
	sticky   bool
	shown    *treeRows  // the visible rows, made again when nodes or expanded change
	typed    typeBuffer // type-to-select's prefix, for Handle
	wheel    float64    // a trackpad's part rows, for Handle
}

// treeRows are a tree's visible rows and, once asked for, where each is.
type treeRows struct {
	rows []TreeRow
	at   map[string]int
}

// reflow makes the visible rows again.
func (t *Tree) reflow() {
	rows := []TreeRow{}
	t.appendVisibleRows(&rows, t.nodes, 0)
	t.shown = &treeRows{rows: rows}
}

// SetSticky turns sticky folders on: Pinned reports them, and moving the
// cursor keeps it below them (the wheel still scrolls past it). Off (the default), Pinned is empty.
func (t *Tree) SetSticky(on bool) {
	t.sticky = on
	t.clamp(t.cursorShown())
}

// NewTree returns a tree with the given nodes.
func NewTree(nodes []TreeNode) Tree {
	t := Tree{nodes: cloneTreeNodes(nodes), expanded: map[string]bool{}}
	t.reflow()
	return t
}

// SetHeight sets the number of visible rows, clamped to the supported widget
// dimension range; a visible cursor stays visible.
func (t *Tree) SetHeight(h int) {
	shown := t.cursorShown()
	t.height = clampWidgetDimension(h)
	t.clamp(shown)
}

// SetNodes replaces the tree data, preserving expansion for IDs that still
// exist and still have children. A visible cursor stays visible.
func (t *Tree) SetNodes(nodes []TreeNode) {
	shown := t.cursorShown()
	t.nodes = cloneTreeNodes(nodes)
	expandable := map[string]bool{}
	collectExpandable(expandable, t.nodes)
	nextExpanded := map[string]bool{}
	for id, expanded := range t.expanded {
		if expanded && expandable[id] {
			nextExpanded[id] = true
		}
	}
	t.expanded = nextExpanded
	t.reflow()
	t.clamp(shown)
}

// Toggle expands or collapses the node with id. Unknown and leaf IDs are
// no-op. A visible cursor stays visible.
func (t *Tree) Toggle(id string) {
	if !treeHasChildren(t.nodes, id) {
		return
	}
	next := maps.Clone(t.expanded)
	if next == nil {
		next = map[string]bool{}
	}
	if next[id] {
		delete(next, id)
	} else {
		next[id] = true
	}
	t.setExpanded(next)
}

// Expand opens the nodes with ids, all at once: a node under a closed one is
// open once that is. Unknown and leaf IDs are left out.
func (t *Tree) Expand(ids ...string) {
	expandable := map[string]bool{}
	collectExpandable(expandable, t.nodes)
	next := maps.Clone(t.expanded)
	if next == nil {
		next = map[string]bool{}
	}
	for _, id := range ids {
		if expandable[id] {
			next[id] = true
		}
	}
	t.setExpanded(next)
}

// CollapseAll closes every node but those with the IDs keep (a list of
// projects' own rows). The cursor goes to the row its item is folded into,
// and into view.
func (t *Tree) CollapseAll(keep ...string) {
	next := map[string]bool{}
	for _, id := range keep {
		if t.expanded[id] {
			next[id] = true
		}
	}
	t.setExpanded(next)
	t.moved()
}

// setExpanded opens exactly the nodes in next. The cursor stays on its item
// as rows open or close above it; an item folded away leaves it on the
// nearest row that holds it. A visible cursor stays visible.
func (t *Tree) setExpanded(next map[string]bool) {
	shown, selected := t.cursorShown(), t.CursorID()
	t.expanded = next
	t.reflow()
	path := treePathTo(t.nodes, selected)
	for i := len(path) - 1; i >= 0; i-- {
		if at, ok := t.IndexOf(path[i]); ok {
			t.cursor = at
			break
		}
	}
	t.clampRows(len(t.VisibleRows()), shown)
}

// treePathTo is the IDs from a top node down to the one with id, nil when
// there is none.
func treePathTo(nodes []TreeNode, id string) []string {
	for _, n := range nodes {
		if n.ID == id {
			return []string{id}
		}
		if below := treePathTo(n.Children, id); below != nil {
			return append([]string{n.ID}, below...)
		}
	}
	return nil
}

// IndexOf is the index among VisibleRows of the row with id; false while it
// is not shown. It costs no walk of the rows after the first call.
func (t Tree) IndexOf(id string) (int, bool) {
	if t.shown == nil {
		return 0, false
	}
	if t.shown.at == nil {
		t.shown.at = make(map[string]int, len(t.shown.rows))
		for i, r := range t.shown.rows {
			if _, twice := t.shown.at[r.ID]; !twice {
				t.shown.at[r.ID] = i
			}
		}
	}
	i, ok := t.shown.at[id]
	return i, ok
}

// MoveUp / MoveDown move the cursor by one visible row, keeping it visible.
func (t *Tree) MoveUp()   { t.cursor--; t.moved() }
func (t *Tree) MoveDown() { t.cursor++; t.moved() }

// SelectVisible moves the cursor to the visible row index i, keeping it
// visible.
func (t *Tree) SelectVisible(i int) {
	t.cursor = i
	t.moved()
}

// Scroll moves the visible window by rows (negative: up), clamped, leaving
// the cursor where it is — for a mouse wheel. The cursor's row may scroll
// out of view; moving the cursor brings it back.
func (t *Tree) Scroll(rows int) {
	t.offset += rows
	t.clamp(false)
}

// CursorID is the ID of the selected visible row, or "" when the tree is empty.
func (t Tree) CursorID() string {
	rows := t.VisibleRows()
	if len(rows) == 0 {
		return ""
	}
	cursor := min(max(t.cursor, 0), len(rows)-1)
	return rows[cursor].ID
}

// Offset is the index of the first visible row.
func (t Tree) Offset() int { return t.offset }

// VisibleRows returns all rows visible under the current expansion state.
// The rows are the tree's own, made when it changes: read them, do not write
// to them.
func (t Tree) VisibleRows() []TreeRow {
	if t.shown == nil {
		return []TreeRow{}
	}
	return slices.Clip(t.shown.rows)
}

// View renders the visible window of rows. The app decides each row's marker,
// indentation, and styling through render.
func (t Tree) View(render func(row TreeRow, selected bool) string) string {
	rows, cursor := t.window()
	out := make([]string, 0, len(rows))
	for i, row := range rows {
		if render != nil {
			out = append(out, render(row, i == cursor))
		} else {
			out = append(out, row.Label)
		}
	}
	return strings.Join(out, "\n")
}

// Rows returns the visible window of rows as nodes, for a Frame.Root: row is
// called for each visible row with whether it is the cursor row, and each
// result is wrapped in a Row with ID "id:<node ID>" (stable as the tree
// expands, so MouseEvent.Target names the clicked node) whose Box is marked
// Selected for the cursor row. The Col is the app's to name and size.
func (t Tree) Rows(id string, row func(row TreeRow, selected bool) layout.Node) layout.Col {
	rows, cursor := t.window()
	var col layout.Col
	for i, r := range rows {
		nb := selectionRow(id+":"+r.ID, i == cursor, t.Unfocused)
		nb.Access.Role, nb.Access.Level = layout.AccessRow, r.Depth+1
		nb.Access.Expandable, nb.Access.Expanded = r.Expandable, r.Expanded
		col.Children = append(col.Children, layout.Row{
			NodeBase: nb,
			Children: []layout.Node{row(r, i == cursor)},
		})
	}
	return col
}

// Pinned is the folders to keep at the top of the window (sticky folders,
// after SetSticky(true)):
// the ancestors, outermost first, of the rows at the top of the window
// whose own rows have scrolled above it. An app draws them over the
// window's first len(Pinned()) rows, which they hide. One row of the window
// is always left to the tree's own rows; none before a height is set.
func (t Tree) Pinned() []TreeRow {
	if !t.canPin() {
		return nil
	}
	return t.pinned(t.VisibleRows())
}

func (t Tree) canPin() bool {
	return t.sticky && t.height > 1 && t.offset > 0
}

func (t Tree) pinned(rows []TreeRow) []TreeRow {
	if len(rows) == 0 {
		return nil
	}
	off := min(max(t.offset, 0), max(len(rows)-t.height, 0))
	most := min(t.height-1, len(rows)-off-1)
	// above is the ancestors of the row n below the window's top that are
	// above that row's slot, outermost first.
	above := func(n int) []TreeRow {
		i := off + n
		var out []TreeRow
		for depth, j := rows[i].Depth, i-1; depth > 0 && j >= 0; j-- {
			if rows[j].Depth == depth-1 {
				out = append(out, rows[j])
				depth--
			}
		}
		slices.Reverse(out)
		return out
	}
	n := min(len(above(0)), most)
	if n == 0 {
		return nil
	}
	// Grow while the row below the pins has more folders above it, then
	// give way to a folder's end: the pins are the outermost n of the
	// folders of the row they sit on.
	for n < most {
		if f := len(above(n)); f > n {
			n = min(f, most)
			continue
		}
		break
	}
	for n > 0 && len(above(n)) < n {
		n--
	}
	if n == 0 {
		return nil
	}
	return above(n)[:n]
}

// window returns the visible rows and the cursor's index among them (-1
// when it is outside the window).
func (t Tree) window() ([]TreeRow, int) {
	if t.height <= 0 {
		return nil, -1
	}
	rows := t.VisibleRows()
	if len(rows) == 0 {
		return nil, -1
	}
	offset := min(max(t.offset, 0), max(len(rows)-t.height, 0))
	cursor := min(max(t.cursor, 0), len(rows)-1)
	end := min(offset+t.height, len(rows))
	return rows[offset:end], cursor - offset
}

func (t Tree) appendVisibleRows(rows *[]TreeRow, nodes []TreeNode, depth int) {
	for _, node := range nodes {
		expandable := len(node.Children) > 0
		expanded := expandable && t.expanded[node.ID]
		*rows = append(*rows, TreeRow{
			ID:         node.ID,
			Label:      node.Label,
			Depth:      depth,
			Expandable: expandable,
			Expanded:   expanded,
		})
		if expanded {
			t.appendVisibleRows(rows, node.Children, depth+1)
		}
	}
}

// cursorShown reports whether the cursor's row is in the window (always,
// before a height is set).
func (t Tree) cursorShown() bool {
	return t.height <= 0 || t.cursor >= t.offset && t.cursor < t.offset+t.height
}

// clamp keeps the cursor and the window in range, and with reveal the
// window on the cursor.
func (t *Tree) clamp(reveal bool) {
	t.clampRows(len(t.VisibleRows()), reveal)
}

func (t *Tree) clampRows(n int, reveal bool) {
	t.cursor = min(max(t.cursor, 0), max(n-1, 0))
	if reveal && t.height > 0 {
		if t.cursor < t.offset {
			t.offset = t.cursor
		} else if t.cursor >= t.offset+t.height {
			t.offset = t.cursor - t.height + 1
		}
	}
	t.offset = min(max(t.offset, 0), max(n-t.height, 0))
}

// moved keeps the cursor in view after the cursor moved, out from under
// the pinned folders too. Only cursor moves do this: a wheel may scroll the
// cursor's row under the pins and past it, and keeping a visible cursor
// visible (a new height every frame) must not pull the window back.
func (t *Tree) moved() {
	rows := t.VisibleRows()
	t.clampRows(len(rows), true)
	for t.canPin() && t.cursor < t.offset+len(t.pinned(rows)) {
		t.offset--
	}
}

func cloneTreeNodes(nodes []TreeNode) []TreeNode {
	out := make([]TreeNode, len(nodes))
	for i, node := range nodes {
		out[i] = TreeNode{
			ID:       node.ID,
			Label:    node.Label,
			Children: cloneTreeNodes(node.Children),
		}
	}
	return out
}

func collectExpandable(out map[string]bool, nodes []TreeNode) {
	for _, node := range nodes {
		if len(node.Children) > 0 {
			out[node.ID] = true
			collectExpandable(out, node.Children)
		}
	}
}

func treeHasChildren(nodes []TreeNode, id string) bool {
	for _, node := range nodes {
		if node.ID == id {
			return len(node.Children) > 0
		}
		if treeHasChildren(node.Children, id) {
			return true
		}
	}
	return false
}
