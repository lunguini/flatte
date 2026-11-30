package layout

import (
	"os"
	"strings"
	"testing"
)

func TestHairlineRuleSizeAndTerminalGolden(t *testing.T) {
	root := Col{Children: []Node{
		Label{NodeBase: NodeBase{ID: "top"}, Text: "top"},
		Rule{NodeBase: NodeBase{ID: "hairline"}, Hairline: true},
		Label{NodeBase: NodeBase{ID: "bottom"}, Text: "bottom"},
	}}
	m := testMetrics
	pointScene := LayoutScene(Col{Children: root.Children}, 80, 80, m)
	if got := pointScene.Rects["hairline"].H; got != 1 {
		t.Fatalf("window hairline height %v, want 1pt", got)
	}
	if got := pointScene.Rects["bottom"].Y; got != 17 {
		t.Fatalf("window bottom label starts at %v, want one line plus a 1pt rule", got)
	}

	terminalRoot := Col{Children: root.Children}
	got := strings.Join(frameLines(terminalRoot, 10, 3), "\n") + "\n"
	want, err := os.ReadFile("testdata/hairline-rule.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("terminal frame:\n%s\nwant:\n%s", got, want)
	}
}

func TestRuleDefaultKeepsAFullWindowLine(t *testing.T) {
	s := LayoutScene(Col{Children: []Node{
		Label{Text: "top"},
		Rule{NodeBase: NodeBase{ID: "rule"}},
		Label{Text: "bottom"},
	}}, 80, 80, testMetrics)
	if got := s.Rects["rule"].H; got != testMetrics.Line {
		t.Fatalf("default Rule height %v, want a full %vpt line", got, testMetrics.Line)
	}
}
