package window

import (
	"slices"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/internal/sessionaccess"
)

// docWin is one window of a document app: the main window ("") is one of
// them once declared.
type docWin struct {
	id, with, file string
	edited         bool
}

type docState struct {
	wins   []docWin
	focus  string
	next   int
	events []flatte.Event
}

func (s *docState) find(id string) int {
	return slices.IndexFunc(s.wins, func(w docWin) bool { return w.id == id })
}

func (s *docState) add(with, file string) {
	s.next++
	s.wins = append(s.wins, docWin{id: "doc" + string(rune('0'+s.next)), with: with, file: file})
}

// docApp is the document app the tests drive: every window in one tab
// group; "+" and opened files add a tab to the focused window; a close or
// quit with unsaved work is refused (the app would ask).
func docApp(s *docState) flatte.App[docState] {
	return flatte.App[docState]{
		State: s,
		Handle: func(s *docState, ev flatte.Event, fx flatte.Effects[docState]) {
			s.events = append(s.events, ev)
			switch ev := ev.(type) {
			case flatte.WindowEvent:
				switch ev.Kind {
				case flatte.WindowFocused:
					s.focus = ev.Window
				case flatte.WindowNewTab:
					s.add(ev.Window, "")
				case flatte.WindowCloseRequest:
					if i := s.find(ev.Window); i >= 0 && !s.wins[i].edited {
						s.wins = slices.Delete(s.wins, i, i+1)
					}
				case flatte.WindowReopen:
					s.wins = append(s.wins, docWin{})
				}
			case flatte.OpenFilesEvent:
				for _, p := range ev.Paths {
					s.add(s.focus, p)
				}
			case flatte.KeyEvent:
				if i := s.find(s.focus); i >= 0 {
					s.wins[i].edited = ev.Rune == 'e'
				}
			case flatte.QuitRequest:
				if !slices.ContainsFunc(s.wins, func(w docWin) bool { return w.edited }) {
					fx.Quit()
				}
			}
		},
		View: func(s *docState, ctx flatte.RenderContext) flatte.Frame {
			return flatte.Frame{Title: "doc " + ctx.Window, Root: layout.Label{Text: ctx.Window}}
		},
		Windows: func(s *docState) []flatte.Window {
			var out []flatte.Window
			for _, w := range s.wins {
				out = append(out, flatte.Window{ID: w.id, TabGroup: "docs", TabWith: w.with, File: w.file, Edited: w.edited})
			}
			return out
		},
	}
}

func docHost(t *testing.T, s *docState) (*host, *fakeBackend, *fakeWindows) {
	t.Helper()
	h, b := newTestHostWithApp(t, docApp(s))
	sessionaccess.SetQuitRequests(h.session, true)
	f := &fakeWindows{surface: map[string]ui{}, redraws: map[string]int{}}
	h.windows, h.text, h.clip = f, &fakeText{}, &fakeClip{}
	h.start(400, 200)
	return h, b, f
}

func TestHostHandsTheMainWindowToTheApp(t *testing.T) {
	s := &docState{wins: []docWin{{}}}
	h, b, f := docHost(t, s)
	if len(f.opened) != 1 || f.opened[0] != (flatte.Window{TabGroup: "docs"}) || !h.manageMain {
		t.Fatalf("main window not configured as declared: %+v", f.opened)
	}
	if f.surface[""] != h.surface {
		t.Fatal("the main window was given a new surface")
	}
	// Its close button asks the app; unedited, the app closes it: hidden,
	// and Run goes on.
	if !h.closeMain() {
		t.Fatal("the main window closed without asking the app")
	}
	if !slices.Contains(s.events, flatte.Event(flatte.WindowEvent{Kind: flatte.WindowCloseRequest})) {
		t.Fatalf("events %+v", s.events)
	}
	if !slices.Equal(f.closed, []string{""}) || !h.mainHidden() || b.stops != 0 {
		t.Fatalf("closed %v hidden %v stops %d", f.closed, h.mainHidden(), b.stops)
	}
	inv := b.invalidates
	h.handle(flatte.KeyEvent{Rune: 'x'})
	if b.invalidates != inv {
		t.Error("a hidden main window was redrawn")
	}
	if h.closeMain(); len(f.closed) != 1 {
		t.Error("a hidden main window closed twice")
	}
	// The Dock icon with nothing showing: the app reopens it.
	if !h.reopen() {
		t.Fatal("reopen left to AppKit for an app that manages its main window")
	}
	if len(f.opened) != 2 || f.opened[1].ID != "" || h.mainHidden() {
		t.Fatalf("reopen opened %+v", f.opened)
	}
}

func TestHostMainWindowCloseWithoutDeclaringIt(t *testing.T) {
	s := &testState{content: "x"}
	h, b := newTestHost(t, s)
	h.start(100, 50)
	if h.closeMain() || b.stops != 0 {
		t.Fatal("an app that does not declare its main window was asked to close it")
	}
	if h.reopen() {
		t.Error("reopen claimed for an app that does not declare its main window")
	}
	sessionaccess.SetQuitRequests(h.session, true)
	if !h.closeMain() || !slices.ContainsFunc(s.events, func(ev flatte.Event) bool { _, ok := ev.(flatte.QuitRequest); return ok }) {
		t.Fatal("WithQuitRequests: the main window's close button did not ask to quit")
	}
}

func TestHostTabsAndDocuments(t *testing.T) {
	s := &docState{wins: []docWin{{}}}
	h, _, f := docHost(t, s)
	h.focused("")
	// "+" in the main window's tab bar: the app opens a tab with it.
	h.newTab("")
	if len(f.opened) != 2 || f.opened[1] != (flatte.Window{ID: "doc1", TabGroup: "docs"}) {
		t.Fatalf("opened %+v", f.opened)
	}
	h.newTab("nope") // not open: ignored
	if len(f.opened) != 2 {
		t.Fatal("a new tab for an unknown window was delivered")
	}
	// Opened files go where the app routes them: a tab of the focused
	// window, showing the file.
	h.focused("doc1")
	h.openFiles([]string{"/tmp/a.go"})
	if len(f.opened) != 3 || f.opened[2] != (flatte.Window{ID: "doc2", TabGroup: "docs", TabWith: "doc1", File: "/tmp/a.go"}) {
		t.Fatalf("opened %+v", f.opened)
	}
	// Keys go to the focused window; its edited dot follows the state,
	// updated once per change.
	h.focused("doc2")
	h.handle(flatte.KeyEvent{Rune: 'e'})
	h.handle(flatte.KeyEvent{Rune: 'e'})
	if len(f.updated) != 1 || f.updated[0].ID != "doc2" || !f.updated[0].Edited {
		t.Fatalf("updated %+v", f.updated)
	}
	if len(f.opened) != 3 {
		t.Fatal("an update reopened a window")
	}
}

func TestHostCloseAndQuitVetoes(t *testing.T) {
	s := &docState{wins: []docWin{{}, {id: "doc1"}}}
	h, b, f := docHost(t, s)
	h.focused("doc1")
	h.handle(flatte.KeyEvent{Rune: 'e'})
	// Unsaved: the close is refused and the window stays.
	h.closeRequested("doc1")
	if len(f.closed) != 0 || len(h.open) != 1 {
		t.Fatalf("closed %v", f.closed)
	}
	// So is quitting.
	h.quitRequested()
	if b.stops != 0 {
		t.Fatal("quit with unsaved work")
	}
	h.handle(flatte.KeyEvent{Rune: 's'}) // saved
	h.closeRequested("doc1")
	if !slices.Equal(f.closed, []string{"doc1"}) {
		t.Fatalf("closed %v", f.closed)
	}
	h.quitRequested()
	if b.stops != 1 {
		t.Fatal("quit refused with nothing unsaved")
	}
}
