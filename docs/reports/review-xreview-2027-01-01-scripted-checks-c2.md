# Cross-review triage report: scripted-checks c2

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: b0417211cb12f9d549eae91bd5818b6ff867efe1
- Base: origin/main
- Cycle: 2/2
- Total reviewer findings: 4
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=2

## Triage context

- Diff: origin/main...b0417211cb12f9d549eae91bd5818b6ff867efe1
- Review report: docs/reports/review-2027-01-01-scripted-checks-reviewer.md
- Summary: 差分(149 ファイル)を読み終えた。同じ内容の写し(`.agents` と `templates/base/`)は、元のファイルとの違いだけを見た。所見は 4 件で、重大度はどれも LOW。c1 の WORTH_CONSIDERING 2 件は 60958b03 で片付いている。検査から `--pr-gate` までの流れは一時リポジトリでもう一度動かし、計画と違う動きはなかった。所見 1 も一時リポジトリで再現した。静的検査とテストは、この TASK では打っていない

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | LOW: `ralph insights backfill` が、新しい形の報告書を正しく読めない。(a) backfill はファイル名の先頭で種類を決め、`verify-` と `test-` は読むが、`checks-` は知らない名前として黙って飛ばす。`jq` がないと `run-checks.sh` は event を残さず、そのあと backfill を打っても「1 reports scanned, 0 derivable events」で終わった。検査の event を報告書から補う手段がなくなる。(b) self-review の報告書では重大度だけを見るので、`not met` の条件が残る報告書を `pass` と記録する。`/self-review` が自分で書く event は `fail` なので、食い違う。直し方: `checks-` の報告書から `verify` と `test` の event を 1 件ずつ作り、`not met` の行があれば `fail` にする。今回は直さないなら、README の文に読めないものを書き足し、`docs/tech-debt/README.md` に 1 行残す | 本当の問題か: はい。`docs/insights/README.md:188` は、event がないときに backfill が報告書から作ると書いていて、この変更のあとは `verify` と `test` で成り立たない。計画、証跡、tech-debt に記録はない。いま直す価値: 迷う。event は残せなくても先へ進む扱いで、PR の判定は event を読まない。backfill の help は、対象を過去の報告書と書いている。文書に限界を書くだけなら、検査の結果は古くならない | `internal/insights/backfill.go:69-81`、`:117`、`:291`、`docs/insights/README.md:188` とその `templates/base/` の写し |
| 2 | LOW: `docs/plans/README.md:22` が、計画から「review and verify reports」へリンクするように案内している。verify の報告書は、この変更でなくなる。直し方: 「checks and self-review reports」に改める | 本当の問題か: はい。書いてあるとおりにしようとしても、リンク先の報告書ができない。いま直す価値: 迷う。直すのは 1 行だが、計画の Affected areas にこのファイルはなく、予約の外かもしれない。予約の外なら、所見 3 と一緒に PR の follow-up に書けば足りる。下流には配られていない | `docs/plans/README.md:22` |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 3 | LOW: 予約の外の文書に、消えたものの名前が残る。`docs/roadmap/harness-maturity-model.md:15` の `/verify` と `/test`、`.claude/rules/ralph/python.md:11` と pack の `rule.md:11` の「verify report」 | roadmap の 1 行は、計画が Non-goals と Follow-ups に書いている(`docs/plans/active/2026-12-31-scripted-checks.md:78` と `:267`)。Python の規則と pack は、予約の外なので PR の follow-up に書くと leader が決めている | out-of-scope |
| 4 | LOW: 表の外に書いた重大な指摘(見出し `### CRITICAL: ...` など)を `--pr-gate` が見逃す。c1 の所見 4 と同じもの | スクリプトの冒頭に限界として書いてある(`scripts/run-checks.sh:84-86`)。`/self-review` は所見を表に書かせ、雛形の表を gate が読めることは `tests/test-run-checks.sh` の `case_gate_templates` が確かめている | context-aware-safe |
