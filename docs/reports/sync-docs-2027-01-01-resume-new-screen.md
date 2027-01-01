# Sync-docs report: resume-new-screen

- Date: 2027-01-01
- Plan: docs/plans/active/2027-01-01-resume-new-screen.md
- Reviewed commit: cd778b5c6af90da32fb4d3ee815ad7645ea55aeb(reviewer 座席の review-5。根拠は docs/reports/review-2027-01-01-resume-new-screen-reviewer.md)
- Base branch: origin/main
- Author: doc-maintainer

この計画の 2 回目の実行である。直す文書はなかった。1 回目のあとの 3 コミット(d5b1646c、40a3abac、cd778b5c)で新しく古くなった文書は見つからず、1 回目の予約外の follow-up 2 件は 40a3abac で解けている。

- `README.md:312`: もう一度の `ralph org resume` で続けられるのは上限の行で止まったまま残った座席だと書いてあり、終了コード 1 の条件に Esc のあとの `failed` も入っている
- `docs/tech-debt/README.md:579` の (c): 実機で打っていないのは、通信断か、選択画面の出ない利用上限で、初めから `busy` の座席だと書き分けてある

1 回目に直した 4 ファイル(`/org` skill と写し)は、cd778b5c の終了コードの修正を含めて写し同士が一致している。

`./scripts/run-checks.sh --status` は終了コード 1(`no result: run ./scripts/run-checks.sh`)だったので、検査は走らせる必要がある。この実行で変えたのはこのレポートだけである。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `org resume`、`終了コード`、`終了コード 1`、`exit 1`、`exits 1` | 終了コード 1 は、`failed` の座席、`resumed` の記録の失敗、台帳の読み取りの失敗(cd778b5c) | `/org` skill、仕様 2 つ、README は直っている。`--help` の末尾の文は「Stale, but not a doc」 |
| `選択画面`、`選択の画面`、`What do you want`、`Stop and wait`、`Esc`、`dialog open` | 利用上限の選択画面は Esc を 1 回押して閉じる。`--help` では例外を別の文にした(d5b1646c) | all can stay |
| `10 秒`、`10 seconds`、`5 秒`、`5 seconds`、`defaultLimitMenuWait` | Esc のあとの待ちの上限(テストの追加は 40a3abac) | all can stay。残る 5 秒は経緯か別の待ち |
| `2.1.357`、`∷` | エラーの行の頭 | all can stay |
| `Send a message to try again`、`薄い`、`suggestion`、`sendWithoutSuggestion` | 薄い字の案内を下書きに数えない | 文書は all can stay。役割 prompt の 1 件は「Stale, but not a doc」 |
| `retrying in`、`Retrying`、`limit reached`、`waiting for the usage limit` | 新しい再試行の行 | all can stay |
| `usage_limited`、`UsageLimitScreen` | 選択画面と新しい再試行の行を数える | all can stay |
| `seat_screen`、`claude_limit_menu` | 新しいファイル | `AGENTS.md`、仕様、tech-debt に載っている |

## Changed docs

```text
none
```

## Left as they are

| Place | Why it can stay |
| --- | --- |
| `.claude/skills/director/SKILL.md`(と写し)の `resume` の出力を読む手順 | `failed` と終了コード 1、台帳を読めないときの 1、待ちと飛ばしだけの 0 は、コードと合う。`resumed` の記録の失敗は挙げていないが、1 になる場合をここで全部とは言っていない |
| 同じ skill の `API Error:` で始まる行と `Retrying in` の例 | `∷` は行の頭の印で、文は今も `API Error:` で始まる。待ちの文は例として挙げている |
| `.claude/rules/ralph/agent-messaging.md`(と templates/base の写し) | 新しい再試行の行、選択画面、Esc の例外はこのブランチで書いてある |
| `.claude/skills/org/SKILL.md`(と写し)の `send` の行と起動時の段落の「選択の画面には打たない」 | `send` と起動時の画面の話で、Esc の例外は `resume` の利用上限の画面だけにある |
| `docs/specs/2026-11-07-org-seat-resume.md` の FR-2、FR-3、FR-7 の元の文 | 2027-01-01 の改訂が、読み替える所を言っている |
| `docs/specs/2026-08-01-org-runtime.md` の前の改訂の文 | その時点の改訂の記録で、2027-01-01 の改訂が後に続く |
| `docs/tech-debt/README.md:457` と `:515` | 本物の上限の画面を見ていないこと、3 つ目の形の根拠が画面 1 枚であることは、今も変わらない |
| `docs/tech-debt/README.md:464` の (L4) | 選択画面の経路はエラーの文に読むコマンドを含むようになったが、ほかの経路の `failed` に `note:` が出ないのは今も同じ |
| `internal/upgrade/notes/` の 8.2.0.md と 9.0.0.md | 前の版の release ノート |

## Stale, but not a doc

| Place | What is stale |
| --- | --- |
| `internal/cli/org_resume.go:83-85`(`--help` の末尾の文) | 終了コード 1 の条件が「打つのに失敗した、manifest を読めない、`resumed` を記録できない」の 3 つで、ほかは 0 と読める。Esc のあと何も打たずに `failed` になった座席も 1 になる。同じ help の 50 行目付近は exit 1 と書いているので、末尾の文だけが合わない(cd778b5c が文書で直したのと同じ点) |
| `internal/org/prompts/leader.md:197-199` | 立て直した leader が座席の入力欄を見るとき、残った文に数えない薄い案内文の一覧に、codex の 2 つと claude の `Try "…"` しかない。Claude Code 2.1.357 以降が API エラーのあとに出す `Send a message to try again` がなく、leader はこれを残った文と数えるおそれがある |

## 予約外の文書の follow-up

なし
