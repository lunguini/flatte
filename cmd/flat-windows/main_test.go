package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatest"
)

func driver() *flatest.Driver[State] {
	return flatest.Start(flatte.App[State]{State: NewState(), Handle: Handle, View: View, Menus: Menus, Windows: Windows}, 60)
}

func declared(d *flatest.Driver[State]) map[string]flatte.Window {
	out := map[string]flatte.Window{}
	for _, w := range Windows(d.State()) {
		out[w.ID] = w
	}
	return out
}

func typeText(d *flatest.Driver[State], text string) {
	for _, r := range text {
		d.Send(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r})
	}
}

func TestWindowsAndTabs(t *testing.T) {
	d := driver()
	if w := declared(d); len(w) != 1 || w[""].TabGroup != tabGroup {
		t.Fatalf("starts with %+v, want the main window, tabbed", w)
	}
	d.Send(flatte.WindowEvent{Window: "", Kind: flatte.WindowFocused})
	d.Send(flatte.MenuEvent{ID: cmdNewTab})
	d.Send(flatte.MenuEvent{ID: cmdNewWindow})
	d.Send(flatte.WindowEvent{Window: "note3", Kind: flatte.WindowNewTab})
	w := declared(d)
	if len(w) != 4 || w["note2"].TabWith != "" || w["note3"].TabWith != "" || w["note4"].TabWith != "note3" {
		t.Fatalf("declared %+v", w)
	}
	// Keys and Save go to the focused window only; its edited dot follows.
	d.Send(flatte.WindowEvent{Window: "note4", Kind: flatte.WindowFocused})
	typeText(d, "hi")
	if w := declared(d); !w["note4"].Edited || w[""].Edited {
		t.Fatalf("edited: %+v", w)
	}
	if f, _ := d.WindowFrame("note4"); f.Title != "Note 4" {
		t.Fatalf("title %q", f.Title)
	}
	d.Send(flatte.MenuEvent{ID: cmdSave})
	if declared(d)["note4"].Edited {
		t.Fatal("saved, still edited")
	}
}

func TestCloseAndQuitAskAboutUnsavedNotes(t *testing.T) {
	d := driver()
	d.Send(flatte.MenuEvent{ID: cmdNewWindow})
	d.Send(flatte.WindowEvent{Window: "note2", Kind: flatte.WindowFocused})
	typeText(d, "draft")

	// A saved note closes at once — the main window too, and the Dock
	// icon opens it again.
	d.Send(flatte.WindowEvent{Window: "", Kind: flatte.WindowCloseRequest})
	if _, ok := declared(d)[""]; ok {
		t.Fatal("the saved main note did not close")
	}
	d.Send(flatte.WindowEvent{Kind: flatte.WindowReopen})
	if _, ok := declared(d)[""]; !ok {
		t.Fatal("reopen did not open the main window")
	}

	// An edited one asks: Cancel keeps it, Save closes it.
	d.Send(flatte.WindowEvent{Window: "note2", Kind: flatte.WindowCloseRequest})
	if dlg, ok := d.Dialog(); !ok || dlg.Alert == nil || dlg.Alert.Title != "Save changes to Note 2?" {
		t.Fatalf("dialog %+v", dlg)
	}
	d.Answer(flatte.DialogResult{Button: 2})
	if _, ok := declared(d)["note2"]; !ok {
		t.Fatal("Cancel closed the note")
	}

	// Quitting with it edited asks too.
	d.Send(flatte.QuitRequest{})
	d.Answer(flatte.DialogResult{Button: 0})
	if d.Quit() {
		t.Fatal("Cancel quit")
	}
	d.Send(flatte.WindowEvent{Window: "note2", Kind: flatte.WindowCloseRequest})
	d.Answer(flatte.DialogResult{Button: 0})
	if _, ok := declared(d)["note2"]; ok {
		t.Fatal("Save did not close the note")
	}
	d.Send(flatte.QuitRequest{})
	if !d.Quit() {
		t.Fatal("nothing unsaved, and quitting asked")
	}
}

func TestOpenedFilesBecomeTabsOfTheFocusedWindow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todo.txt")
	if err := os.WriteFile(path, []byte("buy milk\nand eggs\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := driver()
	d.Send(flatte.WindowEvent{Window: "", Kind: flatte.WindowFocused})
	d.Send(flatte.OpenFilesEvent{Paths: []string{path}})
	d.Settle()
	w := declared(d)["note2"]
	if w.File != path || w.TabWith != "" || w.Edited {
		t.Fatalf("declared %+v", w)
	}
	if n := d.State().find("note2"); n.text.Value != "buy milk" {
		t.Fatalf("text %q", n.text.Value)
	}
}

func TestViewGolden(t *testing.T) {
	d := driver()
	d.Send(flatte.WindowEvent{Window: "", Kind: flatte.WindowFocused})
	typeText(d, "call the bank")
	d.Send(flatte.MenuEvent{ID: cmdNewTab})
	frame, _ := d.WindowFrame("note2")
	flatest.AssertGoldenFrame(t, "testdata/main.golden", d.Frame())
	flatest.AssertGoldenFrame(t, "testdata/tab.golden", frame)
}
