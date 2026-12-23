// Command flat-windows is a pad of one-line notes, a window per note: several
// windows in one process, tabbed together on macOS. Every window, the
// main one included, is declared from state (App.Windows) and drawn by
// one View; the app decides what a close, a new tab, a file from Finder
// and a quit do — and refuses them while a note has unsaved changes.
//
//	go run ./flat-windows -gui
//
// ⌘N opens a window, ⌘T (or the tab bar's +) a tab of the focused one,
// ⌘S saves the note (in memory: the sample writes nothing), ⌘W closes it.
// Files dropped on the Dock icon open as tabs, showing their first line. In a terminal the main note
// is the screen and the others are drawn over it.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/window"
)

// tabGroup tabs every note window together.
const tabGroup = "notes"

const (
	cmdNewWindow = "new-window"
	cmdNewTab    = "new-tab"
	cmdSave      = "save"
)

// note is one window's document. The first note has ID "": the main
// window, which the app declares, and so may close, like the rest.
type note struct {
	id    string
	name  string
	file  string // the file it shows, if opened from one
	text  flatui.TextField
	saved string
	// with is the window it opened as a tab of ("" its own window).
	with string
}

func (n *note) edited() bool { return n.text.Value != n.saved }

// State is every open note and which window has the keyboard.
type State struct {
	notes []*note
	focus string
	count int // notes made, for names and IDs
}

// NewState is one empty note in the main window.
func NewState() *State {
	s := &State{}
	s.add("", "")
	return s
}

// add opens a note: the main window when none shows (it is free), else a
// new window — a tab of with, when set.
func (s *State) add(with, file string) *note {
	s.count++
	n := &note{id: "note" + strconv.Itoa(s.count), name: "Note " + strconv.Itoa(s.count), file: file, with: with}
	if s.find("") == nil {
		n.id, n.with = "", ""
	}
	if file != "" {
		n.name = file
	}
	s.notes = append(s.notes, n)
	return n
}

func (s *State) find(id string) *note {
	for _, n := range s.notes {
		if n.id == id {
			return n
		}
	}
	return nil
}

func (s *State) close(id string) {
	s.notes = slices.DeleteFunc(s.notes, func(n *note) bool { return n.id == id })
}

// Windows declares a window per note, all in one tab group, each showing
// its file and whether it is edited.
func Windows(s *State) []flatte.Window {
	out := make([]flatte.Window, 0, len(s.notes))
	for _, n := range s.notes {
		out = append(out, flatte.Window{ID: n.id, Width: 52, Height: 14, MinWidth: 32, MinHeight: 8,
			TabGroup: tabGroup, TabWith: n.with, File: n.file, Edited: n.edited()})
	}
	return out
}

// Menus are the window and tab commands; menu items act on the focused
// note.
func Menus(*State) []flatte.Menu {
	return []flatte.Menu{{Title: "File", Items: []flatte.MenuItem{
		{ID: cmdNewWindow, Label: "New Window", Keys: []flatte.KeyEvent{super('n'), ctrl('n')}},
		{ID: cmdNewTab, Label: "New Tab", Keys: []flatte.KeyEvent{super('t'), ctrl('t')}},
		{Separator: true},
		{ID: cmdSave, Label: "Save", Keys: []flatte.KeyEvent{super('s'), ctrl('s')}},
	}}}
}

func super(r rune) flatte.KeyEvent {
	return flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r, Mod: flatte.ModSuper}
}

func ctrl(r rune) flatte.KeyEvent {
	return flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r, Mod: flatte.ModCtrl}
}

// Handle routes window events to their note, and keys and menu commands
// to the focused one.
func Handle(s *State, ev flatte.Event, fx flatte.Effects[State]) {
	switch ev := ev.(type) {
	case flatte.WindowEvent:
		switch ev.Kind {
		case flatte.WindowFocused:
			s.focus = ev.Window
		case flatte.WindowNewTab:
			s.add(ev.Window, "")
		case flatte.WindowCloseRequest:
			askClose(s, ev.Window, fx)
		case flatte.WindowReopen:
			s.add("", "")
		}
	case flatte.OpenFilesEvent:
		for _, path := range ev.Paths {
			open(s, path, fx)
		}
	case flatte.QuitRequest:
		askQuit(s, fx)
	case flatte.MenuEvent:
		command(s, ev.ID)
	case flatte.KeyEvent:
		if n := s.find(s.focus); n != nil {
			n.text.Edit(ev)
		}
	case flatte.PasteEvent:
		if n := s.find(s.focus); n != nil {
			n.text.InsertText(ev.Text)
		}
	}
}

func command(s *State, id string) {
	switch id {
	case cmdNewWindow:
		s.add("", "")
	case cmdNewTab:
		if s.find(s.focus) != nil {
			s.add(s.focus, "")
		} else {
			s.add("", "")
		}
	case cmdSave:
		if n := s.find(s.focus); n != nil {
			n.saved = n.text.Value
		}
	}
}

// open shows path's first line in a new tab of the focused window, read
// off the loop.
func open(s *State, path string, fx flatte.Effects[State]) {
	with := s.focus
	if s.find(with) == nil {
		with = ""
	}
	id := s.add(with, path).id
	flatte.Go(fx, "read "+path, func(context.Context) (string, error) {
		b, err := os.ReadFile(path)
		return string(b), err
	}, func(s *State, text string, err error) {
		n := s.find(id)
		if n == nil || n.file != path {
			return
		}
		if err != nil {
			text = err.Error()
		}
		text, _, _ = strings.Cut(text, "\n")
		n.text = flatui.TextField{Value: text}
		n.text.MoveEnd()
		n.saved = text
	})
}

// askClose closes a saved note; an edited one asks first.
func askClose(s *State, id string, fx flatte.Effects[State]) {
	n := s.find(id)
	if n == nil {
		return
	}
	if !n.edited() {
		s.close(id)
		return
	}
	flatte.Alert(fx, "close "+n.name, flatte.AlertDialog{
		Title:   fmt.Sprintf("Save changes to %s?", n.name),
		Message: "Your changes are lost if you don't save them.",
		Buttons: []string{"Save", "Don't Save", "Cancel"},
	}, func(s *State, button int, _ error) {
		n := s.find(id)
		switch {
		case n == nil:
		case button == 0:
			n.saved = n.text.Value
			s.close(id)
		case button == 1:
			s.close(id)
		}
	})
}

// askQuit quits when nothing is edited; otherwise it asks first.
func askQuit(s *State, fx flatte.Effects[State]) {
	edited := 0
	for _, n := range s.notes {
		if n.edited() {
			edited++
		}
	}
	if edited == 0 {
		fx.Quit()
		return
	}
	flatte.Alert(fx, "quit", flatte.AlertDialog{
		Title:   fmt.Sprintf("%d notes have unsaved changes.", edited),
		Message: "Quit anyway and lose them?",
		Buttons: []string{"Cancel", "Discard and Quit"},
	}, func(_ *State, button int, _ error) {
		if button == 1 {
			fx.Quit()
		}
	})
}

// View draws the note of the window asked for.
func View(s *State, ctx flatte.RenderContext) flatte.Frame {
	n := s.find(ctx.Window)
	if n == nil {
		return flatte.Frame{Root: kit.EmptyState{Title: "No note"}.Layout()}
	}
	meta := "saved"
	if n.edited() {
		meta = "edited"
	}
	field := n.text.Layout("text:"+n.id, ctx.Window == s.focus)
	field.W = layout.Grow(1)
	return flatte.Frame{Title: n.name, Root: layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), PadLeft: 1, PadRight: 1}, Children: []layout.Node{
		kit.PaneHeader{Title: n.name, Meta: meta, Active: ctx.Window == s.focus}.Layout(),
		field,
		&layout.Spacer{NodeBase: layout.NodeBase{H: layout.Grow(1)}},
		layout.Label{Text: "⌘N window · ⌘T tab · ⌘S save · ⌘W close", Style: layout.TextStyle{Role: layout.TextMeta}, Truncate: true},
	}}}
}

func main() {
	gui := false
	if window.Supported() {
		flag.BoolVar(&gui, "gui", false, "run in native windows instead of the terminal")
	}
	flag.Parse()
	app := flatte.App[State]{State: NewState(), Handle: Handle, View: View, Menus: Menus, Windows: Windows}
	options := []flatte.Option{flatte.WithQuitRequests()}
	if gui {
		options = append(options, window.Options{Title: "Flat Windows", Width: 52, Height: 14})
	}
	if err := flatte.Run(context.Background(), app, options...); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
