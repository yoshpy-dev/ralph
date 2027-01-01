package org

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// The tests of the menu Claude Code opens when a turn ended on a usage limit
// that resets more than 24 hours later (claude_limit_menu.go; plan
// docs/plans/active/2027-01-01-resume-new-screen.md, AC4 and AC5; issue #389).
// The claude-limit-menu- fixtures are the screens of
// docs/evidence/claude-error-screens-probe-2027-01-01.md, section 3, cut above
// the first prompt; each -closed one is the same pane once the menu closed.

const (
	limitMenuLine517 = "⎿ \u00a0You've hit your weekly limit · resets Jan 6 at 5:17pm (Asia/Tokyo)"
	limitMenuLine519 = "⎿ \u00a0You've hit your weekly limit · resets Jan 6 at 5:19pm (Asia/Tokyo)"
)

// limitMenuFixtures are the screens with the menu, with the limit's line.
var limitMenuFixtures = map[string]string{
	"claude-limit-menu-2-choices-2.1.358.txt": limitMenuLine519,
	"claude-limit-menu-3-choices-2.1.358.txt": limitMenuLine517,
	"claude-limit-menu-3-choices-2.1.357.txt": limitMenuLine519,
}

// claudeLimitNewForms are the fixtures of the two forms of a usage limit that
// came with Claude Code 2.1.357, with the kind ClassifyResumeScreen gives
// each. TestUsageLimitScreen_EveryFixture holds every other one to the forms
// before them.
var claudeLimitNewForms = map[string]ResumeScreenKind{
	"claude-retrying-5h-limit.txt":                ResumeScreenWaiting,
	"claude-retrying-weekly-limit.txt":            ResumeScreenWaiting,
	"claude-retrying-weekly-limit-after-tool.txt": ResumeScreenWaiting,
	"claude-limit-menu-2-choices-2.1.358.txt":     ResumeScreenUnknown,
	"claude-limit-menu-3-choices-2.1.358.txt":     ResumeScreenUnknown,
	"claude-limit-menu-3-choices-2.1.357.txt":     ResumeScreenUnknown,
}

// limitMenuRule is the line Claude Code draws above the menu.
var limitMenuRule = strings.Repeat("▔", 54)

// limitMenuScreen is a claude screen with above as the history and the menu
// with choices below it.
func limitMenuScreen(above, choices string) string {
	return above + "\n\n" + limitMenuRule + "\n  What do you want to do?\n\n" + choices + "\n\n  enter to confirm · esc to cancel\n"
}

// TestClaudeLimitMenu_Screens: the menu is a usage limit, with the line of the
// limit above it, and stays the choice it was to resume's and send's
// judgements. Once it closed, the same line is a stop.
func TestClaudeLimitMenu_Screens(t *testing.T) {
	for file, want := range limitMenuFixtures {
		t.Run(file, func(t *testing.T) {
			screen := readResumeScreen(t, file)
			if line, ok := claudeLimitMenu(screen); !ok || line != want {
				t.Errorf("claudeLimitMenu = (%q, %t), want (%q, true)", line, ok, want)
			}
			if line, ok := UsageLimitScreen("claude", screen); !ok || line != usageLimitLine(want) {
				t.Errorf("UsageLimitScreen = (%q, %t), want (%q, true)", line, ok, usageLimitLine(want))
			}
			assertResumeScreen(t, ClassifyResumeScreen("claude", screen), ResumeScreenUnknown, "", resumeReasonChoiceDialog)
			if got := ClassifySendScreen("claude", screen); got.Kind != SendScreenChoice {
				t.Errorf("ClassifySendScreen = %+v, want a choice", got)
			}

			closed := readResumeScreen(t, strings.TrimSuffix(file, ".txt")+"-closed.txt")
			assertResumeScreen(t, ClassifyResumeScreen("claude", closed), ResumeScreenStopped, want, "")
			if line, ok := claudeLimitMenu(closed); ok {
				t.Errorf("claudeLimitMenu of the closed menu = (%q, true), want false", line)
			}
		})
	}
}

// TestClaudeLimitMenu_Shapes: each thing the menu must have, and what it may
// look like otherwise.
func TestClaudeLimitMenu_Shapes(t *testing.T) {
	const (
		limit   = "❯ go on\n  ⎿  You've hit your weekly limit · resets Jan 6 at 5pm (Asia/Tokyo)"
		line    = "⎿  You've hit your weekly limit · resets Jan 6 at 5pm (Asia/Tokyo)"
		choices = "  ❯ 1. Stop and wait for limit to reset\n    2. Upgrade your plan"
	)
	menu := limitMenuScreen(limit, choices)
	edit := func(old, new string) string {
		t.Helper()
		if strings.Count(menu, old) != 1 {
			t.Fatalf("the menu holds %q %d times; want once", old, strings.Count(menu, old))
		}
		return strings.Replace(menu, old, new, 1)
	}
	for _, tt := range []struct {
		name, screen, want string
	}{
		{"the menu", menu, line},
		{"no blank line above the rule", edit("\n\n"+limitMenuRule, "\n"+limitMenuRule), line},
		{"a rule of 10", edit(limitMenuRule, strings.Repeat("▔", 10)), line},
		{"the choice wraps", edit("wait for limit to reset", "wait for\n       limit to reset"), line},
		{"the cursor on another choice", limitMenuScreen(limit, "    1. Stop and wait for limit to reset\n  ❯ 2. Upgrade your plan"), line},
		{"another order and number", limitMenuScreen(limit, "  ❯ 1. Upgrade your plan\n    2. Use credits\n    3. Ask your admin\n    4. Stop and wait for limit to reset"), line},
		{"a 5-hour limit under a tool call", limitMenuScreen("⏺ Bash(make)\n  ⎿  ok\n  ⎿  You've hit your 5-hour limit · resets 5pm", choices), "⎿  You've hit your 5-hour limit · resets 5pm"},
		{"the status line of the turn below the limit", limitMenuScreen(limit+"\n\n✻ Worked for 1s · done 4:33 AM", choices), line},

		{"no hint", edit("\n\n  enter to confirm · esc to cancel", ""), ""},
		{"another hint", edit("enter to confirm · esc to cancel", "Enter to confirm · Esc to go back"), ""},
		{"text below the hint", menu + "\n  ⏵⏵ bypass permissions on\n", ""},
		{"no question", edit("\n  What do you want to do?\n", ""), ""},
		{"another question", edit("What do you want to do?", "Do you want to proceed?"), ""},
		{"no rule", edit(limitMenuRule+"\n", ""), ""},
		{"a rule of 9", edit(limitMenuRule, strings.Repeat("▔", 9)), ""},
		{"the input box's rule", edit(limitMenuRule, resumeTestRule), ""},
		{"no choice to wait", edit("Stop and wait for limit to reset", "Wait here, then continue automatically"), ""},
		{"the words later in a choice", edit("1. Stop and wait", "1. Yes. Stop and wait"), ""},
		{"the words with no number", edit("❯ 1. Stop and wait", "Stop and wait"), ""},
		{"no choices", limitMenuScreen(limit, ""), ""},
		{"a blank line between the choices", edit("\n    2. Upgrade", "\n\n    2. Upgrade"), line},
		{"text between the question and the choices", edit("  ❯ 1. Stop", "  Your limit resets in 5 days.\n\n  ❯ 1. Stop"), ""},
		{"text below the choices", edit("2. Upgrade your plan", "2. Upgrade your plan\n\n  Learn more in the docs."), ""},
		// A reply quotes the menu, and another dialog with no rule of its own
		// is open below it: an Esc would answer that one.
		{"another dialog below a quoted menu", limitMenuScreen(limit, choices+"\n\n  enter to confirm · esc to cancel\n\n  Switch model?\n\n  ❯ 1. Yes\n    2. No"), ""},
		{"another dialog below a quoted question and its choices", limitMenuScreen(limit, choices+"\n\n  Switch model?\n  ❯ 1. Yes\n    2. No"), ""},

		{"above it an API error", limitMenuScreen("❯ go on\n\n∷ API Error: Connection refused", choices), ""},
		{"above it a reply", limitMenuScreen(limit+"\n\n❯ go on\n\n⏺ Done.", choices), ""},
		{"above it a reply that quotes the limit", limitMenuScreen("⏺ The seat showed: "+line, choices), ""},
		{"above it the prompt", limitMenuScreen(limit+"\n\n❯ go on", choices), ""},
		{"above it a turn that retries", limitMenuScreen(limit+"\n\n✻ Weekly limit reached · retrying in 7s (Jan 6 at 5pm) · attempt 1/6", choices), ""},
		{"above it a wait", limitMenuScreen(limit+"\n     Continuing automatically at 5pm", choices), ""},
		{"above it nothing", limitMenuScreen("", choices), ""},
		{"the menu in a reply", claudeResumeScreen(menu+"\n⏺ That was the menu.", ""), ""},
		{"an empty screen", "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := claudeLimitMenu(tt.screen); got != tt.want || ok != (tt.want != "") {
				t.Errorf("claudeLimitMenu = (%q, %t), want %q, of:\n%s", got, ok, tt.want, tt.screen)
			}
			if got, ok := UsageLimitScreen("claude", tt.screen); got != usageLimitLine(tt.want) || ok != (tt.want != "") {
				t.Errorf("UsageLimitScreen = (%q, %t), want %q, of:\n%s", got, ok, usageLimitLine(tt.want), tt.screen)
			}
		})
	}
	if line, ok := UsageLimitScreen("codex", menu); ok {
		t.Errorf("codex: UsageLimitScreen = (%q, true), want false", line)
	}
}

// The retry lines of a usage limit of Claude Code 2.1.357 and later, as
// UsageLimitScreen gives them.
const (
	limitRetry5hLine              = "✻ 5-hour limit reached · retrying in 7s (7:27pm) · attempt 1/6"
	limitRetryWeeklyLine          = "✻ Weekly limit reached · retrying in 7s (Jan 6 at 5:27pm) · attempt 1/6"
	limitRetryWeeklyAfterToolLine = "✻ Weekly limit reached · retrying in 11s (Jan 6 at 5:19pm) · attempt 1/3"
)

// TestDefaultLimitMenuWait_IsTheTenSecondsTheDocsSay: nothing else ties the
// wait to the documents that tell its seconds.
func TestDefaultLimitMenuWait_IsTheTenSecondsTheDocsSay(t *testing.T) {
	if defaultLimitMenuWait != 10*time.Second {
		t.Errorf("defaultLimitMenuWait = %s, want 10s. These say 10 seconds, so change them with it, then this test: "+
			"the help of ralph org resume (internal/cli/org_resume.go), README.md, "+
			"docs/specs/2026-11-07-org-seat-resume.md (FR-5b), docs/specs/2026-08-01-org-runtime.md, docs/tech-debt/README.md, "+
			"and the /org and /director skills (.claude/skills/{org,director}/SKILL.md and their copies in .agents/ and templates/base/)",
			defaultLimitMenuWait)
	}
}

// TestUsageLimitScreen_RetryLineNamesTheLimit (AC4): a retry line that names
// the limit and when it resets is a usage limit, with no line of the limit in
// the turn. One after a network error is not, and neither are the words
// anywhere but on the retry line.
func TestUsageLimitScreen_RetryLineNamesTheLimit(t *testing.T) {
	const retry = "✻ Weekly limit reached · retrying in 29m (Jan 6 at 5pm) · attempt 1/55"
	for _, tt := range []struct {
		name, above, want string
	}{
		{"the line", "❯ go on\n\n" + retry, retry},
		{"the line wraps", "❯ go on\n\n✻ Weekly limit reached · retrying in 29m (Jan 6 at\n  5pm) · attempt 1/55", retry},
		{"a limit of two words", "❯ go on\n\n· Opus weekly limit reached · retrying in 2s (5pm) · attempt 1/6", "· Opus weekly limit reached · retrying in 2s (5pm) · attempt 1/6"},

		{"no reset time", "❯ go on\n\n✻ Weekly limit reached · retrying in 29m · attempt 1/55", ""},
		{"no limit", "❯ go on\n\n✻ Connection dropped · retrying in 4s (5pm) · attempt 1/6", ""},
		{"a network retry whose error holds the words", "❯ go on\n\n✻ API Error: limit reached (429) · retrying in 4s · attempt 1/6", ""},
		{"no attempt number", "❯ go on\n\n✻ Weekly limit reached · retrying in 29m (Jan 6 at 5pm) · attempt", ""},
		{"a reply", "❯ go on\n\n⏺ Weekly limit reached · retrying in 29m (Jan 6 at 5pm) · attempt 1/55", ""},
		{"a reply that reads as waiting", "❯ go on\n\n⏺ Weekly limit reached · retrying in 29m (Jan 6 at 5pm) · attempt 1/55. It was: Retrying in 29m", ""},
		{"a reply that quotes the line", "❯ go on\n\n⏺ The seat showed:\n\n  " + retry, ""},
		{"the line above a reply", "❯ go on\n\n" + retry + "\n\n⏺ Done.", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			screen := claudeResumeScreen(tt.above, "")
			if got, ok := UsageLimitScreen("claude", screen); got != tt.want || ok != (tt.want != "") {
				t.Errorf("UsageLimitScreen = (%q, %t), want %q, of:\n%s", got, ok, tt.want, screen)
			}
		})
	}
}

// TestWatchUsageLimit_TheMenuAndTheNewRetryLine (AC4, AC5): the watch counts a
// seat with the menu, which herdr reports blocked, and one whose retry line
// names a limit into usage_limited and raises no stall for either. A seat that
// retries after a network error keeps its stall.
func TestWatchUsageLimit_TheMenuAndTheNewRetryLine(t *testing.T) {
	for file, line := range map[string]string{
		"claude-limit-menu-2-choices-2.1.358.txt": usageLimitLine(limitMenuLine519),
		"claude-limit-menu-3-choices-2.1.357.txt": usageLimitLine(limitMenuLine519),
		"claude-retrying-weekly-limit.txt":        limitRetryWeeklyLine,
		"claude-retrying-5h-limit.txt":            limitRetry5hLine,
		"claude-retrying-network-2.1.358.txt":     "",
	} {
		t.Run(file, func(t *testing.T) {
			f := newUsageLimitFixture(t, usageLimitSeat{"implementer", "claude"})
			f.screen(t, "implementer", file)
			f.reply("implementer", resumeAgentGetReply(herdrAgentName("org-a", "implementer"), "blocked"))
			f.cycle(t)
			ts := f.clk.Now().UTC().Format(time.RFC3339)
			f.cycle(t)

			items := f.usageLimitedItems(t)
			if line == "" {
				if len(items) != 0 || len(f.activeStalls()) != 1 {
					t.Errorf("usage_limited items %+v, active stalls %v; want none and the seat's stall", items, f.activeStalls())
				}
				return
			}
			if len(items) != 1 || len(f.activeStalls()) != 0 || !slices.Equal(f.status.UsageLimitedSeats, []string{"implementer"}) {
				t.Fatalf("usage_limited items %+v with seats %v, active stalls %v; want one item, the implementer, and no stall", items, f.status.UsageLimitedSeats, f.activeStalls())
			}
			assertUsageLimitedBody(t, items[0].Body, items[0].AlertID, ts, "implementer", []string{"implementer (claude): " + line})
		})
	}
}
