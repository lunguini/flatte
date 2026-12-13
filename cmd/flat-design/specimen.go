package main

import (
	"github.com/lunguini/flatte/flatui/layout"
)

// The pages share one presentation, as a design system's docs do: a page
// header (a title and a line about it), sections with a title and a short
// description, and in them specimen cards — a component's name, its
// purpose, and its states in a grid, each with a caption.

// page is a page's header — its title and a line about it, over a
// hairline — and its body, inside the page's margins.
func page(title, about string, body ...layout.Node) layout.Node {
	head := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 1}, Children: []layout.Node{
		layout.Col{Children: []layout.Node{
			layout.Label{Text: title, Style: layout.TextStyle{Role: layout.TextPageTitle}},
			layout.Label{Text: about, Style: layout.TextStyle{Color: layout.ColorSecondary}, Wrap: true},
		}},
		layout.Rule{Hairline: true},
	}}
	// The page's top and bottom margins are as wide as its sides in a
	// window (pagePadX steps), where a step is the same across and down;
	// a terminal's line is twice a column, so it keeps two.
	edge := space(layout.Steps(pagePadX).Cells(2))
	body = append([]layout.Node{head}, body...)
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: pagePadX, PadRight: pagePadX}, Children: []layout.Node{
		edge, layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 2}, Children: body}, edge}}
}

// space is an empty row h tall, spanning its parent.
func space(h layout.Size) layout.Node {
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: h, NoPadding: true}}
}

// cardSpace is the room inside a specimen card on each side and between
// its states, across and down alike in a window (cardPad steps); a
// terminal, whose line is about two columns tall, takes one line down.
func cardSpace() layout.Size { return layout.Steps(cardPad).Cells(1) }

// section is a titled group of specimens on a page, its ID the sidebar's
// anchor.
func section(id, title, about string, specimens ...layout.Node) layout.Node {
	head := layout.Col{Children: []layout.Node{
		layout.Label{Text: title, Style: layout.TextStyle{Role: layout.TextTitle}},
		layout.Label{Text: about, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true},
	}}
	return layout.Col{NodeBase: layout.NodeBase{ID: id, W: layout.Grow(1), Gap: 2}, Children: append([]layout.Node{head}, specimens...)}
}

// state is one sample of a component and its caption. w is its cell's
// width in cells (0: defaultCellW); fill stretches the sample across it
// (rows, tab strips), where otherwise it keeps its own width.
type state struct {
	caption string
	node    layout.Node
	w       int
	fill    bool
}

const (
	defaultCellW = 18
	cardPad      = 2 // steps, and columns across in a terminal
)

// specimen is a component's card: its name and purpose over its states,
// laid out in a grid as wide as w (the page's width).
func specimen(name, about string, w int, states ...state) layout.Node {
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 1}, Children: []layout.Node{
		layout.Col{Children: []layout.Node{
			layout.Label{Text: name, Style: layout.TextStyle{Role: layout.TextStrong}},
			layout.Label{Text: about, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true},
		}},
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: cardPad, PadRight: cardPad, Box: layout.Box{Fill: layout.FillTint, Round: true}},
			Children: []layout.Node{space(cardSpace()), grid(w-2*cardPad, states), space(cardSpace())}},
	}}
}

// grid flows states into rows no wider than w, each a sample over its
// caption; the captions of a row line up under its tallest sample.
func grid(w int, states []state) layout.Node {
	var rows, row []layout.Node
	used := 0
	flush := func() {
		if len(row) > 0 {
			if len(rows) > 0 {
				rows = append(rows, space(cardSpace()))
			}
			rows = append(rows, layout.Row{NodeBase: layout.NodeBase{Gap: cardPad}, Children: row})
		}
		row, used = nil, 0
	}
	for _, st := range states {
		cw := st.w
		if cw == 0 {
			cw = defaultCellW
		}
		cw = min(cw, max(w, 1))
		if len(row) > 0 && used+cardPad+cw > w {
			flush()
		}
		if len(row) > 0 {
			used += cardPad
		}
		used += cw
		row = append(row, cell(st, cw))
	}
	flush()
	return layout.Col{Children: rows}
}

// cell is a state's sample, then its caption at the foot of the row.
func cell(st state, w int) layout.Node {
	align := layout.AlignStart
	if st.fill {
		align = layout.AlignStretch
	}
	// A step between the sample and its caption in a window, as between a
	// label and its field (a terminal's caption sits on the next line).
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(w)}, Align: align, Children: []layout.Node{
		st.node,
		space(layout.Steps(1).Cells(0)),
		layout.NewSpacer(),
		layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: st.caption, Style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorMuted}, Truncate: true},
	}}
}

// table is a token table: a header row of column names over rows of
// cells, each column widths[i] wide (0: the rest).
func table(widths []int, head []string, rows ...[]layout.Node) layout.Node {
	line := func(cells []layout.Node) layout.Node {
		kids := make([]layout.Node, len(cells))
		for i, c := range cells {
			w := layout.Grow(1)
			if i < len(widths) && widths[i] > 0 {
				w = layout.Fixed(widths[i])
			}
			kids[i] = layout.Row{NodeBase: layout.NodeBase{W: w}, Align: layout.AlignCenter, Children: []layout.Node{c}}
		}
		return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 2}, Align: layout.AlignCenter, Children: kids}
	}
	names := make([]layout.Node, len(head))
	for i, h := range head {
		names[i] = layout.Label{Text: h, Style: layout.TextStyle{Role: layout.TextCaption}}
	}
	kids := []layout.Node{line(names), layout.Rule{Hairline: true}}
	for _, r := range rows {
		kids = append(kids, line(r))
	}
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: kids}
}

// text is a table cell's text in a role and color.
func text(s string, role layout.TextRole, c layout.TextColor) layout.Node {
	return layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: s, Style: layout.TextStyle{Role: role, Color: c}, Truncate: true}
}
