package org

import (
	"context"
	"strings"
)

// `ralph org status --live` (plan
// docs/plans/active/2026-11-12-send-screen-fallback.md, D6 and AC6; issue
// #308): next to the roster Status derives from the manifest alone,
// LiveSeatStates asks herdr for each seat's agent_status and reads its pane,
// so a seat herdr reports working while its screen waits for input shows up.
// Status itself stays manifest-only (AC-4); only --live calls this. It
// starts no herdr server: with herdr not running, every call fails and each
// seat says so.

const (
	// LiveScreenUnreadable is LiveSeatState.Screen when `herdr pane read`
	// failed, so the screen could not be classified.
	LiveScreenUnreadable = "unreadable"
	// liveScreenLineMaxRunes caps the screen line LiveSeatState.ScreenText
	// quotes. It is shorter than the cap of send's errors
	// (sendScreenLineMaxRunes), since the text goes into a table row.
	liveScreenLineMaxRunes = 60
	// liveErrMaxRunes caps the herdr failure LiveSeatState keeps in HerdrErr
	// and, for an unreadable screen, in ScreenReason.
	liveErrMaxRunes = 100
)

// LiveSeatState is what LiveSeatStates found for one seat.
type LiveSeatState struct {
	// Read is false for a seat LiveSeatStates did not look at: one that is
	// not active, a dry run, or has no pane. Its other fields are empty.
	Read bool
	// Agent is the seat's herdr agent name (resolvedHerdrAgentName), the
	// name `herdr agent explain` takes.
	Agent string
	// HerdrState is the agent_status `herdr agent get` reported (idle,
	// working, blocked, done, or herdr's own unknown), or "unknown" when the
	// call failed or its reply had no status; HerdrErr then says why, in one
	// line of at most liveErrMaxRunes runes.
	HerdrState string
	HerdrErr   string
	// Screen is the kind ClassifySendScreen gave the pane for the seat's
	// driver (idle, busy, choice, unknown), or LiveScreenUnreadable when the
	// pane read failed. ScreenReason is the classifier's reason, or for an
	// unreadable screen the failure (cut like HerdrErr), and ScreenLine the
	// line that decided the kind, when there is one.
	Screen       string
	ScreenReason string
	ScreenLine   string
	// Mismatch is true when herdr reports the seat working while the screen
	// is idle, waiting for input: the seat of issue #308, which `ralph org
	// send` types into only after its screen check, and not at all when
	// ClaudeMismatch says so.
	Mismatch bool

	// The rest is empty with no Org.ClaudeAgents (plan
	// 2026-12-31-seat-claude-state, issue #386).

	// Claude is the state Claude Code itself reports for the seat
	// (readClaudeState): idle, busy, waiting, or unreadable; it is empty for a
	// seat whose driver is not claude. ClaudeReason is what a waiting seat
	// waits for, when Claude Code says it, or why the state is unreadable (cut
	// like HerdrErr).
	Claude       string
	ClaudeReason string
	// JudgedBy is how `ralph org send` and `ralph org resume` judge the seat:
	// LiveJudgedByClaude when they have the state Claude Code reports next to
	// herdr's and the screen, or LiveJudgedByScreen when they have only those
	// two.
	JudgedBy string
	// ClaudeMismatch, when the state Claude Code reports does not agree with
	// herdr's or with the screen, is the text of a line that says so and what
	// `ralph org send` does with the seat (liveClaudeMismatch). It is never
	// empty when Mismatch is true and Claude is idle, busy, or waiting.
	ClaudeMismatch string
}

// The values of LiveSeatState.JudgedBy.
const (
	LiveJudgedByClaude = "claude agents"
	LiveJudgedByScreen = "screen"
)

// LiveSeatStates looks at each seat of seats (Status's roster) that is
// active, not a dry run, and has a pane, one after another, and returns one
// LiveSeatState per seat, in the order of seats. For each it runs `herdr
// agent get` for the seat's agent and `herdr pane read` of its pane
// (resumeReadLines lines, as send's screen check reads it), each with
// driverCallTimeout as its deadline, and classifies the screen with
// ClassifySendScreen. The pane of a seat whose driver has no screen rules
// (neither claude nor codex, or none recorded) is not read: its screen is
// unknown, for an unknown driver. It changes nothing: no manifest event, no
// pane lock, no key typed, and no herdr server started.
//
// With Org.ClaudeAgents set, the state Claude Code itself reports of a claude
// seat comes first, in at most claudeAgentsCallTimeout, so that the reads of
// herdr's state and of the screen stay next to each other. Once a `claude
// agents --json` ran out of time, it is not run for the seats after it, which
// are unreadable for the same reason: it lists the same rows for every seat.
// That holds too when herdr's `agent get` before it took all the time. For a
// busy seat herdr reports idle or done with text in its input box, the pane
// is read once more, with its styles (sendTypeableVerdict).
func (o *Org) LiveSeatStates(seats []SeatStatus) []LiveSeatState {
	states := make([]LiveSeatState, len(seats))
	var claude claudeState
	for i, s := range seats {
		if !s.Active || s.DryRun || s.PaneID == "" {
			continue
		}
		if !claude.timedOut {
			claude = o.readClaudeStateNow(claudeSeat{driver: s.Driver, agentName: resolvedHerdrAgentName(s), paneID: s.PaneID})
		}
		states[i] = o.liveSeatState(s, claude)
	}
	return states
}

// liveSeatState is LiveSeatStates for one seat it looks at. claude is the
// state Claude Code reports for it, which counts only for a claude seat of an
// Org with ClaudeAgents.
func (o *Org) liveSeatState(s SeatStatus, claude claudeState) LiveSeatState {
	st := LiveSeatState{Read: true, Agent: resolvedHerdrAgentName(s)}
	st.HerdrState, st.HerdrErr = o.liveHerdrState(st.Agent)
	text, screen := o.liveScreen(s)
	st.Screen, st.ScreenReason, st.ScreenLine = string(screen.Kind), screen.Reason, screen.Line
	st.Mismatch = st.HerdrState == "working" && st.Screen == string(SendScreenIdle)
	if o.ClaudeAgents == nil {
		return st
	}

	st.JudgedBy = LiveJudgedByScreen
	if s.Driver != "claude" {
		return st
	}
	st.Claude, st.ClaudeReason = string(claude.status), liveShortText(claude.reason)
	if !claude.readable() {
		return st
	}
	st.JudgedBy = LiveJudgedByClaude
	verdict := ""
	if claude.status == claudeStatusBusy && st.herdrSettled() {
		if st.Screen == LiveScreenUnreadable {
			verdict = "the screen was " + st.ScreenText()
		} else {
			verdict = o.sendTypeableVerdict(context.Background(), s, text)
		}
	}
	st.ClaudeMismatch = liveClaudeMismatch(st, verdict)
	return st
}

// herdrSettled reports whether herdr says the seat's turn is over, the state
// `ralph org send` waits for.
func (s LiveSeatState) herdrSettled() bool {
	return s.HerdrState == "idle" || s.HerdrState == "done"
}

// liveClaudeMismatch is LiveSeatState.ClaudeMismatch for st, whose Claude is
// idle, busy, or waiting: what disagrees with it, and what `ralph org send`
// does, by the table of send_ready.go. verdict is, for a busy seat herdr
// reports idle or done, why its screen is not typeable, or "" when it is
// (sendTypeableVerdict). It is "" when nothing disagrees. A screen that is
// unknown or unreadable, and a state herdr did not tell, say nothing either
// way. It is deterministic and does no I/O.
//
// Send reads the screen more often than this look did, so where it depends on
// the screen, the text says that the screen must not change.
func liveClaudeMismatch(st LiveSeatState, verdict string) string {
	settled := st.herdrSettled()
	screen := SendScreenKind(st.Screen)
	var herdrDiffers, screenDiffers bool
	var send string
	switch claudeStatus(st.Claude) {
	case claudeStatusWaiting:
		herdrDiffers = settled || st.HerdrState == "working"
		screenDiffers = screen == SendScreenIdle || screen == SendScreenBusy
		send = "types nothing into the seat while it waits for a person"
	case claudeStatusBusy:
		herdrDiffers = settled || st.HerdrState == "blocked"
		screenDiffers = screen == SendScreenIdle || screen == SendScreenChoice
		switch {
		case !settled:
			send = "types nothing into the seat until herdr says idle or done"
		case verdict != "":
			send = "types nothing into the seat: " + verdict
		default:
			send = "types into the seat if its screen does not change"
		}
	case claudeStatusIdle:
		herdrDiffers = st.HerdrState == "working" || st.HerdrState == "blocked"
		screenDiffers = screen == SendScreenBusy || screen == SendScreenChoice
		switch {
		case settled:
			send = "types into the seat without a look at its screen"
		case screen == SendScreenIdle:
			send = "types into the seat after its screen check, if its screen does not change"
		default:
			send = "types nothing into the seat until herdr says idle or done, or its screen waits for input"
		}
	}
	if !herdrDiffers && !screenDiffers {
		return ""
	}

	text := "claude agents --json says " + st.ClaudeText()
	switch {
	case herdrDiffers && screenDiffers:
		text += " but herdr says " + st.HerdrState + " and " + liveScreenSays[screen]
	case herdrDiffers:
		text += " but herdr says " + st.HerdrState
	case st.HerdrErr != "":
		text += " but " + liveScreenSays[screen]
	default:
		text += " and herdr says " + st.HerdrState + " but " + liveScreenSays[screen]
	}
	return text + "; ralph org send " + send
}

// liveScreenSays is a screen that disagrees with the state Claude Code
// reports, in words.
var liveScreenSays = map[SendScreenKind]string{
	SendScreenIdle:   "the screen waits for input",
	SendScreenBusy:   "the screen shows a running turn",
	SendScreenChoice: "the screen shows a choice",
}

// liveHerdrState is the agent_status of name (resumeAgentStatus, with
// driverCallTimeout as its deadline), or sendHerdrStateUnknown and why when
// the herdr client cannot run `herdr agent get`, the call fails, or the
// reply has no status.
func (o *Org) liveHerdrState(name string) (state, errText string) {
	probe, ok := o.Herdr.(watchHerdrProbe)
	if !ok {
		return sendHerdrStateUnknown, resumeReasonNoAgentGet
	}
	status, err := o.resumeAgentStatus(context.Background(), probe, name)
	if err != nil {
		return sendHerdrStateUnknown, liveShortText(err.Error())
	}
	return status, ""
}

// liveScreen reads s's pane, with driverCallTimeout as its deadline, and
// returns its text and what ClassifySendScreen says of it for s's driver, or
// no text, LiveScreenUnreadable, and the failure when the read fails. For a
// driver with no screen rules it reads nothing.
func (o *Org) liveScreen(s SeatStatus) (text string, screen SendScreen) {
	if _, ok := resumeScreenSentences[s.Driver]; !ok {
		return "", SendScreen{Kind: SendScreenUnknown, Reason: sendScreenReasonUnknownDriver}
	}
	err := o.callWithTimeout(func(ctx context.Context) error {
		var err error
		text, err = o.Herdr.PaneRead(ctx, s.PaneID, resumeReadLines)
		return err
	})
	if err != nil {
		return "", SendScreen{Kind: LiveScreenUnreadable, Reason: liveShortText("herdr pane read " + s.PaneID + " failed: " + err.Error())}
	}
	return text, ClassifySendScreen(s.Driver, text)
}

// liveShortText is text on one line (each run of white space, newlines
// included, made one space) and cut to liveErrMaxRunes runes, with "…"
// where it was cut.
func liveShortText(text string) string {
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) > liveErrMaxRunes {
		runes = append(runes[:liveErrMaxRunes], '…')
	}
	return string(runes)
}

// HerdrText is the herdr column of `ralph org status --live`: HerdrState,
// followed by HerdrErr in parentheses when there is one.
func (s LiveSeatState) HerdrText() string {
	if s.HerdrErr == "" {
		return s.HerdrState
	}
	return s.HerdrState + " (" + s.HerdrErr + ")"
}

// ClaudeText is Claude, followed by ClaudeReason in parentheses when there is
// one: `busy`, `waiting (dialog open)`, `unreadable (<why>)`.
func (s LiveSeatState) ClaudeText() string {
	if s.ClaudeReason == "" {
		return s.Claude
	}
	return s.Claude + " (" + s.ClaudeReason + ")"
}

// ScreenText is the screen column of `ralph org status --live`, written as
// send's errors write a screen (sendScreenText): Screen, then in
// parentheses its reason and, when there is one, its line, quoted and cut
// to liveScreenLineMaxRunes runes: `idle (the turn ended: "✻ Cooked for 3s
// · done 6:09 PM")`.
func (s LiveSeatState) ScreenText() string {
	line := []rune(s.ScreenLine)
	if len(line) > liveScreenLineMaxRunes {
		line = append(line[:liveScreenLineMaxRunes], '…')
	}
	return sendScreenText(SendScreen{Kind: SendScreenKind(s.Screen), Reason: s.ScreenReason, Line: string(line)})
}
