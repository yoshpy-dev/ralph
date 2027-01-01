package org

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The tests of a claude seat's screen read with the styles of its input box
// (seat_screen.go and sendWithoutSuggestion; plan
// docs/plans/active/2027-01-01-resume-new-screen.md, AC1 and AC2; issue #389).
// Since 2.1.357 Claude Code shows a dim hint (claudeErrorHint) in the input
// box of a seat that stopped on an API error. A read as text cannot tell it
// from a draft.

// styledScreen is a pane read as text and, right after it, with its styles.
type styledScreen struct{ text, ansi string }

// styledFixture is the fixture name, a .txt file, with its .ansi pair.
func styledFixture(t *testing.T, name string) styledScreen {
	t.Helper()
	return styledScreen{readResumeScreen(t, name), readResumeScreenANSI(t, name)}
}

// styledOf is screen, written with styles, as the driver returns both reads.
func styledOf(screen string) styledScreen {
	return styledScreen{typeableText(screen), typeableANSI(screen)}
}

// The hint as Claude Code draws it in a pane with the focus, where the cursor
// stands on its first character, and in one without.
const (
	claudeHintFocused   = "\x1b[0m\x1b[7mS\x1b[0m\x1b[2mend a message to try again\x1b[0m"
	claudeHintUnfocused = "\x1b[0m\x1b[2mSend a message to try again\x1b[0m"
)

// unfocused is s, which shows the hint in a pane with the focus, in one
// without.
func (s styledScreen) unfocused(t *testing.T) styledScreen {
	t.Helper()
	if strings.Count(s.ansi, claudeHintFocused) != 1 {
		t.Fatalf("the screen holds the focused hint %d times; want once", strings.Count(s.ansi, claudeHintFocused))
	}
	s.ansi = strings.Replace(s.ansi, claudeHintFocused, claudeHintUnfocused, 1)
	return s
}

// styledResumeHerdr is fakeResumeHerdr whose pane shows the next of screens
// at each PaneRead, and the last one from then on. PaneReadANSI gives the
// styles of the screen PaneRead gave last, logged as "read-ansi".
type styledResumeHerdr struct {
	*fakeResumeHerdr
	queue   []styledScreen
	last    styledScreen
	ansiErr error
}

func (h *styledResumeHerdr) show(screens ...styledScreen) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.queue = screens
}

func (h *styledResumeHerdr) PaneRead(_ context.Context, paneID string, lines int) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log = append(h.log, fmt.Sprintf("read %s %d", paneID, lines))
	h.last = h.queue[0]
	if len(h.queue) > 1 {
		h.queue = h.queue[1:]
	}
	return h.last.text, nil
}

func (h *styledResumeHerdr) PaneReadANSI(_ context.Context, paneID string, lines int) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.log = append(h.log, fmt.Sprintf("read-ansi %s %d", paneID, lines))
	return h.last.ansi, h.ansiErr
}

func (h *styledResumeHerdr) PaneProcessInfo(context.Context, string) (int, error) {
	return sendStatePID, nil
}

// styledResumeOrg is resumeStateOrg with one claude seat, done, whose pane
// shows screens and, once text is typed, the resume sentence in its input
// box.
func styledResumeOrg(t *testing.T, state string, screens ...styledScreen) (*Org, *styledResumeHerdr) {
	t.Helper()
	o, fh := resumeStateOrg(t, state)
	h := &styledResumeHerdr{fakeResumeHerdr: fh, queue: screens}
	o.Herdr = h
	h.setStatus(seedResumeSeat(t, o, "org-a", "seat-1", "worker", "claude", "pane-1"), "done")
	typed := styledScreen{text: readResumeScreen(t, "claude-input-typed-wrapped.txt")}
	h.onSendText = func(string) { h.show(typed) }
	return o, h
}

// mustResume fails the test unless Resume types ResumeText into the one seat
// of o and presses Enter once, and a dry run before it says so and types
// nothing.
func mustResume(t *testing.T, o *Org, h *styledResumeHerdr, line string) {
	t.Helper()
	dry := o.Resume(ResumeParams{DryRun: true})
	if len(dry.Targets) != 1 || dry.Targets[0].Outcome != ResumeOutcomeWouldResume || len(resumeSends(h.calls())) != 0 {
		t.Fatalf("dry run = %+v, sends %q; want would resume and none", dry, resumeSends(h.calls()))
	}
	res := o.Resume(ResumeParams{})
	if len(res.Errs) != 0 || len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeResumed || res.Targets[0].Line != line || !res.Targets[0].Recorded {
		t.Fatalf("Resume = %+v\nwant one target resumed and recorded, line %q", res, line)
	}
	if got, want := resumeSends(h.calls()), []string{"text pane-1", "keys pane-1 Enter"}; !slices.Equal(got, want) {
		t.Errorf("sends = %q, want %q", got, want)
	}
	if got := h.typed(); len(got) != 1 || got[0].text != ResumeText {
		t.Errorf("typed %+v; want ResumeText once", got)
	}
}

// TestOrgResume_ErrorScreens (AC1): resume continues a seat stopped on each
// API error of Claude Code 2.1.357 and 2.1.358, in a pane with the focus and
// in one without.
func TestOrgResume_ErrorScreens(t *testing.T) {
	const refused = "❯ say hi\n∷ API Error: Connection refused — a firewall\n  or proxy may be blocking it (ECONNREFUSED)"
	tight := styledOf(strings.Replace(claudeTightResumeScreen(refused), "\n❯\n", "\n❯\u00a0"+claudeHintFocused+"\n", 1))
	for _, tt := range []struct {
		name   string
		screen styledScreen
		line   string
		hint   bool
	}{
		{"a dropped connection, 2.1.357", styledFixture(t, "claude-error-dropped-2.1.357.txt"), claudeErrorDroppedLine, true},
		{"a dropped connection, 2.1.358", styledFixture(t, "claude-error-dropped-2.1.358.txt"), claudeErrorDroppedLine, true},
		{"529, 2.1.357", styledFixture(t, "claude-error-529-2.1.357.txt"), claudeError529Line, true},
		{"529, 2.1.358", styledFixture(t, "claude-error-529-2.1.358.txt"), claudeError529Line, true},
		{"after a tool, 2.1.357", styledFixture(t, "claude-error-after-tool-2.1.357.txt"), claudeErrorDroppedLine + " automatic continue cancelled", true},
		{"after a tool, 2.1.358", styledFixture(t, "claude-error-after-tool-2.1.358.txt"), claudeErrorDroppedLine + " automatic continue cancelled", true},
		{"right under the prompt", tight, "∷ API Error: Connection refused — a firewall or proxy may be blocking it (ECONNREFUSED)", true},
		{"400, 2.1.357", styledFixture(t, "claude-error-400-2.1.357.txt"), claudeError400Line, false},
		{"400, 2.1.358", styledFixture(t, "claude-error-400-2.1.358.txt"), claudeError400Line, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := styledResumeOrg(t, sendStateIdle, tt.screen)
			mustResume(t, o, h, tt.line)
			if got := slices.Contains(h.calls(), "read-ansi pane-1 60"); got != tt.hint {
				t.Errorf("read the styles: %t, want %t, as only text in the input box needs them", got, tt.hint)
			}
		})
		if tt.hint {
			t.Run(tt.name+", no focus", func(t *testing.T) {
				o, h := styledResumeOrg(t, sendStateIdle, tt.screen.unfocused(t))
				mustResume(t, o, h, tt.line)
			})
		}
	}
	t.Run("a pane read without the focus", func(t *testing.T) {
		o, h := styledResumeOrg(t, sendStateIdle, styledFixture(t, "claude-error-hint-unfocused.txt"))
		mustResume(t, o, h, claudeErrorDroppedLine)
	})
	// A busy seat's two looks are compared as they were read.
	t.Run("the seat's own state is busy", func(t *testing.T) {
		o, h := styledResumeOrg(t, sendStateBusy, styledFixture(t, "claude-error-dropped-2.1.358.txt"))
		mustResume(t, o, h, claudeErrorDroppedLine)
	})
}

// TestOrgResume_Draft (AC2): resume types nothing when the text in the input
// box may be a person's.
func TestOrgResume_Draft(t *testing.T) {
	const inputHasText = "unknown screen: " + resumeReasonInputHasText + ", "
	hint := styledFixture(t, "claude-error-dropped-2.1.358.txt")
	box := func(input string) styledScreen {
		return styledOf(strings.Replace(claudeResumeScreen("❯ say hi\n\n∷ API Error: Connection refused", ""), "\n❯\n", "\n❯\u00a0"+input+"\n", 1))
	}
	for _, tt := range []struct {
		name    string
		screens []styledScreen
		herdr   func(h *styledResumeHerdr) HerdrClient // nil for h as it is
		reason  string
	}{
		{"in Japanese", []styledScreen{styledFixture(t, "claude-error-draft-japanese.txt")}, nil, inputHasText + sendNoSuggestionDraft},
		{"a slash command", []styledScreen{styledFixture(t, "claude-error-draft-slash.txt")}, nil, inputHasText + sendNoSuggestionDraft},
		{"the words of the hint", []styledScreen{styledFixture(t, "claude-error-draft-same-words.txt")}, nil, inputHasText + sendNoSuggestionDraft},
		{"the words of the hint, the cursor first", []styledScreen{styledFixture(t, "claude-error-draft-same-words-cursor-first.txt")}, nil, inputHasText + sendNoSuggestionDraft},
		{"one character, the cursor on it", []styledScreen{styledFixture(t, "claude-error-draft-one-character.txt")}, nil, inputHasText + sendNoSuggestionDraft},
		{"a paste placeholder", []styledScreen{box("\x1b[7m[\x1b[0m\x1b[2mPasted text #1 +17 lines]\x1b[0m")}, nil, inputHasText + sendNoSuggestionPaste},
		{"the screen changes before the styles are read", []styledScreen{{hint.text, styledFixture(t, "claude-error-529-2.1.358.txt").ansi}}, nil, inputHasText + sendNoSuggestionChanged},
		{"the hint goes before the styles are read", []styledScreen{{hint.text, strings.Replace(hint.ansi, claudeHintFocused, "", 1)}}, nil, inputHasText + sendNoSuggestionChanged},
		{"the styles cannot be read", []styledScreen{hint}, func(h *styledResumeHerdr) HerdrClient {
			h.ansiErr = errors.New("gone")
			return h
		}, inputHasText + "and its styles could not be read (herdr pane read pane-1 --format ansi failed: gone)"},
		{"a client that reads no styles", []styledScreen{hint}, func(h *styledResumeHerdr) HerdrClient {
			return struct {
				HerdrClient
				watchHerdrProbe
			}{h, h}
		}, inputHasText + "and the herdr client cannot read its styles"},
		{"typed between the look and the lock", []styledScreen{hint, styledFixture(t, "claude-error-draft-same-words.txt")}, nil,
			resumeReasonScreenChanged + " (" + inputHasText + sendNoSuggestionDraft + ")"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := styledResumeOrg(t, sendStateIdle, tt.screens...)
			if tt.herdr != nil {
				o.Herdr = tt.herdr(h)
			}
			before := len(mustReadEvents(t, o))
			mustSkipResume(t, o, h.fakeResumeHerdr, o.Resume(ResumeParams{}), before, tt.reason)
		})
	}
}

// TestOrgResume_UsageLimitWait_SuggestionInTheInputBox: a suggestion in the
// input box of a seat that waits for its usage limit to reset does not hide
// the wait, whether herdr reports the seat done or working.
func TestOrgResume_UsageLimitWait_SuggestionInTheInputBox(t *testing.T) {
	screen := readResumeScreen(t, "claude-5h-limit-continuing.txt")
	if strings.Count(screen, "\n❯\n") != 1 {
		t.Fatal("the fixture has no empty input box")
	}
	waiting := styledOf(strings.Replace(screen, "\n❯\n", "\n❯\u00a0"+typeableDim+"run the tests"+typeableReset+"\n", 1))
	for _, status := range []string{"done", "working"} {
		o, h := styledResumeOrg(t, sendStateIdle, waiting)
		h.setStatus(herdrAgentName("org-a", "seat-1"), status)
		res := o.Resume(ResumeParams{})
		if len(res.Targets) != 1 || res.Targets[0].Outcome != ResumeOutcomeWaiting || res.Targets[0].Reason != ResumeReasonUsageLimitWait+ulClaude5hWaitLine {
			t.Errorf("herdr reports %s: Resume = %+v; want waiting for the usage limit to reset", status, res)
		}
	}
}

// TestOrgResume_PressEnter_SuggestionInTheInputBox: Enter may submit the
// suggestion in the input box, so a screen that waits for Enter with one gets
// none.
func TestOrgResume_PressEnter_SuggestionInTheInputBox(t *testing.T) {
	screen := readResumeScreen(t, "claude-press-enter.txt")
	if strings.Count(screen, "\n❯\n") != 1 {
		t.Fatal("the fixture has no empty input box")
	}
	o, h := styledResumeOrg(t, sendStateIdle, styledOf(strings.Replace(screen, "\n❯\n", "\n❯\u00a0"+claudeHintFocused+"\n", 1)))
	before := len(mustReadEvents(t, o))
	mustSkipResume(t, o, h.fakeResumeHerdr, o.Resume(ResumeParams{}), before,
		"unknown screen: input box has text, and it is a suggestion of Claude Code's, which the Enter this screen waits for may submit")
}

// TestReadSeatScreen: the screen as it was read, the text it was judged by,
// and the judgement.
func TestReadSeatScreen(t *testing.T) {
	hint, draft := styledFixture(t, "claude-error-dropped-2.1.358.txt"), styledFixture(t, "claude-error-draft-japanese.txt")
	o, h := styledResumeOrg(t, sendStateIdle, hint, draft, hint)
	read := func(driver string) seatScreen {
		t.Helper()
		s, err := o.readSeatScreen(context.Background(), driver, "pane-1")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := read("claude")
	if s.read != hint.text || ClassifyResumeScreen("claude", s.text) != s.resume || s.resume.Kind != ResumeScreenStopped || strings.Contains(s.text, claudeErrorHint) {
		t.Errorf("the hint: %+v", s)
	}
	if s = read("claude"); s.read != draft.text || s.text != draft.text || s.resume.Kind != ResumeScreenUnknown {
		t.Errorf("a draft: %+v", s)
	}
	// Only Claude Code's hints and suggestions are known.
	codex := codexResumeScreen("■ You've hit your usage limit.", " "+typeableDim+"run the tests"+typeableReset)
	h.show(styledOf(codex))
	calls := len(h.calls())
	if s = read("codex"); s.resume.Reason != resumeReasonInputHasText || len(h.calls()) != calls+1 {
		t.Errorf("codex: %+v after %q; want its text left alone and no read of its styles", s, h.calls()[calls:])
	}
}

// TestSendWithoutSuggestion_CursorOnIt: the cursor in a pane with the focus
// stands on the first character of a suggestion, drawn in reverse and not
// dim. Nothing else of it may be so.
func TestSendWithoutSuggestion_CursorOnIt(t *testing.T) {
	const cursor = "\x1b[0m\x1b[7mr\x1b[0m"
	for _, tt := range []struct {
		name, input, want string
	}{
		{"on the first character", cursor + typeableDim + "un the tests" + typeableReset, ""},
		{"and a second line", cursor + typeableDim + "un the tests and\n  tell me what fails" + typeableReset, ""},
		{"ended by 27", "\x1b[7mr\x1b[27;2mun the tests" + typeableReset, ""},
		{"with a color", "\x1b[38;5;2;7mr\x1b[0;2mun the tests" + typeableReset, ""},

		{"with nothing after it", cursor, sendNoSuggestionDraft},
		{"with only a space after it", cursor + typeableDim + " " + typeableReset, sendNoSuggestionDraft},
		{"the rest is not dim", cursor + "un the tests", sendNoSuggestionDraft},
		{"the rest is not all dim", cursor + typeableDim + "un the test" + typeableReset + "s", sendNoSuggestionDraft},
		{"a second line that is not dim", cursor + typeableDim + "un the tests" + typeableReset + "\n  and more", sendNoSuggestionDraft},
		{"on the second character", typeableDim + "r" + typeableReset + "\x1b[7mu\x1b[0m" + typeableDim + "n the tests" + typeableReset, sendNoSuggestionDraft},
		{"on two characters", "\x1b[7mru\x1b[0m" + typeableDim + "n the tests" + typeableReset, sendNoSuggestionDraft},
		{"on the first character of the second line", typeableDim + "run the tests" + typeableReset + "\n  \x1b[7ma\x1b[0m" + typeableDim + "nd more" + typeableReset, sendNoSuggestionDraft},
		{"reverse ended by 27 before it", "\x1b[7;27mr" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
		{"reverse ended by 0 before it", "\x1b[7;0mr" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
		{"reverse ended by an empty style before it", "\x1b[7m\x1b[mr" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
		{"a color number 7", "\x1b[38;5;7mr" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
		{"a style it cannot read", "\x1b[7;38;5mr" + typeableDim + "un the tests" + typeableReset, sendNoSuggestionDraft},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := styledOf(typeableIdle(t, typeableTurnEnd, tt.input))
			without, reason := sendWithoutSuggestion(s.text, s.ansi)
			if reason != tt.want {
				t.Fatalf("reason = %q, want %q", reason, tt.want)
			}
			if s := ClassifySendScreen("claude", without); tt.want == "" && s.Kind != SendScreenIdle {
				t.Errorf("without the suggestion the screen is %+v; want idle", s)
			}
		})
	}
}

// TestOrgSend_SuggestionUnderTheCursor: send types into a seat whose own
// state is busy and whose focused pane shows a suggestion.
func TestOrgSend_SuggestionUnderTheCursor(t *testing.T) {
	o, h, _ := sendStateOrg(t, true, sendStateBusy)
	h.setScreens("pane-1", typeableIdle(t, typeableTurnEnd, "\x1b[0m\x1b[7mr\x1b[0m\x1b[2mun the tests\x1b[0m"))
	if res := sendStateSend(o, sendStateDoneTimeoutMS); res.Err != nil {
		t.Fatalf("Send: %v", res.Err)
	}
	if got := resumeSends(h.calls()); len(got) != 2 {
		t.Errorf("sends = %q; want the text and Enter", got)
	}
}
