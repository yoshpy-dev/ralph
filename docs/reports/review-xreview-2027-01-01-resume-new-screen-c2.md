# Cross-review triage report: resume-new-screen c2

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 2a231b9711e64da7b4a4254a5bf6244f3eae3750
- Base: origin/main
- Cycle: 2/2
- Total reviewer findings: 2
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=0, DISMISSED=2

## Triage context

- Diff: origin/main...2a231b9711e64da7b4a4254a5bf6244f3eae3750
- Review report: docs/reports/review-2027-01-01-resume-new-screen-reviewer.md
- Summary: 差分を読み終えた。この回で新しく見つけた所見はない。下の 2 件は 1 回目(c1)と同じもので、コードが変わっていないので、もう一度載せて分類した。

製品コード、テスト、skill、rule、仕様、tech-debt、実機の記録は全部を読んだ。skill 2 つの写し 4 組と rule の写しは、どれも同じ内容である。fixture は全行を目では読まず、判定に通して見た。

c1 のあとに変わったコードは、`ralph org resume` の help の文と、テスト 1 本だけである。このテストは、c1 の WORTH_CONSIDERING 1 件(待ちの 10 秒を、コードと文書で結ぶテストがない)の直しにあたる。

読むほかに、worktree に書き込まない形で次の 3 つを打った。

- 形を崩した画面: `testdata/resume` の画面の行を、消す、足す、字下げする、折り返す、混ぜるなどして約 180 万枚を作り、resume、見張り、send の判定に通した。選択画面と読んだ約 2 万枚は、どれも見張りが利用上限と読み、send は打てないと読んだ。新しい再試行の行で待ち中と読んだ約 4 万枚にも、send が打てると読むものはない。字下げした `∷` だけで止まったと読む画面と、途中で落ちる入力もなかった。
- 薄い字の案内: 案内の出た 7 画面で、案内の 2 文字目から後ろを 1 文字ずつ薄くない字に変えた。どの 1 文字を変えても下書きと読んだ。
- 関係するテスト: `internal/org` の 978 件と `internal/cli` の 21 件が全部通った(件数はサブテストを含む)。

フルのテストと静的検査は、この TASK では打っていない。本物の利用上限の画面は、まだ誰も見ていない(tech-debt の (f))。

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 1 | LOW(c1 の 2 と同じ): 見張りは pane を text だけで読む(`internal/org/watch_usage_limit.go:123`)。利用上限の画面の入力欄に薄い字の候補があると、利用上限と読まずに stall にする。同じ画面を resume は色まで読んで「待ち中」か「止まった」と出すので、2 つの答えが食い違う。直し方: 見張りも `readSeatScreen` で読む。 | 計画の S2 は、この PR では resume だけが `readSeatScreen` を使うと決め、見張りから使うのは次の機能 watch-stall に回している。見張りの読み方はこの差分で変わっていない。上限で止まった画面に候補が出た例も、採った画面にはない。 | out-of-scope |
| 2 | LOW(c1 の 3 と同じ): headless の director が利用上限の選択画面で止まっているときに push の起こしが来ると、1 行は捨てられ、Enter がカーソルのある 1 番を選ぶとみられる。`typeDirectorWakeLine`(`internal/org/director_wake.go:629`)は画面を見ずに打つためである。コードと、別の選択画面の記録からの推測で、この画面では試していない。直し方: 打つ前に画面を読み、選択画面なら打たない。 | `internal/org/director_wake.go` はこの差分で変わっていない。1 番は `Stop and wait for limit to reset` で、選んでも Esc と同じ画面に戻ることが実機の記録にある。件は受信箱に残り、ack の期限で人に届く。 | out-of-scope |
