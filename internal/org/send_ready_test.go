package org

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/config"
	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// The tests of Send with a claude seat's own state (send_ready.go; plan
// docs/plans/active/2026-12-31-seat-claude-state.md, AC2 to AC5).

// sendStateHerdr is sendFallbackHerdr whose screens are written with their
// styles: PaneRead gives one as text and PaneReadANSI with them, each read
// taking the next of setScreens' screens. PaneProcessInfo answers with the
// pid of the seat's row, since the replies to `agent get` hold no session
// ID. An AgentWait for working fails when neverWorks is set.
type sendStateHerdr struct {
	*sendFallbackHerdr
	neverWorks bool
	ansiErr    error
}

const sendStatePID = 101

func (h *sendStateHerdr) note(call string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log = append(h.log, call)
}

func (h *sendStateHerdr) AgentWait(ctx context.Context, target string, until []string, timeoutMS int) (string, error) {
	out, err := h.sendFallbackHerdr.AgentWait(ctx, target, until, timeoutMS)
	if h.neverWorks && slices.Contains(until, "working") {
		return "", errors.New("stub: the agent did not start to work")
	}
	return out, err
}

func (h *sendStateHerdr) PaneRead(ctx context.Context, paneID string, lines int) (string, error) {
	screen, err := h.sendFallbackHerdr.PaneRead(ctx, paneID, lines)
	return typeableText(screen), err
}

func (h *sendStateHerdr) PaneReadANSI(_ context.Context, paneID string, lines int) (string, error) {
	h.note(fmt.Sprintf("read-ansi %s %d", paneID, lines))
	if h.ansiErr != nil {
		return "", h.ansiErr
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	screen, _ := resumeScriptNext(h.screens, paneID)
	return typeableANSI(screen), nil
}

func (h *sendStateHerdr) PaneProcessInfo(context.Context, string) (int, error) {
	return sendStatePID, nil
}

// The states a sendStateOrg reports, as the rest of the seat's row of
// `claude agents --json`; sendStateFails is a call that fails.
const (
	sendStateIdle    = `"status":"idle"`
	sendStateBusy    = `"status":"busy"`
	sendStateWaiting = `"status":"waiting","waitingFor":"dialog open"`
	sendStateFails   = ""
)

// sendStateOrg is sendFallbackOrg with a claude seat and a sendStateHerdr.
// Each `claude agents --json` gives the next of states, and the last one
// from then on; it is logged as "claude". herdr reports the seat done at
// once when done is set, and working for good otherwise. Once text is typed
// the input box holds sendFallbackMsg, and once Enter is pressed the pane
// shows a running turn.
func sendStateOrg(t *testing.T, done bool, states ...string) (*Org, *sendStateHerdr, string) {
	t.Helper()
	o, fh, name := sendFallbackOrg(t, "claude")
	h := &sendStateHerdr{sendFallbackHerdr: fh}
	if done {
		h.doneAfter = time.Nanosecond
	}
	typed := sendTypedScreen(t, "claude", readResumeScreen(t, "claude-idle-after-reply.txt"), sendFallbackMsg)
	submitted := readResumeScreen(t, "claude-submitted-just-now.txt")
	h.onSendText = func(pane string) { h.setScreens(pane, typed) }
	h.onSendKeys = func(pane string) { h.setScreens(pane, submitted) }
	o.Herdr = h
	reads := map[string][]string{"claude": states}
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		h.note("claude")
		state, _ := resumeScriptNext(reads, "claude")
		if state == sendStateFails {
			return nil, errors.New("claude: exit status 1: unknown command\n  see --help")
		}
		return driver.ListClaudeAgents(ctx, claudeListRunner{claudeList(claudeRow(sendStatePID, "session-a", state))}, driver.ClaudeConfigDir{})
	}
	return o, h, name
}

// sendStateSend sends sendFallbackMsg to the seat of a sendStateOrg.
func sendStateSend(o *Org, timeoutMS int) SendResult {
	return o.Send(SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: timeoutMS})
}

// sendStateDoneTimeoutMS is the --timeout-ms of the sends to a seat herdr
// reports done: too short for a reserve, and long enough for several rounds.
const sendStateDoneTimeoutMS = 250

// mustNotSend fails the test unless res typed nothing, recorded nothing, and
// freed the pane lock, with an error that holds every one of parts and the
// commands to run next. events is how many events there were before it.
func mustNotSend(t *testing.T, o *Org, h *sendStateHerdr, name string, res SendResult, events int, parts ...string) {
	t.Helper()
	if res.Err == nil || res.Progress != SendProgressNothingSent || res.PaneID != "" || res.SubmitConfirmed {
		t.Fatalf("Send = %+v; want an error and nothing sent", res)
	}
	if got := resumeSends(h.calls()); len(got) != 0 {
		t.Fatalf("sends = %q; want none", got)
	}
	if got := len(mustReadEvents(t, o)); got != events {
		t.Fatalf("events %d -> %d; want none recorded", events, got)
	}
	mustPaneLockFree(t, o, "pane-1")
	for _, part := range append(parts, "nothing was typed", sendFallbackNextSteps(name)) {
		if !strings.Contains(res.Err.Error(), part) {
			t.Errorf("error does not say %q:\n%v", part, res.Err)
		}
	}
}

// sendStateScreen is one of AC4's screens. waiting: ClassifySendScreen calls
// it idle. typeable: sendTypeableScreen lets a busy seat with it through.
type sendStateScreen struct {
	name              string
	screen            string
	waiting, typeable bool
}

func sendStateScreens(t *testing.T) []sendStateScreen {
	return []sendStateScreen{
		{"waiting for input", typeableIdle(t, typeableTurnEnd, ""), true, true},
		{"after a short turn", typeableIdle(t, "", ""), false, true},
		{"after a recap", typeableIdle(t, typeableTurnEnd+"\n\n※ recap: the parser is done", ""), false, true},
		{"a suggestion", typeableIdle(t, typeableTurnEnd, typeableDim+"run the tests"+typeableReset), false, true},
		{"a draft", typeableIdle(t, typeableTurnEnd, "run the tests"), false, false},
		{"a choice", readResumeScreen(t, "claude-folder-trust-unnumbered.txt"), false, false},
		{"a running turn", readResumeScreen(t, "claude-working-tool.txt"), false, false},
		{"a request for Enter", readResumeScreen(t, "claude-press-enter.txt"), false, false},
		{"no input box", "make: *** [all] Error 1", false, false},
		{"a prompt last", readResumeScreen(t, "claude-prompt-quotes-limit-last.txt"), false, false},
	}
}

// TestOrgSendState_Table covers AC4 and AC5: every combination of claude's
// own state, herdr's, and the screen does what the plan's table says, and
// none types where a Send with no such state does not.
func TestOrgSendState_Table(t *testing.T) {
	for _, done := range []bool{true, false} {
		herdr, timeoutMS := "working", sendFallbackTimeoutMS
		if done {
			herdr, timeoutMS = "done", sendStateDoneTimeoutMS
		}
		for _, screen := range sendStateScreens(t) {
			for _, tt := range []struct {
				name, state string
				types       bool
				details     string
				says        string // of the error of a Send that types nothing
			}{
				{"not wired", "-", done || screen.waiting, "", ""},
				{"unreadable", sendStateFails, done || screen.waiting, "", ""},
				{"idle", sendStateIdle, done || screen.waiting, "claude_state=idle ", "claude agents --json: idle"},
				{"busy", sendStateBusy, done && screen.typeable, "claude_state=busy ", "claude agents --json: busy; herdr state: "},
				{"waiting", sendStateWaiting, false, "", "claude agents --json: waiting (dialog open); herdr state: "},
			} {
				t.Run(herdr+"/"+screen.name+"/"+tt.name, func(t *testing.T) {
					t.Parallel()
					o, h, name := sendStateOrg(t, done, tt.state)
					if tt.name == "not wired" {
						o.ClaudeAgents = nil
					}
					h.setScreens("pane-1", screen.screen)
					before := len(mustReadEvents(t, o))
					res := sendStateSend(o, timeoutMS)

					if !tt.types {
						mustNotSend(t, o, h, name, res, before, tt.says)
						if tt.name == "unreadable" {
							// The error is the one of a Send with no such state.
							o, h, _ := sendStateOrg(t, done)
							o.ClaudeAgents = nil
							h.setScreens("pane-1", screen.screen)
							if want := sendStateSend(o, timeoutMS).Err; want == nil || res.Err.Error() != want.Error() {
								t.Errorf("error =\n%v\nwant that of a Send not wired\n%v", res.Err, want)
							}
						}
						return
					}
					if !done && !screen.waiting || res.Err != nil || !res.SubmitConfirmed {
						t.Fatalf("Send = %+v; want the message sent and the submit confirmed", res)
					}
					if got := resumeSends(h.calls()); !slices.Equal(got, []string{"text pane-1", "keys pane-1 Enter"}) {
						t.Fatalf("sends = %q; want the text and Enter once", got)
					}
					want := tt.details + sendFallbackMsg
					if !done {
						want = "via=screen herdr_state=working " + want
					}
					if got := lastSentDetails(t, o, before); got != want {
						t.Fatalf("sent Details = %q, want %q", got, want)
					}
					mustPaneLockFree(t, o, "pane-1")
				})
			}
		}
	}
}

// TestOrgSendState_BusyCalls pins the steps of a send to a busy seat herdr
// reports done: claude's state right after herdr's wait and again under the
// lock, the screen twice before it and once under it, and the pane read
// before and after Enter, each read of a suggestion with its styles.
func TestOrgSendState_BusyCalls(t *testing.T) {
	for _, tt := range []struct {
		name, input string
		read        []string
	}{
		{"an empty input box", "", []string{"read pane-1 60"}},
		{"a suggestion", typeableDim + "run the tests" + typeableReset, []string{"read pane-1 60", "read-ansi pane-1 60"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, name := sendStateOrg(t, true, sendStateBusy)
			h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, tt.input))
			if res := sendStateSend(o, sendFallbackTimeoutMS); res.Err != nil || !res.SubmitConfirmed {
				t.Fatalf("Send = %+v; want the message sent and the submit confirmed", res)
			}
			state := []string{"wait " + name + " idle,done", "get " + name, "claude"}
			want := slices.Concat(state, tt.read, tt.read, state, tt.read,
				[]string{"text pane-1", "read pane-1 60", "keys pane-1 Enter", "wait " + name + " working,blocked", "read pane-1 60"})
			if got := h.calls(); !slices.Equal(got, want) {
				t.Fatalf("herdr calls = %q\nwant %q", got, want)
			}
			reads := h.readTimes()
			if apart := reads[1].Sub(reads[0]); apart < o.SendScreenReadGap {
				t.Fatalf("the two reads before the lock were %v apart; want at least %v", apart, o.SendScreenReadGap)
			}
		})
	}
}

// TestOrgSendState_CallsBeforeTyping pins the calls of a send to a seat herdr
// reports done, up to the typing (AC2). herdr's wait comes once before the
// pane lock and once under it, and a third time, right before the typing,
// only when the read of claude's state under the lock failed and left Send
// with no state to go by: not when that read told the state, when a busy
// state is kept over it, or when claude is not asked at all.
func TestOrgSendState_CallsBeforeTyping(t *testing.T) {
	wait, get := "wait org-a_seat-1 idle,done", "get org-a_seat-1"
	read := []string{wait, get, "claude"}
	screen := []string{"read pane-1 60"}
	for _, tt := range []struct {
		name   string
		states []string // nil: an Org with no ClaudeAgents
		want   []string
	}{
		{"not wired", nil, []string{wait, wait}},
		{"idle", []string{sendStateIdle}, slices.Concat(read, read)},
		{"unreadable, then idle", []string{sendStateFails, sendStateIdle}, slices.Concat(read, read)},
		{"busy, then idle", []string{sendStateBusy, sendStateIdle}, slices.Concat(read, screen, screen, read)},
		{"busy, then unreadable", []string{sendStateBusy, sendStateFails}, slices.Concat(read, screen, screen, read, screen)},
		{"unreadable", []string{sendStateFails}, slices.Concat(read, read, []string{wait})},
		{"idle, then unreadable", []string{sendStateIdle, sendStateFails}, slices.Concat(read, read, []string{wait})},
		{"idle, then an unknown status", []string{sendStateIdle, `"status":"paused"`}, slices.Concat(read, read, []string{wait})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, _ := sendStateOrg(t, true, tt.states...)
			if tt.states == nil {
				o.ClaudeAgents = nil
			}
			h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, ""))
			if res := sendStateSend(o, sendFallbackTimeoutMS); res.Err != nil || !res.SubmitConfirmed {
				t.Fatalf("Send = %+v; want the message sent and the submit confirmed", res)
			}
			got := h.calls()
			if got = got[:slices.Index(got, "text pane-1")]; !slices.Equal(got, tt.want) {
				t.Errorf("calls before the typing = %q\nwant %q", got, tt.want)
			}
		})
	}
}

// TestOrgSendState_UnreadableAfterARefusal covers AC2: herdr reports the
// seat done for all of --timeout-ms, and claude's state, once waiting, can no
// longer be read. The seat stays waiting, and the error says so and why. A
// busy one stays busy, and its screen decides.
func TestOrgSendState_UnreadableAfterARefusal(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	const why = "kept from an earlier read since the latest one failed (claude: exit status 1: unknown command see --help)"

	o, h, name := sendStateOrg(t, true, sendStateWaiting, sendStateFails)
	h.setScreens("pane-1", idle)
	before := len(mustReadEvents(t, o))
	mustNotSend(t, o, h, name, sendStateSend(o, sendStateDoneTimeoutMS), before,
		`seat "seat-1" was not ready for a message within the --timeout-ms deadline of 250 ms`,
		"claude agents --json: waiting (dialog open), "+why+"; herdr state: idle or done; the screen was not read; ")
	if n := strings.Count(strings.Join(h.calls(), " "), "claude"); n < 3 {
		t.Errorf("claude was asked %d times; want it on every round", n)
	}

	o, h, name = sendStateOrg(t, true, sendStateBusy, sendStateFails)
	h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, "a draft"))
	before = len(mustReadEvents(t, o))
	mustNotSend(t, o, h, name, sendStateSend(o, sendStateDoneTimeoutMS), before,
		"claude agents --json: busy, "+why, `the screen was unknown (input box has text: "a draft"), and not all of the text is dim`)

	o, h, _ = sendStateOrg(t, true, sendStateBusy, sendStateFails)
	h.setScreens("pane-1", idle)
	before = len(mustReadEvents(t, o))
	if res := sendStateSend(o, sendFallbackTimeoutMS); res.Err != nil {
		t.Fatalf("Send = %+v; want a busy seat with a typeable screen to get the message", res)
	}
	if got, want := lastSentDetails(t, o, before), "claude_state=busy "+sendFallbackMsg; got != want {
		t.Errorf("sent Details = %q, want %q", got, want)
	}
	if got := h.calls(); !slices.Contains(got[slices.Index(got, "text pane-1"):], "read pane-1 60") {
		t.Errorf("herdr calls = %q; want the busy seat's checks around Enter", got)
	}
}

// TestOrgSendState_RefusedThenReady: a seat refused for its state, before the
// lock or under it, gets the message once a later round finds it ready, and
// the lock is free while Send waits for that round.
func TestOrgSendState_RefusedThenReady(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	other := typeableIdle(t, "", "")
	draft := typeableIdle(t, typeableTurnEnd, "a draft")
	for _, tt := range []struct {
		name    string
		states  []string
		screens []string
		details string
		rounds  int // herdr's idle/done waits
	}{
		{"waiting, then idle", []string{sendStateWaiting, sendStateWaiting, sendStateIdle}, []string{idle}, "claude_state=idle ", 4},
		{"waiting under the lock, then idle", []string{sendStateIdle, sendStateWaiting, sendStateIdle}, []string{idle}, "claude_state=idle ", 4},
		{"busy under the lock, then typeable", []string{sendStateIdle, sendStateBusy}, []string{idle}, "claude_state=busy ", 4},
		{"busy with a draft, then without", []string{sendStateBusy}, []string{draft, draft, idle}, "claude_state=busy ", 3},
		{"busy and the screen changes between the reads", []string{sendStateBusy}, []string{idle, other}, "claude_state=busy ", 3},
		{"busy and the screen changes under the lock", []string{sendStateBusy}, []string{idle, idle, other}, "claude_state=busy ", 4},
		{"busy and a draft comes under the lock", []string{sendStateBusy}, []string{idle, idle, draft, draft, idle}, "claude_state=busy ", 4},
		{"busy, then idle under the lock", []string{sendStateBusy, sendStateIdle}, []string{idle}, "claude_state=idle ", 2},
		{"unreadable, then waiting under the lock", []string{sendStateFails, sendStateWaiting, sendStateIdle}, []string{idle}, "claude_state=idle ", 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, name := sendStateOrg(t, true, tt.states...)
			h.setScreens("pane-1", tt.screens...)
			before := len(mustReadEvents(t, o))
			res := sendStateSend(o, sendFallbackTimeoutMS)
			if res.Err != nil || !res.SubmitConfirmed {
				t.Fatalf("Send = %+v; want the message sent and the submit confirmed", res)
			}
			if got, want := lastSentDetails(t, o, before), tt.details+sendFallbackMsg; got != want {
				t.Errorf("sent Details = %q, want %q", got, want)
			}
			rounds := 0
			for _, c := range h.calls() {
				if c == "wait "+name+" idle,done" {
					rounds++
				}
			}
			if rounds != tt.rounds {
				t.Errorf("herdr waits = %d, want %d: %q", rounds, tt.rounds, h.calls())
			}
			mustPaneLockFree(t, o, "pane-1")
		})
	}
}

// TestOrgSendState_ChangedUnderTheLock covers AC5 for a seat that is no
// longer ready each time Send holds the lock: nothing is typed, and the error
// gives claude's state and says that it was found there.
func TestOrgSendState_ChangedUnderTheLock(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	draft := typeableIdle(t, typeableTurnEnd, "a draft")
	for _, tt := range []struct {
		name    string
		done    bool
		states  []string
		screens []string
		want    string
	}{
		{"done, turns waiting", true, []string{sendStateIdle, sendStateWaiting}, []string{idle},
			"claude agents --json: waiting (dialog open); herdr state: idle or done; "},
		{"working and the screen waiting, turns waiting", false, []string{sendStateIdle, sendStateWaiting}, []string{idle},
			"claude agents --json: waiting (dialog open); herdr state: neither idle nor done; under the lock of its pane the screen was not read; "},
		{"working and the screen waiting, turns busy", false, []string{sendStateIdle, sendStateBusy}, []string{idle},
			"claude agents --json: busy; herdr state: neither idle nor done; under the lock of its pane the screen was not read; "},
		{"working and the screen waiting, a dialog opens", false, []string{sendStateIdle, sendStateWaiting}, []string{idle, idle, readResumeScreen(t, "claude-folder-trust-unnumbered.txt")},
			"claude agents --json: waiting (dialog open)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, name := sendStateOrg(t, tt.done, tt.states...)
			h.setScreens("pane-1", tt.screens...)
			before := len(mustReadEvents(t, o))
			timeoutMS := sendFallbackTimeoutMS
			if tt.done {
				timeoutMS = sendStateDoneTimeoutMS
			}
			mustNotSend(t, o, h, name, sendStateSend(o, timeoutMS), before, tt.want)
		})
	}

	// A round too late for another one ends with the refusal under the lock.
	t.Run("busy, the screen changes in the last round", func(t *testing.T) {
		for _, tt := range []struct {
			under, want string
		}{
			{draft, `under the lock of its pane the screen was unknown (input box has text: "a draft"), and not all of the text is dim`},
			{typeableIdle(t, "", ""), "under the lock of its pane the screen was not the one read before it"},
		} {
			o, h, name := sendStateOrg(t, true, sendStateBusy)
			o.SendScreenReadGap = 200 * time.Millisecond
			h.setScreens("pane-1", idle, idle, tt.under)
			before := len(mustReadEvents(t, o))
			mustNotSend(t, o, h, name, sendStateSend(o, 390), before, "claude agents --json: busy; herdr state: idle or done; "+tt.want)
		}
	})

	t.Run("idle, turns busy in the last round", func(t *testing.T) {
		o, h, name := sendStateOrg(t, true, sendStateIdle, sendStateBusy)
		o.SendScreenReadGap = time.Second
		h.setScreens("pane-1", idle)
		before := len(mustReadEvents(t, o))
		mustNotSend(t, o, h, name, sendStateSend(o, 900), before,
			"claude agents --json: busy; herdr state: idle or done; under the lock of its pane it turned busy, and there was no earlier read of the screen to compare; ")
		if h.readCount() != 0 {
			t.Errorf("the pane was read %d times; want none", h.readCount())
		}
	})

	// The errors that something else causes under the lock say claude's
	// state too, and stay what they were without one.
	t.Run("the screen path's own check", func(t *testing.T) {
		for state, note := range map[string]string{sendStateIdle: "; claude agents --json: idle", sendStateFails: ""} {
			o, h, _ := sendStateOrg(t, false, state)
			h.setScreens("pane-1", idle, idle, draft)
			res := sendStateSend(o, sendFallbackTimeoutMS)
			want := `org: send: the screen of seat "seat-1" changed under the lock of its pane (pane-1) and is now unknown (input box has text: "a draft"); nothing was typed` + note
			if res.Err == nil || res.Err.Error() != want || res.Progress != SendProgressNothingSent || len(resumeSends(h.calls())) != 0 {
				t.Errorf("Send = %+v\nwant the error %s", res, want)
			}
		}
	})
}

// TestOrgSendState_HerdrWorking: a seat herdr reports working when the
// reserve begins and whose own state refuses it gets no screen check, and
// herdr's wait for the rest of --timeout-ms.
func TestOrgSendState_HerdrWorking(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	for _, state := range []string{sendStateBusy, sendStateWaiting} {
		o, h, name := sendStateOrg(t, false, state)
		h.setScreens("pane-1", idle)
		before := len(mustReadEvents(t, o))
		mustNotSend(t, o, h, name, sendStateSend(o, sendFallbackTimeoutMS), before,
			`org: send: wait for seat "seat-1" idle/done: `, sendWaitDeadlineHint(sendFallbackTimeoutMS),
			"; herdr state: neither idle nor done; the screen was not read; ")
		wait := "wait " + name + " idle,done"
		if got, want := h.calls(), []string{wait, "get " + name, "claude", wait}; !slices.Equal(got, want) {
			t.Errorf("%s: herdr calls = %q\nwant %q", state, got, want)
		}
	}

	// It turns done within the rest: its state is read again.
	o, h, _ := sendStateOrg(t, false, sendStateBusy)
	h.doneAfter = 700 * time.Millisecond
	h.setScreens("pane-1", idle)
	before := len(mustReadEvents(t, o))
	if res := sendStateSend(o, sendFallbackTimeoutMS); res.Err != nil {
		t.Fatalf("Send = %+v; want the message sent once herdr reports the seat done", res)
	}
	if got, want := lastSentDetails(t, o, before), "claude_state=busy "+sendFallbackMsg; got != want {
		t.Errorf("sent Details = %q, want %q", got, want)
	}
}

// TestOrgSendState_NoReserve covers AC5 for the two sends that keep no
// reserve, so nothing reads claude's state while herdr reports the seat
// working for all of --timeout-ms. It is read once after that, for the error
// alone: busy and waiting are named in it, and any other state leaves the
// error as it is with no such state, for which nothing is called.
func TestOrgSendState_NoReserve(t *testing.T) {
	const timeoutMS = 100
	for _, send := range []struct {
		name string
		gap  time.Duration // the read gap; one too long for a reserve
		p    SendParams
	}{
		{"no screen fallback", 20 * time.Millisecond, SendParams{NoScreenFallback: true}},
		{"a short --timeout-ms", time.Second, SendParams{}},
	} {
		run := func(t *testing.T, state string) (o *Org, h *sendStateHerdr, name string, res SendResult, before int) {
			o, h, name = sendStateOrg(t, false, state)
			if state == "not wired" {
				o.ClaudeAgents = nil
			}
			o.SendScreenReadGap = send.gap
			h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, ""))
			before = len(mustReadEvents(t, o))
			p := send.p
			p.OrgID, p.To, p.Text, p.TimeoutMS = "org-a", "seat-1", sendFallbackMsg, timeoutMS
			return o, h, name, o.Send(p), before
		}
		t.Run(send.name, func(t *testing.T) {
			_, h, name, res, _ := run(t, "not wired")
			unwired := res.Err
			wait := []string{"wait " + name + " idle,done"}
			if got := h.calls(); unwired == nil || !slices.Equal(got, wait) {
				t.Fatalf("not wired: error %v, herdr calls = %q; want an error after %q alone", unwired, got, wait)
			}

			for state, text := range map[string]string{sendStateBusy: "busy", sendStateWaiting: "waiting (dialog open)"} {
				o, h, name, res, before := run(t, state)
				mustNotSend(t, o, h, name, res, before, unwired.Error()+
					"; claude agents --json: "+text+"; herdr state: neither idle nor done; the screen was not read; ")
				if got, want := h.calls(), append(slices.Clone(wait), "get "+name, "claude"); !slices.Equal(got, want) {
					t.Errorf("%s: herdr calls = %q\nwant %q", text, got, want)
				}
			}
			for _, state := range []string{sendStateIdle, sendStateFails} {
				o, h, _, res, before := run(t, state)
				if res.Err == nil || res.Err.Error() != unwired.Error() || res.Progress != SendProgressNothingSent {
					t.Errorf("state %q: Send = %+v\nwant the error %v", state, res, unwired)
				}
				if len(resumeSends(h.calls())) != 0 || len(mustReadEvents(t, o)) != before {
					t.Errorf("state %q: herdr calls = %q; want nothing typed or recorded", state, h.calls())
				}
			}
		})
	}

	// Every call of that read shares one deadline.
	t.Run("nothing answers", func(t *testing.T) {
		t.Parallel()
		o, h, _ := sendStateOrg(t, false, sendStateBusy)
		h.blockGet = true
		o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		start := time.Now()
		res := o.Send(SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: timeoutMS, NoScreenFallback: true})
		if took, limit := time.Since(start), timeoutMS*time.Millisecond+claudeAgentsCallTimeout+sendFallbackSlack; took > limit {
			t.Errorf("Send took %v; want at most %v", took, limit)
		}
		if res.Err == nil || strings.Contains(res.Err.Error(), "claude agents") {
			t.Errorf("Send = %+v; want the error of herdr's wait alone", res)
		}
	})

	// herdr's wait failing before the deadline is no reason to read it.
	t.Run("herdr fails", func(t *testing.T) {
		o, h, _ := sendStateOrg(t, false, sendStateBusy)
		o.Herdr = failingWaitHerdr{h}
		res := o.Send(SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: 5000, NoScreenFallback: true})
		if want := `org: send: wait for seat "seat-1" idle/done: stub: no such agent`; res.Err == nil || res.Err.Error() != want {
			t.Errorf("Send = %+v\nwant the error %s", res, want)
		}
		if got := h.calls(); len(got) != 0 {
			t.Errorf("calls = %q; want none", got)
		}
	})
}

// failingWaitHerdr is a sendStateHerdr whose AgentWait fails at once.
type failingWaitHerdr struct{ *sendStateHerdr }

func (failingWaitHerdr) AgentWait(context.Context, string, []string, int) (string, error) {
	return "", errors.New("stub: no such agent")
}

// TestOrgSendState_ClaudeNeverAnswers: a `claude agents --json` that does not
// answer takes no message from a seat that gets one without it, and is asked
// once in the send. herdr's wait then runs out of all but the reserve, or
// ends late.
func TestOrgSendState_ClaudeNeverAnswers(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	for _, tt := range []struct {
		name      string
		timeoutMS int
		done      time.Duration
		gap       time.Duration
		reserve   time.Duration
		delay     time.Duration
		details   string
	}{
		// The first is --timeout-ms 30000 at the defaults, a tenth of them.
		// The second has 20 ms more than the least reserve that gets a
		// check, as --timeout-ms 21000 has at the defaults.
		{"working, the screen waiting", 3000, 0, 300 * time.Millisecond, time.Second, 75 * time.Millisecond, "via=screen herdr_state=working "},
		{"working, the screen waiting, a short reserve", 2760, 0, 300 * time.Millisecond, time.Second, 300 * time.Millisecond, "via=screen herdr_state=working "},
		{"done", 400, time.Nanosecond, 20 * time.Millisecond, 300 * time.Millisecond, 75 * time.Millisecond, ""},
		{"done just before the deadline", 1500, time.Second, 20 * time.Millisecond, time.Hour, 100 * time.Millisecond, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o, h, _ := sendStateOrg(t, false, sendStateIdle)
			h.doneAfter = tt.done
			o.SendScreenReadGap, o.SendScreenReserve, o.SendEnterDelay = tt.gap, tt.reserve, tt.delay
			asked := 0
			o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
				asked++
				<-ctx.Done()
				return nil, ctx.Err()
			}
			h.setScreens("pane-1", idle)
			before := len(mustReadEvents(t, o))
			p := SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: tt.timeoutMS}
			p.NoScreenFallback = tt.reserve == time.Hour
			if res := o.Send(p); res.Err != nil {
				t.Fatalf("Send = %+v; want the message sent", res)
			}
			if got, want := lastSentDetails(t, o, before), tt.details+sendFallbackMsg; !strings.HasSuffix(got, sendFallbackMsg) || !strings.HasPrefix(got, tt.details) || strings.Contains(got, "claude_state") {
				t.Errorf("sent Details = %q, want %q", got, want)
			}
			if asked != 1 {
				t.Errorf("claude was asked %d times; want once", asked)
			}
		})
	}
}

// TestOrgSendState_SubmitChecks: a message to a busy seat gets Enter only
// once the input box holds it, and counts as submitted only when herdr says
// the seat works and the box no longer holds it. An idle seat has neither
// check, as before.
func TestOrgSendState_SubmitChecks(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	typed := sendTypedScreen(t, "claude", readResumeScreen(t, "claude-idle-after-reply.txt"), sendFallbackMsg)
	submitted := readResumeScreen(t, "claude-submitted-just-now.txt")
	setup := func(t *testing.T, state string) (*Org, *sendStateHerdr, int) {
		o, h, _ := sendStateOrg(t, true, state)
		h.setScreens("pane-1", idle)
		return o, h, len(mustReadEvents(t, o))
	}

	t.Run("not in the input box", func(t *testing.T) {
		o, h, before := setup(t, sendStateBusy)
		h.onSendText = nil
		res := sendStateSend(o, sendFallbackTimeoutMS)
		if !errors.Is(res.Err, errSendTextNotInInput) || !strings.Contains(res.Err.Error(), "so Enter was not pressed (text typed but not submitted)") || res.Progress != SendProgressTextTyped || res.PaneID != "pane-1" {
			t.Fatalf("Send = %+v; want Enter not pressed", res)
		}
		if got := resumeSends(h.calls()); !slices.Equal(got, []string{"text pane-1"}) || len(mustReadEvents(t, o)) != before {
			t.Fatalf("sends = %q; want the text alone, and nothing recorded", got)
		}
		mustPaneLockFree(t, o, "pane-1")
	})

	for _, tt := range []struct {
		name, state string
		after       []string // the pane once Enter is pressed
		neverWorks  bool
		confirmed   bool
	}{
		{"busy, the box empties", sendStateBusy, []string{submitted}, false, true},
		{"busy, the box empties on a later read", sendStateBusy, []string{typed, submitted}, false, true},
		{"busy, the message stays in the box", sendStateBusy, []string{typed}, false, false},
		{"busy, a paste placeholder stays in the box", sendStateBusy, []string{typeableIdle(t, typeableTurnEnd, "[Pasted text #1 +2 lines]")}, false, false},
		{"busy, a dialog covers the box", sendStateBusy, []string{readResumeScreen(t, "claude-folder-trust-unnumbered.txt")}, false, false},
		{"busy, herdr never sees it work", sendStateBusy, []string{submitted}, true, false},
		{"idle, the message stays in the box", sendStateIdle, []string{typed}, false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, before := setup(t, tt.state)
			h.neverWorks = tt.neverWorks
			h.onSendKeys = func(pane string) { h.setScreens(pane, tt.after...) }
			res := sendStateSend(o, sendFallbackTimeoutMS)
			if res.Err != nil || res.SubmitConfirmed != tt.confirmed {
				t.Fatalf("Send = %+v; want it sent, confirmed %v", res, tt.confirmed)
			}
			want := "claude_state=busy "
			if tt.state == sendStateIdle {
				want = "claude_state=idle "
			}
			if !tt.confirmed {
				want += "submit_unconfirmed=true "
			}
			details := lastSentDetails(t, o, before)
			if details != want+sendFallbackMsg {
				t.Errorf("sent Details = %q, want %q", details, want+sendFallbackMsg)
			}
			// The two readers of Details skip the new word.
			if got := sentDetailsText(details); got != sendFallbackMsg {
				t.Errorf("sentDetailsText = %q, want the message", got)
			}
			if got := sentSubmitUnconfirmed(details); got == tt.confirmed {
				t.Errorf("sentSubmitUnconfirmed(%q) = %v, want %v", details, got, !tt.confirmed)
			}
		})
	}
}

// TestOrgSendState_BusyScreenEdges: the screens of a busy seat that change
// between the reads of one look, and a herdr client that cannot read styles.
func TestOrgSendState_BusyScreenEdges(t *testing.T) {
	suggestion := typeableIdle(t, typeableTurnEnd, typeableDim+"run the tests"+typeableReset)
	taken := typeableIdle(t, typeableTurnEnd, "run the tests") // the suggestion taken over: the same text, not dim
	for _, tt := range []struct {
		name    string
		screens []string
		herdr   func(h *sendStateHerdr) HerdrClient
		want    string
	}{
		{"a suggestion taken over before its styles are read", []string{suggestion, taken}, nil, sendNoSuggestionDraft},
		{"a suggestion taken over before the second read", []string{suggestion, suggestion, taken}, nil, sendNoSuggestionDraft},
		{"a suggestion taken over under the lock", []string{suggestion, suggestion, suggestion, suggestion, taken}, nil, "under the lock of its pane the screen was unknown"},
		{"a suggestion that goes before its styles are read", []string{suggestion, typeableIdle(t, typeableTurnEnd, "")}, nil, sendNoSuggestionChanged},
		{"styles that cannot be read", []string{suggestion}, func(h *sendStateHerdr) HerdrClient {
			h.ansiErr = errors.New("stub: no ansi")
			return h
		}, "and its styles could not be read (herdr pane read pane-1 --format ansi failed: stub: no ansi)"},
		{"a client that reads no styles", []string{suggestion}, func(h *sendStateHerdr) HerdrClient {
			return struct {
				HerdrClient
				watchHerdrProbe
				claudePaneProber
			}{h, h, h}
		}, "and the herdr client cannot read its styles"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h, name := sendStateOrg(t, true, sendStateBusy)
			if tt.herdr != nil {
				o.Herdr = tt.herdr(h)
			}
			o.SendScreenReadGap = 200 * time.Millisecond // one round
			h.setScreens("pane-1", tt.screens...)
			before := len(mustReadEvents(t, o))
			mustNotSend(t, o, h, name, sendStateSend(o, 390), before, "claude agents --json: busy", tt.want)
		})
	}
}

// TestOrgSendState_NoTimeForTheReads: with less left than the gap between
// the two reads and the pause before Enter, a busy seat's screen is not read
// and the send ends at once. NoScreenFallback does not turn the reads off.
func TestOrgSendState_NoTimeForTheReads(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	o, h, name := sendStateOrg(t, true, sendStateBusy)
	o.SendScreenReadGap = time.Second
	h.setScreens("pane-1", idle)
	before := len(mustReadEvents(t, o))
	start := time.Now()
	mustNotSend(t, o, h, name, sendStateSend(o, 900), before, "too little of --timeout-ms was left to read the screen twice")
	if took := time.Since(start); took > 600*time.Millisecond {
		t.Errorf("Send took %v; want it to end without waiting", took)
	}
	if h.readCount() != 0 {
		t.Errorf("the pane was read %d times; want none", h.readCount())
	}

	for _, screen := range []string{idle, typeableIdle(t, typeableTurnEnd, "a draft")} {
		o, h, name := sendStateOrg(t, true, sendStateBusy)
		h.setScreens("pane-1", screen)
		before := len(mustReadEvents(t, o))
		res := o.Send(SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: sendStateDoneTimeoutMS, NoScreenFallback: true})
		if screen != idle {
			mustNotSend(t, o, h, name, res, before, "claude agents --json: busy")
		} else if res.Err != nil {
			t.Errorf("Send = %+v; want the message sent", res)
		}
	}
}

// TestOrgSendState_OtherDriver: no state is read for a codex seat.
func TestOrgSendState_OtherDriver(t *testing.T) {
	o, fh, name := sendFallbackOrg(t, "codex")
	fh.doneAfter = time.Nanosecond
	o.ClaudeAgents = func(context.Context) ([]driver.ClaudeAgent, error) {
		t.Error("claude was asked about a codex seat")
		return nil, nil
	}
	before := len(mustReadEvents(t, o))
	if res := sendStateSend(o, sendFallbackTimeoutMS); res.Err != nil {
		t.Fatalf("Send = %+v; want the message sent", res)
	}
	if got := lastSentDetails(t, o, before); got != sendFallbackMsg {
		t.Errorf("sent Details = %q, want the message alone", got)
	}
	wait := "wait " + name + " idle,done"
	if got := fh.calls(); len(got) < 3 || !slices.Equal(got[:3], []string{wait, wait, "text pane-1"}) {
		t.Errorf("herdr calls = %q; want herdr's wait twice and then the typing", got)
	}
}

// approvalStateHerdr is fakeHerdr with the two probes readClaudeState needs.
type approvalStateHerdr struct{ *fakeHerdr }

func (approvalStateHerdr) AgentGet(context.Context, string) (string, error) {
	return "", errors.New("stub: no agent get")
}

func (approvalStateHerdr) PaneProcessInfo(context.Context, string) (int, error) {
	return sendStatePID, nil
}

// TestOrgSendState_ApprovalCheckedEachRound: a TASK for a seat that is
// refused for its state gets the approval check again on the next round,
// before the pane lock, so a plan that changed in between is not started.
func TestOrgSendState_ApprovalCheckedEachRound(t *testing.T) {
	for _, changed := range []bool{true, false} {
		t.Run(fmt.Sprintf("the plan changed=%v", changed), func(t *testing.T) {
			fx := newEnforceFixture(t, config.ApprovalModePerPlan)
			seedSeat(t, fx.o, "org-a", implementerSeatID, implementerRole, "pane-2")
			fx.record(t)
			fx.mark(t, nil)
			fx.o.Herdr = approvalStateHerdr{fx.h}
			fx.o.SendScreenReadGap = 10 * time.Millisecond
			reads := 0
			fx.o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
				state := sendStateWaiting
				if reads++; reads > 1 {
					state = sendStateIdle
				}
				if reads == 2 && changed {
					fx.mark(t, replaceOnce("Add the login form.", "Add the signup form."))
				}
				return driver.ListClaudeAgents(ctx, claudeListRunner{claudeList(claudeRow(sendStatePID, "session-a", state))}, driver.ClaudeConfigDir{})
			}
			calls := len(fx.h.calls)

			r := fx.o.Send(SendParams{OrgID: "org-a", To: implementerSeatID, Text: planTask(fx.ref), TimeoutMS: 10000})
			mustPaneLockFree(t, fx.o, "pane-2")
			if !changed {
				if r.Err != nil || r.Progress != SendProgressEnterPressed {
					t.Fatalf("send = %+v; want it sent", r)
				}
				return
			}
			assertTaskRefused(t, r, "changed after its approval: approved digest ")
			if got := fx.h.calls[calls:]; !slices.Equal(got, []string{"agent_wait", "agent_wait"}) {
				t.Fatalf("herdr calls = %q; want the idle/done waits of the two rounds and none under the lock", got)
			}
		})
	}
}
