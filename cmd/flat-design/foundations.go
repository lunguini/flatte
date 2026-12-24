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
		{"Accent and selection", []swatch{{"Accent", p.Accent, "the action color"}, {"AccentFill", p.Fill(), "behind a label"}, {"Focus", p.Focus, "focus ring"},
			{"RowTint", theme.Over(p.RowTint, p.Content), "row tint on content"}, {"RowEdge", p.RowEdge, "active selection edge"}}},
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
// of its tokens: the name, the value, the step drawn to scale, and its use;
// then the spacing rules the components keep to, each with live samples
// whose captions give the room the current density takes.
func shapePage(t *theme.Theme, pageW int, g bool) layout.Node {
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
		scale("Sizes", "The heights of rows, controls and bars, which larger text grows, and an icon's size.",
			bar("row", sz.Row, "list and tree rows"), bar("control", sz.Control, "buttons, fields"), bar("tab", sz.Tab, "tab strips"), bar("bar", sz.Bar, "pane headers, toolbars"),
			bar("header", sz.Header, "the window header"), bar("icon", sz.Icon, "icons in rows"),
			bar("menu-row", sz.MenuRow, "popover and menu rows"), bar("menu-inset", sz.MenuInset, "a popover's list inset"),
			bar("control-inset", sz.ControlInset, "a control's label from its sides"),
			bar("check", sz.Check, "a checkbox's or a radio's square"), bar("switch-width", sz.SwitchWidth, "a switch's track"),
			bar("switch-height", sz.SwitchHeight, "a switch's track height"),
			bar("card-inset", sz.CardInset, "a card's content from its edges"),
			bar("line", sz.Line, "a line of text, a chip")),
		scale("Radius and strokes", "Corners by the shape dial, and the lines' weights.",
			bar("radius-sm", r.Sm, "rows, tabs, badges"), bar("radius-md", r.Md, "controls"), bar("radius-lg", r.Lg, "popovers"),
			bar("divider", st.Divider, "separators"), bar("focus", st.Focus, "the focus ring")),
		spacingRules(t, pageW),
	)
}

// spacingRules are the rules every component's spacing keeps to, each
// over live samples (the spacing test measures them in a window at every
// density and look). The numbers are the current density's: room is the
// space above and below a line in a control, (control - body line) / 2.
func spacingRules(t *theme.Theme, w int) layout.Node {
	sz, step := t.Size, t.Space[1]
	room := (sz.Control - t.Type.Body.Line) / 2
	pt := func(v float64) string { return fmt.Sprintf("%gpt", v) }
	field := layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(defaultCellW)}, Value: "main.go"}
	area := layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(30), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Value: "First line\nsecond line"}
	toggle := func(kind layout.ToggleKind, label string) layout.Node {
		return layout.Toggle{Kind: kind, Label: label, Checked: true}
	}
	label := func(text string) layout.Node { // a step over its control
		return layout.Label{NodeBase: layout.NodeBase{PadBottom: 1}, Text: text, Style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorSecondary}}
	}
	card := kit.Section{Card: true, Children: []layout.Node{kit.Setting{Name: "A row"}.Layout(), kit.Setting{Name: "Another row"}.Layout()}}.Layout()
	rows := kit.Section{Card: true, Flush: true, Children: []layout.Node{
		kit.CardRow{Selected: true, Children: []layout.Node{layout.Label{Text: "Picked row"}}}.Layout(),
		kit.CardRow{Children: []layout.Node{layout.Label{Text: "Row"}}}.Layout(),
	}}.Layout()
	quiet := layout.Button{NodeBase: layout.NodeBase{Box: layout.Box{Bleed: layout.ControlInsetSize()}}, Label: "Later", Plain: true}
	action := kit.Action{Icon: layout.IconSearch, Tooltip: "Search", Bleed: true}.Layout()
	return section("sec:spacing-rules", "Spacing rules",
		"Every component keeps to these, on the 4pt grid, at every density; the numbers are this density's.",
		specimen("Boxed controls", fmt.Sprintf("A button's, a field's or a select's text stands control-inset (%s) in from its sides, centred in its height: %s above and below. A select's chevron has a slot of its own: control-inset from the label and from the edge, centred between them.",
			pt(sz.ControlInset), pt(room)), w,
			state{caption: "Button: " + pt(sz.ControlInset) + " sides", node: layout.Button{Label: "Commit", Default: true}},
			state{caption: "Field: " + pt(sz.ControlInset) + " sides", node: field},
			state{caption: "Chevron inset " + pt(sz.ControlInset), node: layout.Button{Label: "System", Chevron: layout.IconChevronDown}},
			state{caption: "Chip: a step, " + pt(step), node: kit.Chip{Text: "Open", Icon: layout.IconFile}.Layout()},
		),
		specimen("Text area", fmt.Sprintf("Its first line takes a single line's room (%s) from the top, as a field's does; its sides keep control-inset.", pt(room)), w,
			state{caption: "First line " + pt(room) + " down", w: 30, node: area},
		),
		specimen("Boxless controls", fmt.Sprintf("A checkbox, a radio or a switch has no side inset, so its glyph lines up with the text above and below it; its label is a step (%s) after the glyph.", pt(step)), w,
			state{caption: "Glyph on the caption's edge", w: 28, node: toggle(layout.ToggleCheckbox, "Checkbox")},
			state{caption: "Label a step after", w: 28, node: toggle(layout.ToggleRadio, "Radio")},
			state{caption: "As tall as its line", w: 28, node: toggle(layout.ToggleSwitch, "Switch")},
		),
		specimen("Bleeding controls", "A quiet button, an action or a toggle button has no box at rest, so its ink sits on the edge the text around it starts at; its hover, press and on fills reach out past it into the gutter (Box.Bleed). Between others in a bar or a track it keeps its inset.", w,
			state{caption: "Quiet button", node: quiet},
			state{caption: "Action", node: action},
			state{caption: "Toggle button", node: kit.ToggleButton{Label: "Aa", Tooltip: "Match case", On: true, Bleed: true}.Layout()},
		),
		specimen("Containers", fmt.Sprintf("A card's text lands the card inset (%s, two steps) from its sides: the card pads its rows a step and each row carries a step of its own. A picked row's fill stands menu-inset (%s) inside the card, its text the rest of the card inset inside the fill.",
			pt(sz.CardInset), pt(sz.MenuInset)), w,
			state{caption: "Rows: text at " + pt(sz.CardInset), w: 24, fill: true, node: card},
			state{caption: "Picked: " + pt(sz.MenuInset) + ", text at " + pt(sz.CardInset), w: 24, fill: true, node: rows},
		),
		specimen("Rhythm", fmt.Sprintf("One step (%s) between a label and its control, and between a row of samples and their captions. Items side by side share a centre line on their controls; a label hangs over a control and a message under it without moving it; captions share one line.", pt(step)), w,
			state{caption: "Label, a step, field", w: 28, above: label("Branch name"), node: field},
			state{caption: "Label, a step, switch", w: 28, above: label("Autosave"), node: toggle(layout.ToggleSwitch, "On")},
		),
	)
}

// iconNames are layout's icons' names, from IconChevronRight (1) on, in
// their order.
var iconNames = []string{"ChevronRight", "DisclosureClosed", "DisclosureOpen", "Dot", "Circle", "Blank", "Check", "Close", "Plus", "Minus",
	"Search", "Gear", "Info", "Warning", "Error", "ArrowUp", "ArrowDown", "ArrowLeft", "ArrowRight", "ChevronLeft", "ChevronUp", "ChevronDown",
	"Ellipsis", "Folder", "File", "Play", "Pause", "Previous", "Next", "Shuffle", "Repeat", "Speaker", "Home", "Heart", "HeartOutline", "Clock",
	"Equalizer", "Library", "RepeatOne", "Terminal", "PanelBottom", "SidebarLeft", "SidebarRight", "Sparkle", "Branch", "Reset", "Markdown", "Go",
	"JavaScript", "TypeScript", "Python", "Rust", "Braces", "Sliders", "Image", "Containers", "Hammer", "Certificate", "Book", "Git", "Text",
	"Outline", "Asterisk", "LightBulb", "ReplaceAll", "Hexagon", "Puzzle", "Folders", "FolderClosed", "FolderOpen",
	"Vue", "Svelte", "Astro", "React", "Code", "Hash", "Database", "Cup", "Kotlin", "C", "CPP", "CSharp", "Gem", "PHP", "Swift", "Lock", "Key", "Font", "Flask", "ExpandAll", "CollapseAll", "Target"}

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
