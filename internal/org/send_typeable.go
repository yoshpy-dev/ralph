package org

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The typeable screen of a claude seat whose own state is busy (plan
// docs/plans/active/2026-12-31-seat-claude-state.md, "send の動き"; issue
// #386). Claude Code reports busy both in a turn and after one that left a
// Monitor or a background command, and herdr reports the second idle or done.
// The screen tells them apart, but ClassifySendScreen calls many a waiting
// seat unknown: a short turn prints no turn-end line, a recap comes under it,
// and a suggestion of Claude Code's stands in the input box
// (docs/evidence/claude-agents-state-probe-2026-12-31.md). So send also types
// on those, and only for such a seat. ClassifySendScreen and what send does
// with it for every other seat stay as they are.

// sendScreenReasonMaybeBusy is the reason sendTypeableScreen gives, and
// ClassifySendScreen does not, for a screen whose last block may be the
// status line of a running turn.
const sendScreenReasonMaybeBusy = "the last block looks like the status line of a running turn"

// sendTypeableScreen judges screen, the text of a claude seat's pane with no
// suggestion in its input box (sendWithoutSuggestion takes one out). It is
// typeable when ClassifySendScreen calls it idle, or unknown for no other
// reason than that no turn-end line follows the last prompt, which it says
// only of a screen with an empty input box and no busy line, choice, or
// request for Enter. Either way the last block must not look like a status
// line (sendClaudeMaybeBusyLine). The SendScreen is ClassifySendScreen's, or
// unknown with sendScreenReasonMaybeBusy. It is deterministic and does no
// I/O.
func sendTypeableScreen(screen string) (SendScreen, bool) {
	const driver = "claude"
	s := ClassifySendScreen(driver, screen)
	if s.Kind != SendScreenIdle && s.Reason != sendScreenReasonNoTurnEnd {
		return s, false
	}
	lines := resumeScreenLines(screen)
	box, _ := findResumeInputBox(driver, lines) // there is one: s is a judgement of what is above it
	region, _ := sendScreenRegion(resumeMarker(driver), lines[:box.aboveEnd])
	if line := sendScreenLastBlock(region); sendClaudeMaybeBusyLine(line) {
		return sendScreenUnknown(sendScreenReasonMaybeBusy, line), false
	}
	return s, true
}

// sendClaudeMaybeBusyLine reports whether t, the trimmed first line of a
// block, may be claude's status line of a running turn: it starts with one of
// claudeStatusSymbols, holds …, and is no turn-end line. sendClaudeBusyLine
// matches only one word before the …, and Claude Code may print more.
func sendClaudeMaybeBusyLine(t string) bool {
	first, _ := utf8.DecodeRuneInString(t)
	return strings.ContainsRune(claudeStatusSymbols, first) &&
		strings.Contains(t, "…") && !isSendTurnEndLine("claude", t)
}

// The reasons sendWithoutSuggestion gives for text in the input box that it
// does not take for a suggestion.
const (
	sendNoSuggestionChanged = "and the screen changed before its styles were read"
	sendNoSuggestionPaste   = "and the text holds a paste placeholder"
	sendNoSuggestionDraft   = "and not all of the text is dim, as a suggestion of Claude Code's is"
)

// sendClaudePasteMark is how every paste placeholder of claude's input box
// starts (`[Pasted text #1 +17 lines]`), white space dropped.
const sendClaudePasteMark = "[Pastedtext"

// sendWithoutSuggestion takes the suggestion out of the input box of screen,
// a claude seat's pane read as text, with ansi, the same pane read with its
// styles right after it. Claude Code draws the input it suggests in the empty
// input box, and its hint there after an API error (`Send a message to try
// again`), dim (`ESC[2m`), and a text read cannot tell either from a draft.
// The text is a suggestion only when every character of it is dim and it
// holds no paste placeholder; one that is not may be a person's draft. In a
// pane with the focus the cursor stands on the first character, drawn in
// reverse (`ESC[7m`) and not dim. That one is let pass when dim text follows
// it, so a draft of one character with the cursor on it is none
// (docs/evidence/claude-error-screens-probe-2027-01-01.md, section 3). ansi
// without its styles must be the same screen (sendScreenComparable), or the
// box may have changed between the two reads.
//
// It returns the screen with an empty input box and "", or "" and the reason,
// one of the sendNoSuggestion ones. It is deterministic and does no I/O.
func sendWithoutSuggestion(screen, ansi string) (without, reason string) {
	styled := sendStyledLines(ansi)
	lines := make([]string, len(styled))
	for i, l := range styled {
		lines[i] = l.text()
	}
	if strings.Join(lines, "\n") != sendScreenComparable(screen) {
		return "", sendNoSuggestionChanged
	}
	box, noBox := findResumeInputBox("claude", lines)
	if noBox != "" {
		return "", sendNoSuggestionDraft
	}
	if strings.Contains(resumeDropSpace(box.text(lines)), sendClaudePasteMark) {
		return "", sendNoSuggestionPaste
	}
	var input sendStyledLine
	for i := box.marker; i < box.inputEnd; i++ {
		input = append(input, styled[i].trimSpace(true)...)
		lines[i] = ""
	}
	input = input[1:].trimSpace(true) // the marker, which is not dim, is no input
	if len(input) > 1 && input[0].reverse {
		input = input[1:] // the cursor; the rest has a character, as white space at its end is off
	}
	if !input.dim() {
		return "", sendNoSuggestionDraft
	}
	lines[box.marker] = resumeMarker("claude")
	return strings.Join(lines, "\n"), ""
}

// sendScreenComparable is the text of a pane read as text in the form
// sendStyledLines gives one read with its styles, so the two can be compared:
// without the white space around the whole and at the ends of the lines. herdr
// 0.7.5 ends the lines of the two formats differently, and the driver trims
// both ends of each output, where a style may stand before the white space.
func sendScreenComparable(screen string) string {
	return strings.Join(resumeScreenLines(strings.TrimSpace(screen)), "\n")
}

// sendStyledRune is a character of a pane and its style.
type sendStyledRune struct {
	r rune
	sendStyle
}

// sendStyle is what sendWithoutSuggestion looks at of a style.
type sendStyle struct{ dim, reverse bool }

type sendStyledLine []sendStyledRune

func (l sendStyledLine) text() string {
	var b strings.Builder
	for _, c := range l {
		b.WriteRune(c.r)
	}
	return b.String()
}

// dim reports whether every character of l but its white space is dim.
func (l sendStyledLine) dim() bool {
	for _, c := range l {
		if !c.dim && !unicode.IsSpace(c.r) {
			return false
		}
	}
	return true
}

// trimSpace is l without the white space at its end and, with left, at its
// start.
func (l sendStyledLine) trimSpace(left bool) sendStyledLine {
	for len(l) > 0 && unicode.IsSpace(l[len(l)-1].r) {
		l = l[:len(l)-1]
	}
	for left && len(l) > 0 && unicode.IsSpace(l[0].r) {
		l = l[1:]
	}
	return l
}

// sendSGR matches the escape sequence that sets the style of the text after
// it. herdr 0.7.5's `--format ansi` held no other escape. One of another kind
// stays in the text, which then differs from the one read as text.
var sendSGR = regexp.MustCompile("\x1b\\[([0-9;:]*)m")

// sendStyledLines splits ansi into its lines of characters, the styles taken
// out, in the form of sendScreenComparable.
func sendStyledLines(ansi string) []sendStyledLine {
	var all sendStyledLine
	style, from := sendStyle{}, 0
	add := func(text string) {
		for _, r := range text {
			all = append(all, sendStyledRune{r, style})
		}
	}
	for _, m := range sendSGR.FindAllStringSubmatchIndex(ansi, -1) {
		add(ansi[from:m[0]])
		style, from = sendSGRStyle(ansi[m[2]:m[3]], style), m[1]
	}
	add(ansi[from:])

	var lines []sendStyledLine
	var line sendStyledLine
	for _, c := range all.trimSpace(true) {
		if c.r == '\n' {
			lines, line = append(lines, line.trimSpace(false)), nil
			continue
		}
		line = append(line, c)
	}
	return append(lines, line.trimSpace(false))
}

// sendSGRStyle is the style of the text after a style sequence with params,
// given the one before it: 2 makes it dim and 22 ends that, 7 draws it in
// reverse and 27 ends that, 0 and an empty parameter end both, and the others
// leave it. The numbers of a color (`38;2;136;136;136`, `48;5;3`) are not
// styles of their own. Parameters it cannot read end both, so the text counts
// as a draft.
func sendSGRStyle(params string, style sendStyle) sendStyle {
	fields := strings.Split(params, ";")
	for i := 0; i < len(fields); i++ {
		if strings.Contains(fields[i], ":") {
			continue // a color or an underline with its numbers in one parameter
		}
		n := 0
		if fields[i] != "" {
			var err error
			if n, err = strconv.Atoi(fields[i]); err != nil {
				return sendStyle{}
			}
		}
		switch n {
		case 0:
			style = sendStyle{}
		case 2:
			style.dim = true
		case 22:
			style.dim = false
		case 7:
			style.reverse = true
		case 27:
			style.reverse = false
		case 38, 48, 58:
			numbers := map[string]int{"5": 2, "2": 4}
			if i+1 >= len(fields) || numbers[fields[i+1]] == 0 || i+numbers[fields[i+1]] >= len(fields) {
				return sendStyle{}
			}
			i += numbers[fields[i+1]]
		}
	}
	return style
}

// sendANSIPaneReader is the `herdr pane read --format ansi` of the typeable
// screen. It is asserted on Org.Herdr per call, as watchHerdrProbe is, and
// not added to HerdrClient: with a client without it, text in the input box
// is always a draft.
type sendANSIPaneReader interface {
	PaneReadANSI(ctx context.Context, paneID string, lines int) (string, error)
}

// sendReadTypeableScreen reads the pane of seat, a claude seat, and judges it
// with sendTypeableVerdict. It returns the screen as it was read when it is
// typeable, and otherwise the verdict, for an error: what the screen was, or
// that it could not be read.
func (o *Org) sendReadTypeableScreen(ctx context.Context, seat SeatStatus) (screen, verdict string) {
	screen, verdict = o.sendReadScreen(ctx, seat)
	if verdict == "" {
		verdict = o.sendTypeableVerdict(ctx, seat, screen)
	}
	if verdict != "" {
		return "", verdict
	}
	return screen, ""
}

// sendTypeableVerdict judges screen, the text just read from the pane of
// seat, a claude seat, with sendTypeableScreen, and returns "" when it is
// typeable and otherwise what it was. Text in its input box is looked at in a
// second read, with its styles, and does not count when it is a suggestion
// (sendWithoutSuggestion); this is done on every call, since taking a
// suggestion over as input changes its style and not its text.
func (o *Org) sendTypeableVerdict(ctx context.Context, seat SeatStatus, screen string) string {
	s, typeable := sendTypeableScreen(screen)
	if s.Reason == sendScreenReasonInputHasText {
		without, reason := o.readWithoutSuggestion(ctx, seat.PaneID, screen)
		if reason != "" {
			return "the screen was " + sendScreenText(s) + ", " + reason
		}
		s, typeable = sendTypeableScreen(without)
	}
	if !typeable {
		return "the screen was " + sendScreenText(s)
	}
	return ""
}

// readWithoutSuggestion is sendWithoutSuggestion of screen, the text just
// read from the pane paneID of a claude seat, with the read of its styles,
// under sendScreenCall. A read that fails, and a herdr client that cannot
// make it, are reasons too. Send and readSeatScreen use it.
func (o *Org) readWithoutSuggestion(ctx context.Context, paneID, screen string) (without, reason string) {
	reader, ok := o.Herdr.(sendANSIPaneReader)
	if !ok {
		return "", "and the herdr client cannot read its styles"
	}
	var ansi string
	err := o.sendScreenCall(ctx, func(ctx context.Context) error {
		var err error
		ansi, err = reader.PaneReadANSI(ctx, paneID, resumeReadLines)
		return err
	})
	if err != nil {
		return "", "and its styles could not be read (herdr pane read " + paneID + " --format ansi failed: " + err.Error() + ")"
	}
	return sendWithoutSuggestion(screen, ansi)
}
