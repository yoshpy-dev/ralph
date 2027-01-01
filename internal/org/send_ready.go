package org

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// How Send comes to type into a seat: herdr's idle/done wait, the screen
// check when that wait runs out (send_fallback.go), and, for a claude seat,
// the state Claude Code itself reports (claude_state.go), read before the
// pane lock and again under it (plan
// docs/plans/active/2026-12-31-seat-claude-state.md, "send の動き"; issue
// #386). Send's doc comment (verbs.go) is the contract.
//
// Claude's own state only ever holds a message back:
//
//	claude     herdr         Send
//	unreadable any           as with no such state
//	idle       idle, done    types
//	idle       working       types when the screen check finds it waiting for input
//	busy       idle, done    types when its screen is typeable (send_typeable.go)
//	busy       working       does not type
//	waiting    any           does not type
//
// "working" is herdr's wait running out of all but the reserve. A Send that
// keeps none types nothing then, whatever the state, and reads it only for
// its error (readStateForError). A seat Send does not type into for its state
// is looked at again, the read gap later, from herdr's wait on, until
// --timeout-ms runs out.

// sendRoute is how Send found the seat ready to type into. screen is the
// screen path, nil on herdr's path. claude is the state the seat was judged
// by, the one the `sent` event records when it is readable. seen is, for a
// busy seat, its screen at the second read before the pane lock, which the
// read under the lock must match. checked is set once the check before Enter
// ran, so Send can tell its refusal from the pause before Enter running out.
type sendRoute struct {
	screen  *sendScreenPath
	claude  claudeState
	seen    string
	checked bool
}

// details is what the `sent` event's Details say of the route: the screen
// path's (sendScreenPath.details), then `claude_state=<state> ` when Claude
// Code told it. A state kept over a failed read (claudeStateHold) is written
// as it was read.
func (r *sendRoute) details() string {
	details := r.screen.details()
	if r.claude.readable() {
		details += "claude_state=" + string(r.claude.status) + " "
	}
	return details
}

// sendWaiter gets one Send to a seat it may type into. reserve is what it
// keeps of timeoutMS for the screen check (sendScreenReserve).
type sendWaiter struct {
	o          *Org
	p          SendParams
	seat       SeatStatus
	name       string // the seat's herdr agent
	timeoutMS  int
	enterDelay time.Duration
	reserve    time.Duration

	// waited is true after herdr's first wait, and reserveUsed once the
	// reserve was spent on its one check.
	waited      bool
	reserveUsed bool

	// asked is true once this Send read claude's own state, whatever came of
	// it. hold keeps the last state Claude Code told. off is the unreadable
	// state of a latest read that ran out of time before any had told it:
	// claude is not called again with too little time left (timeToReadAgain).
	asked bool
	hold  claudeStateHold
	off   *claudeState

	// Why the latest look did not end in typing: refused is the refusal by
	// claude's own state, and check the screen check that did not find the
	// seat waiting for input. At most one is set. screen is the verdict on
	// the last screen read for a busy seat, for a later round with no time
	// to read it.
	refused string
	check   *sendScreenCheck
	screen  string
}

// ready waits until p may be typed into the seat, and returns the route and
// the func that releases the seat's pane lock, which it holds. Every error
// means that nothing was typed and the lock is free. On ctx, which ends at
// --timeout-ms, each round is: look at the seat; for a TASK, the approval
// check again, since the plan may have changed while Send waited (see Send's
// doc comment); the pane lock; and the look under it. A round that claude's
// own state refuses releases the lock and the next one starts after pause.
// Any other refusal is an error at once.
//
// The approval check here refuses before Send waits for the pane lock; the
// one Send runs under the lock, after ready, is the one that holds when it
// types. The watch gate is not run again.
func (w *sendWaiter) ready(ctx context.Context, isTask bool) (*sendRoute, func(), error) {
	for {
		route, err := w.look(ctx)
		if err != nil {
			return nil, nil, err
		}
		if route != nil {
			if isTask {
				if err := w.o.checkSendApproval(w.p); err != nil {
					return nil, nil, err
				}
			}
			unlock, err := w.takePaneLock(ctx)
			if err != nil {
				return nil, nil, err
			}
			ok, err := w.lookUnderLock(ctx, route)
			if ok {
				return route, unlock, nil
			}
			unlock()
			if err != nil {
				return nil, nil, err
			}
		}
		if !w.pause(ctx) {
			return nil, nil, fmt.Errorf("org: send: seat %q was not ready for a message within the --timeout-ms deadline of %d ms; nothing was typed; %s; %s",
				w.p.To, w.timeoutMS, w.refused, sendScreenNextSteps(w.p, w.name))
		}
	}
}

// look waits for herdr to report the seat idle or done and judges it by
// claude's own state. When herdr's wait runs out of all but the reserve, the
// reserve's check comes first (lookInReserve), and, unless the seat is ready
// by it, herdr's wait again for what is left of ctx: a seat that ends its
// turn within --timeout-ms still gets the message on herdr's path (AC11 of
// plan 2026-11-12-send-screen-fallback). It returns nil and no error for a
// seat claude's own state refuses (w.refused), and the error of herdr's wait
// when that fails.
func (w *sendWaiter) look(ctx context.Context) (*sendRoute, error) {
	ranOut, err := w.herdrWait(ctx)
	if ranOut {
		if route := w.lookInReserve(ctx); route != nil {
			return route, nil
		}
		_, err = w.herdrWait(ctx)
	}
	if err != nil {
		readNow := w.readStateForError(ctx)
		return nil, w.waitErr(ctx, err, readNow)
	}

	const herdr = "idle or done"
	state := w.claudeState(ctx, w.claudeReadLimit(ctx))
	switch state.status {
	case claudeStatusWaiting:
		w.refuse(state, herdr, sendScreenNotRead)
		return nil, nil
	case claudeStatusBusy:
		if !w.timeForRound(ctx, w.o.sendBusyMargin()) {
			verdict := "too little of --timeout-ms was left to read the screen twice"
			if w.screen != "" {
				verdict += " again; before that, " + w.screen
			}
			w.refuse(state, herdr, verdict)
			return nil, nil
		}
		screen, verdict := w.o.sendReadTwice(ctx, w.seat, w.o.sendReadTypeableScreen)
		if verdict != "" {
			w.screen = verdict
			w.refuse(state, herdr, verdict)
			return nil, nil
		}
		return &sendRoute{claude: state, seen: screen}, nil
	}
	return &sendRoute{claude: state}, nil
}

// herdrWait is herdr's idle/done wait. While the reserve is unspent and has
// not begun, the wait ends where the reserve begins (sendFirstWait), and
// ranOut reports that it did; the reserve is then spent. Otherwise it is a
// wait for what is left of ctx. The first one gets --timeout-ms (less the
// reserve) itself, since ctx began just before it.
//
// It waits for "idle" OR "done": live-probed herdr (v0.7.5) reports an
// interactive agent resting at its input prompt as "done" (turn finished),
// not "idle" -- waiting on "idle" alone times out against a perfectly
// receptive seat (found by the PR③ live smoke).
func (w *sendWaiter) herdrWait(ctx context.Context) (ranOut bool, err error) {
	first, timeout := !w.waited, time.Duration(w.timeoutMS)*time.Millisecond
	w.waited = true
	if w.reserve > 0 && !w.reserveUsed {
		wait := timeout - w.reserve
		if deadline, ok := ctx.Deadline(); ok && !first {
			wait = time.Until(deadline) - w.reserve
		}
		if wait > 0 {
			w.reserveUsed, err = w.o.sendFirstWait(ctx, w.name, wait)
			return w.reserveUsed, err
		}
	}
	waitMS := w.timeoutMS
	if !first {
		waitMS = capMSToContext(ctx, timeout)
	}
	_, err = w.o.Herdr.AgentWait(ctx, w.name, []string{"idle", "done"}, waitMS)
	return false, err
}

// lookInReserve is the one check of a seat herdr has not reported idle or
// done when the reserve begins: claude's own state, and, unless that refuses
// the seat, the screen check (D1). It returns the route of a seat that waits
// for input on its screen, and nil otherwise.
//
// The screen check gets at most half the reserve, so a herdr call in it that
// hangs still leaves the rest to herdr's next wait (AC11).
// sendScreenReserve keeps at least two read gaps and the pause before Enter,
// so the check always has the gap between its reads and half that pause for
// its herdr calls. The read of claude's state comes first and gets what the
// reserve has over one and a half gaps and that pause, at least half a gap,
// so a claude that never answers takes no send away that the screen check
// would let through. When that read and the check both use up their time,
// herdr's next wait has little left: 0.25 s at the defaults.
func (w *sendWaiter) lookInReserve(ctx context.Context) *sendRoute {
	gap := w.o.sendScreenReadGap()
	state := w.claudeState(ctx, w.reserve-gap-gap/2-w.enterDelay)
	if state.status == claudeStatusWaiting || state.status == claudeStatusBusy {
		w.refuse(state, "neither idle nor done", sendScreenNotRead)
		return nil
	}
	checkCtx, cancel := context.WithTimeout(ctx, w.reserve/2)
	defer cancel()
	check := w.o.checkSendScreen(checkCtx, w.seat, w.name)
	if check.idle {
		return &sendRoute{screen: &sendScreenPath{herdrState: check.herdrState}, claude: state}
	}
	check.verdict += w.claudeNote(state)
	w.refused, w.check = "", &check
	return nil
}

// readStateForError reads claude's own state once for the error of a herdr
// wait that ran to the --timeout-ms deadline, when this Send has not read it:
// one with no reserve (sendScreenReserve) whose seat herdr never reported
// idle or done. ctx is over by then, so the read gets a deadline of its own,
// claudeAgentsCallTimeout for all its calls, and Send ends that much later at
// most. A waiting or busy seat is named in the error (w.refused), and it then
// returns true; any other state leaves the error as it was. It is never a
// reason to type.
func (w *sendWaiter) readStateForError(ctx context.Context) bool {
	if w.asked || !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return false
	}
	state := w.claudeState(context.Background(), claudeAgentsCallTimeout)
	if state.status != claudeStatusWaiting && state.status != claudeStatusBusy {
		return false
	}
	w.refuse(state, "neither idle nor done", sendScreenNotRead)
	return true
}

// takePaneLock takes the seat's pane lock (pane_lock.go; plan
// 2026-11-07-org-seat-resume, D8) before the look under it, the last approval
// check, and the budget check, so that check measures what those waits left:
// a `ralph org resume`, or another Send, typing into this pane finishes
// before this one types. The wait is what is left of the --timeout-ms
// deadline, so it never outlasts it, and a lock still held then is refused
// with nothing typed. Send holds the lock until typeAndSubmit returns (Enter
// pressed and the submit confirmed, or a step failed) and releases it before
// it records the `sent` event.
func (w *sendWaiter) takePaneLock(ctx context.Context) (unlock func(), err error) {
	lock, err := w.o.acquirePaneLock(w.seat.PaneID, sendPaneLockWait(ctx))
	if err != nil {
		if isPaneLockHeld(err) {
			return nil, fmt.Errorf("org: send: another send or resume to the pane of seat %q (%s) is in progress and still held the pane's lock at the --timeout-ms deadline; nothing was typed: %w", w.p.To, w.seat.PaneID, err)
		}
		return nil, fmt.Errorf("org: send: take the lock of the pane of seat %q (%s); nothing was typed: %w", w.p.To, w.seat.PaneID, err)
	}
	return sync.OnceFunc(func() { _ = lock.release() }), nil
}

// lookUnderLock looks at the seat of route again, holding the pane lock.
// herdr's path waits for idle/done once more (sendWaitUnderLock) and then
// reads claude's own state, by which the seat is judged from here on. A busy
// seat needs its screen typeable, and the same as at the second read before
// the lock; one that was not busy then has no such read. When that read of
// the state fails and leaves none to go by, herdr's wait comes once more
// after it. The screen path reads claude's own state first, so a seat that
// opened a dialog is refused for that and not for its screen, and then the
// screen (sendScreenUnderLock); herdr still reports that seat working, so
// busy refuses it.
//
// ok is true when Send may type. Otherwise err is the error to end with, or
// nil when claude's own state refuses the seat (w.refused).
func (w *sendWaiter) lookUnderLock(ctx context.Context, route *sendRoute) (ok bool, err error) {
	herdr := "idle or done"
	if route.screen != nil {
		herdr = "neither idle nor done"
	} else if err := w.o.sendWaitUnderLock(ctx, w.p, w.seat, w.name, w.timeoutMS); err != nil {
		if route.claude.readable() {
			err = fmt.Errorf("%w; %s: claude agents --json: %s", err, sendReadBeforeWait, w.hold.text(route.claude))
		}
		return false, err
	}

	state := w.claudeState(ctx, w.claudeReadLimit(ctx))
	if route.screen == nil && !state.readable() && !state.unasked {
		// This read failed, and no waiting or busy state is kept over it, so
		// Send is about to type by herdr's word alone, also when an earlier
		// read said idle. The read may have taken seconds (a claude that does
		// not answer takes claudeAgentsCallTimeout), and nothing else would
		// see a turn that started in them. So herdr's wait comes right before
		// the typing, as it does with no such state (AC2). The state is not
		// read again after it.
		if err := w.o.sendWaitUnderLock(ctx, w.p, w.seat, w.name, w.timeoutMS); err != nil {
			return false, err
		}
	}
	refuse := func(verdict string) (bool, error) {
		verdict = "under the lock of its pane " + verdict
		if route.seen != "" && state.status == claudeStatusBusy {
			w.screen = verdict
		}
		w.refuse(state, herdr, verdict)
		return false, nil
	}
	switch {
	case state.status == claudeStatusWaiting, state.status == claudeStatusBusy && route.screen != nil:
		return refuse(sendScreenNotRead)
	case state.status == claudeStatusBusy && route.claude.status != claudeStatusBusy:
		return refuse("it turned busy, and there was no earlier read of the screen to compare")
	case state.status == claudeStatusBusy:
		screen, verdict := w.o.sendReadTypeableScreen(ctx, w.seat)
		if verdict != "" {
			return refuse(verdict)
		}
		if screen != route.seen {
			return refuse("the screen was not the one read before it")
		}
	case route.screen != nil:
		if err := w.o.sendScreenUnderLock(ctx, w.p, w.seat); err != nil {
			return false, w.withClaudeNote(err, state)
		}
	}
	route.claude = state
	return true, nil
}

// pause waits the read gap before the next round, and reports false, at once,
// when what is left of ctx is not enough for one (timeForRound). It asks for
// no margin: the seat may be idle in that round, and an idle seat needs none.
func (w *sendWaiter) pause(ctx context.Context) bool {
	return w.timeForRound(ctx, 0) && waitOrCtxDone(ctx, w.o.sendScreenReadGap()) == nil
}

// timeForRound reports whether ctx has more left than the read gap, which
// two reads of the screen and pause both take, the pause before Enter, and
// margin: sendBusyMargin before the two reads of a busy seat's screen. A
// round that starts can still end with too little left to type, since the
// calls in it take time too; Send's budget check then types nothing.
func (w *sendWaiter) timeForRound(ctx context.Context, margin time.Duration) bool {
	deadline, ok := ctx.Deadline()
	return !ok || time.Until(deadline) > w.o.sendScreenReadGap()+w.enterDelay+margin
}

// claudeState reads the seat's own state in at most limit, and gives the one
// to go by (claudeStateHold): a waiting or busy seat stays so when a later
// read fails. After a first read that ran out of time, it reads again only
// with timeToReadAgain, and gives that first one, as unasked, otherwise.
func (w *sendWaiter) claudeState(ctx context.Context, limit time.Duration) claudeState {
	w.asked = true
	if w.off != nil && !w.timeToReadAgain(ctx) {
		off := *w.off
		off.unasked = true
		return off
	}
	w.off = nil
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	read := w.o.readClaudeState(ctx, claudeSeat{driver: w.seat.Driver, agentName: w.name, paneID: w.seat.PaneID})
	if read.timedOut && !w.hold.last.readable() {
		w.off = &read
	}
	return w.hold.next(read)
}

// timeToReadAgain reports whether claude, which did not answer this Send's
// first read in time, is asked again at this look. One slow answer (a loaded
// machine, or the read of the herdr server's environment that the CLI does
// with the first one) must not take the state away from a Send that has
// minutes left. But a claude that never answers must take no message away
// either, so the line is where half of what is left over the pause before
// Enter (claudeReadLimit) is claudeAgentsCallTimeout or more: 6.75 s left at
// the defaults. Then `claude agents --json` gets all the time it ever gets,
// and if it does not answer again, at least as much is left to type in.
// A second read that says waiting, or says busy with too little left for a
// round that reads the screen, does hold the message back: that state is what
// the read is for.
//
// The next look after such a first read is the one under the pane lock: by an
// unreadable state Send goes on to the lock. So a Send reads twice at most
// unless the second read tells the state. On the screen path less than that
// is left there at the defaults (the reserve is 10 s), and the state is not
// read again; the screen is, right before the typing, and one with a dialog
// is refused by it.
func (w *sendWaiter) timeToReadAgain(ctx context.Context) bool {
	return w.claudeReadLimit(ctx) >= claudeAgentsCallTimeout
}

// claudeReadLimit is how long a read of claude's own state may take outside
// the reserve: half of what ctx has left over the pause before Enter. A seat
// that turns idle just before the deadline then still gets its message when
// claude does not answer.
func (w *sendWaiter) claudeReadLimit(ctx context.Context) time.Duration {
	deadline, ok := ctx.Deadline()
	if !ok {
		return w.o.driverCallTimeout()
	}
	return (time.Until(deadline) - w.enterDelay) / 2
}

// sendScreenNotRead is the verdict on a screen Send did not read.
const sendScreenNotRead = "the screen was not read"

// refuse records why claude's own state keeps Send from typing, for the
// error: that state, what herdr reported, and what the screen showed.
func (w *sendWaiter) refuse(state claudeState, herdr, verdict string) {
	w.refused = fmt.Sprintf("claude agents --json: %s; herdr state: %s; %s", w.hold.text(state), herdr, verdict)
	w.check = nil
}

// sendReadBeforeWait comes before claude's own state in the error of a wait on
// herdr that failed after that state was read. The wait can last for most of
// --timeout-ms, so a dialog read before it may be closed by now. The state is
// not read again for the error: Send would end later for it, and the reader
// looks at the pane either way.
const sendReadBeforeWait = "as last read before that wait (it may have changed since)"

// claudeNote is claude's own state for an error that something else caused:
// "; claude agents --json: idle", or "" when Claude Code did not tell it, so
// that error is then the same as with no such state.
func (w *sendWaiter) claudeNote(state claudeState) string {
	if !state.readable() {
		return ""
	}
	return "; claude agents --json: " + w.hold.text(state)
}

func (w *sendWaiter) withClaudeNote(err error, state claudeState) error {
	if note := w.claudeNote(state); note != "" {
		return fmt.Errorf("%w%s", err, note)
	}
	return err
}

// waitErr is the error of herdr's wait failing before the pane lock:
// sendWaitErr's, followed by why the latest look did not end in typing, when
// there was one, and where to look (sendScreenNextSteps). Unless readNow
// (readStateForError), that look was before the wait, and the error says so
// (sendReadBeforeWait).
func (w *sendWaiter) waitErr(ctx context.Context, err error, readNow bool) error {
	switch {
	case w.refused != "":
		refused := w.refused
		if !readNow {
			refused = sendReadBeforeWait + ": " + refused
		}
		return fmt.Errorf("%w; %s; %s", sendWaitErr(ctx, w.p.To, err, w.timeoutMS), refused, sendScreenNextSteps(w.p, w.name))
	case w.check != nil:
		return sendScreenWaitErr(ctx, w.p, w.name, w.timeoutMS, err, *w.check)
	}
	return sendWaitErr(ctx, w.p.To, err, w.timeoutMS)
}
