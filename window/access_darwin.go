package window

import (
	"maps"
	"slices"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte/flatui/layout"
)

// A window's accessibility tree is its scene's (layout.Scene.Access),
// exposed to VoiceOver as FlatteAccessElement objects — NSAccessibilityElement
// subclasses whose getters read the Go side — under the view. Nothing is
// built until an assistive app first asks the view for its children; from
// then on the tree follows the frames drawn, and the elements keep their
// identity across frames (axKeys) so VoiceOver keeps its place.

// axTree is one window's exposed elements. Main thread only.
type axTree struct {
	st    *windowState
	nodes []layout.AccessNode
	keys  []string
	elems []objc.ID // by index into nodes
	byKey map[string]objc.ID
	kids  [][]objc.ID // by index into nodes
	top   []objc.ID
	// asked is set once an assistive app asked for the tree: frames keep
	// it current and post its changes from then on.
	asked bool
}

// axElement is what an element object stands for: element index of tree.
type axElement struct {
	tree  *axTree
	index int
}

var (
	axTrees = map[objc.ID]*axTree{}    // by view
	axElems = map[objc.ID]*axElement{} // by element object

	axClassOnce sync.Once
	axClass     objc.Class
	axClassErr  error

	axPostOnce         sync.Once
	axPostNotification func(element, name objc.ID)
)

// treeOf is st's tree, made on first use.
func treeOf(st *windowState) *axTree {
	t := axTrees[st.view]
	if t == nil {
		t = &axTree{st: st, byKey: map[string]objc.ID{}}
		axTrees[st.view] = t
	}
	return t
}

// dropAccess releases st's elements when its window closes.
func dropAccess(st *windowState) {
	t := axTrees[st.view]
	if t == nil {
		return
	}
	for _, e := range t.byKey {
		delete(axElems, e)
		e.Send(sel("release"))
	}
	delete(axTrees, st.view)
}

// accessNodes is the tree of the window's latest scene. The first call
// turns the host's trees on (frames build none before an assistive app
// asks) and lays the windows out again with them.
func (st *windowState) accessNodes() []layout.AccessNode {
	s, ok := st.ui.(*surface)
	if !ok {
		if st.drawn != nil {
			return st.drawn.scene.Access
		}
		return nil
	}
	if !s.h.access {
		s.h.access = true
		for _, o := range append([]*surface{s.h.surface}, slices.Collect(maps.Values(s.h.open))...) {
			o.dirty = true
		}
	}
	return s.fresh().Access
}

// accessFrameDrawn brings an asked-for tree up to the frame just drawn and
// tells VoiceOver what changed: the focus, and the focused text's value
// and caret.
func (st *windowState) accessFrameDrawn() {
	t := axTrees[st.view]
	if t == nil || !t.asked {
		return
	}
	nodes := st.accessNodes()
	if slices.Equal(nodes, t.nodes) {
		return
	}
	before := t.focus()
	t.update(nodes)
	after := t.focus()
	switch {
	case after.elem != before.elem:
		if after.elem != 0 {
			axNotify(after.elem, "AXFocusedUIElementChanged")
		}
	case after.elem != 0:
		if after.node.Value != before.node.Value {
			axNotify(after.elem, "AXValueChanged")
		}
		if a, b := after.node, before.node; a.Caret != b.Caret || a.SelStart != b.SelStart || a.SelEnd != b.SelEnd {
			axNotify(after.elem, "AXSelectedTextChanged")
		}
	}
}

type axFocus struct {
	elem objc.ID
	node layout.AccessNode
}

func (t *axTree) focus() axFocus {
	if i := axFocused(t.nodes); i >= 0 {
		return axFocus{t.elems[i], t.nodes[i]}
	}
	return axFocus{}
}

// sync brings the tree up to the shown frame.
func (t *axTree) sync() {
	if nodes := t.st.accessNodes(); t.elems == nil || !slices.Equal(nodes, t.nodes) {
		t.update(nodes)
	}
}

// update makes the tree nodes', reusing the elements whose keys stay.
func (t *axTree) update(nodes []layout.AccessNode) {
	cls, err := registerAccessClass()
	if err != nil {
		return
	}
	t.nodes = slices.Clone(nodes)
	t.keys = axKeys(nodes)
	t.elems = make([]objc.ID, len(nodes))
	t.kids = make([][]objc.ID, len(nodes))
	t.top = t.top[:0]
	next := make(map[string]objc.ID, len(nodes))
	for i, k := range t.keys {
		e := t.byKey[k]
		if e == 0 {
			e = objc.ID(cls).Send(sel("new"))
		}
		axElems[e] = &axElement{tree: t, index: i}
		t.elems[i], next[k] = e, e
		if p := nodes[i].Parent; p >= 0 && p < i {
			t.kids[p] = append(t.kids[p], e)
		} else {
			t.top = append(t.top, e)
		}
	}
	for k, e := range t.byKey {
		if _, kept := next[k]; !kept {
			delete(axElems, e)
			e.Send(sel("release"))
		}
	}
	t.byKey = next
}

// axNotify posts an NSAccessibility notification about element.
func axNotify(element objc.ID, name string) {
	axPostOnce.Do(func() {
		lib, err := purego.Dlopen(frameworkCocoa, purego.RTLD_GLOBAL|purego.RTLD_LAZY)
		if err != nil {
			return
		}
		if _, err := purego.Dlsym(lib, "NSAccessibilityPostNotification"); err == nil {
			purego.RegisterLibFunc(&axPostNotification, lib, "NSAccessibilityPostNotification")
		}
	})
	if axPostNotification != nil {
		axPostNotification(element, nsString(name))
	}
}

// idArray is ids as an NSArray.
func idArray(ids []objc.ID) objc.ID {
	a := class("NSMutableArray").Send(sel("arrayWithCapacity:"), uint(len(ids)))
	for _, id := range ids {
		a.Send(sel("addObject:"), id)
	}
	return a
}

// axScreenRect is r, in st's view's points, in screen coordinates.
func (st *windowState) axScreenRect(r layout.PointRect) CGRect {
	inWindow := objc.Send[CGRect](st.view, sel("convertRect:toView:"), rectOf(r), objc.ID(0))
	return objc.Send[CGRect](st.window, sel("convertRectToScreen:"), inWindow)
}

// axViewPoint is p, a screen point, in st's view's points.
func (st *windowState) axViewPoint(p CGPoint) CGPoint {
	inWindow := objc.Send[CGPoint](st.window, sel("convertPointFromScreen:"), p)
	return objc.Send[CGPoint](st.view, sel("convertPoint:fromView:"), inWindow, objc.ID(0))
}

// accessViewMethods are the view's NSAccessibility methods: its children
// are the tree's top elements, and it finds the element under a point and
// the focused one.
func accessViewMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("accessibilityChildren"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			st := stateOf(self)
			if st == nil {
				return idArray(nil)
			}
			t := treeOf(st)
			t.asked = true
			t.sync()
			return idArray(t.top)
		}},
		{Cmd: sel("accessibilityHitTest:"), Fn: func(self objc.ID, _ objc.SEL, p CGPoint) objc.ID {
			st := stateOf(self)
			if st == nil {
				return self
			}
			t := treeOf(st)
			t.asked = true
			t.sync()
			v := st.axViewPoint(p)
			if i := axHit(t.nodes, v.X, v.Y); i >= 0 {
				return t.elems[i]
			}
			return self
		}},
		{Cmd: sel("accessibilityFocusedUIElement"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			st := stateOf(self)
			if st == nil {
				return self
			}
			t := treeOf(st)
			t.asked = true
			t.sync()
			if f := t.focus(); f.elem != 0 {
				return f.elem
			}
			return self
		}},
	}
}

// elementOf is what element self stands for; ok is false once it left the
// tree (VoiceOver may still hold it).
func elementOf(self objc.ID) (*axTree, int, layout.AccessNode, bool) {
	e := axElems[self]
	if e == nil || e.index >= len(e.tree.nodes) {
		return nil, 0, layout.AccessNode{}, false
	}
	return e.tree, e.index, e.tree.nodes[e.index], true
}

func registerAccessClass() (objc.Class, error) {
	axClassOnce.Do(func() {
		axClass, axClassErr = objc.RegisterClass("FlatteAccessElement", objc.GetClass("NSAccessibilityElement"), nil, nil, accessElementMethods())
	})
	return axClass, axClassErr
}

func accessElementMethods() []objc.MethodDef {
	node := func(self objc.ID) layout.AccessNode {
		_, _, n, _ := elementOf(self)
		return n
	}
	str := func(f func(layout.AccessNode) string) func(objc.ID, objc.SEL) objc.ID {
		return func(self objc.ID, _ objc.SEL) objc.ID {
			if _, _, n, ok := elementOf(self); ok {
				if s := f(n); s != "" {
					return nsString(s)
				}
			}
			return 0
		}
	}
	return []objc.MethodDef{
		{Cmd: sel("isAccessibilityElement"), Fn: func(objc.ID, objc.SEL) bool { return true }},
		{Cmd: sel("accessibilityRole"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			role, _ := axRoleOf(node(self))
			return nsString(role)
		}},
		{Cmd: sel("accessibilitySubrole"), Fn: str(func(n layout.AccessNode) string {
			_, sub := axRoleOf(n)
			return sub
		})},
		{Cmd: sel("accessibilityLabel"), Fn: str(axLabel)},
		{Cmd: sel("accessibilityHelp"), Fn: str(func(n layout.AccessNode) string { return n.Help })},
		{Cmd: sel("accessibilityIdentifier"), Fn: str(func(n layout.AccessNode) string { return n.ID })},
		{Cmd: sel("accessibilityValue"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			_, _, n, ok := elementOf(self)
			switch {
			case !ok:
				return 0
			case axToggles(n.Role):
				on := n.Checked || n.Role == layout.AccessTab && n.Selected
				v := 0
				if on {
					v = 1
				}
				return class("NSNumber").Send(sel("numberWithInt:"), int32(v))
			case n.Value != "":
				return nsString(n.Value)
			case axText(n.Role):
				return nsString("")
			}
			return 0
		}},
		{Cmd: sel("accessibilityFrame"), Fn: func(self objc.ID, _ objc.SEL) CGRect {
			t, _, n, ok := elementOf(self)
			if !ok || states[t.st.view] != t.st {
				return CGRect{}
			}
			return t.st.axScreenRect(n.Rect)
		}},
		{Cmd: sel("accessibilityParent"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			t, _, n, ok := elementOf(self)
			if !ok {
				return 0
			}
			if n.Parent >= 0 && n.Parent < len(t.elems) {
				return t.elems[n.Parent]
			}
			return t.st.view
		}},
		{Cmd: sel("accessibilityChildren"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			t, i, _, ok := elementOf(self)
			if !ok {
				return idArray(nil)
			}
			return idArray(t.kids[i])
		}},
		{Cmd: sel("accessibilityWindow"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			if t, _, _, ok := elementOf(self); ok {
				return t.st.window
			}
			return 0
		}},
		{Cmd: sel("accessibilityTopLevelUIElement"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			if t, _, _, ok := elementOf(self); ok {
				return t.st.window
			}
			return 0
		}},
		{Cmd: sel("isAccessibilityEnabled"), Fn: func(self objc.ID, _ objc.SEL) bool { return !node(self).Disabled }},
		{Cmd: sel("isAccessibilitySelected"), Fn: func(self objc.ID, _ objc.SEL) bool { return node(self).Selected }},
		{Cmd: sel("isAccessibilityFocused"), Fn: func(self objc.ID, _ objc.SEL) bool { return node(self).Focused }},
		{Cmd: sel("accessibilityNumberOfCharacters"), Fn: func(self objc.ID, _ objc.SEL) int {
			return utf16Len(node(self).Value)
		}},
		{Cmd: sel("accessibilitySelectedTextRange"), Fn: func(self objc.ID, _ objc.SEL) NSRange {
			if at, n, ok := axSelection(node(self)); ok {
				return NSRange{Location: uint(at), Length: uint(n)}
			}
			return NSRange{Location: nsNotFound}
		}},
		{Cmd: sel("accessibilitySelectedText"), Fn: str(func(n layout.AccessNode) string {
			if !axText(n.Role) || n.SelStart >= n.SelEnd {
				return ""
			}
			return n.Value[min(n.SelStart, len(n.Value)):min(n.SelEnd, len(n.Value))]
		})},
		// The text by line and by range, which VoiceOver reads as the caret
		// moves.
		{Cmd: sel("accessibilityStringForRange:"), Fn: func(self objc.ID, _ objc.SEL, r NSRange) objc.ID {
			return nsString(axSubstring(node(self).Value, r.Location, r.Length))
		}},
		{Cmd: sel("accessibilityLineForIndex:"), Fn: func(self objc.ID, _ objc.SEL, at int) int {
			return axLineAt(node(self).Value, at)
		}},
		{Cmd: sel("accessibilityRangeForLine:"), Fn: func(self objc.ID, _ objc.SEL, line int) NSRange {
			if at, n, ok := axLineRange(node(self).Value, line); ok {
				return NSRange{Location: uint(at), Length: uint(n)}
			}
			return NSRange{Location: nsNotFound}
		}},
		// A tree's row, by its depth (AppKit counts from 0) and whether it
		// is open.
		{Cmd: sel("accessibilityDisclosureLevel"), Fn: func(self objc.ID, _ objc.SEL) int { return max(node(self).Level-1, 0) }},
		{Cmd: sel("isAccessibilityDisclosed"), Fn: func(self objc.ID, _ objc.SEL) bool { return node(self).Expanded }},
		{Cmd: sel("isAccessibilityExpanded"), Fn: func(self objc.ID, _ objc.SEL) bool { return node(self).Expanded }},
		{Cmd: sel("accessibilityVisibleCharacterRange"), Fn: func(self objc.ID, _ objc.SEL) NSRange {
			return NSRange{Length: uint(utf16Len(node(self).Value))}
		}},
		{Cmd: sel("accessibilityInsertionPointLineNumber"), Fn: func(self objc.ID, _ objc.SEL) int {
			if n := node(self); axText(n.Role) && n.Caret >= 0 {
				return n.CaretLine
			}
			return 0
		}},
		// Only a pressable element offers a press, and it reaches the
		// element's own node: a list or a group is not pressed, nor one
		// of the rows or options under its middle.
		{Cmd: sel("isAccessibilitySelectorAllowed:"), Fn: func(self objc.ID, _ objc.SEL, s objc.SEL) bool {
			switch s {
			case sel("accessibilityPerformPress"):
				return axPressable(node(self))
			case sel("accessibilityDisclosureLevel"):
				return node(self).Level > 0
			case sel("isAccessibilityDisclosed"), sel("isAccessibilityExpanded"):
				return node(self).Expandable
			case sel("accessibilityStringForRange:"), sel("accessibilityLineForIndex:"), sel("accessibilityRangeForLine:"), sel("accessibilitySelectedText"):
				return axText(node(self).Role)
			}
			return true
		}},
		{Cmd: sel("accessibilityPerformPress"), Fn: func(self objc.ID, _ objc.SEL) bool {
			t, _, n, ok := elementOf(self)
			if !ok || !axPressable(n) || states[t.st.view] != t.st {
				return false
			}
			return t.st.ui.press(n.ID)
		}},
	}
}
