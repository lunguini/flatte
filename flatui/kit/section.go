package kit

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// Section is a group under a caption: settings, a sidebar's group.
type Section struct {
	ID       string
	Title    string
	Children []layout.Node
	// Card sets the rows on a rounded group (the Tint wash, so it reads
	// on any surface without an outline) with a hairline between them, as
	// a settings form groups its rows (a GUI; a terminal keeps the blank
	// line between them).
	Card bool
	// Gutter keeps a column at the right of a Card, inside its surface,
	// for what each row puts there: a Setting's reset. Setting rows always
	// end in that column, so their controls end at one edge whether a
	// reset shows or not; give other rows the column with WithGutter.
	Gutter bool
	// Flush lets a Card's rows reach its sides, with no room above, below
	// or beside them but the hairlines between: rows that select or hover
	// (CardRow) bring their own inset, so their fill spans the card while
	// their text sits where a plain card's does. Gutter does not apply.
	Flush bool
}

// CardRow is a row of a Flush card that can be picked: a rounded fill that
// stands the menu inset (layout.MenuInsetSize) inside the card's sides and
// the hairlines around it on all four sides, as a popover's rows stand
// inside the popover, and its children the rest of the card inset in from
// the fill's sides (layout.CardRowInsetSize), so their text lands where a
// plain card's rows' does (the card inset), and a step from its top and
// bottom. Selected
// rows take the selection, the strong one when Active (the list has
// focus), else the quiet one. Its node ID, hover and clicks are the
// fill's; the inset around it is the card's.
type CardRow struct {
	ID       string
	Tooltip  string
	Selected bool
	Active   bool
	Children []layout.Node
}

func (r CardRow) Layout() layout.Node {
	box := layout.Box{Interactive: r.ID != "", Round: true}
	if r.Selected {
		box.Fill = layout.FillSelectionRaised
		if r.Active {
			box.Fill = layout.FillSelection
		}
	}
	// The content sits in the fill the rest of the card inset across (a
	// column in a terminal), so its text lands where a plain card's rows'
	// does, and a step above and below.
	side := layout.Col{NodeBase: layout.NodeBase{W: layout.CardRowInsetSize(), NoPadding: true}}
	content := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: r.Children}
	row := layout.Row{NodeBase: layout.NodeBase{ID: r.ID, W: layout.Grow(1), PadTop: 1, PadBottom: 1, Tooltip: r.Tooltip, Box: box,
		Access: layout.Access{Role: layout.AccessRow, Selected: r.Selected}}, Children: []layout.Node{side, content, side}}
	edge := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.MenuInsetSize(), NoPadding: true}}
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{edge, menuInset(row), edge}}
}

// menuInset is n between two columns of the menu inset (nothing in a
// terminal): a row's fill standing in from a card's or a popover's sides.
func menuInset(n layout.Node) layout.Node {
	side := layout.Col{NodeBase: layout.NodeBase{W: layout.MenuInsetSize(), NoPadding: true}}
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{side, n, side}}
}

// base is the Section's outer node: a group named by its caption for a
// screen reader.
func (s Section) base() layout.NodeBase {
	b := layout.NodeBase{ID: s.ID, Gap: 1}
	if s.Title != "" {
		b.Access = layout.Access{Role: layout.AccessGroup, Label: s.Title}
	}
	return b
}

func (s Section) Layout() layout.Node {
	kids := make([]layout.Node, 0, len(s.Children)+1)
	if s.Title != "" {
		// At the bar height, low in it: nearer its rows than what is above.
		// A screen reader hears it as the group's name, not again as text.
		// On a card it stands where the card's rows' text does, the card
		// inset in (a window's second step); a terminal keeps one cell.
		title := []layout.Node{layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: s.Title, Style: layout.TextStyle{Role: layout.TextCaption}, Truncate: true}}
		if s.Card {
			title = append([]layout.Node{&layout.Spacer{NodeBase: layout.NodeBase{W: layout.Steps(1).Cells(0)}}}, title...)
		}
		kids = append(kids, layout.Row{NodeBase: layout.NodeBase{H: layout.BarSize(), PadLeft: 1, Access: layout.Access{Role: layout.AccessHidden}}, Align: layout.AlignEnd, Children: title})
	}
	if !s.Card {
		kids = append(kids, s.Children...)
		return layout.Col{NodeBase: s.base(), Children: kids}
	}
	space := func(cells int) layout.Node { // a step in a window, as the card's sides
		return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Steps(1).Cells(cells), NoPadding: true}}
	}
	// A card's rows carry a step of their own (a Setting's, a ListRow's)
	// and the card pads them a step, so their text lands the card inset
	// (layout.CardInsetSize, two steps) from its sides, as a picked row's
	// does in a Flush card; a step sits above and below each row: never
	// closer to the edge than to the row above.
	// With a Gutter the rows bring the card's right step themselves, the
	// reset's column before it (inside the surface); a hairline stops a
	// step short of the edge, as it starts a step in.
	padRight := 1
	if s.Gutter {
		padRight = 0
	}
	if s.Flush {
		return s.flush(kids)
	}
	// A wash, as a Rule's: it reads on the tinted card in either palette,
	// where a solid divider vanishes in one.
	wash := []layout.Node{layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Points(1).Cells(0), NoPadding: true, Box: layout.Box{Fill: layout.FillPressed}}}}
	if s.Gutter { // the card's right step, which the rows bring themselves
		wash = append(wash, layout.Col{NodeBase: layout.NodeBase{W: layout.Steps(1).Cells(0), H: layout.Points(1).Cells(0), NoPadding: true}})
	}
	rows := []layout.Node{space(0)}
	for i, c := range s.Children {
		if i > 0 {
			rows = append(rows, space(0),
				layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: wash},
				space(1))
		}
		rows = append(rows, c)
	}
	rows = append(rows, space(0))
	card := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: 1, PadRight: padRight, Box: layout.Box{Fill: layout.FillTint, Round: true}}, Children: rows}
	kids = append(kids, layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{card}})
	return layout.Col{NodeBase: s.base(), Children: kids}
}

// flush is a Flush Card after its caption (kids): the rows edge to edge,
// a hairline between each two, inset as a CardRow's fill is.
func (s Section) flush(kids []layout.Node) layout.Node {
	rows := make([]layout.Node, 0, 2*len(s.Children))
	for i, c := range s.Children {
		if i > 0 {
			rows = append(rows, menuInset(layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Points(1).Cells(0), NoPadding: true,
				Box: layout.Box{Fill: layout.FillPressed}}}))
		}
		rows = append(rows, c)
	}
	card := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true, Box: layout.Box{Fill: layout.FillTint, Round: true}}, Children: rows}
	kids = append(kids, layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{card}})
	return layout.Col{NodeBase: s.base(), Children: kids}
}
