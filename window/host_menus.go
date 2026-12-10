package window

import (
	"reflect"
	"slices"

	"github.com/lunguini/flatte"
)

// syncMenus shows the app's menu bar when it changed.
func (h *host) syncMenus() {
	if h.menus == nil {
		return
	}
	state := h.session.State()
	h.state.Menus = state.Menus
	var bar []flatte.Menu
	if h.state.Menus != nil {
		bar = h.state.Menus
	}
	if !reflect.DeepEqual(bar, h.bar) {
		h.bar = bar
		h.menus.setBar(bar)
	}
}

// copyKey is ⌘C.
var copyKey = flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'c', Mod: flatte.ModSuper}

// copySelection copies the selected label text, reporting whether there
// was any.
func (s *surface) copySelection() bool {
	if s.h.clip == nil {
		return false
	}
	text := s.selectedText()
	if text != "" {
		s.h.clip.set(text)
	}
	return text != ""
}

// menuChosen delivers the menu bar's choice of the item with id — except
// that the app's Copy (an item with the ⌘C shortcut) copies selected label
// text in the focused window when there is some, as Copy acts on the
// selection in native apps.
func (h *host) menuChosen(id string) {
	if it, ok := findMenuItem(h.bar, id); ok && slices.Contains(it.Keys, copyKey) && h.focusedSurface().copySelection() {
		return
	}
	h.handle(flatte.MenuEvent{ID: id})
}

// findMenuItem is the command with id in menus.
func findMenuItem(menus []flatte.Menu, id string) (flatte.MenuItem, bool) {
	var find func(items []flatte.MenuItem) (flatte.MenuItem, bool)
	find = func(items []flatte.MenuItem) (flatte.MenuItem, bool) {
		for _, it := range items {
			if len(it.Items) > 0 {
				if sub, ok := find(it.Items); ok {
					return sub, true
				}
			} else if !it.Separator && it.ID == id {
				return it, true
			}
		}
		return flatte.MenuItem{}, false
	}
	for _, m := range menus {
		if it, ok := find(m.Items); ok {
			return it, true
		}
	}
	return flatte.MenuItem{}, false
}
