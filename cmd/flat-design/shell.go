package main

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// shellPage is an app's frame from the kit alone: a files sidebar, an
// editor with tabs, and a sessions sidebar, as an IDE lays them out.
func shellPage(s *State) layout.Node {
	files := []struct {
		name  string
		depth int
		icon  layout.IconName
	}{{"cmd", 0, layout.IconFolder}, {"flat-design", 1, layout.IconFolder}, {"main.go", 2, layout.IconFile}, {"main_test.go", 2, layout.IconFile},
		{"theme", 0, layout.IconFolder}, {"theme.go", 1, layout.IconFile}, {"seeds.go", 1, layout.IconFile}}
	tree := []layout.Node{kit.PaneHeader{Title: "Files", Actions: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "newFile"}, Icon: layout.IconPlus, Label: "+", Plain: true}}}.Layout()}
	rows := []layout.Node{}
	for i, f := range files {
		rows = append(rows, kit.ListRow{ID: rowPrefix + strconv.Itoa(i), Icon: f.icon, Title: f.name, Indent: f.depth, Selected: i == s.row, Active: true}.Layout())
	}
	// The pane's recipe: rows inside its padding, so a selected row's
	// rounded highlight has room from the pane's edges.
	tree = append(tree, layout.Col{NodeBase: layout.NodeBase{ID: idFiles, W: layout.Grow(1), PanePadding: true}, Children: rows})
	code := []string{"package main", "", "import \"github.com/lunguini/flatte/flatui/kit\"", "", "func row(name string) layout.Node {", "\treturn kit.ListRow{Title: name}.Layout()", "}"}
	lines := make([]layout.Node, len(code))
	for i, l := range code {
		lines[i] = layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(3)}, Text: strconv.Itoa(i + 1), Style: layout.TextStyle{Color: layout.ColorMuted}},
			layout.Label{Text: strings.ReplaceAll(l, "\t", "    "), Style: layout.TextStyle{Fg: nil}},
		}}
	}
	editor := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)}, Children: []layout.Node{
		kit.Tabs{Tabs: []kit.Tab{{ID: tabPrefix + "0", Label: "main.go"}, {ID: tabPrefix + "1", Label: "theme.go", Modified: true}}, Active: min(s.tabs.Active, 1)}.Layout(),
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), PadLeft: 1, PadTop: 1, Box: layout.Box{Fill: layout.FillContent}}, Children: lines},
	}}
	sessions := layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(28), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillChrome}}, Children: []layout.Node{
		kit.PaneHeader{Title: "Agents", Meta: "2"}.Layout(),
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PanePadding: true}, Children: []layout.Node{
			kit.ListRow{Title: "Design system", Trailing: []layout.Node{kit.Badge{Text: "working", Tone: kit.ToneInfo}.Layout()}}.Layout(),
			kit.ListRow{Title: "Fix the tree", Trailing: []layout.Node{kit.Badge{Text: "needs you", Tone: kit.ToneWarning}.Layout()}}.Layout(),
		}},
	}}
	shell := layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Fixed(16), Box: layout.Box{Border: layout.BorderRounded}}, Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(26), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillChrome}}, Children: tree},
		divider(true), editor, divider(true), sessions,
	}}
	return page("App shell", "An IDE's frame from the kit alone: no colors or sizes of its own.", shell)
}
