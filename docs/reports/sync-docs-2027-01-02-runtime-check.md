# Sync-docs report: 利用者が選んだ機能にだけ、アプリを起動して操作する確認を作る

- Date: 2027-01-02
- Plan: 2027-01-01-runtime-check
- Reviewed commit: 751021fca5d0fc11139a97fe78b1488bd757eb52(reviewer 座席の cross-review の 2 回目。根拠は docs/reports/review-xreview-2027-01-02-runtime-check-c2.md)
- Base branch: main
- Author: doc-maintainer

`./scripts/run-checks.sh --status` は作業の前に終了コード 1(`no result: run ./scripts/run-checks.sh`)だった。機能の org はレビューと gate で検査するので、直したあとは打ち直していない。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `runtime-check`、`runtime check`、`Runtime check`、`runtime_check` | スキル `/runtime-check`、`scripts/runtime-check.sh`、SessionStart の hook、`.ralph/local/` の下の確認を足した | AGENTS.md、README.md、repo-map.md、ルール、`/plan`、`/pr`、definition-of-done.md、codex-setup.md、手順書はコードと合う。README.md の「Hooks」の core の一覧に知らせがなかったので足した |
| `check-plan`、`Type: feat`、`pr-line`、`動作の確認`、`未整備` | 計画の 1 行と PR の本文の 1 行を足した | ルール、スキル、手順書の記述はコードと合う |
| `proposed`、`answer`、`save`、`built`、`prove`、`status` | コマンドを足した | 一般的な語なので `runtime-check.sh` の検索で当たった場所と手順書をコードと読み比べた。直すところはない |
| `cli.sh`、`server.sh`、`drive-terminal`、`playwright-config`、`playwright-feature` | 見本を足した | スキルの外では `.ralph/local/runtime-check/README.md` の `drive-terminal` だけで、正しい |
| `feature.spec`、`playwright.config.mjs` | 計画にあった見本の名前は使わない | 文書に古い名前は残っていない |
| `AskUserQuestion` | 提案は表の行の番号で聞く | 提案をこの道具で聞くと書いた文書はない |
| `test.d`、`.ralph/local` | 動作の確認をテストと一緒に走らせる | 置き場と走る場面の記述はコードと合う |
| `SessionStart`、`session_start_context` | SessionStart の差し込みが 1 本増えた | README.md を直した。`.codex/README.md` は下の follow-up |
| `RALPH_PRIMARY_CLI`、`CLAUDE_CODE_SESSION_ATTENDED` | hook が読んで、黙る条件にする | 手順書の記述はコードと合う。ほかは残してよい |
| `docs-only`、`docs only`、`only docs`、`文書だけ` | `detect-changed-languages.sh` が `.ralph/local/runtime-check/answers` を文書と数える | `docs/quality/quality-gates.md` の文書のファイルの並びに足りない。下の follow-up |
| `auto-invoked`、`/drawio-figures`、`/audit-harness`、`/outer-loop` | スキルが 1 つ増えた | スキルの一覧には `runtime-check` が入っている |

## Changed docs

```text
README.md
```

直した内容は 1 つ。「Hooks」の節の、core の `.d/` に最初から入っているものの並びに、動作の確認の提案の知らせを足した。

## Left as they are

| Place | Why it can stay |
| --- | --- |
| AGENTS.md の `docs/recipes/` の行 | 例の並びで、全部を挙げる行ではない |
| docs/specs/ の 2026-10-07、2026-11-06、2026-11-12 の `RALPH_PRIMARY_CLI`、`/org` のスキル、isolated-herdr-server.md | 変数を pane に渡すことと、その目的の説明で、読む側が hook の 1 つ増えても正しい |
| .codex/hooks/README.md の `SessionStart` | 知らせを出す hook があるという大まかな説明で、今も正しい |
| .claude/skills/plan/diagrams.md と README.md の「docs-only」の計画 | 図を省ける計画の話で、言語の判定の数え方ではない |
| internal/upgrade/notes/9.0.0.md | 過去のリリースの記録 |
| .claude/rules/ralph/subagent-policy.md の「always inline」の節 | 変えていないスキルの話。`runtime-check` は subagent に任せない |

## Stale, but not a doc

なし

## 予約外の文書の follow-up

- docs/quality/quality-gates.md: 「docs only」のときの文書のファイルの並び(`*.md`、`docs/`、`.harness/`)に `.ralph/local/runtime-check/answers` がない
- templates/base/docs/quality/quality-gates.md: 同上(写し)
- .codex/README.md: 「Hooks」の節で、`SessionStart` と `UserPromptSubmit` が動かすものを `session_start_context.sh` と `prompt_gate.sh` だけ挙げていて、`runtime_check_notice.sh` がない
- templates/base/.codex/README.md: 同上(写し)
