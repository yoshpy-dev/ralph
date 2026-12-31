# Cross-review triage report: explain-skill c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: e5e556f96ac13d192836d4fd753da7a08b190711
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 2
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=0

## Triage context

- Diff: origin/main...e5e556f96ac13d192836d4fd753da7a08b190711
- Review report: docs/reports/review-2026-12-31-explain-skill-reviewer.md
- Summary: 差分(12 ファイル、追加 1,855 行)を読み終えた。4 つの `SKILL.md` と 2 つの `ralph-workflow.md` は、それぞれ差分が同じ。所見は 2 件で、どちらもコードやスキルの誤りではない。1 件はすでに同じ名前のスキルを持つプロジェクトへの知らせの抜け、もう 1 件は検索が断られたときの手順の抜け。

疑って確かめ、所見にしなかったもの:

- **図の手順がリポジトリに書き込まないか**: `scripts/drawio-figures.sh` の `check` と `png`、`scripts/plan-visual.sh` の `open` は、渡した出力のパスと一時フォルダのほかには書かない
- **プロジェクトの hook が、スキルの勧めるコマンドを止めないか**: S3 の試行は hook を止めて行ったので、別に確かめた。手順 3 と 5 のコマンドと、`--no-verify` や `reset --hard` の文字を探す `git log -S`、`git grep`、`gh pr list --search` の計 21 個を `ralph-dispatch.sh PreToolUse` に渡し、どれも止められなかった
- **スキルを名前で並べた場所の書き漏れ**: 一覧を持つのは `ralph-workflow.md` の 2 つの写しと `docs/architecture/repo-map.md` で、どれにも `explain` がある。スキルごとの登録が要るテストや検査はない
- **`gh issue view --comments`**: PR と同じく、コメントだけを出す。`SKILL.md:73` の説明と合う

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | **MEDIUM: 同じ名前のスキルをすでに持つプロジェクトでは、`ralph upgrade` が毎回 3 で終わり、配っている CI の検査も落ちる。どこにも書いていない。** `explain` はありふれた名前で、下流が自分の `.claude/skills/explain/SKILL.md` を持っていることがありうる。v9.1.0 で init した一時プロジェクトに自作の `explain` を置き、この HEAD の `ralph upgrade` を打って確かめた。自作のファイルは残り、2 回とも終了コード 3 になった。manifest に記録がないので、`ralph eject` と `ralph adopt` はどちらも断る。`.agents/skills/explain/SKILL.md` には ralph の版が入るので、`check-skill-sync.sh` が description の違いで落ちる。この検査は、配っている `verify.yml` が走らせる。自作のスキルをよそへ移すと、upgrade も検査も 0 に戻った。README と計画のリリースノートの項目は、個人のスキル(`~/.claude/skills/explain/`)だけに触れている。**直し方**: PR の本文の「リリースノートの項目」に、「プロジェクトに自作の `.claude/skills/explain/` か `.agents/skills/explain/` があるときは、upgrade の前に別の名前へ移す」と書く。README の 112-114 行に同じことを 1 文足してもよい | 本当の問題で、実測した。いま直すかは迷う。利用者のファイルは壊れず、upgrade の出力が「よそへ移してから打ち直す」と案内する。新しいスキルを配るときにいつも起こる動きで、`explain` の名前は分割計画で決まっている。足りないのは知らせだけで、おもな直し先の PR の本文はこれから書く。README だけの直しなら、S3 の一巡はやり直さなくてよい | `README.md:112-114`、`docs/plans/active/2026-12-31-explain-skill.md:240`(項目の元)、`internal/upgrade/replaceplan.go:422-439`(動きの元)、`templates/base/.github/workflows/verify.yml:20` |
| 2 | **LOW: 検索が断られたか、出力が途中で切れたときに、読める文書を読まないまま答えを書くことがある。** `SKILL.md` で、断られたあとの読み直しに触れるのは 159 行の `git` の文だけで、しかも Claude Code の欄にある。S3 の 3 巡目の C2 では、`grep` の出力が先頭の 2KB で切れ、次の `grep` が断られたあと、`Read` で読める 2 つの文書を読まなかった。そのうち 1 つに、尋ねられた理由の一部があった。85 行の理由の例にも「コマンドが断られた」がなく、C2 は読まなかった理由を書いていない。**直し方**: 手順 3 の 64-66 行に「When a search is refused, or its output is cut, narrow it or read the file itself, a part at a time, before you count the place as unread.」を足し、85 行の例に「a command that was refused」を足す | 本当の問題だが、いま直すかは迷う。答えは「読んでいない」と書き、「記録がない」とは言い切らなかったので、利用者を誤らせていない。同じ巡の C1 と C3 は読み直せた。直すと S3 の一巡がやり直しになり、1 回の一巡では効き目を確かめきれない。この 1 件のためだけには直さず、PR の follow-up に書くことを勧める。ほかの理由で `SKILL.md` を直すときは、一緒に直す | `.claude/skills/explain/SKILL.md:64-66`、`:85`、`:159`(ほかの 3 つの写しも同じ) |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
