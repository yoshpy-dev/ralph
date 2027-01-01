# Cross-review triage report: seat-claude-state c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 7e41a4f05cb98e84877c1499dbf790be6f7aa0f5
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 2
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=0, DISMISSED=2

## Triage context

- Diff: origin/main...7e41a4f05cb98e84877c1499dbf790be6f7aa0f5
- Review report: docs/reports/review-2027-01-01-seat-claude-state-reviewer.md
- Summary: 差分(45 ファイル)を読み終えた。直す必要のある所見はない。3 回のレビューで出した所見(M1、L1、L2、N1)は直っている。rebase で中身の変わったコミットはない(`git range-diff` で 16 コミットとも同じ)。
- 乱数での確かめ: `internal/org` の偽の herdr と偽の `claude agents --json` で、座席の状態が 200 ms〜9.2 秒ごとに変わる send を 18,000 通り流した(確認用のテストは worktree に置いていない)。最後に読めた状態が `waiting` の座席に打った send は 0 件。`busy` の座席に打った 4,822 件は、どれも同じ画面を 3 回読んだあとだった。`claude agents --json` が失敗せず、期限までに 12 秒以上続けて受け取れる座席への 2,179 件は、すべて届いた。`idle` と読んだ座席に打った 2,891 件のうち 4 件は、打つ直前の 117 ms 以内に手番、許可の画面、下書きのどれかが始まっていた。最後の確かめと打鍵のあいだに残る窓で、この変更の前からある。
- 確認用の偽物の誤り: 初めの版は 2,100 通りのうち 2 通りで「`busy` の座席に画面を読まずに打った」と出した。座席の行を pid で選ぶ `herdr pane process-info` が時間切れになり、ralph には状態が伝わっていない読みを、偽物が `busy` と数えていた。ralph は計画どおり herdr の判定で打っている。偽物を直すと、同じ 2 通りでも反例は出ない。
- ほかの確かめ: 新しいテストは CPU 2 つで通った(`internal/org` は `-race` 付きで 3 回、`internal/cli` と `internal/org/driver` は 2 回)。Linux 向けの `go vet`、`scripts/check-sync.sh`、`scripts/check-skill-sync.sh` も通った。計画の digest は承認の行と同じ。
- 確かめていないこと: フルのテスト(gate の TASK で走る)、直しを入れた binary での実機の send、macOS 以外での実行。

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 1 | LOW: `idle` の座席と状態を読めない座席には、残り時間が Enter の前の待ち(750 ms)をわずかに超えるだけで本文を打つ(`internal/org/verbs.go:670-676`)。herdr の呼び出しが遅いと、本文だけが入力欄に残るか、Enter の結果が分からないまま終わる | base と同じ条件で、状態を読まない版でも起きる。herdr の 1 回を最大 200 ms にした乱数の 6,000 通りで、読む版は 17 件(うち 15 件は、状態を一度も読めなかった send)、読まない版は 8 件だった。どの場合もエラーが「打ったが送っていない」か「送れたか分からない」と言い、ralph が自分で打ち直すことはない。計画の判定の表(75 行目、95 行目)は、`idle` と読めない座席を「今と同じ」と決めていて、余裕の 1 秒は `busy` にだけ付く | out-of-scope |
| 2 | LOW: `.claude/rules/ralph/agent-messaging.md:124` と `:153` は、Enter の前の確かめを画面の道だけのものと書いている。今は `busy` の座席でも走る | 予約の外の文書で、この機能では直せない。計画の AC10 のとおり、PR の本文の「予約外の文書の follow-up」に書く(review-1 で申し送り済み) | out-of-scope |
