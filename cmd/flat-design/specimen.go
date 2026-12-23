package main

import (
	"fmt"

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

// cardSpace is the room between a specimen card's states, across and down
// alike in a window (cardPad steps, the card inset); a terminal, whose line
// is about two columns tall, takes one line down.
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

// Gallery node IDs the layout test reads: a specimen's card, and each grid
// row's samples and captions by specimen, row and column.
// A sample that spans its cell (a row, a strip) is a span: it stands in
// for a pane's width, so its box's edge, not its text, meets the caption's.
func cardID(spec string) string { return "gallery-card:" + spec }
func sampleID(spec string, r, c int, span bool) string {
	kind := "gallery-sample"
	if span {
		kind = "gallery-span"
	}
	return fmt.Sprintf("%s:%s:%d:%d", kind, spec, r, c)
}
func captionID(spec string, r, c int) string {
	return fmt.Sprintf("gallery-caption:%s:%d:%d", spec, r, c)
}

// state is one sample of a component and its caption. w is its cell's
// width in cells (0: defaultCellW); fill stretches the sample across it
// (rows, tab strips), where otherwise it keeps its own width. above and
// below are the text an app hangs off the control: a label over it, a
// help or error message under it. The row lines its items up on their
// controls; the text hangs from them and moves no control.
type state struct {
	caption      string
	above, below layout.Node
	node         layout.Node
	w            int
	fill         bool
}

const (
	defaultCellW = 18
	cardPad      = 2 // steps, and columns across in a terminal
)

// specimen is a component's card: its name and purpose over its states,
// laid out in a grid as wide as w (the page's width). The card pads its
// grid the card inset on every side.
func specimen(name, about string, w int, states ...state) layout.Node {
	side := layout.Col{NodeBase: layout.NodeBase{W: layout.CardInsetSize(), NoPadding: true}}
	edge := space(layout.CardInsetSize().Cells(1))
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 1}, Children: []layout.Node{
		layout.Col{Children: []layout.Node{
			layout.Label{Text: name, Style: layout.TextStyle{Role: layout.TextStrong}},
			layout.Label{Text: about, Style: layout.TextStyle{Role: layout.TextMeta}, Wrap: true},
		}},
		layout.Row{NodeBase: layout.NodeBase{ID: cardID(name), W: layout.Grow(1), NoPadding: true, Box: layout.Box{Fill: layout.FillTint, Round: true}}, Children: []layout.Node{
			side,
			layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{edge, grid(name, w-2*cardPad, states), edge}},
			side,
		}},
	}}
}

// grid flows states into rows no wider than w. In each row the samples'
// controls share a centre line (a short chip beside a field, a switch
// beside a text area), or their top when one is a block that spans its
// cell (a section, a tab strip). Labels above the controls share their
// bottom line, messages below them their top, and the captions sit a step
// under the tallest item, on one line.
func grid(spec string, w int, states []state) layout.Node {
	var rows []layout.Node
	var aboves, samples, belows, captions []layout.Node
	hangAbove, hangBelow := false, false
	used, align := 0, layout.AlignCenter
	flush := func() {
		if len(samples) > 0 {
			r := (len(rows) + 1) / gridRowNodes
			if len(rows) > 0 {
				rows = append(rows, space(cardSpace()))
			}
			line := func(kind string, a layout.Align, kids []layout.Node) layout.Node {
				return layout.Row{NodeBase: layout.NodeBase{ID: hangID(kind, spec, r), Gap: cardPad}, Align: a, Children: kids}
			}
			if !hangAbove {
				aboves = nil
			}
			if !hangBelow {
				belows = nil
			}
			rows = append(rows,
				line("above", layout.AlignEnd, aboves),
				layout.Row{NodeBase: layout.NodeBase{Gap: cardPad}, Align: align, Children: samples},
				line("below", layout.AlignStart, belows),
				space(layout.Steps(1).Cells(0)), // a step, as between a label and its field
				layout.Row{NodeBase: layout.NodeBase{Gap: cardPad}, Children: captions})
		}
		aboves, samples, belows, captions = nil, nil, nil, nil
		hangAbove, hangBelow, used, align = false, false, 0, layout.AlignCenter
	}
	for _, st := range states {
		cw := st.w
		if cw == 0 {
			cw = defaultCellW
		}
		cw = min(cw, max(w, 1))
		if len(samples) > 0 && used+cardPad+cw > w {
			flush()
		}
		if len(samples) > 0 {
			used += cardPad
		}
		used += cw
		if st.fill { // a block (a section, a strip) reads from its top
			align = layout.AlignStart
		}
		hangAbove, hangBelow = hangAbove || st.above != nil, hangBelow || st.below != nil
		r, c := (len(rows)+1)/gridRowNodes, len(samples)
		sample, caption := cell(st, cw)
		sample.ID, caption.ID = sampleID(spec, r, c, st.fill), captionID(spec, r, c)
		samples, captions = append(samples, sample), append(captions, caption)
		aboves, belows = append(aboves, hang(st.above, cw)), append(belows, hang(st.below, cw))
	}
	flush()
	return layout.Col{Children: rows}
}

// gridRowNodes is how many nodes a grid row takes in its column: the
// labels above, the samples, the messages below, a step, the captions,
// and a spacer before each next (so a row's index is (len+1)/gridRowNodes).
const gridRowNodes = 6

// hangID is a grid row's labels' (kind "above") or messages' ("below") row.
func hangID(kind, spec string, r int) string {
	return fmt.Sprintf("gallery-%s:%s:%d", kind, spec, r)
}

// hang is a label or message hung off a sample, in a column as wide as
// the sample's, or an empty one.
func hang(n layout.Node, w int) layout.Node {
	col := layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(w), NoPadding: true}}
	if n != nil {
		col.Children = []layout.Node{n}
	}
	return col
}

// bleedRoom leaves a bleeding sample (rows with ListRow.Bleed) the step
// its fills reach out past its right edge, inside its cell, so the fills
// of samples side by side keep the cell gap between them.
func bleedRoom(n layout.Node) layout.Node {
	return layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), NoPadding: true}, Children: []layout.Node{n}},
		layout.Col{NodeBase: layout.NodeBase{W: layout.Steps(1).Cells(0), NoPadding: true}},
	}}
}

// cell is a state's sample, in its column, and its caption.
func cell(st state, w int) (sample layout.Col, caption layout.Label) {
	align := layout.AlignStart
	if st.fill {
		align = layout.AlignStretch
	}
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(w), NoPadding: true}, Align: align, Children: []layout.Node{st.node}},
		layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(w)}, Text: st.caption, Style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorMuted}, Truncate: true}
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
