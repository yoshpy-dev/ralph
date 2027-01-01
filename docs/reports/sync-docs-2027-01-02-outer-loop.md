# Sync-docs report: 繰り返したミスを検査に移し、効果のない文章を減らす仕組みを試す

- Date: 2027-01-02
- Plan: 2027-01-01-outer-loop
- Reviewed commit: 5957162b28453dc844197461df04b33d12af0cf3(reviewer 座席の review-5。根拠は docs/reports/review-2027-01-02-outer-loop-reviewer-5.md)
- Base branch: main
- Author: doc-maintainer

`./scripts/run-checks.sh --status` は作業の前に終了コード 1(`no result: run ./scripts/run-checks.sh`)だった。機能の org はレビューと gate で検査するので、直したあとは打ち直していない。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `outer-loop`、`outer loop`、`Outer loop`、`outer_loop` | スキル `/outer-loop`、`scripts/outer-loop.sh`、`docs/outer-loop/` を足した | AGENTS.md、CLAUDE.md、repo-map.md、tech-debt に記述あり。残してよい |
| `note`、`record-failure`、`list`、`history`、`notice`、`propose`、`proposals`、`accept`、`decline`、`later`、`status` | コマンドを足した | 一般的な語なので `outer-loop` の検索で当たった場所と、スキル、README をコードと読み比べた。README の 1 か所を直した(未決定の案と同じ案も断る) |
| `compare`、`compare.sh`、`--approved-runs`、`--runs`、`--max-runs`、`plugin eval`、`edge-case-rule`、`evals` | 比較を足した | AGENTS.md と repo-map.md の記述は正しい。README とスキルはコードと合う |
| `notes.jsonl`、`failures.jsonl`、`proposals`(記録)、`.harness/state/outer-loop` | 記録の置き場を足した | repo-map.md と README の記述は正しい |
| `protected-rules` | 消さない文章の表を足した | repo-map.md と README の記述は正しい |
| `SessionStart.d`、`PostToolUseFailure`、`RALPH_WIP_CHECKPOINT` | hook の差し込み 2 本。`off` のセッションには知らせを出さない | README の 2 か所を直した(director などにも出ない、`codex exec` の返事にも入る)。ほかは残してよい |
| `verify.d`、`plan-path-citations`、`plans/active/` | 静的検査を足した | AGENTS.md、README.md、repo-map.md、tech-debt の記述は正しい |
| `Finding kinds`、`finding_kinds` | 回数を数える材料になった | docs/insights/README.md とその写し、スキルの記述は残してよい |
| `このリポジトリだけ`、`only for this repo`、`for this repo only`、`Codex equivalents` | この repo だけのスキルを足した | CLAUDE.md の記述は正しい。残してよい |

## Changed docs

```text
docs/outer-loop/README.md
```

直した内容は次の 3 つ。

- 知らせは、座席に限らず `RALPH_WIP_CHECKPOINT=off` が入ったセッション(director を含む)に出ない
- `propose` は、却下された案に加えて、未決定の案と同じ案も断る。「あとで」を選んだ案は未決定のまま残る
- 知らせは `claude -p` に加えて、hook を承認した環境の `codex exec` の最初の返事にも入る(docs/evidence/outer-loop-first-cycle-2027-01-01.md の 5 節)

## Left as they are

| Place | Why it can stay |
| --- | --- |
| `.claude/skills/outer-loop/SKILL.md`、`.agents/skills/outer-loop/SKILL.md` | コマンド、引数、終了コード、段階がコードと合う |
| AGENTS.md の「Outer loop」の節と地図、CLAUDE.md、docs/architecture/repo-map.md | 足したファイルと決まりの説明がコードと合う |
| docs/insights/README.md と templates/base/docs/insights/README.md の「Finding kinds」 | 種類の説明は変わらない。テンプレートの写しには、配らない outer-loop のことを書けない |
| .claude/rules/ralph/git-commit-strategy.md、director のスキル、docs/recipes/ の `RALPH_WIP_CHECKPOINT` | この変数が WIP コミットを止める説明と、ralph が設定する場所の説明で、今も正しい |
| .codex/README.md の `PostToolUseFailure` | Codex にこの event がないという説明で、差し込みの扱いと合う |
| docs/quality/quality-gates.md、docs/architecture/design-principles.md の「Outer loop」 | 検査の層を指す別の意味の語 |
| README.md の `.ralph/local/` の説明 | 拡張の場所の説明で、今も正しい |
| .claude/rules/ralph/ralph-workflow.md のスキルの一覧 | 配るルールなので、この repo だけのスキルは CLAUDE.md に書いてある |

## Stale, but not a doc

| Place | What is stale |
| --- | --- |
| scripts/outer-loop.sh:497(`notice` の出力) | 「指摘の種類」と出すが、数えるのはレビューの指摘のほかに、コマンドの失敗とメモもある。軽い言葉のずれ |

## 予約外の文書の follow-up

なし
