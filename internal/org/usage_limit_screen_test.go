package org

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// usageLimitFixtureWant is what UsageLimitScreen should say about one
// fixture of testdata/resume/. line is the whole line it returns; "" means
// the screen is no usage limit (ok false). has lists the parts the line must
// hold: the limit sentence and the reset time the screen shows with it.
type usageLimitFixtureWant struct {
	line string
	has  []string
}

// usageLimitFixtureWants holds an expectation for every file of
// testdata/resume/ (TestUsageLimitScreen_EveryFixture fails on a file with
// none). Only the usage limit screens are true.
var usageLimitFixtureWants = map[string]usageLimitFixtureWant{
	// The usage limits. claude-5h-limit-continuing.txt is the real screen of
	// Claude Code 2.1.316 waiting for its 5-hour limit to reset (evidence
	// 2026-11-13 claude-5h-limit). ClassifyResumeScreen reads it as waiting,
	// and the line is the footer block below the input box that holds
	// `Continuing automatically at`, its status lines included (plan
	// 2026-11-13-claude-5h-usage-limit, D4).
	"claude-5h-limit-continuing.txt": {
		line: "⚠ Usage limit reached · limit resets 3:50pm Continuing automatically at 3:50pm · Esc to cancel 🤖 Haiku 5.5 | ⚡ low | 🌿 main ⏵⏵ bypass permissions on (shift+tab to cycle)",
		has:  []string{"limit resets 3:50pm", "Continuing automatically at 3:50pm"},
	},
	"claude-session-limit.txt": {
		line: "⏺ You've hit your session limit · resets 3:45pm",
		has:  []string{"You've hit your session limit", "resets 3:45pm"},
	},
	// The weekly limit is a ⎿ line right under the prompt, its time zone
	// wrapped onto the next line; the two spaces after ⎿ become one.
	"claude-weekly-limit-under-prompt.txt": {
		line: "⎿ You've hit your weekly limit · resets 11pm (Asia/Tokyo) /usage-credits to finish what you’re working on.",
		has:  []string{"You've hit your weekly limit", "resets 11pm", "(Asia/Tokyo)"},
	},
	// claude-weekly-limit-retrying.txt is assembled from the two fragments of
	// the screen in issue #353 (Claude Code 2.1.316 with
	// CLAUDE_CODE_RETRY_WATCHDOG=1 retrying inside its turn at its weekly
	// limit), their wrapping kept, under a short prompt line and above the
	// input box and footer of claude-weekly-limit-under-prompt.txt; it is no
	// full live capture. ClassifyResumeScreen reads it as waiting on the
	// retry status line, and the line is the limit in the turn, from its ⎿
	// glyph on (the third way of UsageLimitScreen, plan
	// docs/plans/archive/2026-11-20-watch-usage-limit-retry.md, AC1).
	"claude-weekly-limit-retrying.txt": {
		line: "⎿ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)",
		has:  []string{"You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)"},
	},
	// The screens of issue #373 (Claude Code 2.1.316 at its 5-hour limit)
	// and a weekly limit under a Monitor notice: the limit is the last ⎿
	// line of a tool call's or a notice's item, so ClassifyResumeScreen
	// reads them as stopped (step 4 (c2) of the screen model), and the line
	// runs from that ⎿ to the block's end (plan
	// 2026-11-22-resume-limit-later-line, AC1 and AC2).
	"claude-5h-limit-after-shell-command.txt": {
		line: "⎿ You've hit your 5-hour limit · resets 4:40am (Asia/Tokyo) /usage-credits to finish what you’re working on.",
		has:  []string{"You've hit your 5-hour limit", "resets 4:40am", "(Asia/Tokyo)"},
	},
	"claude-5h-limit-after-background-notice.txt": {
		line: "⎿ You've hit your 5-hour limit · resets 4:40am (Asia/Tokyo) /usage-credits to finish what you’re working on.",
		has:  []string{"You've hit your 5-hour limit", "resets 4:40am", "(Asia/Tokyo)"},
	},
	"claude-5h-limit-after-background-notice-wrapped.txt": {
		line: "⎿ You've hit your 5-hour limit · resets 4:40am (Asia/Tokyo) /usage-credits to finish what you’re working on.",
		has:  []string{"You've hit your 5-hour limit", "resets 4:40am", "(Asia/Tokyo)"},
	},
	"claude-5h-limit-after-read-under-prompt.txt": {
		line: "⎿ You've hit your 5-hour limit · resets 4:40am (Asia/Tokyo) /usage-credits to finish what you’re working on.",
		has:  []string{"You've hit your 5-hour limit", "resets 4:40am", "(Asia/Tokyo)"},
	},
	"claude-weekly-limit-after-monitor.txt": {
		line: "⎿ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)",
		has:  []string{"You've hit your weekly limit", "resets Nov 21 at 3pm", "(Asia/Tokyo)"},
	},
	// codex puts the reset time on the next line.
	"codex-usage-limit.txt": {
		line: "■ You've hit your usage limit. Upgrade to Pro or purchase more credits, or try again at 3:05 PM.",
		has:  []string{"You've hit your usage limit", "try again at 3:05 PM"},
	},

	// Stopped on a network error, which resume continues: no usage limit.
	"claude-enotfound.txt": {},

	// The same of Claude Code 2.1.357 and 2.1.358.
	"claude-error-dropped-2.1.357.txt":    {},
	"claude-error-dropped-2.1.358.txt":    {},
	"claude-error-529-2.1.357.txt":        {},
	"claude-error-529-2.1.358.txt":        {},
	"claude-error-after-tool-2.1.357.txt": {},
	"claude-error-after-tool-2.1.358.txt": {},
	"claude-error-400-2.1.357.txt":        {},
	"claude-error-400-2.1.358.txt":        {},

	// The CLI waits for Enter after a limit reset (an old session limit is
	// above it), or waits or retries on its own after a limit or a network
	// error. claude-continuing-automatically.txt has its waiting sentence in
	// a block above the input box and none in the footer, so it is no usage
	// limit (plan 2026-11-13-claude-5h-usage-limit, D2).
	"claude-press-enter.txt":              {},
	"claude-continuing-automatically.txt": {},
	"claude-retrying.txt":                 {},
	"codex-network-waiting.txt":           {},
	"claude-retrying-network-2.1.357.txt": {},
	"claude-retrying-network-2.1.358.txt": {},
	// The retry line of Claude Code 2.1.357 and later names the limit.
	"claude-retrying-5h-limit.txt":                {line: limitRetry5hLine},
	"claude-retrying-weekly-limit.txt":            {line: limitRetryWeeklyLine},
	"claude-retrying-weekly-limit-after-tool.txt": {line: limitRetryWeeklyAfterToolLine},
	// Its menu after a limit that resets more than 24 hours later, open and
	// closed.
	"claude-limit-menu-2-choices-2.1.358.txt":        {line: usageLimitLine(limitMenuLine519)},
	"claude-limit-menu-2-choices-2.1.358-closed.txt": {line: usageLimitLine(limitMenuLine519)},
	"claude-limit-menu-3-choices-2.1.358.txt":        {line: usageLimitLine(limitMenuLine517)},
	"claude-limit-menu-3-choices-2.1.358-closed.txt": {line: usageLimitLine(limitMenuLine517)},
	"claude-limit-menu-3-choices-2.1.357.txt":        {line: usageLimitLine(limitMenuLine519)},
	"claude-limit-menu-3-choices-2.1.357-closed.txt": {line: usageLimitLine(limitMenuLine519)},

	// A limit or an error quoted in a prompt, in a reply, or in a tool
	// result, or an old one above a later reply: never a stop.
	"claude-prompt-quotes-limit-last.txt":        {},
	"claude-prompt-quotes-error-interrupted.txt": {},
	"claude-prompt-quotes-error-then-reply.txt":  {},
	"claude-reply-error-paragraph.txt":           {},
	"claude-reply-quotes-error.txt":              {},
	"claude-reply-quotes-error-line.txt":         {},
	"claude-tool-output-error-paragraph.txt":     {},
	"claude-old-error-in-history.txt":            {},

	// Text in the input box under an API error: Claude Code's hint, and
	// drafts.
	"claude-error-hint-unfocused.txt":                {},
	"claude-error-draft-japanese.txt":                {},
	"claude-error-draft-slash.txt":                   {},
	"claude-error-draft-same-words.txt":              {},
	"claude-error-draft-same-words-cursor-first.txt": {},
	"claude-error-draft-one-character.txt":           {},

	// Text in the input box. codex-input-typed.txt and the two codex drafts
	// are typed under a usage limit (the drafts under the history of
	// codex-usage-limit.txt), which does not count while the input box holds
	// text.
	"claude-input-draft-after-empty-line.txt":         {},
	"claude-input-has-text.txt":                       {},
	"claude-input-typed-multiline-head-lost.txt":      {},
	"claude-input-typed-multiline-long.txt":           {},
	"claude-input-typed-multiline-medium.txt":         {},
	"claude-input-typed-multiline-scrolled-paste.txt": {},
	"claude-input-typed-multiline-short.txt":          {},
	"claude-input-typed-numbered-steps.txt":           {},
	"claude-input-typed-wrapped.txt":                  {},
	"claude-working-input-typed.txt":                  {},
	"codex-input-draft-after-empty-line.txt":          {},
	"codex-input-draft-no-footer.txt":                 {},
	"codex-input-typed-multiline-long.txt":            {},
	"codex-input-typed-multiline-medium.txt":          {},
	"codex-input-typed-multiline-short.txt":           {},
	"codex-input-typed-numbered-steps.txt":            {},
	"codex-input-typed.txt":                           {},
	"codex-working-input-typed.txt":                   {},

	// Idle after a reply, or a fresh session.
	"claude-idle-after-multiline-reply.txt": {},
	"claude-idle-after-reply.txt":           {},
	"claude-idle-fresh-placeholder.txt":     {},
	"codex-idle-after-multiline-reply.txt":  {},
	"codex-idle-after-reply.txt":            {},
	"codex-idle-background-terminal.txt":    {},
	"codex-idle-fresh-update-notice.txt":    {},

	// Working, just submitted, or queued.
	"claude-queued-while-working.txt":          {},
	"claude-submitted-1s.txt":                  {},
	"claude-submitted-just-now.txt":            {},
	"claude-submitted-multiline-long-1.5s.txt": {},
	"claude-submitted-multiline-long.txt":      {},
	"claude-working-thinking-start.txt":        {},
	"claude-working-thinking.txt":              {},
	"claude-working-tool-3s-later.txt":         {},
	"claude-working-tool-hooks.txt":            {},
	"claude-working-tool.txt":                  {},
	"codex-queued-steer-while-working.txt":     {},
	"codex-submitted-just-now.txt":             {},
	"codex-submitted-multiline-long-1.5s.txt":  {},
	"codex-submitted-multiline-long.txt":       {},
	"codex-working-thinking.txt":               {},
	"codex-working-tool-3s-later.txt":          {},
	"codex-working-tool.txt":                   {},

	// Choice dialogs.
	"claude-dialog-below-old-input.txt":  {},
	"claude-folder-trust-unnumbered.txt": {},
	"claude-folder-trust.txt":            {},
	"codex-folder-trust.txt":             {},
	"codex-hooks-review.txt":             {},
	"codex-update-available.txt":         {},

	// A message with a line that starts with the marker, typed and then
	// submitted (docs/evidence/org-send-marker-probe-2026-11-13.md).
	"claude-input-typed-marker-line.txt":         {},
	"claude-input-typed-marker-line-one-nl.txt":  {},
	"claude-input-typed-marker-line-wrapped.txt": {},
	"claude-input-typed-marker-no-nl.txt":        {},
	"claude-input-typed-paste-short.txt":         {},
	"claude-submitted-marker-line.txt":           {},
	"codex-input-typed-marker-line.txt":          {},
	"codex-input-typed-marker-line-last.txt":     {},
	"codex-input-typed-marker-line-scrolled.txt": {},
	"codex-input-typed-marker-numbered.txt":      {},
	"codex-submitted-marker-line.txt":            {},

	// A message typed into codex as a bracketed paste, then submitted
	// (docs/evidence/org-send-codex-paste-probe-2026-11-15.md).
	"codex-input-pasted-placeholder.txt":       {},
	"codex-input-pasted-placeholder-ascii.txt": {},
	"codex-input-pasted-short.txt":             {},
	"codex-input-pasted-medium.txt":            {},
	"codex-submitted-pasted.txt":               {},
}

// assertUsageLimitLineShape checks the shape of a line UsageLimitScreen
// returned with ok: one line of valid UTF-8 with no control character, no
// run of spaces, no space at either end, and at most 300 runes.
func assertUsageLimitLineShape(t *testing.T, line string) {
	t.Helper()
	if !utf8.ValidString(line) {
		t.Errorf("line %q is not valid UTF-8", line)
	}
	if i := strings.IndexFunc(line, func(r rune) bool { return unicode.IsControl(r) || isInboxLineBreak(r) }); i >= 0 {
		t.Errorf("line %q holds a control character or a line break at byte %d", line, i)
	}
	if strings.Contains(line, "  ") || strings.TrimSpace(line) != line {
		t.Errorf("line %q has a run of spaces or a space at an end", line)
	}
	if n := utf8.RuneCountInString(line); n > 300 {
		t.Errorf("line is %d runes, want at most 300", n)
	}
}

// usageLimitFooterLine reports whether line, which UsageLimitScreen returned
// with ok for a screen ClassifyResumeScreen reads as waiting, is one block
// of the footer below the input box (found by findResumeInputBox, split by
// resumeInputBox.footerBlocks) as one line, and holds one of the driver's
// UsageLimitWaiting sentences.
func usageLimitFooterLine(driver, screen, line string) bool {
	lines := resumeScreenLines(screen)
	box, reason := findResumeInputBox(driver, lines)
	if reason != "" {
		return false
	}
	held := false
	for _, s := range resumeScreenSentences[driver].UsageLimitWaiting {
		held = held || strings.Contains(line, s)
	}
	for _, b := range box.footerBlocks(driver, lines) {
		if usageLimitLine(b.text) == line {
			return held
		}
	}
	return false
}

// usageLimitRetryingLine reports whether line, which UsageLimitScreen
// returned with ok for a screen ClassifyResumeScreen reads as waiting, is a
// limit of claude's retry wait (plan
// docs/plans/archive/2026-11-20-watch-usage-limit-retry.md): the driver is
// claude, the line starts with one of claude's StopGlyphs and a space, then
// one of its UsageLimit sentences, and holds `resets <time>`, and the last
// block above the input box holds `Retrying in`, `attempt`, and `(<time>)`.
func usageLimitRetryingLine(driver, screen, line string) bool {
	if driver != "claude" {
		return false
	}
	lines := resumeScreenLines(screen)
	box, reason := findResumeInputBox(driver, lines)
	if reason != "" {
		return false
	}
	above := resumeScreenBlocks(lines[:box.aboveEnd], driver)
	if len(above) == 0 {
		return false
	}
	retry := above[len(above)-1].text
	table := resumeScreenSentences[driver]
	limit := false
	for _, g := range table.StopGlyphs {
		for _, s := range table.UsageLimit {
			limit = limit || strings.HasPrefix(line, g+" "+s)
		}
	}
	_, reset, found := strings.Cut(line, "resets ")
	reset, _, _ = strings.Cut(reset, " (")
	return limit && found && reset != "" && strings.Contains(retry, "Retrying in") &&
		strings.Contains(retry, "attempt") && strings.Contains(retry, "("+reset+")")
}

// claudeFooterScreen is a claude screen with above as the history, then an
// empty input box between two rules, then footer (lines as the pane shows
// them, indented) and a status line under it.
func claudeFooterScreen(above, footer string) string {
	return above + "\n\n" + resumeTestRule + "\n❯\n" + resumeTestRule + "\n" + footer + "\n  🤖 Haiku 5.5 | ⚡ low\n"
}

// usageLimitQuotedWaitScreen is a claude screen whose last reply quotes, in
// its last paragraph, the two lines claude 2.1.316 printed in the footer
// while it waited for its 5-hour limit to reset (evidence 2026-11-13
// claude-5h-limit), above the input box, with the usual footer below it.
// ClassifyResumeScreen reads it as waiting; it is no usage limit (plan
// 2026-11-13-claude-5h-usage-limit, D2).
var usageLimitQuotedWaitScreen = claudeResumeScreen("❯ what did the footer say?\n\n⏺ It said:\n\n"+
	"  Usage limit reached · limit resets 3:50pm\n  Continuing automatically at 3:50pm · Esc to cancel\n\n"+
	"✻ Worked for 2s · done 3:40 PM", "")

func TestUsageLimitScreen_EveryFixture(t *testing.T) {
	dir := filepath.Join("testdata", "resume")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	seen := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		seen[name] = true
		want, ok := usageLimitFixtureWants[name]
		if !ok {
			t.Errorf("fixture %s/%s has no expectation in usageLimitFixtureWants", dir, name)
			continue
		}
		t.Run(name, func(t *testing.T) {
			driver := strings.SplitN(name, "-", 2)[0]
			screen := readResumeScreen(t, name)
			line, ok := UsageLimitScreen(driver, screen)
			if ok != (want.line != "") || line != want.line {
				t.Fatalf("UsageLimitScreen(%q) = (%q, %v), want (%q, %v)", driver, line, ok, want.line, want.line != "")
			}
			if !ok {
				return
			}
			for _, part := range want.has {
				if !strings.Contains(line, part) {
					t.Errorf("line %q does not hold %q", line, part)
				}
			}
			assertUsageLimitLineShape(t, line)
			if kind, ok := claudeLimitNewForms[name]; ok {
				if got := ClassifyResumeScreen(driver, screen); got.Kind != kind {
					t.Errorf("ClassifyResumeScreen says %q, want %q", got.Kind, kind)
				}
				return
			}
			switch got := ClassifyResumeScreen(driver, screen); got.Kind {
			case ResumeScreenStopped:
			case ResumeScreenWaiting:
				if !usageLimitFooterLine(driver, screen, line) && !usageLimitRetryingLine(driver, screen, line) {
					t.Errorf("ClassifyResumeScreen says waiting, but line %q is neither a footer block that holds a UsageLimitWaiting sentence nor a limit whose reset time claude's retry status line shows", line)
				}
			default:
				t.Errorf("ClassifyResumeScreen says %q, but a usage limit is a stopped screen, a wait in the footer, or a retry until the limit resets", got.Kind)
			}
		})
	}
	for name := range usageLimitFixtureWants {
		if !seen[name] {
			t.Errorf("usageLimitFixtureWants names %s, which is not in %s", name, dir)
		}
	}
}

func TestUsageLimitScreen_Edges(t *testing.T) {
	session := readResumeScreen(t, "claude-session-limit.txt")
	long := "⏺ You've hit your session limit · resets 3:45pm " + strings.Repeat("x", 400)
	cases := []struct {
		name   string
		driver string
		screen string
		line   string // "" means ok is false
	}{
		{
			name: "claude Opus limit above a status line", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your Opus limit · resets 3:45pm\n\n✻ Worked for 5s · done 3:40 PM", ""),
			line:   "⏺ You've hit your Opus limit · resets 3:45pm",
		},
		{
			name: "claude Sonnet limit as a ⎿ line under the prompt", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n  ⎿  You've hit your Sonnet limit · resets 3:45pm\n\n✻ Worked for 0s · done 3:01 PM", ""),
			line:   "⎿ You've hit your Sonnet limit · resets 3:45pm",
		},
		{
			name: "claude weekly limit whose reset time wrapped onto the next line", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your weekly limit · resets Mon\n  12:00am (Asia/Tokyo)", ""),
			line:   "⏺ You've hit your weekly limit · resets Mon 12:00am (Asia/Tokyo)",
		},
		{
			name: "codex Usage limit reached after ■", driver: "codex",
			screen: codexResumeScreen("■ Usage limit reached. Try again at 3:05 PM.", ""),
			line:   "■ Usage limit reached. Try again at 3:05 PM.",
		},
		{
			name: "codex usage limit after ⚠", driver: "codex",
			screen: codexResumeScreen("⚠ You've hit your usage limit. Try again at 3:05 PM.", ""),
			line:   "⚠ You've hit your usage limit. Try again at 3:05 PM.",
		},
		{
			name: "claude API error is a stop but no usage limit", driver: "claude",
			screen: claudeResumeScreen("❯ say hi\n\n⏺ API Error: Repeated 529 Overloaded errors", ""),
		},
		{
			name: "claude lost connection is a stop but no usage limit", driver: "claude",
			screen: claudeResumeScreen("⏺ Connection lost before a response was produced", ""),
		},
		{
			name: "an API error whose words name a limit is no usage limit", driver: "claude",
			screen: claudeResumeScreen("⏺ API Error: You've hit your session limit · resets 3:45pm", ""),
		},
		{
			name: "claude has no stopped sentence Usage limit reached", driver: "claude",
			screen: claudeResumeScreen("⏺ Usage limit reached · resets 3:45pm", ""),
		},
		{
			name: "codex has no stopped sentence of claude's session limit", driver: "codex",
			screen: codexResumeScreen("■ You've hit your session limit · resets 3:45pm", ""),
		},
		{
			name: "a limit the user quoted in the last prompt", driver: "claude",
			screen: claudeResumeScreen("⏺ Done.\n\n❯ You've hit your weekly limit? Check it.", ""),
		},
		{
			name: "a limit quoted after other words of a reply", driver: "claude",
			screen: claudeResumeScreen("⏺ The banner now reads You've hit your session limit · resets 3:45pm.", ""),
		},
		{
			name: "a limit with no glyph before it", driver: "claude",
			screen: claudeResumeScreen("You've hit your session limit · resets 3:45pm", ""),
		},
		{
			name: "a codex limit after the item glyph", driver: "codex",
			screen: codexResumeScreen("• You've hit your usage limit. Try again at 3:05 PM.", ""),
		},
		{
			name: "a limit above an input box that holds text", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your session limit · resets 3:45pm", " keep going"),
		},
		{
			name: "a limit the CLI waits out on its own", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your Opus limit · resets 3:45pm\n  Continuing shortly · Esc to cancel\n\n✻ Worked for 9s · done 3:44 PM", ""),
		},
		{
			name: "a limit that reset and waits for Enter", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your session limit · resets 3:45pm\n\nYour usage limit has reset\nPress enter to continue", ""),
		},
		{
			name: "an old limit above a later reply", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your session limit · resets 3:45pm\n\n❯ go on\n\n⏺ Done.", ""),
		},
		{name: "unknown driver", driver: "gemini", screen: session},
		{name: "empty driver", driver: "", screen: session},
		{name: "driver names are case-sensitive", driver: "Claude", screen: session},
		{name: "empty screen", driver: "claude", screen: ""},
		{
			// A tab, a carriage return, U+2028, and U+0085 become spaces; an
			// escape, a bell, a NUL, and a DEL are dropped.
			name: "control characters in the limit's line", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your session limit\t·\x1b[0m resets\x07 3:45pm\r(Asia/Tokyo)\x00\xe2\x80\xa8\xc2\x85now\x7f", ""),
			line:   "⏺ You've hit your session limit ·[0m resets 3:45pm (Asia/Tokyo) now",
		},
		{
			name: "a byte that is not UTF-8 in the limit's line", driver: "claude",
			screen: claudeResumeScreen("⏺ You've hit your session limit · resets \xff3:45pm", ""),
			line:   "⏺ You've hit your session limit · resets " + string(utf8.RuneError) + "3:45pm",
		},
		{
			name: "a long limit line is cut to 300 runes", driver: "claude",
			screen: claudeResumeScreen(long, ""),
			line:   string([]rune(long)[:299]) + "…",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			line, ok := UsageLimitScreen(tc.driver, tc.screen)
			if ok != (tc.line != "") || line != tc.line {
				t.Fatalf("UsageLimitScreen(%q) = (%q, %v), want (%q, %v)", tc.driver, line, ok, tc.line, tc.line != "")
			}
			if ok {
				assertUsageLimitLineShape(t, line)
			}
		})
	}
}

// TestUsageLimitScreen_FiveHourLimitUnderThePromptIsAStop (plan
// 2026-11-13-claude-5h-usage-limit, AC4): claude's 5-hour limit as a ⎿ line
// under the prompt is a stop and a usage limit. A space and U+00A0 follow ⎿,
// as on the real screen (claude-5h-limit-continuing.txt, line 8).
func TestUsageLimitScreen_FiveHourLimitUnderThePromptIsAStop(t *testing.T) {
	screen := claudeResumeScreen("❯ go on\n  ⎿ "+string(rune(0x00A0))+"You've hit your 5-hour limit · resets 3:50pm\n     (Asia/Tokyo)\n\n"+
		"✻ Brewed for 0s · done 3:36 PM", "")
	if got := ClassifyResumeScreen("claude", screen); got.Kind != ResumeScreenStopped {
		t.Errorf("ClassifyResumeScreen = %+v, want kind %q", got, ResumeScreenStopped)
	}
	want := "⎿ You've hit your 5-hour limit · resets 3:50pm (Asia/Tokyo)"
	line, ok := UsageLimitScreen("claude", screen)
	if !ok || line != want {
		t.Fatalf("UsageLimitScreen = (%q, %v), want (%q, true)", line, ok, want)
	}
	assertUsageLimitLineShape(t, line)
}

// TestUsageLimitScreen_WaitingForALimitToReset (plan
// 2026-11-13-claude-5h-usage-limit, AC1 and AC3): a wait for a usage limit
// to reset counts only as a marked waiting sentence in the footer below the
// input box: `Continuing shortly` there is a usage limit, and the footer
// block is the line. A wait for an API retry in the footer is none, and so
// is a marked waiting sentence above the input box (a reply's last
// paragraph or a tool output that quotes it), which ClassifyResumeScreen
// still reads as waiting. Once the wait is over, the lower-case line the
// conversation keeps is no usage limit either.
func TestUsageLimitScreen_WaitingForALimitToReset(t *testing.T) {
	cases := []struct {
		name   string
		screen string
		resume ResumeScreenKind // what ClassifyResumeScreen says
		line   string           // "" means ok is false
	}{
		{
			name: "a Continuing shortly wait in the footer is a usage limit",
			screen: claudeFooterScreen("❯ go on\n\n⏺ Usage limit reached · resets 3:50pm\n\n✻ Brewed for 0s · done 3:36 PM",
				"  ⚠ Usage limit reached · limit resets 3:50pm\n    Continuing shortly · Esc to cancel"),
			resume: ResumeScreenWaiting,
			line:   "⚠ Usage limit reached · limit resets 3:50pm Continuing shortly · Esc to cancel 🤖 Haiku 5.5 | ⚡ low",
		},
		{
			// claude prints it above the input box (claude-retrying.txt); in
			// the footer, only the marks decide.
			name:   "a Retrying in wait in the footer is an API retry",
			screen: claudeFooterScreen("❯ go on", "  ✻ Can't reach the API · Retrying in 4s · attempt 13/300"),
			resume: ResumeScreenWaiting,
		},
		{
			name:   "a Waiting for API response wait in the footer is an API retry",
			screen: claudeFooterScreen("❯ go on", "  ✢ Waiting for API response · will retry in 40s · check your network"),
			resume: ResumeScreenWaiting,
		},
		{
			name:   "a reply whose last paragraph quotes the wait above the input box",
			screen: usageLimitQuotedWaitScreen,
			resume: ResumeScreenWaiting,
		},
		{
			name: "a tool output that prints the wait above the input box",
			screen: claudeResumeScreen("❯ show the banner\n\n⏺ Bash(cat banner.txt)\n"+
				"  ⎿  Usage limit reached · limit resets 3:50pm\n     Continuing automatically at 3:50pm · Esc to cancel\n\n"+
				"✻ Worked for 1s · done 3:40 PM", ""),
			resume: ResumeScreenWaiting,
		},
		{
			// The history of claude-5h-limit-continuing.txt above an input box
			// whose footer no longer shows the wait.
			name: "the lower-case continuing automatically at after the wait ended",
			screen: claudeResumeScreen("❯ go on\n  ⎿  You've hit your 5-hour limit · resets 3:50pm\n     (Asia/Tokyo)\n\n"+
				"⏺ Usage limit reached · continuing\n  automatically at 3:50pm · esc to cancel\n\n✻ Brewed for 0s · done 3:36 PM", ""),
			resume: ResumeScreenUnknown,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyResumeScreen("claude", tc.screen); got.Kind != tc.resume {
				t.Errorf("ClassifyResumeScreen = %+v, want kind %q", got, tc.resume)
			}
			line, ok := UsageLimitScreen("claude", tc.screen)
			if ok != (tc.line != "") || line != tc.line {
				t.Fatalf("UsageLimitScreen = (%q, %v), want (%q, %v)", line, ok, tc.line, tc.line != "")
			}
			if ok {
				assertUsageLimitLineShape(t, line)
			}
		})
	}
}

// usageLimitIssue353Reset is the reset time of the weekly limit on the
// screen of issue #353, which its retry status line also shows.
const usageLimitIssue353Reset = "Nov 21 at 3pm"

// usageLimitRetryStatus is claude's retry status line as the screen of issue
// #353 shows it, wrapped by a narrow pane into two columns whose words come
// in turn, with reset in its parentheses.
func usageLimitRetryStatus(reset string) string {
	return "✻\nWeekly    · Retrying in 29m (" + reset + ") · attempt\nli…      1/55"
}

// usageLimitMonitorLimit is the block of a tool call whose output is
// claude's weekly limit with reset as its reset time, its time zone wrapped
// onto the next line, as on the screen of issue #353.
func usageLimitMonitorLimit(reset string) string {
	return "⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your weekly limit · resets " + reset + "\n     (Asia/Tokyo)"
}

// usageLimitIssue353Line is the line UsageLimitScreen returns for the limit
// of usageLimitMonitorLimit(usageLimitIssue353Reset).
const usageLimitIssue353Line = "⎿ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)"

// TestUsageLimitScreen_Issue353RetryWaitIsAUsageLimit (plan
// docs/plans/archive/2026-11-20-watch-usage-limit-retry.md, AC1): the screen
// of issue #353, a claude seat that retries inside its turn until its weekly
// limit resets, is a usage limit. ClassifyResumeScreen reads it as waiting on
// the retry status line, the footer holds no wait for a limit, and the line
// is the limit of the turn with its reset time and time zone.
func TestUsageLimitScreen_Issue353RetryWaitIsAUsageLimit(t *testing.T) {
	screen := readResumeScreen(t, "claude-weekly-limit-retrying.txt")
	if got := ClassifyResumeScreen("claude", screen); got.Kind != ResumeScreenWaiting {
		t.Fatalf("ClassifyResumeScreen = %+v, want kind %q", got, ResumeScreenWaiting)
	}
	table := resumeScreenSentences["claude"]
	if block, found := usageLimitWaitingFooter("claude", screen, table); found {
		t.Fatalf("the footer holds a wait for a limit (%q); the fixture must test the retry wait", block)
	}
	line, ok := UsageLimitScreen("claude", screen)
	if !ok || line != usageLimitIssue353Line {
		t.Fatalf("UsageLimitScreen = (%q, %v), want (%q, true)", line, ok, usageLimitIssue353Line)
	}
	if want := "You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)"; !strings.Contains(line, want) {
		t.Errorf("line %q does not hold %q", line, want)
	}
	assertUsageLimitLineShape(t, line)
}

// TestUsageLimitScreen_Issue373LimitUnderAMonitorNoticeIsAStop (plan
// 2026-11-22-resume-limit-later-line, AC1, AC2, and AC4): the weekly limit
// of issue #353 under its Monitor notice, with a turn-end status line below
// it and no retry line, is a stop by step 4 (c2) of the screen model, so the
// first way of UsageLimitScreen reads it. The third way alone still reads no
// limit there: it needs claude's retry status line as the last block (plan
// docs/plans/archive/2026-11-20-watch-usage-limit-retry.md, AC4).
func TestUsageLimitScreen_Issue373LimitUnderAMonitorNoticeIsAStop(t *testing.T) {
	screen := readResumeScreen(t, "claude-weekly-limit-after-monitor.txt")
	if got := ClassifyResumeScreen("claude", screen); got.Kind != ResumeScreenStopped {
		t.Fatalf("ClassifyResumeScreen = %+v, want kind %q", got, ResumeScreenStopped)
	}
	if text, found := usageLimitRetryingTurn("claude", screen, resumeScreenSentences["claude"]); found {
		t.Errorf("usageLimitRetryingTurn = (%q, true), want false: the screen has no retry line", text)
	}
	line, ok := UsageLimitScreen("claude", screen)
	if !ok || line != usageLimitIssue353Line {
		t.Fatalf("UsageLimitScreen = (%q, %v), want (%q, true)", line, ok, usageLimitIssue353Line)
	}
	assertUsageLimitLineShape(t, line)
}

// TestUsageLimitScreen_RetryWaitShapes (plan
// docs/plans/archive/2026-11-20-watch-usage-limit-retry.md, AC1 and AC4):
// the third way of UsageLimitScreen reads a limit of the current turn, after
// a glyph and white space, whose reset time claude's retry status line, the
// last block above the input box, shows in parentheses. A limit that is
// wrapped, after ⏺, after U+00A0, or with extra spaces around its reset time
// counts, so does a status line that starts with ✶ instead of ✻, the turn's
// last limit with that time is the line, and the line is cut at 300 runes. A
// retry with no limit in the turn, a limit of an earlier turn, a limit with
// no glyph right before it, a retry whose time differs or that shows none, a
// codex screen, and a last block that is a reply, or a later paragraph of
// one, quoting the limit and the retry do not count; a screen the first two
// ways read keeps their answer.
func TestUsageLimitScreen_RetryWaitShapes(t *testing.T) {
	const reset = usageLimitIssue353Reset
	retry := usageLimitRetryStatus(reset)
	long := "⎿  You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo) " + strings.Repeat("x", 400)
	// quote is the two lines of issue #353 as a reply quotes them, indented
	// under the reply's ⏺.
	quote := "  ⎿  You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)\n" +
		"  ✻ Weekly li… · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55"
	cases := []struct {
		name   string
		driver string
		screen string
		resume ResumeScreenKind // what ClassifyResumeScreen says
		line   string           // "" means ok is false
	}{
		// The limits the third way reads.
		{
			name: "the limit and the retry with no prompt on the screen", driver: "claude",
			screen: claudeResumeScreen(usageLimitMonitorLimit(reset)+"\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			name: "a limit sentence wrapped across two lines", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your\n     weekly limit · resets Nov 21 at 3pm\n     (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			name: "a limit after ⏺ instead of ⎿", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: "⏺ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)",
		},
		{
			name: "U+00A0 alone after the glyph", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿"+string(rune(0x00A0))+"You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			// The time is trimmed: runs of spaces inside a line stay in a
			// block's text.
			name: "extra spaces around the reset time", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your weekly limit · resets  Nov 21 at 3pm  (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			name: "of two limits in the turn, the one whose reset the retry shows", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ You've hit your Opus limit · resets Nov 21 at 3pm (Asia/Tokyo)\n\n"+
				usageLimitMonitorLimit("Nov 28 at 9am")+"\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: "⏺ You've hit your Opus limit · resets Nov 21 at 3pm (Asia/Tokyo)",
		},
		{
			name: "of two limits whose reset the retry shows, the last", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ You've hit your Opus limit · resets Nov 21 at 3pm (Asia/Tokyo)\n\n"+
				usageLimitMonitorLimit(reset)+"\n\n"+retry, ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			// The line runs from the glyph to the block's end, so it holds the
			// second limit of the block too.
			name: "of two limits in one block, the first, to the block's end", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your Opus limit · resets Nov 21 at 3pm (Asia/Tokyo)\n"+
				"  ⎿  You've hit your weekly limit · resets Nov 28 at 9am (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
			line:   "⎿ You've hit your Opus limit · resets Nov 21 at 3pm (Asia/Tokyo) ⎿ You've hit your weekly limit · resets Nov 28 at 9am (Asia/Tokyo)",
		},
		{
			name: "a retry status line that starts with another of claude's status symbols", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n✶ Weekly li… · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", ""),
			resume: ResumeScreenWaiting, line: usageLimitIssue353Line,
		},
		{
			name: "a long block is cut to 300 runes", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  "+long+"\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
			line:   string([]rune(usageLimitIssue353Line + " " + strings.Repeat("x", 400))[:299]) + "…",
		},
		{
			// The second way comes first: the footer block is the line.
			name: "a wait for the limit in the footer comes before the retry", driver: "claude",
			screen: claudeFooterScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n"+retry,
				"  ⚠ Usage limit reached · limit resets 3:50pm\n    Continuing shortly · Esc to cancel"),
			resume: ResumeScreenWaiting,
			line:   "⚠ Usage limit reached · limit resets 3:50pm Continuing shortly · Esc to cancel 🤖 Haiku 5.5 | ⚡ low",
		},

		// AC4: the screens that are no usage limit.
		{
			name: "an API retry status line alone", driver: "claude",
			screen: claudeResumeScreen("❯ say hi\n\n✻ Can't reach the… · Retrying in 4s · attempt 13/300", ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit only before the last prompt, with a retry that shows its reset time", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n❯ go on again\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit in the middle of a reply line with no glyph right before it", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ The banner said You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo) an hour ago.\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit with no white space after its glyph", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo)\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
		},
		{
			// The first way reads this one since issue #373: the limit is the
			// last ⎿ line of the Monitor notice, a stop by step 4 (c2) of the
			// screen model. The third way still reads no limit here, as it
			// needs a retry line
			// (TestUsageLimitScreen_Issue373LimitUnderAMonitorNoticeIsAStop).
			name: "a limit in the turn above a turn-end status line, with no retry", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n✻ Worked for 2s · done 3:40 PM", ""),
			resume: ResumeScreenStopped, line: usageLimitIssue353Line,
		},
		{
			// The first way reads this one: the limit is the stop.
			name: "a limit in the turn that is the stop, with no retry", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n  ⎿  You've hit your weekly limit · resets Nov 21 at 3pm\n     (Asia/Tokyo)\n\n✻ Worked for 0s · done 3:01 PM", ""),
			resume: ResumeScreenStopped, line: usageLimitIssue353Line,
		},
		{
			name: "a limit in the turn and a wait for an API response with no Retrying in", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n✢ Waiting for API response · attempt 2/55 (Nov 21 at 3pm)", ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit in the turn and a retry with no attempt", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n✻ Weekly li… · Retrying in 29m (Nov 21 at 3pm)", ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a tool output that prints the limit, then a network retry with no time", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Bash(cat banner.txt)\n  ⎿  You've hit your weekly limit · resets Nov 21 at 3pm\n\n"+
				"✻ Can't reach the… · Retrying in 4s · attempt 2/55", ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a retry whose time differs from the limit's reset", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n"+usageLimitRetryStatus("Nov 22 at 3pm"), ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "no prompt on the screen and a retry whose time differs", driver: "claude",
			screen: claudeResumeScreen(usageLimitMonitorLimit(reset)+"\n\n"+usageLimitRetryStatus("Nov 21 at 4pm"), ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit with no reset time", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your weekly limit\n\n"+retry, ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a limit whose reset time is empty", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n⏺ Monitor \"...\" stream ended\n  ⎿  You've hit your weekly limit · resets  (Asia/Tokyo)\n\n"+
				"✻ Retrying in 29m () · attempt 1/55", ""),
			resume: ResumeScreenWaiting,
		},
		{
			// ClassifyResumeScreen reads the retry, the candidate below the
			// turn-end line, as waiting; the retry is not the last block.
			name: "a retry above a turn-end status line", driver: "claude",
			screen: claudeResumeScreen("❯ go on\n\n"+usageLimitMonitorLimit(reset)+"\n\n"+retry+"\n\n✻ Worked for 2s · done 3:40 PM", ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "nothing above the input box and a wait in the footer", driver: "claude",
			screen: claudeFooterScreen("", "  ✢ Waiting for API response · will retry in 40s · attempt 2/55"),
			resume: ResumeScreenWaiting,
		},
		{
			// Without the claude-only rule, codex's ■ and its limit sentence
			// with the same reset time would count.
			name: "a codex limit and a retry that shows its reset time", driver: "codex",
			screen: codexResumeScreen("■ You've hit your usage limit · resets Nov 21 at 3pm (UTC)\n\n"+
				"• Retrying in 29m (Nov 21 at 3pm) · attempt 1/55 · waiting to retry", ""),
			resume: ResumeScreenWaiting,
		},

		// The last block is a reply that quotes the two lines of issue #353,
		// with no turn-end line under it. ClassifyResumeScreen reads each as
		// waiting on the quoted `Retrying in`, and the quoted limit holds the
		// time the quoted retry shows, so only the status line's start keeps
		// them out.
		{
			name: "a reply that ends its turn quoting the limit and the retry", driver: "claude",
			screen: claudeResumeScreen("❯ what did the seat show?\n\n⏺ The seat showed:\n"+quote, ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a later paragraph of a reply that is the quote, from its ⎿", driver: "claude",
			screen: claudeResumeScreen("❯ what did the seat show?\n\n⏺ The seat showed:\n\n"+quote, ""),
			resume: ResumeScreenWaiting,
		},
		{
			name: "a later paragraph of a reply that starts with a word and holds the quote", driver: "claude",
			screen: claudeResumeScreen("❯ what did the seat show?\n\n⏺ The seat stopped.\n\n  Its pane read\n"+quote, ""),
			resume: ResumeScreenWaiting,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClassifyResumeScreen(tc.driver, tc.screen); got.Kind != tc.resume {
				t.Errorf("ClassifyResumeScreen = %+v, want kind %q", got, tc.resume)
			}
			line, ok := UsageLimitScreen(tc.driver, tc.screen)
			if ok != (tc.line != "") || line != tc.line {
				t.Fatalf("UsageLimitScreen = (%q, %v), want (%q, %v)", line, ok, tc.line, tc.line != "")
			}
			if ok {
				assertUsageLimitLineShape(t, line)
			}
		})
	}
}

// TestUsageLimitScreen_ClaudeStatusLineStart: claudeStatusLineStart, the
// check of the third way that the last block above the input box is
// claude's status line, takes a block's text that starts with one of
// claude's seven status symbols, then white space or the end: the retry line
// of issue #353 as its block reads (its first line a lone ✻), and the retry
// line of evidence 2026-11-07 section 3. A reply's ⏺, a quoted ⎿, a word, a
// prompt, codex's •, and a symbol with a word right after it do not count.
func TestUsageLimitScreen_ClaudeStatusLineStart(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"✻ Weekly    · Retrying in 29m (Nov 21 at 3pm) · attempt li…      1/55", true},
		{"✻ Can't reach the… · Retrying in 4s · attempt 13/300", true},
		{"✻", true},
		{"* Retrying in 4s", true},
		{"· Retrying in 4s", true},
		{"✢ Retrying in 4s", true},
		{"✳ Retrying in 4s", true},
		{"✶ Retrying in 4s", true},
		{"✽ Retrying in 4s", true},
		{"✻" + string(rune(0x00A0)) + "Retrying in 4s", true},
		{"", false},
		{"⏺ The seat showed: ✻ Weekly li… · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", false},
		{"⎿ You've hit your weekly limit · resets Nov 21 at 3pm (Asia/Tokyo) ✻ Weekly li… · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", false},
		{"Its pane read ✻ Weekly li… · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", false},
		{"❯ ✻ Retrying in 4s", false},
		{"• Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", false},
		{"✻Weekly · Retrying in 29m (Nov 21 at 3pm) · attempt 1/55", false},
	} {
		if got := claudeStatusLineStart(tc.text); got != tc.want {
			t.Errorf("claudeStatusLineStart(%q) = %v, want %v", tc.text, got, tc.want)
		}
	}
}

// TestUsageLimitSentences_AreStoppedSentences ties the usage limit marks to
// the stopped sentences (plan D5): each mark is the text of exactly one
// stopped sentence of its driver, the marks are the limit sentences of the
// plan and no others (the network errors are not marked), and a stopped
// sentence that names a limit is marked.
func TestUsageLimitSentences_AreStoppedSentences(t *testing.T) {
	want := map[string][]string{
		"claude": {"You've hit your session limit", "You've hit your weekly limit", "You've hit your 5-hour limit", "You've hit your Opus limit", "You've hit your Sonnet limit"},
		"codex":  {"You've hit your usage limit", "Usage limit reached"},
	}
	if len(resumeScreenSentences) != len(want) {
		t.Errorf("sentence tables for %d drivers, want marks for %d", len(resumeScreenSentences), len(want))
	}
	for driver, table := range resumeScreenSentences {
		stopped := make([]string, 0, len(table.Stopped))
		for _, s := range table.Stopped {
			stopped = append(stopped, s.Text)
		}
		for i, mark := range table.UsageLimit {
			if n := countString(stopped, mark); n != 1 {
				t.Errorf("driver %q: usage limit mark %q is the text of %d stopped sentences, want 1", driver, mark, n)
			}
			if slices.Contains(table.UsageLimit[:i], mark) {
				t.Errorf("driver %q: usage limit mark %q is listed twice", driver, mark)
			}
		}
		if !slices.Equal(table.UsageLimit, want[driver]) {
			t.Errorf("driver %q: usage limit marks = %q, want %q", driver, table.UsageLimit, want[driver])
		}
		for _, s := range stopped {
			if strings.Contains(strings.ToLower(s), "limit") && !slices.Contains(table.UsageLimit, s) {
				t.Errorf("driver %q: stopped sentence %q names a limit but is not marked in UsageLimit", driver, s)
			}
		}
	}
}

// TestUsageLimitWaitingSentences_AreWaitingSentences ties the marks of a
// wait for a usage limit to reset to the waiting sentences (plan
// 2026-11-13-claude-5h-usage-limit, D2 and AC5): each mark is the text of
// exactly one waiting sentence of its driver, and the marks are claude's two
// waits for a limit to reset and no others. The waits for an API retry
// (`Retrying in`, `Waiting for API response`) and codex's waits for the
// network are not marked.
func TestUsageLimitWaitingSentences_AreWaitingSentences(t *testing.T) {
	want := map[string][]string{
		"claude": {"Continuing automatically at", "Continuing shortly"},
		"codex":  nil,
	}
	if len(resumeScreenSentences) != len(want) {
		t.Errorf("sentence tables for %d drivers, want marks for %d", len(resumeScreenSentences), len(want))
	}
	for driver, table := range resumeScreenSentences {
		waiting := make([]string, 0, len(table.Waiting))
		for _, s := range table.Waiting {
			waiting = append(waiting, s.Text)
		}
		for i, mark := range table.UsageLimitWaiting {
			if n := countString(waiting, mark); n != 1 {
				t.Errorf("driver %q: usage limit waiting mark %q is the text of %d waiting sentences, want 1", driver, mark, n)
			}
			if slices.Contains(table.UsageLimitWaiting[:i], mark) {
				t.Errorf("driver %q: usage limit waiting mark %q is listed twice", driver, mark)
			}
		}
		if !slices.Equal(table.UsageLimitWaiting, want[driver]) {
			t.Errorf("driver %q: usage limit waiting marks = %q, want %q", driver, table.UsageLimitWaiting, want[driver])
		}
	}
}

// TestUsageLimitScreen_EachStoppedSentence: every stopped sentence of each
// driver, after each of the driver's glyphs, makes a stopped screen, and
// UsageLimitScreen is true for it exactly when the sentence is marked.
func TestUsageLimitScreen_EachStoppedSentence(t *testing.T) {
	screens := map[string]func(above string) string{
		"claude": func(above string) string { return claudeResumeScreen(above, "") },
		"codex":  func(above string) string { return codexResumeScreen(above, "") },
	}
	for driver, table := range resumeScreenSentences {
		build, ok := screens[driver]
		if !ok {
			t.Errorf("no screen builder for driver %q", driver)
			continue
		}
		for _, s := range table.Stopped {
			for _, glyph := range table.StopGlyphs {
				block := glyph + " " + s.Text + " · resets 3:45pm"
				screen := build(block)
				if got := ClassifyResumeScreen(driver, screen); got.Kind != ResumeScreenStopped {
					t.Fatalf("driver %q: ClassifyResumeScreen(%q) = %q, want stopped", driver, block, got.Kind)
				}
				marked := slices.Contains(table.UsageLimit, s.Text)
				line, ok := UsageLimitScreen(driver, screen)
				if ok != marked {
					t.Errorf("driver %q: UsageLimitScreen(%q) = %v, want %v (marked)", driver, block, ok, marked)
				}
				if ok && line != block {
					t.Errorf("driver %q: line = %q, want %q", driver, line, block)
				}
			}
		}
	}
}

func TestUsageLimitLine(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{name: "empty", text: "", want: ""},
		{name: "white space only", text: " \t \r ", want: ""},
		{name: "runs of white space become one space", text: "  a \t\t b  ", want: "a b"},
		{name: "300 runes stay whole", text: strings.Repeat("a", 300), want: strings.Repeat("a", 300)},
		{name: "301 runes are cut to 299 and …", text: strings.Repeat("a", 301), want: strings.Repeat("a", 299) + "…"},
		{name: "the cut counts runes, not bytes", text: strings.Repeat("あ", 301), want: strings.Repeat("あ", 299) + "…"},
		{name: "no space before …", text: strings.Repeat("a", 298) + " bbbb", want: strings.Repeat("a", 298) + "…"},
		{name: "control characters are dropped", text: "a\x1bb\x00c\x7fd\xc2\x9be", want: "abcde"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := usageLimitLine(tc.text); got != tc.want {
				t.Errorf("usageLimitLine(%q) = %q, want %q", tc.text, got, tc.want)
			}
		})
	}
}
