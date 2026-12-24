package window

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/lunguini/flatte"
)

func TestKeyEquivalent(t *testing.T) {
	for _, c := range []struct {
		keys []flatte.KeyEvent
		key  string
		mask uint
	}{
		{nil, "", 0},
		{[]flatte.KeyEvent{key('s', flatte.ModCtrl)}, "", 0}, // not ⌘: routed by the host
		{[]flatte.KeyEvent{key('s', flatte.ModCtrl), key('s', flatte.ModSuper)}, "s", macCommand},
		{[]flatte.KeyEvent{key('z', flatte.ModSuper|flatte.ModShift)}, "z", macCommand | macShift},
		{[]flatte.KeyEvent{{Key: flatte.KeyF3, Mod: flatte.ModSuper | flatte.ModAlt}}, string(rune(0xF706)), macCommand | macOption},
		{[]flatte.KeyEvent{{Key: flatte.KeyUp, Mod: flatte.ModSuper | flatte.ModCtrl}}, string(rune(0xF700)), macCommand | macControl},
		{[]flatte.KeyEvent{{Key: flatte.KeyUnknown, Mod: flatte.ModSuper}}, "", 0},
		// ⌥ and a character: else it types one.
		{[]flatte.KeyEvent{key('z', flatte.ModAlt)}, "z", macOption},
		{[]flatte.KeyEvent{key('z', flatte.ModAlt|flatte.ModShift)}, "z", macOption | macShift},
		{[]flatte.KeyEvent{key('z', flatte.ModAlt|flatte.ModCtrl)}, "", 0},                      // a Control chord reaches the view
		{[]flatte.KeyEvent{{Key: flatte.KeyLeft, Mod: flatte.ModAlt}}, "", 0},                   // as do keys that type nothing
		{[]flatte.KeyEvent{key('z', flatte.ModAlt), key('s', flatte.ModSuper)}, "z", macOption}, // the first that is one
	} {
		k, m := keyEquivalent(c.keys)
		if k != c.key || m != c.mask {
			t.Errorf("%+v: %q %x, want %q %x", c.keys, k, m, c.key, c.mask)
		}
	}
}

func TestBuildMenu(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	var ids []string
	var chosen []string
	barChosen = func(id string) { chosen = append(chosen, id) }
	// Item actions go through the shared application.
	withPool(func() { class("NSApplication").Send(sel("sharedApplication")) })
	defer func() { barChosen = nil }()
	withPool(func() {
		m := buildMenu("File", []flatte.MenuItem{
			{ID: "save", Label: "Save", Keys: []flatte.KeyEvent{key('s', flatte.ModSuper)}},
			{Separator: true},
			{ID: "print", Label: "Print", Disabled: true},
			{ID: "wrap", Label: "Wrap", Checked: true},
			{Label: "Export", Items: []flatte.MenuItem{{ID: "pdf", Label: "PDF"}}},
		}, sel("chooseBar:"), &ids)
		defer m.Send(sel("release"))
		barIDs = ids
		item := func(i int) objc.ID { return m.Send(sel("itemAtIndex:"), i) }
		if n := objc.Send[int](m, sel("numberOfItems")); n != 5 {
			t.Fatalf("%d items", n)
		}
		if got := plainString(item(0).Send(sel("title"))); got != "Save" {
			t.Errorf("title %q", got)
		}
		if got := plainString(item(0).Send(sel("keyEquivalent"))); got != "s" {
			t.Errorf("key equivalent %q", got)
		}
		if !objc.Send[bool](item(1), sel("isSeparatorItem")) {
			t.Error("no separator")
		}
		if objc.Send[bool](item(2), sel("isEnabled")) || !objc.Send[bool](item(0), sel("isEnabled")) {
			t.Error("enabled states wrong")
		}
		if objc.Send[int](item(3), sel("state")) != 1 {
			t.Error("not checked")
		}
		sub := item(4).Send(sel("submenu"))
		if sub == 0 || objc.Send[int](sub, sel("numberOfItems")) != 1 {
			t.Fatal("no submenu")
		}
		if len(ids) != 5 || ids[0] != "save" || ids[4] != "pdf" {
			t.Errorf("ids %q", ids)
		}
		// Choosing items reaches the host by ID, through the submenu too.
		m.Send(sel("performActionForItemAtIndex:"), 0)
		sub.Send(sel("performActionForItemAtIndex:"), 0)
	})
	if len(chosen) != 2 || chosen[0] != "save" || chosen[1] != "pdf" {
		t.Errorf("chosen %q", chosen)
	}
}

func TestMainMenuFrame(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	withPool(func() {
		bar := mainMenu("Demo", []flatte.Menu{{Title: "File", Items: []flatte.MenuItem{{ID: "a", Label: "A"}}}, {Title: "View"}})
		defer bar.Send(sel("release"))
		if n := objc.Send[int](bar, sel("numberOfItems")); n != 4 {
			t.Fatalf("%d menus, want app, File, View, Window", n)
		}
		title := func(i int) string {
			return plainString(bar.Send(sel("itemAtIndex:"), i).Send(sel("submenu")).Send(sel("title")))
		}
		if title(1) != "File" || title(2) != "View" || title(3) != "Window" {
			t.Errorf("menus %q %q %q", title(1), title(2), title(3))
		}
		app := bar.Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
		var titles []string
		for i := range objc.Send[int](app, sel("numberOfItems")) {
			it := app.Send(sel("itemAtIndex:"), i)
			if objc.Send[bool](it, sel("isSeparatorItem")) {
				titles = append(titles, "-")
				continue
			}
			titles = append(titles, plainString(it.Send(sel("title"))))
		}
		want := []string{"About Demo", "-", "Services", "-", "Hide Demo", "Hide Others", "Show All", "-", "Quit Demo"}
		if !slices.Equal(titles, want) {
			t.Errorf("app menu %q, want %q (no Settings… when the app has none)", titles, want)
		}
		quit := app.Send(sel("itemAtIndex:"), 8)
		if plainString(quit.Send(sel("keyEquivalent"))) != "q" || objc.Send[objc.SEL](quit, sel("action")) != sel("terminate:") {
			t.Error("Quit is not ⌘Q terminate:")
		}
		others := app.Send(sel("itemAtIndex:"), 5)
		if objc.Send[uint](others, sel("keyEquivalentModifierMask")) != macCommand|macOption || objc.Send[objc.SEL](others, sel("action")) != sel("hideOtherApplications:") {
			t.Error("Hide Others is not ⌥⌘H")
		}
		if app.Send(sel("itemAtIndex:"), 2).Send(sel("submenu")) != class("NSApplication").Send(sel("sharedApplication")).Send(sel("servicesMenu")) {
			t.Error("Services is not the system services menu")
		}
	})
}

func TestMainMenuSettings(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	var chosen []string
	barChosen = func(id string) { chosen = append(chosen, id) }
	defer func() { barChosen = nil }()
	withPool(func() {
		class("NSApplication").Send(sel("sharedApplication"))
		bar := mainMenu("Demo", []flatte.Menu{{Title: "File", Items: []flatte.MenuItem{
			{ID: "open", Label: "Open"},
			{Separator: true},
			{ID: "prefs", Label: "Settings…", Role: flatte.MenuRoleSettings, Keys: []flatte.KeyEvent{key(',', flatte.ModCtrl)}},
		}}})
		defer bar.Send(sel("release"))
		file := bar.Send(sel("itemAtIndex:"), 1).Send(sel("submenu"))
		if n := objc.Send[int](file, sel("numberOfItems")); n != 1 {
			t.Errorf("File has %d items, want Open alone (Settings moved, its separator dropped)", n)
		}
		app := bar.Send(sel("itemAtIndex:"), 0).Send(sel("submenu"))
		settings := app.Send(sel("itemAtIndex:"), 2)
		if plainString(settings.Send(sel("title"))) != "Settings…" || plainString(settings.Send(sel("keyEquivalent"))) != "," ||
			objc.Send[uint](settings, sel("keyEquivalentModifierMask")) != macCommand {
			t.Errorf("settings item %q %q", plainString(settings.Send(sel("title"))), plainString(settings.Send(sel("keyEquivalent"))))
		}
		if !objc.Send[bool](app.Send(sel("itemAtIndex:"), 3), sel("isSeparatorItem")) {
			t.Error("no separator after Settings…")
		}
		app.Send(sel("performActionForItemAtIndex:"), 2)
	})
	if !slices.Equal(chosen, []string{"prefs"}) {
		t.Errorf("chosen %q, want the app's MenuEvent ID", chosen)
	}
}

// An app's own Window menu joins the system's, under its commands.
func TestAppWindowMenuJoinsTheSystems(t *testing.T) {
	if err := loadFrameworks(); err != nil {
		t.Fatal(err)
	}
	withPool(func() {
		bar := mainMenu("Demo", []flatte.Menu{{Title: "Window", Items: []flatte.MenuItem{{ID: "next", Label: "Next Tab"}, {ID: "merge", Label: "Merge", Disabled: true}}}, {Title: "File", Items: []flatte.MenuItem{{ID: "a", Label: "A"}}}})
		defer bar.Send(sel("release"))
		if n := objc.Send[int](bar, sel("numberOfItems")); n != 3 {
			t.Fatalf("%d menus, want app, File, Window", n)
		}
		win := bar.Send(sel("itemAtIndex:"), 2).Send(sel("submenu"))
		var titles []string
		for i := range objc.Send[int](win, sel("numberOfItems")) {
			it := win.Send(sel("itemAtIndex:"), i)
			switch title := plainString(it.Send(sel("title"))); {
			case objc.Send[bool](it, sel("isSeparatorItem")):
				titles = append(titles, "-")
			case title == "Next Tab" && barIDs[objc.Send[int](it, sel("tag"))] != "next":
				t.Error("Next Tab chooses another item")
			case title == "Merge" && objc.Send[bool](it, sel("isEnabled")):
				t.Error("a disabled item is enabled")
			default:
				titles = append(titles, title)
			}
		}
		if want := []string{"Minimize", "Zoom", "-", "Enter Full Screen", "-", "Close", "-", "Next Tab", "Merge"}; !slices.Equal(titles, want) {
			t.Errorf("Window menu %q, want %q", titles, want)
		}
	})
}
