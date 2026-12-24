package flatte

import "context"

// Sub projects fx onto a part of the state that has its own lifetime, such
// as one window's state in an app with many: the returned Effects[T] runs
// Go, Latest, Stream, Every, Exec, dialogs and Scopes like fx, and each of
// its updates applies to at(s) on the loop goroutine, as it applies. When at
// returns nil there (the window closed), the update is dropped and the
// Sub's work stops: its context is cancelled, so in-flight work, tickers and
// streams end, and anything already queued is dropped too. Stop does the
// same at once, for a part removed before any update notices.
//
// Make a Sub once per part, when the part is made, and keep it with the
// part: each Sub has its own Latest names and its own context, so two
// windows' Latest("lint") never supersede each other and closing one leaves
// the other's work running. Updates keep their names (the Tracer sees
// "lint", not a window's), and host services (quit, clipboard,
// notifications, desktop commands) are fx's. A Sub of a zero Effects value
// has no transport either, so its helpers start nothing.
func Sub[S, T any](fx Effects[S], at func(*S) *T) Effects[T] {
	ctx, stop := context.WithCancel(fx.context())
	sub := Effects[T]{
		ctx:      ctx,
		stop:     stop,
		quit:     fx.quit,
		enqueue:  fx.enqueue,
		latest:   newLatestRegistry(),
		dispatch: fx.dispatch,
		clock:    fx.clock,

		setClipboard:  fx.setClipboard,
		readClipboard: fx.readClipboard,
		dialogs:       fx.dialogs,
		notify:        fx.notify,
		beep:          fx.beep,
		focusWindow:   fx.focusWindow,
		desktop:       fx.desktop,
		caps:          fx.caps,
		catch:         fx.catch,
	}
	if !fx.hasUpdateTransport() {
		return sub
	}
	lift := func(update StateUpdate[T]) StateUpdate[S] {
		return Named(update.Name(), func(s *S) {
			if ctx.Err() != nil {
				return // stopped after queueing
			}
			t := at(s)
			if t == nil {
				stop()
				return
			}
			update.Apply(t)
		})
	}
	sub.sendUpdate = func(sendCtx context.Context, update StateUpdate[T]) bool {
		return fx.send(sendCtx, lift(update))
	}
	sub.trySendUpdate = func(update StateUpdate[T]) bool {
		return fx.trySend(lift(update))
	}
	return sub
}

// Stop ends the work of Effects made by Sub: its context is cancelled, so
// in-flight work, tickers and streams end and updates already queued are
// dropped. Call it when the part the Sub projects is removed. It does
// nothing on other Effects (the loop's own stop with Quit).
func (fx Effects[S]) Stop() {
	if fx.stop != nil {
		fx.stop()
	}
}
