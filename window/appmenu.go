package window

import "github.com/lunguini/flatte"

// appMenuItems takes the items a host shows in its application menu out of
// menus: the first MenuRoleSettings item (ok false when there is none).
// rest is menus without it, with the separators its removal leaves at an
// edge or doubled dropped, and without a menu it leaves empty. menus is not
// changed.
func appMenuItems(menus []flatte.Menu) (settings flatte.MenuItem, ok bool, rest []flatte.Menu) {
	var take func(items []flatte.MenuItem) ([]flatte.MenuItem, bool)
	take = func(items []flatte.MenuItem) ([]flatte.MenuItem, bool) {
		for i, it := range items {
			if it.Separator {
				continue
			}
			if it.Role == flatte.MenuRoleSettings && len(it.Items) == 0 {
				settings = it
				out := append(append([]flatte.MenuItem(nil), items[:i]...), items[i+1:]...)
				return tidySeparators(out), true
			}
			if len(it.Items) > 0 {
				if sub, found := take(it.Items); found {
					out := append([]flatte.MenuItem(nil), items...)
					out[i].Items = sub
					if len(sub) == 0 {
						out = tidySeparators(append(out[:i], out[i+1:]...))
					}
					return out, true
				}
			}
		}
		return items, false
	}
	for i, m := range menus {
		items, found := take(m.Items)
		if !found {
			continue
		}
		rest = append([]flatte.Menu(nil), menus...)
		if len(items) == 0 {
			return settings, true, append(rest[:i], rest[i+1:]...)
		}
		rest[i].Items = items
		return settings, true, rest
	}
	return flatte.MenuItem{}, false, menus
}

// tidySeparators drops separators at either end of items and all but the
// first of a run.
func tidySeparators(items []flatte.MenuItem) []flatte.MenuItem {
	out := items[:0]
	for _, it := range items {
		if it.Separator && (len(out) == 0 || out[len(out)-1].Separator) {
			continue
		}
		out = append(out, it)
	}
	if len(out) > 0 && out[len(out)-1].Separator {
		out = out[:len(out)-1]
	}
	return out
}
