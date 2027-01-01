package org

import "context"

// seatScreen is what the pane of a seat or a headless director shows, as
// readSeatScreen read and judged it.
type seatScreen struct {
	// read is the pane as it was read, for a comparison with another read.
	read string
	// text is read with the input box empty when what stands in it is claude's
	// own hint or suggestion, and read itself otherwise. resume, and any other
	// judgement of the screen (UsageLimitScreen), goes by it.
	text   string
	resume ResumeScreen
}

// resumeReasonEnterMaySubmit follows resumeReasonInputHasText on a screen that
// waits for Enter when the text is claude's own, so that nobody looks for a
// draft.
const resumeReasonEnterMaySubmit = "and it is a suggestion of Claude Code's, which the Enter this screen waits for may submit"

// readSeatScreen reads the pane paneID, whose CLI is driver, and judges it
// with ClassifyResumeScreen. Claude Code shows a hint in the empty input box
// of a seat that stopped on an API error, and a read as text cannot tell it
// from a draft (docs/evidence/claude-error-screens-probe-2027-01-01.md,
// section 1). So when the input box of a claude pane holds text, the pane is
// read again with its styles (readWithoutSuggestion). Text that is not surely
// claude's, by its styles or because they could not be read, keeps the screen
// unknown, with why in its Reason. So does a hint on a screen that waits for
// Enter, which may submit it.
//
// It takes no target of one caller, so that whoever looks at a pane can use
// it. Each of its reads runs under sendScreenCall. The error is the first
// read's.
func (o *Org) readSeatScreen(ctx context.Context, driver, paneID string) (seatScreen, error) {
	read, err := o.readPaneText(ctx, paneID)
	if err != nil {
		return seatScreen{}, err
	}
	s := seatScreen{read: read, text: read, resume: ClassifyResumeScreen(driver, read)}
	if driver != "claude" || s.resume.Reason != resumeReasonInputHasText {
		return s, nil
	}
	without, reason := o.readWithoutSuggestion(ctx, paneID, read)
	if reason != "" {
		s.resume.Reason += ", " + reason
		return s, nil
	}
	judged := ClassifyResumeScreen(driver, without)
	if judged.Kind == ResumeScreenEnterOnly {
		s.resume.Reason += ", " + resumeReasonEnterMaySubmit
		return s, nil
	}
	s.text, s.resume = without, judged
	return s, nil
}

// readPaneText runs `herdr pane read` of resumeReadLines lines of paneID
// under sendScreenCall.
func (o *Org) readPaneText(ctx context.Context, paneID string) (string, error) {
	var text string
	err := o.sendScreenCall(ctx, func(ctx context.Context) error {
		var err error
		text, err = o.Herdr.PaneRead(ctx, paneID, resumeReadLines)
		return err
	})
	return text, err
}
