// Command flat-settings is a settings form built from controls — a text
// field, a switch, a checkbox, radio buttons, a slider, a dropdown, and
// buttons — driven by the keyboard (a focus ring) and the mouse, the same
// in a terminal and, with -gui, in a native window.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/lunguini/flatte"
	"github.com/lunguini/flatte/flatui"
	"github.com/lunguini/flatte/flatui/layout"
	"github.com/lunguini/flatte/window"
)

// Focus stops, in Tab order; their node IDs are fieldIDs.
const (
	fieldName = iota
	fieldNotify
	fieldSounds
	fieldTheme
	fieldVolume
	fieldLanguage
	fieldReset
	fieldSave
	fieldCount
)

var fieldIDs = [fieldCount]string{"name", "notify", "sounds", "theme", "volume", "language", "reset", "save"}

var themes = []string{"System", "Light", "Dark"}

// Settings are the values the form edits.
type Settings struct {
	Name          string
	Notifications bool
	Sounds        bool
	Theme         int
	Volume        float64
	Language      int
}

func defaults() Settings {
	return Settings{Name: "Ada", Notifications: true, Sounds: true, Volume: 0.6}
}

// State is the form: each control's own flatui state (worked through its
// Handle), the focus, the saved settings and the status line.
type State struct {
	focus    flatui.FocusRing
	name     flatui.TextField
	notify   flatui.Toggle
	sounds   flatui.Toggle // disabled while notifications are off
	theme    flatui.Select // inline: a radio group
	volume   flatui.Slider
	language flatui.Select
	saved    Settings
	status   string
}

func NewState() *State {
	s := &State{}
	s.focus.SetCount(fieldCount)
	s.theme.SetOptions(themes)
	s.theme.SetInline(true)
	s.language.SetOptions([]string{"English", "Français", "Deutsch", "Español", "日本語"})
	s.apply(defaults())
	s.saved = s.current()
	return s
}

// apply loads settings into the form.
func (s *State) apply(v Settings) {
	s.name.Value = v.Name
	s.name.SetCursor(len(v.Name))
	s.notify.Checked, s.sounds.Checked = v.Notifications, v.Sounds
	s.theme.Select(v.Theme)
	s.volume.Value = v.Volume
	s.language.Select(v.Language)
	s.sync()
}

// sync follows up a change: sounds play only with notifications on.
func (s *State) sync() { s.sounds.Disabled = !s.notify.Checked }

// current is the form's settings now.
func (s *State) current() Settings {
	return Settings{Name: s.name.Value, Notifications: s.notify.Checked, Sounds: s.sounds.Checked,
		Theme: s.theme.Selected(), Volume: s.volume.Value, Language: s.language.Selected()}
}

func (s *State) dirty() bool { return s.current() != s.saved }

func (s *State) save() {
	s.saved = s.current()
	s.status = "Saved."
}

func (s *State) reset() {
	s.apply(defaults())
	s.status = "Reset to defaults."
}

// control is focus stop f's flatui control, nil for the name field and
// the buttons.
func (s *State) control(f int) interface {
	Handle(id string, ev flatte.Event) bool
} {
	switch f {
	case fieldNotify:
		return &s.notify
	case fieldSounds:
		return &s.sounds
	case fieldTheme:
		return &s.theme
	case fieldVolume:
		return &s.volume
	case fieldLanguage:
		return &s.language
	}
	return nil
}

func Handle(s *State, ev flatte.Event, fx flatte.Effects[State]) {
	switch e := ev.(type) {
	case flatte.KeyEvent:
		handleKey(s, e, fx)
	case flatte.MouseEvent:
		handleMouse(s, e)
	case flatte.LayoutEvent, flatte.FocusEvent:
		s.language.Handle(fieldIDs[fieldLanguage], ev)
	case flatte.PasteEvent:
		if s.focus.Focused(fieldName) {
			s.name.InsertText(e.Text)
		}
	}
	s.sync()
}

// handleKey gives an open dropdown, then the focused control, its keys
// (each control's Handle is the whole of it: Space flips a switch, the
// arrows step the theme and the volume); Tab, ↑/↓ move focus, Enter and
// Space press a button, Esc quits.
func handleKey(s *State, key flatte.KeyEvent, fx flatte.Effects[State]) {
	if s.language.IsOpen() && s.language.Handle(fieldIDs[fieldLanguage], key) {
		return
	}
	if f := s.focus.Index(); f != fieldName && key.Key != flatte.KeyTab {
		if c := s.control(f); c != nil && c.Handle(fieldIDs[f], key) {
			return
		}
	}
	switch key.Key {
	case flatte.KeyEscape, flatte.KeyCtrlC:
		fx.Quit()
		return
	case flatte.KeyTab:
		if key.Mod.Contains(flatte.ModShift) {
			s.focus.Prev()
		} else {
			s.focus.Next()
		}
		return
	}
	if s.focus.Focused(fieldName) {
		editName(s, key)
		return
	}
	switch {
	case key.Key == flatte.KeyUp:
		s.focus.Prev()
	case key.Key == flatte.KeyDown:
		s.focus.Next()
	case key.Key == flatte.KeyEnter, key.Key == flatte.KeyCharacter && key.Rune == ' ':
		switch s.focus.Index() {
		case fieldReset:
			s.reset()
		case fieldSave:
			s.save()
		}
	}
}

// editName is the name field's editing keys: TextField's own editing
// (line start/end, words, selection), with Enter and Down moving on.
func editName(s *State, key flatte.KeyEvent) {
	if key.Key == flatte.KeyEnter || key.Key == flatte.KeyDown {
		s.focus.Next()
		return
	}
	s.name.Edit(key)
}

// handleMouse gives each control its pointer events (an open dropdown
// every one, the slider its drag wherever it goes); a press focuses what
// it hits, by the pointer (no ring), and presses a button.
func handleMouse(s *State, m flatte.MouseEvent) {
	press := m.Action == flatte.MousePress && m.Button == flatte.MouseLeft
	if s.language.Captures(m) && s.language.Handle(fieldIDs[fieldLanguage], m) {
		return
	}
	if s.volume.Handle(fieldIDs[fieldVolume], m) {
		if press {
			s.focus.Point(fieldVolume)
		}
		return
	}
	if s.name.HandleMouse(fieldIDs[fieldName], m) {
		if press {
			s.focus.Point(fieldName)
		}
		return
	}
	for f, id := range fieldIDs {
		if m.Target != id && !strings.HasPrefix(m.Target, id+":") {
			continue
		}
		if press {
			s.focus.Point(f)
		}
		if c := s.control(f); c != nil {
			c.Handle(id, m)
			return
		}
		switch {
		case !press:
		case f == fieldReset:
			s.reset()
		case f == fieldSave:
			s.save()
		}
		return
	}
}

// labelWidth is the width of the left column of field names.
const labelWidth = 15

// field is one form row: its name and its control.
func field(name string, control layout.Node) layout.Node {
	return layout.Row{Children: []layout.Node{
		layout.Label{NodeBase: layout.NodeBase{W: layout.Fixed(labelWidth)}, Text: name, Style: layout.TextStyle{Role: layout.TextSubtle}},
		control,
	}}
}

func View(s *State, _ flatte.RenderContext) flatte.Frame {
	// A text field shows focus by its caret either way; the others ring
	// only when the keyboard focused them.
	v, f := s.current(), s.focus.Ring
	name := s.name.Layout(fieldIDs[fieldName], s.focus.Focused(fieldName))
	name.Clearable = true
	name.W = layout.Fixed(24)
	notify := s.notify.Layout(fieldIDs[fieldNotify], layout.ToggleSwitch, onOff(v.Notifications), f(fieldNotify))
	notify.Tooltip = "Show a banner when something needs you"
	sounds := s.sounds
	sounds.Checked = sounds.Checked && !sounds.Disabled // off while it cannot play
	volume := s.volume.Layout(fieldIDs[fieldVolume], f(fieldVolume))
	volume.W = layout.Fixed(24)
	status := s.status
	if s.dirty() {
		status = "Unsaved changes."
	}
	return flatte.Frame{Root: flatui.CardLayout(
		layout.Label{Text: "Settings", Style: layout.TextStyle{Role: layout.TextTitle}},
		layout.Label{},
		field("Name", name),
		layout.Label{},
		field("Notifications", notify),
		field("", sounds.Layout(fieldIDs[fieldSounds], layout.ToggleCheckbox, "Play sounds", f(fieldSounds))),
		layout.Label{},
		field("Theme", s.theme.LayoutRadios(fieldIDs[fieldTheme], f(fieldTheme), false)),
		field("Volume", layout.Row{Children: []layout.Node{
			volume,
			layout.Label{Text: fmt.Sprintf("  %3.0f%%", v.Volume*100)},
		}}),
		field("Language", s.language.Layout(fieldIDs[fieldLanguage], f(fieldLanguage))),
		layout.NewSpacer(),
		layout.Row{NodeBase: layout.NodeBase{Gap: 2}, Children: []layout.Node{
			layout.Label{NodeBase: layout.NodeBase{W: layout.Grow(1)}, Text: status, Style: layout.TextStyle{Role: layout.TextSubtle}},
			layout.Button{NodeBase: layout.NodeBase{ID: fieldIDs[fieldReset], Tooltip: "Restore the defaults"}, Label: "Reset", Focused: f(fieldReset)},
			layout.Button{NodeBase: layout.NodeBase{ID: fieldIDs[fieldSave], Tooltip: "Keep these settings"}, Label: "Save", Default: true, Disabled: !s.dirty(), Focused: f(fieldSave)},
		}},
		layout.Label{},
		layout.Label{Text: "tab focus  space/enter change  ←/→ adjust  esc quit", Style: layout.TextStyle{Role: layout.TextSubtle}},
	)}
}

func onOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

func main() {
	gui := false
	if window.Supported() {
		flag.BoolVar(&gui, "gui", false, "run in a native window instead of the terminal")
	}
	flag.Parse()
	app := flatte.App[State]{State: NewState(), Handle: Handle, View: View}
	runOptions := []flatte.Option{flatte.WithMouse(flatte.MouseModeCellMotion), flatte.WithoutDefaultQuit()}
	if gui {
		runOptions = append(runOptions, window.Options{Title: "Settings", Width: 64, Height: 22})
	}
	err := flatte.Run(context.Background(), app, runOptions...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
