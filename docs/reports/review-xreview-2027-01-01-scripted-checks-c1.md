# Cross-review triage report: scripted-checks c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 4244f7caccd1873e4057980c1ee59a74f5450440
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 4
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=2

## Triage context

- Diff: origin/main...4244f7caccd1873e4057980c1ee59a74f5450440
- Review report: docs/reports/review-2027-01-01-scripted-checks-reviewer.md
- Summary: 差分(148 ファイル)を読み終えた。同じ内容の写し(`.agents` と `templates/base/`)は、元のファイルとの違いだけを見た。所見は 4 件で、重大度はどれも LOW。1 と 4 は、このブランチの `ralph init` で作った一時リポジトリで再現した。静的検査とテストは、この TASK では打っていない

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | LOW: `/pr` の手順 3 で直しをコミットしても、gate の打ち直しを求められない。手順 3 は、secret scan に掛かったら `.gitallowed` に行を足してコミットすること、`.git/info/attributes` の規則を `.gitattributes` に移すことを案内する。`run-checks.sh` はどちらのファイルもコードと同じに扱うので、`--pr-gate` は 0 から 1 に変わる(一時リポジトリで両方とも再現した)。ところが打ち直しの指示は「When you rewrote commits or brought in the base here」の 2 つの場合だけなので、書いてあるとおりに進むと、gate が通さない状態のまま push と PR の作成に進む。直し方: 条件に「コミットを足したとき」を加える。この 2 ファイルは打ち直さなくてよいと決めるなら、その理由を書く | 本当の問題か: はい。受け入れ条件 3 の「古い結果のまま PR に進めない」と、手順の文がずれている。いま直す価値: 迷う。手順 3 の scan と CI の scan は新しい `.gitallowed` でもう一度走るので、見逃されるのは許可の行が広すぎないかをレビューで見ることに限られる。一方で打ち直すと、1 行のために検査とレビューをやり直すことになる。意図して外したのかは、計画、証跡、コミットメッセージに記録がない | `.claude/skills/pr/SKILL.md:45` と、ほかの 3 面の同じ文 |
| 2 | LOW: sync-docs の報告書のファイル名が途中で変わると、`/pr` の Pre-checks 2 が文書の書き換えを見逃す。`synced` は、渡された 1 つのパスの履歴から、今の `Reviewed commit` を最初に書いたコミットを選ぶ。名前を変えると、そのコミットは名前を変えたコミットになり、`/sync-docs` のコミットからそこまでのあいだに入った、一覧にある文書の書き換えが出ない。直し方: `git log` に渡すパスを `'docs/reports/sync-docs-*.md'` にする(review-2 で、この形なら止まると確かめた) | 本当の問題か: はい。review-2 の N1 と同じもので、HEAD でも直っていない。いま直す価値: 迷う。`/sync-docs` のスキルは、後日の打ち直しでもファイル名を変えないと決めている(`.claude/skills/sync-docs/SKILL.md:80`)ので、起きるのは決まりを外れたときだけ。直さないなら、既知の穴として PR の本文に書く | `.claude/skills/pr/SKILL.md:23` と、ほかの 3 面の同じ行 |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 3 | LOW: `docs/roadmap/harness-maturity-model.md:15` のスキルの一覧に、消えた `/verify` と `/test` が残る | 計画の Non-goals が、このファイルを予約の外として変更から外し、残る 1 行を Follow-ups に記録している(`docs/plans/active/2026-12-31-scripted-checks.md:78` と `:267`) | out-of-scope |
| 4 | LOW: 雛形と違う形で書いた重大な指摘を `--pr-gate` が見逃す。正しい形の所見の表が空で残っているとき、見出し `### CRITICAL: ...` や、`Finding` の列がない表の `Critical` は 0 で通った | 表の外に書いた指摘を読めないことは、スクリプトの冒頭に限界として書いてある(`scripts/run-checks.sh:85`)。`/self-review` は重大度を大文字の 4 語に決め、所見を表に書かせる。雛形の表を gate が読めることはテストが確かめている。計画も、取り違えは防ぐが改ざんは想定しないと書く | context-aware-safe |
