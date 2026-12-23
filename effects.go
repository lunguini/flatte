package flatte

import (
	"context"
	"os/exec"
	"sync"
	"time"
)

// Go runs work off-loop and folds its result back into state as one named
// update through Effects-owned context and transport. A zero Effects value
// has no update transport, so Go does not start work on it.
func Go[S, T any](fx Effects[S], name string, work func(context.Context) (T, error), fold func(*S, T, error)) {
	if !fx.hasUpdateTransport() {
		return
	}
	fx.spawn(name, func() {
		ctx := fx.Ctx()
		value, err := work(ctx)
		if ctx.Err() != nil {
			return
		}
		fx.Send(Named(name, func(s *S) { fold(s, value, err) }))
	})
}

// Send queues a state update for application on the loop goroutine. It
// returns false when update is nil, the Effects value has no update channel,
// or its context has been cancelled before the update could be queued.
// Send may block while waiting for a receiver; cancellation unblocks it.
// It is safe to call on a zero Effects value. Call Send from off-loop work;
// Handle, View, and fold callbacks already run on the loop and must mutate
// state directly rather than queueing work back to themselves.
func (fx Effects[S]) Send(update StateUpdate[S]) bool {
	return fx.send(fx.Ctx(), update)
}

// send is the internal variant used by scoped helpers so cancellation of a
// child scope can unblock a send even while the parent loop remains alive.
func (fx Effects[S]) send(ctx context.Context, update StateUpdate[S]) bool {
	if update == nil || (fx.updates == nil && fx.sendUpdate == nil) {
		return false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-ctx.Done():
		return false
	default:
	}
	if fx.sendUpdate != nil {
		return fx.sendUpdate(ctx, update)
	}
	select {
	case fx.updates <- update:
		return true
	case <-ctx.Done():
		return false
	}
}

// trySend is the non-blocking form used by actions completed on the loop
// goroutine itself, where waiting for a full update queue would deadlock the
// loop.
func (fx Effects[S]) trySend(update StateUpdate[S]) bool {
	if update == nil || (fx.updates == nil && fx.sendUpdate == nil) {
		return false
	}
	ctx := fx.Ctx()
	select {
	case <-ctx.Done():
		return false
	default:
	}
	if fx.trySendUpdate != nil {
		return fx.trySendUpdate(update)
	}
	if fx.sendUpdate != nil {
		return fx.sendUpdate(ctx, update)
	}
	select {
	case fx.updates <- update:
		return true
	default:
		return false
	}
}

// Exec releases the terminal (cooked mode, main screen), runs cmd
// attached to it, restores the terminal, and applies the named fold with
// the command's error — all synchronously on the loop goroutine: the TUI
// is paused while cmd runs, exactly like shelling out to $EDITOR. cmd's
// stdin/stdout default to Run's input/output and stderr to os.Stderr,
// each only when unset. Loop-goroutine-only, like all effects; no-op on
// a zero Effects value.
func Exec[S any](fx Effects[S], name string, cmd *exec.Cmd, fold func(*S, error)) {
	if fx.enqueue == nil {
		// A host that cannot exec still answers, so an app waiting on
		// the fold does not hang.
		update := Named(name, func(s *S) { fold(s, ErrUnsupported) })
		if !fx.trySend(update) && (fx.updates != nil || fx.sendUpdate != nil) {
			ctx := fx.Ctx()
			go fx.send(ctx, update)
		}
		return
	}
	fx.enqueue(action{exec: &execAction{
		cmd: cmd,
		done: func(err error) {
			update := Named(name, func(s *S) { fold(s, err) })
			if !fx.trySend(update) {
				// The updates channel is full (a burst of async results
				// landed during the exec). Spill to a goroutine instead of
				// deadlocking the loop against its own channel.
				ctx := fx.Ctx()
				go func() {
					fx.send(ctx, update)
				}()
			}
		},
	}})
}

// Every sends a named update on a fixed interval until the loop context is
// cancelled. Timing comes from the Clock (real ticker by default; a fake
// clock drives it deterministically under test). It returns
// ErrInvalidInterval when interval is zero or negative and does not register
// a ticker.
//
// Every has no name-based cancellation of its own — Cancel only stops
// Latest work. To stop or re-arm a ticker (pause/resume, changing the
// interval), start it through a Scope (ScopeEvery) and cancel the scope;
// flat-game dogfoods exactly this for pause/resume/restart.
func Every[S any](fx Effects[S], name string, interval time.Duration, fold func(*S, time.Time)) error {
	if interval <= 0 {
		return ErrInvalidInterval
	}
	if !fx.hasUpdateTransport() {
		return nil
	}
	clk := fx.clock
	if clk == nil {
		clk = realClock{}
	}
	ctx := fx.Ctx()
	clk.Tick(ctx, interval, func(now time.Time) {
		update := Named(name, func(s *S) { fold(s, now) })
		fx.Send(update)
	})
	return nil
}

// Stream runs a long-lived source that emits many values over time; each
// emitted value becomes one named update. The source must return when its
// context is cancelled.
func Stream[S, T any](fx Effects[S], name string, source func(context.Context, func(T)), fold func(*S, T)) {
	if !fx.hasUpdateTransport() {
		return
	}
	ctx := fx.context()
	fx.spawn(name, func() {
		source(ctx, func(value T) {
			update := Named(name, func(s *S) { fold(s, value) })
			fx.Send(update)
		})
	})
}

// Latest is Go with supersede-by-name semantics: starting new work under a
// name cancels any in-flight work under the same name, and a superseded
// result is dropped even if it was already queued. This replaces manual
// generation counters for request/response races.
//
// Without an update transport it does nothing. With a transport but no
// registry, it degrades to Go.
func Latest[S, T any](fx Effects[S], name string, work func(context.Context) (T, error), fold func(*S, T, error)) {
	if !fx.hasUpdateTransport() {
		return
	}
	if fx.latest == nil {
		Go(fx, name, work, fold)
		return
	}
	ctx, entry := fx.latest.replace(name, fx.context())
	fx.spawn(name, func() {
		value, err := work(ctx)
		if ctx.Err() != nil {
			// Superseded, Cancelled, or parent shutdown. release is
			// identity-checked, so it only removes the entry when replace or
			// cancel has not already done so (parent shutdown).
			fx.latest.release(name, entry)
			return
		}
		// The entry must stay registered until the update is APPLIED, not
		// merely sent: as long as the update sits in the queue, a newer
		// Latest call must still find this generation to cancel so the
		// apply-time ctx.Err() guard can drop the stale result.
		update := Named(name, func(s *S) {
			defer fx.latest.release(name, entry)
			if ctx.Err() != nil {
				return // superseded or cancelled after queueing
			}
			fold(s, value, err)
		})
		if !fx.send(ctx, update) {
			fx.latest.release(name, entry)
		}
	})
}

// Cancel stops in-flight Latest work under name, if any. It does not affect
// Every tickers — those stop through the Scope that started them (see
// Every's doc).
func Cancel[S any](fx Effects[S], name string) {
	if fx.latest == nil {
		return
	}
	fx.latest.cancel(name)
}

func (fx Effects[S]) hasUpdateTransport() bool {
	return fx.updates != nil || fx.sendUpdate != nil
}

func (fx Effects[S]) context() context.Context {
	if fx.ctx == nil {
		return context.Background()
	}
	return fx.ctx
}

// Ctx returns the loop's context, defaulting to context.Background() if
// none is set (e.g., in tests using the zero Effects value). Use this to
// derive child contexts for scoped async work — context.WithCancel(fx.Ctx())
// gives you a cancellable handle for per-screen or per-selection goroutines.
func (fx Effects[S]) Ctx() context.Context {
	return fx.context()
}

// latestEntry identifies one generation of Latest work. Its pointer identity
// is what lets release distinguish "my entry" from a newer replacement.
type latestEntry struct {
	cancel context.CancelFunc
}

// latestRegistry tracks the in-flight cancellation handle per Latest name.
//
// Lifecycle contract: replace registers a new generation, cancelling and
// superseding any previous one under the same name. An entry leaves the map
// in exactly one of three ways: replace (superseded by a newer generation),
// cancel (explicit Cancel call), or release (the owning generation's update
// was applied, or its goroutine exited on a cancelled context). An entry is
// deliberately kept while its update sits unapplied in the queue, so a newer
// Latest call can still cancel it and the apply-time guard drops the stale
// result. release is identity-checked so a slow old goroutine can never
// evict a newer generation's entry.
type latestRegistry struct {
	mu      sync.Mutex
	entries map[string]*latestEntry
}

func newLatestRegistry() *latestRegistry {
	return &latestRegistry{entries: make(map[string]*latestEntry)}
}

// replace cancels any existing work under name and returns a fresh child
// context registered under that name, plus the entry identifying this
// generation for a later release.
func (r *latestRegistry) replace(name string, parent context.Context) (context.Context, *latestEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry, ok := r.entries[name]; ok {
		entry.cancel()
	}
	ctx, cancel := context.WithCancel(parent)
	entry := &latestEntry{cancel: cancel}
	r.entries[name] = entry
	return ctx, entry
}

func (r *latestRegistry) cancel(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry, ok := r.entries[name]; ok {
		entry.cancel()
		delete(r.entries, name)
	}
}

// release removes the entry under name only if it is still owner's own
// generation; entries already superseded or cancelled are left alone.
func (r *latestRegistry) release(name string, owner *latestEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.entries[name] == owner {
		delete(r.entries, name)
	}
}
