package org

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/protocol"
)

// The tests of a leader that waits for the result of a TASK
// (leaderAwaitsResult, lastSeatLineTS; plan 2027-01-01-watch-stall, Scope 3).

// useHistory gives f an agmsg whose history answers a read with an agent from
// its records (resultMissingAgmsg), and returns it.
func (f *usageLimitFixture) useHistory() *resultMissingAgmsg {
	hist := &resultMissingAgmsg{fakeWatchAgmsg: f.a}
	f.o.Agmsg = hist
	return hist
}

// sentAt records the `sent` event of a real send of text to seat at at.
func (f *usageLimitFixture) sentAt(t *testing.T, at time.Time, seat, text string) {
	t.Helper()
	if err := f.o.Manifest.Append(ManifestEvent{
		TS: at.UTC().Format(time.RFC3339), OrgID: "org-a", SeatID: seat, Event: EventSent, Details: truncateForDetails(text),
	}); err != nil {
		t.Fatal(err)
	}
}

// line adds a line from from to to with body at at to the history.
func (f *resultMissingAgmsg) line(at time.Time, from, to, body string) {
	f.histMu.Lock()
	defer f.histMu.Unlock()
	f.records = append(f.records, agmsgHistoryRecord{At: at, From: from, To: to, Body: body})
}

// taskText, resultText, and reviewText are messages with TASK_ID id.
func taskText(id string) string   { return "TYPE: TASK\nTASK_ID: " + id + "\n\nimplement the slice" }
func resultText(id string) string { return "TYPE: RESULT\nTASK_ID: " + id + "\n\ndone" }
func reviewText(id string) string { return "TYPE: REVIEW\nTASK_ID: " + id + "\n\nno finding" }

// leaderWaitFixture is a newLeaderTurnFixture with an implementer and a
// reviewer that wait for input and never stall, and an agmsg history.
type leaderWaitFixture struct {
	*usageLimitFixture
	hist *resultMissingAgmsg
	t0   time.Time // minute 0
}

func newLeaderWaitFixture(t *testing.T, driver, screen string) *leaderWaitFixture {
	t.Helper()
	f := newLeaderTurnFixture(t, driver, usageLimitSeat{"implementer", "claude"}, usageLimitSeat{"reviewer", "claude"})
	f.seatReplies("implementer", "idle")
	f.seatReplies("reviewer", "idle")
	f.screen(t, LeaderIdentity, screen)
	return &leaderWaitFixture{usageLimitFixture: f, hist: f.useHistory(), t0: f.clk.Now()}
}

// at is minute m.
func (f *leaderWaitFixture) at(m int) time.Time { return f.t0.Add(time.Duration(m) * time.Minute) }

// send and says are a message the leader sends seat with `ralph org send`, and
// a line seat sends the leader over agmsg, at minute m.
func (f *leaderWaitFixture) send(t *testing.T, m int, seat, text string) {
	t.Helper()
	f.sentAt(t, f.at(m), seat, text)
}
func (f *leaderWaitFixture) says(m int, seat, text string) {
	f.hist.line(f.at(m), seat, LeaderIdentity, text)
}

// stalls is leaderStallsAt with what happens at a minute (steps), before its
// cycle, and the leader's reply the same in every cycle.
func (f *leaderWaitFixture) stalls(t *testing.T, last int, reply string, steps map[int]func()) []string {
	t.Helper()
	return f.leaderStallsAt(t, last, func(m int) string {
		if step := steps[m]; step != nil {
			step()
		}
		return reply
	})
}

// The screens of a leader, of testdata/resume.
const (
	leaderIdleScreen    = "claude-idle-after-reply.txt"
	leaderWorkingScreen = "claude-working-tool.txt"
	leaderErrorScreen   = "claude-enotfound.txt"
	codexWorkingScreen  = "codex-working-tool.txt"
)

// AC1: the other four of the nine items of 2026-12-31
// (docs/evidence/watch-leader-stall-causes-2027-01-01.md): the leader had sent
// its implementer a TASK and ended its turn, and the implementer, whose result
// came later, had ended its own to wait for a background command. In the cycle
// of its ALERT each leader meets the check that raised the item, and gets no
// stall. Where the record gives no end of the leader's turn, it ended when the
// TASK was sent, which gives its clock the most time. Without the TASK the two
// that had ended their turn long before do stall, so it is the TASK that holds
// them.
func TestWatch_LeaderStall_TheItemsOf20261231ThatWaitedForAResultAreNotRaised(t *testing.T) {
	at := func(clock string) time.Time {
		t.Helper()
		ts, err := time.Parse(time.RFC3339, "2027-01-01T"+clock+"+09:00")
		if err != nil {
			t.Fatal(err)
		}
		return ts
	}
	for _, tc := range []struct {
		name, lastEvent, task, turnEnd, alert string
		withoutTask                           int // the leader's stalls when no TASK is in the ledger
	}{
		{"e11 seat-claude-state", "00:05:58", "00:06:56", "00:06:59", "00:21:25", 0},
		{"e15 explain-skill", "00:43:41", "01:00:43", "01:00:54", "01:02:53", 0},
		{"e16 seat-claude-state", "00:05:58", "00:32:58", "00:32:58", "01:03:37", 1},
		{"e17 scripted-checks", "00:36:53", "00:41:51", "00:41:51", "01:10:11", 1},
	} {
		for _, sent := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, TASK sent %t", tc.name, sent), func(t *testing.T) {
				f := newUsageLimitFixture(t)
				f.o.Config.Watchdog.StallMinutes, f.o.Config.Watchdog.LeaderTurnMinutes = 15, 30
				f.rerun(nil)
				f.useHistory()
				lastEvent, alert := at(tc.lastEvent), at(tc.alert)
				for _, s := range []usageLimitSeat{{LeaderIdentity, "claude"}, {"implementer", "claude"}} {
					appendUsageLimitSeat(t, f.o, lastEvent.Add(-10*time.Minute), s, usageLimitPane(s.id))
				}
				f.sentAt(t, lastEvent, LeaderIdentity, "TYPE: DECISION\n\napproved")
				f.screen(t, LeaderIdentity, leaderIdleScreen)

				tasked := false
				reply, prev := "", ""
				first := int(alert.Sub(lastEvent) / (30 * time.Second))
				for k := first; k >= 0; k-- {
					now := alert.Add(-time.Duration(k) * 30 * time.Second)
					if sent && !tasked && !now.Before(at(tc.task)) {
						f.sentAt(t, at(tc.task), "implementer", taskText("s1"))
						tasked = true
					}
					prev, reply = reply, turnReply("working", 48, first-k)
					if !now.Before(at(tc.turnEnd)) {
						reply = turnReply("done", 49, 0)
					}
					f.reply(LeaderIdentity, reply)
					f.reply("implementer", watchAgentReply("done", first-k))
					f.cycleAt(t, now)
				}

				if prev != reply || !isStallByTime(lastEvent.UTC().Format(time.RFC3339), alert, 15) {
					t.Fatalf("the leader does not meet the check that raised the item: replies %q and %q, last event %s", prev, reply, tc.lastEvent)
				}
				want := tc.withoutTask
				if sent {
					want = 0
				}
				if got := f.leaderStalls(t); len(got) != want {
					t.Errorf("stall ALERTs about the leader %+v; want %d", got, want)
				}
			})
		}
	}
}

// AC3: a claude leader over leader_turn_minutes gets its stall with the result
// of a TASK still to come, and a codex leader gets none, as codex waits for a
// seat inside its turn. The seat's own ALERT then becomes an item. When the
// watch cannot tell that the codex leader waits, it gets its stall too.
func TestWatch_LeaderStall_ALongTurnWithAResultToComeIsRaisedForClaudeOnly(t *testing.T) {
	for _, tc := range []struct {
		name, driver, screen string
		setup                func(f *leaderWaitFixture)
		want                 []string
	}{
		{name: "claude", driver: "claude", screen: leaderWorkingScreen, want: []string{"31 long_turn"}},
		{name: "codex", driver: "codex", screen: codexWorkingScreen},
		{name: "codex, the history cannot be read", driver: "codex", screen: codexWorkingScreen, want: []string{"31 long_turn"},
			setup: func(f *leaderWaitFixture) { f.hist.err = errors.New("no answer") }},
		{name: "codex, the seat's process ended", driver: "codex", screen: codexWorkingScreen, want: []string{"31 long_turn"},
			setup: func(f *leaderWaitFixture) {
				f.h.AgentGetErrSeq[herdrAgentName("org-a", "implementer")] = []error{errors.New("agent not found")}
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, tc.driver, tc.screen)
			if tc.setup != nil {
				tc.setup(f)
			}
			got := f.stalls(t, 60, turnReply("working", 48, 0), map[int]func(){
				1: func() { f.send(t, 1, "implementer", taskText("t1")) },
			})
			if !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
			if tc.name == "codex" && !slices.ContainsFunc(mustReadInbox(t, f.o.Inbox).Items, func(item InboxItem) bool {
				return alertIDKey(item.AlertID) == conditionKey("org-a", "implementer", condResultMissing)
			}) {
				t.Error("no item of the implementer's result_missing; want one, as the leader did not act on its ALERT")
			}
		})
	}
}

// AC3, its second half: once no result is to come, the turn of a codex leader
// counts from the later of its start and the last line a seat sent the leader,
// so the result of a long TASK brings no stall in the cycle it comes in. The
// ALERT says how long the turn has run. A claude leader, and a codex leader
// whose histories cannot be read, count from the start of the turn.
func TestWatch_LeaderStall_ACodexLeadersTurnCountsFromTheLastLineOfASeat(t *testing.T) {
	type steps = map[int]func()
	task := func(t *testing.T, f *leaderWaitFixture, m int, seat, id string) func() {
		return func() { f.send(t, m, seat, taskText(id)) }
	}
	line := func(f *leaderWaitFixture, m int, seat, text string) func() {
		return func() { f.says(m, seat, text) }
	}
	for _, tc := range []struct {
		name, driver string // driver is codex when empty
		turnFrom     int    // the minute the turn starts at
		steps        func(t *testing.T, f *leaderWaitFixture) steps
		want         []string
		minutes      int // of the turn in the ALERT
	}{
		{name: "the result comes after the limit", want: []string{"71 long_turn"}, minutes: 71, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 40: line(f, 40, "implementer", resultText("t1"))}
		}},
		{name: "a claude leader", driver: "claude", want: []string{"31 long_turn"}, minutes: 31, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 20: line(f, 20, "implementer", resultText("t1"))}
		}},
		{name: "the result comes before the limit", want: []string{"51 long_turn"}, minutes: 51, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 20: line(f, 20, "implementer", resultText("t1"))}
		}},
		{name: "the line is older than the turn", turnFrom: 10, want: []string{"41 long_turn"}, minutes: 31, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 5: line(f, 5, "implementer", resultText("t1"))}
		}},
		{name: "a seat that asks the leader", want: []string{"51 long_turn"}, minutes: 51, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 20: line(f, 20, "implementer", "TYPE: QUESTION\n\nwhich one?")}
		}},
		{name: "the later of two seats", want: []string{"81 long_turn"}, minutes: 81, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{
				1:  func() { f.send(t, 1, "implementer", taskText("t1")); f.send(t, 1, "reviewer", taskText("r1")) },
				35: line(f, 35, "implementer", resultText("t1")),
				50: line(f, 50, "reviewer", reviewText("r1")),
			}
		}},
		{name: "another TASK after the result", want: []string{"111 long_turn"}, minutes: 111, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{
				1:  task(t, f, 1, "implementer", "t1"),
				40: line(f, 40, "implementer", resultText("t1")),
				50: task(t, f, 50, "implementer", "t2"),
				80: line(f, 80, "implementer", resultText("t2")),
			}
		}},
		{name: "the histories cannot be read from the result on", want: []string{"40 long_turn"}, minutes: 40, steps: func(t *testing.T, f *leaderWaitFixture) steps {
			return steps{1: task(t, f, 1, "implementer", "t1"), 40: func() {
				f.says(40, "implementer", resultText("t1"))
				f.hist.err = errors.New("no answer")
			}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			driver, screen := "codex", codexWorkingScreen
			if tc.driver != "" {
				driver, screen = tc.driver, leaderWorkingScreen
			}
			f := newLeaderWaitFixture(t, driver, screen)
			steps := tc.steps(t, f)
			got := f.leaderStallsAt(t, 115, func(m int) string {
				if m == tc.turnFrom+31 {
					for _, r := range f.hist.reads {
						if r.agent == LeaderIdentity {
							t.Fatal("the leader's history was read before the turn was over its limit; want no read until then")
						}
					}
				}
				if step := steps[m]; step != nil {
					step()
				}
				if m < tc.turnFrom {
					return turnReply("working", 48, 0)
				}
				return turnReply("working", 50, 0)
			})
			if !slices.Equal(got, tc.want) {
				t.Fatalf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
			want := fmt.Sprintf("one turn of the leader has run for %d minutes;", tc.minutes)
			if got := f.leaderStalls(t)[0].Body; !strings.HasPrefix(got, want) {
				t.Errorf("ALERT text %q; want it to start with %q", got, want)
			}
		})
	}
}

// AC4: a leader that ended its turn gets no stall while a seat has a TASK
// whose result has not come, though that seat sits waiting for input, too. Once
// the last RESULT or REVIEW has come, its clock starts at that line, and it is
// raised once stall_minutes have passed since.
func TestWatch_LeaderStall_ALeaderThatWaitsForAResultIsNotRaised(t *testing.T) {
	for _, tc := range []struct {
		name  string
		steps func(t *testing.T, f *leaderWaitFixture) map[int]func()
		want  []string
	}{
		{name: "the result never comes", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() { return nil }},
		{name: "a RESULT at minute 40", want: []string{"56 idle"}, steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){40: func() { f.says(40, "implementer", resultText("t1")) }}
		}},
		{name: "a REVIEW at minute 40", want: []string{"56 idle"}, steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){40: func() { f.says(40, "implementer", reviewText("t1")) }}
		}},
		{name: "a RESULT before the seat's own clock ran out", want: []string{"21 idle"}, steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){5: func() { f.says(5, "implementer", resultText("t1")) }}
		}},
		{name: "a RESULT of another TASK", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){40: func() { f.says(40, "implementer", resultText("t0")) }}
		}},
		{name: "two seats, one result", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){
				2:  func() { f.send(t, 2, "reviewer", taskText("r1")) },
				30: func() { f.says(30, "reviewer", reviewText("r1")) },
			}
		}},
		{name: "two seats, both results", want: []string{"56 idle"}, steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){
				2:  func() { f.send(t, 2, "reviewer", taskText("r1")) },
				30: func() { f.says(30, "reviewer", reviewText("r1")) },
				40: func() { f.says(40, "implementer", resultText("t1")) },
			}
		}},
		{name: "a second TASK after the RESULT", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){
				10: func() { f.says(10, "implementer", resultText("t1")) },
				12: func() { f.send(t, 12, "implementer", taskText("t2")) },
			}
		}},
		{name: "a QUESTION the leader answered", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){
				10: func() { f.says(10, "implementer", "TYPE: QUESTION\n\nwhich one?") },
				12: func() { f.send(t, 12, "implementer", "TYPE: DECISION\n\nthe first") },
			}
		}},
		{name: "one seat waits for the leader, another has a TASK", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){
				2:  func() { f.send(t, 2, "reviewer", taskText("r1")) },
				10: func() { f.says(10, "implementer", "TYPE: QUESTION\n\nwhich one?") },
			}
		}},
		{name: "a BLOCKED of another TASK", steps: func(t *testing.T, f *leaderWaitFixture) map[int]func() {
			return map[int]func(){10: func() { f.says(10, "implementer", "TYPE: BLOCKED\nTASK_ID: t0\n\nno access") }}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
			f.send(t, 0, "implementer", taskText("t1"))
			if got := f.stalls(t, 65, turnReply("done", 49, 0), tc.steps(t, f)); !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
		})
	}
}

// AC5: none of these says that the leader waits for the result of a TASK, so
// an idle leader gets its stall, stall_minutes after it last moved or a seat
// last wrote to it.
func TestWatch_LeaderStall_WhatDoesNotShowThatTheLeaderWaitsRaisesIt(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, f *leaderWaitFixture)
		want  string
	}{
		{name: "the TASK is done", want: "17 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			f.says(1, "implementer", resultText("t1"))
		}},
		{name: "the seat's process ended", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			f.h.AgentGetErrSeq[herdrAgentName("org-a", "implementer")] = []error{errors.New("agent not found")}
		}},
		{name: "the seat was stopped", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			if err := f.o.Manifest.Append(ManifestEvent{TS: f.at(2).UTC().Format(time.RFC3339), OrgID: "org-a", SeatID: "implementer", Event: EventStopped}); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "the seat was started again", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			appendUsageLimitSeat(t, f.o, f.at(2), usageLimitSeat{"implementer", "claude"}, usageLimitPane("implementer"))
		}},
		{name: "a STOP after the TASK", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			f.send(t, 2, "implementer", "TYPE: STOP\n\nstop here")
		}},
		{name: "the history cannot be read", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) { f.hist.err = errors.New("no answer") }},
		{name: "a line that does not parse", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			raw := "  ○ [yesterday] leader → implementer: x"
			f.hist.raw = &raw
		}},
		{name: "the history does not reach back to the TASK", want: "16 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			for range slices.Max(resultMissingHistoryLimits) {
				f.hist.line(f.at(2), LeaderIdentity, "implementer", "TYPE: HEARTBEAT")
			}
		}},
		{name: "a QUESTION the leader has not answered", want: "18 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			f.says(2, "implementer", "TYPE: QUESTION\n\nwhich one?")
		}},
		{name: "a BLOCKED the leader has not answered", want: "18 idle", setup: func(t *testing.T, f *leaderWaitFixture) {
			f.says(2, "implementer", "TYPE: BLOCKED\nTASK_ID: t1\n\nno access")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
			f.send(t, 0, "implementer", taskText("t1"))
			tc.setup(t, f)
			if got := f.stalls(t, 40, turnReply("done", 49, 0), nil); !slices.Equal(got, []string{tc.want}) {
				t.Errorf("the leader's stall ALERTs %q; want [%s]", got, tc.want)
			}
		})
	}
}

// limitSeat makes seat stand still from now on with a usage limit on its
// screen; the watch reads it so once stall_minutes have passed since its TASK.
func (f *leaderWaitFixture) limitSeat(t *testing.T, seat string) {
	t.Helper()
	f.reply(seat, watchAgentReply("done", 0))
	f.screen(t, seat, "claude-session-limit.txt")
}

// AC5 and D5: the result of a seat stopped on a usage limit is not awaited,
// for an idle leader and for a codex leader in a turn alike. Another seat with
// a TASK of its own still is.
func TestWatch_LeaderStall_AUsageLimitedSeatIsNotAwaited(t *testing.T) {
	for _, tc := range []struct {
		name, driver, screen, reply string
		reviewerTask                bool
		want                        []string
	}{
		{name: "an idle leader", driver: "claude", screen: leaderIdleScreen, reply: turnReply("done", 49, 0), want: []string{"17 idle"}},
		{name: "a codex leader in a turn", driver: "codex", screen: codexWorkingScreen, reply: turnReply("working", 48, 0), want: []string{"31 long_turn"}},
		{name: "an idle leader, and the reviewer has a TASK", driver: "claude", screen: leaderIdleScreen, reply: turnReply("done", 49, 0), reviewerTask: true},
		{name: "a codex leader in a turn, and the reviewer has a TASK", driver: "codex", screen: codexWorkingScreen, reply: turnReply("working", 48, 0), reviewerTask: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, tc.driver, tc.screen)
			f.limitSeat(t, "implementer")
			got := f.stalls(t, 60, tc.reply, map[int]func(){1: func() {
				f.send(t, 1, "implementer", taskText("t1"))
				if tc.reviewerTask {
					f.send(t, 1, "reviewer", taskText("r1"))
				}
			}})
			if !slices.Equal(got, tc.want) {
				t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
			}
			if items := f.usageLimitedItems(t); len(items) != 1 {
				t.Errorf("usage_limited items %+v; want the one of the implementer", items)
			}
		})
	}
}

// AC5: an org whose seat stays stopped on a usage limit does not go silent
// once a human has closed its items. The items of the usage limit and of the
// leader's stall come at minute 17 and are both resolved at minute 30. A
// Monitor wakes the leader every 25 minutes, so its stall clears and rises,
// and the first rise more than 30 minutes after the resolve, at minute 66, is
// a new item, which the later rises recur on. At minute 220 the seat's reply
// changes once: for that cycle the watch takes the seat for one that works on
// its TASK, so both conditions clear, and in the next one the usage limit is a
// new item, as its own was closed, and the leader's stall recurs on its open
// one.
func TestWatch_LeaderStall_AClosedUsageLimitDoesNotSilenceTheOrg(t *testing.T) {
	u := newLeaderTurnFixture(t, "claude", usageLimitSeat{"implementer", "claude"})
	f := &leaderWaitFixture{usageLimitFixture: u, hist: u.useHistory(), t0: u.clk.Now()}
	f.screen(t, LeaderIdentity, leaderIdleScreen)
	f.limitSeat(t, "implementer")
	var got []string
	items := 0
	note := func(m int) { // the items of the cycle of minute m-1
		all := mustReadInbox(t, f.o.Inbox).Items
		for _, item := range all[items:] {
			got = append(got, fmt.Sprintf("%d %s", m-1, alertIDConditionType(item.AlertID)))
		}
		items = len(all)
	}
	f.leaderStallsAt(t, 300, func(m int) string {
		note(m)
		switch m {
		case 1:
			f.send(t, 1, "implementer", taskText("t1"))
		case 30:
			for _, item := range mustReadInbox(t, f.o.Inbox).Items {
				f.resolve(t, item.ID)
			}
		case 220:
			f.reply("implementer", watchAgentReply("done", 1))
		}
		return turnReply("done", 49, m/25)
	})
	note(301)
	slices.Sort(got[:2]) // the two of minute 17, in either order
	if want := []string{"17 stall", "17 usage_limited", "66 stall", "221 usage_limited"}; !slices.Equal(got, want) {
		t.Fatalf("items by minute %q; want %q", got, want)
	}
	stall := mustReadInbox(t, f.o.Inbox).Items[2]
	var recurred []int
	for _, ev := range recurredEvents(stall) {
		at, err := time.Parse(time.RFC3339, ev.TS)
		if err != nil {
			t.Fatal(err)
		}
		recurred = append(recurred, int(at.Sub(f.t0)/time.Minute))
	}
	if want := []int{91, 116, 141, 166, 191, 216, 221, 241, 266, 291}; stall.State != InboxStateOpen || !slices.Equal(recurred, want) {
		t.Errorf("the leader's item is %s and recurred at minutes %v; want it open, and %v", stall.State, recurred, want)
	}
}

// A history the seat's result_missing found out of reach of the TASK is not
// read again for the leader either.
func TestWatch_LeaderStall_AHistoryOutOfReachIsNotReadAgain(t *testing.T) {
	f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
	f.send(t, 0, "implementer", taskText("t1"))
	for range slices.Max(resultMissingHistoryLimits) {
		f.hist.line(f.at(1), LeaderIdentity, "implementer", "TYPE: HEARTBEAT")
	}
	f.stalls(t, 20, turnReply("done", 49, 0), nil)
	var limits []int
	for _, r := range f.hist.reads {
		if r.agent == "implementer" {
			limits = append(limits, r.limit)
		}
	}
	if !slices.Equal(limits, resultMissingHistoryLimits) {
		t.Errorf("limits of the reads of the implementer's history: %v; want %v, once", limits, resultMissingHistoryLimits)
	}
}

// The history of a seat is read for a leader that would otherwise stall, and
// at most once in a cycle, the seat's own result_missing included. The
// leader's own history is read, once, only for a leader that waits for
// nothing.
func TestWatch_LeaderStall_TheHistoryOfASeatIsReadOnceInACycle(t *testing.T) {
	f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
	f.send(t, 5, "implementer", taskText("t1")) // its result_missing reads from minute 20 on
	f.send(t, 5, "reviewer", "TYPE: DECISION\n\nno TASK")
	got := map[int][]string{}
	seen := 0
	note := func(m int) { // the reads of the cycle of minute m-1
		for _, r := range f.hist.reads[seen:] {
			got[m-1] = append(got[m-1], r.agent)
		}
		seen = len(f.hist.reads)
	}
	f.leaderStallsAt(t, 32, func(m int) string {
		note(m)
		if m == 30 {
			f.says(30, "implementer", resultText("t1"))
		}
		return turnReply("done", 49, 0)
	})
	note(33)
	want := map[int][]string{}
	for m := 16; m <= 32; m++ {
		want[m] = []string{"implementer"}
	}
	want[30] = append(want[30], LeaderIdentity)
	want[31], want[32] = []string{LeaderIdentity}, []string{LeaderIdentity}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("agents whose history was read, by minute: %v; want %v", got, want)
	}
}

// AC8: what the leader's stall reads of a seat's TASK does not reach the seat's
// own conditions. The implementer works until minute 20 and then sits with the
// same answer, its last event the TASK of minute 0, so its stall would hold
// from minute 21 on, but the clock of its result_missing holds it until minute
// 35. The leader, idle all along, reads at minute 20, before the seat does,
// that the TASK is done, or that the history does not reach back to it, and
// gets its stall.
func TestWatch_LeaderStall_TheReadForTheLeaderDoesNotEndTheSeatsOwnClock(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(f *leaderWaitFixture)
	}{
		{"the TASK is done", func(f *leaderWaitFixture) { f.says(1, "implementer", resultText("t1")) }},
		{"the history does not reach back", func(f *leaderWaitFixture) {
			for range slices.Max(resultMissingHistoryLimits) {
				f.hist.line(f.at(1), LeaderIdentity, "implementer", "TYPE: HEARTBEAT")
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderWaitFixture(t, "claude", leaderIdleScreen)
			f.send(t, 0, "implementer", taskText("t1"))
			tc.setup(f)
			raised := 0
			got := f.leaderStallsAt(t, 40, func(m int) string {
				if raised == 0 && slices.ContainsFunc(f.alerts(condStall), func(a string) bool { return strings.Contains(a, "\nSEAT: implementer\n") }) {
					raised = m - 1
				}
				f.reply("implementer", watchAgentReply("idle", 20))
				if m < 20 {
					f.reply("implementer", watchAgentReply("working", m))
				}
				return turnReply("done", 49, 0)
			})
			if want := []string{"20 idle"}; raised != 35 || !slices.Equal(got, want) {
				t.Errorf("the implementer's stall rose at minute %d, the leader's %q; want minute 35 and %q", raised, got, want)
			}
		})
	}
}

// TestLastSeatLineTS covers what counts as a line of a seat to the leader, and
// how far back it is looked for.
func TestLastSeatLineTS(t *testing.T) {
	type line struct {
		minute   int
		from, to string
	}
	alerts := func(n int) []line { return slices.Repeat([]line{{20, watchdogIdentity, LeaderIdentity}}, n) }
	for _, tc := range []struct {
		name    string
		lines   []line
		err     error
		want    int // minute, -1 for none
		unknown bool
		limits  []int
	}{
		{name: "no history", want: -1, limits: []int{50}},
		{name: "the last of two seats", lines: []line{{3, "implementer", LeaderIdentity}, {7, "reviewer", LeaderIdentity}, {5, "implementer", LeaderIdentity}}, want: 7, limits: []int{50}},
		{name: "a seat that ended", lines: []line{{3, "gone", LeaderIdentity}}, want: 3, limits: []int{50}},
		{name: "the leader's own lines and the watch's do not count", lines: append([]line{{3, "implementer", LeaderIdentity}, {9, LeaderIdentity, watchdogIdentity}, {9, LeaderIdentity, LeaderIdentity}, {9, LeaderIdentity, "implementer"}}, alerts(1)...), want: 3, limits: []int{50}},
		{name: "only the watch's", lines: alerts(49), want: -1, limits: []int{50}},
		{name: "behind 50 of the watch's", lines: append(alerts(50), line{3, "implementer", LeaderIdentity}), want: 3, limits: []int{50, 200}},
		{name: "behind 1000 of the watch's", lines: append(alerts(1000), line{3, "implementer", LeaderIdentity}), want: -1, unknown: true, limits: []int{50, 200, 1000}},
		{name: "the history cannot be read", lines: []line{{3, "implementer", LeaderIdentity}}, err: errors.New("no answer"), want: -1, unknown: true, limits: []int{50}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newUsageLimitFixture(t)
			hist, t0 := f.useHistory(), f.clk.Now()
			hist.err = tc.err
			for _, l := range tc.lines {
				hist.line(t0.Add(time.Duration(l.minute)*time.Minute), l.from, l.to, "TYPE: "+protocol.TypeHeartbeat)
			}
			want := ""
			if tc.want >= 0 {
				want = t0.Add(time.Duration(tc.want) * time.Minute).UTC().Format(time.RFC3339)
			}
			if got, ok := f.run.lastSeatLineTS(&watchOrgCycle{}, "org-a"); got != want || ok == tc.unknown {
				t.Errorf("lastSeatLineTS = %q, %t; want %q, %t", got, ok, want, !tc.unknown)
			}
			var limits []int
			for _, r := range hist.reads {
				if r.agent != LeaderIdentity {
					t.Errorf("read %+v; want the leader's history", r)
				}
				limits = append(limits, r.limit)
			}
			if !slices.Equal(limits, tc.limits) {
				t.Errorf("limits %v; want %v", limits, tc.limits)
			}
		})
	}
}
