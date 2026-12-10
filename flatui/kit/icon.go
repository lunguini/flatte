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

// glyph is an icon's terminal spelling.
func glyph(name layout.IconName) string {
	if name >= layout.IconMarkdown && name <= layout.IconText {
		return fileGlyphs[name-layout.IconMarkdown]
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
