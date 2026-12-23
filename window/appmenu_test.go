package window

import (
	"reflect"
	"testing"

	"github.com/lunguini/flatte"
)

func TestAppMenuItems(t *testing.T) {
	sep := flatte.MenuItem{Separator: true}
	a := flatte.MenuItem{ID: "a", Label: "A"}
	b := flatte.MenuItem{ID: "b", Label: "B"}
	set := flatte.MenuItem{ID: "s", Label: "Settings…", Role: flatte.MenuRoleSettings}
	set2 := flatte.MenuItem{ID: "s2", Label: "More", Role: flatte.MenuRoleSettings}
	for _, c := range []struct {
		name string
		in   []flatte.Menu
		ok   bool
		rest []flatte.Menu
	}{
		{"none", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}}, false, []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}}},
		{"middle", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a, sep, set, sep, b}}}, true, []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a, sep, b}}}},
		{"end", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a, sep, set}}}, true, []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}}},
		{"start", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{set, sep, a}}}, true, []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}}},
		{"alone", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{set}}, {Title: "G", Items: []flatte.MenuItem{a}}}, true, []flatte.Menu{{Title: "G", Items: []flatte.MenuItem{a}}}},
		{"first only", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{set, a}}, {Title: "G", Items: []flatte.MenuItem{set2}}}, true,
			[]flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}, {Title: "G", Items: []flatte.MenuItem{set2}}}},
		{"submenu", []flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a, sep, {Label: "More", Items: []flatte.MenuItem{set}}}}}, true,
			[]flatte.Menu{{Title: "F", Items: []flatte.MenuItem{a}}}},
	} {
		in := clone(c.in)
		got, ok, rest := appMenuItems(c.in)
		if ok != c.ok || (ok && got.ID != "s") || !reflect.DeepEqual(rest, c.rest) {
			t.Errorf("%s: %v %+v %+v", c.name, ok, got, rest)
		}
		if !reflect.DeepEqual(c.in, in) {
			t.Errorf("%s: changed the app's menus", c.name)
		}
	}
}

func clone(menus []flatte.Menu) []flatte.Menu {
	var items func([]flatte.MenuItem) []flatte.MenuItem
	items = func(in []flatte.MenuItem) []flatte.MenuItem {
		if in == nil {
			return nil
		}
		out := append([]flatte.MenuItem(nil), in...)
		for i := range out {
			out[i].Items = items(out[i].Items)
		}
		return out
	}
	out := append([]flatte.Menu(nil), menus...)
	for i := range out {
		out[i].Items = items(out[i].Items)
	}
	return out
}
