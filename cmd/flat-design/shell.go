package main

import (
	"strconv"
	"strings"

	"github.com/lunguini/flatte/flatui/kit"
	"github.com/lunguini/flatte/flatui/layout"
)

// shellPage is an app's frame from the kit alone: a files sidebar, an
// editor with tabs, and a sessions sidebar, as an IDE lays them out.
func shellPage(s *State, w int) layout.Node {
	files := []struct {
		name  string
		depth int
		icon  layout.IconName
	}{{"cmd", 0, layout.IconFolder}, {"flat-design", 1, layout.IconFolder}, {"main.go", 2, layout.IconFile}, {"main_test.go", 2, layout.IconFile},
		{"theme", 0, layout.IconFolder}, {"theme.go", 1, layout.IconFile}, {"seeds.go", 1, layout.IconFile}}
	tree := []layout.Node{kit.PaneHeader{Title: "Files", Active: true, Actions: []layout.Node{layout.Button{NodeBase: layout.NodeBase{ID: "newFile"}, Icon: layout.IconPlus, Label: "+", Plain: true}}}.Layout()}
	rows := []layout.Node{}
	for i, f := range files {
		rows = append(rows, kit.ListRow{ID: rowPrefix + strconv.Itoa(i), Icon: f.icon, Title: f.name, Indent: f.depth, Selected: i == s.row, Active: true}.Layout())
	}
	// The pane's recipe: rows inside its padding, so a selected row's
	// rounded highlight has room from the pane's edges.
	tree = append(tree, layout.Col{NodeBase: layout.NodeBase{ID: idFiles, W: layout.Grow(1), PanePadding: true}, Children: rows})
	code := []string{"package main", "", "import \"fmt\"", "", "func main() {", "\tfmt.Println(\"Ready\")", "}"}
	lines := make([]layout.Node, len(code))
	for i, l := range code {
		lines[i] = layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(3)}, Text: strconv.Itoa(i + 1), Style: layout.TextStyle{Color: layout.ColorMuted}},
			layout.Label{Text: strings.ReplaceAll(l, "\t", "    "), Style: layout.TextStyle{Fg: nil}},
		}}
	}
	editor := layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1)}, Children: []layout.Node{
		kit.Tabs{Unfocused: true, Tabs: []kit.Tab{{ID: tabPrefix + "0", Label: "main.go"}, {ID: tabPrefix + "1", Label: "theme.go", Modified: true}}, Active: min(s.tabs.Active, 1)}.Layout(),
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Grow(1), PadLeft: 1, PadTop: 1, Box: layout.Box{Fill: layout.FillContent}}, Children: lines},
	}}
	session := func(id, title, status string, tone kit.Tone, selected bool) layout.Node {
		return kit.CardRow{Tooltip: title, Selected: selected, Children: []layout.Node{
			layout.Label{Text: title, Style: layout.TextStyle{Role: layout.TextStrong}, Truncate: true},
			layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.RowSize()}, Align: layout.AlignCenter, Children: []layout.Node{
				kit.Badge{Text: status, Tone: tone}.Layout(), layout.NewSpacer(), kit.Action{ID: id, Icon: layout.IconEllipsis, Glyph: "…", Tooltip: "Session actions"}.Layout(),
			}},
		}}.Layout()
	}
	card := kit.Section{Card: true, Flush: true, Children: []layout.Node{
		session("session:actions:0", "Index workspace symbols", "Running", kit.ToneInfo, false),
		session("session:actions:1", "Review terminal shortcuts", "Needs input", kit.ToneWarning, true),
		session("session:actions:2", "Refresh search results", "Complete", kit.ToneSuccess, false),
	}}.Layout()
	sessions := layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(min(38, max(30, w/3))), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillChrome}}, Children: []layout.Node{
		kit.PaneHeader{Title: "Agent sessions", Meta: "3"}.Layout(),
		layout.Col{NodeBase: layout.NodeBase{W: layout.Grow(1), PanePadding: true}, Children: []layout.Node{card}},
	}}
	filesWidth := min(26, max(22, w/4))
	shell := layout.Row{NodeBase: layout.NodeBase{W: layout.Grow(1), H: layout.Fixed(21), Box: layout.Box{Border: layout.BorderRounded}}, Children: []layout.Node{
		layout.Col{NodeBase: layout.NodeBase{W: layout.Fixed(filesWidth), H: layout.Grow(1), Box: layout.Box{Fill: layout.FillChrome}}, Children: tree},
		divider(true), editor, divider(true), sessions,
	}}
	return page("App shell", "The Files pane shows the active selection. The selected session stays marked in the background.", shell)
}
