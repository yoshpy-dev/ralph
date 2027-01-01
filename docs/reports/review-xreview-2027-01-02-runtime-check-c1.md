# Cross-review triage report: runtime-check c1

- Date: 2027-01-02
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 7d56d822321e0bc4247f345609187993329fdb36
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 3
- After triage: ACTION_REQUIRED=2, WORTH_CONSIDERING=1, DISMISSED=0

## Triage context

- Diff: origin/main...7d56d822321e0bc4247f345609187993329fdb36
- Review report: docs/reports/review-2027-01-02-runtime-check.md(直しのレビューは同じ日付の -fix、-proposal、-numbers、-dash)
- Summary: スクリプト、hook、スキル、見本、ralph 自身の確認、`/plan`・`/pr`・文書の差分を読み直した。`tests/test-runtime-check.sh` は共通の部分、節の並べ方、日付を比べる行を読み直した。残りの節は、前のレビューで読んだときから変わっていない。A1 と A2 は、前のレビューのどれでも見落としていた

## ACTION_REQUIRED

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| A1 | compatibility | HIGH。`ralph init` か `ralph upgrade` をしただけで、配った先の `npm test` や `eslint .` が落ちる。見本の `feature.spec.mjs` を Vitest と Jest 30 がテストとして拾い、`playwright.config.mjs` を ESLint が検査する。詳細は下 | 実物で再現した。main 版では通り、このブランチへの upgrade のあとだけ落ちる。動作の確認を断った人や、Web でない Node のプロジェクトにも起きる。見本の名前を変えれば直る | `.claude/skills/runtime-check/samples/feature.spec.mjs:1`、`.claude/skills/runtime-check/samples/playwright.config.mjs:9`(4 つの写し)、`internal/scaffold/skill_runtime_check_test.go:38`、`internal/scaffold/skill_runtime_check_test.go:142` |
| A2 | compatibility | MEDIUM。見本どおりに Web の確認を作ると、そのファイル `.ralph/local/runtime-check/<feature>.spec.mjs` も Vitest が拾って落ちる。詳細は下 | 実物で再現した。A1 で見本の名前だけを直しても残る。同じ直しの中で済む | `.claude/skills/runtime-check/samples/feature.spec.mjs:2`、`.claude/skills/runtime-check/samples/playwright.config.mjs:7`、`.claude/skills/runtime-check/samples/server.sh:328`(4 つの写し) |

### A1 の詳細

小さな Node のプロジェクトを作り、main の版で `ralph init --yes`、続けてこのブランチの版で `ralph upgrade` をした。設定は、それぞれの道具の既定のまま。

| 道具 | main の init のあと | このブランチへの upgrade のあと |
|---|---|---|
| Vitest 5.1.2、3.2.7 | 通る | 落ちる。`Cannot find package '@playwright/test'` |
| Jest 30.5.2 | 通る | 落ちる。`Must use import to load ES Module` |
| Jest 29.7.0 | 通る | 通る(`.mjs` を拾わない) |
| ESLint 10.17.0(推奨の規則だけ) | 通る | 落ちる。`'process' is not defined` |
| Playwright 1.66.1(`testDir` を決めていない) | 自分のテストだけ | 見本の 2 件も一覧に入る。走らせれば、利用者のアプリに対して見本のテストが動く |

どの道具も `.claude/` と `.agents/` の下を既定で除かない。見本は両方に入るので、2 件ずつ落ちる。

typescript の言語パックを入れたプロジェクトでは、`./scripts/run-test.sh` も終了コード 1 になった。この場合は `run-checks.sh`、`ralph org gate`、CI も止まる。テストや lint の対象を `src/` などに絞っているプロジェクトには当たらない。

main の `templates/base/` には JavaScript と TypeScript のファイルがないので、この問題はこのブランチで初めて入る。Go のテスト(142 行目)は、言語の判定に当たらない名前かどうかだけを見ていて、`.mjs` を許している。

直し方の案:

1. 配る見本から、JavaScript の拡張子と `.spec` を外す。たとえば `playwright-feature` と `playwright-config` にする。この名前に変えると、Vitest 5、Jest 30、ESLint、Playwright のどれも元どおりになった
2. Go のテストで `.mjs` を許さないようにする。`templates/base/` の全体に JavaScript と TypeScript のファイルがないことを見ると、次に足すファイルでも防げる
3. `SKILL.md` の 85 行目の表と、Go のテストの一覧(38、39 行目)の名前をそろえる

### A2 の詳細

Vitest と `@playwright/test` の両方を入れたプロジェクトで、見本を `.ralph/local/runtime-check/search.spec.mjs` に写すと、`vitest run` が終了コード 1 になった。作るモデルは `run-test.sh` の失敗で気づけるが、利用者の Vitest の設定を変えて避けるおそれがある。

直し方の案:

1. 写す先の名前を `<feature>.check.mjs` にし、Playwright の設定に `testMatch: '*.check.mjs'` を足す。この形で Vitest は通り、Playwright の一覧には確認の 1 件だけが出た
2. 設定の先頭に `import process from 'node:process';` を足す。作ったファイルも ESLint の推奨の規則を通る
3. 見本のコメントにある `*.spec.mjs` を、新しい名前にそろえる

`SKILL.md` で変わるのは表の名前だけになる。T2(Playwright の確認を 1 つ作る回)は見本の名前と設定を使うので、新しい名前で 1 度走らせるのがよい。ほかの回をやり直すかは leader が決める。

## WORTH_CONSIDERING

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| W1 | edge-case | LOW。テストは始まりに 1 度だけ今日の日付を読み、あとで `runtime-check.sh` が書いた日付と比べる。UTC の日付が変わる瞬間(日本時間の 9 時)をまたぐと落ちる | 問題は本当にある。始まってすぐ日付が変わる形を作ると、D の節の 3 件が落ちた。通しは 39 秒なので、当たるのは 1 日に 1 分足らず。打ち直せば通るので、いま直すかは迷う。直すなら、比べる前に日付を `<date>` に置き換える | `tests/test-runtime-check.sh:79` |

## DISMISSED

| # | Kind | Reviewer finding | Dismissal reason | Category |
|---|------|-------------------|------------------|----------|

## 確かめたこと

repo の外の clone(`7d56d822`)で打った。ゲートの代わりではない。

- **main との重なり**: #399 が足した検査(計画のパスを書かない検査、`check-sync.sh`、`check-template-purity.sh`)は、どれも終了コード 0
- **テスト**: `tests/test-runtime-check.sh` は 579 件が通り、失敗 0。hook の配線、必須のファイルの一覧、`go test ./internal/scaffold/ ./internal/upgrade/` も通った
- **ralph 自身の確認**: `init`、`upgrade`、`doctor` が通り、7 秒。`doctor --strict` は、道具の多い `PATH` でも少ない `PATH` でも終了コード 0 だった

見ていないのは、GitHub Actions での実行、この repo の `./scripts/run-test.sh` の通し、新しい名前にした見本で Playwright を実際に走らせること(一覧だけを見た)、Go のテストの案。
