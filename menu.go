package flatte

import (
	"strconv"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
)

// Menu is a titled list of commands in the menu bar (Frame.Menus).
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuItem is one command of a menu. Choosing it delivers a MenuEvent with
// its ID. Keys are its shortcuts: a host delivers a key equal to one of
// them (Key, Rune, and Mod; letters in either case) as the item's
// MenuEvent instead of a KeyEvent — list several to cover hosts, such as
// ⌘S for a window and Ctrl+S for a terminal. Most terminals can send only
// a plain Ctrl+letter: not with Shift, and not Ctrl+I, M, H, or [ (they
// are Tab, Enter, Backspace, and Esc). A window's menu bar also takes an
// Option chord of a character, which would otherwise type one. A Disabled
// item is shown dimmed and cannot be chosen; its shortcuts do nothing.
// Checked shows a check mark. Separator makes the item a divider (its other
// fields are ignored); Items makes it a submenu. Role marks a standard
// command a host may move to its platform's place for it; a host with no
// such place shows the item where the app put it.
type MenuItem struct {
	ID                string
	Label             string
	Keys              []KeyEvent
	Checked, Disabled bool
	Separator         bool
	Items             []MenuItem
	Role              MenuRole
}

// MenuRole is the standard command a MenuItem is (MenuItem.Role). Choosing
// the item still delivers its MenuEvent wherever the host shows it.
type MenuRole uint8

const (
	// MenuRoleNone is an ordinary item, shown where the app puts it.
	MenuRoleNone MenuRole = iota
	// MenuRoleSettings is the app's settings command. A macOS window moves
	// it to the application menu, after About (labelled Settings… when it
	// has no Label, on ⌘, when its Keys give no ⌘ chord); a terminal shows
	// it in place. Only the first such item counts.
	MenuRoleSettings
)

// MenuEvent reports a chosen menu item: from the menu bar, a shortcut, or a
// context menu. Target is the ID of the node whose context menu it came
// from ("" otherwise), and Press is the press that opened it (zero
// otherwise): where in Target the menu was asked for.
type MenuEvent struct {
	ID     string
	Target string
	Press  MouseEvent
}

func (MenuEvent) isEvent() {}

// MenuShortcut finds the item whose Keys contain key, searching menus and
// their submenus in order; ok is false when none does. Hosts route
// shortcuts with it; it is exported for apps that list their shortcuts.
func MenuShortcut(menus []Menu, key KeyEvent) (MenuItem, bool) {
	for _, m := range menus {
		if it, ok := itemShortcut(m.Items, key); ok {
			return it, true
		}
	}
	return MenuItem{}, false
}

func itemShortcut(items []MenuItem, key KeyEvent) (MenuItem, bool) {
	for _, it := range items {
		if it.Separator {
			continue
		}
		if len(it.Items) > 0 {
			if sub, ok := itemShortcut(it.Items, key); ok {
				return sub, true
			}
			continue
		}
		for _, k := range it.Keys {
			if sameKey(k, key) {
				return it, true
			}
		}
	}
	return MenuItem{}, false
}

// sameKey compares the key, rune (letters in either case), and modifiers.
func sameKey(a, b KeyEvent) bool {
	return a.Key == b.Key && unicode.ToLower(a.Rune) == unicode.ToLower(b.Rune) && a.Mod == b.Mod
}

// menuHost is the menu presentation used by the cell drivers.
type menuHost struct {
	// levels are the open context menu and its open submenus, outermost
	// first; target is the node it was opened on, press the press that
	// opened it, as the app sees it (local to its window).
	levels []menuLevel
	target string
	press  MouseEvent
}

type menuLevel struct {
	items []MenuItem
	// x, y is the top-left cell of its box; hi the highlighted item (-1:
	// none).
	x, y, w, h, hi int
}

// contextMenuFor is the app's context menu for target opened by press,
// preferring ContextMenuAt.
func contextMenuFor[S any](app App[S], target string, press MouseEvent) []MenuItem {
	switch {
	case app.ContextMenuAt != nil:
		return app.ContextMenuAt(app.State, target, press)
	case app.ContextMenu != nil:
		return app.ContextMenu(app.State, target)
	}
	return nil
}

func routeMenus[S any](m *menuHost, app App[S], ev Event, width, height int) (Event, bool) {
	var menus []Menu
	if app.Menus != nil {
		menus = app.Menus(app.State)
	}
	var context func(string, MouseEvent) []MenuItem
	if app.ContextMenu != nil || app.ContextMenuAt != nil {
		context = func(target string, press MouseEvent) []MenuItem { return contextMenuFor(app, target, press) }
	}
	return m.route(ev, menus, context, width, height)
}

// isOpen reports whether a context menu is showing.
func (m *menuHost) isOpen() bool { return len(m.levels) > 0 }

// close closes any open context menu.
func (m *menuHost) close() { m.levels, m.target, m.press = nil, "", MouseEvent{} }

// route takes an event before the app does, for a frame of width×height
// cells (mouse events already hit-tested), with the app's menu bar and
// context menu (either may be nil).
// It returns the event to deliver — the event itself, or a MenuEvent — and
// false when nothing is to be delivered (the menu consumed it).
//
// While a context menu is open it takes the keyboard and mouse: ↑/↓ and
// pointer motion highlight, Enter, → or a click chooses or opens a
// submenu, ← and Esc close a level, and a click outside closes it. A
// resize closes it; other events pass. When none is open, a right press
// opens contextMenu(target) at the pointer (if it has items), and a key
// matching a menus shortcut becomes its MenuEvent.
func (m *menuHost) route(ev Event, menus []Menu, contextMenu func(target string, press MouseEvent) []MenuItem, width, height int) (Event, bool) {
	if m.isOpen() {
		return m.routeOpen(ev, width, height)
	}
	switch e := ev.(type) {
	case KeyEvent:
		if it, ok := MenuShortcut(menus, e); ok {
			if it.Disabled {
				return nil, false
			}
			return MenuEvent{ID: it.ID}, true
		}
	case MouseEvent:
		if e.Button == MouseRight && e.Action == MousePress && contextMenu != nil {
			if items := contextMenu(e.Target, e); len(items) > 0 {
				m.target, m.press = e.Target, e
				m.open(items, e.X, e.Y, width, height, nil)
				return nil, false
			}
		}
	}
	return ev, true
}

func (m *menuHost) routeOpen(ev Event, width, height int) (Event, bool) {
	top := &m.levels[len(m.levels)-1]
	switch e := ev.(type) {
	case KeyEvent:
		switch e.Key {
		case KeyUp:
			top.hi = nextItem(top.items, top.hi, -1)
		case KeyDown:
			top.hi = nextItem(top.items, top.hi, 1)
		case KeyEnter, KeyRight:
			if top.hi >= 0 {
				return m.choose(len(m.levels)-1, top.hi, e.Key == KeyRight, width, height)
			}
		case KeyLeft:
			if len(m.levels) > 1 {
				m.levels = m.levels[:len(m.levels)-1]
			}
		case KeyEscape, KeyCtrlC:
			m.levels = m.levels[:len(m.levels)-1]
			if len(m.levels) == 0 {
				m.close()
			}
		}
		return nil, false
	case MouseEvent:
		li, row := m.at(e.X, e.Y)
		switch {
		case li < 0:
			if e.Action == MousePress {
				m.close()
			}
		case e.Action == MouseMotion:
			if row >= 0 && selectable(m.levels[li].items[row]) {
				m.levels = m.levels[:li+1]
				m.levels[li].hi = row
			}
		case e.Action == MousePress && (e.Button == MouseLeft || e.Button == MouseRight):
			if row >= 0 {
				return m.choose(li, row, false, width, height)
			}
		}
		return nil, false
	case ResizeEvent:
		m.close()
	}
	return ev, true
}

// choose acts on item row of level li: a submenu opens beside it; an
// enabled command closes the menu and becomes a MenuEvent. onlyOpen (→)
// does nothing on a command.
func (m *menuHost) choose(li, row int, onlyOpen bool, width, height int) (Event, bool) {
	l := m.levels[li]
	it := l.items[row]
	if !selectable(it) {
		return nil, false
	}
	m.levels = m.levels[:li+1]
	m.levels[li].hi = row
	if len(it.Items) > 0 {
		m.open(it.Items, l.x+l.w-1, l.y+1+row, width, height, &l)
		return nil, false
	}
	if onlyOpen {
		return nil, false
	}
	ev := MenuEvent{ID: it.ID, Target: m.target, Press: m.press}
	m.close()
	return ev, true
}

// open shows items with its top-left at (x, y), kept inside width×height:
// a context menu shifts left and up to fit; a submenu (beside parent)
// flips to the parent's left side when it does not fit on its right.
func (m *menuHost) open(items []MenuItem, x, y, width, height int, parent *menuLevel) {
	w, h := menuSize(items)
	if x+w > width {
		if parent != nil {
			x = parent.x - w + 1
		} else {
			x = width - w
		}
	}
	if y+h > height {
		y = height - h
	}
	m.levels = append(m.levels, menuLevel{items: items, x: max(x, 0), y: max(y, 0), w: w, h: h, hi: nextItem(items, -1, 1)})
}

// at is the level (topmost first) and item row under (x, y); level -1 is
// outside every level, row -1 its border.
func (m *menuHost) at(x, y int) (level, row int) {
	for i := len(m.levels) - 1; i >= 0; i-- {
		l := m.levels[i]
		if x >= l.x && x < l.x+l.w && y >= l.y && y < l.y+l.h {
			r := y - l.y - 1
			if r < 0 || r >= len(l.items) || x == l.x || x == l.x+l.w-1 {
				r = -1
			}
			return i, r
		}
	}
	return -1, -1
}

func selectable(it MenuItem) bool { return !it.Separator && !it.Disabled }

// nextItem is the next selectable item from i in direction dir, wrapping;
// i itself (or -1) when there is none.
func nextItem(items []MenuItem, i, dir int) int {
	n := len(items)
	for step := 1; step <= n; step++ {
		j := ((i+dir*step)%n + n) % n
		if selectable(items[j]) {
			return j
		}
	}
	return i
}

// Menu cells: a check column, the label, two spaces, the shortcut, and a
// submenu mark, inside a one-cell pad and the border.
func menuColumns(items []MenuItem) (check, label, keys, sub int) {
	for _, it := range items {
		if it.Separator {
			continue
		}
		if it.Checked {
			check = 2
		}
		label = max(label, ansi.StringWidth(it.Label))
		keys = max(keys, ansi.StringWidth(keyLabel(it.Keys)))
		if len(it.Items) > 0 {
			sub = 2
		}
	}
	if keys > 0 {
		keys += 2
	}
	return
}

func menuSize(items []MenuItem) (w, h int) {
	check, label, keys, sub := menuColumns(items)
	return check + label + keys + sub + 4, len(items) + 2
}

var (
	menuBorder   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("244"))
	menuDisabled = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	menuHi       = lipgloss.NewStyle().Reverse(true)
)

func (l menuLevel) render() string {
	check, label, keys, sub := menuColumns(l.items)
	inner := l.w - 2
	rows := make([]string, len(l.items))
	for i, it := range l.items {
		if it.Separator {
			rows[i] = menuDisabled.Render(strings.Repeat("─", inner))
			continue
		}
		mark := ""
		if check > 0 {
			mark = "  "
			if it.Checked {
				mark = "✓ "
			}
		}
		k := keyLabel(it.Keys)
		row := " " + mark + it.Label + strings.Repeat(" ", label-ansi.StringWidth(it.Label))
		if keys > 0 {
			row += strings.Repeat(" ", keys-ansi.StringWidth(k)) + k
		}
		if sub > 0 {
			if len(it.Items) > 0 {
				row += " ›"
			} else {
				row += "  "
			}
		}
		row += " "
		switch {
		case i == l.hi:
			rows[i] = menuHi.Render(row)
		case it.Disabled:
			rows[i] = menuDisabled.Render(row)
		default:
			rows[i] = row
		}
	}
	return menuBorder.Render(strings.Join(rows, "\n"))
}

// paint draws the open context menu over frame.Content, hiding the cursor
// while it shows.
func (m *menuHost) paint(frame Frame) Frame {
	if m.isOpen() {
		frame.Cursor = nil
	}
	for _, l := range m.levels {
		frame.Content = layout.OverlayAt(frame.Content, l.render(), l.x, l.y)
	}
	return frame
}

// keyLabel is how a terminal spells an item's shortcut: the first of keys
// a terminal can send (not a ⌘ chord), else the first.
func keyLabel(keys []KeyEvent) string {
	if len(keys) == 0 {
		return ""
	}
	k := keys[0]
	for _, c := range keys {
		if !c.Mod.Contains(ModSuper) {
			k = c
			break
		}
	}
	var b strings.Builder
	for _, m := range []struct {
		mod  Mod
		name string
	}{{ModCtrl, "Ctrl+"}, {ModAlt, "Alt+"}, {ModShift, "Shift+"}, {ModSuper, "Cmd+"}} {
		if k.Mod.Contains(m.mod) {
			b.WriteString(m.name)
		}
	}
	b.WriteString(keyName(k))
	return b.String()
}

var keyNames = map[Key]string{
	KeyUp: "↑", KeyDown: "↓", KeyLeft: "←", KeyRight: "→", KeyEnter: "Enter",
	KeyCtrlC: "Ctrl+C", KeyBackspace: "Backspace", KeyTab: "Tab", KeyEscape: "Esc",
	KeyDelete: "Del", KeyHome: "Home", KeyEnd: "End", KeyPageUp: "PgUp", KeyPageDown: "PgDn",
}

func keyName(k KeyEvent) string {
	switch {
	case k.Key == KeyCharacter:
		if k.Rune == ' ' {
			return "Space"
		}
		return string(unicode.ToUpper(k.Rune))
	case k.Key >= KeyF1 && k.Key <= KeyF12:
		return "F" + strconv.Itoa(int(k.Key-KeyF1)+1)
	}
	return keyNames[k.Key]
}
