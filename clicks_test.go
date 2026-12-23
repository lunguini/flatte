package flatte

import (
	"testing"
	"time"
)

func TestClickCounterNumbersPresses(t *testing.T) {
	var c clickCounter
	start := time.Unix(0, 0)
	press := func(x int, button MouseButton, after time.Duration) int {
		m := MouseEvent{X: x, Y: 1, Button: button, Action: MousePress}
		c.count(&m, start.Add(after))
		return m.Clicks
	}
	for _, step := range []struct {
		x      int
		button MouseButton
		after  time.Duration
		want   int
	}{
		{3, MouseLeft, 0, 1},
		{3, MouseLeft, 200 * time.Millisecond, 2},
		{3, MouseLeft, 400 * time.Millisecond, 3},
		{3, MouseLeft, 1000 * time.Millisecond, 1},  // too late
		{4, MouseLeft, 1100 * time.Millisecond, 1},  // another cell
		{4, MouseRight, 1200 * time.Millisecond, 1}, // another button
		{4, MouseRight, 1300 * time.Millisecond, 2},
	} {
		if got := press(step.x, step.button, step.after); got != step.want {
			t.Fatalf("press at %d (%v, +%v) = %d clicks, want %d", step.x, step.button, step.after, got, step.want)
		}
	}
	// Releases, motion, the wheel, and a count the host gave are left alone.
	for _, m := range []MouseEvent{
		{Action: MouseRelease, Button: MouseLeft},
		{Action: MouseMotion, Button: MouseLeft},
		{Action: MousePress, Button: MouseWheelUp},
		{Action: MousePress, Button: MouseLeft, Clicks: 5},
	} {
		was := m.Clicks
		got := c.countClicks(m, start).(MouseEvent)
		if got.Clicks != was {
			t.Errorf("%+v counted as %d clicks", m, got.Clicks)
		}
	}
	if got := c.countClicks(KeyEvent{Key: KeyEnter}, start); got != (KeyEvent{Key: KeyEnter}) {
		t.Errorf("a key came back as %+v", got)
	}
}
