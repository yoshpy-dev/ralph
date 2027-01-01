package org

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of the screens of Claude Code 2.1.357 and 2.1.358 (plan
// docs/plans/active/2027-01-01-resume-new-screen.md, AC1, AC3, and AC4; issue
// #389). The fixtures are the screens of
// docs/evidence/claude-error-screens-probe-2027-01-01.md, read from a pane as
// text (testdata/resume/<name>.txt) and, right after it, with their styles
// (testdata/resume/ansi/<name>.ansi). The banner, which shows the working
// directory, is cut from the claude-retrying- ones; the rest is as read.

// claudeErrorHint is what Claude Code 2.1.357 and later show in the empty
// input box after an API error.
const claudeErrorHint = "Send a message to try again"

// readResumeScreenANSI reads the styled pair of the fixture name, a .txt file.
func readResumeScreenANSI(t *testing.T, name string) string {
	t.Helper()
	return readResumeScreen(t, filepath.Join("ansi", strings.TrimSuffix(name, ".txt")+".ansi"))
}

// claudeWithoutErrorHint is screen with the input box that holds
// claudeErrorHint empty.
func claudeWithoutErrorHint(t *testing.T, screen string) string {
	t.Helper()
	box := "\n❯\u00a0" + claudeErrorHint + "\n"
	if strings.Count(screen, box) != 1 {
		t.Fatalf("the screen has %d input boxes with the hint; want one", strings.Count(screen, box))
	}
	return strings.Replace(screen, box, "\n❯\n", 1)
}

// TestResumeScreenFixtures_ANSIPairs: each styled read of testdata/resume/ansi
// shows the same screen as the .txt fixture of its name.
func TestResumeScreenFixtures_ANSIPairs(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("testdata", "resume", "ansi"))
	if err != nil {
		t.Fatal(err)
	}
	pairs := 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".ansi")
		if !ok {
			continue
		}
		pairs++
		var lines []string
		for _, l := range sendStyledLines(readResumeScreenANSI(t, name)) {
			lines = append(lines, l.text())
		}
		if got, want := strings.Join(lines, "\n"), sendScreenComparable(readResumeScreen(t, name+".txt")); got != want {
			t.Errorf("%s.ansi without its styles:\n%s\nwant the screen of %s.txt:\n%s", name, got, name, want)
		}
	}
	if pairs == 0 {
		t.Fatal("no .ansi fixture: nothing to check")
	}
}

const (
	claudeErrorDroppedLine = "∷ API Error: Connection dropped (ECONNRESET). Check the gateway set in ANTHROPIC_BASE_URL, then try again."
	claudeError529Line     = "∷ API Error: 529 mock overloaded_error. This is a server-side issue, usually temporary — try again in a moment. If it persists, check your inference gateway (127.0.0.1:18389)."
	claudeError400Line     = "∷ API Error: 400 mock invalid_request_error"
)

// TestClassifyResumeScreen_ErrorMark: an API error after the ∷ that Claude
// Code 2.1.357 and later draw at the first column is a stop, also right under
// its prompt line. A ∷ of any other line is not: one a reply, a prompt, or a
// tool's output quotes is indented.
func TestClassifyResumeScreen_ErrorMark(t *testing.T) {
	stopped := func(line string) ResumeScreen { return ResumeScreen{Kind: ResumeScreenStopped, Line: line} }
	noStop := resumeUnknown(resumeReasonNoStop)
	for _, file := range []string{"claude-error-dropped-2.1.357.txt", "claude-error-529-2.1.358.txt"} {
		if got := ClassifyResumeScreen("claude", readResumeScreen(t, file)); got != resumeUnknown(resumeReasonInputHasText) {
			t.Errorf("%s, read as text: %+v; want unknown (%s)", file, got, resumeReasonInputHasText)
		}
	}
	for _, tt := range []struct {
		name   string
		screen string
		want   ResumeScreen
	}{
		{"a dropped connection, 2.1.357", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-dropped-2.1.357.txt")), stopped(claudeErrorDroppedLine)},
		{"a dropped connection, 2.1.358", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-dropped-2.1.358.txt")), stopped(claudeErrorDroppedLine)},
		{"529, 2.1.357", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-529-2.1.357.txt")), stopped(claudeError529Line)},
		{"529, 2.1.358", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-529-2.1.358.txt")), stopped(claudeError529Line)},
		// A notice at the right edge, right above the input box, joins the error.
		{"after a tool, 2.1.357", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-after-tool-2.1.357.txt")), stopped(claudeErrorDroppedLine + " automatic continue cancelled")},
		{"after a tool, 2.1.358", claudeWithoutErrorHint(t, readResumeScreen(t, "claude-error-after-tool-2.1.358.txt")), stopped(claudeErrorDroppedLine + " automatic continue cancelled")},
		{"400 and no hint, 2.1.357", readResumeScreen(t, "claude-error-400-2.1.357.txt"), stopped(claudeError400Line)},
		{"400 and no hint, 2.1.358", readResumeScreen(t, "claude-error-400-2.1.358.txt"), stopped(claudeError400Line)},
		// The screen of docs/evidence/claude-agents-state-probe-2026-12-31.md.
		{"right under the prompt, with no blank line", claudeTightResumeScreen("❯ say hi\n∷ API Error: Connection refused — a firewall\n  or proxy may be blocking it (ECONNREFUSED)"),
			stopped("∷ API Error: Connection refused — a firewall or proxy may be blocking it (ECONNREFUSED)")},
		{"below the summary line of a tool call", claudeResumeScreen("❯ run echo\n\n  Ran 1 shell command\n\n∷ API Error: Connection refused", ""),
			stopped("∷ API Error: Connection refused")},
		{"a limit under a notice after ∷", claudeResumeScreen("∷ Background command \"wait\" failed\n  ⎿  You've hit your weekly limit · resets 3pm", ""),
			stopped("⎿  You've hit your weekly limit · resets 3pm")},

		{"a reply's last paragraph quotes the error", readResumeScreen(t, "claude-reply-quotes-error-line.txt"), noStop},
		{"a prompt quotes the error", claudeResumeScreen("❯ the seat showed this:\n  ∷ API Error: Connection refused", ""), resumeUnknown(resumeReasonPromptLast)},
		{"a tool's output, set apart by a blank line, quotes the error", claudeResumeScreen("⏺ Bash(cat seat.log)\n  ⎿  the seat's screen:\n\n     ∷ API Error: Connection refused", ""), noStop},
		{"a quoted notice and limit after ∷", claudeResumeScreen("⏺ The seat showed:\n\n  ∷ Background command \"wait\" failed\n    ⎿  You've hit your weekly limit · resets 3pm", ""), noStop},
		{"no space after ∷", claudeResumeScreen("❯ say hi\n\n∷API Error: Connection refused", ""), noStop},
		{"another line of the CLI after ∷", claudeResumeScreen("❯ say hi\n\n∷ Automatic continue cancelled ·\n  /rate-limit-options to wait again", ""), noStop},
		{"an old error above a reply", claudeResumeScreen("❯ say hi\n\n∷ API Error: Connection refused\n\n❯ say hi\n\n⏺ Hi.", ""), noStop},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := ClassifyResumeScreen("claude", tt.screen); got != tt.want {
				t.Errorf("ClassifyResumeScreen = %+v\nwant %+v", got, tt.want)
			}
		})
	}
	// An indented ∷ changes nothing of what the limit's own tool call says.
	const limit = "⏺ Bash(cat seat.log)\n  ⎿  the log:\n     ∷ Background work\n  ⎿  You've hit your weekly limit · resets 3pm"
	if got, want := ClassifyResumeScreen("claude", claudeResumeScreen(limit, "")), stopped("⎿  You've hit your weekly limit · resets 3pm"); got != want {
		t.Errorf("an indented ∷ between a tool call and its limit: %+v, want %+v", got, want)
	}
	if got := ClassifyResumeScreen("codex", codexResumeScreen("∷ Usage limit reached", "")); got != noStop {
		t.Errorf("codex: %+v, want %+v", got, noStop)
	}
}

// TestUsageLimitScreen_QuotedErrorMark: a reply of a turn that retries quotes
// a limit after ∷ that resets when the retry line says: no limit of the turn.
// The same screen with the limit under a tool call is one.
func TestUsageLimitScreen_QuotedErrorMark(t *testing.T) {
	for limit, want := range map[string]bool{
		"⏺ The seat showed:\n  ∷ You've hit your weekly limit · resets " + usageLimitIssue353Reset + "\n  (Asia/Tokyo)": false,
		usageLimitMonitorLimit(usageLimitIssue353Reset):                                                                 true,
	} {
		screen := claudeResumeScreen("❯ go on\n\n"+limit+"\n\n"+usageLimitRetryStatus(usageLimitIssue353Reset), "")
		if line, got := UsageLimitScreen("claude", screen); got != want {
			t.Errorf("UsageLimitScreen = (%q, %t), want %t, of:\n%s", line, got, want, screen)
		}
	}
}

// claudeRetryingFixtures are the turns that retry, with the retry line as
// one.
var claudeRetryingFixtures = map[string]string{
	"claude-retrying-network-2.1.357.txt":         "✻ Connection dropped (ECONNRESET) · retrying in 4s · attempt 4/6",
	"claude-retrying-network-2.1.358.txt":         "✻ Connection dropped (ECONNRESET) · retrying in 4s · attempt 4/6",
	"claude-retrying-5h-limit.txt":                "✻ 5-hour limit reached · retrying in 7s (7:27pm) · attempt 1/6 ◐ medium · /effort",
	"claude-retrying-weekly-limit.txt":            "✻ Weekly limit reached · retrying in 7s (Jan 6 at 5:27pm) · attempt 1/6 ◐ medium · /effort",
	"claude-retrying-weekly-limit-after-tool.txt": "✻ Weekly limit reached · retrying in 11s (Jan 6 at 5:19pm) · attempt 1/3",
}

// TestClaudeRetryLine: the retry line of Claude Code 2.1.357 and later is a
// wait for resume and a running turn for send, also when the pane is too
// narrow for the footer's `esc to interrupt`.
func TestClaudeRetryLine(t *testing.T) {
	for file, line := range claudeRetryingFixtures {
		screen := readResumeScreen(t, file)
		const interrupt = " · esc to interrupt"
		if strings.Count(screen, interrupt) != 1 {
			t.Fatalf("%s holds %q %d times; want once", file, interrupt, strings.Count(screen, interrupt))
		}
		mustRetry(t, file, screen, line)
		mustRetry(t, file+" with a cut footer", strings.Replace(screen, interrupt, "", 1), line)
	}
	// In two columns, as the screen of issue #353.
	mustRetry(t, "two columns", claudeResumeScreen("❯ say hi\n\n✻\nWeekly    · retrying in 29m (Jan 6 at 5pm) · attempt\nli…      1/55", ""),
		"✻ Weekly    · retrying in 29m (Jan 6 at 5pm) · attempt li…      1/55")
}

func mustRetry(t *testing.T, name, screen, line string) {
	t.Helper()
	assertResumeScreen(t, ClassifyResumeScreen("claude", screen), ResumeScreenWaiting, line, resumeReasonWaiting)
	if got, want := ClassifySendScreen("claude", screen), (SendScreen{SendScreenBusy, sendScreenReasonWaiting, line}); got != want {
		t.Errorf("%s: ClassifySendScreen = %+v, want %+v", name, got, want)
	}
	if s, typeable := sendTypeableScreen(screen); typeable {
		t.Errorf("%s: sendTypeableScreen = %+v, typeable; want not", name, s)
	}
	if t.Failed() {
		t.Fatalf("%s: the screen was:\n%s", name, screen)
	}
}

// TestClaudeRetryLine_OnlyTheStatusLine: words that say the same elsewhere on
// the screen change neither judgement.
func TestClaudeRetryLine_OnlyTheStatusLine(t *testing.T) {
	const retry = "✻ Connection dropped · retrying in 4s · attempt 4/6"
	turnEnd := SendScreen{SendScreenIdle, sendScreenReasonTurnEnded, typeableTurnEnd}
	noTurnEnd := func(line string) SendScreen {
		return SendScreen{SendScreenUnknown, sendScreenReasonNoTurnEnd, line}
	}
	for _, tt := range []struct {
		name, above string
		send        SendScreen
	}{
		{"a reply", "⏺ The client is retrying in 4s, attempt 4 of 6.\n\n" + typeableTurnEnd, turnEnd},
		{"a short turn's reply", "⏺ The client is retrying in 4s, attempt 4 of 6.", noTurnEnd("⏺ The client is retrying in 4s, attempt 4 of 6.")},
		{"a short turn's reply that quotes the line", "⏺ The seat showed:\n\n  " + retry, noTurnEnd(retry)},
		{"the line above the last block", retry + "\n\n⏺ Hi.\n\n" + typeableTurnEnd, turnEnd},
		{"a status line with no attempt", "✻ The client is retrying in 4s", noTurnEnd("✻ The client is retrying in 4s")},
		{"a status line with no time", "✻ The second attempt is running", noTurnEnd("✻ The second attempt is running")},
		{"a symbol with no space", "✻Connection dropped · retrying in 4s · attempt 4/6", noTurnEnd("✻Connection dropped · retrying in 4s · attempt 4/6")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			screen := claudeResumeScreen("❯ say hi\n\n"+tt.above, "")
			assertResumeScreen(t, ClassifyResumeScreen("claude", screen), ResumeScreenUnknown, "", resumeReasonNoStop)
			if got := ClassifySendScreen("claude", screen); got != tt.send {
				t.Errorf("ClassifySendScreen = %+v, want %+v", got, tt.send)
			}
			if s, typeable := sendTypeableScreen(screen); !typeable {
				t.Errorf("sendTypeableScreen = %+v, not typeable; want typeable", s)
			}
		})
	}
	prompt := claudeResumeScreen("❯ "+retry, "")
	assertResumeScreen(t, ClassifyResumeScreen("claude", prompt), ResumeScreenUnknown, "", resumeReasonPromptLast)
	codex := codexResumeScreen("› say hi\n\n· Connection dropped · retrying in 4s · attempt 4/6", "")
	if got := ClassifyResumeScreen("codex", codex); got.Kind != ResumeScreenUnknown {
		t.Errorf("codex: ClassifyResumeScreen = %+v, want unknown", got)
	}
	if got := ClassifySendScreen("codex", codex); got.Kind != SendScreenUnknown {
		t.Errorf("codex: ClassifySendScreen = %+v, want unknown", got)
	}
}

// TestOrgResume_RetryLine_Waits: resume types nothing into a seat whose turn
// retries, though herdr reports it idle.
func TestOrgResume_RetryLine_Waits(t *testing.T) {
	for file, line := range claudeRetryingFixtures {
		t.Run(file, func(t *testing.T) {
			o, h := resumeTestOrg(t)
			name := seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1")
			h.setStatus(name, "idle")
			h.setScreens("pane-1", readResumeScreen(t, file))
			res := o.Resume(ResumeParams{})
			if len(res.Errs) != 0 || len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeWaiting || res.Targets[0].Line != line {
				t.Fatalf("Resume = %+v; want one target waiting on %q", res, line)
			}
			if got := resumeSends(h.calls()); len(got) != 0 {
				t.Errorf("sends = %q; want none", got)
			}
		})
	}
}
