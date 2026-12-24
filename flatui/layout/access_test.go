package layout

import "testing"

// accessOf solves root in a 400×300 frame and returns its tree.
func accessOf(t *testing.T, root Node) []AccessNode {
	t.Helper()
	m := testMetrics
	m.Access = true
	return LayoutScene(root, 400, 300, m).Access
}

func findAccess(t *testing.T, nodes []AccessNode, id string) (int, AccessNode) {
	t.Helper()
	for i, n := range nodes {
		if n.ID == id {
			return i, n
		}
	}
	t.Fatalf("no element %q in %+v", id, nodes)
	return -1, AccessNode{}
}

func TestAccessDerivesControlRoles(t *testing.T) {
	root := Col{Children: []Node{
		Button{NodeBase: NodeBase{ID: "ok", H: Fixed(1)}, Label: "OK", Focused: true},
		Button{NodeBase: NodeBase{ID: "gear", H: Fixed(1), Tooltip: "Settings"}, Icon: IconGear},
		Toggle{NodeBase: NodeBase{ID: "wrap", H: Fixed(1)}, Label: "Wrap", Checked: true},
		Toggle{NodeBase: NodeBase{ID: "dark", H: Fixed(1)}, Kind: ToggleSwitch, Label: "Dark"},
		Toggle{NodeBase: NodeBase{ID: "one", H: Fixed(1)}, Kind: ToggleRadio, Label: "One", Disabled: true},
		Slider{NodeBase: NodeBase{ID: "vol", H: Fixed(1)}, Value: 0.25},
		Input{NodeBase: NodeBase{ID: "q", H: Fixed(1)}, Value: "héllo", Caret: 3, Placeholder: "Search"},
		Input{NodeBase: NodeBase{ID: "msg", H: Fixed(3)}, Value: "a\nbc", Caret: 4, Multiline: true},
		Meter{NodeBase: NodeBase{ID: "load", H: Fixed(1)}, Value: 0.5},
		Label{NodeBase: NodeBase{ID: "hi", H: Fixed(1)}, Text: "Hello"},
		Icon{NodeBase: NodeBase{H: Fixed(1)}, Name: IconGear}, // decorative: none
	}}
	nodes := accessOf(t, root)
	want := map[string]AccessNode{
		"ok":   {Role: AccessButton, Label: "OK", Focused: true},
		"gear": {Role: AccessButton, Label: "Settings"},
		"wrap": {Role: AccessCheckbox, Label: "Wrap", Checked: true},
		"dark": {Role: AccessSwitch, Label: "Dark"},
		"one":  {Role: AccessRadio, Label: "One", Disabled: true},
		"vol":  {Role: AccessSlider, Value: "25%"},
		"q":    {Role: AccessTextField, Label: "Search", Value: "héllo", Caret: 3},
		"msg":  {Role: AccessTextArea, Value: "a\nbc", Caret: 4, CaretLine: 1},
		"load": {Role: AccessProgress, Value: "50%"},
		"hi":   {Role: AccessText, Label: "Hello"},
	}
	if len(nodes) != len(want) {
		t.Fatalf("got %d elements, want %d: %+v", len(nodes), len(want), nodes)
	}
	for id, w := range want {
		_, got := findAccess(t, nodes, id)
		if w.Caret == 0 && w.Role != AccessTextField && w.Role != AccessTextArea {
			w.Caret = -1
		}
		w.ID, w.Rect, w.Parent = id, got.Rect, -1
		if got != w {
			t.Errorf("%s: got %+v, want %+v", id, got, w)
		}
		if got.Rect.W <= 0 || got.Rect.H <= 0 {
			t.Errorf("%s: empty rect %+v", id, got.Rect)
		}
	}
}

func TestAccessFrameIsTheVisibleRect(t *testing.T) {
	root := Col{NodeBase: NodeBase{Pad: 1}, Children: []Node{
		Button{NodeBase: NodeBase{ID: "b", W: Fixed(10), H: Fixed(2)}, Label: "Go"},
	}}
	m := testMetrics
	m.Access = true
	s := LayoutScene(root, 400, 300, m)
	_, b := findAccess(t, s.Access, "b")
	if b.Rect != s.Rects["b"] {
		t.Fatalf("rect %+v, want the node's %+v", b.Rect, s.Rects["b"])
	}
	// Scrolled half out of view: only the visible part.
	scrolled := Scroll{NodeBase: NodeBase{H: Fixed(1)}, Child: Col{Children: []Node{
		Label{NodeBase: NodeBase{H: Fixed(1)}, Text: "a"},
		Button{NodeBase: NodeBase{ID: "hidden", H: Fixed(1)}, Label: "Below"},
	}}}
	for _, n := range accessOf(t, Col{Children: []Node{scrolled}}) {
		if n.ID == "hidden" {
			t.Fatalf("an element scrolled out of view is exposed: %+v", n)
		}
	}
}

func TestAccessRowReadsItsTextAndKeepsItsButtons(t *testing.T) {
	row := Row{NodeBase: NodeBase{ID: "row", H: Fixed(1), Access: Access{Role: AccessRow}, Box: Box{Selected: true}}, Children: []Node{
		Label{Text: "main.go"},
		Label{Text: "M"},
		Button{NodeBase: NodeBase{ID: "close", Tooltip: "Close"}, Icon: IconClose},
	}}
	list := Col{NodeBase: NodeBase{ID: "files", Access: Access{Role: AccessList, Label: "Files"}}, Children: []Node{row}}
	nodes := accessOf(t, list)
	li, l := findAccess(t, nodes, "files")
	ri, r := findAccess(t, nodes, "row")
	_, c := findAccess(t, nodes, "close")
	if l.Role != AccessList || l.Label != "Files" || l.Parent != -1 {
		t.Errorf("list %+v", l)
	}
	if r.Role != AccessRow || r.Label != "main.go M" || !r.Selected || r.Parent != li {
		t.Errorf("row %+v", r)
	}
	if c.Role != AccessButton || c.Label != "Close" || c.Parent != ri {
		t.Errorf("close %+v", c)
	}
	if len(nodes) != 3 {
		t.Errorf("text inside the row is an element of its own: %+v", nodes)
	}
}

func TestAccessInteractiveContainerIsAButton(t *testing.T) {
	icon := Row{NodeBase: NodeBase{ID: "rail", W: Fixed(2), H: Fixed(1), Tooltip: "Explorer", Box: Box{Interactive: true}}, Children: []Node{Icon{Name: IconGear}}}
	text := Row{NodeBase: NodeBase{ID: "chip", W: Fixed(8), H: Fixed(1), Box: Box{Interactive: true}}, Children: []Node{Label{Text: "Run"}}}
	nodes := accessOf(t, Col{Children: []Node{icon, text}})
	if _, n := findAccess(t, nodes, "rail"); n.Role != AccessButton || n.Label != "Explorer" {
		t.Errorf("icon button %+v", n)
	}
	if _, n := findAccess(t, nodes, "chip"); n.Role != AccessButton || n.Label != "Run" {
		t.Errorf("text button %+v", n)
	}
	if len(nodes) != 2 {
		t.Errorf("got %+v", nodes)
	}
}

func TestAccessHiddenAndExplicit(t *testing.T) {
	root := Col{Children: []Node{
		Col{NodeBase: NodeBase{Access: Access{Role: AccessHidden}}, Children: []Node{
			Button{NodeBase: NodeBase{ID: "secret", H: Fixed(1)}, Label: "x"},
		}},
		Label{NodeBase: NodeBase{ID: "count", H: Fixed(1), Access: Access{Label: "3 problems", Value: "3"}}, Text: "⚠3"},
		Button{NodeBase: NodeBase{ID: "plain", H: Fixed(1), Tooltip: "Run the tests"}, Label: "Run"},
	}}
	nodes := accessOf(t, root)
	for _, n := range nodes {
		if n.ID == "secret" {
			t.Fatalf("a hidden subtree is exposed: %+v", n)
		}
	}
	if _, n := findAccess(t, nodes, "count"); n.Role != AccessText || n.Label != "3 problems" || n.Value != "3" {
		t.Errorf("explicit label %+v", n)
	}
	if _, n := findAccess(t, nodes, "plain"); n.Label != "Run" || n.Help != "Run the tests" {
		t.Errorf("tooltip beside a label is help: %+v", n)
	}
}

func TestAccessTextWithCaretIsATextArea(t *testing.T) {
	ed := Text{NodeBase: NodeBase{ID: "ed", W: Fixed(10), H: Fixed(3)}, String: "one\ntwo\nthree", Caret: &Caret{X: 2, Y: 1}}
	nodes := accessOf(t, Col{Children: []Node{ed, Text{NodeBase: NodeBase{H: Fixed(1)}, String: "\x1b[1mstatus\x1b[0m"}}})
	_, n := findAccess(t, nodes, "ed")
	if n.Role != AccessTextArea || n.CaretLine != 1 || n.Value == "" {
		t.Fatalf("editor %+v", n)
	}
	if got := n.Value[n.Caret:]; len(got) < 1 || got[0] != 'o' {
		t.Errorf("caret at %d in %q: want before the o of two", n.Caret, n.Value)
	}
	var status bool
	for _, e := range nodes {
		if e.Role == AccessText && e.Label == "status" {
			status = true
		}
	}
	if !status {
		t.Errorf("caretless text is not static text without its escapes: %+v", nodes)
	}
}

// A grid says it is focused and what is selected, by the value read: with
// the caret scrolled out of view too, and with a selection either way
// round, past the lines shown or in a padded node.
func TestAccessTextFocusAndSelection(t *testing.T) {
	grid := func(edit func(*Text)) AccessNode {
		tx := Text{NodeBase: NodeBase{ID: "ed", W: Fixed(5), H: Fixed(3)}, String: "one\ntwo\nthree"}
		edit(&tx)
		_, n := findAccess(t, accessOf(t, Col{Children: []Node{tx}}), "ed")
		return n
	}
	if n := grid(func(x *Text) { x.Focused = true }); n.Role != AccessTextArea || !n.Focused || n.Caret != -1 {
		t.Errorf("focused, its caret out of view: %+v", n)
	}
	if n := grid(func(*Text) {}); n.Role != AccessText || n.Focused {
		t.Errorf("plain text: %+v", n)
	}
	for name, c := range map[string]struct {
		from, to Caret
		pad      int
		want     string
	}{
		"in a line":       {Caret{X: 1, Y: 1}, Caret{X: 3, Y: 1}, 0, "wo"},
		"backwards":       {Caret{X: 3, Y: 1}, Caret{X: 1, Y: 1}, 0, "wo"},
		"from above":      {Caret{X: 4, Y: -7}, Caret{X: 2}, 0, "on"},
		"to below":        {Caret{X: 3, Y: 2}, Caret{Y: 40}, 0, "ee"},
		"in a padded box": {Caret{X: 1, Y: 1}, Caret{X: 3, Y: 1}, 1, "wo"},
	} {
		n := grid(func(x *Text) {
			x.SelStart, x.SelEnd = c.from, c.to
			if c.pad > 0 {
				x.PadLeft, x.PadTop, x.W, x.H = c.pad, c.pad, Fixed(12), Fixed(6)
			}
		})
		if got := n.Value[n.SelStart:n.SelEnd]; n.Role != AccessTextArea || got != c.want {
			t.Errorf("%s: %q selected in %+v, want %q", name, got, n, c.want)
		}
	}
	_, in := findAccess(t, accessOf(t, Col{Children: []Node{Input{NodeBase: NodeBase{ID: "in"}, Value: "flatte", SelStart: 4, SelEnd: 1}}}), "in")
	if in.SelStart != 1 || in.SelEnd != 4 {
		t.Errorf("a field's selection %+v", in)
	}
}

// A row drawn as a list's row is one row: the outer one, with its text,
// depth and tooltip.
func TestAccessRowInARowIsOne(t *testing.T) {
	inner := Row{NodeBase: NodeBase{Tooltip: "src/a.go", Access: Access{Role: AccessRow, Selected: true, Level: 2, Expandable: true, Expanded: true}}, Children: []Node{Label{Text: "a.go"}}}
	nodes := accessOf(t, Col{Children: []Node{Row{NodeBase: NodeBase{ID: "row", Access: Access{Role: AccessRow}}, Children: []Node{inner}}}})
	if len(nodes) != 1 {
		t.Fatalf("elements %+v, want one row", nodes)
	}
	if n := nodes[0]; n.ID != "row" || n.Label != "a.go" || !n.Selected || n.Level != 2 || !n.Expandable || !n.Expanded || n.Help != "src/a.go" {
		t.Errorf("row %+v", n)
	}
}

func TestAccessOverlayIsALaterLayer(t *testing.T) {
	root := Col{Children: []Node{
		Button{NodeBase: NodeBase{ID: "page", H: Fixed(1)}, Label: "Page"},
		Col{NodeBase: NodeBase{Overlay: true, W: Fixed(10), H: Fixed(2)}, Children: []Node{
			Button{NodeBase: NodeBase{ID: "dlg", H: Fixed(1)}, Label: "OK"},
		}},
	}}
	nodes := accessOf(t, root)
	if _, n := findAccess(t, nodes, "page"); n.Layer != 0 {
		t.Errorf("page %+v", n)
	}
	if _, n := findAccess(t, nodes, "dlg"); n.Layer != 1 || n.Parent != -1 {
		t.Errorf("overlay %+v", n)
	}
}

func TestAccessIsBuiltOnlyWhenAsked(t *testing.T) {
	root := Button{NodeBase: NodeBase{ID: "b"}, Label: "Go"}
	if got := LayoutScene(root, 400, 300, testMetrics).Access; got != nil {
		t.Fatalf("built without Metrics.Access: %+v", got)
	}
	if got := accessOf(t, root); len(got) != 1 {
		t.Fatalf("with it: %+v", got)
	}
}
