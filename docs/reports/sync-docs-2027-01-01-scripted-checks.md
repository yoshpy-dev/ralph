# Sync-docs report: scripted-checks

- Date: 2027-01-01
- Plan: docs/plans/active/2026-12-31-scripted-checks.md
- Reviewed commit: b0417211cb12f9d549eae91bd5818b6ff867efe1
- Base branch: origin/main
- Author: doc-maintainer

## 検査の状態

作業の前の `./scripts/run-checks.sh --status` は終了コード 1(`no result: run ./scripts/run-checks.sh`)。この worktree には `run-checks.sh` の結果がないので、skill の手順 8(直したあとの打ち直し)はしていない。検査を走らせる必要がある。

直したあとに打ったもの:

| コマンド | 終了コード |
| --- | --- |
| `./scripts/check-sync.sh` | 0 |
| `./scripts/check-skill-sync.sh` | 0 |
| `./scripts/check-pipeline-sync.sh` | 0 |
| `./scripts/check-template.sh` | 0 |
| `go test ./internal/cli/ -run 'RetiredOrgStateDir\|RetiredStateDir\|OrgStateDirRefusal' -count=1`(tech-debt を読むテスト) | 0 |

tech-debt が指す `docs/plans/` のパスはすべて実在する。全部のテストは打っていない。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `/verify`、`/test`、`$verify`、`$test`、`skills/verify`、`skills/test`、`Verify (auto`、`Test (auto` | スキルを 2 つ削除 | roadmap の 1 行が古い(follow-up) |
| `verifier`、`tester` | エージェントを 2 つ削除 | 残りは消す必要がない |
| `verify report`、`test report`、`verify-report`、`test-report`、`reports/verify`、`reports/test`、`verify-*`、`test-*`、`review/test`、`Verification artifact`、`Test artifact` | 報告書の種類と雛形を削除 | 予約外の文書と、コードの中の例が古い(下の 2 節) |
| `verify →`、`→ verify`、`verify ->` | 順番の変更 | 該当なし |
| `run-checks`、`--status`、`--pr-gate`、`checks-`、`checks-result` | スクリプトと報告書を追加 | 直す箇所なし。説明はスクリプトの冒頭と合う |
| `run-static-verify`、`run-test`、`HARNESS_VERIFY_MODE` | 呼び出す側が `/verify`、`/test` から `run-checks.sh` に変わった | 直す箇所なし |
| `diff quality`、`spec compliance`、`static analysis`、`behavioral test`、`doc-drift`、`self-review-`、`Reviewed commit`、`Changed docs` | self-review が受け入れ条件も判定する。報告書の形が変わった | 直す箇所なし |
| `finding_kinds`、`Finding kinds`、`--kind`、`insights-append`、`ralph insights`、`backfill` | 欄、フラグ、表を追加 | insights README に backfill の限界を追記(cross-review c2 の 1 件目) |
| `check-pipeline-sync`、`reference files`、`check-template` | 参照ファイルが 6 から 8 に。古い順番の検査と、空のスキルのディレクトリを通す扱いを追加 | quality-gates は更新済み。tech-debt の template 側 CI の行に注記を追加 |
| `post-implementation` | 段の構成の変更 | 直す箇所なし |

## Changed docs

```text
docs/insights/README.md
docs/tech-debt/README.md
templates/base/docs/insights/README.md
```

- insights README(2 つの写しに同じ文): backfill は `checks-*.md` を読まないので、`run-checks.sh` の `verify` と `test` の event を補えない。self-review の報告書は重大度だけで判定するので、`not met` が残っても `pass` になりうる。`internal/insights/backfill.go` を読んで確かめた。
- tech-debt: 「Must pass in CI」の行に 2027-01-01 の注記を足した。このブランチは同じ節の件数だけを変え、配線の不一致は残っている。末尾に backfill の行を 1 つ足した。

## Left as they are

| Place | Why it can stay |
| --- | --- |
| `docs/reports/README.md:32`、`templates/base/docs/reports/README.md:32`(`verify-*.log`) | 検査の log の名前は今も `verify-*.log` |
| `docs/insights/README.md` の phase と `source` の欄の `verify`、`test` | event の phase 名は残り、`run-checks.sh` が書く |
| `.claude/rules/ralph/planning.md:8`、`AGENTS.md:123`(verify plan、test plan) | 計画の雛形に節が残っている |
| `anti-bottleneck`、`audit-harness`、`sync-docs` のスキル、quality-gates の `verifier` | 一般の語と言語 pack の検査器を指す。消えたエージェントではない |
| `README.md` の `verify.yml`、`verify.sh` | CI と言語 pack のファイル名 |
| `.claude/rules/ralph/post-implementation-pipeline.md` の参照先 8 件 | `check-pipeline-sync.sh` の一覧と合う |
| `docs/tech-debt/README.md` の過去の所見にある `/verify`、`/test`、`tester` | 見つけた経緯の記録 |
| `docs/tech-debt/README.md` の「The tech-debt rows whose Trigger a branch meets」の行の Trigger にある `/verify` | `/self-review` と `/sync-docs` でも条件は成り立つ |

## 予約外の文書の follow-up

- `.claude/skills/spec/SKILL.md:99` — 「implementation review/test artifacts」の test の成果物はもうない
- `.agents/skills/spec/SKILL.md:99` — 同上(写し)
- `templates/base/.claude/skills/spec/SKILL.md:99` — 同上(写し)
- `templates/base/.agents/skills/spec/SKILL.md:99` — 同上(写し)
- `.claude/rules/ralph/python.md:11` — 「plan and verify report」の verify report はもうできない
- `docs/plans/README.md:22` — 「review and verify reports」へのリンクを案内している(cross-review c2 の 2 件目)
- `docs/roadmap/harness-maturity-model.md:15` — `/verify` と `/test` を挙げている
- `docs/research/approach-comparison.md:96` — 版管理する成果物に verify reports を挙げている

## Stale, but not a doc

| Place | What is stale |
| --- | --- |
| `packs/languages/python/rule.md:11` | 「plan and verify report」(`.claude/rules/ralph/python.md` の元) |
| `templates/packs/python/rule.md:11` | 同上(写し) |
| `internal/org/prompts/implementer.md:170` | RESULT の例の EVIDENCE が `docs/reports/verify-<slug>.md` |
| `internal/org/prompts/reviewer.md:482` | REVIEW の例が `docs/reports/verify-*.md` を参照 |
| `internal/insights/backfill.go:69-81`、`:246-297` | `checks-*.md` を読まず、self-review の判定に `not met` を使わない(tech-debt に記録) |
