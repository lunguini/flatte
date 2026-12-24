package layout

import (
	"strings"
	"testing"
)

func TestFitUsesTheWideTreeOnlyWhenItsMeasuredWidthFits(t *testing.T) {
	preferred := Row{Children: []Node{
		Label{NodeBase: NodeBase{ID: "wide:first"}, Text: "WW"},
		Label{NodeBase: NodeBase{ID: "wide:second"}, Text: "i"},
	}}
	fallback := Button{NodeBase: NodeBase{ID: "narrow"}, Label: "i ▾"}
	fit := Fit{Preferred: preferred, Fallback: fallback}

	wide := Compose(fit, 4, 1)
	if _, ok := wide.Rects["wide:first"]; !ok {
		t.Fatal("the preferred tree did not fit in four cells")
	}
	if _, ok := wide.Rects["narrow"]; ok {
		t.Fatal("the fallback was laid out while the preferred tree fit")
	}

	narrow := Compose(fit, 2, 1)
	if _, ok := narrow.Rects["narrow"]; !ok {
		t.Fatal("the fallback was not laid out when the preferred tree was too wide")
	}
	if _, ok := narrow.Rects["wide:first"]; ok {
		t.Fatal("the preferred tree was laid out after it stopped fitting")
	}
}

func TestFitMeasuresPreferredTextInWindowPoints(t *testing.T) {
	preferred := Row{Children: []Node{
		Label{NodeBase: NodeBase{ID: "wide:first"}, Text: "A"},
		Label{NodeBase: NodeBase{ID: "wide:second"}, Text: "B"},
	}}
	fallback := Button{NodeBase: NodeBase{ID: "narrow"}, Label: "B ▾"}
	m := Metrics{
		Column: 8, Line: 16, Step: 8,
		MeasureText: func(text string, _ TextStyle, _ float64) (float64, float64) {
			if text == "A" {
				return 27, 16
			}
			return 31, 16
		},
	}
	fit := Fit{Preferred: preferred, Fallback: fallback}

	tooNarrow := LayoutScene(fit, 57, 32, m)
	if _, ok := tooNarrow.Rects["narrow"]; !ok {
		t.Fatal("the fallback was not chosen below the measured 58pt width")
	}
	justFits := LayoutScene(fit, 58, 32, m)
	if _, ok := justFits.Rects["wide:first"]; !ok {
		t.Fatal("the preferred tree was not chosen at its measured 58pt width")
	}
}

func TestFitUsesMeasureTreeButLaysOutPreferred(t *testing.T) {
	preferred := Row{NodeBase: NodeBase{ID: "preferred"}, Children: []Node{
		Label{NodeBase: NodeBase{ID: "visible"}, Text: "ok"},
	}}
	measure := Label{Text: "measured width"}
	fallback := Label{NodeBase: NodeBase{ID: "fallback"}, Text: "x"}
	fit := Fit{Preferred: preferred, Fallback: fallback, Measure: measure}

	narrow := Compose(fit, 13, 1)
	if _, ok := narrow.Rects["fallback"]; !ok {
		t.Fatal("the measured tree did not select the fallback when too wide")
	}
	if _, ok := narrow.Rects["visible"]; ok {
		t.Fatal("the preferred tree was laid out when its measurement did not fit")
	}
	wide := Compose(fit, 14, 1)
	if _, ok := wide.Rects["visible"]; !ok {
		t.Fatal("the measured tree did not select the preferred tree when it fit")
	}
	if _, ok := wide.Rects["fallback"]; ok {
		t.Fatal("the fallback was laid out even though the measurement fit")
	}
}

func TestFitMeasuresItsMeasureTreeInWindowPoints(t *testing.T) {
	measure := Label{Text: "folder"}
	preferred := Label{NodeBase: NodeBase{ID: "visible"}, Text: "x"}
	fallback := Label{NodeBase: NodeBase{ID: "fallback"}, Text: "x"}
	m := Metrics{Column: 8, Line: 16, Step: 8, MeasureText: func(text string, _ TextStyle, _ float64) (float64, float64) {
		if text == "folder" {
			return 81, 16
		}
		return 8, 16
	}}
	fit := Fit{Preferred: preferred, Fallback: fallback, Measure: measure}
	if _, ok := LayoutScene(fit, 80, 32, m).Rects["fallback"]; !ok {
		t.Fatal("the 81pt measurement fit in 80pt")
	}
	if _, ok := LayoutScene(fit, 81, 32, m).Rects["visible"]; !ok {
		t.Fatal("the preferred tree did not fit its measured 81pt width")
	}
}

func TestFitFallbackClaimsSpaceBeforeClippingSiblings(t *testing.T) {
	fit := func(id string) Node {
		return Fit{
			Preferred: Label{NodeBase: NodeBase{ID: id + ":wide"}, Text: "Longest"},
			Fallback:  Button{NodeBase: NodeBase{ID: id}, Label: id},
		}
	}
	root := Row{Children: []Node{fit("A"), fit("B"), Label{NodeBase: NodeBase{ID: "last"}, Text: "x"}}}
	composed := Compose(root, 12, 1)
	for _, id := range []string{"A", "B", "last"} {
		if _, ok := composed.Rects[id]; !ok {
			t.Errorf("fallback %s was clipped out: %q", id, composed.Frame)
		}
	}
	if strings.Contains(composed.Frame, "Longest") || !strings.Contains(composed.Frame, "[ A ]") || !strings.Contains(composed.Frame, "[ B ]") {
		t.Fatalf("narrow row clipped its popup buttons: %q", composed.Frame)
	}
}

func TestFitFallbackMeasuresPointButtonsBeforeClippingSiblings(t *testing.T) {
	fit := func(id, label string) Node {
		return Fit{
			Preferred: Label{NodeBase: NodeBase{ID: id + ":wide"}, Text: "Longest"},
			Fallback:  Button{NodeBase: NodeBase{ID: id}, Label: label},
		}
	}
	m := Metrics{
		Column: 8, Line: 16, Step: 8, DefaultPadding: true,
		MeasureText: func(text string, _ TextStyle, _ float64) (float64, float64) {
			if text == "Longest" {
				return 30, 16
			}
			return 10, 16
		},
	}
	root := Row{Children: []Node{fit("first", "A"), fit("second", "B"), Label{NodeBase: NodeBase{ID: "last"}, Text: "x"}}}
	scene := LayoutScene(root, 64, 32, m)
	for _, id := range []string{"first", "second", "last"} {
		if _, ok := scene.Rects[id]; !ok {
			t.Errorf("point fallback %s was clipped out", id)
		}
	}
	if _, ok := scene.Rects["first:wide"]; ok {
		t.Fatal("a wide option stayed in a row that needed the fallback")
	}
}

func TestFitOnlyLaysOutOverlaysInTheChosenTree(t *testing.T) {
	preferred := Row{Children: []Node{Label{NodeBase: NodeBase{ID: "wide"}, Text: "wide"}}}
	fallback := Col{Children: []Node{
		Button{NodeBase: NodeBase{ID: "trigger"}, Label: "x"},
		Col{NodeBase: NodeBase{ID: "menu", Overlay: true, Anchor: "trigger", Bordered: true}, Children: []Node{
			Label{NodeBase: NodeBase{ID: "option"}, Text: "option"},
		}},
	}}
	fit := Fit{Preferred: preferred, Fallback: fallback}

	wide := LayoutScene(fit, 100, 40, Metrics{Column: 8, Line: 16, Step: 8, Border: 1})
	if _, ok := wide.Rects["menu"]; ok {
		t.Fatal("an overlay from the unused fallback was laid out")
	}

	narrow := LayoutScene(fit, 24, 40, Metrics{Column: 8, Line: 16, Step: 8, Border: 1})
	if _, ok := narrow.Rects["menu"]; !ok {
		t.Fatal("the chosen fallback's popup was not laid out")
	}
	if _, ok := narrow.Rects["option"]; !ok {
		t.Fatal("the popup option was not laid out")
	}
}

func TestFitMinWidthDecidesForAGrowingPreferred(t *testing.T) {
	fit := Fit{
		Preferred: Label{NodeBase: NodeBase{ID: "wide", W: Grow(1)}, Text: "a long folder path", Truncate: true},
		Fallback:  &Spacer{},
		MinWidth:  Points(80).Cells(10),
	}
	root := Row{Children: []Node{Label{NodeBase: NodeBase{ID: "lead"}, Text: "lead"}, fit}}
	if r, ok := Compose(root, 14, 1).Rects["wide"]; !ok || r.W != 10 {
		t.Fatalf("ten cells left: wide %+v %v, want all ten", r, ok)
	}
	if _, ok := Compose(root, 13, 1).Rects["wide"]; ok {
		t.Fatal("the preferred tree was laid out in less than its minimum")
	}
	m := Metrics{Column: 8, Line: 16, Step: 8, MeasureText: func(text string, _ TextStyle, _ float64) (float64, float64) {
		return float64(8 * len(text)), 16
	}}
	if _, ok := LayoutScene(root, 32+80, 32, m).Rects["wide"]; !ok {
		t.Fatal("80pt left did not fit an 80pt minimum")
	}
	if _, ok := LayoutScene(root, 32+79, 32, m).Rects["wide"]; ok {
		t.Fatal("79pt left fit an 80pt minimum")
	}
}

func TestFitWithoutMinWidthFallsBackFromAGrowingPreferred(t *testing.T) {
	fit := Fit{Preferred: &Spacer{NodeBase: NodeBase{ID: "grow", W: Grow(1)}}, Fallback: Label{NodeBase: NodeBase{ID: "narrow"}, Text: "x"}}
	if _, ok := Compose(fit, 40, 1).Rects["narrow"]; !ok {
		t.Fatal("a growing preferred tree without a minimum was chosen")
	}
}

func TestFitNeedsItsMinWidthAndItsMeasuredWidth(t *testing.T) {
	fit := Fit{Preferred: Label{NodeBase: NodeBase{ID: "wide"}, Text: "abc"}, Fallback: Label{NodeBase: NodeBase{ID: "narrow"}, Text: "x"}, MinWidth: Fixed(6)}
	if _, ok := Compose(fit, 5, 1).Rects["narrow"]; !ok {
		t.Fatal("a preferred tree that fit its text but not its minimum was chosen")
	}
	if _, ok := Compose(fit, 6, 1).Rects["wide"]; !ok {
		t.Fatal("a preferred tree that fit its minimum was not chosen")
	}
}

// A Fit's height follows its choice even when neither branch wraps: one
// line where there is room, two where there is not.
func TestFitHeightFollowsTheChoice(t *testing.T) {
	line := func(id, text string) Node { return Label{NodeBase: NodeBase{ID: id}, Text: text} }
	fit := Fit{
		Preferred: Row{Children: []Node{line("one", "command and its result")}},
		Fallback:  Col{Children: []Node{line("a", "command"), line("b", "result")}},
	}
	for name, n := range map[string]Node{"value": fit, "pointer": &fit} {
		page := Scroll{Child: Col{NodeBase: NodeBase{ID: "page"}, Children: []Node{n, line("after", "after")}}}
		for width, after := range map[int]int{30: 1, 12: 2} {
			c := Compose(page, width, 8)
			if got := c.Rects["after"].Y; got != after {
				t.Errorf("%s, %d wide: the next line is at %d, want %d", name, width, got, after)
			}
			s := LayoutScene(page, float64(width)*pt.Column, 200, pt.Metrics)
			if got := s.Rects["after"].Y; got != float64(after)*pt.Line {
				t.Errorf("%s, %d wide: the next line is at %vpt, want %v lines", name, width, got, after)
			}
		}
		// In a Row, at the width the Row gives it.
		row := Col{Children: []Node{Row{NodeBase: NodeBase{ID: "row"}, Children: []Node{Text{NodeBase: NodeBase{W: Fixed(18)}}, Col{NodeBase: NodeBase{W: Grow(1)}, Children: []Node{n}}}}, NewSpacer()}}
		if got := Solve(row, 30, 8)["row"].H; got != 2 {
			t.Errorf("%s in a row: %d lines, want 2", name, got)
		}
	}
}
