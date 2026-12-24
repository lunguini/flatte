package flatui

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lunguini/flatte/flatest"
	"github.com/lunguini/flatte/flatui/layout"
)

func TestTreeVisibleRowsAndToggle(t *testing.T) {
	tr := NewTree([]TreeNode{
		{ID: "root", Label: "root", Children: []TreeNode{
			{ID: "api", Label: "api", Children: []TreeNode{{ID: "routes", Label: "routes"}}},
			{ID: "ui", Label: "ui"},
		}},
	})
	tr.SetHeight(10)
	tr.Toggle("root")
	if got := labels(tr.VisibleRows()); strings.Join(got, ",") != "root,api,ui" {
		t.Fatalf("visible after root expand = %v", got)
	}
	tr.Toggle("api")
	if got := labels(tr.VisibleRows()); strings.Join(got, ",") != "root,api,routes,ui" {
		t.Fatalf("visible after api expand = %v", got)
	}
}

func TestTreeCursorKeepsVisible(t *testing.T) {
	tr := NewTree([]TreeNode{
		{ID: "root", Label: "root", Children: []TreeNode{
			{ID: "a", Label: "a"},
			{ID: "b", Label: "b"},
			{ID: "c", Label: "c"},
		}},
	})
	tr.Toggle("root")
	tr.SetHeight(2)
	tr.MoveDown()
	tr.MoveDown()
	if tr.CursorID() != "b" {
		t.Fatalf("CursorID() = %q, want b", tr.CursorID())
	}
	if tr.Offset() != 1 {
		t.Fatalf("Offset() = %d, want 1", tr.Offset())
	}
}

func labels(rows []TreeRow) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.Label
	}
	return out
}

// TestTreeRowsAreTheVisibleWindowAsNodes: Rows is View as nodes, each row
// ID'd by its node's ID (stable as the tree expands) and the cursor row
// marked Selected.
func TestTreeRowsAreTheVisibleWindowAsNodes(t *testing.T) {
	tr := NewTree([]TreeNode{
		{ID: "a", Label: "a", Children: []TreeNode{{ID: "a1", Label: "a1"}, {ID: "a2", Label: "a2"}}},
		{ID: "b", Label: "b"},
	})
	tr.Toggle("a")
	tr.SetHeight(2)
	tr.MoveDown()
	tr.MoveDown() // cursor on a2; window a1..a2
	render := func(row TreeRow, selected bool) string {
		if selected {
			return "> " + row.Label
		}
		return "  " + row.Label
	}
	rows := tr.Rows("t", func(row TreeRow, selected bool) layout.Node {
		return layout.Label{Text: render(row, selected)}
	})
	if len(rows.Children) != 2 {
		t.Fatalf("Rows = %+v, want the 2 visible rows", rows)
	}
	for k, want := range []struct {
		id  string
		sel bool
	}{{"t:a1", false}, {"t:a2", true}} {
		r := rows.Children[k].(layout.Row)
		if r.ID != want.id || r.Box.Selected != want.sel {
			t.Fatalf("row %d = %q selected=%v, want %q %v", k, r.ID, r.Box.Selected, want.id, want.sel)
		}
	}
	got, _ := layout.SolveAndCompose(rows, 6, 2)
	if want := tr.View(render); flatest.CleanFrame(got) != want {
		t.Fatalf("Rows composed %q, want View %q", got, want)
	}
}

// The rows tell a screen reader their depth and whether they are open.
func TestTreeRowsAccess(t *testing.T) {
	tree := NewTree([]TreeNode{{ID: "src", Label: "src", Children: []TreeNode{{ID: "a", Label: "a.go"}}}, {ID: "docs", Label: "docs", Children: []TreeNode{{ID: "b", Label: "b.md"}}}})
	tree.SetHeight(10)
	tree.Toggle("src")
	rows := tree.Rows("t", func(row TreeRow, _ bool) layout.Node { return layout.Label{Text: row.Label} })
	got := layout.LayoutScene(rows, 200, 200, layout.Metrics{Column: 8, Line: 16, Step: 8, Access: true}).Access
	want := []layout.AccessNode{{ID: "t:src", Label: "src", Level: 1, Expandable: true, Expanded: true, Selected: true}, {ID: "t:a", Label: "a.go", Level: 2}, {ID: "t:docs", Label: "docs", Level: 1, Expandable: true}}
	if len(got) != len(want) {
		t.Fatalf("elements %+v", got)
	}
	for i, w := range want {
		if g := got[i]; g.Role != layout.AccessRow || g.ID != w.ID || g.Label != w.Label || g.Level != w.Level || g.Expandable != w.Expandable || g.Expanded != w.Expanded || g.Selected != w.Selected {
			t.Errorf("row %d: %+v, want %+v", i, g, w)
		}
	}
}

func folderTree() Tree {
	return NewTree([]TreeNode{
		{ID: "a", Label: "a", Children: []TreeNode{
			{ID: "a/b", Label: "b", Children: []TreeNode{{ID: "a/b/x", Label: "x"}}},
			{ID: "a/y", Label: "y"},
		}},
		{ID: "z", Label: "z", Children: []TreeNode{{ID: "z/w", Label: "w"}}},
	})
}

func treeIDs(t Tree) string {
	var ids []string
	for _, r := range t.VisibleRows() {
		ids = append(ids, r.ID)
	}
	return strings.Join(ids, " ")
}

func TestTreeExpandAndCollapseAll(t *testing.T) {
	tr := folderTree()
	tr.SetHeight(3)
	tr.Expand("a/b", "a", "z", "a/y", "nothing")
	if got := treeIDs(tr); got != "a a/b a/b/x a/y z z/w" {
		t.Fatalf("expanded: %s", got)
	}
	i, ok := tr.IndexOf("a/b/x")
	if !ok || i != 2 {
		t.Fatalf("a/b/x at %d %v", i, ok)
	}
	tr.SelectVisible(i)
	tr.Scroll(3) // the cursor's row is out of view
	kept := tr
	tr.CollapseAll()
	if got := treeIDs(tr); got != "a z" || tr.CursorID() != "a" || tr.Offset() != 0 {
		t.Fatalf("collapsed: %s, cursor %s, offset %d", got, tr.CursorID(), tr.Offset())
	}
	if _, ok := tr.IndexOf("a/b"); ok {
		t.Error("a folded row still has an index")
	}
	if got := treeIDs(kept); got != "a a/b a/b/x a/y z z/w" { // a copy is its own
		t.Errorf("the copy changed too: %s", got)
	}
	tr.Expand("a", "a/b", "z")
	tr.CollapseAll("a")
	if got := treeIDs(tr); got != "a a/b a/y z" {
		t.Errorf("collapsed all but a: %s", got)
	}
}

// Rows and indexes are kept while the tree is the same: a frame costs what it
// draws, however many rows there are.
func TestTreeRowsAreKept(t *testing.T) {
	nodes := make([]TreeNode, 20000)
	for i := range nodes {
		nodes[i] = TreeNode{ID: strconv.Itoa(i), Label: "x"}
	}
	tr := NewTree(nodes)
	tr.SetHeight(30)
	tr.IndexOf("0")
	if n := testing.AllocsPerRun(20, func() {
		tr.VisibleRows()
		tr.CursorID()
		tr.IndexOf("19999")
	}); n > 0 {
		t.Errorf("%v allocations to read an unchanged tree", n)
	}
}
