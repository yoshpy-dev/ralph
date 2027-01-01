package org

import (
	"strings"
	"testing"
)

// The tests of the typeable screen (send_typeable.go; plan
// docs/plans/active/2026-12-31-seat-claude-state.md, AC4 and AC5).

const (
	// typeableTurnEnd is the turn-end line of claude-idle-after-reply.txt.
	typeableTurnEnd = "✻ Cooked for 3s · done 6:09 PM"
	typeableDim     = "\x1b[0m\x1b[2m"
	typeableReset   = "\x1b[0m"
)

// typeableIdle is claude-idle-after-reply.txt, a seat waiting for input,
// whose turn-end line is replaced with lastBlock and whose empty input box
// holds input, with its styles, after the marker and the no-break space
// Claude Code puts there.
func typeableIdle(t *testing.T, lastBlock, input string) string {
	t.Helper()
	screen := readResumeScreen(t, "claude-idle-after-reply.txt")
	for old, new := range map[string]string{
		"\n" + typeableTurnEnd + "\n": "\n" + lastBlock + "\n",
		"\n❯\n":                       "\n❯\u00a0" + input + "\n",
	} {
		if strings.Count(screen, old) != 1 {
			t.Fatalf("fixture has %d of %q; want one", strings.Count(screen, old), old)
		}
		screen = strings.Replace(screen, old, new, 1)
	}
	return screen
}

// typeableANSI is screen, written with styles, as `herdr pane read --format
// ansi` gives it: CR LF ends its lines, spaces fill some, and the driver
// trimmed the whole.
func typeableANSI(screen string) string {
	lines := strings.Split(screen, "\n")
	for i := range lines {
		if i%2 == 0 {
			lines[i] += "   "
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\r\n"))
}

// typeableText is screen, written with styles, as `herdr pane read --format
// text` gives it.
func typeableText(screen string) string {
	return strings.TrimSpace(sendSGR.ReplaceAllString(screen, ""))
}

// TestSendTypeableScreen: which screens with no suggestion are typeable, and
// what ClassifySendScreen, which is not changed, says of them.
func TestSendTypeableScreen(t *testing.T) {
	banner := readResumeScreen(t, "claude-idle-after-reply.txt")
	banner = strings.Replace(banner[:strings.Index(banner, "❯ say hi")], "\n\n\n", "\n\n", 1) + banner[strings.Index(banner, "────"):]
	for _, tt := range []struct {
		name     string
		screen   string
		typeable bool
		kind     SendScreenKind // the kind sendTypeableScreen returns
		reason   string
	}{
		{"waiting for input", typeableIdle(t, typeableTurnEnd, ""), true, SendScreenIdle, sendScreenReasonTurnEnded},
		{"a fresh session", banner, true, SendScreenIdle, sendScreenReasonFreshSession},
		{"after a short turn", typeableIdle(t, "", ""), true, SendScreenUnknown, sendScreenReasonNoTurnEnd},
		{"after a recap", typeableIdle(t, typeableTurnEnd+"\n\n※ recap: the parser is done…", ""), true, SendScreenUnknown, sendScreenReasonNoTurnEnd},
		{"a draft", typeableIdle(t, typeableTurnEnd, "wait"), false, SendScreenUnknown, sendScreenReasonInputHasText},
		{"a paste placeholder", typeableIdle(t, typeableTurnEnd, "[Pasted text #1 +17 lines]"), false, SendScreenUnknown, sendScreenReasonInputHasText},
		{"a choice", readResumeScreen(t, "claude-folder-trust-unnumbered.txt"), false, SendScreenChoice, sendScreenReasonChoiceDialog},
		{"a running turn", readResumeScreen(t, "claude-working-tool.txt"), false, SendScreenBusy, sendScreenReasonBusyLine},
		{"a request for Enter", readResumeScreen(t, "claude-press-enter.txt"), false, SendScreenUnknown, sendScreenReasonPressEnter},
		{"no input box", "make: *** [all] Error 1", false, SendScreenUnknown, sendScreenReasonNoInputBox},
		{"no screen", "", false, SendScreenUnknown, sendScreenReasonNoInputBox},
		{"a prompt last", readResumeScreen(t, "claude-prompt-quotes-limit-last.txt"), false, SendScreenUnknown, sendScreenReasonPromptLast},
		// ClassifySendScreen's busy line has one word before the ….
		{"a status line of one word", typeableIdle(t, "✻ Deliberating… (6s)", ""), false, SendScreenBusy, sendScreenReasonBusyLine},
		{"a status line of two words", typeableIdle(t, "✻ Running tests… (6s · ↓ 100 tokens)", ""), false, SendScreenUnknown, sendScreenReasonMaybeBusy},
		{"a status line with no space", typeableIdle(t, "✽Running all the tests…", ""), false, SendScreenUnknown, sendScreenReasonMaybeBusy},
		{"a status line above a tip", typeableIdle(t, "✶ Running all the tests…\n\n⎿  Tip: use /clear", ""), false, SendScreenUnknown, sendScreenReasonMaybeBusy},
		{"a turn-end line with an ellipsis", typeableIdle(t, "✻ Cooked for 3s · done 6:09 PM · 1 shell still running…", ""), true, SendScreenIdle, sendScreenReasonTurnEnded},
		{"a symbol and no ellipsis", typeableIdle(t, "* the last item of a list", ""), true, SendScreenUnknown, sendScreenReasonNoTurnEnd},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s, typeable := sendTypeableScreen(tt.screen)
			if typeable != tt.typeable || s.Kind != tt.kind || (tt.reason != "" && s.Reason != tt.reason) {
				t.Errorf("sendTypeableScreen = %+v, %v; want %s (%s), %v", s, typeable, tt.kind, tt.reason, tt.typeable)
			}
			if c := ClassifySendScreen("claude", tt.screen); s.Reason != sendScreenReasonMaybeBusy && c != s {
				t.Errorf("ClassifySendScreen = %+v; want what sendTypeableScreen returned, %+v", c, s)
			}
		})
	}
}

// TestSendWithoutSuggestion: only text that is dim to the last character, on
// the screen just read, is a suggestion.
func TestSendWithoutSuggestion(t *testing.T) {
	const suggestion = typeableDim + "run the tests" + typeableReset
	for _, tt := range []struct {
		name  string
		input string // the input box, with its styles
		want  string // "" for a suggestion
	}{
		{"a suggestion", suggestion, ""},
		{"a suggestion of two lines", typeableDim + "run the tests and\n  tell me what fails" + typeableReset, ""},
		{"a suggestion dim again on its second line", typeableDim + "run the tests and" + typeableReset + "\n" + typeableDim + "  tell me" + typeableReset, ""},
		{"a suggestion with a colored word", typeableDim + "run \x1b[38;2;136;136;136mthe\x1b[39m tests" + typeableReset, ""},
		{"a suggestion that holds the marker", typeableDim + "type ❯ here" + typeableReset, ""},
		{"dim and bold", "\x1b[0;1;2mrun the tests" + typeableReset, ""},
		{"dim and a 256-color number", "\x1b[2;38;5;22mrun the tests" + typeableReset, ""},
		{"dim and a color in one parameter", "\x1b[2;38:2::0:0:0mrun the tests" + typeableReset, ""},

		{"a draft", "run the tests", sendNoSuggestionDraft},
		{"a draft with a marker of its own", "❯ run" + typeableReset, sendNoSuggestionDraft},
		{"a draft in gray", "\x1b[38;2;136;136;136mrun the tests" + typeableReset, sendNoSuggestionDraft},
		{"a draft in 256-color number 2", "\x1b[38;5;2mrun the tests" + typeableReset, sendNoSuggestionDraft},
		{"a draft on color 2 underlined in color 2", "\x1b[48;5;2;58;5;2mrun the tests" + typeableReset, sendNoSuggestionDraft},
		{"the first character is not dim", "r" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
		{"the last character is not dim", typeableDim + "run the test" + typeableReset + "s", sendNoSuggestionDraft},
		{"dim ended by 22", "\x1b[2mrun\x1b[22m it", sendNoSuggestionDraft},
		{"dim ended by an empty style", "\x1b[2mrun\x1b[m it", sendNoSuggestionDraft},
		{"dim and reset in one", "\x1b[2;0mrun it", sendNoSuggestionDraft},
		{"a second line that is not dim", typeableDim + "run the tests" + typeableReset + "\n  and more", sendNoSuggestionDraft},
		{"a color cut short", "\x1b[2;38;2mrun it", sendNoSuggestionDraft},
		{"a color of no known kind", "\x1b[2;38;7;1mrun it", sendNoSuggestionDraft},
		{"a style with too large a number", "\x1b[2;99999999999999999999mrun it", sendNoSuggestionDraft},
		{"a paste placeholder", typeableDim + "[Pasted text #1 +17 lines]" + typeableReset, sendNoSuggestionPaste},
		{"text and a paste placeholder", typeableDim + "see [Pasted text #2]" + typeableReset, sendNoSuggestionPaste},
		{"another escape", typeableDim + "run\x1b[K it" + typeableReset, sendNoSuggestionChanged},
	} {
		t.Run(tt.name, func(t *testing.T) {
			screen := typeableIdle(t, typeableTurnEnd, tt.input)
			text := typeableText(screen)
			if tt.want == sendNoSuggestionChanged {
				text = strings.ReplaceAll(text, "\x1b[K", "") // what a terminal shows of it
			}
			without, reason := sendWithoutSuggestion(text, typeableANSI(screen))
			if reason != tt.want {
				t.Fatalf("reason = %q, want %q", reason, tt.want)
			}
			if tt.want != "" {
				if without != "" {
					t.Fatalf("screen = %q with a reason", without)
				}
				return
			}
			if s := ClassifySendScreen("claude", without); s.Kind != SendScreenIdle {
				t.Errorf("without the suggestion the screen is %+v; want idle", s)
			}
			if strings.Contains(without, "tests") || strings.Contains(without, "\x1b") {
				t.Errorf("the suggestion or a style is left in %q", without)
			}
		})
	}
}

// TestSendWithoutSuggestion_ScreenChanged: the read of the styles must show
// the screen just read, except for the white space herdr's two formats end
// their lines with, and the style that may stand before the first line's.
func TestSendWithoutSuggestion_ScreenChanged(t *testing.T) {
	suggestion := typeableIdle(t, typeableTurnEnd, typeableDim+"run the tests"+typeableReset)
	text := typeableText(suggestion)
	if _, reason := sendWithoutSuggestion(text, typeableANSI("\x1b[1m  \n   "+suggestion+"  \n\x1b[0m  \n")); reason != "" {
		t.Errorf("a style before white space at either end: reason = %q, want none", reason)
	}
	for name, later := range map[string]string{
		"another suggestion":    strings.Replace(suggestion, "run the tests", "run the linter", 1),
		"the suggestion gone":   typeableIdle(t, typeableTurnEnd, ""),
		"another line above":    strings.Replace(suggestion, "say hi", "say ho", 1),
		"a space more in it":    strings.Replace(suggestion, "say hi", "say  hi", 1),
		"no screen":             "",
		"a dialog in its place": readResumeScreen(t, "claude-folder-trust-unnumbered.txt"),
	} {
		if _, reason := sendWithoutSuggestion(text, typeableANSI(later)); reason != sendNoSuggestionChanged {
			t.Errorf("%s: reason = %q, want %q", name, reason, sendNoSuggestionChanged)
		}
	}
	// With no input box there is nothing to call a suggestion.
	if _, reason := sendWithoutSuggestion("no box", "no box"); reason != sendNoSuggestionDraft {
		t.Errorf("no input box: reason = %q, want %q", reason, sendNoSuggestionDraft)
	}
}
