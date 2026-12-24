package kit

import (
	"testing"

	"github.com/lunguini/flatte/flatui/layout"
)

// TestKitComponentsNeedNoAccessCode: the sample, built with no accessibility
// code of its own, reads as tabs, rows, an option group and a named setting.
func TestKitComponentsNeedNoAccessCode(t *testing.T) {
	points := points
	points.Access = true
	nodes := layout.LayoutScene(sample(), 600, 600, points).Access
	byID := map[string]layout.AccessNode{}
	for _, n := range nodes {
		if n.ID != "" {
			byID[n.ID] = n
		}
	}
	index := func(id string) int {
		for i, n := range nodes {
			if n.ID == id {
				return i
			}
		}
		return -2
	}
	cases := []struct {
		id       string
		role     layout.AccessRole
		label    string
		selected bool
		checked  bool
		parent   string
	}{
		{id: "tabs", role: layout.AccessTabGroup},
		{id: "t0", role: layout.AccessTab, label: "main.go", selected: true, parent: "tabs"},
		{id: "t1", role: layout.AccessTab, label: "go.mod", parent: "tabs"},
		{id: "r0", role: layout.AccessRow, label: "main.go M", selected: true},
		{id: "r2", role: layout.AccessRow, label: "deep.go"},
		{id: "seg", role: layout.AccessGroup},
		{id: "seg:1", role: layout.AccessRadio, label: "On", checked: true, parent: "seg"},
		{id: "seg:0", role: layout.AccessRadio, label: "Off", parent: "seg"},
		{id: "set", role: layout.AccessGroup, label: "Wrap"},
		{id: "wrap", role: layout.AccessSwitch, parent: "set"},
		{id: "add", role: layout.AccessButton, label: "+"},
	}
	for _, c := range cases {
		n, ok := byID[c.id]
		if !ok {
			t.Errorf("%s: not an element", c.id)
			continue
		}
		if n.Role != c.role || n.Label != c.label || n.Selected != c.selected || n.Checked != c.checked {
			t.Errorf("%s: got %+v", c.id, n)
		}
		if c.parent != "" && n.Parent != index(c.parent) {
			t.Errorf("%s: parent %d, want %s (%d)", c.id, n.Parent, c.parent, index(c.parent))
		}
	}
	// A tab's close action stays a button of its own, named for its tab.
	strip := Tabs{ID: "s", Tabs: []Tab{{ID: "x", Label: "a.go", Close: "x.close"}}}.Layout()
	var closer layout.AccessNode
	for _, n := range layout.LayoutScene(strip, 600, 100, points).Access {
		if n.ID == "x.close" {
			closer = n
		}
	}
	if closer.Role != layout.AccessButton || closer.Label != "Close a.go" || closer.Help != "" || closer.Parent < 0 {
		t.Errorf("tab close: %+v", closer)
	}
}

// A Flush card's rows are rows (selected as picked, their text their
// label), and a captioned Section is a group named by its caption.
func TestCardRowsAndSectionsAccess(t *testing.T) {
	points := points
	points.Access = true
	sec := Section{ID: "repos", Title: "Repositories", Card: true, Flush: true, Children: []layout.Node{
		CardRow{ID: "c0", Selected: true, Children: []layout.Node{layout.Label{Text: "flatte"}}}.Layout(),
		CardRow{ID: "c1", Children: []layout.Node{layout.Label{Text: "penne"}}}.Layout(),
	}}.Layout()
	byID := map[string]layout.AccessNode{}
	nodes := layout.LayoutScene(sec, 400, 300, points).Access
	for _, n := range nodes {
		byID[n.ID] = n
	}
	if g := byID["repos"]; g.Role != layout.AccessGroup || g.Label != "Repositories" {
		t.Errorf("section: %+v", g)
	}
	for _, n := range nodes {
		if n.Role == layout.AccessText && n.Label == "Repositories" {
			t.Error("the caption read again as text inside its group")
		}
	}
	for id, want := range map[string]layout.AccessNode{
		"c0": {Role: layout.AccessRow, Label: "flatte", Selected: true},
		"c1": {Role: layout.AccessRow, Label: "penne"},
	} {
		n := byID[id]
		if n.Role != want.Role || n.Label != want.Label || n.Selected != want.Selected || n.Parent < 0 || nodes[n.Parent].ID != "repos" {
			t.Errorf("%s: %+v", id, n)
		}
	}
}

// A tree's rows say how deep they are and whether they are open; a list's
// do not. An unsaved tab's dot closes it, and says why it is a dot.
func TestTreeRowsAndUnsavedTabsAccess(t *testing.T) {
	points := points
	points.Access = true
	byID := map[string]layout.AccessNode{}
	for _, n := range layout.LayoutScene(layout.Col{Children: []layout.Node{
		ListRow{ID: "open", Title: "src", Disclosure: DisclosureOpen}.Layout(),
		ListRow{ID: "closed", Title: "kit", Disclosure: DisclosureClosed, Indent: 1}.Layout(),
		ListRow{ID: "leaf", Title: "a.go", Disclosure: DisclosureLeaf, Indent: 2}.Layout(),
		ListRow{ID: "flat", Title: "a.go", Indent: 1}.Layout(),
		Tabs{Tabs: []Tab{{ID: "t", Label: "b.go", Modified: true, Close: "t.close"}}}.Layout(),
	}}, 600, 400, points).Access {
		byID[n.ID] = n
	}
	for id, want := range map[string]layout.AccessNode{
		"open": {Level: 1, Expandable: true, Expanded: true}, "closed": {Level: 2, Expandable: true}, "leaf": {Level: 3}, "flat": {},
	} {
		if n := byID[id]; n.Role != layout.AccessRow || n.Level != want.Level || n.Expandable != want.Expandable || n.Expanded != want.Expanded {
			t.Errorf("%s: %+v", id, n)
		}
	}
	if n := byID["t.close"]; n.Label != "Close b.go" || n.Help != "Unsaved — close" {
		t.Errorf("unsaved tab's close: %+v", n)
	}
}
