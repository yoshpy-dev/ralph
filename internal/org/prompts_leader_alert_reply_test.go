package org

import (
	"strings"
	"testing"
)

// leaderAlertReplyBulletMarker is how the 運用規律 bullet of the leader
// template on the watch's ALERT about a seat opens.
const leaderAlertReplyBulletMarker = "- 座席についての見張りの ALERT(ヘッダの `SEAT` が `leader` でないもの)が来たら、"

// TestRenderRolePrompt_Leader_AnswersTheAlertOfASeat pins the leader's side of
// Scope 6 of plan 2027-01-01-watch-stall: on an ALERT about a seat, whatever
// its CONDITION, the leader reads the seat's screen and, when it decides to
// wait, sends the watch one line with send.sh, which both a claude and a codex
// leader can run inside a turn. The command goes from the leader to the
// identity the watch reads its answers from (leaderWroteToWatchdogSince), so
// the ALERT does not become an inbox item. Only a stall or a result_missing
// of a seat whose result is awaited comes again (watchRepeatAfter,
// seatTaskIsOver), and the leader answers it the same way.
//
// If this test fails after a deliberate change to the bullet, put the new
// words, short and verbatim, in their place in the list; otherwise restore
// the bullet in internal/org/prompts/leader.md.
func TestRenderRolePrompt_Leader_AnswersTheAlertOfASeat(t *testing.T) {
	text := renderSeatWithAgmsgHome(t, "leader", "leader")
	discipline, ok := markdownSection(text, "## 運用規律")
	if !ok {
		t.Fatalf("rendered leader prompt has no 運用規律 section:\n%s", text)
	}
	item, ok := markdownItem(discipline, leaderAlertReplyBulletMarker)
	if !ok {
		t.Fatalf("expected the 運用規律 section to have a bullet opening %q, got:\n%s", leaderAlertReplyBulletMarker, discipline)
	}
	assertPhrasesInOrder(t, item, "the 運用規律 bullet on the ALERT about a seat", []string{
		leaderAlertReplyBulletMarker,
		"`CONDITION` が何でも、まず `ralph org read --org-id org-a --state-dir <台帳> --seat <座席>` でその座席の画面を読み",
		"待つと決めたら、次のコマンドで見張り(`watchdog`)に 1 行返します",
		"Codex でも同じで、手番の途中でも打てます",
		"`bash " + seatSendScripts + "/send.sh ralph-org-a " + LeaderIdentity + " " + watchdogIdentity + " '<座席> の画面を読んだ。待つ'`",
		"ALERT の時刻よりあとの行があれば、中身によらずあなたの返事とみなします",
		"`[org].deadman_minutes` のあとに受信箱の件になって director に届くことがあります",
		"`CONDITION` が `stall` か `result_missing` の ALERT は、TASK の結果を待っている座席が止まったままなら、30 分後にまた届きます",
		"まだ待つなら、もう 1 度返します",
		"TASK を送っていない座席、STOP を送った座席、結果が届いた座席の ALERT と、ほかの条件の ALERT は、続いていても届き直しません",
	})
	if strings.Contains(item, "{{") {
		t.Errorf("the bullet on the ALERT about a seat leaves a placeholder unrendered:\n%s", item)
	}
}
