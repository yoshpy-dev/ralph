package org

import "strings"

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
//   - one of the choices between the two starts with claudeLimitMenuChoice;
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

// claudeLimitMenuOffersWait reports whether one of the numbered choices in
// blocks starts with claudeLimitMenuChoice. A line with no number goes on
// with the choice above it.
func claudeLimitMenuOffersWait(blocks []resumeBlock) bool {
	var choices []string
	for _, b := range blocks {
		for _, l := range b.lines {
			l = strings.TrimSpace(strings.TrimPrefix(l, resumeMarker("claude")))
			if number := resumeNumberedOption.FindString(l); number != "" {
				choices = append(choices, strings.TrimSpace(l[len(number):]))
			} else if len(choices) > 0 {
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
