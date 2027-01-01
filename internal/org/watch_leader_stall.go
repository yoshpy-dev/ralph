package org

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/protocol"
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
//     for more than [org.watchdog].leader_turn_minutes. A codex leader gets
//     none while it waits for the result of a TASK, and its minutes count from
//     the last line a seat sent it when that came after the turn started.
//  4. Anything else (leaderStallIdle): raised once nothing has moved for
//     [org.watchdog].stall_minutes, unless the leader waits for a seat that
//     works, for the result of a TASK (of a seat not stopped on a usage
//     limit), or for an inbox item it raised.
//
// Once its inbox item is resolved, the same state is not raised again for 30
// minutes (watchRepeatAfter), and is raised again then even if the stall
// never cleared (leaderStallRises).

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
// ALERT's pending alert keeps the cause, for the body of its inbox item, and
// the condition's record keeps it while the stall is up (leaderStallRises).
func (w *watchRun) evaluateLeaderStall(status *watchStatusFile, orgID string, s SeatStatus, snap *watchSeatSnapshot, out string, now time.Time, events []ManifestEvent, cycle *watchOrgCycle) {
	updateLeaderClocks(snap, out, now)
	found := w.leaderStall(orgID, s, snap, out, now, events, cycle)
	if found.cause == "" {
		w.raiseOrClear(status, orgID, s.SeatID, condStall, false, now, "", true, "")
		return
	}
	note, rises := w.leaderStallRises(status, orgID, snap, found.cause, now, events, cycle)
	if !rises {
		return
	}
	message := fmt.Sprintf("TYPE: ALERT\nORG_ID: %s\nSEAT: %s\nCONDITION: %s\nCAUSE: %s\n\n%s%s",
		orgID, s.SeatID, condStall, found.cause, leaderStallText(found.cause, found.minutes), usageLimitUnreadNote(found.unread))
	pending := w.raiseOrClear(status, orgID, s.SeatID, condStall, true, now, message, true, note)
	status.Conditions[conditionKey(orgID, s.SeatID, condStall)].Cause = found.cause
	if pending != nil {
		pending.Cause, pending.CauseMinutes = found.cause, found.minutes
	}
}

// leaderStallCauseNote is the start of the note of a recurred event that says
// the leader's stall fired again for another cause than the item last named;
// the cause follows it.
const leaderStallCauseNote = "CAUSE: "

// leaderStallRises decides whether the leader's stall, found in this cycle
// with cause, goes to raiseOrClear as a rising edge, and with which note for a
// recurrence (plan 2027-01-01-watch-stall, Scope 4). When it does not, the
// condition's record is left as this cycle found it: up, with cause.
//
//   - A stall that was up with the same cause rises again only when it is due
//     again (stallRepeatDue), whatever came after the resolve of its item: a
//     DECISION does not end a long turn at once. A record of an earlier ralph
//     has no cause, and counts as the same.
//   - A stall that was not up, or was up with another cause, is a rise, with
//     two exceptions. While the last ALERT item of the stall is resolved and
//     the leader is in the state it was closed in (leaderStallAsClosed), it
//     stays silent. While that item is not resolved, a stall that only changed
//     its cause to one the item names already (leaderStallCauses) adds
//     nothing, so a cause that goes back and forth is recorded once.
//   - The note names cause when the item that takes the recurrence last named
//     another one.
func (w *watchRun) leaderStallRises(status *watchStatusFile, orgID string, snap *watchSeatSnapshot, cause string, now time.Time, events []ManifestEvent, cycle *watchOrgCycle) (note string, rises bool) {
	key := conditionKey(orgID, LeaderIdentity, condStall)
	rec := status.Conditions[key]
	up := rec != nil && rec.Active
	if up && (rec.Cause == "" || rec.Cause == cause) {
		rec.Cause = cause
		if !w.stallRepeatDue(status, orgID, LeaderIdentity, now) {
			return "", false
		}
		delete(status.Conditions, key)
		return "", true
	}
	item, ok := w.alertItem(func(items []InboxItem) (InboxItem, bool) { return lastAlertItemForKey(items, orgID, key) })
	if ok {
		causes := leaderStallCauses(item)
		switch {
		case item.State == InboxStateResolved:
			if w.leaderStallAsClosed(orgID, item, snap, cause, now, events, cycle) {
				status.Conditions[key] = &watchConditionRecord{Active: true, FirstTS: now.UTC().Format(time.RFC3339), AlertTS: item.EscalatedAt, Cause: cause}
				return "", false
			}
		case up && slices.Contains(causes, cause):
			rec.Cause = cause
			return "", false
		case causes[len(causes)-1] != cause:
			note = leaderStallCauseNote + cause
		}
	}
	if up {
		rec.Active = false
	}
	return note, true
}

// leaderStallAsClosed reports whether the leader, stalled with cause, is at
// now still in the state item, the last ALERT item of its stall, was resolved
// in less than watchRepeatAfter ago: the cause is the one item last named, and
// after the resolve, to the second, the ledger has no event of the leader and
// no message sent in the org, no seat sent the leader a line, and, for a
// leader stopped on an error, its agent get has not changed, as it does when
// the leader goes on and stops again. An item of an earlier ralph names no
// cause, and a history that cannot be read tells nothing: neither is the same
// state (D4 of the plan).
func (w *watchRun) leaderStallAsClosed(orgID string, item InboxItem, snap *watchSeatSnapshot, cause string, now time.Time, events []ManifestEvent, cycle *watchOrgCycle) bool {
	causes := leaderStallCauses(item)
	if repeatWaitOver(item.ResolvedAt, now) || causes[len(causes)-1] != cause {
		return false
	}
	if cause == leaderStallStoppedOnError && snap.MovedAt > item.ResolvedAt {
		return false
	}
	if slices.ContainsFunc(events, func(ev ManifestEvent) bool {
		return ev.OrgID == orgID && !ev.DryRun && ev.TS > item.ResolvedAt && (ev.SeatID == LeaderIdentity || ev.Event == EventSent)
	}) {
		return false
	}
	line, ok := w.lastSeatLineTS(cycle, orgID)
	return ok && line <= item.ResolvedAt
}

// leaderStallCauses returns the causes that item, an ALERT item of the
// leader's stall, names, in order: the CAUSE header of its body, which is ""
// in an item of an earlier ralph, and those in the notes of its recurred
// events (leaderStallCauseNote).
func leaderStallCauses(item InboxItem) []string {
	body, _ := protocol.Parse(item.Body) // a body it cannot read has no fields
	causes := []string{body.Fields["CAUSE"]}
	for _, ev := range item.Events {
		if cause, ok := strings.CutPrefix(ev.Note, leaderStallCauseNote); ok && ev.Event == InboxEventRecurred {
			causes = append(causes, cause)
		}
	}
	return causes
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
// A codex leader over its turn limit gets no stall while the result of a TASK
// is still to come (leaderAwaitsResult), and none until the limit has passed
// since the last line a seat sent it (lastSeatLineTS) either: codex waits for
// a seat inside its turn, so the turn is long already when the result comes.
// A history that cannot be read leaves the count at the start of the turn. Its
// reply does not change in a turn, so the seat's own ALERT goes to the inbox
// when such a leader is stuck. The reply of a claude leader changes, which the
// watch takes for the leader's answer to that ALERT, so nothing else would
// tell of a stuck one, and it gets its stall whatever it waits for (plan
// 2027-01-01-watch-stall, D1).
//
// An idle leader's clock starts at the latest of its last event in the ledger,
// the last time its reply changed, and the last line a seat sent it
// (lastSeatLineTS), so a leader that just ended a long turn, or just got a
// RESULT, is not stalled yet. The reply of a leader in the first cycle that
// sees it has nothing to differ from, so it does not count then.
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
		stalled, since = overlong, turnStart
		if overlong && s.Driver == "codex" {
			line, _ := w.lastSeatLineTS(cycle, orgID)
			stalled = isStallByTime(max(turnStart, line), now, w.cfg.Watchdog.LeaderTurnMinutes) && !w.leaderAwaitsResult(cycle, orgID, events)
		}
	case leaderStallIdle:
		// The histories are read last, for a leader that would stall without
		// them.
		since = max(lastEvent, snap.MovedAt)
		if isStallByTime(since, now, w.cfg.Watchdog.StallMinutes) && !w.leaderIsWaiting(cycle, orgID, events) {
			line, _ := w.lastSeatLineTS(cycle, orgID)
			since = max(since, line)
			stalled = isStallByTime(since, now, w.cfg.Watchdog.StallMinutes)
		}
	}
	if !stalled {
		return leaderStallFinding{}
	}
	return leaderStallFinding{cause: cause, minutes: minutesSince(since, now), unread: unread}
}

// leaderAwaitsResult reports whether the leader of orgID waits for the result
// of a TASK: a seat other than the leader that answered this cycle
// (cycle.answered) has a last TASK in its current life, with no STOP after it
// (seatLastTask), whose result is still to come (seatTaskDue of
// lastTaskReply). Whether the seat works or sits waiting for a background
// command does not matter. A history that cannot be read, or that does not
// reach back to the TASK, does not say that the leader waits, so its stall is
// raised (plan 2027-01-01-watch-stall, D4).
//
// A seat whose screen showed a usage limit this cycle (cycle.usageLimited) is
// passed over: it gets no stall and no result_missing, and the org's
// usage_limited is raised once, so once a human has closed that item, a leader
// held back for its result would leave nothing that tells of the org (D5 of
// that plan).
//
// What the seat's result_missing has found out about the TASK already
// (ResultSeen, ResultOutOfReach) is used here, but what is read here is not
// recorded there: that would end the clock that holds the seat's own stall
// (resultMissingClockRuns) before its time.
func (w *watchRun) leaderAwaitsResult(cycle *watchOrgCycle, orgID string, events []ManifestEvent) bool {
	for _, seat := range cycle.answered {
		if slices.ContainsFunc(cycle.usageLimited, func(l watchUsageLimitedSeat) bool { return l.Seat == seat.seatID }) {
			continue
		}
		task, ok := seatLastTask(events, orgID, seat.seatID)
		if !ok {
			continue
		}
		if taskKey := resultMissingTaskKey(task); seat.snap.ResultSeen == taskKey || seat.snap.ResultOutOfReach == taskKey {
			continue
		}
		if w.lastTaskReply(cycle, orgID, seat.seatID, task, events).State == seatTaskDue {
			return true
		}
	}
	return false
}

// lastSeatLineTS returns the time of the last line a seat sent the leader of
// orgID over agmsg, in RFC3339 as the ledger has its times, or "" when there
// is none. ok is false, with "", when the history cannot tell: it cannot be
// read, or its latest lines hold none of a seat with the last limit either. It
// reads the leader's own history, where every line the leader did not send was
// sent to it, so one read covers every seat, one that has ended since
// included. The ALERTs of the watch are in it too and do not count; when a
// read holds no line of a seat, the next limit of resultMissingHistoryLimits
// is tried. The answer is kept in cycle, for a leader whose idle stall and
// closed item both ask for it.
func (w *watchRun) lastSeatLineTS(cycle *watchOrgCycle, orgID string) (ts string, ok bool) {
	if cycle.lastSeatLine == nil {
		ts, ok = w.readLastSeatLineTS(orgID)
		cycle.lastSeatLine = &watchLastSeatLine{ts: ts, ok: ok}
	}
	return cycle.lastSeatLine.ts, cycle.lastSeatLine.ok
}

// readLastSeatLineTS is lastSeatLineTS without the cycle's answer.
func (w *watchRun) readLastSeatLineTS(orgID string) (ts string, ok bool) {
	for _, limit := range resultMissingHistoryLimits {
		records, read := w.agmsgHistory(orgID, LeaderIdentity, limit)
		if !read {
			return "", false
		}
		for _, r := range slices.Backward(records) {
			if r.From != LeaderIdentity && r.From != watchdogIdentity {
				return r.At.Format(time.RFC3339), true
			}
		}
		if len(records) < limit {
			return "", true
		}
	}
	return "", false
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
		return fmt.Sprintf("the leader is in no turn; for %d minutes the watch has seen no change in it and no message from a seat to it, "+
			"and it found nothing the leader waits for (a seat that is working, the result of a TASK, or an inbox item the leader raised; "+
			"a seat stopped on a usage limit does not count)", minutes)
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
