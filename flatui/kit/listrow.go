package kit

import (
	"strings"

	"github.com/lunguini/flatte/flatui/layout"
)

// Divider separates the groups of a list: the next group's title and a
// line after it (the line alone without a title), at the bar height so it stands away
// from the rows around it. First is the one a list begins with: it stands
// no further off than a row.
type Divider struct {
	ID      string
	Title   string
	Tooltip string
	First   bool
}

func (d Divider) Layout() layout.Node {
	h := layout.BarSize()
	if d.First {
		h = layout.RowSize()
	}
	var kids []layout.Node
	if d.Title != "" {
		kids = append(kids, layout.Label{Text: d.Title, Style: layout.TextStyle{Role: layout.TextCaption}, Truncate: true})
	}
	kids = append(kids, layout.Rule{})
	return layout.Row{NodeBase: layout.NodeBase{ID: d.ID, H: h, Gap: 1, PadLeft: 1, PadRight: 1, Tooltip: d.Tooltip}, Align: layout.AlignCenter, Children: kids}
}

// NameEnd is the length of a file name's extension, its dot included, with
// what tells a file from its twin before it (invoice_test.go, Table.spec.ts,
// env.d.ts): what to keep of a cut-off name (KeepEnd). 0 for a name without
// one, a dot file, or an "extension" too long to be one.
func NameEnd(name string) int {
	i := strings.LastIndexByte(name, '.')
	if i <= 0 || i == len(name)-1 || len(name)-i > 10 || strings.ContainsAny(name[i:], " /") {
		return 0
	}
	for _, twin := range []string{"_test", ".test", ".spec", ".stories", ".d", ".module"} {
		if stem, ok := strings.CutSuffix(name[:i], twin); ok && stem != "" {
			return len(name) - len(stem)
		}
	}
	return len(name) - i
}

// ListRow is one row of a list or tree at the row height: an optional
// leading icon, a title, meta text after it, and trailing nodes (a badge,
// a count). Selected rows take the selection fill — the strong one when
// Active (the list has focus), the quiet one otherwise; rows show hover in
// a window. Indent shifts the content right by steps (tree depth).
type ListRow struct {
	ID   string
	Icon layout.IconName
	// IconColor is the icon's own color (a file kind's, layout.ColorBlue);
	// ColorDefault is the row's neutral one. A disabled or dimmed row's
	// icon is dimmed all the same.
	IconColor layout.TextColor
	// Mark stands in the icon's place: a row's state, at the icon's size.
	Mark layout.Node
	// Field stands in the title's place: a name being typed.
	Field layout.Node
	// Glyph is text drawn in the icon's place when Icon is IconNone (a
	// calculator's "="), in the icon's color and column.
	Glyph string
	// Leading are nodes between the icon and the title: a search hit's
	// line number in a narrow gutter, a marker.
	Leading  []layout.Node
	Title    string
	Meta     string
	Trailing []layout.Node
	Selected bool
	Active   bool
	Indent   int
	Disabled bool
	// Disclosure is a tree row's chevron, before the icon: DisclosureLeaf
	// keeps the chevron's room empty so leaves line up with folders.
	Disclosure Disclosure
	// DisclosureID names the chevron's node, for a row whose chevron does
	// something else than the row.
	DisclosureID string
	// Level is how deep the row is in a tree, 1 at its top (0: no tree, and
	// Indent says how far in it is). A window draws a line down from each
	// folder above it, under that folder's chevron, and keeps chevron and
	// icon close; a terminal indents by two cells a level. LitLevel is the
	// level of the folder whose line is marked (0: none): the one that leads
	// to the open file.
	Level, LitLevel int
	// TitleColor colors the title (and dims the icon with it) while the row
	// stays clickable: secondary files, disabled-grey ignored entries.
	TitleColor layout.TextColor
	// Plain is retained for compatibility. Selection always keeps the label weight.
	Plain bool
	// Strong makes a row's title bold, selected or not.
	Strong bool
	// Italic sets the title in italics (a placeholder, a preview).
	Italic bool
	// KeepEnd keeps that many bytes at the end of a cut-off title (a file's
	// extension, NameEnd): see layout.Label.
	KeepEnd int
	// ShowWhole shows a cut-off title whole as soon as the pointer is on it
	// (layout.Label.ShowWhole).
	ShowWhole bool
	// Runs makes the title rich text in Title's place (a quick open's match
	// highlights): a run with a zero Style takes the title's own.
	Runs []layout.Run
	// Detail is a column after the title (a signature, a type). In a list
	// that lines its rows up (Popover.Rows), every row's detail starts at
	// one edge, past the widest title; a row too narrow cuts the detail
	// before the title. Its node is DetailID(ID).
	Detail string
	// DetailKeepEnd keeps that many bytes at the end of a cut-off Detail,
	// cutting it in the middle instead (a path's last folders:
	// "~/Projects/…/penne"); see layout.Label's KeepEnd.
	DetailKeepEnd int
	// Code sets the title, its Runs and the Detail in the code font
	// (layout.TextCode): a completion's names, symbols.
	Code bool
	// Tooltip is the row's tooltip in a window: the full text a cut-off
	// row stands for (a file's whole path).
	Tooltip string
	// Group is the group the row is in: a list that groups (Popover.Rows)
	// puts it as a caption over the first row of each run of rows with one
	// Group.
	Group string
	// Menu sets the row at a menu's height (layout.MenuRowSize) rather
	// than a list's: a picker's row in a popover's Children. Popover.Rows
	// sets it on its rows itself.
	Menu bool
	// Bleed puts the row's content on the node's edges, so its icon lines
	// up with the text above and below it, and its hover and selection
	// fills reach a step out past them (layout.Box.Bleed): for a row
	// set in a column of content, as a gallery's or a card's, rather than
	// edge to edge in a pane. A terminal ignores it.
	Bleed bool
	// lineup is the widest titles of the rows this one lines up with: its
	// title is as wide as they are (Popover.Rows sets it).
	lineup []string
	// natural sizes the row to its title rather than growing it: a list
	// as wide as its content (a Popover without a Width).
	natural bool
}

// Natural is the row at its content's width rather than growing: what a
// layout.Fit measures to choose between a row and a shorter one (a file
// row with its folder, then without).
func (r ListRow) Natural() layout.Node {
	r.natural = true
	return r.Layout()
}

// DetailID is the node ID of the detail column of the row with ID id.
func DetailID(id string) string {
	if id == "" {
		return ""
	}
	return id + ".detail"
}

// Disclosure is a tree row's expand state (ListRow.Disclosure).
type Disclosure int

const (
	// DisclosureNone is no chevron and no room for one (a flat list).
	DisclosureNone Disclosure = iota
	// DisclosureLeaf is the chevron's room, empty: a file among folders.
	DisclosureLeaf
	DisclosureClosed
	DisclosureOpen
)

func (r ListRow) Layout() layout.Node {
	kids := []layout.Node{}
	color := r.TitleColor
	if r.Disabled {
		color = layout.ColorDisabled
	}
	var icon layout.Node
	switch {
	case r.Mark != nil:
		icon = r.Mark
	case r.Icon != layout.IconNone:
		c := iconColor(r)
		if r.IconColor != layout.ColorDefault && c != layout.ColorDisabled {
			c = r.IconColor
		}
		icon = Icon(r.Icon, c)
	case r.Glyph != "":
		icon = layout.Icon{NodeBase: layout.NodeBase{W: layout.IconSize()}, Name: layout.IconNone, Text: r.Glyph, Style: layout.TextStyle{Color: iconColor(r)}}
	}
	if r.Disclosure != DisclosureNone {
		name, g := layout.IconBlank, " "
		switch r.Disclosure {
		case DisclosureClosed:
			name, g = layout.IconDisclosureClosed, "▸"
		case DisclosureOpen:
			name, g = layout.IconDisclosureOpen, "▾"
		}
		chevron := layout.Icon{NodeBase: layout.NodeBase{ID: r.DisclosureID, W: layout.Points(disclosurePoints)}, Name: name, Text: g, Style: layout.TextStyle{Color: iconColor(r)}}
		if r.Level > 0 {
			kids, icon = append(kids, r.lead(chevron, icon)), nil
		} else {
			kids = append(kids, chevron)
		}
	}
	if icon != nil {
		kids = append(kids, icon)
	}
	kids = append(kids, r.Leading...)
	title := layout.TextStyle{Color: color, Italic: r.Italic}
	if r.Selected && r.Active { // readable on the strong selection, dimmed or not
		title.Color = layout.ColorDefault
	}
	runs := r.Runs
	switch {
	case r.Code:
		title.Role, title.Bold = layout.TextCode, r.Strong
		runs = codeRuns(runs)
	case r.Strong:
		title.Role = layout.TextStrong
	}
	label := layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: r.Title, Runs: runs, Style: title, Truncate: true, KeepEnd: r.KeepEnd, ShowWhole: r.ShowWhole}
	if r.Field != nil {
		kids = append(kids, r.Field)
	} else if r.Detail != "" {
		// The title keeps the widest one's width, so the details line up,
		// and is laid out first: a narrow row cuts the detail.
		label.W = layout.Auto()
		widest := title
		if r.Code {
			widest.Bold = true
		} else {
			widest.Role = layout.TextStrong
		}
		for _, t := range r.lineup {
			label.Reserve = append(label.Reserve, layout.Run{Text: t, Style: widest})
		}
		detail := layout.TextStyle{Role: layout.TextMeta}
		if r.Code {
			detail = layout.TextStyle{Role: layout.TextCode, Color: layout.ColorSecondary}
		}
		kids = append(kids, label, layout.Label{NodeBase: layout.NodeBase{ID: DetailID(r.ID)}, Text: r.Detail, Style: detail, Truncate: true, KeepEnd: r.DetailKeepEnd}, layout.NewSpacer())
	} else if r.natural {
		label.W = layout.Auto()
		kids = append(kids, label, layout.NewSpacer())
	} else {
		kids = append(kids, label)
	}
	if r.Meta != "" {
		kids = append(kids, layout.Label{Text: r.Meta, Style: layout.TextStyle{Role: layout.TextMeta}, Truncate: true})
	}
	kids = append(kids, r.Trailing...)
	box := layout.Box{Round: true, Interactive: !r.Disabled}
	if r.Bleed {
		box.Bleed = layout.Steps(1)
	}
	switch {
	case r.Selected && r.Active:
		box.Selected = true
	case r.Selected:
		box.Fill = layout.FillSelectionInactive
	}
	h := layout.RowSize()
	if r.Menu {
		h = layout.MenuRowSize()
	}
	access := layout.Access{Role: layout.AccessRow, Selected: r.Selected}
	if r.Disclosure != DisclosureNone { // a tree's row
		access.Level = 1 + max(r.Indent, 0)
		if r.Level > 0 {
			access.Level = r.Level
		}
		access.Expandable, access.Expanded = r.Disclosure != DisclosureLeaf, r.Disclosure == DisclosureOpen
	}
	return layout.Row{
		NodeBase: layout.NodeBase{ID: r.ID, H: h, Gap: 1, PadLeft: 1 + max(r.Indent, 0), PadRight: 1, Box: box, Tooltip: r.Tooltip, Access: access},
		Align:    layout.AlignCenter, Children: kids,
	}
}

// lead is a tree row's start: a line for each folder above it, its chevron
// and its icon (nil: none), close together.
func (r ListRow) lead(chevron, icon layout.Node) layout.Node {
	kids := make([]layout.Node, 0, r.Level+2)
	for level := 1; level < r.Level; level++ {
		line := layout.FillSeparator
		if level == r.LitLevel {
			line = layout.FillAccent
		}
		before := layout.NodeBase{NoPadding: true, W: layout.Points(disclosurePoints / 2).Cells(0)}
		kids = append(kids, layout.Row{NodeBase: layout.NodeBase{NoPadding: true, W: layout.Points(levelPoints).Cells(2), H: layout.Grow(1)}, Children: []layout.Node{
			layout.Col{NodeBase: before},
			layout.Col{NodeBase: layout.NodeBase{NoPadding: true, W: layout.Points(1).Cells(0), H: layout.Grow(1), Box: layout.Box{Fill: line}}},
		}})
	}
	kids = append(kids, chevron)
	if icon != nil {
		kids = append(kids, layout.Col{NodeBase: layout.NodeBase{NoPadding: true, W: layout.Points(disclosureGap).Cells(1)}}, icon)
	}
	return layout.Row{NodeBase: layout.NodeBase{NoPadding: true, H: layout.Grow(1)}, Align: layout.AlignCenter, Children: kids}
}

// codeRuns is runs in the code font: a run's own style keeps its color
// and weight, a zero one still takes the title's.
func codeRuns(runs []layout.Run) []layout.Run {
	if len(runs) == 0 {
		return nil
	}
	out := make([]layout.Run, len(runs))
	for i, run := range runs {
		if st := run.Style; st.Role == layout.TextBody && !zeroStyle(st) {
			run.Style.Role = layout.TextCode
		}
		out[i] = run
	}
	return out
}

// zeroStyle reports whether s sets nothing, so a run takes its label's
// style. (Its colors are interfaces, which == could panic on.)
func zeroStyle(s layout.TextStyle) bool {
	return s.Role == layout.TextBody && s.Color == layout.ColorDefault && s.Fg == nil && s.Bg == nil && s.Size == 0 && s.Leading == 0 && s.Font == "" &&
		!s.Bold && !s.Italic && !s.Underline && !s.Strikethrough
}

// disclosurePoints is a chevron's width in a window (a cell in a terminal,
// before the row's gap).
const disclosurePoints = 8

// A tree's row in a window: how far in each level is, and the room between
// a chevron and its icon.
const (
	levelPoints   = 12
	disclosureGap = 4
)

// iconColor keeps icons neutral: a selected row reads by its fill, and
// colour stays free for meaning (an app's status colours). On the strong
// selection the icon follows the title.
func iconColor(r ListRow) layout.TextColor {
	switch {
	case r.Selected && r.Active:
		return layout.ColorDefault
	case r.Disabled || r.TitleColor == layout.ColorDisabled:
		return layout.ColorDisabled
	}
	return layout.ColorSecondary
}
