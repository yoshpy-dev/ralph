package org

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/protocol"
)

// The tests of the leader's stall (watch_leader_stall.go; plan
// 2027-01-01-watch-stall). The two conditions that hold back an idle leader's
// stall, a busy seat and an open inbox item, have theirs in watch_test.go.

// newLeaderTurnFixture is a usageLimitFixture with the default minutes,
// stall_minutes 15 and leader_turn_minutes 30, whose leader (driver) and seats
// are spawned at the clock's time, minute 0 of leaderStallsAt.
func newLeaderTurnFixture(t *testing.T, driver string, seats ...usageLimitSeat) *usageLimitFixture {
	t.Helper()
	f := newUsageLimitFixture(t)
	f.o.Config.Watchdog.StallMinutes, f.o.Config.Watchdog.LeaderTurnMinutes = 15, 30
	f.rerun(nil)
	for _, s := range append([]usageLimitSeat{{LeaderIdentity, driver}}, seats...) {
		appendUsageLimitSeat(t, f.o, f.clk.Now(), s, usageLimitPane(s.id))
	}
	return f
}

// turnReply is a `herdr agent get` reply with status, state_change_seq seq,
// and a text that differs for each revision.
func turnReply(status string, seq, revision int) string {
	return fmt.Sprintf(`{"id":"cli:agent:get","result":{"agent":{"agent_status":%q,"name":"x","revision":%d,"state_change_seq":%d},"type":"agent_info"}}`, status, revision, seq)
}

// cycleAt moves the clock to at and runs one cycle of org-a.
func (f *usageLimitFixture) cycleAt(t *testing.T, at time.Time) {
	t.Helper()
	f.clk.Advance(at.Sub(f.clk.Now()))
	if err := f.run.evaluateCycle("org-a", f.status); err != nil {
		t.Fatalf("evaluateCycle: %v", err)
	}
}

// leaderStalls returns the stall ALERTs about the leader, parsed.
func (f *usageLimitFixture) leaderStalls(t *testing.T) []protocol.Message {
	t.Helper()
	var out []protocol.Message
	for _, text := range f.alerts(condStall) {
		m, err := protocol.Parse(text)
		if err != nil || protocol.ValidateText(text, protocol.DefaultMaxBodyChars) != nil {
			t.Fatalf("ALERT %q does not pass the protocol check", text)
		}
		if m.Fields["SEAT"] == LeaderIdentity {
			out = append(out, m)
		}
	}
	return out
}

// leaderStallsAt runs one cycle a minute, from minute 0 (the clock's time) to
// last, with the leader's reply of each minute, asked for at that minute, and
// returns "<minute> <CAUSE>" for each stall ALERT about the leader.
func (f *usageLimitFixture) leaderStallsAt(t *testing.T, last int, reply func(m int) string) []string {
	t.Helper()
	t0 := f.clk.Now()
	var out []string
	for m := 0; m <= last; m++ {
		at := t0.Add(time.Duration(m) * time.Minute)
		f.clk.Advance(at.Sub(f.clk.Now()))
		f.reply(LeaderIdentity, reply(m))
		f.cycleAt(t, at)
		for _, a := range f.leaderStalls(t)[len(out):] {
			out = append(out, fmt.Sprintf("%d %s", m, a.Fields["CAUSE"]))
		}
	}
	return out
}

// leaderStallItem returns the one ALERT item of the inbox, parsed, and fails
// unless it is of the leader's stall with cause.
func (f *usageLimitFixture) leaderStallItem(t *testing.T, cause string) protocol.Message {
	t.Helper()
	var bodies []string
	for _, item := range mustReadInbox(t, f.o.Inbox).Items {
		if item.Type == protocol.TypeAlert {
			bodies = append(bodies, item.Body)
		}
	}
	if len(bodies) != 1 {
		t.Fatalf("ALERT items %q; want one", bodies)
	}
	m, err := protocol.Parse(bodies[0])
	if err != nil {
		t.Fatal(err)
	}
	if m.Fields["SEAT"] != LeaderIdentity || m.Fields["CONDITION"] != condStall || m.Fields["CAUSE"] != cause || m.Fields["REASON"] != "leader_is_anomaly_subject" {
		t.Errorf("item %q; want the leader's stall with CAUSE %s", bodies[0], cause)
	}
	return m
}

// constantReply answers the same text in every cycle.
func constantReply(out string) func(int) string {
	return func(int) string { return out }
}

// styledWatchHerdr is usageLimitHerdr with the styles of the panes (ansi). A
// pane with none cannot be read with its styles.
type styledWatchHerdr struct {
	*usageLimitHerdr
	ansi map[string]string
}

func (h *styledWatchHerdr) PaneReadANSI(_ context.Context, paneID string, _ int) (string, error) {
	if text, ok := h.ansi[paneID]; ok {
		return text, nil
	}
	return "", errors.New("no styled answer")
}

// styledLeaderScreen shows the fixture name in the leader's pane, with the
// styles of its .ansi twin when styles is true.
func (f *usageLimitFixture) styledLeaderScreen(t *testing.T, name string, styles bool) {
	t.Helper()
	f.screen(t, LeaderIdentity, name)
	h := &styledWatchHerdr{f.uh, map[string]string{}}
	if styles {
		h.ansi[usageLimitPane(LeaderIdentity)] = readResumeScreenANSI(t, name)
	}
	f.o.Herdr = h
}

// AC1: five of the nine items of 2026-12-31
// (docs/evidence/watch-leader-stall-causes-2027-01-01.md), the four of a
// leader in a turn and the one of a leader that waited for an answer of its
// own subagent. Each leader is given the longest turn its record allows, from
// its last event on, and in the cycle of its ALERT it meets the check that
// raised the item: the same reply as 30 seconds before, and no event for more
// than 15 minutes. It gets no stall.
func TestWatch_LeaderStall_TheItemsOf20261231AreNotRaised(t *testing.T) {
	at := func(clock string) time.Time {
		t.Helper()
		ts, err := time.Parse(time.RFC3339, "2026-12-31T"+clock+"+09:00")
		if err != nil {
			t.Fatal(err)
		}
		return ts
	}
	// A screen neither ClassifySendScreen nor ClassifyResumeScreen knows, as
	// that of a leader whose turn ended with a subagent still running was.
	const unknown = "claude-prompt-quotes-error-interrupted.txt"
	for _, tc := range []struct {
		name, lastEvent, alert string
		turnEnd                string // "" for a leader in a turn at the ALERT
		decision               bool   // the last event is a DECISION, not the spawn
		ended                  string // herdr's status once the turn ended
		screen                 string
	}{
		{name: "e2 scripted-checks, a Bash call runs", lastEvent: "23:09:44", alert: "23:25:08", screen: "claude-working-tool.txt"},
		{name: "e3 seat-claude-state, waits for its subagent", lastEvent: "23:09:51", alert: "23:25:44", turnEnd: "23:23:50", ended: "done", screen: "claude-idle-after-reply.txt"},
		{name: "e3 seat-claude-state, herdr still says working", lastEvent: "23:09:51", alert: "23:25:44", turnEnd: "23:23:50", ended: "working", screen: unknown},
		{name: "e4 seat-claude-state, writes its reply", lastEvent: "23:09:51", alert: "23:26:49", screen: "claude-working-thinking.txt"},
		{name: "e5 scripted-checks, writes its reply", lastEvent: "23:09:44", alert: "23:27:51", screen: "claude-working-thinking.txt"},
		{name: "e9 explain-skill, edits its plan", lastEvent: "23:20:13", alert: "23:37:32", decision: true, screen: "claude-working-tool.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newUsageLimitFixture(t)
			f.o.Config.Watchdog.StallMinutes, f.o.Config.Watchdog.LeaderTurnMinutes = 15, 30
			f.rerun(nil)
			lastEvent, alert := at(tc.lastEvent), at(tc.alert)
			spawned := lastEvent
			if tc.decision {
				spawned = lastEvent.Add(-10 * time.Minute)
			}
			appendUsageLimitSeat(t, f.o, spawned, usageLimitSeat{LeaderIdentity, "claude"}, usageLimitPane(LeaderIdentity))
			if tc.decision {
				if err := f.o.Manifest.Append(ManifestEvent{TS: lastEvent.UTC().Format(time.RFC3339), OrgID: "org-a", SeatID: LeaderIdentity, Event: EventSent, Details: "TYPE: DECISION\n\napproved"}); err != nil {
					t.Fatal(err)
				}
			}
			f.screen(t, LeaderIdentity, tc.screen)

			reply, prev := "", ""
			first := int(alert.Sub(lastEvent) / (30 * time.Second))
			for k := first; k >= 0; k-- {
				now := alert.Add(-time.Duration(k) * 30 * time.Second)
				prev = reply
				switch {
				case tc.turnEnd != "" && !now.Before(at(tc.turnEnd)):
					seq := 48
					if tc.ended != "working" {
						seq = 49
					}
					reply = turnReply(tc.ended, seq, 0)
				case k > 0: // in the last two cycles of a turn the text is the same
					reply = turnReply("working", 48, first-k)
				}
				f.reply(LeaderIdentity, reply)
				f.cycleAt(t, now)
			}

			if prev != reply || !isStallByTime(lastEvent.UTC().Format(time.RFC3339), alert, 15) {
				t.Fatalf("the leader does not meet the check that raised the item: replies %q and %q, last event %s", prev, reply, tc.lastEvent)
			}
			if got := f.leaderStalls(t); len(got) != 0 || len(f.activeStalls()) != 0 {
				t.Errorf("stall ALERTs %+v, active %v; want none", got, f.activeStalls())
			}
			if items := mustReadInbox(t, f.o.Inbox).Items; len(items) != 0 || f.stderr.String() != "" {
				t.Errorf("inbox %+v, stderr %q; want nothing", items, f.stderr.String())
			}
		})
	}
}

// AC2: a leader in a turn gets no stall until that one turn has run for more
// than leader_turn_minutes, and then one ALERT and one item with CAUSE
// long_turn, whether its reply changes in every cycle (claude) or never
// (codex, and claude in a turn a Monitor started). A screen that says nothing
// of the turn, or that cannot be read, leaves it to herdr's status. Another
// state_change_seq is another turn, and so is one after a cycle out of a turn.
// A reply with no number counts by its status alone.
func TestWatch_LeaderStall_ALongTurnIsRaisedOnceItIsOverItsLimit(t *testing.T) {
	for _, tc := range []struct {
		name, driver, screen string
		reply                func(m int) string
		setup                func(t *testing.T, f *usageLimitFixture)
		last                 int
		want                 string
		note                 string
	}{
		{name: "claude, the reply changes", driver: "claude", screen: "claude-working-tool.txt", last: 40, want: "31 long_turn",
			reply: func(m int) string { return turnReply("working", 48, m) }},
		{name: "claude, the reply does not change", driver: "claude", screen: "claude-working-thinking.txt", last: 40, want: "31 long_turn",
			reply: constantReply(turnReply("working", 48, 0))},
		{name: "codex, the reply does not change", driver: "codex", screen: "codex-working-tool.txt", last: 40, want: "31 long_turn",
			reply: constantReply(turnReply("working", 48, 0))},
		{name: "a screen that says nothing", driver: "claude", screen: "claude-prompt-quotes-error-interrupted.txt", last: 40, want: "31 long_turn",
			reply: constantReply(turnReply("working", 48, 0))},
		{name: "a screen that cannot be read", driver: "claude", screen: "claude-working-tool.txt", last: 40, want: "31 long_turn",
			reply: constantReply(turnReply("working", 48, 0)),
			setup: func(_ *testing.T, f *usageLimitFixture) {
				f.uh.readErr[usageLimitPane(LeaderIdentity)] = errors.New("no answer")
			},
			note: "\nscreen not read for the usage-limit check: herdr pane read pane-leader failed: no answer"},
		{name: "a reply with no number", driver: "claude", screen: "claude-working-tool.txt", last: 40, want: "31 long_turn",
			reply: func(m int) string { return watchAgentReply("working", m) }},
		{name: "another number at minute 20", driver: "codex", screen: "codex-working-tool.txt", last: 60, want: "51 long_turn",
			reply: func(m int) string {
				if m < 20 {
					return turnReply("working", 48, 0)
				}
				return turnReply("working", 50, 0)
			}},
		{name: "out of a turn at minute 20, no number", driver: "claude", screen: "claude-working-tool.txt", last: 60, want: "52 long_turn",
			reply: func(m int) string {
				if m == 20 {
					return watchAgentReply("done", m)
				}
				return watchAgentReply("working", m)
			}},
		{name: "a leader started again at minute 20, the same number", driver: "claude", screen: "claude-working-tool.txt", last: 60, want: "51 long_turn",
			reply: func(m int) string { return turnReply("working", 2, m) },
			setup: func(t *testing.T, f *usageLimitFixture) { f.leaderEventAt(t, 20, EventSpawned) }},
		{name: "another seat works and an item is open", driver: "claude", screen: "claude-working-tool.txt", last: 40, want: "31 long_turn",
			reply: constantReply(turnReply("working", 48, 0)),
			setup: func(t *testing.T, f *usageLimitFixture) {
				f.seatReplies("implementer", "working")
				f.raiseLeaderItem(t)
			}},
		{name: "leader_turn_minutes 10", driver: "claude", screen: "claude-working-tool.txt", last: 15, want: "11 long_turn",
			reply: func(m int) string { return turnReply("working", 48, m) },
			setup: func(_ *testing.T, f *usageLimitFixture) { f.run.cfg.Watchdog.LeaderTurnMinutes = 10 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderTurnFixture(t, tc.driver, usageLimitSeat{"implementer", "claude"})
			f.seatReplies("implementer", "idle")
			f.screen(t, LeaderIdentity, tc.screen)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			if got := f.leaderStallsAt(t, tc.last, tc.reply); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("the leader's stall ALERTs %q; want [%s]", got, tc.want)
			}
			limit := f.run.cfg.Watchdog.LeaderTurnMinutes
			text := fmt.Sprintf("one turn of the leader has run for %d minutes; it may still be working, so read its screen first", limit+1)
			if got := f.leaderStalls(t)[0].Body; got != text+tc.note {
				t.Errorf("ALERT text %q; want %q", got, text+tc.note)
			}
			if got := f.leaderStallItem(t, leaderStallLongTurn).Body; !strings.HasSuffix(got, "\n"+text) || strings.Contains(got, "stalled") || strings.Contains(got, "stopped") {
				t.Errorf("item text %q; want its last line %q, and no word that the leader stopped", got, text)
			}
		})
	}
}

// AC6: a leader whose screen shows that it stopped on an API error gets its
// stall on the time condition of every seat: more than 15 minutes after its
// last event, which minute 15 is not, and with the reply of the previous
// cycle, which minute 16 does not have. An idle leader's clock would start at
// minute 16. herdr may still report the leader working, and it may have a busy
// seat, an open item, or the result of a TASK to wait for. Claude Code
// 2.1.358 shows a hint in the input box of such a leader, which only the
// styles of the box tell from a draft.
func TestWatch_LeaderStall_ALeaderStoppedOnAnAPIErrorIsRaisedWhateverItWaitsFor(t *testing.T) {
	waits := map[string]func(*usageLimitFixture, *testing.T){
		"waits for nothing": func(*usageLimitFixture, *testing.T) {},
		"a seat works":      func(f *usageLimitFixture, _ *testing.T) { f.seatReplies("implementer", "working") },
		"an item is open":   (*usageLimitFixture).raiseLeaderItem,
		"a result is to come": func(f *usageLimitFixture, t *testing.T) {
			f.useHistory()
			f.sentAt(t, f.clk.Now(), "implementer", taskText("t1"))
		},
	}
	for screen, hint := range map[string]bool{
		"claude-enotfound.txt":             false,
		"claude-error-400-2.1.358.txt":     false,
		"claude-error-529-2.1.358.txt":     true,
		"claude-error-dropped-2.1.358.txt": true,
		"claude-press-enter.txt":           false,
	} {
		for _, status := range []string{"done", "working"} {
			for name, wait := range waits {
				t.Run(screen+" "+status+" "+name, func(t *testing.T) {
					f := newLeaderTurnFixture(t, "claude", usageLimitSeat{"implementer", "claude"})
					f.seatReplies("implementer", "idle")
					f.styledLeaderScreen(t, screen, hint)
					wait(f, t)
					got := f.leaderStallsAt(t, 20, func(m int) string {
						if m == 15 {
							return turnReply(status, 48, 14)
						}
						return turnReply(status, 48, min(m, 16))
					})
					if want := []string{"17 stopped_on_error"}; !slices.Equal(got, want) {
						t.Fatalf("the leader's stall ALERTs %q; want %q", got, want)
					}
					const text = "the leader's screen shows that an API error or a usage limit ended its turn, and the ledger has had no event of the leader for 17 minutes"
					if got := f.leaderStalls(t)[0].Body; got != text {
						t.Errorf("ALERT text %q; want %q", got, text)
					}
					if got := f.leaderStallItem(t, leaderStallStoppedOnError).Body; !strings.HasSuffix(got, "\n"+text) {
						t.Errorf("item text %q; want its last line %q", got, text)
					}
				})
			}
		}
	}
}

// AC6: the time condition of an API error is that of every seat, in a turn
// over its limit too: while the leader's reply still changes there is no
// stall, and the first cycle with the same reply raises stopped_on_error, not
// long_turn.
func TestWatch_LeaderStall_AnAPIErrorInALongTurnWaitsForTheReplyToSettle(t *testing.T) {
	f := newLeaderTurnFixture(t, "claude")
	f.screen(t, LeaderIdentity, "claude-enotfound.txt")
	got := f.leaderStallsAt(t, 36, func(m int) string { return turnReply("working", 48, min(m, 33)) })
	if want := []string{"34 stopped_on_error"}; !slices.Equal(got, want) {
		t.Errorf("the leader's stall ALERTs %q; want %q", got, want)
	}
}

// An API error above an input box that holds a draft, or text whose styles
// could not be read, does not say that the leader stopped on it: the screen is
// unknown, so a leader herdr reports working is in a turn and any other is
// idle, whose stall a busy seat holds back.
func TestWatch_LeaderStall_AnAPIErrorAboveAnInputBoxWithTextIsNotAStop(t *testing.T) {
	for _, screen := range []struct {
		name, file string
		styles     bool
	}{
		{"a draft", "claude-error-draft-same-words.txt", true},
		{"the styles cannot be read", "claude-error-dropped-2.1.358.txt", false},
	} {
		for _, tc := range []struct {
			status, seat string
			want         []string
		}{
			{"working", "working", []string{"31 long_turn"}},
			{"done", "idle", []string{"16 idle"}},
			{"done", "working", nil},
		} {
			t.Run(screen.name+", leader "+tc.status+", seat "+tc.seat, func(t *testing.T) {
				f := newLeaderTurnFixture(t, "claude", usageLimitSeat{"implementer", "claude"})
				f.seatReplies("implementer", tc.seat)
				f.styledLeaderScreen(t, screen.file, screen.styles)
				if got := f.leaderStallsAt(t, 35, constantReply(turnReply(tc.status, 48, 0))); !slices.Equal(got, tc.want) {
					t.Errorf("the leader's stall ALERTs %q; want %q", got, tc.want)
				}
			})
		}
	}
}

// AC7: a leader in no turn that waits for nothing gets its stall, CAUSE idle,
// once nothing about it has moved for more than stall_minutes: counted from
// the end of a long turn, from its last event when that is later, and from its
// spawn when it never moved. herdr's status does not count when the screen
// says that the turn ended (issue #308) or shows a choice.
func TestWatch_LeaderStall_AnIdleLeaderIsRaisedStallMinutesAfterItLastMoved(t *testing.T) {
	afterTurn := func(m int) string {
		if m < 20 {
			return turnReply("working", 48, m)
		}
		return turnReply("done", 49, 20)
	}
	for _, tc := range []struct {
		name, driver, screen string
		reply                func(m int) string
		setup                func(t *testing.T, f *usageLimitFixture)
		want                 string
		note                 string
	}{
		{name: "a turn ended at minute 20", driver: "claude", screen: "claude-idle-after-reply.txt", reply: afterTurn, want: "36 idle"},
		{name: "a turn ended at minute 20, an event at minute 25", driver: "claude", screen: "claude-idle-after-reply.txt", reply: afterTurn, want: "41 idle",
			setup: func(t *testing.T, f *usageLimitFixture) { f.leaderEventAt(t, 25, EventSent) }},
		{name: "never moved", driver: "codex", screen: "codex-idle-after-reply.txt", reply: constantReply(turnReply("idle", 1, 0)), want: "16 idle"},
		{name: "blocked", driver: "claude", screen: "claude-folder-trust.txt", reply: constantReply(turnReply("blocked", 3, 0)), want: "16 idle"},
		{name: "working, claude's screen waits for input", driver: "claude", screen: "claude-idle-after-reply.txt", reply: constantReply(turnReply("working", 48, 0)), want: "16 idle"},
		{name: "working, codex's screen waits for input", driver: "codex", screen: "codex-idle-after-reply.txt", reply: constantReply(turnReply("working", 48, 0)), want: "16 idle"},
		{name: "working, the screen shows a choice", driver: "codex", screen: "codex-hooks-review.txt", reply: constantReply(turnReply("working", 48, 0)), want: "16 idle"},
		{name: "a reply that is not JSON", driver: "claude", screen: "claude-working-tool.txt", reply: constantReply("working"), want: "16 idle"},
		{name: "a screen that cannot be read", driver: "claude", screen: "claude-working-tool.txt", reply: constantReply(turnReply("done", 49, 0)), want: "16 idle",
			setup: func(_ *testing.T, f *usageLimitFixture) {
				f.uh.readErr[usageLimitPane(LeaderIdentity)] = errors.New("no answer")
			},
			note: "\nscreen not read for the usage-limit check: herdr pane read pane-leader failed: no answer"},
		{name: "no pane is recorded", driver: "claude", screen: "claude-idle-after-reply.txt", reply: constantReply(turnReply("done", 49, 0)), want: "16 idle",
			setup: func(t *testing.T, f *usageLimitFixture) {
				appendUsageLimitSeat(t, f.o, f.clk.Now(), usageLimitSeat{LeaderIdentity, "claude"}, "")
			},
			note: "\nscreen not read for the usage-limit check: no pane is recorded for the seat"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderTurnFixture(t, tc.driver)
			f.screen(t, LeaderIdentity, tc.screen)
			if tc.setup != nil {
				tc.setup(t, f)
			}
			if got := f.leaderStallsAt(t, 45, tc.reply); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("the leader's stall ALERTs %q; want [%s]", got, tc.want)
			}
			const text = "the leader is in no turn; for 16 minutes the watch has seen no change in it and no message from a seat to it, " +
				"and it found nothing the leader waits for (a seat that is working, the result of a TASK, or an inbox item the leader raised; " +
				"a seat stopped on a usage limit does not count)"
			if got := f.leaderStalls(t)[0].Body; got != text+tc.note {
				t.Errorf("ALERT text %q; want %q", got, text+tc.note)
			}
			if got := f.leaderStallItem(t, leaderStallIdle).Body; !strings.HasSuffix(got, "\n"+text) {
				t.Errorf("item text %q; want its last line %q", got, text)
			}
		})
	}
}

// AC7: a leader whose process ended gets its liveness ALERT and item in the
// cycle whose agent get fails, in the middle of a turn too, and no stall.
func TestWatch_LeaderStall_ALeaderWhoseProcessEndedGetsItsLivenessAtOnce(t *testing.T) {
	f := newLeaderTurnFixture(t, "claude")
	f.screen(t, LeaderIdentity, "claude-working-tool.txt")
	t0 := f.clk.Now()
	if got := f.leaderStallsAt(t, 5, constantReply(turnReply("working", 48, 0))); len(got) != 0 {
		t.Fatalf("the leader's stall ALERTs %q; want none", got)
	}
	f.h.AgentGetErrSeq[herdrAgentName("org-a", LeaderIdentity)] = []error{errors.New("agent not found")}
	f.cycleAt(t, t0.Add(6*time.Minute))
	if got := f.alerts(condLiveness); len(got) != 1 {
		t.Errorf("liveness ALERTs %q; want one", got)
	}
	items := mustReadInbox(t, f.o.Inbox).Items
	if len(items) != 1 || alertIDConditionType(items[0].AlertID) != condLiveness || strings.Contains(items[0].Body, "CAUSE") {
		t.Errorf("inbox %+v; want the liveness item, with no CAUSE", items)
	}
}

// The leader's screen is looked at only in a cycle in which one of the two
// time conditions holds, and then once: never in a turn whose text changes
// until it is over its limit, and from minute 16 on when the text does not
// change.
func TestWatch_LeaderStall_TheScreenIsReadOnceInACycleThatNeedsIt(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply func(m int) string
		first int
	}{
		{"the reply changes", func(m int) string { return turnReply("working", 48, m) }, 31},
		{"the reply does not change", constantReply(turnReply("working", 48, 0)), 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newLeaderTurnFixture(t, "claude")
			f.screen(t, LeaderIdentity, "claude-working-tool.txt")
			const last = 35
			f.leaderStallsAt(t, last, tc.reply)
			reads := f.uh.readsSoFar()
			if want := last - tc.first + 1; len(reads) != want {
				t.Errorf("%d reads in %d cycles; want %d, one a cycle from minute %d on", len(reads), last+1, want, tc.first)
			}
			for _, r := range reads {
				if r.paneID != usageLimitPane(LeaderIdentity) || r.lines != resumeReadLines || !r.hasDeadline {
					t.Errorf("read %+v; want %d lines of the leader's pane under a deadline", r, resumeReadLines)
				}
			}
		})
	}
}

// A usage limit on the leader's screen comes before every cause: a claude
// leader that waits out its weekly limit in one turn for more than
// leader_turn_minutes, its text changing all the time, is the org's
// usage_limited and gets no long_turn.
func TestWatch_LeaderStall_AUsageLimitComesBeforeALongTurn(t *testing.T) {
	f := newLeaderTurnFixture(t, "claude")
	f.screen(t, LeaderIdentity, "claude-retrying-weekly-limit.txt")
	if got := f.leaderStallsAt(t, 35, func(m int) string { return turnReply("working", 48, m) }); len(got) != 0 {
		t.Errorf("the leader's stall ALERTs %q; want none", got)
	}
	if items := f.usageLimitedItems(t); len(items) != 1 || !f.usageLimitedActive() {
		t.Errorf("usage_limited items %+v, active %t; want one, active", items, f.usageLimitedActive())
	}
}

// The clocks are in the watch-status file, so a watch started again goes on
// counting the turn. A file an earlier ralph wrote has none: the turn then
// counts from the first cycle that sees it, and an idle leader's clock from
// its last event. Only the leader has clocks.
func TestWatch_LeaderStall_TheClocksAreKeptInTheStatusFile(t *testing.T) {
	restart := func(t *testing.T, f *usageLimitFixture) {
		t.Helper()
		status, err := loadWatchStatus(f.run.statusPath, "org-a")
		if err != nil {
			t.Fatal(err)
		}
		f.status = status
		f.rerun(nil)
	}
	replies := func(m int) string { return turnReply("working", 48, m) }

	f := newLeaderTurnFixture(t, "claude", usageLimitSeat{"implementer", "claude"})
	f.screen(t, LeaderIdentity, "claude-working-tool.txt")
	t0 := f.clk.Now()
	f.leaderStallsAt(t, 20, replies)
	restart(t, f)
	snap := f.status.SeatSnapshots[LeaderIdentity]
	if snap.TurnSince != t0.UTC().Format(time.RFC3339) || snap.MovedAt != t0.Add(20*time.Minute).UTC().Format(time.RFC3339) {
		t.Errorf("the leader's clocks in the file: turn_since %q, moved_at %q; want minutes 0 and 20", snap.TurnSince, snap.MovedAt)
	}
	if other := f.status.SeatSnapshots["implementer"]; other.TurnSince != "" || other.MovedAt != "" {
		t.Errorf("the implementer's snapshot %+v; want no clock", other)
	}
	f.clk.Advance(time.Minute)
	if got := f.leaderStallsAt(t, 15, func(m int) string { return replies(21 + m) }); !slices.Equal(got, []string{"10 long_turn"}) {
		t.Errorf("stall ALERTs %q after the watch started again at minute 21; want one at minute 31 of the turn", got)
	}

	for _, tc := range []struct {
		status string
		screen string
		want   string
	}{
		{"working", "claude-working-tool.txt", "31 long_turn"},
		{"done", "claude-idle-after-reply.txt", "0 idle"},
	} {
		t.Run("an earlier ralph's file, "+tc.status, func(t *testing.T) {
			f := newLeaderTurnFixture(t, "claude")
			f.screen(t, LeaderIdentity, tc.screen)
			f.clk.Advance(20 * time.Minute)
			reply := turnReply(tc.status, 48, 0)
			old := fmt.Sprintf(`{"org_id":"org-a","cycles":3,"seat_snapshots":{"leader":{"agent_get":%q,"agent_get_seen":true}}}`, reply)
			if err := os.MkdirAll(filepath.Dir(f.run.statusPath), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(f.run.statusPath, []byte(old), 0o644); err != nil {
				t.Fatal(err)
			}
			restart(t, f)
			if got := f.leaderStallsAt(t, 35, constantReply(reply)); !slices.Equal(got, []string{tc.want}) {
				t.Errorf("stall ALERTs %q; want [%s]", got, tc.want)
			}
		})
	}
}

// TestUpdateLeaderClocks covers the pairs of a previous reply and this cycle's
// for a leader in a turn since minute 0, now at minute 1.
func TestUpdateLeaderClocks(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	const since, now = "2026-01-01T00:00:00Z", "2026-01-01T00:01:00Z"
	working := turnReply("working", 48, 0)
	for _, tc := range []struct {
		name, prev, out  string
		turn, wantTurn   string
		unseen           bool
		wantMoved        string
		wantSeqOfTheLast string
	}{
		{name: "the same reply", prev: working, out: working, turn: since, wantTurn: since, wantSeqOfTheLast: "48"},
		{name: "another text, the same number", prev: working, out: turnReply("working", 48, 1), turn: since, wantTurn: since, wantMoved: now, wantSeqOfTheLast: "48"},
		{name: "another number", prev: working, out: turnReply("working", 50, 0), turn: since, wantTurn: now, wantMoved: now, wantSeqOfTheLast: "50"},
		{name: "no number now", prev: working, out: watchAgentReply("working", 0), turn: since, wantTurn: since, wantMoved: now},
		{name: "no number before", prev: watchAgentReply("working", 0), out: working, turn: since, wantTurn: since, wantMoved: now, wantSeqOfTheLast: "48"},
		{name: "a null number", prev: working, out: strings.Replace(working, ":48}", ":null}", 1), turn: since, wantTurn: since, wantMoved: now},
		{name: "a number written as text", prev: working, out: strings.Replace(working, ":48}", `:"49"}`, 1), turn: since, wantTurn: now, wantMoved: now, wantSeqOfTheLast: `"49"`},
		{name: "the turn ended", prev: working, out: turnReply("done", 49, 0), turn: since, wantMoved: now, wantSeqOfTheLast: "49"},
		{name: "a turn starts", prev: turnReply("done", 47, 0), out: working, wantTurn: now, wantMoved: now, wantSeqOfTheLast: "48"},
		{name: "a reply that is not JSON", prev: working, out: "working", turn: since, wantMoved: now},
		{name: "the first cycle", out: working, unseen: true, wantTurn: now, wantSeqOfTheLast: "48"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap := &watchSeatSnapshot{AgentGet: tc.prev, AgentGetSeen: !tc.unseen, TurnSince: tc.turn}
			updateLeaderClocks(snap, tc.out, t0.Add(time.Minute))
			if snap.TurnSince != tc.wantTurn || snap.MovedAt != tc.wantMoved || snap.AgentGet != tc.prev {
				t.Errorf("snapshot %+v; want TurnSince %q, MovedAt %q, and the previous reply kept", snap, tc.wantTurn, tc.wantMoved)
			}
			if got := herdrStateChangeSeq(tc.out); got != tc.wantSeqOfTheLast {
				t.Errorf("herdrStateChangeSeq = %q; want %q", got, tc.wantSeqOfTheLast)
			}
		})
	}
}

// leaderEventAt records event for the leader, minute minutes after the
// clock's time.
func (f *usageLimitFixture) leaderEventAt(t *testing.T, minute int, event string) {
	t.Helper()
	ts := f.clk.Now().Add(time.Duration(minute) * time.Minute).UTC().Format(time.RFC3339)
	ev := ManifestEvent{TS: ts, OrgID: "org-a", SeatID: LeaderIdentity, Event: event}
	if event == EventSpawned {
		ev.Role, ev.Driver, ev.Model, ev.PaneID = LeaderIdentity, "claude", "m", usageLimitPane(LeaderIdentity)
	}
	if err := f.o.Manifest.Append(ev); err != nil {
		t.Fatal(err)
	}
}

// seatReplies makes the agent get of seat answer status with another text in
// each of the next cycles, so that it is busy when status is working and never
// stalls.
func (f *usageLimitFixture) seatReplies(seat, status string) {
	replies := make([]string, 100)
	for i := range replies {
		replies[i] = watchAgentReply(status, i)
	}
	f.h.mu.Lock()
	defer f.h.mu.Unlock()
	f.h.AgentGetSeq[herdrAgentName("org-a", seat)] = replies
}

// raiseLeaderItem opens a QUESTION of the leader of org-a in the inbox.
func (f *usageLimitFixture) raiseLeaderItem(t *testing.T) {
	t.Helper()
	if _, err := f.o.Inbox.Escalate(InboxEscalation{OrgID: "org-a", Type: protocol.TypeQuestion, Body: "TYPE: QUESTION\n\nwhich wording?"}); err != nil {
		t.Fatal(err)
	}
}
