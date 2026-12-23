package flatui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui/layout"
)

func TestSelectState(t *testing.T) {
	var s Select
	s.SetOptions([]string{"English", "Français", "Deutsch"})
	if s.Value() != "English" || s.IsOpen() {
		t.Fatalf("initial %q open %v", s.Value(), s.IsOpen())
	}
	s.Open()
	s.MoveDown()
	s.MoveDown()
	if s.Highlighted() != 2 || s.Selected() != 0 {
		t.Fatalf("highlight %d selected %d", s.Highlighted(), s.Selected())
	}
	s.Confirm()
	if s.Value() != "Deutsch" || s.IsOpen() {
		t.Fatalf("after confirm %q open %v", s.Value(), s.IsOpen())
	}
	s.Open() // highlights the selection again
	if s.Highlighted() != 2 {
		t.Fatalf("reopened highlight %d", s.Highlighted())
	}
	s.MoveUp()
	s.Close()
	if s.Value() != "Deutsch" {
		t.Fatalf("close chose %q", s.Value())
	}
	s.SetOptions([]string{"one"})
	if s.Selected() != 0 {
		t.Fatalf("selection out of range after SetOptions: %d", s.Selected())
	}
	var empty Select
	empty.Open()
	if empty.IsOpen() || empty.Value() != "" {
		t.Fatal("an empty select opened")
	}
}

func TestSelectLayoutAndClicks(t *testing.T) {
	var s Select
	s.SetOptions([]string{"Light", "Dark"})
	root := func() layout.Node {
		return layout.Col{Children: []layout.Node{s.Layout("theme", true), layout.NewSpacer()}}
	}
	comp := layout.Compose(root(), 20, 6)
	if first := strings.Split(ansi.Strip(comp.Frame), "\n")[0]; strings.TrimRight(first, " ") != "[ Light ▾ ]" {
		t.Fatalf("closed select %q", first)
	}
	if !s.Click("theme", "theme") || !s.IsOpen() {
		t.Fatal("clicking the button did not open the list")
	}
	comp = layout.Compose(root(), 20, 6)
	lines := strings.Split(ansi.Strip(comp.Frame), "\n")
	if !strings.Contains(lines[1], "╭") || !strings.Contains(lines[2], "✓> Light") || !strings.Contains(lines[3], "  Dark") {
		t.Fatalf("open select:\n%s", strings.Join(lines, "\n"))
	}
	id, _ := comp.HitTest(3, 3)
	if !s.Click(id, "theme") || s.Value() != "Dark" || s.IsOpen() {
		t.Fatalf("clicking %q: value %q open %v", id, s.Value(), s.IsOpen())
	}
	if s.Click("other", "theme") {
		t.Fatal("a foreign target claimed")
	}
}

func TestSelectCustomButtonKeepsPresentationAcrossOpenAndClosed(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "Two"})
	template := layout.Button{NodeBase: layout.NodeBase{ID: "choice", W: layout.Points(140), H: layout.Points(28), Tooltip: "Choose one"}, Focused: true, Plain: true, Default: true, Style: layout.TextStyle{Bold: true}}
	metrics := layout.Metrics{Column: 8, Line: 16, Step: 4, Border: 1}
	for _, open := range []bool{false, true} {
		if open {
			s.Open()
		}
		scene := layout.LayoutScene(layout.Col{Children: []layout.Node{s.LayoutWithButton(template)}}, 400, 200, metrics)
		found := false
		for _, raw := range scene.Ops {
			if op, ok := raw.(layout.ControlOp); ok && op.ID == "choice" {
				found = true
				// Open, the menu has the keyboard: the trigger's mark turns up and its ring goes.
				mark, focused := layout.IconChevronDown, true
				if open {
					mark, focused = layout.IconChevronUp, false
				}
				if op.Rect.W != 140 || op.Rect.H != 28 || op.Focused != focused || !op.Plain || !op.Default || !op.Style.Bold || op.Label != "One" || op.Chevron != mark {
					t.Fatalf("open=%v button %+v", open, op)
				}
			}
		}
		if !found || template.Label != "" {
			t.Fatal("trigger missing or template mutated")
		}
		if scene.TooltipAt(1, 1) != "Choose one" {
			t.Fatal("trigger tooltip lost")
		}
		if open {
			rect := scene.Rects["choice:option:1"]
			id, _ := scene.HitTest(rect.X+1, rect.Y+1)
			if !s.Click(id, template.ID) || s.Value() != "Two" || s.IsOpen() {
				t.Fatalf("custom trigger option target %q", id)
			}
		}
	}
}

func TestSelectCustomButtonCanSupplyItsOwnLabel(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One"})
	node := s.LayoutWithButton(layout.Button{NodeBase: layout.NodeBase{ID: "choice"}, Label: "Sort songs", Icon: layout.IconChevronDown, Disabled: true}).(layout.Button)
	if node.Label != "Sort songs" || node.Icon != layout.IconChevronDown || !node.Disabled {
		t.Fatalf("custom button %+v", node)
	}
}

func TestSelectNativeOptionsHavePaddingAndFitMeasuredLabels(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "WWW WWW"})
	s.Open()
	m := layout.Metrics{Column: 8, Line: 20, Step: 4, Border: 1, DefaultPadding: true, ControlHeight: 32,
		MeasureText: func(text string, _ layout.TextStyle, _ float64) (float64, float64) {
			return float64(len([]rune(text))) * 20, 20
		},
	}
	scene := layout.LayoutScene(layout.Col{Children: []layout.Node{s.Layout("choice", true)}}, 500, 350, m)
	for _, id := range []string{"choice:option:0", "choice:option:1"} {
		row := scene.Rects[id]
		if row.H != 30 { // a menu row, the 20pt line well inside it
			t.Fatalf("option is not a menu row tall: %s %v", id, row)
		}
		target, _ := scene.HitTest(row.X+1, row.Y+1)
		if target != id {
			t.Fatalf("padding outside option hit target %q want %q", target, id)
		}
	}
	menu := scene.Rects["choice:menu"]
	for _, raw := range scene.Ops {
		if op, ok := raw.(layout.TextOp); ok && op.Text == "WWW WWW" {
			row := scene.Rects["choice:option:1"]
			if op.Rect.Y-row.Y != (row.H-op.Rect.H)/2 || op.Rect.X-row.X < 8 || op.Rect.W < 140 || op.Rect.X+op.Rect.W > menu.X+menu.W {
				t.Fatalf("padded option clipped or misaligned: text %v row %v menu %v", op.Rect, row, menu)
			}
			return
		}
	}
	t.Fatal("missing option label")
}

func TestSelectHasCompactNativeOuterInsetsAndInteractiveOptions(t *testing.T) {
	var selectMenu Select
	selectMenu.SetOptions([]string{"First", "Second"})
	selectMenu.Open()
	scene := layout.LayoutScene(layout.Col{Children: []layout.Node{selectMenu.Layout("sort", false)}}, 400, 250, layout.Metrics{Column: 8, Line: 20, Step: 4, Border: 1, DefaultPadding: true, ControlHeight: 32})
	// A popover's rows: the border band, then the list's inset (the
	// design's, 6pt regular), so the highlight's rounded fill floats
	// inside the panel; each a menu row tall (30pt regular).
	menu, row := scene.Rects["sort:menu"], scene.Rects["sort:option:0"]
	if row.X-menu.X != 7 || row.Y-menu.Y != 7 || row.H != 30 {
		t.Fatalf("popup outerinset menu=%v row=%v", menu, row)
	}
	found := 0
	for _, raw := range scene.Ops {
		if op, ok := raw.(layout.BoxOp); ok && (op.ID == "sort:option:0" || op.ID == "sort:option:1") {
			if !op.Box.Interactive || !op.Box.Round {
				t.Fatalf("option has no default interactive presentation: %+v", op)
			}
			found++
		}
	}
	if found != 2 {
		t.Fatalf("interactive option boxes %d", found)
	}
	if selectMenu.Selected() != 0 || selectMenu.Highlighted() != 0 {
		t.Fatal("render changed selection")
	}
}

// A searchable select opens with an empty query over every option; typing
// filters them (case-blind, anywhere in the name), the highlight and Enter
// work on what is shown, a click on a shown row chooses that option, and
// the query is cleared each time it opens.
func TestSelectSearch(t *testing.T) {
	var s Select
	s.SetOptions([]string{"Flatte", "Solarized", "Gruvbox", "Catppuccin", "Islands"})
	s.SetSearchable(true)
	s.Select(1)
	s.Open()
	if s.Highlighted() != 1 || s.Query() != "" || len(s.Shown()) != 5 {
		t.Fatalf("opened: highlight %d query %q shown %v", s.Highlighted(), s.Query(), s.Shown())
	}
	for _, r := range "AN" {
		if !s.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: r}) {
			t.Fatal("typing was not taken")
		}
	}
	if got := s.Shown(); len(got) != 1 || got[0] != 4 || s.Highlighted() != 4 {
		t.Fatalf(`"an": shown %v highlight %d`, got, s.Highlighted())
	}
	s.Edit(flatte.KeyEvent{Key: flatte.KeyBackspace})
	if got := s.Shown(); len(got) != 4 || s.Query() != "A" { // all but Gruvbox
		t.Fatalf(`"a": shown %v`, got)
	}
	s.MoveDown()
	s.Confirm()
	if s.Value() != "Catppuccin" || s.IsOpen() {
		t.Fatalf("confirm chose %q open %v", s.Value(), s.IsOpen())
	}
	// No match: nothing to confirm, the list stays open.
	s.Open()
	if s.Query() != "" {
		t.Fatal("the query survived closing")
	}
	s.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'z'})
	s.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'q'})
	s.Confirm()
	if s.Value() != "Catppuccin" || !s.IsOpen() || len(s.Shown()) != 0 {
		t.Fatalf("no match chose %q open %v", s.Value(), s.IsOpen())
	}
	// Rows are the shown options; a click maps a row to its option.
	s.Open()
	s.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'g'})
	if !s.Click(optionPrefix("theme")+"0", "theme") || s.Value() != "Gruvbox" {
		t.Fatalf("click on the first shown row chose %q", s.Value())
	}
	// Without search, typing is not the select's.
	var plain Select
	plain.SetOptions([]string{"a", "b"})
	plain.Open()
	if plain.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'b'}) || len(plain.Shown()) != 2 {
		t.Fatal("a plain select took typing")
	}
}

// Open, a searchable select draws its query field first in the popup
// (focused, with a placeholder), then the shown options, or a quiet line
// when none match.
func TestSelectSearchLayout(t *testing.T) {
	var s Select
	s.SetOptions([]string{"Flatte", "Gruvbox"})
	s.SetSearchable(true)
	s.Open()
	menu := s.Layout("theme", true).(layout.Row).Children[1].(layout.Col)
	head, _ := menu.Children[0].(layout.Row) // the popover's field row
	var in layout.Input
	for _, c := range head.Children {
		if i, ok := c.(layout.Input); ok {
			in = i
		}
	}
	if in.ID != "theme:search" || !in.Focused || in.Placeholder == "" || !in.Bare {
		t.Fatalf("first popup row %#v", menu.Children[0])
	}
	frame := ansi.Strip(layout.Compose(layout.Col{Children: []layout.Node{s.Layout("theme", true), layout.NewSpacer()}}, 30, 8).Frame)
	if !strings.Contains(frame, "Gruvbox") {
		t.Fatalf("options not drawn:\n%s", frame)
	}
	s.Edit(flatte.KeyEvent{Key: flatte.KeyCharacter, Rune: 'q'})
	frame = ansi.Strip(layout.Compose(layout.Col{Children: []layout.Node{s.Layout("theme", true), layout.NewSpacer()}}, 30, 8).Frame)
	if strings.Contains(frame, "Gruvbox") || !strings.Contains(frame, "No matches") {
		t.Fatalf("filtered popup:\n%s", frame)
	}
}

// In a window the menu is a raised surface, a searchable one wide enough
// for its query beside its names however narrow its trigger, and the
// chosen option wears a check while the highlight is the row's fill.
func TestSelectMenuIsRaisedWideAndChecksTheChoice(t *testing.T) {
	var s Select
	s.SetOptions([]string{"Flatte", "Solarized"})
	s.SetSearchable(true)
	s.Select(1)
	s.Open()
	m := layout.Metrics{Column: 8, Line: 16, Step: 4, Border: 1, DefaultPadding: true}
	scene := layout.LayoutScene(layout.Col{Children: []layout.Node{s.LayoutWithButton(layout.Button{NodeBase: layout.NodeBase{ID: "theme", W: layout.Points(80)}})}}, 600, 300, m)
	if w := scene.Rects["theme:menu"].W; w < searchMenuPoints {
		t.Fatalf("menu %v wide", w)
	}
	raised, checks, chevrons := false, 0, 0
	for _, raw := range scene.Ops {
		switch op := raw.(type) {
		case layout.BoxOp:
			raised = raised || op.ID == "theme:menu" && op.Box.Fill == layout.FillRaised
		case layout.IconOp:
			switch op.Name {
			case layout.IconCheck:
				checks++
			case layout.IconChevronRight:
				chevrons++
			}
		}
	}
	if !raised || checks != 1 || chevrons != 0 {
		t.Fatalf("raised %v, checks %d, chevrons %d", raised, checks, chevrons)
	}
}

// Open, the trigger gives up its focus ring and turns its mark up: the
// menu (its search field) is what has the keyboard.
func TestSelectOpenTriggerIsPressedNotFocused(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "Two"})
	s.SetSearchable(true)
	closed := s.Layout("pick", true).(layout.Button)
	if !closed.Focused || closed.Label != "One" || closed.Chevron != layout.IconChevronDown {
		t.Fatalf("closed trigger %+v", closed)
	}
	s.Open()
	row := s.Layout("pick", true).(layout.Row)
	open := row.Children[0].(layout.Button)
	if open.Focused || open.Label != "One" || open.Chevron != layout.IconChevronUp {
		t.Fatalf("open trigger focused %v, label %q", open.Focused, open.Label)
	}
}

func TestSelectCheckCentered(t *testing.T) {
	var s Select
	s.SetOptions([]string{"One", "Two"})
	s.Open()
	for _, step := range []float64{6, 8, 10} {
		sc := layout.LayoutScene(layout.Col{Children: []layout.Node{s.Layout("choice", false)}}, 400, 240, layout.Metrics{Column: 8, Line: 19, Step: step, DefaultPadding: true})
		var check, label layout.PointRect
		for _, op := range sc.Ops {
			switch v := op.(type) {
			case layout.IconOp:
				if v.Name == layout.IconCheck {
					check = v.Rect
				}
			case layout.TextOp:
				if v.Text == "One" {
					label = v.Rect
					if v.Style.Bold {
						t.Error("selection adds bold")
					}
				}
			}
		}
		row := sc.Rects["choice:option:0"]
		if check.W == 0 || label.W == 0 || row.W == 0 || check.X*2+check.W != row.X+label.X {
			t.Errorf("row %+v check %+v label %+v", row, check, label)
		}
	}
}
