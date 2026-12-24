package window

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

// Declared windows become real AppKit windows: in their tab group (whose
// delegate offers the tab bar's "+"), as the next tab of TabWith, showing
// their document and its edited dot; the main window hides, leaving its
// tabs, when the app closes it.
func TestNativeWindowsTabsAndDocuments(t *testing.T) {
	needDisplay(t)
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	var newTabs []string
	defer func(f func(string)) { delegateNewTab = f }(delegateNewTab)
	onMain(func() {
		withPool(func() {
			class("NSApplication").Send(sel("sharedApplication"))
			cls, err := registerViewClass()
			if err != nil {
				t.Error(err)
				return
			}
			delegate, err := newDelegate(func() {})
			if err != nil {
				t.Error(err)
				return
			}
			defer delegate.Send(sel("release"))
			tabs, done, err := newTabDelegate(func(id string) { newTabs = append(newTabs, id) })
			if err != nil {
				t.Error(err)
				return
			}
			defer done()
			h, _ := newTestHost(t, &testState{content: "x"})
			m := layout.Metrics{Column: 8, Line: 20}
			win, view := makeWindow(cls, m, "main", 40, 10, 20, 4, "", chrome{})
			defer win.Send(sel("release"))
			defer view.Send(sel("release"))
			main := &windowState{ui: h.surface, m: m, window: win, view: view}
			register(main)
			defer unregister(main)
			n := nativeWindows{cls: cls, main: func() *windowState { return main }, delegate: delegate, tabs: tabs,
				focused: func(string) {}, closeRequested: func(string) {}}

			n.openWindow(flatte.Window{TabGroup: "docs", File: "/tmp/a.go", Edited: true}, h.surface)
			if got := plainString(win.Send(sel("tabbingIdentifier"))); got != "docs" {
				t.Errorf("tabbing identifier %q", got)
			}
			if got := plainString(win.Send(sel("representedFilename"))); got != "/tmp/a.go" {
				t.Errorf("represented file %q", got)
			}
			if !objc.Send[bool](win, sel("isDocumentEdited")) {
				t.Error("edited dot not shown")
			}
			if win.Send(sel("delegate")) != tabs {
				t.Error("a tabbed window lacks the tab delegate")
			}
			if !objc.Send[bool](tabs, sel("respondsToSelector:"), sel("newWindowForTab:")) || objc.Send[bool](delegate, sel("respondsToSelector:"), sel("newWindowForTab:")) {
				t.Error("only the tab delegate shows a \"+\"")
			}
			n.updateWindow(flatte.Window{TabGroup: "docs", File: "/tmp/a.go"})
			if objc.Send[bool](win, sel("isDocumentEdited")) {
				t.Error("saved: the edited dot stays")
			}

			other := &surface{h: h, id: "b", invalidate: func() {}}
			n.openWindow(flatte.Window{ID: "b", TabGroup: "docs", TabWith: ""}, other)
			n.openWindow(flatte.Window{ID: "c", TabGroup: "docs", TabWith: "b"}, &surface{h: h, id: "c", invalidate: func() {}})
			defer n.closeWindow("b")
			defer n.closeWindow("c")
			b, c := stateByID("b"), stateByID("c")
			if b == nil || c == nil {
				t.Fatal("windows not registered")
			}
			// (b may itself join the main window's group, as the system's
			// tab preference says.)
			if group := c.window.Send(sel("tabbedWindows")); group == 0 || !objc.Send[bool](group, sel("containsObject:"), b.window) {
				t.Error("TabWith: c is not a tab of b")
			}
			// A window of another group never joins one: TabWith "" (the
			// main window) or a window of its own group only.
			n.openWindow(flatte.Window{ID: "d", TabGroup: "notes", TabWith: "b"}, &surface{h: h, id: "d", invalidate: func() {}})
			defer n.closeWindow("d")
			if group := b.window.Send(sel("tabbedWindows")); group != 0 && objc.Send[bool](group, sel("containsObject:"), stateByID("d").window) {
				t.Error("TabWith joined a window of another tab group")
			}
			tabs.Send(sel("newWindowForTab:"), c.window)
			if len(newTabs) != 1 || newTabs[0] != "c" {
				t.Errorf("new tab requested for %v", newTabs)
			}

			n.openWindow(flatte.Window{ID: "", TabGroup: "docs", TabWith: "b"}, h.surface)
			n.closeWindow("")
			if objc.Send[bool](win, sel("isVisible")) {
				t.Error("the closed main window still shows")
			}
			if stateByID("") != main {
				t.Error("the hidden main window was released")
			}
			if !objc.Send[bool](b.window, sel("isVisible")) {
				t.Error("hiding the main window hid its tabs")
			}
		})
	})
}

// The Dock icon with no window showing asks the host, which answers
// whether the app opens a window; with windows showing AppKit acts.
func TestDelegateReopen(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	defer func(f func() bool) { delegateReopen = f }(delegateReopen)
	asked := 0
	delegateReopen = func() bool { asked++; return true }
	withPool(func() {
		delegate, err := newDelegate(func() {})
		if err != nil {
			t.Fatal(err)
		}
		defer delegate.Send(sel("release"))
		app := class("NSApplication").Send(sel("sharedApplication"))
		reopen := sel("applicationShouldHandleReopen:hasVisibleWindows:")
		if objc.Send[bool](delegate, reopen, app, true) != true || asked != 0 {
			t.Error("visible windows: the app was asked")
		}
		if objc.Send[bool](delegate, reopen, app, false) != false || asked != 1 {
			t.Error("no window: the app's answer was not taken")
		}
		delegateReopen = func() bool { asked++; return false }
		if objc.Send[bool](delegate, reopen, app, false) != true {
			t.Error("an app that does not open one: AppKit did not act")
		}
	})
}

// Once Run ends, the tab bar's "+" reaches no host: done lets go of the
// callback, as Run's other delegate callbacks are.
func TestTabDelegateDoneForgetsTheHost(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	defer func(f func(string)) { delegateNewTab = f }(delegateNewTab)
	onMain(func() {
		withPool(func() {
			delegate, err := newDelegate(func() {})
			if err != nil {
				t.Error(err)
				return
			}
			defer delegate.Send(sel("release"))
			_, done, err := newTabDelegate(func(string) {})
			if err != nil {
				t.Error(err)
				return
			}
			if delegateNewTab == nil {
				t.Error("no callback while running")
			}
			done()
			if delegateNewTab != nil {
				t.Error("the callback outlives the run")
			}
		})
	})
}

func TestOnlyTabGroupsUseTheSystemsTabs(t *testing.T) {
	if usesTabs([]flatte.Window{{}, {ID: "b", HideTitleBar: true}}) || !usesTabs([]flatte.Window{{}, {ID: "b", TabGroup: "docs"}}) {
		t.Error("the system's tab commands follow no tab group")
	}
}

// A window with no tab group is never a tab, and one that asks for it opens
// with the main window's title bar; the others keep the system's.
func TestSecondWindowTakesTheMainTitleBar(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	onMain(func() {
		withPool(func() {
			class("NSApplication").Send(sel("sharedApplication"))
			cls, err := registerViewClass()
			if err != nil {
				t.Error(err)
				return
			}
			h, _ := newTestHost(t, &testState{content: "x"})
			m := layout.Metrics{Column: 8, Line: 20}
			win, view := makeWindow(cls, m, "main", 100, 30, 20, 4, "", chrome{hideTitle: true, titleH: 40})
			defer win.Send(sel("release"))
			defer view.Send(sel("release"))
			main := &windowState{ui: h.surface, m: m, window: win, view: view, hideTitle: true, titleH: 40}
			register(main)
			defer unregister(main)
			n := nativeWindows{cls: cls, main: func() *windowState { return main }, focused: func(string) {}, closeRequested: func(string) {}}
			for _, w := range []flatte.Window{
				{ID: "same", Width: 100, Height: 30, HideTitleBar: true},
				{ID: "own", Width: 100, Height: 30},
				{ID: "tab", Width: 100, Height: 30, TabGroup: "docs"},
			} {
				n.openWindow(w, &surface{h: h, id: w.ID, invalidate: func() {}})
				st := stateByID(w.ID)
				if hidden := objc.Send[int](st.window, sel("titleVisibility")) == int(nsWindowTitleHidden); hidden != w.HideTitleBar || st.hideTitle != w.HideTitleBar {
					t.Errorf("%s: title hidden %v, its strip the app's %v", w.ID, hidden, st.hideTitle)
				}
				strip := objc.Send[CGRect](st.window, sel("frame")).Size.Height - objc.Send[CGRect](st.view, sel("frame")).Size.Height
				if (strip == 0) != w.HideTitleBar {
					t.Errorf("%s: %v points of the window are not the app's", w.ID, strip)
				}
				if w.HideTitleBar && st.titleH != 40 {
					t.Errorf("%s: a strip of %v points", w.ID, st.titleH)
				}
				mode := nsWindowTabbingModeDisallowed
				if w.TabGroup != "" {
					mode = nsWindowTabbingModeAutomatic
				}
				if got := objc.Send[int](st.window, sel("tabbingMode")); got != mode {
					t.Errorf("%s: tabbing mode %d, want %d", w.ID, got, mode)
				}
				n.closeWindow(w.ID)
			}
		})
	})
}
