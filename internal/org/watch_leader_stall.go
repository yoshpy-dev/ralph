package org

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The leader's stall in the cross-org watch (plan 2027-01-01-watch-stall;
// issue #390). A leader that thinks or waits leaves no event in the ledger,
// and its `herdr agent get` reply may be the same in two cycles, so the
// check of the other seats (evaluateSeatStall, watch.go) took such a leader
// for a stopped one nine times on 2026-12-31
// (docs/evidence/watch-leader-stall-causes-2027-01-01.md). The leader's
// stall is therefore decided by what the leader is doing, the first of these
// that fits:
//
//  1. Its screen shows a usage limit: no stall, the org's usage_limited.
//  2. Its screen shows that it stopped on an API error, or that it waits for
//     Enter after a usage limit has reset (leaderStallStoppedOnError): raised
//     on the time condition every seat's stall has, whatever the leader waits
//     for.
//  3. It is in a turn (leaderStallLongTurn): raised once that one turn has run
//     for more than [org.watchdog].leader_turn_minutes.
//  4. Anything else (leaderStallIdle): raised once nothing has moved for
//     [org.watchdog].stall_minutes, unless the leader waits for something.

// The causes of the leader's stall: the CAUSE header of its ALERT and of the
// inbox item of that ALERT (watchPendingAlert.Cause).
const (
	leaderStallStoppedOnError = "stopped_on_error"
	leaderStallLongTurn       = "long_turn"
	leaderStallIdle           = "idle"
)

// leaderStallFinding is what leaderStall decided in a cycle. cause is "" when
// the leader has no stall. minutes is how long the turn has run
// (leaderStallLongTurn), or how long the leader has shown nothing. unread is
// why the leader's screen could not be read, if it could not.
type leaderStallFinding struct {
	cause   string
	minutes int
	unread  error
}

// evaluateLeaderStall raises, keeps, or clears the stall of s, the leader of
// orgID, from out, its `herdr agent get` reply of this cycle. evaluateSeat
// calls it in place of evaluateSeatStall, before it puts out into snap. A new
// ALERT's pending alert keeps the cause, for the body of its inbox item.
func (w *watchRun) evaluateLeaderStall(status *watchStatusFile, orgID string, s SeatStatus, snap *watchSeatSnapshot, out string, now time.Time, events []ManifestEvent, cycle *watchOrgCycle) {
	updateLeaderClocks(snap, out, now)
	found := w.leaderStall(orgID, s, snap, out, now, events, cycle)
	message := fmt.Sprintf("TYPE: ALERT\nORG_ID: %s\nSEAT: %s\nCONDITION: %s\nCAUSE: %s\n\n%s%s",
		orgID, s.SeatID, condStall, found.cause, leaderStallText(found.cause, found.minutes), usageLimitUnreadNote(found.unread))
	pending := w.raiseOrClear(status, orgID, s.SeatID, condStall, found.cause != "", now, message, true, "")
	if pending != nil {
		pending.Cause, pending.CauseMinutes = found.cause, found.minutes
	}
}

// updateLeaderClocks keeps the two times of the leader in snap, which still
// holds the reply of the previous cycle: MovedAt, the last cycle whose reply
// differed from the one before it, and TurnSince, the first cycle of the turn
// the leader is in.
//
// A turn is the run of cycles in which herdr reports the leader working with
// one state_change_seq, a number herdr 0.7.5 raises at each change of the
// state, for claude and codex alike. The text of the reply says nothing about
// a turn: it changes all the time in most turns of claude and never in one of
// codex. When one of the two replies has no number, working alone goes on
// counting. A reply that does not parse is no turn.
func updateLeaderClocks(snap *watchSeatSnapshot, out string, now time.Time) {
	ts := now.UTC().Format(time.RFC3339)
	if snap.AgentGetSeen && snap.AgentGet != out {
		snap.MovedAt = ts
	}
	if status, err := herdrAgentStatus(out); err != nil || status != "working" {
		snap.TurnSince = ""
		return
	}
	seq, prev := herdrStateChangeSeq(out), herdrStateChangeSeq(snap.AgentGet)
	if snap.TurnSince == "" || (seq != "" && prev != "" && seq != prev) {
		snap.TurnSince = ts
	}
}

// herdrStateChangeSeq returns result.agent.state_change_seq of out, a
// `herdr agent get` reply, as it is written there, or "" when out has none or
// is not herdr's JSON. It is only compared with another one, so its type does
// not matter.
func herdrStateChangeSeq(out string) string {
	var reply struct {
		Result struct {
			Agent struct {
				StateChangeSeq json.RawMessage `json:"state_change_seq"`
			} `json:"agent"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(out), &reply); err != nil {
		return ""
	}
	if seq := string(reply.Result.Agent.StateChangeSeq); seq != "null" {
		return seq
	}
	return ""
}

// leaderStall decides the stall of s, the leader of orgID, in this cycle; the
// comment at the top of this file has the order. snap holds the clocks of this
// cycle (updateLeaderClocks) and the reply of the previous one.
//
// The leader's screen is looked at once, and only in a cycle in which one of
// two time conditions holds: the one of every seat's stall (quiet), or a turn
// over its limit (overlong). A leader whose screen shows a usage limit goes
// into the cycle's usageLimited and gets no stall.
//
// An idle leader's clock starts at the later of its last event in the ledger
// and the last time its reply changed, so a leader that just ended a long turn
// is not stalled yet. The reply of a leader in the first cycle that sees it
// has nothing to differ from, so only its last event counts then.
func (w *watchRun) leaderStall(orgID string, s SeatStatus, snap *watchSeatSnapshot, out string, now time.Time, events []ManifestEvent, cycle *watchOrgCycle) leaderStallFinding {
	lastEvent := latestSeatEventTS(events, orgID, s.SeatID)
	quiet := snap.AgentGetSeen && snap.AgentGet == out && isStallByTime(lastEvent, now, w.cfg.Watchdog.StallMinutes)
	inTurn := snap.TurnSince != ""
	turnStart := ""
	if inTurn {
		// A leader started again may show the number of the one before it.
		turnStart = max(snap.TurnSince, s.TS)
	}
	overlong := isStallByTime(turnStart, now, w.cfg.Watchdog.LeaderTurnMinutes)
	if !quiet && !overlong {
		return leaderStallFinding{}
	}

	screen, unread := w.readLeaderScreen(s)
	if seat, limited := usageLimitedSeat(s, screen.text); limited {
		cycle.usageLimited = append(cycle.usageLimited, seat)
		return leaderStallFinding{}
	}

	cause := leaderStallCause(s.Driver, inTurn, screen)
	stalled, since := false, ""
	switch cause {
	case leaderStallStoppedOnError:
		stalled, since = quiet, lastEvent
	case leaderStallLongTurn:
		// S3 of the plan: a codex leader that waits for the result of a TASK
		// waits inside its turn, and gets no stall for it.
		stalled, since = overlong, turnStart
	case leaderStallIdle:
		// S3 of the plan: the last line a seat sent the leader starts the
		// clock too, and a TASK whose result has not come is one more thing
		// the leader waits for.
		since = max(lastEvent, snap.MovedAt)
		stalled = isStallByTime(since, now, w.cfg.Watchdog.StallMinutes) && !w.leaderIsWaiting(cycle, orgID)
	}
	if !stalled {
		return leaderStallFinding{}
	}
	return leaderStallFinding{cause: cause, minutes: minutesSince(since, now), unread: unread}
}

// leaderStallCause is the cause a stall of a leader with driver would have,
// from its screen and from whether herdr reports it in a turn (inTurn). An
// API error comes first: herdr may go on reporting a leader that stopped as
// working. A screen that waits for input, or shows a choice, ends the turn
// herdr reports, and so covers the end of a turn that herdr missed (issue
// #308). Any other screen leaves it to herdr, one that could not be read (the
// zero seatScreen) included: the turn limit then still raises the stall.
func leaderStallCause(driver string, inTurn bool, screen seatScreen) string {
	if screen.resume.Kind == ResumeScreenStopped || screen.resume.Kind == ResumeScreenEnterOnly {
		return leaderStallStoppedOnError
	}
	if !inTurn {
		return leaderStallIdle
	}
	switch ClassifySendScreen(driver, screen.text).Kind {
	case SendScreenIdle, SendScreenChoice:
		return leaderStallIdle
	}
	return leaderStallLongTurn
}

// readLeaderScreen looks at the screen of s, the leader, once, with
// readSeatScreen: Claude Code shows a hint in the empty input box of a seat
// that stopped on an API error, and only the styles of the box tell it from a
// draft, so a claude pane whose box holds text is read a second time, with its
// styles. The screen is the zero seatScreen when it could not be read, with
// why, and when the Org has no herdr, with no error.
func (w *watchRun) readLeaderScreen(s SeatStatus) (seatScreen, error) {
	if w.org.Herdr == nil {
		return seatScreen{}, nil
	}
	if s.PaneID == "" {
		return seatScreen{}, errors.New("no pane is recorded for the seat")
	}
	screen, err := w.org.readSeatScreen(context.Background(), s.Driver, s.PaneID)
	if err != nil {
		return seatScreen{}, fmt.Errorf("herdr pane read %s failed: %w", s.PaneID, err)
	}
	return screen, nil
}

// leaderStallText is what the ALERT of a leader's stall, and the body of its
// inbox item, say about cause; minutes is leaderStallFinding's.
func leaderStallText(cause string, minutes int) string {
	switch cause {
	case leaderStallStoppedOnError:
		return fmt.Sprintf("the leader's screen shows that an API error or a usage limit ended its turn, and the ledger has had no event of the leader for %d minutes", minutes)
	case leaderStallLongTurn:
		return fmt.Sprintf("one turn of the leader has run for %d minutes; it may still be working, so read its screen first", minutes)
	case leaderStallIdle:
		return fmt.Sprintf("the leader is in no turn and nothing about it has changed for %d minutes, and it waits for no seat that is working and for no inbox item it raised", minutes)
	}
	return ""
}

// checkLeaderStallCause returns an error when cause, of a pending ALERT in
// the watch-status file, is not one evaluateLeaderStall writes. The ALERT of
// any other condition has none, and so has a leader's stall an earlier ralph
// recorded.
func checkLeaderStallCause(cause string) error {
	if cause == "" || leaderStallText(cause, 0) != "" {
		return nil
	}
	return errors.New("the ALERT's cause in the watch-status file is not one the watch writes")
}

// minutesSince returns the whole minutes from ts to now, or 0 when ts is not
// RFC3339.
func minutesSince(ts string, now time.Time) int {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return 0
	}
	return int(now.Sub(t) / time.Minute)
}
