package org

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// The tests of Resume with a claude target's own state (resumeClaude; plan
// docs/plans/active/2026-12-31-seat-claude-state.md, AC2 and AC6).

// resumeStateHerdr is fakeResumeHerdr with the pid of the target's row, since
// its replies to `agent get` hold no session ID.
type resumeStateHerdr struct{ *fakeResumeHerdr }

func (resumeStateHerdr) PaneProcessInfo(context.Context, string) (int, error) {
	return sendStatePID, nil
}

// resumeStateOrg is resumeTestOrg whose `claude agents --json` gives the next
// of states (sendStateIdle and so on), and the last one from then on, logged
// as "claude". The state "not wired" leaves ClaudeAgents nil.
func resumeStateOrg(t *testing.T, states ...string) (*Org, *fakeResumeHerdr) {
	t.Helper()
	o, h := resumeTestOrg(t)
	o.Herdr = resumeStateHerdr{h}
	o.SendScreenReadGap = 20 * time.Millisecond
	if states[0] == "not wired" {
		return o, h
	}
	reads := map[string][]string{"claude": states}
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		h.mu.Lock()
		h.log = append(h.log, "claude")
		h.mu.Unlock()
		state, _ := resumeScriptNext(reads, "claude")
		if state == sendStateFails {
			return nil, errors.New("claude: exit status 1: unknown command\n  see --help")
		}
		return driver.ListClaudeAgents(ctx, claudeListRunner{claudeList(claudeRow(sendStatePID, "session-a", state))}, driver.ClaudeConfigDir{})
	}
	return o, h
}

// resumeStateScreens gives the pane of name, pane-1, screens, and then, once
// the resume sentence is typed, the sentence in the input box.
func resumeStateScreens(t *testing.T, h *fakeResumeHerdr, name string, screens ...string) {
	t.Helper()
	typed := readResumeScreen(t, "claude-input-typed-wrapped.txt")
	h.setStatus(name, "done")
	h.setScreens("pane-1", screens...)
	h.onSendText = func(pane string) { h.setScreens(pane, typed) }
}

// mustSkipResume fails the test unless res is one target skipped for reason,
// with nothing typed, nothing recorded, no error, and the pane lock free.
func mustSkipResume(t *testing.T, o *Org, h *fakeResumeHerdr, res ResumeResult, events int, reason string) {
	t.Helper()
	if len(res.Errs) != 0 || len(res.Targets) != 1 {
		t.Fatalf("Resume = %+v; want one target and no error", res)
	}
	if got := res.Targets[0]; got.Outcome != ResumeOutcomeSkipped || got.Reason != reason || got.Recorded {
		t.Fatalf("target = %+v\nwant skipped, reason %q", got, reason)
	}
	if got := resumeSends(h.calls()); len(got) != 0 {
		t.Fatalf("sends = %q; want none", got)
	}
	if got := len(mustReadEvents(t, o)); got != events {
		t.Fatalf("events %d -> %d; want none recorded", events, got)
	}
	mustPaneLockFree(t, o, "pane-1")
}

// TestOrgResumeState_Table covers AC6: every combination of claude's own
// state and the screen, for a seat and a headless director, does what the
// plan's table says, and a dry run says the same.
func TestOrgResumeState_Table(t *testing.T) {
	for _, screen := range []struct {
		name, file string
		outcome    ResumeOutcome
		dry        ResumeOutcome
		sends      []string
	}{
		{"stopped", "claude-enotfound.txt", ResumeOutcomeResumed, ResumeOutcomeWouldResume, []string{"text pane-1", "keys pane-1 Enter"}},
		{"enter_only", "claude-press-enter.txt", ResumeOutcomeEntered, ResumeOutcomeWouldEnter, []string{"keys pane-1 Enter"}},
	} {
		for _, tt := range []struct{ name, state string }{
			{"not wired", "not wired"},
			{"unreadable", sendStateFails},
			{"idle", sendStateIdle},
			{"busy", sendStateBusy},
			{"waiting", sendStateWaiting},
		} {
			for _, target := range []string{ResumeTargetSeat, ResumeTargetDirector} {
				for _, dryRun := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%s/dry run %v", screen.name, tt.name, target, dryRun), func(t *testing.T) {
						o, h := resumeStateOrg(t, tt.state)
						name := DirectorAgentName(directorTestToken)
						if target == ResumeTargetDirector {
							writeResumeDirectors(t, o, resumeTestDirector("d1", directorTestToken, DirectorLaunchHerdr, "pane-1", false)...)
						} else {
							name = seedResumeSeat(t, o, "org-a", LeaderIdentity, LeaderIdentity, "claude", "pane-1")
						}
						resumeStateScreens(t, h, name, readResumeScreen(t, screen.file))
						before := len(mustReadEvents(t, o))

						res := o.Resume(ResumeParams{DryRun: dryRun})
						if tt.state == sendStateWaiting && screen.name == "stopped" {
							mustSkipResume(t, o, h, res, before, "claude agents --json: waiting (dialog open)")
							return
						}
						want, sends := screen.outcome, screen.sends
						if dryRun {
							want, sends = screen.dry, nil
						}
						if len(res.Errs) != 0 || len(res.Targets) != 1 || res.Targets[0].Outcome != want || res.Targets[0].Reason != "" {
							t.Fatalf("Resume = %+v; want one target %s", res, want)
						}
						if got := resumeSends(h.calls()); !slices.Equal(got, sends) {
							t.Fatalf("sends = %q, want %q", got, sends)
						}
						events := 0
						if !dryRun && target == ResumeTargetSeat {
							events = 1
						}
						if got := len(mustReadEvents(t, o)) - before; got != events {
							t.Errorf("new events = %d, want %d", got, events)
						}
						mustPaneLockFree(t, o, "pane-1")
					})
				}
			}
		}
	}
}

// TestOrgResumeState_Calls pins the steps. With no ClaudeAgents they are the
// ones of a Resume with no such state. Claude's own state is read once the
// screen is known to be stopped, and under the lock before the look, which
// stays right before the typing. A busy seat's pane is read again the read
// gap later.
func TestOrgResumeState_Calls(t *testing.T) {
	run := func(t *testing.T, state string) (calls []string, look []string, submit []string) {
		o, h := resumeStateOrg(t, state)
		name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1")
		resumeStateScreens(t, h, name, readResumeScreen(t, "claude-enotfound.txt"))
		start := time.Now()
		if res := o.Resume(ResumeParams{}); len(res.Errs) != 0 || res.Targets[0].Outcome != ResumeOutcomeResumed {
			t.Fatalf("Resume = %+v; want the seat resumed", res)
		}
		if took := time.Since(start); state == sendStateBusy && took < o.SendScreenReadGap {
			t.Errorf("Resume took %v; want the read gap of %v in it", took, o.SendScreenReadGap)
		}
		return h.calls(), []string{"get " + name, "read pane-1 60"},
			[]string{"text pane-1", "read pane-1 60", "keys pane-1 Enter", "wait " + name + " working,blocked"}
	}
	calls, look, submit := run(t, "not wired")
	if want := slices.Concat(look, look, submit); !slices.Equal(calls, want) {
		t.Errorf("not wired: herdr calls = %q\nwant %q", calls, want)
	}
	own := []string{look[0], "claude"}
	calls, _, _ = run(t, sendStateIdle)
	if want := slices.Concat(look, own, own, look, submit); !slices.Equal(calls, want) {
		t.Errorf("idle: herdr calls = %q\nwant %q", calls, want)
	}
	calls, _, _ = run(t, sendStateBusy)
	if want := slices.Concat(look, own, look[1:], own, look, submit); !slices.Equal(calls, want) {
		t.Errorf("busy: herdr calls = %q\nwant %q", calls, want)
	}
}

// TestOrgResumeState_Changes covers AC2 and AC6 for a state or a screen that
// changes between the look and the look under the lock, and for a state that
// can no longer be read: a waiting or busy one is kept.
func TestOrgResumeState_Changes(t *testing.T) {
	stopped := readResumeScreen(t, "claude-enotfound.txt")
	other := strings.Replace(stopped, "bypass permissions on", "bypass permissions on · 1 monitor", 1)
	enter := readResumeScreen(t, "claude-press-enter.txt")
	if ClassifyResumeScreen("claude", other).Kind != ResumeScreenStopped || other == stopped {
		t.Fatal("the other screen must be a stopped one with another text")
	}
	const kept = ", kept from an earlier read since the latest one failed (claude: exit status 1: unknown command see --help)"
	const notBusyBefore = "claude agents --json: busy; it was not read as busy before the pane's lock was taken, so there is no earlier screen to compare"
	const notTheSame = "; the screen was not the one read before the pane's lock was taken"
	for _, tt := range []struct {
		name    string
		states  []string
		screens []string
		outcome ResumeOutcome
		reason  string
	}{
		{"busy, the screen changes in the read gap", []string{sendStateBusy}, []string{stopped, other}, ResumeOutcomeSkipped,
			"claude agents --json: busy; the screen changed between two reads 20ms apart"},
		{"busy, the screen changes under the lock", []string{sendStateBusy}, []string{stopped, stopped, other}, ResumeOutcomeSkipped,
			"claude agents --json: busy" + notTheSame},
		{"busy, then unreadable, the screen changes under the lock", []string{sendStateBusy, sendStateFails}, []string{stopped, stopped, other}, ResumeOutcomeSkipped,
			"claude agents --json: busy" + kept + notTheSame},
		{"busy, then unreadable", []string{sendStateBusy, sendStateFails}, []string{stopped}, ResumeOutcomeResumed, ""},
		{"busy, then waiting", []string{sendStateBusy, sendStateWaiting}, []string{stopped}, ResumeOutcomeSkipped, "claude agents --json: waiting (dialog open)"},
		{"busy, then idle on another stopped screen", []string{sendStateBusy, sendStateIdle}, []string{stopped, stopped, other}, ResumeOutcomeResumed, ""},
		{"idle, the screen changes under the lock and is still stopped", []string{sendStateIdle}, []string{stopped, other}, ResumeOutcomeResumed, ""},
		{"idle, then waiting", []string{sendStateIdle, sendStateWaiting}, []string{stopped}, ResumeOutcomeSkipped, "claude agents --json: waiting (dialog open)"},
		{"unreadable, then waiting", []string{sendStateFails, sendStateWaiting}, []string{stopped}, ResumeOutcomeSkipped, "claude agents --json: waiting (dialog open)"},
		{"idle, then busy", []string{sendStateIdle, sendStateBusy}, []string{stopped}, ResumeOutcomeSkipped, notBusyBefore},
		{"unreadable, then busy", []string{sendStateFails, sendStateBusy}, []string{stopped}, ResumeOutcomeSkipped, notBusyBefore},
		{"waiting for Enter, then unreadable", []string{sendStateWaiting, sendStateFails}, []string{enter}, ResumeOutcomeEntered, ""},
		{"waiting for Enter, then stopped", []string{sendStateWaiting, sendStateFails}, []string{enter, stopped}, ResumeOutcomeSkipped, "the screen changed (now stopped)"},
		{"waiting for Enter, then busy", []string{sendStateWaiting, sendStateBusy}, []string{enter}, ResumeOutcomeSkipped, notBusyBefore},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := resumeStateOrg(t, tt.states...)
			name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1")
			resumeStateScreens(t, h, name, tt.screens...)
			before := len(mustReadEvents(t, o))
			res := o.Resume(ResumeParams{})
			if tt.outcome == ResumeOutcomeSkipped {
				mustSkipResume(t, o, h, res, before, tt.reason)
				return
			}
			if len(res.Errs) != 0 || len(res.Targets) != 1 || res.Targets[0].Outcome != tt.outcome || !res.Targets[0].Recorded {
				t.Fatalf("Resume = %+v; want one target %s and recorded", res, tt.outcome)
			}
			mustPaneLockFree(t, o, "pane-1")
		})
	}

	// The second read before the lock fails; a dry run makes it too.
	for _, dryRun := range []bool{false, true} {
		o, h := resumeStateOrg(t, sendStateBusy)
		name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1")
		resumeStateScreens(t, h, name, stopped)
		o.Herdr = failSecondRead{resumeStateHerdr{h}}
		before := len(mustReadEvents(t, o))
		mustSkipResume(t, o, h, o.Resume(ResumeParams{DryRun: dryRun}), before,
			"claude agents --json: busy; herdr pane read pane-1 failed: stub: gone")
	}
}

// failSecondRead is a resumeStateHerdr whose second PaneRead fails.
type failSecondRead struct{ resumeStateHerdr }

func (h failSecondRead) PaneRead(ctx context.Context, paneID string, lines int) (string, error) {
	screen, err := h.resumeStateHerdr.PaneRead(ctx, paneID, lines)
	if h.readCount() == 2 {
		return "", errors.New("stub: gone")
	}
	return screen, err
}

// TestOrgResumeState_NotAsked: claude is not asked about a codex seat, nor
// about a claude seat whose screen is no stop.
func TestOrgResumeState_NotAsked(t *testing.T) {
	for _, tt := range []struct {
		name, driver, file string
		outcome            ResumeOutcome
	}{
		{"codex", "codex", "codex-usage-limit.txt", ResumeOutcomeWouldResume},
		{"retrying", "claude", "claude-retrying.txt", ResumeOutcomeWaiting},
		{"an unknown screen", "claude", "claude-idle-after-reply.txt", ResumeOutcomeSkipped},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := resumeStateOrg(t, sendStateWaiting)
			name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", tt.driver, "pane-1")
			resumeStateScreens(t, h, name, readResumeScreen(t, tt.file))
			res := o.Resume(ResumeParams{DryRun: true})
			if len(res.Targets) != 1 || res.Targets[0].Outcome != tt.outcome {
				t.Fatalf("Resume = %+v; want one target %s", res, tt.outcome)
			}
			if got, want := h.calls(), []string{"get " + name, "read pane-1 60"}; !slices.Equal(got, want) {
				t.Errorf("herdr calls = %q, want %q", got, want)
			}
		})
	}
}

// TestReadClaudeStateNow_OneDeadline: herdr and claude that do not answer
// take claudeAgentsCallTimeout together, so a stopped seat is resumed at most
// two of those later than with no such state.
func TestReadClaudeStateNow_OneDeadline(t *testing.T) {
	t.Parallel()
	o, h, name := sendFallbackOrg(t, "claude")
	h.blockGet = true
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	start := time.Now()
	state := o.readClaudeStateNow(claudeSeat{driver: "claude", agentName: name, paneID: "pane-1"})
	if took := time.Since(start); took > claudeAgentsCallTimeout+sendFallbackSlack {
		t.Errorf("the read took %v; want at most %v", took, claudeAgentsCallTimeout)
	}
	if state.readable() || !state.timedOut {
		t.Errorf("state = %+v; want an unreadable one that timed out", state)
	}
}
