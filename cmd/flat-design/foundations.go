package main

import (
	"fmt"
	"image/color"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/theme"
)

// swatch is a named palette color, with what it is for (a row's tooltip).
type swatch struct {
	name  string
	c     color.NRGBA
	about string
}

// swatchGroup is a palette's colors of one kind.
type swatchGroup struct {
	title    string
	swatches []swatch
}

func swatches(p *theme.Palette) []swatchGroup {
	y := p.Syntax
	return []swatchGroup{
		{"Surfaces", []swatch{{"Canvas", p.Canvas, "window ground"}, {"Chrome", p.Chrome, "headers, sidebars"}, {"Content", p.Content, "where work is read"},
			{"Field", p.Field, "inputs"}, {"Raised", p.Raised, "popovers"}}},
		{"Text", []swatch{{"Text", p.Text, "body"}, {"TextSecondary", p.TextSecondary, "paths, metadata"}, {"TextMuted", p.TextMuted, "captions, gutters"}}},
		{"Accent and selection", []swatch{{"Accent", p.Accent, "the action color"}, {"Focus", p.Focus, "focus ring"},
			{"SelectionActive", p.SelectionActive, "selected row, focused"}, {"SelectionInactive", p.SelectionInactive, "selected row"}}},
		{"Lines", []swatch{{"Divider", p.Divider, "separators"}, {"ControlBorder", p.ControlBorder, "field outlines"}}},
		{"Status", []swatch{{"Info", p.Info, "working"}, {"Success", p.Success, "ready, added"}, {"Warning", p.Warning, "needs you"}, {"Danger", p.Danger, "error, removed"}}},
		{"Diff", []swatch{{"Diff.Add", p.Diff.Add, "added line"}, {"Diff.Del", p.Diff.Del, "removed line"}}},
		{"Syntax", []swatch{
			{"Keyword", y.Keyword, "language keywords"}, {"Control", y.Control, "control flow"}, {"Type", y.Type, "types and constructors"},
			{"Function", y.Func, "function declarations"}, {"Method", y.Method, "methods and calls"}, {"Variable", y.Variable, "variables"},
			{"Parameter", y.Parameter, "parameters"}, {"Property", y.Property, "fields and properties"}, {"Builtin", y.Builtin, "built-in names"},
			{"Constant", y.Constant, "constants"}, {"Number", y.Number, "numbers"}, {"String", y.String, "strings"},
			{"Escape", y.Escape, "escapes and regular expressions"}, {"Comment", y.Comment, "comments"}, {"DocComment", y.DocComment, "documentation comments"},
			{"Operator", y.Operator, "operators"}, {"Punctuation", y.Punctuation, "punctuation"}, {"Tag", y.Tag, "markup tags"},
			{"Attribute", y.Attribute, "markup attributes"}, {"Preprocessor", y.Preprocessor, "preprocessor directives"}, {"Annotation", y.Annotation, "annotations and decorators"},
			{"Heading", y.Heading, "markup headings"}, {"Link", y.Link, "links"},
		}},
	}
}

// colorsPage shows both palettes side by side, each a table of its colors
// by group on its own Content surface, in its own text colors, whichever
// appearance the host is in: a swatch, the name, the value and the
// contrast on Content. A row's tooltip says what the color is for.
func colorsPage(t *theme.Theme, g bool) layout.Node {
	col := func(name string, p *theme.Palette) layout.Node {
		ink := func(c color.NRGBA) layout.TextStyle { return layout.TextStyle{Fg: c} }
		caption := func(s string, top int) layout.Node {
			return layout.Label{NodeBase: layout.NodeBase{PadTop: top}, Text: s, Style: layout.TextStyle{Role: layout.TextCaption, Fg: p.TextMuted}}
		}
		row := func(s swatch) layout.Node {
			chip := layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(4), Box: layout.Box{Background: s.c, Round: true}}, Text: "    "}
			if g {
				chip.W = layout.Points(28)
			}
			ratio := ""
			if s.c.A == 0xff {
				ratio = fmt.Sprintf("%4.1f:1", theme.Contrast(s.c, p.Content))
			}
			return layout.Row{NodeBase: layout.NodeBase{H: layout.Fixed(1), Gap: 1, Tooltip: s.about}, Children: []layout.Node{
				chip,
				layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: s.name, Style: ink(p.Text), Truncate: true},
				layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(9)}, Text: hex(s.c), Style: ink(p.TextSecondary)},
				layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(6)}, Text: ratio, Style: ink(p.TextMuted)},
			}}
		}
		head := layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: name, Style: layout.TextStyle{Role: layout.TextStrong, Fg: p.Text}},
			layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(9)}, Text: "Value", Style: layout.TextStyle{Role: layout.TextCaption, Fg: p.TextMuted}},
			layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(6)}, Text: "Ratio", Style: layout.TextStyle{Role: layout.TextCaption, Fg: p.TextMuted}},
		}}
		rows := []layout.Node{head}
		for i, grp := range swatches(p) {
			top := 1
			if i == 0 {
				top = 0
			}
			rows = append(rows, caption(grp.title, top))
			for _, s := range grp.swatches {
				rows = append(rows, row(s))
			}
		}
		return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PadLeft: 2, PadRight: 2, PadTop: 1, PadBottom: 1, Gap: 0, Box: layout.Box{Background: p.Content, Round: true}}, Children: rows}
	}
	return page("Colors", "Both palettes, each on its own Content. Body text needs 4.5:1 there; comments and punctuation 3:1. Point at a row for what the color is for.",
		layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), Gap: 2}, Children: []layout.Node{col("Light", &t.Light), col("Dark", &t.Dark)}})
}

func hex(c color.NRGBA) string {
	if c.A == 0xff {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// typePage is the type scale as a table: each role's name, size over
// line height, weight, and a sample set in it.
func typePage(t *theme.Theme) layout.Node {
	meta := func(s string) layout.Node { return text(s, layout.TextMeta, layout.ColorDefault) }
	sample := func(role layout.TextRole, name string, spec theme.TextSpec, s string) []layout.Node {
		return []layout.Node{
			text(name, layout.TextCode, layout.ColorDefault),
			meta(fmt.Sprintf("%g / %g", spec.Size, spec.Line)),
			meta(fmt.Sprint(spec.Weight)),
			text(s, role, layout.ColorDefault),
		}
	}
	ts := t.Type
	return page("Type", "One scale for every app. A terminal keeps one size and shows the scale by weight, case and color.",
		table([]int{14, 10, 7, 0}, []string{"Role", "Size / line", "Weight", "Sample"},
			sample(layout.TextPageTitle, "page-title", ts.PageTitle, "Settings"),
			sample(layout.TextTitle, "title", ts.Title, "No agent sessions"),
			sample(layout.TextStrong, "body-strong", theme.TextSpec{Size: ts.Body.Size, Line: ts.Body.Line, Weight: 600}, "changes.go"),
			sample(layout.TextBody, "body", ts.Body, "Run claude in a terminal to see its sessions here."),
			sample(layout.TextMeta, "meta", ts.Meta, "internal/app · 2 files changed"),
			sample(layout.TextCaption, "caption", ts.Caption, "Files"),
		))
}

// shapePage is the spacing, size, radius and stroke scales, each a table
// of its tokens: the name, the value, the step drawn to scale, and its use.
func shapePage(t *theme.Theme, g bool) layout.Node {
	bar := func(name string, pts float64, about string) []layout.Node {
		w := layout.Fixed(max(int(pts/4), 1))
		if g {
			w = layout.Points(int(pts))
		}
		return []layout.Node{
			text(name, layout.TextCode, layout.ColorDefault),
			text(fmt.Sprintf("%gpt", pts), layout.TextMeta, layout.ColorDefault),
			layout.Col{NodeBase: layout.NodeBase{W: w, H: layout.Fixed(1), Box: layout.Box{Fill: layout.FillAccent, Round: true}}},
			text(about, layout.TextMeta, layout.ColorDefault),
		}
	}
	widths, head := []int{13, 7, 14, 0}, []string{"Token", "Value", "Scale", "Use"}
	sp, sz, r, st := t.Space, t.Size, t.Radius, t.Stroke
	scale := func(title, about string, rows ...[]layout.Node) layout.Node {
		return section("", title, about, table(widths, head, rows...))
	}
	return page("Space & shape", "Every gap, inset, height and corner comes from these steps; a terminal reads them as whole cells.",
		scale("Spacing", "Gaps and insets, from an icon's to a page's margins.",
			bar("space-1", sp[0], "icon to label"), bar("space-2", sp[1], "items in a row"), bar("space-3", sp[2], "pane inset"),
			bar("space-4", sp[3], "groups in a pane"), bar("space-5", sp[4], "sections"), bar("space-6", sp[5], "page margins")),
		scale("Sizes", "The heights of rows, controls and bars, and an icon's size.",
			bar("row", sz.Row, "list, tree and tab rows"), bar("control", sz.Control, "buttons, fields"), bar("bar", sz.Bar, "pane headers, tab strips"),
			bar("header", sz.Header, "the window header"), bar("icon", sz.Icon, "icons in rows"),
			bar("menu-row", sz.MenuRow, "popover and menu rows"), bar("menu-inset", sz.MenuInset, "a popover's list inset"),
			bar("control-inset", sz.ControlInset, "a control's label from its sides")),
		scale("Radius and strokes", "Corners by the shape dial, and the lines' weights.",
			bar("radius-sm", r.Sm, "rows, tabs, badges"), bar("radius-md", r.Md, "controls"), bar("radius-lg", r.Lg, "popovers"),
			bar("divider", st.Divider, "separators"), bar("focus", st.Focus, "the focus ring")),
	)
}

// iconNames are layout's icons' names, from IconChevronRight (1) on, in
// their order.
var iconNames = []string{"ChevronRight", "DisclosureClosed", "DisclosureOpen", "Dot", "Circle", "Blank", "Check", "Close", "Plus", "Minus",
	"Search", "Gear", "Info", "Warning", "Error", "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "ChevronLeft", "ChevronUp", "ChevronDown",
	"Ellipsis", "Folder", "File", "Play", "Pause", "Previous", "Next", "Shuffle", "Repeat", "Speaker", "Home", "Heart", "HeartOutline", "Clock",
	"Equalizer", "Library", "RepeatOne", "Terminal", "PanelBottom", "SidebarLeft", "SidebarRight", "Sparkle", "Branch", "Reset", "Markdown", "Go",
	"JavaScript", "TypeScript", "Python", "Rust", "Braces", "Sliders", "Image", "Containers", "Hammer", "Certificate", "Book", "Git", "Text",
	"Outline", "Asterisk", "LightBulb", "ReplaceAll", "Hexagon", "Puzzle", "Folders"}

// iconsPage is every icon (kit.Icon: its shape in a window, its glyph in
// a terminal) with its name, in a grid.
func iconsPage(w int) layout.Node {
	states := make([]state, 0, len(iconNames))
	for i, name := range iconNames {
		states = append(states, state{caption: name, w: 16, node: kit.Icon(layout.IconName(i+1), layout.ColorDefault)})
	}
	return page("Icons", "One set for rows, tabs and buttons: each a shape in a window and a glyph in a terminal, at the density's icon size.",
		specimen("All icons", "layout.Icon names; kit.Icon sets one at a row's size and color.", w, states...))
}
