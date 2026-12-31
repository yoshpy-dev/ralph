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

// The tests of LiveSeatStates with a claude seat's own state (plan
// docs/plans/active/2026-12-31-seat-claude-state.md, AC2 and AC3).

// liveStateOf is LiveSeatStates of seat-1 of a sendStateOrg with state, whose
// pane shows screen and which herdr reports herdr, or cannot tell when herdr
// is "".
func liveStateOf(t *testing.T, driverName, herdr, state, screen string) (LiveSeatState, *sendStateHerdr) {
	t.Helper()
	o, h, name := sendStateOrg(t, false, state)
	h.setStatus(name, herdr)
	if herdr == "" {
		h.getErr[name] = errors.New("boom")
	}
	h.setScreens("pane-1", screen)
	if screen == "" {
		h.readErr["pane-1"] = errors.New("boom")
	}
	seat := liveTestSeat("seat-1", driverName, "pane-1")
	return o.LiveSeatStates([]SeatStatus{seat})[0], h
}

// TestLiveSeatStatesState_SaysWhatSendDoes covers AC3: for every state of
// claude and herdr and every screen of TestOrgSendState_Table, a seat whose
// states disagree gets a line, and what the line says send does is what Send
// does with that seat.
func TestLiveSeatStatesState_SaysWhatSendDoes(t *testing.T) {
	const types, typesNothing = "; ralph org send types into the seat", "; ralph org send types nothing into the seat"
	for _, herdr := range []string{"done", "working", "blocked"} {
		done, blocked := herdr == "done", herdr == "blocked"
		timeoutMS := sendFallbackTimeoutMS
		if done {
			timeoutMS = sendStateDoneTimeoutMS
		}
		for _, screen := range sendStateScreens(t) {
			for _, tt := range []struct {
				name, state string
				disagrees   bool
			}{
				{"idle", sendStateIdle, !done || screen.name == "a choice" || screen.name == "a running turn"},
				{"busy", sendStateBusy, done || blocked || screen.name == "a choice" || screen.waiting},
				{"waiting", sendStateWaiting, !blocked || screen.name == "a running turn" || screen.waiting},
			} {
				t.Run(fmt.Sprintf("%s/%s/%s", herdr, screen.name, tt.name), func(t *testing.T) {
					t.Parallel()
					st, _ := liveStateOf(t, "claude", herdr, tt.state, screen.screen)
					if st.Claude != tt.name || st.JudgedBy != LiveJudgedByClaude || st.HerdrState != herdr {
						t.Fatalf("live state = %+v; want claude %s, judged by claude agents, herdr %s", st, tt.name, herdr)
					}
					if (st.ClaudeMismatch != "") != tt.disagrees || st.Mismatch && st.ClaudeMismatch == "" {
						t.Fatalf("ClaudeMismatch = %q (Mismatch %v); want a line: %v", st.ClaudeMismatch, st.Mismatch, tt.disagrees)
					}
					if !tt.disagrees {
						return
					}

					o, h, name := sendStateOrg(t, done, tt.state)
					h.setStatus(name, herdr)
					h.setScreens("pane-1", screen.screen)
					want := types
					if res := sendStateSend(o, timeoutMS); res.Err != nil {
						want = typesNothing
					}
					if !strings.Contains(st.ClaudeMismatch, want) {
						t.Errorf("ClaudeMismatch = %q\nbut Send does this: %q", st.ClaudeMismatch, want)
					}
				})
			}
		}
	}
}

// TestLiveSeatStatesState_Fields pins the fields and the words of the line.
func TestLiveSeatStatesState_Fields(t *testing.T) {
	idle := typeableIdle(t, typeableTurnEnd, "")
	draft := typeableIdle(t, typeableTurnEnd, "a draft")
	running := readResumeScreen(t, "claude-working-tool.txt")
	choice := readResumeScreen(t, "claude-folder-trust-unnumbered.txt")
	const says = "claude agents --json says "
	for _, tt := range []struct {
		name, driver, herdr, state, screen string
		claude, judgedBy                   string // ClaudeText and JudgedBy
		mismatch                           bool
		line                               string
	}{
		{"agree", "claude", "done", sendStateIdle, idle, "idle", LiveJudgedByClaude, false, ""},
		{"a dialog herdr reports done", "claude", "done", sendStateWaiting, choice, "waiting (dialog open)", LiveJudgedByClaude, false,
			says + "waiting (dialog open) but herdr says done; ralph org send types nothing into the seat while it waits for a person"},
		{"waiting and herdr blocked", "claude", "blocked", sendStateWaiting, choice, "waiting (dialog open)", LiveJudgedByClaude, false, ""},
		{"waiting, herdr blocked, and the screen idle", "claude", "blocked", sendStateWaiting, idle, "waiting (dialog open)", LiveJudgedByClaude, false,
			says + "waiting (dialog open) and herdr says blocked but the screen waits for input; ralph org send types nothing into the seat while it waits for a person"},
		{"waiting, herdr cannot tell", "claude", "", sendStateWaiting, idle, "waiting (dialog open)", LiveJudgedByClaude, false,
			says + "waiting (dialog open) but the screen waits for input; ralph org send types nothing into the seat while it waits for a person"},
		{"a Monitor left", "claude", "idle", sendStateBusy, idle, "busy", LiveJudgedByClaude, false,
			says + "busy but herdr says idle and the screen waits for input; ralph org send types into the seat if its screen does not change"},
		{"a Monitor left and a draft", "claude", "done", sendStateBusy, draft, "busy", LiveJudgedByClaude, false,
			says + "busy but herdr says done; ralph org send types nothing into the seat: the screen was unknown (input box has text: \"a draft\"), " + sendNoSuggestionDraft},
		{"busy and the pane cannot be read", "claude", "done", sendStateBusy, "", "busy", LiveJudgedByClaude, false,
			says + "busy but herdr says done; ralph org send types nothing into the seat: the screen was unreadable (herdr pane read pane-1 failed: boom)"},
		{"busy, herdr working, the screen idle", "claude", "working", sendStateBusy, idle, "busy", LiveJudgedByClaude, true,
			says + "busy and herdr says working but the screen waits for input; ralph org send types nothing into the seat until herdr says idle or done"},
		{"busy and herdr cannot tell", "claude", "", sendStateBusy, idle, "busy", LiveJudgedByClaude, false,
			says + "busy but the screen waits for input; ralph org send types nothing into the seat until herdr says idle or done"},
		{"busy, herdr blocked, the screen running", "claude", "blocked", sendStateBusy, running, "busy", LiveJudgedByClaude, false,
			says + "busy but herdr says blocked; ralph org send types nothing into the seat until herdr says idle or done"},
		{"busy, herdr working, the screen a choice", "claude", "working", sendStateBusy, choice, "busy", LiveJudgedByClaude, false,
			says + "busy and herdr says working but the screen shows a choice; ralph org send types nothing into the seat until herdr says idle or done"},
		{"idle, herdr blocked, the screen idle", "claude", "blocked", sendStateIdle, idle, "idle", LiveJudgedByClaude, false,
			says + "idle but herdr says blocked; ralph org send types into the seat after its screen check, if its screen does not change"},
		{"idle, herdr working, the screen idle", "claude", "working", sendStateIdle, idle, "idle", LiveJudgedByClaude, true,
			says + "idle but herdr says working; ralph org send types into the seat after its screen check, if its screen does not change"},
		{"idle, herdr working, the screen running", "claude", "working", sendStateIdle, running, "idle", LiveJudgedByClaude, false,
			says + "idle but herdr says working and the screen shows a running turn; ralph org send types nothing into the seat until herdr says idle or done, or its screen waits for input"},
		{"idle, herdr done, the screen running", "claude", "done", sendStateIdle, running, "idle", LiveJudgedByClaude, false,
			says + "idle and herdr says done but the screen shows a running turn; ralph org send types into the seat without a look at its screen"},
		{"unreadable", "claude", "working", sendStateFails, idle, "unreadable (claude: exit status 1: unknown command see --help)", LiveJudgedByScreen, true, ""},
		{"codex", "codex", "working", sendStateBusy, readResumeScreen(t, "codex-idle-after-reply.txt"), "", LiveJudgedByScreen, true, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			st, h := liveStateOf(t, tt.driver, tt.herdr, tt.state, tt.screen)
			if st.ClaudeText() != tt.claude || st.JudgedBy != tt.judgedBy || st.Mismatch != tt.mismatch || st.ClaudeMismatch != tt.line {
				t.Errorf("claude %q, judged by %q, mismatch %v, line\n%s\nwant %q, %q, %v\n%s",
					st.ClaudeText(), st.JudgedBy, st.Mismatch, st.ClaudeMismatch, tt.claude, tt.judgedBy, tt.mismatch, tt.line)
			}
			if asked := slices.Contains(h.calls(), "claude"); asked != (tt.driver == "claude") {
				t.Errorf("claude was asked: %v", asked)
			}
			if len(resumeSends(h.calls())) != 0 {
				t.Errorf("herdr calls = %q; want nothing typed", h.calls())
			}
		})
	}
}

// TestLiveSeatStatesState_Calls: claude's own state comes before herdr's and
// the screen, whose reads stay next to each other, and the pane is read once
// more, with its styles, only for a busy seat with text in its input box.
func TestLiveSeatStatesState_Calls(t *testing.T) {
	look := []string{"get org-a_seat-1", "claude", "get org-a_seat-1", "read pane-1 60"}
	suggestion := typeableIdle(t, typeableTurnEnd, typeableDim+"run the tests"+typeableReset)
	for _, tt := range []struct {
		name, herdr, state string
		want               []string
	}{
		{"idle", "done", sendStateIdle, look},
		{"busy", "done", sendStateBusy, append(slices.Clone(look), "read-ansi pane-1 60")},
		{"busy and herdr working", "working", sendStateBusy, look},
	} {
		if _, h := liveStateOf(t, "claude", tt.herdr, tt.state, suggestion); !slices.Equal(h.calls(), tt.want) {
			t.Errorf("%s: herdr calls = %q\nwant %q", tt.name, h.calls(), tt.want)
		}
	}
}

// TestLiveSeatStatesState_TimedOutOnce: a `claude agents --json` that does
// not answer is run for the first claude seat only, and every seat keeps what
// herdr and the screen say.
func TestLiveSeatStatesState_TimedOutOnce(t *testing.T) {
	o, h, _ := sendStateOrg(t, false, sendStateIdle)
	o.DriverCallTimeout = 50 * time.Millisecond
	asked := 0
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		asked++
		<-ctx.Done()
		return nil, ctx.Err()
	}
	var seats []SeatStatus
	for _, s := range []struct{ id, driver string }{{"seat-1", "claude"}, {"seat-2", "codex"}, {"seat-3", "claude"}} {
		seats = append(seats, liveTestSeat(s.id, s.driver, "pane-"+s.id))
		h.setStatus("org-a_"+s.id, "working")
		h.setScreens("pane-"+s.id, typeableIdle(t, typeableTurnEnd, ""))
	}
	states := o.LiveSeatStates(seats)
	if asked != 1 {
		t.Errorf("claude was asked %d times; want once", asked)
	}
	for i, want := range []string{"unreadable (context deadline exceeded)", "", "unreadable (context deadline exceeded)"} {
		st := states[i]
		if st.ClaudeText() != want || st.JudgedBy != LiveJudgedByScreen || st.HerdrState != "working" || st.ClaudeMismatch != "" {
			t.Errorf("%s: live state = %+v; want claude %q, judged by the screen", seats[i].SeatID, st, want)
		}
	}
	if !states[0].Mismatch || !states[2].Mismatch {
		t.Errorf("Mismatch = %v, %v; want both as with no such state", states[0].Mismatch, states[2].Mismatch)
	}
}

// TestLiveSeatStatesState_NotWired: with no ClaudeAgents the new fields are
// empty and herdr is called as before.
func TestLiveSeatStatesState_NotWired(t *testing.T) {
	o, h, name := sendStateOrg(t, false, sendStateBusy)
	o.ClaudeAgents = nil
	h.setStatus(name, "done")
	h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, "a draft"))
	st := o.LiveSeatStates([]SeatStatus{liveTestSeat("seat-1", "claude", "pane-1")})[0]
	if st.Claude != "" || st.ClaudeReason != "" || st.JudgedBy != "" || st.ClaudeMismatch != "" || !st.Read {
		t.Errorf("live state = %+v; want the fields of claude's state empty", st)
	}
	if got, want := h.calls(), []string{"get " + name, "read pane-1 60"}; !slices.Equal(got, want) {
		t.Errorf("herdr calls = %q, want %q", got, want)
	}
}
