# Cross-review triage report: codex-config c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 13bcf407a7d1d32210bede48de8189f52235cb5d
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 3
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=1

## Triage context

- Diff: origin/main...13bcf407a7d1d32210bede48de8189f52235cb5d
- Review report: docs/reports/review-2027-01-01-codex-config-reviewer.md
- Summary: 差分の 8 ファイルをすべて読み終えた。設定の値、テスト、仕様書と tech-debt の注記に、直さないと merge できない誤りはない。残る 2 件はどちらもリリースノートの文の抜けで、PR の本文に書き足せば済む。レビューで見なかった点として、個人の設定との優先順位を codex-cli 0.179.0 の `codex debug prompt-input` で測った(モデルは呼んでいない)。この設定を読むほかのコード(`internal/cli/doctor.go`、`scripts/ralph-worktree.sh`、`scripts/verify.local.sh`)は `model` に頼っていない

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | MEDIUM。手で直す人への文に、`[features]` と `[skills]` という表の名前がない。最上位に足すと警告なしで効かず、2 つとも `[features]` に入れた場合と、`[features]` をもう 1 つ足した場合は、Codex が設定のエラーで起動しない(0.179.0 で確かめた)。直し方は、もとからある `[features]` に 1 行、新しい `[skills]` に 1 行と書き、TOML の例を載せること | 本当の問題。レビューの M1 と同じで、leader が PR の本文で直し、計画は変えないと決めている。このブランチで直すものはないが、PR の本文がまだないので、直ったことは確かめられていない | `docs/plans/active/2027-01-01-codex-config.md:134`、`docs/plans/active/2027-01-01-codex-config.md:135` |
| 2 | LOW。足した 2 つの設定は、個人の設定より優先される。個人の `config.toml` に `omit_skill_descriptions = true` と `max_context_tokens = 3000` を書いても、スキルが 123 件の環境で一覧は 8,182 文字から 35,485 文字に増えた。入力を減らすために個人の側で絞っていた人は、upgrade のあと、その設定が効かなくなる。直し方は、PR の本文に「個人の設定に書いても、プロジェクトの設定が優先される。1 回だけ外すなら `codex -c features.omit_skill_descriptions=true` を付ける」と足すこと(この `-c` で 8,182 文字に戻ることも確かめた) | 本当に起きる。Rollout は、`model` については個人の設定が使われると書くので、この 2 つも同じだと読まれやすい。値を配ることは人が決めていて、設定は変えなくてよい。影響を受けるのは個人の側で絞っていた人だけなので、文を足すかどうかは迷うところ | `.codex/config.toml:55`、`.codex/config.toml:63`、`docs/plans/active/2027-01-01-codex-config.md:130-131` |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 3 | LOW。設定のコメントは `.codex/agents/` のエージェントも `model` を持たないと書くが、それを守るテストがない。`TestTemplateBaseCodexTomlFilesParse` はエージェントの TOML も読むが、`model` があるかは見ない(`internal/scaffold/embed_test.go:279-287`)。エージェントに古いモデル名が書かれると、#391 と同じ失敗がテストを通る | 今の 5 つのエージェントに `model` はなく、引き継ぐことも AC3 で確かめてある。計画がテストに求めたのは配る設定の中身だけ。エージェントにモデルを書くことを禁じるかどうかは、まだ決めていない方針なので、ここでは足さない | out-of-scope |
