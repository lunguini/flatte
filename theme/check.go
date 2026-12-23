package theme

import (
	"fmt"
	"image/color"
	"math"
)

// segmentHuedContrast is the least a hued accent fill under a light label
// stands off its lifted track (Check).
const segmentHuedContrast = 1.5

// Problem is a color pair below its contrast floor.
type Problem struct {
	Appearance string // "light" or "dark"
	Fg, Bg     string // the palette fields
	Ratio      float64
	Need       float64
}

func (p Problem) String() string {
	return fmt.Sprintf("%s: %s on %s is %.2f:1, needs %.1f:1", p.Appearance, p.Fg, p.Bg, p.Ratio, p.Need)
}

// Check reports every text, status and control color that falls below
// WCAG 2's floor on the surfaces it is meant for: 4.5:1 for text, 3:1 for
// control outlines, the focus ring, a selected row's edge, syntax comments
// and punctuation. Text is read on selected rows as terminals and as
// windows draw them. How far a row's fill stands off its surface is not
// checked: see SelectionContrast.
func (t Theme) Check() []Problem {
	var out []Problem
	for _, a := range []struct {
		name string
		p    Palette
	}{{"light", t.Light}, {"dark", t.Dark}} {
		p := a.p
		type c = color.NRGBA
		surfaces := map[string]c{"Chrome": p.Chrome, "Content": p.Content, "Raised": p.Raised, "Field": p.Field}
		check := func(fgName string, fg c, need float64, bgs map[string]c) {
			for bgName, bg := range bgs {
				if r := Contrast(fg, bg); r < need {
					out = append(out, Problem{a.name, fgName, bgName, r, need})
				}
			}
		}
		check("Text", p.Text, 4.5, merge(surfaces, map[string]c{"SelectionActive": p.SelectionActive, "SelectionInactive": p.SelectionInactive, "CurrentLine": p.CurrentLine, "Diff.Add": p.Diff.Add, "Diff.Del": p.Diff.Del, "Diff.AddWord": p.Diff.AddWord, "Diff.DelWord": p.Diff.DelWord, "Match": p.Match}))
		// A control's label on its lifted surface and on its inset (chosen,
		// pressed, on) state, over the surfaces controls sit on.
		for name, bg := range map[string]c{"Content": p.Content, "Raised": p.Raised, "Chrome": p.Chrome} {
			check("Text", p.Text, 4.5, map[string]c{"Lift over " + name: Over(p.Lift, bg), "Inset over " + name: Over(p.Inset, bg)})
		}
		check("TextSecondary", p.TextSecondary, 4.5, merge(surfaces, map[string]c{"Diff.Fold": p.Diff.Fold, "SelectionActive": p.SelectionActive}))
		// A window's selected rows: their fill over the surfaces they sit on,
		// and the focused one's leading edge (none beside an opaque fill).
		rows := map[string]c{"Content": p.Content, "Chrome": p.Chrome, "Raised": p.Raised, "Tint over Content": Over(p.Tint, p.Content)}
		for name, bg := range rows {
			focused, unfocused := Over(p.RowFill(true), bg), Over(p.RowFill(false), bg)
			check("Text", p.Text, 4.5, map[string]c{"focused row over " + name: focused, "unfocused row over " + name: unfocused})
			check("TextSecondary", p.TextSecondary, 4.5, map[string]c{"focused row over " + name: focused})
		}
		if !t.HideSelectionEdge && p.RowEdge.A != 0 && p.RowFill(true) == p.RowTint {
			check("RowEdge", p.RowEdge, 3, rows)
		}
		check("TextMuted", p.TextMuted, 4.5, map[string]c{"Chrome": p.Chrome, "Content": p.Content})
		check("Accent", p.Accent, 4.5, map[string]c{"Chrome": p.Chrome, "Content": p.Content, "Raised": p.Raised})
		fill := p.Fill()
		// The label on the fill at rest, hovered (a primary button's own
		// step, a toggle's wash) and pressed (the outlined recipe's wash,
		// the filled one's inset).
		check("OnAccent", p.OnAccent, 4.5, map[string]c{"AccentFill": fill, "AccentHover": p.AccentHover, "Hover over AccentFill": Over(p.Hover, fill), "Pressed over AccentFill": Over(p.Pressed, fill), "Inset over AccentFill": Over(p.Inset, fill)})
		// A chosen segment is the accent fill inside a lifted track: it stands
		// off the track at the 3:1 a control's state needs. A deep fill
		// under a white label cannot (white's 4.5:1 caps its lightness near
		// a dark track's 3:1), so a hued one stands off by its hue, its
		// label and at least segmentHuedContrast.
		segment := 3.0
		if fo := toOKLab(fill); math.Hypot(fo.a, fo.b) >= fillMinChroma && Contrast(p.OnAccent, fill) >= 4.5 && luminance(p.OnAccent) > luminance(fill) {
			segment = segmentHuedContrast
		}
		for name, bg := range map[string]c{"Content": p.Content, "Raised": p.Raised, "Chrome": p.Chrome} {
			check("AccentFill", fill, segment, map[string]c{"Lift over " + name: Over(p.Lift, bg)})
		}
		if p.AccentEnd.A != 0 { // a gradient's label reads all the way along it
			check("OnAccent", p.OnAccent, 4.5, map[string]c{"AccentEnd": p.AccentEnd})
		}
		check("Focus", p.Focus, 3, surfaces)
		check("ControlBorder", p.ControlBorder, 3, map[string]c{"Field": p.Field, "Content": p.Content, "Chrome": p.Chrome})
		for _, s := range []struct {
			name     string
			fg, tint c
		}{{"Info", p.Info, p.InfoTint}, {"Success", p.Success, p.SuccessTint}, {"Warning", p.Warning, p.WarningTint}, {"Danger", p.Danger, p.DangerTint}} {
			check(s.name, s.fg, 4.5, map[string]c{"Chrome": p.Chrome, "Content": p.Content, s.name + "Tint": s.tint})
		}
		code := map[string]c{"Content": p.Content, "CurrentLine": p.CurrentLine, "Diff.Add": p.Diff.Add, "Diff.Del": p.Diff.Del}
		for _, s := range syntaxChecks(&p.Syntax) {
			check("Syntax."+s.name, *s.fg, s.need, code)
		}
	}
	return out
}

// syntaxCheck is a syntax role and the contrast it needs on code's
// grounds (Content, CurrentLine and the diff lines).
type syntaxCheck struct {
	name string
	fg   *color.NRGBA
	need float64
}

// syntaxChecks are y's roles with their floors: 3:1 for comments and
// punctuation, 4.5:1 for the rest. Check reports them and a Scheme's
// Theme conforms them, so the two cannot drift apart.
func syntaxChecks(y *SyntaxColors) []syntaxCheck {
	return []syntaxCheck{
		{"Keyword", &y.Keyword, 4.5}, {"Control", &y.Control, 4.5},
		{"Type", &y.Type, 4.5}, {"Func", &y.Func, 4.5}, {"Method", &y.Method, 4.5},
		{"Variable", &y.Variable, 4.5}, {"Parameter", &y.Parameter, 4.5}, {"Property", &y.Property, 4.5},
		{"Builtin", &y.Builtin, 4.5}, {"Constant", &y.Constant, 4.5}, {"Number", &y.Number, 4.5},
		{"String", &y.String, 4.5}, {"Escape", &y.Escape, 4.5},
		{"Comment", &y.Comment, 3}, {"DocComment", &y.DocComment, 3},
		{"Operator", &y.Operator, 4.5}, {"Punctuation", &y.Punctuation, 3},
		{"Tag", &y.Tag, 4.5}, {"Attribute", &y.Attribute, 4.5},
		{"Preprocessor", &y.Preprocessor, 4.5}, {"Annotation", &y.Annotation, 4.5},
		{"Heading", &y.Heading, 4.5}, {"Link", &y.Link, 4.5},
		{"Namespace", &y.Namespace, 4.5}, {"Todo", &y.Todo, 4.5},
		{"Label", &y.Label, 4.5}, {"FormatVerb", &y.FormatVerb, 4.5},
		{"StructTag", &y.StructTag, 4.5}, {"TypeParameter", &y.TypeParameter, 4.5},
	}
}

func merge[K comparable, V any](a, b map[K]V) map[K]V {
	out := make(map[K]V, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
