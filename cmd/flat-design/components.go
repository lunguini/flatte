package main

import (
	"strconv"

	"github.com/lunguini/flatte/flatui"
	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// componentsPage is every flatui/kit component and control, each on a
// specimen card in its states, in five sections. The first sample of a
// card is often live (an ID'd control in State): it clicks, types and
// takes focus; the others are pinned in one state each.
func componentsPage(s *State, w int) layout.Node {
	kids := []layout.Node{page("Components",
		"Every flatui/kit component and control, in each of its states, built from the theme's roles, sizes and radii. Hover and press are live; Tab moves focus.",
		actionsSection(s, w), inputsSection(s, w), collectionsSection(s, w), structureSection(s, w), feedbackSection(s, w))}
	if s.popover {
		kids = append(kids, kit.Popover{ID: idPopover, Anchor: idOpen, Width: layout.Fixed(36), Rows: []kit.ListRow{
			{Icon: layout.IconFile, Title: "main.go", Meta: "cmd/flat-design", Selected: true, Active: true},
			{Icon: layout.IconFile, Title: "theme.go", Meta: "theme"},
			{Icon: layout.IconFile, Title: "kit.go", Meta: "flatui/kit"},
		}, Footer: "Return opens the file."}.Layout())
	}
	return layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Children: kids}
}

func actionsSection(s *State, w int) layout.Node {
	f := func(id string) bool { return s.focus == id }
	button := func(id, label string, primary, quiet bool) layout.Button {
		b := layout.Button{NodeBase: layout.NodeBase{ID: id}, Label: label, Default: primary, Plain: quiet, Focused: f(id)}
		if quiet { // no bezel at rest: its label on the caption's edge
			b.Box.Bleed = layout.ControlInsetSize()
		}
		return b
	}
	disabled := func(b layout.Button) layout.Node { b.ID, b.Disabled, b.Focused = "", true, false; return b }
	focused := func(b layout.Button) layout.Node { b.ID, b.Focused = "", true; return b }
	danger := button("danger", "Delete branch", false, false)
	danger.Style = layout.TextStyle{Color: layout.ColorDanger}
	icon := layout.Button{NodeBase: layout.NodeBase{ID: "icon", Tooltip: "Search"}, Icon: layout.IconSearch, Label: "search", Focused: f("icon")}
	toggle := func(id, label, tip string, on, focus bool) layout.Node {
		return kit.ToggleButton{ID: id, Label: label, Tooltip: tip, On: on, Focused: focus, Bleed: true}.Layout()
	}
	return section("sec:actions", "Actions", "Controls that start something, from a window's main action to an icon in a row.",
		specimen("Button", "Starts an action: one primary per view, secondary for the rest, quiet in bars, danger to destroy.", w,
			state{caption: "Primary", node: button("primary", "Commit", true, false)},
			state{caption: "Secondary", node: button("secondary", "Discard", false, false)},
			state{caption: "Quiet", node: button("quiet", "Later", false, true)},
			state{caption: "Danger", node: danger},
			state{caption: "Icon", node: icon},
			state{caption: "Focused", node: focused(button("", "Commit", true, false))},
			state{caption: "Disabled primary", node: disabled(button("", "Commit", true, false))},
			state{caption: "Disabled secondary", node: disabled(button("", "Discard", false, false))},
			state{caption: "Disabled quiet", node: disabled(button("", "Later", false, true))},
		),
		specimen("Toggle button", "A button that stays on: a search option, a view mode.", w,
			state{caption: "Match case (live)", node: toggle(idCase, "Aa", "Match case", s.matchCase, f(idCase))},
			state{caption: "Whole words (live)", node: toggle(idWords, "W", "Whole words", s.words, f(idWords))},
			state{caption: "Off", node: toggle("", ".*", "Regular expression", false, false)},
			state{caption: "On", node: toggle("", ".*", "Regular expression", true, false)},
			state{caption: "Focused", node: toggle("", ".*", "Regular expression", false, true)},
		),
		specimen("Action", "An icon alone, in a row or a header: its name is the tooltip.", w,
			state{caption: "Secondary", node: kit.Action{ID: "act:reveal", Icon: layout.IconSearch, Tooltip: "Reveal", Bleed: true}.Layout()},
			state{caption: "Close", node: kit.Action{ID: "act:close", Icon: layout.IconClose, Tooltip: "Close", Bleed: true}.Layout()},
			state{caption: "Accent", node: kit.Action{ID: "act:pin", Icon: layout.IconHeart, Tooltip: "Keep", Color: layout.ColorAccent, Bleed: true}.Layout()},
			state{caption: "Danger", node: kit.Action{ID: "act:delete", Icon: layout.IconError, Tooltip: "Delete", Color: layout.ColorDanger, Bleed: true}.Layout()},
		),
		specimen("Chip", "A small token to click: a suggestion, a filter, a quick action.", w,
			state{caption: "Neutral, icon", node: kit.Chip{ID: "chip:open", Text: "Open", Icon: layout.IconFile}.Layout()},
			state{caption: "Accent", node: kit.Chip{ID: "chip:new", Text: "New", Tone: kit.ToneAccent}.Layout()},
			state{caption: "Info", node: kit.Chip{ID: "chip:docs", Text: "Docs", Tone: kit.ToneInfo}.Layout()},
			state{caption: "Success", node: kit.Chip{ID: "chip:merge", Text: "Merge", Tone: kit.ToneSuccess}.Layout()},
			state{caption: "Warning", node: kit.Chip{ID: "chip:retry", Text: "Retry", Tone: kit.ToneWarning}.Layout()},
			state{caption: "Danger", node: kit.Chip{ID: "chip:stop", Text: "Stop", Tone: kit.ToneDanger}.Layout()},
		),
		specimen("Keys", "A shortcut: a key cap per chord.", w,
			state{caption: "One chord", node: kit.Keys{Chords: []string{"⌘K"}}.Layout()},
			state{caption: "A sequence", node: kit.Keys{Chords: []string{"⌘K", "⌘S"}}.Layout()},
			state{caption: "Disabled", node: kit.Keys{Chords: []string{"⌥F12"}, Disabled: true}.Layout()},
		),
	)
}

func inputsSection(s *State, w int) layout.Node {
	f := func(id string) bool { return s.focus == id }
	field := func(value string) layout.Input {
		return layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(defaultCellW)}, Value: value}
	}
	sel := field("flatui/kit")
	sel.SelStart, sel.SelEnd = 7, 10
	clear := field("theme")
	clear.Clearable = true
	trailing := field("README")
	trailing.Trailing = []layout.Node{kit.Keys{Chords: []string{"⌘P"}}.Layout()}
	empty := field("")
	empty.Placeholder = "Search"
	invalid := layout.Label{NodeBase: layout.NodeBase{PadTop: 1}, Text: "No spaces in a name.", Style: layout.TextStyle{Role: layout.TextMeta, Color: layout.ColorDanger}}
	area := func(value, placeholder string) layout.Node {
		return layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(36), H: layout.Fixed(3)}, Multiline: true, Wrap: true, Value: value, Placeholder: placeholder}
	}
	query := s.query.Layout(idQuery, f(idQuery))
	query.W, query.Placeholder = layout.Fixed(26), "Go to file…"
	notes := s.notes.Layout(idNotes, f(idNotes))
	notes.W, notes.H = layout.Fixed(36), layout.Fixed(3)
	toggle := func(id, label string, kind layout.ToggleKind, on, disabled, focused bool) layout.Node {
		return layout.Toggle{NodeBase: layout.NodeBase{ID: id}, Kind: kind, Label: label, Checked: on, Disabled: disabled, Focused: focused}
	}
	toggleStates := func(kind layout.ToggleKind, label string) []state {
		return []state{
			{caption: "Off", node: toggle("", label, kind, false, false, false)},
			{caption: "On", node: toggle("", label, kind, true, false, false)},
			{caption: "Focused", node: toggle("", label, kind, true, false, true)},
			{caption: "Disabled off", node: toggle("", label, kind, false, true, false)},
			{caption: "Disabled on", node: toggle("", label, kind, true, true, false)},
		}
	}
	radios := make([]layout.Node, 3)
	for i, name := range []string{"Light", "Dark", "System"} {
		id := idRadio + strconv.Itoa(i)
		radios[i] = toggle(id, name, layout.ToggleRadio, s.radio == i, false, f(id))
	}
	slider := func(id string, set layout.Slider) layout.Node {
		set.NodeBase = layout.NodeBase{ID: id, W: layout.Fixed(defaultCellW)}
		return set
	}
	return section("sec:inputs", "Inputs", "Controls that take a value: text, a choice, on or off, an amount.",
		specimen("Text field", "One line of text (flatui.TextField): its Handle types, selects, moves by word and line, cuts, copies, pastes and undoes, with the platform's keys.", w,
			state{caption: "Live: click and type", w: 26, node: query},
			state{caption: "Placeholder", node: empty},
			state{caption: "Filled", node: field("main.go")},
			state{caption: "Selection", node: sel},
			state{caption: "Clearable", node: clear},
			state{caption: "Trailing keys", node: trailing},
			state{caption: "Error (app's message)", w: 22, node: field("main go"), below: invalid},
		),
		specimen("Text area", "Several lines, soft-wrapped (flatui.Textarea).", w,
			state{caption: "Live: click and type", w: 36, node: notes},
			state{caption: "Placeholder", w: 36, node: area("", "Describe the change…")},
		),
		specimen("Select", "A choice among names, in a menu (flatui.Select).", w,
			state{caption: "Live: click to choose", w: 22, node: s.dropdown.Layout(idSelect, f(idSelect))},
		),
		specimen("Checkbox", "An option on or off, among others that stand alone.", w,
			append([]state{
				{caption: "Live", node: toggle("check:format", "Format on save", layout.ToggleCheckbox, s.format, false, f("check:format"))},
				{caption: "Live", node: toggle("check:trim", "Trim whitespace", layout.ToggleCheckbox, s.trim, false, f("check:trim"))},
			}, toggleStates(layout.ToggleCheckbox, "Option")...)...,
		),
		specimen("Radio", "One choice of a few, all in view; ← → move it.", w,
			append([]state{{caption: "Live group", w: 38, node: layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Children: radios}}},
				toggleStates(layout.ToggleRadio, "Choice")...)...,
		),
		specimen("Switch", "A setting that applies at once.", w,
			append([]state{{caption: "Live", node: toggle("switch:autosave", "Autosave", layout.ToggleSwitch, s.autosave, false, f("switch:autosave"))}},
				toggleStates(layout.ToggleSwitch, "Setting")...)...,
		),
		specimen("Slider", "An amount in a range, free or in stops; ← → step it.", w,
			state{caption: "Live: drag or ← →", node: slider(idVolume, layout.Slider{Value: s.volume, Focused: f(idVolume)})},
			state{caption: "Minimum", node: slider("", layout.Slider{Value: 0})},
			state{caption: "Middle", node: slider("", layout.Slider{Value: 0.5})},
			state{caption: "Maximum", node: slider("", layout.Slider{Value: 1})},
			state{caption: "5 stops, first", node: slider("", layout.Slider{Value: 0, Steps: 5})},
			state{caption: "5 stops, third", node: slider("", layout.Slider{Value: 0.5, Steps: 5})},
			state{caption: "Focused", node: slider("", layout.Slider{Value: 0.25, Steps: 5, Focused: true})},
			state{caption: "Disabled", node: slider("", layout.Slider{Value: 0.5, Steps: 5, Disabled: true})},
		),
		specimen("Segmented", "One of a few choices side by side; a menu when they do not fit (as the toolbar's).", w,
			state{caption: "Live", w: 30, node: kit.Segmented{ID: idChoice, Options: []string{"Tabs", "2 spaces", "4 spaces"}, Selected: s.choice, Focused: f(idChoice)}.Layout()},
			state{caption: "Focused", w: 22, node: kit.Segmented{Options: []string{"List", "Grid"}, Selected: 1, Focused: true}.Layout()},
			state{caption: "Too narrow: a menu", w: 12, node: kit.Segmented{ID: "seg:narrow", Options: []string{"Compact", "Regular", "Comfortable"}, Selected: 1}.Layout()},
		),
	)
}

func collectionsSection(s *State, w int) layout.Node {
	files := []string{"main.go", "theme.go", "kit.go", "README.md"}
	live := make([]layout.Node, len(files))
	for i, name := range files {
		var trailing []layout.Node
		if i == 1 {
			trailing = []layout.Node{kit.Badge{Text: "M", Tone: kit.ToneWarning}.Layout()}
		}
		live[i] = kit.ListRow{ID: rowPrefix + strconv.Itoa(i), Icon: layout.IconFile, Title: name, Meta: "cmd/flat-design", Selected: i == s.row, Active: true, Trailing: trailing, Bleed: true}.Layout()
	}
	row := func(r kit.ListRow) layout.Node {
		if r.Icon == layout.IconNone {
			r.Icon = layout.IconFile
		}
		if r.Title == "" {
			r.Title = "main.go"
		}
		r.Bleed = true // in a card's column: its icon on the caption's edge
		return bleedRoom(r.Layout())
	}
	const rowW = 30
	rowState := func(caption string, r kit.ListRow) state {
		return state{caption: caption, w: rowW, fill: true, node: row(r)}
	}
	var pages flatui.Paginator
	pages.SetTotal(48)
	pages.SetPageSize(10)
	pages.SelectPage(1)
	return section("sec:collections", "Collections", "Rows of things to pick: lists, trees, tables and cards.",
		specimen("List row", "A row in a list or a menu: an icon, a title, its details and trailing marks.", w,
			state{caption: "Live: click a row", w: 44, fill: true, node: bleedRoom(layout.Col{Children: live})},
			rowState("Rest", kit.ListRow{}),
			rowState("Selected", kit.ListRow{Selected: true, Active: true}),
			rowState("Selected, list not focused", kit.ListRow{Selected: true}),
			rowState("Disabled", kit.ListRow{Disabled: true}),
			rowState("Meta", kit.ListRow{Meta: "cmd/flat-design"}),
			rowState("Detail", kit.ListRow{Title: "select.go", Detail: "flatui"}),
			rowState("Trailing badge", kit.ListRow{Trailing: []layout.Node{kit.Badge{Text: "3", Tone: kit.ToneAccent}.Layout()}}),
			rowState("Code", kit.ListRow{Icon: layout.IconGo, Title: "func View(s *State)", Code: true}),
		),
		specimen("Divider", "Splits a list into groups, under a caption or none.", w,
			state{caption: "Titled", w: rowW, fill: true, node: kit.Divider{Title: "Other"}.Layout()},
			state{caption: "Plain", w: rowW, fill: true, node: kit.Divider{}.Layout()},
		),
		specimen("Tree", "Rows that nest (flatui.Tree): disclosure marks open and close a folder.", w,
			state{caption: "Open, closed, leaves", w: rowW, fill: true, node: bleedRoom(layout.Col{Children: []layout.Node{
				kit.ListRow{Icon: layout.IconFolder, Title: "flatui", Disclosure: kit.DisclosureOpen, Bleed: true}.Layout(),
				kit.ListRow{Icon: layout.IconFolder, Title: "kit", Disclosure: kit.DisclosureClosed, Indent: 1, Bleed: true}.Layout(),
				kit.ListRow{Icon: layout.IconGo, Title: "select.go", Disclosure: kit.DisclosureLeaf, Indent: 1, Selected: true, Active: true, Bleed: true}.Layout(),
				kit.ListRow{Icon: layout.IconGo, Title: "table.go", Disclosure: kit.DisclosureLeaf, Indent: 1, Bleed: true}.Layout(),
			}})},
		),
		specimen("Table", "Aligned columns under a header (flatui.Table).", w,
			state{caption: "Header and rows", w: 34, fill: true, node: galleryTable()},
		),
		specimen("Card rows", "A card of rows to pick, as a list of sessions is.", w,
			state{caption: "Selected, rest", w: 40, fill: true, node: kit.Section{Card: true, Flush: true, Children: []layout.Node{
				kit.CardRow{ID: "card:0", Selected: true, Active: true, Children: []layout.Node{layout.Label{Text: "port the terminal tabs", Style: layout.TextStyle{Role: layout.TextStrong}}, layout.Label{Text: "Running the app tests", Style: layout.TextStyle{Role: layout.TextMeta}}}}.Layout(),
				kit.CardRow{ID: "card:1", Children: []layout.Node{layout.Label{Text: "fix the split bug", Style: layout.TextStyle{Role: layout.TextStrong}}, layout.Label{Text: "Editing splitdrag.go", Style: layout.TextStyle{Role: layout.TextMeta}}}}.Layout(),
			}}.Layout()},
			state{caption: "Selected, list not focused", w: 40, fill: true, node: kit.Section{Card: true, Flush: true, Children: []layout.Node{
				kit.CardRow{ID: "card:2", Selected: true, Children: []layout.Node{layout.Label{Text: "review the gallery", Style: layout.TextStyle{Role: layout.TextStrong}}, layout.Label{Text: "Waiting", Style: layout.TextStyle{Role: layout.TextMeta}}}}.Layout(),
			}}.Layout()},
		),
		specimen("Paginator", "Where a paged list is (flatui.Paginator).", w,
			state{caption: "Page 2 of 5", node: layout.Label{Text: pages.View(), Style: layout.TextStyle{Color: layout.ColorSecondary}}},
		),
	)
}

func structureSection(s *State, w int) layout.Node {
	f := func(id string) bool { return s.focus == id }
	tabs := []kit.Tab{{ID: tabPrefix + "0", Label: "main.go"}, {ID: tabPrefix + "1", Label: "theme.go", Modified: true}, {ID: tabPrefix + "2", Label: "kit.go"}}
	still := []kit.Tab{{Label: "main.go"}, {Label: "theme.go", Modified: true}}
	closable := []kit.Tab{{Label: "main.go", Close: "close:0"}, {Label: "theme.go", Close: "close:1"}}
	icons := []kit.Tab{{Label: "main.go", Icon: layout.IconGo}, {Label: "README.md", Icon: layout.IconMarkdown}}
	const stripW = 40
	strip := func(caption string, t kit.Tabs) state {
		return state{caption: caption, w: stripW, fill: true, node: t.Layout()}
	}
	header := func(h kit.PaneHeader) layout.Node {
		h.Title, h.Meta = "Changes", "4 files"
		h.Actions = []layout.Node{kit.Action{Icon: layout.IconRepeat, Glyph: "↻", Tooltip: "Refresh"}.Layout()}
		return h.Layout()
	}
	settings := kit.Section{Title: "Editor", Card: true, Children: []layout.Node{
		kit.Setting{ID: "set:wrap", Name: "Wrap lines", Description: "Soft-wrap lines longer than the pane.",
			Control: layout.Toggle{NodeBase: layout.NodeBase{ID: idWrap}, Kind: layout.ToggleSwitch, Checked: s.wrap, Focused: f(idWrap)}}.Layout(),
		kit.Setting{ID: "set:indent", Name: "Indent with", Modified: s.indent != 1, NameTip: "Changed from 2 spaces",
			Control: kit.Segmented{ID: idIndent, Options: []string{"Tabs", "2 spaces", "4 spaces"}, Selected: s.indent, Focused: f(idIndent)}.Layout()}.Layout(),
		kit.Setting{ID: "set:font", Name: "Font", Control: fontField(s)}.Layout(),
		kit.Setting{ID: "set:reset", Control: layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Children: []layout.Node{
			layout.Button{NodeBase: layout.NodeBase{ID: "reset"}, Label: "Reset…"},
			layout.Button{NodeBase: layout.NodeBase{ID: "defaults"}, Label: "Defaults", Plain: true},
		}}}.Layout(),
	}}
	plain := func(name string) layout.Node {
		return kit.Setting{Name: name, Control: layout.Toggle{Kind: layout.ToggleSwitch, Checked: true}}.Layout()
	}
	return section("sec:structure", "Structure", "The frame an app is built in: tabs, pane headers, sections, settings and rules.",
		specimen("Tabs", "Open documents or views; the active one stands on its pane.", w,
			strip("Live: click a tab", kit.Tabs{Tabs: tabs, Active: s.tab}),
			strip("Pane without focus", kit.Tabs{Tabs: still, Unfocused: true}),
			strip("Closable", kit.Tabs{Tabs: closable}),
			strip("Icons", kit.Tabs{Tabs: icons}),
		),
		specimen("Pane header", "A pane's title, a count and its actions.", w,
			state{caption: "Rest", w: 34, fill: true, node: header(kit.PaneHeader{})},
			state{caption: "Pane has focus", w: 34, fill: true, node: header(kit.PaneHeader{Active: true})},
			state{caption: "Bare, on the pane", w: 34, fill: true, node: header(kit.PaneHeader{Bare: true})},
		),
		specimen("Section", "A group under a caption, plain or on a card.", w,
			state{caption: "Under a caption", w: 34, fill: true, node: kit.Section{Title: "Files", Children: []layout.Node{plain("Show hidden"), plain("Follow links")}}.Layout()},
			state{caption: "On a card", w: 34, fill: true, node: kit.Section{Title: "Files", Card: true, Children: []layout.Node{plain("Show hidden"), plain("Follow links")}}.Layout()},
		),
		specimen("Setting", "A named control in a form: a description, a changed mark and its reset.", w,
			state{caption: "Live form", w: 64, fill: true, node: settings.Layout()},
			state{caption: "Modified, with reset", w: 40, fill: true, node: kit.Section{Card: true, Gutter: true, Children: []layout.Node{
				kit.Setting{Name: "Tab size", Modified: true, Control: kit.Segmented{Options: []string{"2", "4", "8"}, Selected: 2}.Layout(), Reset: kit.ResetAction("set:reset:tabs", "Reset to 4")}.Layout(),
			}}.Layout()},
			state{caption: "Stacked", w: 30, fill: true, node: kit.Section{Card: true, Children: []layout.Node{
				kit.Setting{Name: "Font", Description: "The editor's typeface.", Stacked: true, Control: layout.Input{NodeBase: layout.NodeBase{W: layout.Fixed(20)}, Value: "Menlo"}}.Layout(),
			}}.Layout()},
		),
		specimen("Rule", "A line between parts: a hairline, or a rule.", w,
			state{caption: "Hairline", w: 30, node: layout.Rule{NodeBase: layout.NodeBase{W: layout.Fixed(30)}, Hairline: true}},
			state{caption: "Rule", w: 30, node: layout.Rule{NodeBase: layout.NodeBase{W: layout.Fixed(30)}}},
		),
	)
}

// fontField is the settings form's live Font field.
func fontField(s *State) layout.Node {
	in := s.font.Layout(idFont, s.focus == idFont)
	in.W = layout.Fixed(20)
	return in
}

func feedbackSection(s *State, w int) layout.Node {
	badge := func(caption, label string, tone kit.Tone) state {
		return state{caption: caption, w: 12, node: kit.Badge{Text: label, Tone: tone}.Layout()}
	}
	progress := func(pct float64) layout.Node {
		p := flatui.NewProgress(defaultCellW)
		p.SetPercent(pct)
		return p.Layout()
	}
	meter := func(v float64) layout.Node {
		return layout.Meter{NodeBase: layout.NodeBase{W: layout.Fixed(defaultCellW)}, Value: v}
	}
	spin := func(frames []string) layout.Node {
		sp := flatui.NewSpinner(frames)
		return layout.Row{NodeBase: layout.NodeBase{Gap: 1}, Children: []layout.Node{
			layout.Label{Text: sp.View(), Style: layout.TextStyle{Color: layout.ColorAccent}},
			layout.Label{Text: "Indexing…", Style: layout.TextStyle{Color: layout.ColorSecondary}},
		}}
	}
	bar := func(offset, total int) layout.Node {
		return layout.Row{NodeBase: layout.NodeBase{H: layout.Fixed(4), W: layout.Fixed(14)}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: "line " + strconv.Itoa(offset+1) + "\n…\n…\n…", Style: layout.TextStyle{Color: layout.ColorMuted}},
			layout.ScrollBar{NodeBase: layout.NodeBase{H: layout.Grow(1)}, Offset: offset, Visible: 4, Total: total},
		}}
	}
	empty := func(inline bool) layout.Node {
		e := kit.EmptyState{Icon: layout.IconFolder, Title: "No folder open", Hint: "Open a folder to browse its files.", Inline: inline}
		if !inline {
			e.Actions = []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "openFolder"}, Label: "Open Folder…", Default: true}}
			return layout.Col{NodeBase: layout.NodeBase{H: layout.Fixed(9), Box: layout.Box{Fill: layout.FillContent, Round: true}}, Children: []layout.Node{e.Layout()}}
		}
		return e.Layout()
	}
	return section("sec:feedback", "Feedback", "What an app says back: status, progress, emptiness and overlays.",
		specimen("Badge", "A short status on its tone's tint: a count, a state.", w,
			badge("Neutral", "idle", kit.ToneNeutral), badge("Accent", "3", kit.ToneAccent), badge("Info", "working", kit.ToneInfo),
			badge("Success", "ready", kit.ToneSuccess), badge("Warning", "needs you", kit.ToneWarning), badge("Danger", "failed", kit.ToneDanger),
		),
		specimen("Progress", "How much of a task is done (flatui.Progress).", w,
			state{caption: "Empty", node: progress(0)},
			state{caption: "62%", node: progress(62)},
			state{caption: "Done", node: progress(100)},
		),
		specimen("Meter", "A level in a range: a quota, a load.", w,
			state{caption: "Low", node: meter(0.1)},
			state{caption: "Middle", node: meter(0.5)},
			state{caption: "High", node: meter(0.9)},
		),
		specimen("Spinner", "Work under way, of no known length (flatui.Spinner; the app ticks it).", w,
			state{caption: "Dots", node: spin(flatui.SpinnerDots)},
			state{caption: "Line", node: spin(flatui.SpinnerLine)},
		),
		specimen("Scroll bar", "Where a scrolled view is; blank when everything fits.", w,
			state{caption: "Top", node: bar(0, 40)},
			state{caption: "Middle", node: bar(18, 40)},
			state{caption: "End", node: bar(36, 40)},
			state{caption: "Fits", node: bar(0, 4)},
		),
		specimen("Empty state", "A pane with nothing in it yet, and the way to fill it.", w,
			state{caption: "Pane", w: 40, fill: true, node: empty(false)},
			state{caption: "Inline", w: 40, fill: true, node: empty(true)},
		),
		specimen("Popover and tooltip", "Floats over the page: a menu of rows; a control's name under the pointer.", w,
			state{caption: "Live: click to open", node: layout.Button{NodeBase: layout.NodeBase{ID: idOpen}, Label: "Open popover"}},
			state{caption: "Hover for a tooltip", node: layout.Button{NodeBase: layout.NodeBase{ID: "tip", Tooltip: "A tooltip names what a control does.", Box: layout.Box{Bleed: layout.ControlInsetSize()}}, Label: "Point at me", Plain: true}},
		),
	)
}

// galleryTable is a small table: a header and three rows.
func galleryTable() layout.Node {
	var t flatui.Table
	t.SetColumns([]flatui.Column{{Title: "Name", Width: 14}, {Title: "Status", Width: 10}, {Title: "Size", Width: 6}})
	t.SetRows([][]string{{"main.go", "modified", "4 KB"}, {"theme.go", "", "12 KB"}, {"kit.go", "added", "2 KB"}})
	t.SetHeight(3)
	head := t.HeaderLayout(layout.TextStyle{Role: layout.TextCaption})
	rows := t.Rows("table", func(cells []string, _ bool) layout.Node { return t.Cells(cells, layout.TextStyle{}) })
	return layout.Col{Children: []layout.Node{head, rows}}
}
