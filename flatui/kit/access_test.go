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
	// A tab's close action stays a button of its own, named by its tooltip.
	strip := Tabs{ID: "s", Tabs: []Tab{{ID: "x", Label: "a.go", Close: "x.close"}}}.Layout()
	var closer layout.AccessNode
	for _, n := range layout.LayoutScene(strip, 600, 100, points).Access {
		if n.ID == "x.close" {
			closer = n
		}
	}
	if closer.Role != layout.AccessButton || closer.Label != "Close" || closer.Parent < 0 {
		t.Errorf("tab close: %+v", closer)
	}
}
