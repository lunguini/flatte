package window

import (
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// pressState is a popover list, a segmented choice and a setting, each a
// container whose middle another node covers.
func pressState() *testState {
	return &testState{root: func(*testState) layout.Node {
		return layout.Col{Children: []layout.Node{
			kit.Segmented{ID: "seg", Options: []string{"One", "Two", "Three"}}.Layout(),
			kit.Setting{ID: "set", Name: "Wrap", Control: layout.Toggle{NodeBase: layout.NodeBase{ID: "wrap"}, Label: "Wrap"}}.Layout(),
			layout.Row{NodeBase: layout.NodeBase{ID: "row", Box: layout.Box{Interactive: true}, Access: layout.Access{Role: layout.AccessRow}}, Children: []layout.Node{
				layout.Button{NodeBase: layout.NodeBase{ID: "inner", W: layout.Grow(1)}, Label: "Inner"},
			}},
			kit.Popover{ID: "pop", Width: layout.Fixed(20), Rows: []kit.ListRow{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}}.Layout(),
		}}
	}}
}

func pressTargets(evs []flatte.Event) []string {
	var out []string
	for _, ev := range evs {
		if me, ok := ev.(flatte.MouseEvent); ok && me.Button == flatte.MouseLeft {
			out = append(out, me.Target)
		}
	}
	return out
}

// A press reaches the node itself, though another node covers its middle.
func TestSurfacePressTargetsTheNode(t *testing.T) {
	s := pressState()
	h, _ := newTestHost(t, s)
	h.start(400, 400)
	h.render()
	for _, id := range []string{"row", "b", "seg:1"} {
		s.events = nil
		if !h.press(id) {
			t.Fatalf("%s: press refused", id)
		}
		var actions []flatte.MouseAction
		for _, ev := range s.events {
			if me, ok := ev.(flatte.MouseEvent); ok {
				actions = append(actions, me.Action)
			}
		}
		if got := pressTargets(s.events); len(got) != 2 || got[0] != id || got[1] != id ||
			actions[0] != flatte.MousePress || actions[1] != flatte.MouseRelease {
			t.Errorf("%s: pressed %v %v, want a press and release on it", id, got, actions)
		}
	}
	if h.press("") || h.press("missing") {
		t.Error("pressed a node that is not there")
	}
}

func TestAXPressable(t *testing.T) {
	for _, tc := range []struct {
		n    layout.AccessNode
		want bool
	}{
		{layout.AccessNode{Role: layout.AccessButton, ID: "ok"}, true},
		{layout.AccessNode{Role: layout.AccessRow, ID: "r"}, true},
		{layout.AccessNode{Role: layout.AccessRadio, ID: "o"}, true},
		{layout.AccessNode{Role: layout.AccessButton, ID: "ok", Disabled: true}, false},
		{layout.AccessNode{Role: layout.AccessButton}, false}, // nothing to deliver it to
		{layout.AccessNode{Role: layout.AccessList, ID: "l"}, false},
		{layout.AccessNode{Role: layout.AccessGroup, ID: "g"}, false},
		{layout.AccessNode{Role: layout.AccessTextField, ID: "f"}, false},
	} {
		if got := axPressable(tc.n); got != tc.want {
			t.Errorf("%+v: pressable %v, want %v", tc.n, got, tc.want)
		}
	}
}
