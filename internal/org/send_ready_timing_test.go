package org

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// The tests of what a Send to a claude seat does with the time it has left
// (send_ready.go; the findings M1, L1, L2, and N1 of
// docs/reports/review-2027-01-01-seat-claude-state-reviewer.md). Each runs in
// a synctest bubble, where only the waits of Send and of the stubs take time.
// So they use the default read gap, reserve, and pause before Enter, and
// every --timeout-ms ends in the same step on any machine.

// sendSlowHerdr is a sendStateHerdr each call of which takes delay, and fails
// when ctx ends before that, as herdr's CLI killed in the middle of a call
// does. left is what ctx had left when the text was typed, 0 before that, and
// sinceIdle how long before it herdr last reported the seat idle or done
// (idleAt). After workingAfter idle/done waits, when that is set, herdr
// reports the seat working for good.
type sendSlowHerdr struct {
	*sendStateHerdr
	delay        time.Duration
	left         time.Duration
	idleAt       time.Time
	sinceIdle    time.Duration
	workingAfter int
	waits        int
}

func (h *sendSlowHerdr) slow(ctx context.Context) error {
	if err := waitOrCtxDone(ctx, h.delay); err != nil {
		return fmt.Errorf("herdr: killed: %w", err)
	}
	return nil
}

func (h *sendSlowHerdr) AgentWait(ctx context.Context, target string, until []string, timeoutMS int) (string, error) {
	if err := h.slow(ctx); err != nil {
		return "", err
	}
	if slices.Contains(until, "idle") {
		if h.waits++; h.workingAfter > 0 && h.waits > h.workingAfter {
			h.doneAfter = 0
		}
	}
	out, err := h.sendStateHerdr.AgentWait(ctx, target, until, timeoutMS)
	if err == nil && slices.Contains(until, "idle") {
		h.idleAt = time.Now()
	}
	return out, err
}

func (h *sendSlowHerdr) AgentGet(ctx context.Context, target string) (string, error) {
	if err := h.slow(ctx); err != nil {
		return "", err
	}
	return h.sendStateHerdr.AgentGet(ctx, target)
}

func (h *sendSlowHerdr) PaneProcessInfo(ctx context.Context, paneID string) (int, error) {
	if err := h.slow(ctx); err != nil {
		return 0, err
	}
	return h.sendStateHerdr.PaneProcessInfo(ctx, paneID)
}

func (h *sendSlowHerdr) PaneRead(ctx context.Context, paneID string, lines int) (string, error) {
	if err := h.slow(ctx); err != nil {
		return "", err
	}
	return h.sendStateHerdr.PaneRead(ctx, paneID, lines)
}

func (h *sendSlowHerdr) PaneSendText(ctx context.Context, paneID, text string) error {
	if deadline, ok := ctx.Deadline(); ok {
		h.left = time.Until(deadline)
	}
	h.sinceIdle = time.Since(h.idleAt)
	if err := h.slow(ctx); err != nil {
		return err
	}
	return h.sendStateHerdr.PaneSendText(ctx, paneID, text)
}

func (h *sendSlowHerdr) PaneSendKeys(ctx context.Context, paneID string, keys ...string) error {
	if err := h.slow(ctx); err != nil {
		return err
	}
	return h.sendStateHerdr.PaneSendKeys(ctx, paneID, keys...)
}

// sendStateNeverAnswers is a `claude agents --json` that runs until its time
// is up, and sendStateFailsLate one that fails on its own after 2 s.
const (
	sendStateNeverAnswers = "never answers"
	sendStateFailsLate    = "fails late"
)

// sendSlowOrg is sendStateOrg with a sendSlowHerdr at the default durations.
// Its seat waits for input. `claude agents --json` takes 0.7 s the first time
// (the CLI then also reads the herdr server's environment) and 0.2 s after
// that, and states may hold sendStateNeverAnswers and sendStateFailsLate.
func sendSlowOrg(t *testing.T, delay time.Duration, done bool, states ...string) (*Org, *sendSlowHerdr, string) {
	t.Helper()
	o, sh, name := sendStateOrg(t, done, states...)
	o.SendScreenReadGap, o.SendScreenReserve, o.SendEnterDelay, o.SendSubmitConfirmTimeout = 0, 0, 0, 0
	h := &sendSlowHerdr{sendStateHerdr: sh, delay: delay}
	h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, ""))
	o.Herdr = h
	list, asked := o.ClaudeAgents, 0
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		took := 200 * time.Millisecond
		if asked++; asked == 1 {
			took = 700 * time.Millisecond
		}
		switch states[min(asked, len(states))-1] {
		case sendStateNeverAnswers:
			_, _ = list(ctx)
			<-ctx.Done()
			return nil, ctx.Err()
		case sendStateFailsLate:
			_, _ = list(ctx)
			if err := waitOrCtxDone(ctx, 2*time.Second); err != nil {
				return nil, err
			}
			return nil, errors.New("claude: exit status 1: no answer from the daemon")
		}
		if err := waitOrCtxDone(ctx, took); err != nil {
			return nil, err
		}
		return list(ctx)
	}
	return o, h, name
}

// sendAsked is how often `claude agents --json` was asked.
func sendAsked(h *sendSlowHerdr) int {
	n := 0
	for _, c := range h.calls() {
		if c == "claude" {
			n++
		}
	}
	return n
}

// TestOrgSendState_BusyLeavesTimeForEnter (M1): whatever --timeout-ms is, a
// message to a busy seat is either sent or not typed at all, also when herdr
// is slow, and also when the seat is typeable only in the last round there is
// time for. None is left in the input box with Enter not pressed, and none
// ends with Enter's outcome unknown.
func TestOrgSendState_BusyLeavesTimeForEnter(t *testing.T) {
	for _, tt := range []struct {
		name     string
		delay    time.Duration
		from, to int // --timeout-ms; the seat's state is read in all of them
		drafts   int // how many rounds find a draft in the input box first
	}{
		{"herdr takes 30 ms", 30 * time.Millisecond, 2500, 8000, 0},
		{"herdr takes 250 ms", 250 * time.Millisecond, 4000, 11000, 0},
		{"typeable in the third round", 30 * time.Millisecond, 2500, 16000, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				idle, draft := typeableIdle(t, typeableTurnEnd, ""), typeableIdle(t, typeableTurnEnd, "a draft")
				screens := append(slices.Repeat([]string{draft}, tt.drafts), idle)
				sent, refused := 0, 0
				for ms := tt.from; ms <= tt.to; ms += 50 {
					o, h, _ := sendSlowOrg(t, tt.delay, true, sendStateBusy)
					h.setScreens("pane-1", screens...)
					before := len(mustReadEvents(t, o))
					res := sendStateSend(o, ms)
					switch {
					case res.Err == nil:
						sent++
						if got, want := lastSentDetails(t, o, before), "claude_state=busy "; !strings.HasPrefix(got, want) {
							t.Errorf("--timeout-ms %d: sent Details = %q, want them to start with %q", ms, got, want)
						}
						if least := defaultSendEnterDelay + defaultSendScreenReadGap/3; h.left <= least {
							t.Errorf("--timeout-ms %d: typed with %v left; want more than %v", ms, h.left, least)
						}
					case res.Progress == SendProgressNothingSent && len(resumeSends(h.calls())) == 0 && len(mustReadEvents(t, o)) == before:
						refused++
						if !strings.Contains(res.Err.Error(), "nothing was typed") {
							t.Errorf("--timeout-ms %d: the error does not say that nothing was typed: %v", ms, res.Err)
						}
					default:
						t.Errorf("--timeout-ms %d: Send = %+v, sends = %q; want it sent, or nothing typed", ms, res, resumeSends(h.calls()))
					}
				}
				if sent == 0 || refused == 0 {
					t.Errorf("%d sent and %d refused; want some of each", sent, refused)
				}
			})
		})
	}
}

// TestOrgSendState_BusyRoundNeedsTheMargin (M1): a busy seat's screen is not
// read when the message could not be typed after the two reads. The send looks
// once more after the read gap, since the seat may be idle by then, and ends
// with the state and why.
func TestOrgSendState_BusyRoundNeedsTheMargin(t *testing.T) {
	for _, tt := range []struct {
		timeoutMS int
		reads     bool
	}{
		// The reads start about 0.8 s into the send, and need more than 4.75 s.
		{5500, false},
		{5600, true},
	} {
		t.Run(fmt.Sprint(tt.timeoutMS), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o, h, name := sendSlowOrg(t, 30*time.Millisecond, true, sendStateBusy)
				before := len(mustReadEvents(t, o))
				res := sendStateSend(o, tt.timeoutMS)
				if tt.reads {
					if h.readCount() < 2 {
						t.Errorf("the pane was read %d times; want the two reads", h.readCount())
					}
					return
				}
				mustNotSend(t, o, h.sendStateHerdr, name, res, before,
					"claude agents --json: busy; herdr state: idle or done; too little of --timeout-ms was left to read the screen twice; ")
				if h.readCount() != 0 || sendAsked(h) != 2 {
					t.Errorf("the pane was read %d times and claude asked %d times; want no read and two looks", h.readCount(), sendAsked(h))
				}
			})
		})
	}
}

// TestOrgSendState_OnlyBusyNeedsTheMargin (M1, AC2): an idle seat, and one
// whose state is not read, get a message with the time left that was enough
// before: more than the pause before Enter.
func TestOrgSendState_OnlyBusyNeedsTheMargin(t *testing.T) {
	for _, tt := range []struct {
		name    string
		wired   bool
		details string
		most    time.Duration // the least time left that some send typed with is below it
	}{
		{"idle", true, "claude_state=idle ", 1500 * time.Millisecond},
		{"not wired", false, "", defaultSendEnterDelay + 100*time.Millisecond},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				least := time.Hour
				for ms := 900; ms <= 4000; ms += 50 {
					o, h, _ := sendSlowOrg(t, 30*time.Millisecond, true, sendStateIdle)
					if !tt.wired {
						o.ClaudeAgents = nil
					}
					before := len(mustReadEvents(t, o))
					if res := sendStateSend(o, ms); res.Err != nil {
						continue
					}
					// Too little may be left to confirm the submit.
					details := strings.Replace(lastSentDetails(t, o, before), "submit_unconfirmed=true ", "", 1)
					if details == tt.details+sendFallbackMsg {
						least = min(least, h.left)
					}
				}
				if least >= tt.most || least <= defaultSendEnterDelay {
					t.Errorf("the least time left of a send was %v; want it between %v and %v", least, defaultSendEnterDelay, tt.most)
				}
			})
		})
	}
}

// TestOrgSendState_ErrorOfAnEarlierRead (L1): when herdr's wait runs out
// after claude's state was read, that state is from before the wait, and the
// error says so. It keeps the words the /director skill looks for.
func TestOrgSendState_ErrorOfAnEarlierRead(t *testing.T) {
	const earlier = "; as last read before that wait (it may have changed since): claude agents --json: "
	for _, tt := range []struct {
		name         string
		state        string
		draft        bool
		workingAfter int
		noFallback   bool
		want         string
	}{
		{"waiting, then a turn", sendStateWaiting, false, 1, true,
			earlier + "waiting (dialog open); herdr state: idle or done; the screen was not read; "},
		{"busy with a draft, then a turn", sendStateBusy, true, 1, true,
			earlier + `busy; herdr state: idle or done; the screen was unknown (input box has text: "a draft"), and not all of the text is dim, as a suggestion of Claude Code's is; `},
		{"waiting when the reserve began", sendStateWaiting, false, 1, false,
			earlier + "waiting (dialog open); herdr state: neither idle nor done; the screen was not read; "},
		{"busy, then a turn under the lock", sendStateBusy, false, 1, true, earlier + "busy"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o, h, _ := sendSlowOrg(t, 30*time.Millisecond, true, tt.state)
				h.workingAfter = tt.workingAfter
				if tt.draft {
					h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, "a draft"))
				}
				before := len(mustReadEvents(t, o))
				res := o.Send(SendParams{OrgID: "org-a", To: "seat-1", Text: sendFallbackMsg, TimeoutMS: 30000, NoScreenFallback: tt.noFallback})
				if res.Err == nil || res.Progress != SendProgressNothingSent || len(resumeSends(h.calls())) != 0 || len(mustReadEvents(t, o)) != before {
					t.Fatalf("Send = %+v, sends = %q; want nothing typed or recorded", res, resumeSends(h.calls()))
				}
				if !errors.Is(res.Err, context.DeadlineExceeded) || !strings.Contains(res.Err.Error(), sendWaitDeadlineHint(30000)+tt.want) {
					t.Errorf("error = %v\nwant the hint of herdr's wait, then %q", res.Err, tt.want)
				}
			})
		})
	}
}

// TestOrgSendState_FirstReadTimedOut (L2): a first `claude agents --json`
// that runs out of time is asked again at the next look, the one under the
// pane lock, when there is time for it. What it tells then counts; when it
// does not answer again, Send goes by herdr and the screen.
func TestOrgSendState_FirstReadTimedOut(t *testing.T) {
	for _, tt := range []struct {
		name      string
		timeoutMS int
		done      bool
		states    []string // after the first, which never answers
		details   string   // of the `sent` event; "" when refused is set
		refused   string
		asked     int // 0: not checked
	}{
		{"then waiting", 30000, true, []string{sendStateWaiting}, "", "claude agents --json: waiting (dialog open)", 0},
		{"then waiting, and never again", 30000, true, []string{sendStateWaiting, sendStateNeverAnswers}, "",
			"claude agents --json: waiting (dialog open), kept from an earlier read", 0},
		{"then idle", 30000, true, []string{sendStateIdle}, "claude_state=idle ", "", 2},
		{"then busy", 30000, true, []string{sendStateBusy}, "claude_state=busy ", "", 4},
		{"never answers", 30000, true, nil, "", "", 2},
		{"never answers, just enough time to ask again", 10000, true, nil, "", "", 2},
		{"never answers, too little time to ask again", 9500, true, nil, "", "", 1},
		{"herdr working, never answers", 30000, false, nil, "via=screen herdr_state=working ", "", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o, h, name := sendSlowOrg(t, 30*time.Millisecond, tt.done, append([]string{sendStateNeverAnswers}, tt.states...)...)
				before := len(mustReadEvents(t, o))
				res := sendStateSend(o, tt.timeoutMS)
				if tt.refused != "" {
					mustNotSend(t, o, h.sendStateHerdr, name, res, before, tt.refused)
					return
				}
				if res.Err != nil {
					t.Fatalf("Send = %+v; want the message sent", res)
				}
				if got, want := lastSentDetails(t, o, before), tt.details+sendFallbackMsg; got != want {
					t.Errorf("sent Details = %q, want %q", got, want)
				}
				if got := sendAsked(h); got != tt.asked {
					t.Errorf("claude was asked %d times; want %d", got, tt.asked)
				}
			})
		})
	}

	// Asking again takes no message away, whatever --timeout-ms is.
	t.Run("never answers, every --timeout-ms", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			for ms := 1000; ms <= 20000; ms += 250 {
				o, _, _ := sendSlowOrg(t, 30*time.Millisecond, true, sendStateNeverAnswers)
				if res := sendStateSend(o, ms); res.Err != nil {
					t.Errorf("--timeout-ms %d: Send = %+v; want the message sent", ms, res)
				}
			}
		})
	})
}

// TestOrgSendState_TurnDuringTheSecondRead (N1, AC2): when the read under the
// pane lock runs out of time or fails on its own, and Send is left with no
// state to go by, herdr reports the seat idle or done once more right before
// the typing, also when the first read said idle. So a turn that starts
// during that read holds the message back until it ends, and a seat with no
// such turn gets the message as before.
func TestOrgSendState_TurnDuringTheSecondRead(t *testing.T) {
	const (
		noTurn    = time.Nanosecond
		neverEnds = time.Duration(0)
	)
	for _, tt := range []struct {
		name      string
		first     string // the first read
		second    string // the read under the pane lock
		timeoutMS int
		turn      time.Duration // when, from the start of the send, the turn that starts in the second read ends
		sent      bool
		waits     int // herdr's idle/done waits
		asked     int
	}{
		{"no turn", sendStateNeverAnswers, sendStateNeverAnswers, 30000, noTurn, true, 3, 2},
		{"a turn that ends", sendStateNeverAnswers, sendStateNeverAnswers, 30000, 15 * time.Second, true, 3, 2},
		{"a turn that does not end", sendStateNeverAnswers, sendStateNeverAnswers, 30000, neverEnds, false, 3, 2},
		{"the first read failed, a turn that does not end", sendStateFails, sendStateNeverAnswers, 30000, neverEnds, false, 3, 2},
		{"idle, then no answer, no turn", sendStateIdle, sendStateNeverAnswers, 30000, noTurn, true, 3, 2},
		{"idle, then no answer, a turn that ends", sendStateIdle, sendStateNeverAnswers, 30000, 15 * time.Second, true, 3, 2},
		{"idle, then no answer, a turn that does not end", sendStateIdle, sendStateNeverAnswers, 30000, neverEnds, false, 3, 2},
		{"idle, then a late failure, no turn", sendStateIdle, sendStateFailsLate, 30000, noTurn, true, 3, 2},
		{"idle, then a late failure, a turn that ends", sendStateIdle, sendStateFailsLate, 30000, 15 * time.Second, true, 3, 2},
		{"idle, then a late failure, a turn that does not end", sendStateIdle, sendStateFailsLate, 30000, neverEnds, false, 3, 2},
		// No second read, so no time went by since herdr's second wait.
		{"too little time to read again", sendStateNeverAnswers, sendStateNeverAnswers, 9500, noTurn, true, 2, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o, h, name := sendSlowOrg(t, 30*time.Millisecond, true, tt.first, tt.second)
				list, asked := o.ClaudeAgents, 0
				o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
					if asked++; asked == 2 {
						h.doneAfter = tt.turn
					}
					return list(ctx)
				}
				before := len(mustReadEvents(t, o))
				start := time.Now()
				res := sendStateSend(o, tt.timeoutMS)
				if tt.sent {
					if res.Err != nil {
						t.Fatalf("Send = %+v; want the message sent", res)
					}
					if got := lastSentDetails(t, o, before); got != sendFallbackMsg {
						t.Errorf("sent Details = %q, want the message alone", got)
					}
					if took := time.Since(start); h.sinceIdle != 0 || took < tt.turn {
						t.Errorf("typed %v after herdr last reported the seat idle or done, in a send of %v; want it right after, and not before the turn ended at %v", h.sinceIdle, took, tt.turn)
					}
				} else {
					want := `org: send: wait for seat "seat-1" idle/done again under the lock of its pane (pane-1); `
					if res.Err == nil || !strings.HasPrefix(res.Err.Error(), want) || !strings.HasSuffix(res.Err.Error(), sendWaitDeadlineHint(tt.timeoutMS)) ||
						res.Progress != SendProgressNothingSent || len(resumeSends(h.calls())) != 0 || len(mustReadEvents(t, o)) != before {
						t.Errorf("Send = %+v, sends = %q; want nothing typed or recorded, and the error %q", res, resumeSends(h.calls()), want)
					}
				}
				waits := 0
				for _, c := range h.calls() {
					if c == "wait "+name+" idle,done" {
						waits++
					}
				}
				if waits != tt.waits || sendAsked(h) != tt.asked {
					t.Errorf("herdr waits = %d, claude asked %d times; want %d and %d: %q", waits, sendAsked(h), tt.waits, tt.asked, h.calls())
				}
				mustPaneLockFree(t, o, "pane-1")
			})
		})
	}
}
