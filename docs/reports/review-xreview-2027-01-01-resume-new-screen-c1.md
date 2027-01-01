# Cross-review triage report: resume-new-screen c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: b228e0dee905df57325be752ffed5556478ba857
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 3
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=1, DISMISSED=2

## Triage context

- Diff: origin/main...b228e0dee905df57325be752ffed5556478ba857
- Review report: docs/reports/review-2027-01-01-resume-new-screen-reviewer.md
- Summary: 差分を読み終えた。製品コード、テスト、文書は全部を読み、skill と rule の写しは元とバイト単位で同じことを確かめた。fixture は目で全行を読まず、claude の 78 画面を判定に通して見た。直さないと誤った動きになる所見はない。

読むほかに、worktree の外に置いた写しで次の 2 つを打った。写しの `internal/org` と HEAD の違いは、`claude_limit_menu.go` のコメント 5 行だけである。

- claude の fixture 78 画面を、resume、見張り(`UsageLimitScreen`)、選択画面の照合、send の判定に通した。選択画面か待ち中の画面を send が「打てる」と読むものはなく、選択画面はどれも利用上限と読まれた。
- 待ちの時間に左右されるテスト 3 本(`NotSafeAfterTheEsc`、`TheWaitBoundsTheReads`、`States`)を、`-race` と `GOMAXPROCS=1` で、8 プロセス同時に 12 回ずつ打った。平均負荷が 11〜15 の機械で、96 回とも通った。

フルのテストと静的検査は、この TASK では打っていない。本物の利用上限の画面は、この branch でもまだ誰も見ていない(tech-debt の (f))。

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | LOW: Esc のあとの待ちの秒数を、コードと文書で結ぶテストがない。コードは `defaultLimitMenuWait` の 10 秒で、help、README、2 つの仕様、`/org` と `/director` の skill が「10 秒」と書いている。help のテストは文に「10 seconds」があることだけを見るので、定数だけを 5 秒に戻しても、関係するテストは 1 本も落ちない(review-2 の変異で確かめた)。秒数を変えた人が文書を直し忘れると、利用者は違う秒数を読む。直し方: `internal/org` のテストに `defaultLimitMenuWait == 10*time.Second` を 1 行足し、失敗の文で help と文書の場所を言う。 | 本当の問題か: はい。この PR の中でも 5 秒から 10 秒へ変え、6 か所を手でそろえている。いま直す価値: 迷う。今の値は全部そろっていて、動きに誤りはない。1 行で足せるが、このために pipeline を回し直すほどではない。 | `internal/org/claude_limit_menu.go:114`、`internal/cli/org_resume.go:49`、`internal/cli/org_resume_test.go` |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 2 | LOW: 見張りは pane を text だけで読む(`internal/org/watch_usage_limit.go:123`)ので、利用上限の画面の入力欄に薄い字の候補があると、利用上限と読まずに stall にする。4 つの fixture の空の入力欄に文を足すと、4 つとも `input box has text` になった。同じ画面を resume は色まで読んで「待ち中」か「止まった」と出すので、2 つの答えが食い違う。leader も止まっていれば、人に届くのが `deadman_minutes` だけ遅れる。直し方: 見張りも `readSeatScreen` で読む。 | 計画の S2 が「この PR では resume だけが使う」と決め、見張りから使うのは次の機能 watch-stall に回している。見張りの読み方は前の版から変わっていない。そのうえ、上限で止まった画面に候補が出た例は採った画面にない(選択画面を閉じたあとの 3 画面は、どれも入力欄が空)。watch-stall で扱うときの材料として残す。 | out-of-scope |
| 3 | LOW: headless の director が利用上限の選択画面で止まっているときに push の起こしが来ると、1 行は捨てられ、Enter がカーソルのある 1 番を選ぶとみられる。`typeDirectorWakeLine` は画面を見ずに打つためである(コードと、別の選択画面での記録 `docs/evidence/director-ask-herdr-2026-11-01.md` の T3・T4 からの推測で、この画面では試していない)。受信箱には `woken` が残るので、その件で director がもう一度起こされることはない。 | `internal/org/director_wake.go` はこの差分で変わっておらず、画面を見ずに打つ動きは AskUserQuestion の形で tech-debt に載っている。1 番は `Stop and wait for limit to reset` で、選んでも Esc と同じ画面に戻ることが実機の記録にある。利用上限のあいだの director は、起こされても動けない。件は受信箱に残り、ack の期限で人に届く。 | out-of-scope |
