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

// The tests of Resume on the menu Claude Code opens after a usage limit that
// resets more than 24 hours later (claude_limit_menu.go; plan
// docs/plans/active/2027-01-01-resume-new-screen.md, AC6): one Esc, a look at
// herdr, the screen, and Claude Code's own state, and then the typing.

// sendStatePermission is a row of a seat that waits for a permission.
const sendStatePermission = `"status":"waiting","waitingFor":"permission prompt"`

// limitMenuPhase is what herdr reports, what the pane shows, and what
// `claude agents --json` says, each a queue whose last entry repeats. An empty
// one leaves what was there.
type limitMenuPhase struct{ herdr, screens, states []string }

// limitMenuHerdr is fakeResumeHerdr that moves on to after once Esc is
// pressed, or fails that Esc with escErr. With hang, a PaneRead after the Esc
// does not answer once the first answered ones did.
type limitMenuHerdr struct {
	resumeStateHerdr
	onEsc    func()
	escErr   error
	hang     bool
	answered int
}

func (h *limitMenuHerdr) PaneRead(ctx context.Context, paneID string, lines int) (string, error) {
	if h.hang && slices.Contains(h.calls(), limitMenuSends[0]) {
		if h.answered == 0 {
			<-ctx.Done()
			return "", ctx.Err()
		}
		h.answered--
	}
	return h.resumeStateHerdr.PaneRead(ctx, paneID, lines)
}

func (h *limitMenuHerdr) PaneSendKeys(ctx context.Context, paneID string, keys ...string) error {
	err := h.resumeStateHerdr.PaneSendKeys(ctx, paneID, keys...)
	if slices.Equal(keys, []string{"Escape"}) {
		if h.escErr != nil {
			return h.escErr
		}
		h.onEsc()
	}
	return err
}

// limitMenuOrg is an Org with one claude target of kind in pane-1, which goes
// from before to after at the Esc and shows the resume sentence in its input
// box once it is typed. No states in before means ClaudeAgents is not wired.
func limitMenuOrg(t *testing.T, kind string, before, after limitMenuPhase) (*Org, *limitMenuHerdr) {
	t.Helper()
	o, fh := resumeTestOrg(t)
	h := &limitMenuHerdr{resumeStateHerdr: resumeStateHerdr{fh}}
	o.Herdr = h
	o.SendScreenReadGap = 20 * time.Millisecond

	name := DirectorAgentName(directorTestToken)
	if kind == ResumeTargetDirector {
		writeResumeDirectors(t, o, resumeTestDirector("d1", directorTestToken, DirectorLaunchHerdr, "pane-1", false)...)
	} else {
		name = seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1")
	}
	states := map[string][]string{}
	set := func(p limitMenuPhase) {
		if len(p.herdr) > 0 {
			h.setStatus(name, p.herdr...)
		}
		if len(p.screens) > 0 {
			h.setScreens("pane-1", p.screens...)
		}
		if len(p.states) > 0 {
			h.mu.Lock()
			states["claude"] = p.states
			h.mu.Unlock()
		}
	}
	set(before)
	h.onEsc = func() { set(after) }
	typed := readResumeScreen(t, "claude-input-typed-wrapped.txt")
	h.onSendText = func(pane string) { h.setScreens(pane, typed) }
	if len(before.states) > 0 {
		o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
			h.mu.Lock()
			h.log = append(h.log, "claude")
			state, _ := resumeScriptNext(states, "claude")
			h.mu.Unlock()
			if state == sendStateFails {
				return nil, errors.New("claude: exit status 1")
			}
			return driver.ListClaudeAgents(ctx, claudeListRunner{claudeList(claudeRow(sendStatePID, "session-a", state))}, driver.ClaudeConfigDir{})
		}
	}
	return o, h
}

// limitMenuScreens are the fixture with the menu and the one of the same pane
// once it closed.
func limitMenuScreens(t *testing.T, file string) (menu, closed string) {
	t.Helper()
	return readResumeScreen(t, file), readResumeScreen(t, strings.TrimSuffix(file, ".txt")+"-closed.txt")
}

const limitMenuFixture = "claude-limit-menu-3-choices-2.1.358.txt"

// limitMenuSends are the calls that reach the pane when Resume closes the menu
// and types.
var limitMenuSends = []string{"keys pane-1 Escape", "text pane-1", "keys pane-1 Enter"}

// TestOrgResumeLimitMenu_ClosesItAndTypes: with every menu seen, for a seat
// and a headless director, Resume presses Esc once, types the sentence, and
// presses Enter once. A dry run before it says so and does nothing.
func TestOrgResumeLimitMenu_ClosesItAndTypes(t *testing.T) {
	for file, line := range limitMenuFixtures {
		for _, kind := range []string{ResumeTargetSeat, ResumeTargetDirector} {
			t.Run(kind+"/"+file, func(t *testing.T) {
				menu, closed := limitMenuScreens(t, file)
				o, h := limitMenuOrg(t, kind,
					limitMenuPhase{[]string{"blocked"}, []string{menu}, []string{sendStateWaiting}},
					limitMenuPhase{[]string{"blocked", "blocked", "idle"}, []string{menu, closed}, []string{sendStateWaiting, sendStateWaiting, sendStateIdle}})
				before := len(mustReadEvents(t, o))

				dry := o.Resume(ResumeParams{DryRun: true})
				if len(dry.Errs) != 0 || len(dry.Targets) != 1 || dry.Targets[0].Outcome != ResumeOutcomeWouldResume || dry.Targets[0].Line != line {
					t.Fatalf("dry run = %+v; want one target that would resume, line %q", dry, line)
				}
				if sends := resumeSends(h.calls()); len(sends) != 0 {
					t.Fatalf("dry run: sends = %q; want none", sends)
				}

				res := o.Resume(ResumeParams{})
				if len(res.Errs) != 0 || len(res.Targets) != 1 {
					t.Fatalf("Resume = %+v; want one target and no error", res)
				}
				if got := res.Targets[0]; got.Outcome != ResumeOutcomeResumed || got.Line != line || !got.SubmitConfirmed || got.Reason != "" || got.Recorded != (kind == ResumeTargetSeat) {
					t.Errorf("target = %+v; want it resumed on %q", got, line)
				}
				if sends := resumeSends(h.calls()); !slices.Equal(sends, limitMenuSends) {
					t.Errorf("sends = %q, want %q", sends, limitMenuSends)
				}
				if got := h.typed(); len(got) != 1 || got[0].text != ResumeText {
					t.Errorf("typed = %+v, want ResumeText once", got)
				}
				events := mustReadEvents(t, o)[before:]
				if kind == ResumeTargetDirector {
					if len(events) != 0 {
						t.Errorf("events = %+v; want none for a director", events)
					}
				} else if want := "kind=stopped limit_menu_closed=true line=" + line; len(events) != 1 || events[0].Event != EventResumed || events[0].Details != want {
					t.Errorf("events = %+v; want one resumed event, details %q", events, want)
				}
				mustPaneLockFree(t, o, "pane-1")
			})
		}
	}
}

// TestOrgResumeLimitMenu_States: the combinations of Claude Code's own state
// before and after the Esc with which Resume types. What it said before the
// Esc does not count after it.
func TestOrgResumeLimitMenu_States(t *testing.T) {
	menu, closed := limitMenuScreens(t, limitMenuFixture)
	other := strings.Replace(closed, "bypass permissions on", "bypass permissions on · 1 monitor", 1)
	for _, tt := range []struct {
		name          string
		before, after []string
		herdr         string
		screens       []string
		minWait       time.Duration
	}{
		{name: "waiting, then idle", before: []string{sendStateWaiting}, after: []string{sendStateIdle}},
		{name: "waiting, kept over a failed read, then idle", before: []string{sendStateWaiting, sendStateFails}, after: []string{sendStateIdle}},
		{name: "waiting, then unreadable for a while, then idle", before: []string{sendStateWaiting}, after: []string{sendStateFails, sendStateFails, sendStateIdle}},
		{name: "waiting, then busy on one screen", before: []string{sendStateWaiting}, after: []string{sendStateBusy}, minWait: 20 * time.Millisecond},
		{name: "waiting, then busy on a screen that settles", before: []string{sendStateWaiting}, after: []string{sendStateBusy},
			screens: []string{closed, other, closed}, minWait: 20 * time.Millisecond},
		{name: "busy, then idle", before: []string{sendStateBusy}, after: []string{sendStateIdle}},
		{name: "busy, then busy", before: []string{sendStateBusy}, after: []string{sendStateBusy}, minWait: 40 * time.Millisecond},
		{name: "idle on a seat herdr calls done", before: []string{sendStateIdle}, after: []string{sendStateIdle}, herdr: "done"},
		{name: "idle on a seat herdr calls idle", before: []string{sendStateIdle}, after: []string{sendStateIdle}, herdr: "idle"},
		{name: "never readable", before: []string{sendStateFails}, after: []string{sendStateFails}},
		{name: "not wired"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.herdr == "" {
				tt.herdr = "blocked"
			}
			if tt.screens == nil {
				tt.screens = []string{closed}
			}
			o, h := limitMenuOrg(t, ResumeTargetSeat, limitMenuPhase{[]string{tt.herdr}, []string{menu}, tt.before},
				limitMenuPhase{[]string{"idle"}, tt.screens, tt.after})
			start := time.Now()
			res := o.Resume(ResumeParams{})
			took := time.Since(start)
			if len(res.Errs) != 0 || len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeResumed || !res.Targets[0].Recorded {
				t.Fatalf("Resume = %+v; want one target resumed and recorded", res)
			}
			calls := h.calls()
			if sends := resumeSends(calls); !slices.Equal(sends, limitMenuSends) {
				t.Fatalf("sends = %q, want %q", sends, limitMenuSends)
			}
			between := calls[slices.Index(calls, limitMenuSends[0]):slices.Index(calls, limitMenuSends[1])]
			if asked := slices.Contains(between, "claude"); asked != (len(tt.before) > 0 && tt.before[0] != sendStateFails) {
				t.Errorf("claude asked between Esc and the typing: %t; calls %q", asked, between)
			}
			if !strings.HasPrefix(between[len(between)-1], "read pane-1") {
				t.Errorf("the last call before the typing = %q; want a read of the pane", between[len(between)-1])
			}
			if took < tt.minWait {
				t.Errorf("Resume took %v; want at least %v", took, tt.minWait)
			}
		})
	}
}

// TestOrgResumeLimitMenu_NotSafeAfterTheEsc: when one of herdr, the screen,
// and Claude Code's own state does not say the seat is stopped within the
// wait, nothing is typed, no second key is pressed, and the error says so.
func TestOrgResumeLimitMenu_NotSafeAfterTheEsc(t *testing.T) {
	menu, closed := limitMenuScreens(t, limitMenuFixture)
	anotherLimit := strings.Replace(closed, "5:17pm", "6:00pm", 1)
	if ClassifyResumeScreen("claude", anotherLimit).Line == ClassifyResumeScreen("claude", closed).Line {
		t.Fatal("the other limit must have another line")
	}
	var changing []string
	for i := range 2000 {
		changing = append(changing, strings.Replace(closed, "bypass permissions on", fmt.Sprintf("bypass permissions on · %d", i), 1))
	}
	waiting, idle := []string{sendStateWaiting}, []string{sendStateIdle}
	for _, tt := range []struct {
		name   string
		before []string
		after  limitMenuPhase
		gap    time.Duration
		why    string
	}{
		{"the state stays waiting", waiting, limitMenuPhase{[]string{"idle"}, []string{closed}, waiting}, 0,
			"claude agents --json: waiting (dialog open)"},
		{"the state stays waiting, after a failed read under the lock", []string{sendStateWaiting, sendStateFails}, limitMenuPhase{[]string{"idle"}, []string{closed}, waiting}, 0,
			"claude agents --json: waiting (dialog open); nothing was typed"},
		{"the seat waits for something else", waiting, limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStatePermission}}, 0,
			"claude agents --json: waiting (permission prompt)"},
		{"the state can no longer be read", waiting, limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStateFails}}, 0,
			"claude agents --json: unreadable (claude: exit status 1)"},
		{"the state was last readable before the lock", []string{sendStateWaiting, sendStateFails}, limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStateFails}}, 0,
			"claude agents --json: unreadable (claude: exit status 1)"},
		{"busy on a changing screen", waiting, limitMenuPhase{[]string{"idle"}, changing, []string{sendStateBusy}}, 0,
			"claude agents --json: busy; the screen was not the same on two reads 20ms apart"},
		{"busy with no time for a second read", waiting, limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStateBusy}}, 5 * time.Second,
			"claude agents --json: busy; the screen was not the same on two reads 5s apart"},
		{"the menu stays", waiting, limitMenuPhase{[]string{"blocked"}, []string{menu}, idle}, 0, "the menu is still open"},
		{"herdr stays blocked", waiting, limitMenuPhase{[]string{"blocked"}, []string{closed}, idle}, 0, resumeReasonHerdrBlocked},
		{"herdr reports working", waiting, limitMenuPhase{[]string{"working"}, []string{closed}, idle}, 0, resumeReasonHerdrWorking},
		{"what the last look found counts", waiting, limitMenuPhase{[]string{"blocked", "blocked", "idle"}, []string{closed}, waiting}, 0,
			"claude agents --json: waiting (dialog open)"},
		{"another limit", waiting, limitMenuPhase{[]string{"idle"}, []string{anotherLimit}, idle}, 0, "the screen is stopped on another line ("},
		{"another dialog", waiting, limitMenuPhase{[]string{"idle"}, []string{readResumeScreen(t, "claude-dialog-below-old-input.txt")}, idle}, 0,
			"unknown screen: " + resumeReasonChoiceDialog},
		{"a draft in the input box", waiting, limitMenuPhase{[]string{"idle"}, []string{readResumeScreen(t, "claude-input-has-text.txt")}, idle}, 0,
			"unknown screen: " + resumeReasonInputHasText},
		{"the screen asks for Enter", waiting, limitMenuPhase{[]string{"idle"}, []string{readResumeScreen(t, "claude-press-enter.txt")}, idle}, 0,
			"the screen is enter_only on another line ("},
		{"never readable, the menu stays", []string{sendStateFails}, limitMenuPhase{[]string{"blocked"}, []string{menu}, nil}, 0, "the menu is still open"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := limitMenuOrg(t, ResumeTargetSeat, limitMenuPhase{[]string{"blocked"}, []string{menu}, tt.before}, tt.after)
			if tt.gap > 0 {
				o.SendScreenReadGap = tt.gap
			}
			before := len(mustReadEvents(t, o))
			res := o.Resume(ResumeParams{MenuWait: 100 * time.Millisecond, HintStateDir: "/s t"})
			assertLimitMenuFailed(t, o, h, res, before, []string{
				"pressed Esc once to close the usage limit menu, but 100ms later it was not safe to type: " + tt.why,
				"; nothing was typed and Enter was not pressed; read the pane with ralph org read --org-id org-a --seat seat-1 --state-dir '/s t'",
			})
		})
	}
}

// assertLimitMenuFailed fails the test unless res is one failed target whose
// error holds wants, one Esc is all that reached the pane, nothing was
// recorded, and the pane's lock is free.
func assertLimitMenuFailed(t *testing.T, o *Org, h *limitMenuHerdr, res ResumeResult, events int, wants []string) {
	t.Helper()
	if len(res.Errs) != 1 || len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeFailed || res.Targets[0].Recorded {
		t.Fatalf("Resume = %+v; want one failed target and its error", res)
	}
	for _, want := range wants {
		if !strings.Contains(res.Targets[0].Reason, want) || !strings.Contains(res.Errs[0].Error(), want) {
			t.Errorf("reason = %q\nerror = %q\nwant %q in both", res.Targets[0].Reason, res.Errs[0], want)
		}
	}
	if sends := resumeSends(h.calls()); !slices.Equal(sends, limitMenuSends[:1]) {
		t.Errorf("sends = %q, want one Esc", sends)
	}
	if got := len(mustReadEvents(t, o)); got != events {
		t.Errorf("events %d -> %d; want none recorded", events, got)
	}
	mustPaneLockFree(t, o, "pane-1")
}

// TestOrgResumeLimitMenu_TheEscOrTheTypingFails: a failed call is not tried
// again. The error says what is known to have reached the pane and how to read
// it, for a director too.
func TestOrgResumeLimitMenu_TheEscOrTheTypingFails(t *testing.T) {
	menu, closed := limitMenuScreens(t, limitMenuFixture)
	before := limitMenuPhase{[]string{"blocked"}, []string{menu}, []string{sendStateWaiting}}
	after := limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStateIdle}}

	o, h := limitMenuOrg(t, ResumeTargetSeat, before, after)
	h.escErr = errors.New("stub: no answer")
	events := len(mustReadEvents(t, o))
	assertLimitMenuFailed(t, o, h, o.Resume(ResumeParams{}), events, []string{
		"herdr pane send-keys pane-1 Escape failed: stub: no answer; the Esc that closes the usage limit menu may or may not have reached the pane; nothing was typed and Enter was not pressed; read the pane with ralph org read --org-id org-a --seat seat-1",
	})
	if calls := h.calls(); calls[len(calls)-1] != limitMenuSends[0] {
		t.Errorf("calls after the failed Esc: %q", calls)
	}

	o, h = limitMenuOrg(t, ResumeTargetDirector, before, after)
	h.sendTextErr["pane-1"] = errors.New("stub: no answer")
	res := o.Resume(ResumeParams{HintStateDir: "/s"})
	if len(res.Errs) != 1 || len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeFailed {
		t.Fatalf("Resume = %+v; want one failed target", res)
	}
	if want := "pressed Esc once, which closed the usage limit menu, and then herdr pane send-text pane-1 failed: stub: no answer; the text may or may not have reached the pane; Enter not pressed; " +
		"read the pane with herdr pane read pane-1 --source recent --lines 60 --format text"; res.Targets[0].Reason != want {
		t.Errorf("reason = %q\nwant %q", res.Targets[0].Reason, want)
	}
	if sends := resumeSends(h.calls()); !slices.Equal(sends, limitMenuSends[:2]) {
		t.Errorf("sends = %q, want %q", sends, limitMenuSends[:2])
	}
}

// TestOrgResumeLimitMenu_TheWaitBoundsTheReads: a `claude agents --json` or a
// pane read that does not answer after the Esc ends with the wait.
func TestOrgResumeLimitMenu_TheWaitBoundsTheReads(t *testing.T) {
	menu, closed := limitMenuScreens(t, limitMenuFixture)
	for _, tt := range []struct {
		name string
		hang func(o *Org, h *limitMenuHerdr)
		why  string
	}{
		{"claude", func(o *Org, h *limitMenuHerdr) {
			answers := o.ClaudeAgents
			o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
				if slices.Contains(h.calls(), limitMenuSends[0]) {
					<-ctx.Done()
					return nil, ctx.Err()
				}
				return answers(ctx)
			}
		}, "claude agents --json: unreadable (context deadline exceeded)"},
		{"the pane", func(_ *Org, h *limitMenuHerdr) { h.hang = true }, "herdr pane read pane-1 failed: context deadline exceeded"},
		{"the pane, after a look that found the menu", func(_ *Org, h *limitMenuHerdr) {
			h.hang, h.answered = true, 1
			after := h.onEsc
			h.onEsc = func() { after(); h.setScreens("pane-1", menu) }
		}, "the menu is still open; nothing was typed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := limitMenuOrg(t, ResumeTargetSeat, limitMenuPhase{[]string{"blocked"}, []string{menu}, []string{sendStateWaiting}},
				limitMenuPhase{[]string{"idle"}, []string{closed}, []string{sendStateIdle}})
			tt.hang(o, h)
			events := len(mustReadEvents(t, o))
			start := time.Now()
			res := o.Resume(ResumeParams{MenuWait: 50 * time.Millisecond})
			if took := time.Since(start); took >= claudeAgentsCallTimeout {
				t.Errorf("Resume took %v; want less than the %v of one call", took, claudeAgentsCallTimeout)
			}
			assertLimitMenuFailed(t, o, h, res, events, []string{"50ms later it was not safe to type: " + tt.why})
		})
	}
}

// TestOrgResumeLimitMenu_SkippedBeforeTheEsc: what the look before the lock or
// the one under it finds keeps Resume from pressing anything.
func TestOrgResumeLimitMenu_SkippedBeforeTheEsc(t *testing.T) {
	menu, closed := limitMenuScreens(t, limitMenuFixture)
	anotherMenu := readResumeScreen(t, "claude-limit-menu-2-choices-2.1.358.txt")
	moved := strings.Replace(menu, "  ❯ 1. Stop and wait for limit to reset\n    2. Wait", "    1. Stop and wait for limit to reset\n  ❯ 2. Wait", 1)
	if _, ok := claudeLimitMenu(moved); !ok || moved == menu {
		t.Fatal("the menu with its cursor moved must be a menu with another text")
	}
	dialog := readResumeScreen(t, "claude-dialog-below-old-input.txt")
	blocked := []string{"blocked"}
	for _, tt := range []struct {
		name   string
		before limitMenuPhase
		reason string
	}{
		{"waits for a permission", limitMenuPhase{blocked, []string{menu}, []string{sendStatePermission}}, "claude agents --json: waiting (permission prompt)"},
		{"waits for something untold", limitMenuPhase{blocked, []string{menu}, []string{`"status":"waiting"`}}, "claude agents --json: waiting"},
		{"waits for a permission under the lock", limitMenuPhase{blocked, []string{menu}, []string{sendStateWaiting, sendStatePermission}}, "claude agents --json: waiting (permission prompt)"},
		{"busy, the screen changes in the read gap", limitMenuPhase{blocked, []string{menu, moved}, []string{sendStateBusy}},
			"claude agents --json: busy; the screen changed between two reads 20ms apart"},
		{"busy, the screen changes under the lock", limitMenuPhase{blocked, []string{menu, menu, moved}, []string{sendStateBusy}},
			"claude agents --json: busy; the screen was not the one read before the pane's lock was taken"},
		{"busy only under the lock", limitMenuPhase{blocked, []string{menu}, []string{sendStateWaiting, sendStateBusy}},
			"claude agents --json: busy; it was not read as busy before the pane's lock was taken, so there is no earlier screen to compare"},
		{"closed under the lock", limitMenuPhase{[]string{"blocked", "blocked", "blocked", "idle"}, []string{menu, closed}, []string{sendStateIdle}}, "the screen changed (now stopped)"},
		{"opened under the lock", limitMenuPhase{[]string{"idle"}, []string{closed, menu}, []string{sendStateIdle}}, "the screen changed (now limit_menu)"},
		{"another limit under the lock", limitMenuPhase{blocked, []string{menu, anotherMenu}, []string{sendStateWaiting}}, "the screen changed (now another usage limit)"},
		{"another dialog under the lock", limitMenuPhase{blocked, []string{menu, dialog}, []string{sendStateWaiting}}, "the screen changed (herdr reports blocked)"},
		{"working under the lock", limitMenuPhase{[]string{"blocked", "blocked", "blocked", "working"}, []string{menu}, []string{sendStateIdle}}, "the screen changed (herdr reports working)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := limitMenuOrg(t, ResumeTargetSeat, tt.before, limitMenuPhase{})
			before := len(mustReadEvents(t, o))
			mustSkipResume(t, o, h.fakeResumeHerdr, o.Resume(ResumeParams{}), before, tt.reason)
		})
	}
}

// TestOrgResumeLimitMenu_NoOtherDialog: Resume presses nothing in a pane that
// shows any other choice, whatever herdr and Claude Code say of it, and
// nothing in a codex pane, even one that shows the text of the menu.
func TestOrgResumeLimitMenu_NoOtherDialog(t *testing.T) {
	menu, _ := limitMenuScreens(t, limitMenuFixture)
	hook := "❯ go on\n  ⎿  You've hit your weekly limit · resets Jan 6 at 5pm (Asia/Tokyo)\n\n" + limitMenuRule +
		"\n  Hooks need review\n\n  ❯ 1. Review hooks\n    2. Trust all and continue\n\n  enter to confirm · esc to cancel\n"
	for _, tt := range []struct{ name, driver, screen string }{
		{"folder trust", "claude", readResumeScreen(t, "claude-folder-trust.txt")},
		{"folder trust with no numbers", "claude", readResumeScreen(t, "claude-folder-trust-unnumbered.txt")},
		{"permission", "claude", readResumeScreen(t, "claude-dialog-below-old-input.txt")},
		{"hooks", "claude", hook},
		{"codex folder trust", "codex", readResumeScreen(t, "codex-folder-trust.txt")},
		{"codex hooks", "codex", readResumeScreen(t, "codex-hooks-review.txt")},
		{"codex update", "codex", readResumeScreen(t, "codex-update-available.txt")},
		{"codex with the menu's text", "codex", menu},
	} {
		for _, status := range []string{"blocked", "idle"} {
			t.Run(tt.name+"/"+status, func(t *testing.T) {
				o, h := resumeStateOrg(t, sendStateWaiting)
				name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", tt.driver, "pane-1")
				h.setStatus(name, status)
				h.setScreens("pane-1", tt.screen)
				before := len(mustReadEvents(t, o))
				res := o.Resume(ResumeParams{})
				reason := resumeReasonHerdrBlocked
				if status == "idle" {
					reason = "unknown screen: " + ClassifyResumeScreen(tt.driver, tt.screen).Reason
				}
				mustSkipResume(t, o, h, res, before, reason)
			})
		}
	}
}
