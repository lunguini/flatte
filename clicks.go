package flatte

import "time"

// clickInterval is how soon a press must follow the last to count as its
// next click: the platforms' default double-click time.
const clickInterval = 500 * time.Millisecond

// clickCounter numbers a cell host's presses as a window numbers its own
// (MouseEvent.Clicks): a press of the same button on the same cell within
// clickInterval of the last is its next click — 2 a double click, 3 a
// triple — and any other press is a first.
type clickCounter struct {
	at     time.Time
	x, y   int
	button MouseButton
	n      int
}

func (c *clickCounter) count(m *MouseEvent, now time.Time) {
	if m.Action != MousePress || m.Clicks != 0 || (m.Button != MouseLeft && m.Button != MouseMiddle && m.Button != MouseRight) {
		return
	}
	if c.n > 0 && m.Button == c.button && m.X == c.x && m.Y == c.y && now.Sub(c.at) <= clickInterval {
		c.n++
	} else {
		c.n = 1
	}
	c.at, c.x, c.y, c.button = now, m.X, m.Y, m.Button
	m.Clicks = c.n
}

// countClicks is count for an event of any kind.
func (c *clickCounter) countClicks(event Event, now time.Time) Event {
	if m, ok := event.(MouseEvent); ok {
		c.count(&m, now)
		return m
	}
	return event
}
