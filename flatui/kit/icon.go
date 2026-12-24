package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Icon is a component's icon: the shape in a GUI, the density's icon
// size wide (layout.IconSize: 16pt regular, as a row's and a tab's), and
// its glyph in a terminal. An app's own rows, fields
// and headers use it, so their icons sit as the kit's do.
func Icon(name layout.IconName, c layout.TextColor) layout.Node {
	return layout.Icon{NodeBase: layout.NodeBase{W: layout.IconSize()}, Name: name, Text: glyph(name), Style: layout.TextStyle{Color: c}}
}

// fileGlyphs are the file-type icons' terminal spellings, IconMarkdown
// through IconText: the monograms as letters, the rest as one symbol.
var fileGlyphs = [...]string{"M↓", "GO", "JS", "TS", "PY", "RS", "{}", "☰", "▨", "▦", "⚒", "§", "¶", "±", "≡"}

// moreFileGlyphs are the same for IconFolderClosed through IconTarget.
var moreFileGlyphs = [...]string{"▸", "▾", "V", "S", "A", "⚛", "<>", "#", "⛁", "☕", "K", "C", "C+", "C#", "◆", "PH", "SW", "§", "⚿", "Aa", "⚗", "⇕", "⇳", "◎"}

// glyph is an icon's terminal spelling.
func glyph(name layout.IconName) string {
	if name >= layout.IconMarkdown && name <= layout.IconText {
		return fileGlyphs[name-layout.IconMarkdown]
	}
	if name >= layout.IconFolderClosed && name <= layout.IconTarget {
		return moreFileGlyphs[name-layout.IconFolderClosed]
	}
	switch name {
	case layout.IconFile:
		return "▤"
	case layout.IconFolder:
		return "▸"
	case layout.IconDot:
		return "●"
	case layout.IconCircle:
		return "○"
	case layout.IconCheck:
		return "✓"
	case layout.IconClose:
		return "×"
	case layout.IconPlus:
		return "+"
	case layout.IconMinus:
		return "−"
	case layout.IconSearch:
		return "⌕"
	case layout.IconWarning:
		return "!"
	case layout.IconError:
		return "✕"
	case layout.IconInfo:
		return "i"
	case layout.IconGear:
		return "⚙"
	case layout.IconBranch:
		return "⎇"
	case layout.IconReset:
		return "↺"
	case layout.IconOutline:
		return "⊢"
	case layout.IconAsterisk:
		return "✻"
	case layout.IconHexagon:
		return "⬡"
	case layout.IconPuzzle:
		return "⧉"
	case layout.IconFolders:
		return "❐"
	case layout.IconReplaceAll:
		return "⇊"
	case layout.IconLightBulb:
		return "💡"
	case layout.IconTerminal:
		return ">_"
	case layout.IconChevronRight, layout.IconDisclosureClosed:
		return "›"
	case layout.IconChevronDown, layout.IconDisclosureOpen:
		return "⌄"
	}
	return "•"
}

// MenuChevron ends a composed control that opens a menu (a quiet title
// bar button of a kit.Icon and a label) as its leading icon starts it: a
// chevron (about layout.MenuChevronPoints of ink, as a Button's Chevron)
// in a slot of its own, menuChevronEnd points either side of its box, so
// its ink is as far from the label as from the right edge (the spacing
// rule of every trailing chevron) and as far in from that edge as the
// icon's ink is from the left (an icon's ink sits that far inside its
// layout.IconSize box). Put it last in a Row whose Gap is a step and
// whose padding is the same on both sides. up turns it up (the menu
// open); c is its color. A terminal spells it ▾ or ▴.
func MenuChevron(up bool, c layout.TextColor) layout.Node {
	name, text := layout.IconChevronDown, "▾"
	if up {
		name, text = layout.IconChevronUp, "▴"
	}
	icon := layout.Icon{NodeBase: layout.NodeBase{W: layout.Points(menuChevronBox).Cells(1)}, Name: name, Text: text, Style: layout.TextStyle{Color: c}}
	room := layout.Col{NodeBase: layout.NodeBase{W: layout.Points(menuChevronEnd).Cells(0), NoPadding: true}}
	return layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{room, icon, room}}
}

// menuChevronBox is MenuChevron's chevron box, in points (whole points, as
// layout.Points takes): a chevron icon's square stroke ends reach a third
// of a point past it on either side. menuChevronEnd is the room either side
// of it, as a kit.Icon's ink sits about that far inside its box.
const (
	menuChevronBox = 8
	menuChevronEnd = 3
)
