package org

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/protocol"
)

// The tests of a stall or a result_missing that goes on after its ALERT has
// ended (repeatDue, leaderStallRises, leaderWroteToWatchdogSince; plan
// 2027-01-01-watch-stall, Scope 4).

// resolve resolves item id of the inbox.
func (f *watchInboxFixture) resolve(t *testing.T, id string) {
	t.Helper()
	if err := f.o.Inbox.Resolve(id, "handled"); err != nil {
		t.Fatal(err)
	}
}

// reload replaces the status of f with its status file, as a watch that
// starts again does.
func (f *usageLimitFixture) reload(t *testing.T) {
	t.Helper()
	status, err := loadWatchStatus(f.run.statusPath, "org-a")
	if err != nil {
		t.Fatal(err)
	}
	f.status = status
}

// breakInbox makes the inbox of o unreadable from now on.
func breakInbox(t *testing.T, o *Org) {
	t.Helper()
	path := o.Inbox.Path()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
}

// leaderClosedFixture is a leaderWaitFixture whose claude leader is raised at
// minute 16 as idle, item e1, which is resolved at minute 20.
type leaderClosedFixture struct {
	*leaderWaitFixture
}

// run95 runs minutes 0 to 95, steps before the cycle of their minute, and
// returns the leader's stall ALERTs as leaderStallsAt does. The leader's reply
// changes at each minute of moves and at no other. It fails the test when a
// cycle reads the leader's history twice.
func (f *leaderClosedFixture) run95(t *testing.T, moves []int, steps map[int]func()) []string {
	t.Helper()
	revision, reads := 0, 0
	return f.leaderStallsAt(t, 95, func(m int) string {
		n := 0
		for _, r := range f.hist.reads {
			if r.agent == LeaderIdentity {
				n++
			}
		}
		if n > reads+1 {
			t.Errorf("the leader's history was read %d times at minute %d; want once at most", n-reads, m-1)
		}
		reads = n
		if m == 20 {
			f.resolve(t, "e1")
		}
		if step := steps[m]; step != nil {
			step()
		}
		if slices.Contains(moves, m) {
			revision++
		}
		return turnReply("done", 49, revision)
	})
}

// event records an event in the ledger at minute m.
func (f *leaderClosedFixture) event(t *testing.T, m int, ev ManifestEvent) {
	t.Helper()
	ev.TS = f.at(m).UTC().Format(time.RFC3339)
	if err := f.o.Manifest.Append(ev); err != nil {
		t.Fatal(err)
	}
}

// AC9: once the item of the leader's stall is resolved, the same state brings
// no new ALERT for 30 minutes, whether the stall stays up or clears and rises,
// and one in the first cycle after them. A change after the resolve, a message
// in the org or a line of a seat, ends that silence, and so does what the
// watch cannot read. Every ALERT here is its own item.
func TestWatch_LeaderStall_AClosedStallComesBackAfter30Minutes(t *testing.T) {
	sent := func(org, seat string, dryRun bool) ManifestEvent {
		return ManifestEvent{OrgID: org, SeatID: seat, Event: EventSent, Details: "TYPE: DECISION\n\ngo on", DryRun: dryRun}
	}
	type steps = map[int]func()
	for _, tc := range []struct {
		name  string
		moves []int
		steps func(t *testing.T, f *leaderClosedFixture) steps
		want  []string
	}{
		{name: "it stays up", want: []string{"16 idle", "50 idle"}},
		{name: "it stays up and the watch starts again", want: []string{"16 idle", "50 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{30: func() { f.reload(t) }}
		}},
		{name: "the next item is resolved too", want: []string{"16 idle", "50 idle", "90 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{60: func() { f.resolve(t, "e2") }}
		}},
		{name: "it clears and rises", moves: []int{25}, want: []string{"16 idle", "50 idle"}},
		{name: "it clears before the 30 minutes and rises after them", moves: []int{45}, want: []string{"16 idle", "61 idle"}},
		{name: "a leader a Monitor wakes every 25 minutes", moves: []int{25, 50, 75}, want: []string{"16 idle", "66 idle"}},
		{name: "a DECISION to the leader", want: []string{"16 idle", "38 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() { f.event(t, 22, sent("org-a", LeaderIdentity, false)) }}
		}},
		{name: "another event of the leader", want: []string{"16 idle", "38 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() { f.event(t, 22, ManifestEvent{OrgID: "org-a", SeatID: LeaderIdentity, Event: EventResumed}) }}
		}},
		{name: "a DECISION to a seat", moves: []int{22}, want: []string{"16 idle", "38 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() { f.event(t, 22, sent("org-a", "implementer", false)) }}
		}},
		{name: "a line of a seat", want: []string{"16 idle", "38 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() { f.says(22, "implementer", "TYPE: HEARTBEAT") }}
		}},
		{name: "a message that was not sent, and one of another org", moves: []int{22}, want: []string{"16 idle", "50 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() {
				f.event(t, 22, sent("org-a", "implementer", true))
				f.event(t, 22, sent("org-b", LeaderIdentity, false))
			}}
		}},
		{name: "an event of a seat that is no message", moves: []int{22}, want: []string{"16 idle", "50 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{22: func() { f.event(t, 22, ManifestEvent{OrgID: "org-a", SeatID: "implementer", Event: EventResumed}) }}
		}},
		{name: "a DECISION and a line in the second of the resolve", want: []string{"16 idle", "50 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{20: func() {
				f.event(t, 20, sent("org-a", LeaderIdentity, false))
				f.says(20, "implementer", "TYPE: HEARTBEAT")
			}}
		}},
		{name: "the history cannot be read", moves: []int{25}, want: []string{"16 idle", "41 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{21: func() { f.hist.err = errors.New("no answer") }}
		}},
		{name: "the inbox cannot be read", moves: []int{25}, want: []string{"16 idle", "41 idle", "71 idle"}, steps: func(t *testing.T, f *leaderClosedFixture) steps {
			return steps{30: func() { breakInbox(t, f.o) }}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &leaderClosedFixture{newLeaderWaitFixture(t, "claude", leaderIdleScreen)}
			var s steps
			if tc.steps != nil {
				s = tc.steps(t, f)
			}
			if got := f.run95(t, tc.moves, s); !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
			if inbox, err := f.o.Inbox.Read(); err == nil && len(inbox.Items) != len(tc.want) {
				t.Errorf("inbox items %q; want one for each ALERT", inboxItemIDs(inbox))
			}
			if len(f.hist.watchdogReads) != 0 {
				t.Errorf("the watchdog's history was read %d times; want none for an ALERT about the leader", len(f.hist.watchdogReads))
			}
		})
	}
}

// AC9: an ALERT item that is open or acked stands for the leader's stall
// however long it stays up.
func TestWatch_LeaderStall_AnOpenItemIsNotRepeated(t *testing.T) {
	for _, acked := range []bool{false, true} {
		t.Run(fmt.Sprintf("acked %t", acked), func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
			got := f.stalls(t, 95, turnReply("done", 49, 0), map[int]func(){20: func() {
				if _, err := f.o.Inbox.Ack("e1"); acked && err != nil {
					t.Fatal(err)
				}
			}})
			if want := []string{"16 idle"}; !slices.Equal(got, want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
			}
		})
	}
}

// AC9: a stall of another cause than the closed item's is raised at once,
// whether the stall rises or only changes its cause while it is up, and so is
// one of a leader that went on after an API error and stopped again.
// leader_turn_minutes is 10 here.
func TestWatch_LeaderStall_AnotherCauseThanTheClosedItemsIsRaisedAtOnce(t *testing.T) {
	done, working := turnReply("done", 49, 0), turnReply("working", 50, 0)
	for _, tc := range []struct {
		name    string
		first   string // the leader's screen and reply from minute 0
		reply   string
		screens map[int]string
		replies map[int]string
		resolve int // the minute e1 is resolved at
		decided int // the minute of a DECISION to the leader, 0 for none
		want    []string
	}{
		{name: "idle, then a long turn", first: leaderIdleScreen, reply: done, resolve: 20,
			screens: map[int]string{21: leaderWorkingScreen}, replies: map[int]string{21: working}, want: []string{"16 idle", "32 long_turn"}},
		{name: "a long turn stays up", first: leaderWorkingScreen, reply: working, resolve: 13, want: []string{"11 long_turn", "43 long_turn"}},
		{name: "a long turn stays up, a DECISION after the resolve", first: leaderWorkingScreen, reply: working, resolve: 13, decided: 15, want: []string{"11 long_turn", "43 long_turn"}},
		{name: "a long turn stops on an API error", first: leaderWorkingScreen, reply: working, resolve: 13,
			screens: map[int]string{18: leaderErrorScreen}, want: []string{"11 long_turn", "18 stopped_on_error"}},
		{name: "an API error stays up", first: leaderErrorScreen, reply: done, resolve: 20, want: []string{"16 stopped_on_error", "50 stopped_on_error"}},
		{name: "an API error, then another", first: leaderErrorScreen, reply: done, resolve: 20,
			replies: map[int]string{23: turnReply("done", 51, 0)}, want: []string{"16 stopped_on_error", "24 stopped_on_error"}},
		{name: "an API error, moved in the second of the resolve", first: leaderErrorScreen, reply: done, resolve: 20,
			replies: map[int]string{20: turnReply("done", 51, 0)}, want: []string{"16 stopped_on_error", "50 stopped_on_error"}},
		// It rises again at minute 21, silently, and goes on in the next cycle.
		{name: "an API error held back, then a long turn", first: leaderErrorScreen, reply: working, resolve: 20,
			screens: map[int]string{22: leaderWorkingScreen}, replies: map[int]string{20: turnReply("working", 50, 1)}, want: []string{"16 stopped_on_error", "22 long_turn"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", tc.first)
			f.run.cfg.Watchdog.LeaderTurnMinutes = 10
			reply := tc.reply
			got := f.leaderStallsAt(t, 60, func(m int) string {
				if m == tc.resolve {
					f.resolve(t, "e1")
				}
				if m > 0 && m == tc.decided {
					f.send(t, m, LeaderIdentity, "TYPE: DECISION\n\ngo on")
				}
				if screen := tc.screens[m]; screen != "" {
					f.screen(t, LeaderIdentity, screen)
				}
				if r := tc.replies[m]; r != "" {
					reply = r
				}
				return reply
			})
			if !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
		})
	}
}

// AC9, with files of an earlier ralph: an item without CAUSE does not hold a
// stall back, while one with the cause does, also for a watch that lost its
// status file, and until 30 minutes after its resolve, not after the rise. A
// stall an earlier ralph recorded as up, with no cause, counts as unchanged.
func TestWatch_LeaderStall_ItemsAndStatusOfAnEarlierVersion(t *testing.T) {
	key := conditionKey("org-a", LeaderIdentity, condStall)
	for _, tc := range []struct {
		name  string
		cause string
		up    bool
		want  []string
	}{
		{name: "an item without CAUSE", want: []string{"16 idle"}},
		{name: "an item with the cause", cause: "CAUSE: idle\n", want: []string{"35 idle"}},
		{name: "a stall that is up, an item without CAUSE", up: true, want: []string{"35 idle"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
			reply := turnReply("done", 49, 0)
			if tc.up {
				f.clk.Advance(time.Hour)
				f.t0 = f.clk.Now()
				f.status.Conditions = map[string]*watchConditionRecord{key: {Active: true, FirstTS: f.at(-20).UTC().Format(time.RFC3339)}}
				f.status.SeatSnapshots = map[string]*watchSeatSnapshot{LeaderIdentity: {AgentGet: reply, AgentGetSeen: true}}
			}
			if _, err := f.o.Inbox.Escalate(InboxEscalation{
				OrgID: "org-a", Type: protocol.TypeAlert, Delivery: InboxDeliveryDeadline, AlertID: watchAlertID(key, f.at(-20)),
				Body: "TYPE: ALERT\nORG_ID: org-a\nSEAT: leader\nCONDITION: stall\n" + tc.cause + "\nstalled",
			}); err != nil {
				t.Fatal(err)
			}
			got := f.stalls(t, 60, reply, map[int]func(){5: func() { f.resolve(t, "e1") }})
			if !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
			if e1 := inboxItemByID(t, mustReadInbox(t, f.o.Inbox), "e1"); e1.Recurrences != 0 {
				t.Errorf("e1 has %d recurrences; want none", e1.Recurrences)
			}
		})
	}
}

// Scope 4: while the item of the leader's stall is open, a stall of another
// cause is a recurrence of it whose note names the cause, once the item last
// named another one. leader_turn_minutes is 10 here.
func TestWatch_LeaderStall_AnotherCauseIsNotedOnTheOpenItem(t *testing.T) {
	done := func(seq int) string { return turnReply("done", seq, 0) }
	working := func(seq int) string { return turnReply("working", seq, 0) }
	notes := func(t *testing.T, f *leaderWaitFixture) []string {
		t.Helper()
		out := []string{}
		for _, ev := range recurredEvents(inboxItemByID(t, mustReadInbox(t, f.o.Inbox), "e1")) {
			out = append(out, ev.Note)
		}
		return out
	}

	t.Run("it clears and rises", func(t *testing.T) {
		f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
		f.run.cfg.Watchdog.LeaderTurnMinutes = 10
		turn := func(reply string, screen string) func() string {
			return func() string { f.screen(t, LeaderIdentity, screen); return reply }
		}
		steps := map[int]func() string{
			18: turn(working(50), leaderWorkingScreen), // long_turn at 29
			30: turn(done(51), leaderIdleScreen),
			31: turn(working(52), leaderWorkingScreen), // long_turn at 42
			43: turn(done(53), leaderIdleScreen),       // idle at 59
		}
		reply := done(49)
		got := f.leaderStallsAt(t, 90, func(m int) string {
			if step := steps[m]; step != nil {
				reply = step()
			}
			if m == 70 {
				f.resolve(t, "e1")
			}
			return reply
		})
		if want := []string{"16 idle"}; !slices.Equal(got, want) {
			t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
		}
		if got, want := notes(t, f), []string{"CAUSE: long_turn", "", "CAUSE: idle"}; !slices.Equal(got, want) {
			t.Errorf("notes of the recurrences %q; want %q", got, want)
		}
	})

	// A cause that goes back and forth in a stall that stays up is noted once
	// for each cause. The closed item last named stopped_on_error, and the
	// stall, up as long_turn since before the resolve, comes back after 30
	// minutes.
	t.Run("it stays up", func(t *testing.T) {
		f := newLeaderWaitFixture(t, "claude", leaderWorkingScreen)
		f.run.cfg.Watchdog.LeaderTurnMinutes = 10
		got := f.leaderStallsAt(t, 60, func(m int) string {
			if m >= 18 && m < 25 {
				f.screen(t, LeaderIdentity, []string{leaderErrorScreen, leaderWorkingScreen}[m%2])
			}
			if m == 25 {
				f.screen(t, LeaderIdentity, leaderWorkingScreen)
			}
			if m == 27 {
				f.resolve(t, "e1")
			}
			return working(48)
		})
		if want := []string{"11 long_turn", "57 long_turn"}; !slices.Equal(got, want) {
			t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
		}
		if got, want := notes(t, f), []string{"CAUSE: stopped_on_error"}; !slices.Equal(got, want) {
			t.Errorf("notes of the recurrences %q; want %q", got, want)
		}
	})

	t.Run("it changes in the cycle after the ALERT", func(t *testing.T) {
		f := newLeaderWaitFixture(t, "claude", leaderErrorScreen)
		f.run.cfg.Watchdog.LeaderTurnMinutes = 10
		got := f.leaderStallsAt(t, 30, func(m int) string {
			if m == 17 {
				f.screen(t, LeaderIdentity, leaderWorkingScreen)
			}
			return working(48)
		})
		if want := []string{"16 stopped_on_error"}; !slices.Equal(got, want) {
			t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
		}
		if got, want := notes(t, f), []string{"CAUSE: long_turn"}; !slices.Equal(got, want) {
			t.Errorf("notes of the recurrences %q; want %q", got, want)
		}
	})

	// The cause the item last named is the one it was closed with.
	t.Run("the closed item last named the cause of the next rise", func(t *testing.T) {
		f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
		f.run.cfg.Watchdog.LeaderTurnMinutes = 10
		reply := done(49)
		got := f.leaderStallsAt(t, 70, func(m int) string {
			switch m {
			case 18: // long_turn at 29, a recurrence
				f.screen(t, LeaderIdentity, leaderWorkingScreen)
				reply = working(50)
			case 30:
				f.resolve(t, "e1")
			case 32: // the next turn, long_turn at 43
				reply = working(52)
			}
			return reply
		})
		if want := []string{"16 idle", "60 long_turn"}; !slices.Equal(got, want) {
			t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
		}
	})
}

// seatRepeatFixture is a resultMissingFixture with an inbox whose seat is
// raised with cond, its stall or its result_missing.
type seatRepeatFixture struct {
	*resultMissingFixture
	cond  string
	first int // the minute of the first ALERT
	t0    time.Time
	inbox *InboxStore

	// seatMoves are the minutes at which the seat works for one cycle, or, for
	// its stall, at which its reply changes.
	seatMoves []int
}

// eachSeatCondition runs test for a seat's stall and for its result_missing.
// The seat got a TASK at minute 0 and sends no result of it: it stands still
// inside its turn for the stall, and waits for input for the result_missing.
func eachSeatCondition(t *testing.T, test func(t *testing.T, f *seatRepeatFixture)) {
	t.Helper()
	for cond, first := range map[string]int{condStall: 6, condResultMissing: 5} {
		t.Run(cond, func(t *testing.T) {
			f := &seatRepeatFixture{resultMissingFixture: newResultMissingFixture(t), cond: cond, first: first}
			f.t0, f.inbox = f.clk.Now(), f.useInbox(t)
			f.task(t, "t1")
			test(t, f)
		})
	}
}

// at is minute m.
func (f *seatRepeatFixture) at(m int) time.Time { return f.t0.Add(time.Duration(m) * time.Minute) }

// alertsAt runs minutes 0 to last, steps before the cycle of their minute, and
// returns the minutes of the ALERTs of cond about the seat.
func (f *seatRepeatFixture) alertsAt(t *testing.T, last int, steps map[int]func()) []int {
	t.Helper()
	var out []int
	moved := 0
	for m := 0; m <= last; m++ {
		f.advanceTo(f.at(m))
		if step := steps[m]; step != nil {
			step()
		}
		moves := slices.Contains(f.seatMoves, m)
		if moves {
			moved++
		}
		reply := watchAgentReply("working", moved)
		switch {
		case f.cond == condResultMissing && moves:
			reply = f.working()
		case f.cond == condResultMissing:
			reply = f.idle()
		}
		f.cycle(t, reply)
		for range len(f.alerts(resultMissingTestSeat, f.cond)) - len(out) {
			out = append(out, m)
		}
	}
	return out
}

// items returns the seat's ALERT items of cond, in ID order.
func (f *seatRepeatFixture) items(t *testing.T) []InboxItem {
	t.Helper()
	var out []InboxItem
	for _, item := range mustReadInbox(t, f.inbox).Items {
		if alertIDKey(item.AlertID) == conditionKey("org-a", resultMissingTestSeat, f.cond) {
			out = append(out, item)
		}
	}
	return out
}

// resolveItem resolves the seat's last item.
func (f *seatRepeatFixture) resolveItem(t *testing.T) {
	t.Helper()
	items := f.items(t)
	if len(items) == 0 {
		t.Fatal("the seat has no item")
	}
	if err := f.inbox.Resolve(items[len(items)-1].ID, "handled"); err != nil {
		t.Fatal(err)
	}
}

// assertAlertsAt fails the test unless the ALERTs came at the minutes want,
// counted from the first one.
func (f *seatRepeatFixture) assertAlertsAt(t *testing.T, got []int, want ...int) {
	t.Helper()
	for i := range want {
		want[i] += f.first
	}
	if !slices.Equal(got, want) {
		t.Errorf("ALERTs at minutes %v; want %v", got, want)
	}
}

// AC10: a seat's stall and its result_missing that stay up are sent to the
// leader again 30 minutes after the later of their last ALERT and the resolve
// of its item, and not while that ALERT waits for the leader or its item is
// open or acked. deadman_minutes is 10 unless a case says otherwise.
func TestWatch_Repeat_ASeatThatStaysStoppedIsSentToTheLeaderAgain(t *testing.T) {
	t.Run("the leader acted on each ALERT", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			triggers := 0
			f.run.hooks.OnSemanticTrigger = func(_, seat, cond, _ string) {
				if seat == resultMissingTestSeat && cond == f.cond {
					triggers++
				}
			}
			f.assertAlertsAt(t, f.alertsAt(t, 80, nil), 0, 30, 60)
			if items := f.items(t); len(items) != 0 || triggers != 3 {
				t.Errorf("items %+v, %d watcher triggers; want none and 3", items, triggers)
			}
		})
	})
	t.Run("the leader moves every 25 minutes", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.run.cfg.DeadmanMinutes = 30
			f.leaderReply = "leader-0"
			move := func() { f.leaderReply += "." }
			f.assertAlertsAt(t, f.alertsAt(t, 80, map[int]func(){25: move, 50: move, 75: move}), 0, 30, 60)
		})
	})
	t.Run("the item is open", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.leaderReply = "leader"
			f.assertAlertsAt(t, f.alertsAt(t, 80, nil), 0)
			if items := f.items(t); len(items) != 1 {
				t.Errorf("items %+v; want the one of the ALERT", items)
			}
		})
	})
	t.Run("the item is acked", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.leaderReply = "leader"
			ack := func() {
				if _, err := f.inbox.Ack(f.items(t)[0].ID); err != nil {
					t.Fatal(err)
				}
			}
			f.assertAlertsAt(t, f.alertsAt(t, 80, map[int]func(){20: ack}), 0)
		})
	})
	t.Run("the item is resolved", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.leaderReply = "leader"
			f.assertAlertsAt(t, f.alertsAt(t, f.first+80, map[int]func(){f.first + 20: func() { f.resolveItem(t) }}), 0, 50)
			if items := f.items(t); len(items) != 2 || items[1].State != InboxStateOpen {
				t.Errorf("items %+v; want a second, open one, as the leader did not act on the second ALERT", items)
			}
		})
	})
	t.Run("the ALERT waits for the leader", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.run.cfg.DeadmanMinutes = 0
			f.leaderReply = "leader"
			f.assertAlertsAt(t, f.alertsAt(t, 80, nil), 0)
			_, pending := pendingAlertForKey(f.status, conditionKey("org-a", resultMissingTestSeat, f.cond))
			if pending == nil || pending.Recurrences != 0 {
				t.Errorf("pending ALERT %+v; want one with no recurrence, as the condition stayed up", pending)
			}
		})
	})
	t.Run("the inbox cannot be read", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.leaderReply = "leader"
			f.assertAlertsAt(t, f.alertsAt(t, 80, map[int]func(){20: func() { breakInbox(t, f.o) }}), 0, 30, 60)
		})
	})
	// A seat that moved and stopped again is not held back, as it was before,
	// and the wait counts from its new ALERT.
	t.Run("it clears and rises", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.seatMoves = []int{f.first + 10}
			again := map[string]int{condStall: 11, condResultMissing: 16}[f.cond]
			f.assertAlertsAt(t, f.alertsAt(t, 60, nil), 0, again, again+30)
		})
	})
	// A rise that only adds to the ALERT the leader has not answered yet does
	// not put off the next one.
	t.Run("it clears and rises while the ALERT is pending", func(t *testing.T) {
		eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
			f.run.cfg.DeadmanMinutes = 30
			f.leaderReply = "leader"
			f.seatMoves = []int{f.first + 10}
			f.assertAlertsAt(t, f.alertsAt(t, 60, map[int]func(){28: func() { f.leaderReply = "leader moved" }}), 0, 30)
		})
	})
}

// A stall an earlier ralph recorded as up has no time of its ALERT: the 30
// minutes count from when it rose. A liveness that stays up is raised once.
func TestWatch_Repeat_ARecordOfAnEarlierVersionAndLiveness(t *testing.T) {
	f := newResultMissingFixture(t)
	f.task(t, "t1")
	f.clk.Advance(time.Hour)
	s := &seatRepeatFixture{resultMissingFixture: f, cond: condStall, t0: f.clk.Now()}
	s.inbox = f.useInbox(t)
	f.status.Conditions = map[string]*watchConditionRecord{
		conditionKey("org-a", resultMissingTestSeat, condStall): {Active: true, FirstTS: s.at(-20).UTC().Format(time.RFC3339)},
	}
	f.status.SeatSnapshots = map[string]*watchSeatSnapshot{resultMissingTestSeat: {AgentGet: watchAgentReply("working", 0), AgentGetSeen: true}}
	s.assertAlertsAt(t, s.alertsAt(t, 50, nil), 10, 40)

	f = newResultMissingFixture(t)
	s = &seatRepeatFixture{resultMissingFixture: f, cond: condLiveness, t0: f.clk.Now()}
	f.h.AgentGetErrSeq[herdrAgentName("org-a", resultMissingTestSeat)] = []error{errors.New("agent not found")}
	s.assertAlertsAt(t, s.alertsAt(t, 80, nil), 0)
}

// AC10 and D3: a seat the leader waits for nothing from, as it got no TASK in
// its current life, a STOP after its TASK, or its TASK's result came, gets the
// first ALERT of its stall and no other in 180 minutes, and its
// result_missing ends. A new TASK starts over. What does not say so, a history
// or a TASK the watch cannot read included, leaves the repeat every 30
// minutes. Whatever the seat's state, its history is read once in a cycle.
func TestWatch_Repeat_ASeatTheLeaderWaitsForNothingFromIsNotRepeated(t *testing.T) {
	type steps = map[int]func()
	const last = 180
	every30 := func(first, until int) (out []int) {
		for m := first; m <= until; m += 30 {
			out = append(out, m)
		}
		return out
	}
	says := func(f *resultMissingFixture, text string) func() { return func() { f.seatSays(text) } }
	longTask := "TYPE: TASK\nNOTE: " + strings.Repeat("x", 220) + "\nTASK_ID: t1\n\nwork" // cut before its TASK_ID
	stop := "TYPE: STOP\n\nstop here"
	for _, tc := range []struct {
		name    string
		working bool // herdr reports the seat in its turn, not waiting for input
		turnEnd int  // and from this minute on waiting, 0 for never
		steps   func(t *testing.T, f *resultMissingFixture) steps
		stall   []int // the minutes of the seat's stall ALERTs
		missing []int // and of its result_missing ALERTs
	}{
		{name: "no TASK", stall: []int{6}},
		{name: "only a DECISION", stall: []int{6}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.sent(t, resultMissingTestSeat, "TYPE: DECISION\n\nwait for the TASK") }}
		}},
		{name: "a TASK of an earlier life", stall: []int{6}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			f.task(t, "t1")
			if r := f.o.Stop(StopParams{OrgID: "org-a", Seat: resultMissingTestSeat}); r.Err != nil {
				t.Fatalf("stop: %v", r.Err)
			}
			if r := f.o.Spawn(watchSpawnParams("org-a", resultMissingTestSeat, resultMissingTestSeat)); r.Outcome != SpawnOutcomeSpawned {
				t.Fatalf("spawn again failed: %+v", r)
			}
			return nil
		}},
		{name: "a STOP after the TASK", stall: []int{7}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 1: func() { f.sent(t, resultMissingTestSeat, stop) }}
		}},
		{name: "a STOP after a TASK whose TASK_ID was cut", stall: []int{7}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.sent(t, resultMissingTestSeat, longTask) }, 1: func() { f.sent(t, resultMissingTestSeat, stop) }}
		}},
		{name: "a RESULT, the seat waits for input", stall: []int{6}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, resultText("t1"))}
		}},
		{name: "a REVIEW, the seat never left its turn", working: true, stall: []int{6}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, reviewText("t1"))}
		}},
		// The read that held the repeat back does not bring the next rise
		// forward: it comes stall_minutes after the seat started to wait.
		{name: "a REVIEW, the seat's turn ends later", working: true, turnEnd: 60, stall: []int{6, 65}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, reviewText("t1"))}
		}},
		{name: "a RESULT after two ALERTs", working: true, stall: []int{6, 36}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 50: says(f, resultText("t1"))}
		}},
		{name: "a RESULT after two ALERTs of result_missing", stall: []int{50}, missing: []int{5, 35}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 50: says(f, resultText("t1"))}
		}},
		{name: "a STOP after two ALERTs of result_missing", stall: []int{56}, missing: []int{5, 35}, steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 50: func() { f.sent(t, resultMissingTestSeat, stop) }}
		}},
		{name: "a second TASK after the RESULT", working: true, stall: append([]int{6}, every30(56, last)...), steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, resultText("t1")), 50: func() { f.task(t, "t2") }}
		}},
		{name: "a RESULT of another TASK", working: true, stall: every30(6, last), steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, resultText("t0"))}
		}},
		{name: "a QUESTION the leader has not answered", stall: every30(6, last), steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, "TYPE: QUESTION\n\nwhich one?")}
		}},
		{name: "the history cannot be read", stall: every30(6, last), steps: func(t *testing.T, f *resultMissingFixture) steps {
			f.hist.err = errors.New("no answer")
			return steps{0: func() { f.task(t, "t1") }, 2: says(f, resultText("t1"))}
		}},
		{name: "the history does not reach back to the TASK", stall: every30(6, last), steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.task(t, "t1") }, 2: func() {
				f.seatSays(resultText("t1"))
				for range slices.Max(resultMissingHistoryLimits) {
					f.lineAt(f.clk.Now(), LeaderIdentity, resultMissingTestSeat, "TYPE: HEARTBEAT")
				}
			}}
		}},
		{name: "a TASK whose TASK_ID was cut", stall: every30(6, last), steps: func(t *testing.T, f *resultMissingFixture) steps {
			return steps{0: func() { f.sent(t, resultMissingTestSeat, longTask) }}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newResultMissingFixture(t)
			f.useInbox(t)
			triggers := 0
			f.run.hooks.OnSemanticTrigger = func(_, seat, _, _ string) {
				if seat == resultMissingTestSeat {
					triggers++
				}
			}
			var do steps
			if tc.steps != nil {
				do = tc.steps(t, f)
			}
			t0, read := f.clk.Now(), 0
			got := map[string][]int{}
			for m := 0; m <= last; m++ {
				f.advanceTo(t0.Add(time.Duration(m) * time.Minute))
				if step := do[m]; step != nil {
					step()
				}
				reply := watchAgentReply("idle", 0)
				if tc.working && (tc.turnEnd == 0 || m < tc.turnEnd) {
					reply = watchAgentReply("working", 0)
				}
				f.cycle(t, reply)
				for _, cond := range []string{condStall, condResultMissing} {
					for range len(f.alerts(resultMissingTestSeat, cond)) - len(got[cond]) {
						got[cond] = append(got[cond], m)
					}
				}
				seen := map[resultMissingRead]bool{}
				for _, r := range f.reads()[read:] {
					if r.agent == resultMissingTestSeat && seen[r] {
						t.Fatalf("the seat's history was read twice with limit %d at minute %d", r.limit, m)
					}
					seen[r] = true
				}
				read = len(f.reads())
			}
			if !slices.Equal(got[condStall], tc.stall) || !slices.Equal(got[condResultMissing], tc.missing) {
				t.Errorf("ALERTs of the stall at minutes %v, of result_missing at %v; want %v and %v", got[condStall], got[condResultMissing], tc.stall, tc.missing)
			}
			if want := len(tc.stall) + len(tc.missing); triggers != want {
				t.Errorf("%d watcher triggers; want %d, one for each ALERT", triggers, want)
			}
		})
	}
}

// AC10: a leader that does nothing but answer an ALERT about a seat with one
// line to the watchdog, a codex leader that waits inside its turn, keeps the
// ALERT from becoming an item, the repeated one too. One it does not answer
// becomes an item after deadman_minutes, 10 here. The last 20 lines of the
// team, which the older check counts the leader's lines in, hold none of the
// leader's throughout.
func TestWatch_Repeat_ALeaderThatAnswersTheWatchdogGetsNoItem(t *testing.T) {
	type line struct {
		after    int // minutes after the first ALERT
		from, to string
	}
	answer := func(after int) line { return line{after, LeaderIdentity, watchdogIdentity} }
	for _, tc := range []struct {
		name      string
		lines     []line
		fill      int // the watch's own lines after the answer
		unread    bool
		alerts    []int
		itemAfter int // minutes after the first ALERT; 0 for no item
	}{
		{name: "each ALERT answered", lines: []line{answer(2), answer(32), answer(62)}, alerts: []int{0, 30, 60}},
		{name: "each ALERT answered, behind 60 lines", lines: []line{answer(2), answer(32), answer(62)}, fill: 60, alerts: []int{0, 30, 60}},
		{name: "only the first ALERT answered", lines: []line{answer(2)}, alerts: []int{0, 30}, itemAfter: 41},
		{name: "no answer", alerts: []int{0}, itemAfter: 11},
		{name: "a line before the ALERT and one in its second", lines: []line{answer(-1), answer(0)}, alerts: []int{0}, itemAfter: 11},
		{name: "a line of another seat", lines: []line{{2, "reviewer", watchdogIdentity}}, alerts: []int{0}, itemAfter: 11},
		{name: "a line to another seat", lines: []line{{2, LeaderIdentity, "reviewer"}}, alerts: []int{0}, itemAfter: 11},
		{name: "the history cannot be read", lines: []line{answer(2)}, unread: true, alerts: []int{0}, itemAfter: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eachSeatCondition(t, func(t *testing.T, f *seatRepeatFixture) {
				f.leaderReply = watchAgentReply("working", 1)
				f.a.HistorySeq[agmsgTeam("org-a")] = []string{strings.TrimSpace(strings.Repeat("  ● [2026-01-01T00:00:00Z] reviewer → leader: TYPE: HEARTBEAT\n", 20))}
				steps := map[int]func(){}
				for _, l := range tc.lines {
					steps[f.first+l.after] = func() {
						f.lineAt(f.clk.Now(), l.from, l.to, "TYPE: HEARTBEAT")
						for range tc.fill {
							f.lineAt(f.clk.Now().Add(time.Second), watchdogIdentity, LeaderIdentity, "TYPE: ALERT")
						}
					}
				}
				itemAt := 0
				for _, after := range []int{11, 41, 71} {
					steps[f.first+after-1] = func() {
						if itemAt == 0 && len(f.items(t)) > 0 {
							t.Errorf("an item before minute %d after the first ALERT", after)
						}
					}
					steps[f.first+after+1] = func() {
						if itemAt == 0 && len(f.items(t)) > 0 {
							itemAt = after
						}
					}
				}
				if tc.unread {
					steps[f.first+1] = func() { f.hist.err = errors.New("no answer") }
				}
				f.assertAlertsAt(t, f.alertsAt(t, f.first+80, steps), slices.Clone(tc.alerts)...)
				if itemAt != tc.itemAfter {
					t.Errorf("the seat's item came %d minutes after the first ALERT (0 for none); want %d", itemAt, tc.itemAfter)
				}
			})
		})
	}
}

// TestLeaderWroteToWatchdogSince covers how far back the watchdog's history is
// read for the leader's answer to an ALERT of minute 10.
func TestLeaderWroteToWatchdogSince(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer int // minute of the leader's line, -1 for none
		before int // lines of the watch at minute 5
		after  int // and at minute 20
		want   bool
		limits []int
	}{
		{name: "no history", answer: -1, limits: []int{50}},
		{name: "an answer", answer: 12, before: 60, after: 3, want: true, limits: []int{50}},
		{name: "no answer, a line before the ALERT in reach", answer: -1, before: 60, after: 49, limits: []int{50}},
		{name: "an answer behind 50 lines", answer: 12, after: 50, want: true, limits: []int{50, 200}},
		{name: "no answer, 60 lines since", answer: -1, before: 200, after: 60, limits: []int{50, 200}},
		{name: "an answer out of reach", answer: 12, after: 1000, limits: []int{50, 200, 1000}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newUsageLimitFixture(t)
			hist, t0 := f.useHistory(), f.clk.Now()
			at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }
			if tc.answer >= 0 {
				hist.line(at(tc.answer), LeaderIdentity, watchdogIdentity, "waiting for the gate")
			}
			for range tc.before {
				hist.line(at(5), watchdogIdentity, LeaderIdentity, "TYPE: ALERT")
			}
			for range tc.after {
				hist.line(at(20), watchdogIdentity, LeaderIdentity, "TYPE: ALERT")
			}
			if got := f.run.leaderWroteToWatchdogSince("org-a", at(10).UTC().Format(time.RFC3339)); got != tc.want {
				t.Errorf("leaderWroteToWatchdogSince = %t; want %t", got, tc.want)
			}
			if !slices.Equal(hist.watchdogReads, tc.limits) {
				t.Errorf("limits %v; want %v", hist.watchdogReads, tc.limits)
			}
		})
	}
}
