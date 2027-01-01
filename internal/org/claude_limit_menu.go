package org

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// The menu Claude Code opens when a turn of a seat ended on a usage limit
// that resets more than 24 hours later (plan
// docs/plans/active/2027-01-01-resume-new-screen.md, FORK 1; issue #389). It
// stands in place of the input box, and herdr reports the seat blocked. Seen
// with Claude Code 2.1.357 and 2.1.358
// (docs/evidence/claude-error-screens-probe-2027-01-01.md, section 3):
//
//	  ⎿  You've hit your weekly limit · resets Jan 6 at
//	     5:19pm (Asia/Tokyo)
//	▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔
//	  What do you want to do?
//
//	  ❯ 1. Stop and wait for limit to reset
//	    2. Upgrade your plan
//
//	  enter to confirm · esc to cancel
//
// One Esc closes it and leaves the limit's line above an empty input box.

// The texts of the menu. Which other choices there are, and in which order,
// differs from screen to screen.
const (
	claudeLimitMenuQuestion = "What do you want to do?"
	claudeLimitMenuChoice   = "Stop and wait for limit to reset"
	claudeLimitMenuHint     = "enter to confirm · esc to cancel"
)

// claudeLimitMenu reports whether screen, the text of a claude seat's pane,
// shows the menu, and returns the line of the limit above it, as
// ResumeScreen.Line has it once the menu closed. All of these must hold:
//
//   - the last block is claudeLimitMenuHint;
//   - above it is a rule of ▔, and the first block under that rule is
//     claudeLimitMenuQuestion;
//   - every block between the two starts with a numbered choice, so that a
//     dialog open below a reply that quotes the menu is not taken for it;
//   - one of these choices starts with claudeLimitMenuChoice;
//   - what is above the rule reads as stopped on a usage limit, by the rules
//     for a screen with an empty input box there (classifyResumeTurn).
func claudeLimitMenu(screen string) (line string, ok bool) {
	lines := resumeScreenLines(screen)
	rule := len(lines) - 1
	for rule >= 0 && !isRuleOf(lines[rule], '▔') {
		rule--
	}
	if rule < 0 {
		return "", false
	}
	menu := resumeScreenBlocks(lines[rule+1:], "claude")
	if len(menu) < 3 || menu[0].text != claudeLimitMenuQuestion || menu[len(menu)-1].text != claudeLimitMenuHint ||
		!claudeLimitMenuOffersWait(menu[1:len(menu)-1]) {
		return "", false
	}
	turn := classifyResumeTurn("claude", resumeScreenBlocks(lines[:rule], "claude"), nil)
	if turn.Kind != ResumeScreenStopped || !isUsageLimitStop(turn.Line, resumeScreenSentences["claude"]) {
		return "", false
	}
	return turn.Line, true
}

// claudeLimitMenuOffersWait reports whether every block of blocks starts with
// a numbered choice and one of the choices starts with claudeLimitMenuChoice.
// A later line of a block with no number goes on with the choice above it.
func claudeLimitMenuOffersWait(blocks []resumeBlock) bool {
	var choices []string
	for _, b := range blocks {
		for i, l := range b.lines {
			l = strings.TrimSpace(strings.TrimPrefix(l, resumeMarker("claude")))
			if number := resumeNumberedOption.FindString(l); number != "" {
				choices = append(choices, strings.TrimSpace(l[len(number):]))
			} else if i == 0 {
				return false
			} else {
				choices[len(choices)-1] += " " + l
			}
		}
	}
	for _, c := range choices {
		if strings.HasPrefix(c, claudeLimitMenuChoice) {
			return true
		}
	}
	return false
}

// resumeScreenLimitMenu is the kind Resume gives a screen with the menu
// (resumeLook). ClassifyResumeScreen reads it as unknown.
const resumeScreenLimitMenu ResumeScreenKind = "limit_menu"

// claudeWaitsForDialog is what Claude Code says a seat with the menu open
// waits for.
const claudeWaitsForDialog = "dialog open"

// defaultLimitMenuWait is how long Resume waits after its Esc when
// ResumeParams.MenuWait is unset. An idle seat was typed into within 0.3 s on a
// quiet machine. A busy one takes the read gap (3 s) more: 3.5 to 4.9 s, and
// with a wait of 5 s one of twelve failed, on a loaded machine
// (docs/evidence/claude-error-screens-live-2027-01-01.md, section 2). Resume
// holds the pane's lock meanwhile, so the wait stays well below the 30 s that
// Send and another Resume wait for it. The push wake of `ralph org watch --all`
// waits for that lock only driverCallTimeout, 10 s by default
// (lockDirectorWakePane). One that comes while Resume closes the menu of a
// headless director may give up, and the watch then tries again only after
// directorWakeRetry, 5 minutes.
const defaultLimitMenuWait = 10 * time.Second

// resumePastLimitMenu is step 6 of Resume's doc comment for a target whose
// screen, read under the pane's lock, is the menu below line: it closes the
// menu and then types as into any stopped screen. readCommand is the command
// that reads the pane, for the error.
func (c *resumeClaude) resumePastLimitMenu(probe watchHerdrProbe, line string, wait time.Duration, readCommand string) (confirmed bool, err error) {
	if err := c.closeLimitMenu(probe, line, wait); err != nil {
		return false, fmt.Errorf("%w; read the pane with %s", err, readCommand)
	}
	confirmed, err = c.o.resumeSubmit(c.t, ResumeScreenStopped)
	if err != nil {
		return false, fmt.Errorf("pressed Esc once, which closed the usage limit menu, and then %w; read the pane with %s", err, readCommand)
	}
	return confirmed, nil
}

// closeLimitMenu presses Esc once and returns nil as soon as all of these
// hold, or, when wait is over, an error that says what was missing:
//
//   - herdr reports the agent idle or done, and the screen is stopped on line;
//   - Claude Code itself reports the seat idle, or busy while the screen stays
//     the same on two reads the read gap apart. Only what is read after the
//     Esc counts: the waiting state from before it says nothing any more. A
//     seat whose state was never readable goes by the first condition alone.
//
// It presses no other key, and no second Esc: one that reaches a closed menu
// would act on the input box.
func (c *resumeClaude) closeLimitMenu(probe watchHerdrProbe, line string, wait time.Duration) error {
	err := c.o.callWithTimeout(func(ctx context.Context) error {
		return c.o.Herdr.PaneSendKeys(ctx, c.t.paneID, "Escape")
	})
	if err != nil {
		return fmt.Errorf("herdr pane send-keys %s Escape failed: %w; the Esc that closes the usage limit menu may or may not have reached the pane; nothing was typed and Enter was not pressed", c.t.paneID, err)
	}
	if wait <= 0 {
		wait = defaultLimitMenuWait
	}
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()

	askClaude := c.hold.last.readable()
	c.hold = claudeStateHold{}
	gap := c.o.sendScreenReadGap()
	var missing, steady string
	var steadySince time.Time
	for {
		if askClaude {
			c.state = c.o.readClaudeState(ctx, c.seat())
		}
		lookedAt := time.Now()
		text, why := c.stoppedOn(ctx, probe, line)
		if text != steady {
			steady, steadySince = text, time.Now()
		}
		if why == "" && askClaude {
			why = c.notReady(lookedAt.Sub(steadySince) >= gap, gap)
		}
		if why == "" {
			return nil
		}
		// A read the end of the wait cut short says less than the one before.
		if missing == "" || ctx.Err() == nil {
			missing = why
		}
		if waitOrCtxDone(ctx, gap/6) != nil {
			return fmt.Errorf("pressed Esc once to close the usage limit menu, but %s later it was not safe to type: %s; nothing was typed and Enter was not pressed", wait, missing)
		}
	}
}

// stoppedOn looks at the target and returns its pane when herdr reports it
// idle or done and the screen is stopped on line, and otherwise why not.
func (c *resumeClaude) stoppedOn(ctx context.Context, probe watchHerdrProbe, line string) (text, why string) {
	text, screen, outcome, reason := c.o.resumeLook(ctx, probe, c.t)
	switch {
	case outcome != "":
		return "", reason
	case screen.Kind == resumeScreenLimitMenu:
		return "", "the menu is still open"
	case screen.Kind != ResumeScreenStopped || screen.Line != line:
		return "", "the screen is " + string(screen.Kind) + " on another line (" + screen.Line + ")"
	}
	return text, ""
}

// notReady is why Claude Code's own state, read after the Esc, keeps Resume
// from typing, or "". steady reports whether the screen stayed the same over
// gap.
func (c *resumeClaude) notReady(steady bool, gap time.Duration) string {
	switch c.state.status {
	case claudeStatusIdle:
		return ""
	case claudeStatusBusy:
		if steady {
			return ""
		}
		return c.refusal("the screen was not the same on two reads " + gap.String() + " apart")
	}
	return c.refusal("")
}
