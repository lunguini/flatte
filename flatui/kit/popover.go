package kit

import (
	"slices"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte/flatui/layout"
)

// Popover is a raised panel over the frame: a quick-open list, a menu of
// choices, a completion list. Anchor places it under the node with that
// ID (empty: centered), or beside it with Beside (a completion item's
// documentation next to the list: on its right, its left when only that
// has room); Width is its width (zero: its content's, the rows' titles as
// the host measures them). It is as tall as its content (ListRows holds
// a list's height; a Scroll's MaxH caps a body's).
//
// From the top: a Header line, Field (a search field), Children
// (anything, edge to edge), then a list of Rows and a Footer, and a
// Preview. The list stands a step in from the panel's edges in a window,
// so a selected row's rounded fill floats inside it as a macOS menu's
// does; a terminal keeps the rows against its border. With all of them
// it is a dialog: a Find in Files' mode and status, its fields, results
// and the picked one's lines.
type Popover struct {
	ID     string
	Anchor string
	Beside bool
	Width  layout.Size
	// Children is anything, edge to edge; over a list, a hairline parts
	// them from it (a dialog's fields from its results).
	Children []layout.Node
	// Inset sets each of Children where the rows' and the Footer's text
	// start, a step in from the panel's sides (a cell in a terminal):
	// prose and forms (a commit's message, a form's fields) with no
	// padding of their own. A Scroll keeps its bar at the edge, its
	// content inset instead; a Rule still spans the panel.
	Inset bool
	// Field heads the popover (under a Header): the query a quick open filters by (an
	// Input with a Grow width). It spans the panel in a window, a cell in
	// from the border in a terminal. An Input is drawn Bare, a bar tall,
	// its text in line with the rows' and a hairline under it: the panel
	// is its field, as a command palette's is.
	Field layout.Node
	// Rows is the list: their details line up in one column (ListRow.Detail),
	// and each Group's caption stands over its first row.
	Rows []ListRow
	// Empty is what the list says while Rows is empty ("": nothing).
	Empty string
	// Footer is text under the list past a hairline, wrapped and inset as
	// the rows' text is: the selected item's documentation, a hint.
	Footer string
	// Header is a line over the rest: a mode switch, a status, actions, a
	// cell apart and centered on a control's height (a Spacer pushes the
	// rest to its end).
	Header []layout.Node
	// ListRows holds the list that many rows tall however few Rows there
	// are, so what is under it stays put as they change (0: as tall as
	// its rows). Scrolling is the caller's: pass the rows shown.
	ListRows int
	// Preview is a body under the list past a hairline, edge to edge: the
	// picked item's lines.
	Preview layout.Node
	// Over places it over Anchor, centered on it and level with its top
	// (layout.NodeBase.Over): a title bar's search field opening into its
	// results, the Field row taking the field's place at its height.
	Over bool
	// FieldIcon leads a bare Field (a search glass), in the icon column
	// the rows' icons use, so the query reads as the field it opened from.
	FieldIcon layout.IconName
	// List is a list the caller builds itself (a flatui.List's or
	// Select's rows, which keep their own IDs and scrolling), set where
	// Rows go and inset as they are; Rows wins when both are set.
	List layout.Node
	// Tight keeps Rows at a list's row height (layout.RowSize) rather than
	// a menu's: an editor's completion list, which shows more at once.
	Tight bool
}

func (p Popover) Layout() layout.Node {
	var kids []layout.Node
	if len(p.Header) > 0 {
		kids = append(kids, layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.ControlSize(), Gap: 1, PadLeft: 1, PadRight: 1},
			Align: layout.AlignCenter, Children: p.Header})
	}
	if p.Field != nil {
		edge := layout.Col{NodeBase: layout.NodeBase{W: layout.Points(0).Cells(1), NoPadding: true}}
		field, h := p.Field, layout.ControlSize()
		bare := false
		if in, ok := field.(layout.Input); ok && !in.Multiline {
			// The panel is the field: no bezel, a bar tall, its text a
			// step in from the list's inset, where a row's starts (in a
			// terminal the same cell as before: the step replaces the edge).
			in.Bare = true
			if in.PadLeft == 0 && in.PadRight == 0 {
				in.PadLeft, in.PadRight = 1, 1
			}
			field, h, bare = in, layout.BarSize(), true
			if p.Over { // the anchor's height: the field it opened from, in place
				h = layout.ControlSize()
			}
			edge = layout.Col{NodeBase: layout.NodeBase{W: layout.MenuInsetSize(), NoPadding: true}}
		}
		row := []layout.Node{edge, field, edge}
		if bare && p.FieldIcon != layout.IconNone {
			// The icon a row's step in, as a row's icon sits; the field's
			// own step then parts it from the text.
			icon := layout.Row{NodeBase: layout.NodeBase{PadLeft: 1, NoPadding: true}, Align: layout.AlignCenter, Children: []layout.Node{Icon(p.FieldIcon, layout.ColorSecondary)}}
			row = []layout.Node{edge, icon, field, edge}
		}
		kids = append(kids, layout.Row{NodeBase: layout.NodeBase{H: h, NoPadding: true}, Align: layout.AlignCenter, Children: row})
		if bare { // a hairline under it in a window, a blank line in a terminal
			kids = append(kids, layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Points(1).Cells(0), NoPadding: true, Box: layout.Box{Fill: layout.FillPressed}}})
		}
		kids = append(kids, layout.Col{NodeBase: layout.NodeBase{H: layout.Points(0).Cells(1), NoPadding: true}}) // the list's inset in a window
	}
	if p.Inset {
		for _, c := range p.Children {
			kids = append(kids, insetChild(c))
		}
	} else {
		kids = append(kids, p.Children...)
	}
	if list := p.list(); list != nil {
		if len(p.Children) > 0 {
			kids = append(kids, layout.Rule{Hairline: true})
		}
		kids = append(kids, list)
	}
	if p.Preview != nil {
		kids = append(kids, layout.Rule{Hairline: true}, p.Preview)
	}
	return layout.Col{
		// The border band is the inset: no padding on top of it.
		NodeBase: layout.NodeBase{ID: p.ID, Overlay: true, Anchor: p.Anchor, Beside: p.Beside, Over: p.Over, W: p.Width, NoPadding: true,
			Box: layout.Box{Border: layout.BorderRounded, Fill: layout.FillRaised}},
		Children: kids,
	}
}

// list is the rows (a menu's height unless Tight), the empty text (both
// held ListRows tall) and the footer, inset by the menu inset in a window;
// nil when there is none of them.
func (p Popover) list() layout.Node {
	rows := slices.Clone(p.Rows)
	for i := range rows {
		rows[i].natural = p.Width.Kind == layout.SizeAuto // as wide as the titles
		rows[i].Menu = rows[i].Menu || !p.Tight
	}
	rowH := layout.MenuRowSize()
	if p.Tight {
		rowH = layout.RowSize()
	}
	items := listRows(rows)
	shown := len(p.Rows)
	if len(p.Rows) == 0 && p.List != nil { // the caller's list: its own rows and height
		items, shown = []layout.Node{p.List}, max(p.ListRows, 1)
	}
	if shown == 0 && p.Empty != "" {
		items = append(items, layout.Label{NodeBase: layout.NodeBase{H: rowH, PadLeft: 1, PadRight: 1}, Text: p.Empty,
			Style: layout.TextStyle{Color: layout.ColorSecondary}, Truncate: true})
		shown++
	}
	for ; shown < p.ListRows; shown++ {
		items = append(items, layout.Col{NodeBase: layout.NodeBase{H: rowH, NoPadding: true}})
	}
	if p.Footer != "" {
		gap := layout.Col{NodeBase: layout.NodeBase{H: layout.MenuInsetSize(), NoPadding: true}}
		items = append(items, gap, layout.Rule{Hairline: true}, gap,
			layout.Label{NodeBase: layout.NodeBase{PadLeft: 1, PadRight: 1}, Text: p.Footer, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true})
	}
	if len(items) == 0 {
		return nil
	}
	// A list in a popover of its content's width is as wide as its rows;
	// in a set width it fills it.
	w := layout.Grow(1)
	if p.Width.Kind == layout.SizeAuto {
		w = layout.Auto()
	}
	side := layout.Col{NodeBase: layout.NodeBase{W: layout.MenuInsetSize(), NoPadding: true}}
	edge := layout.Col{NodeBase: layout.NodeBase{H: layout.MenuInsetSize(), NoPadding: true}}
	return layout.Col{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{
		edge,
		layout.Row{NodeBase: layout.NodeBase{NoPadding: true}, Children: []layout.Node{
			side, layout.Col{NodeBase: layout.NodeBase{W: w, NoPadding: true, Access: layout.Access{Role: layout.AccessList}}, Children: items}, side,
		}},
		edge,
	}}
}

// insetChild is n where a list row's text starts: menuInset and a step
// in from either side (a Scroll's content, so its bar stays at the edge).
func insetChild(n layout.Node) layout.Node {
	switch c := n.(type) {
	case layout.Rule:
		return c
	case layout.Scroll:
		c.Child = insetChild(c.Child)
		return c
	}
	side := layout.Col{NodeBase: layout.NodeBase{W: layout.MenuInsetSize(), NoPadding: true}}
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{
		side, layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: 1, PadRight: 1, NoPadding: true}, Children: []layout.Node{n}}, side,
	}}
}

// listRows lays rows out as a list: each Group's caption over its first
// row, and the details in one column, past the widest titles.
func listRows(rows []ListRow) []layout.Node {
	lineup := widestTitles(rows)
	out := make([]layout.Node, 0, len(rows))
	group := ""
	for i, r := range rows {
		if r.Group != "" && (i == 0 || r.Group != group) {
			// A later group's caption stands off the rows above it, low in
			// the bar height, nearer its own rows (as a Section's).
			h := layout.BarSize()
			if len(out) == 0 {
				h = layout.RowSize()
			}
			out = append(out, layout.Row{NodeBase: layout.NodeBase{H: h, PadLeft: 1, PadRight: 1}, Align: layout.AlignEnd, Children: []layout.Node{
				layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.RowSize()}, Text: r.Group, Style: layout.TextStyle{Role: layout.TextCaption}, Truncate: true},
			}})
		}
		group = r.Group
		if r.Detail != "" {
			r.lineup = lineup
		}
		out = append(out, r.Layout())
	}
	return out
}

// widestTitles is the few longest titles of the rows with a detail: the
// widest of them in a window's font is among them.
func widestTitles(rows []ListRow) []string {
	var titles []string
	for _, r := range rows {
		if r.Detail == "" {
			continue
		}
		t := r.Title
		if len(r.Runs) > 0 {
			t = ""
			for _, run := range r.Runs {
				t += run.Text
			}
		}
		titles = append(titles, t)
	}
	slices.SortStableFunc(titles, func(a, b string) int { return ansi.StringWidth(b) - ansi.StringWidth(a) })
	return slices.Compact(titles[:min(len(titles), lineupTitles)])
}

// lineupTitles is how many of the longest titles a row measures itself
// against.
const lineupTitles = 3
