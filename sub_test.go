package flatte

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

// windowsState is an app with parts that come and go, as windows do.
type windowsState struct {
	windows map[string]*testState
}

func subEffects(t *testing.T) (Effects[windowsState], chan StateUpdate[windowsState]) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	updates := make(chan StateUpdate[windowsState], 16)
	return newEffects(ctx, updates, nil), updates
}

func windowAt(id string) func(*windowsState) *testState {
	return func(s *windowsState) *testState { return s.windows[id] }
}

func receiveWindowsUpdate(t *testing.T, updates chan StateUpdate[windowsState]) StateUpdate[windowsState] {
	t.Helper()
	select {
	case u := <-updates:
		return u
	case <-time.After(10 * time.Second):
		t.Fatal("no update arrived")
		return nil
	}
}

func TestSubFoldsIntoItsPart(t *testing.T) {
	fx, updates := subEffects(t)
	state := windowsState{windows: map[string]*testState{"a": {}, "b": {}}}
	a := Sub(fx, windowAt("a"))

	Go(a, "load", func(context.Context) (int, error) { return 7, nil },
		func(s *testState, v int, _ error) { s.count = v })
	u := receiveWindowsUpdate(t, updates)
	if u.Name() != "load" {
		t.Fatalf("update name = %q, want the Sub's own name load", u.Name())
	}
	u.Apply(&state)
	if state.windows["a"].count != 7 || state.windows["b"].count != 0 {
		t.Fatalf("counts a=%d b=%d, want 7 and 0", state.windows["a"].count, state.windows["b"].count)
	}
}

func TestSubDropsFoldsForAClosedPartAndStopsItsWork(t *testing.T) {
	fx, updates := subEffects(t)
	state := windowsState{windows: map[string]*testState{"a": {}}}
	a := Sub(fx, windowAt("a"))

	Go(a, "load", func(context.Context) (int, error) { return 7, nil },
		func(s *testState, v int, _ error) { s.count = v })
	u := receiveWindowsUpdate(t, updates)
	closed := state.windows["a"]
	delete(state.windows, "a") // the window closes before its result lands
	u.Apply(&state)
	if closed.count != 0 {
		t.Fatalf("a closed window's fold ran: count = %d", closed.count)
	}
	if a.Ctx().Err() == nil {
		t.Fatal("a closed window's Sub context is still live")
	}
	if fx.Ctx().Err() != nil {
		t.Fatal("dropping a closed window's fold cancelled the app's context")
	}
	var started atomic.Int32
	Go(a, "late", func(context.Context) (int, error) { started.Add(1); return 0, nil },
		func(*testState, int, error) {})
	select {
	case u := <-updates:
		t.Fatalf("a stopped Sub queued %q", u.Name())
	case <-time.After(20 * time.Millisecond):
	}
}

func TestSubStopDropsQueuedUpdatesAndCancelsTickers(t *testing.T) {
	fx, updates := subEffects(t)
	state := windowsState{windows: map[string]*testState{"a": {}}}
	a := Sub(fx, windowAt("a"))
	clock := &capturingClock{}
	a.clock = clock

	if err := Every(a, "tick", time.Second, func(s *testState, _ time.Time) { s.count++ }); err != nil {
		t.Fatal(err)
	}
	clock.fire(time.Unix(1, 0))
	queued := receiveWindowsUpdate(t, updates)
	a.Stop()
	if clock.ctx.Err() == nil {
		t.Fatal("Stop left the Sub's ticker running")
	}
	queued.Apply(&state)
	if state.windows["a"].count != 0 {
		t.Fatalf("a tick queued before Stop applied: count = %d", state.windows["a"].count)
	}
	var plain Effects[int]
	plain.Stop() // no-op on Effects not made by Sub
}

func TestSubLatestNamesAreTheirOwn(t *testing.T) {
	fx, updates := subEffects(t)
	state := windowsState{windows: map[string]*testState{"a": {}, "b": {}}}
	a, b := Sub(fx, windowAt("a")), Sub(fx, windowAt("b"))
	fold := func(s *testState, v int, _ error) { s.count = v }

	Latest(a, "lint", func(context.Context) (int, error) { return 1, nil }, fold)
	first := receiveWindowsUpdate(t, updates)
	Latest(b, "lint", func(context.Context) (int, error) { return 2, nil }, fold)
	second := receiveWindowsUpdate(t, updates)
	first.Apply(&state)
	second.Apply(&state)
	if state.windows["a"].count != 1 || state.windows["b"].count != 2 {
		t.Fatalf("counts a=%d b=%d: one window's Latest superseded the other's", state.windows["a"].count, state.windows["b"].count)
	}

	Latest(a, "lint", func(context.Context) (int, error) { return 3, nil }, fold)
	stale := receiveWindowsUpdate(t, updates)
	Latest(a, "lint", func(context.Context) (int, error) { return 4, nil }, fold)
	receiveWindowsUpdate(t, updates).Apply(&state)
	stale.Apply(&state)
	if state.windows["a"].count != 4 {
		t.Fatalf("a count = %d, want the latest 4 within one Sub", state.windows["a"].count)
	}
}

func TestSubScopesDeriveFromTheSub(t *testing.T) {
	fx, _ := subEffects(t)
	a := Sub(fx, windowAt("a"))
	scope := NewScope(a, "watch")
	a.Stop()
	if scope.Ctx().Err() == nil {
		t.Fatal("a scope made from a Sub outlived its Stop")
	}
}

func TestSubOfASubProjectsTwice(t *testing.T) {
	type pane struct{ n int }
	type win struct{ panes map[int]*pane }
	type app struct{ wins map[string]*win }
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	appUpdates := make(chan StateUpdate[app], 4)
	root := newEffects(ctx, appUpdates, nil)
	w := Sub(root, func(s *app) *win { return s.wins["w"] })
	p := Sub(w, func(s *win) *pane { return s.panes[2] })
	Go(p, "p", func(context.Context) (int, error) { return 5, nil },
		func(s *pane, v int, _ error) { s.n = v })
	state := app{wins: map[string]*win{"w": {panes: map[int]*pane{2: {}}}}}
	select {
	case u := <-appUpdates:
		u.Apply(&state)
	case <-time.After(10 * time.Second):
		t.Fatal("no update arrived")
	}
	if state.wins["w"].panes[2].n != 5 {
		t.Fatalf("nested Sub fold missed: %d", state.wins["w"].panes[2].n)
	}
}

func TestSubOnLoopActionsDoNotWait(t *testing.T) {
	updates := make(chan StateUpdate[windowsState], 1)
	fx := newHarnessEffectsForTest[windowsState](context.Background(), updates, nil, nil, nil)
	a := Sub(fx, windowAt("a"))
	var got error
	Exec(a, "edit", nil, func(_ *testState, err error) { got = err })
	state := windowsState{windows: map[string]*testState{"a": {}}}
	select {
	case u := <-updates:
		u.Apply(&state)
	default:
		t.Fatal("Exec on a Sub sent no update on a host that cannot exec")
	}
	if !errors.Is(got, ErrUnsupported) {
		t.Fatalf("Exec error = %v, want ErrUnsupported", got)
	}
}

func TestSubOfZeroEffectsStartsNothing(t *testing.T) {
	var fx Effects[windowsState]
	a := Sub(fx, windowAt("a"))
	var started atomic.Int32
	Go(a, "go", func(context.Context) (int, error) { started.Add(1); return 0, nil },
		func(*testState, int, error) {})
	if a.Send(Named("x", func(*testState) {})) || started.Load() != 0 {
		t.Fatal("a Sub of zero Effects has a transport")
	}
}

// capturingClock keeps the one ticker registered with it, to fire by hand.
type capturingClock struct {
	ctx context.Context
	f   func(time.Time)
}

func (c *capturingClock) Tick(ctx context.Context, _ time.Duration, f func(time.Time)) {
	c.ctx, c.f = ctx, f
}

func (c *capturingClock) fire(now time.Time) {
	if c.ctx.Err() == nil {
		c.f(now)
	}
}
