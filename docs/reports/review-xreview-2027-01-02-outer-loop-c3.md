# Cross-review triage report: outer-loop c3

- Date: 2027-01-02
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 603e4f2bc7c3f336473105e2173ef5ddc1ecc23b
- Base: origin/main
- Cycle: 3/3
- Total reviewer findings: 0
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=0, DISMISSED=0

## Triage context

- Diff: origin/main...603e4f2bc7c3f336473105e2173ef5ddc1ecc23b
- Review report: docs/reports/review-2027-01-02-outer-loop-reviewer-5.md(その前は review-4、review-3、review-2、review-2027-01-01 の 4 本)
- Summary: 差分を読み終えた。所見はない。2 回目の所見 3 件は 5957162b で直っている

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|

## 確かめたこと

2 回目の A1 は、本物の報告書で動かしていなかったために見落とした。今回は読むだけで済ませず、写しの repo で次のことを試した。

### セッションの開始

本物の報告書と本物の core hook を使い、`ralph-dispatch.sh SessionStart` を通して打った。

| 場面 | 知らせ |
|---|---|
| 今の報告書だけ | 出ない |
| 別の仕事の報告書を 1 つ足し、`edge-case` が 2 つの仕事に出た | `startup` と `clear` で 1 行出る。`resume` と `compact` では出ない |
| 同じ状態で、座席の pane(`RALPH_WIP_CHECKPOINT=off`) | 出ない |
| `later edge-case` のあと | 出ない |

`notice` は 0.43 秒で終わった。メモと失敗の記録を 2,000 件ずつ入れると 1.1 秒、`later` で 2,000 件を対応済みにしたあとは 2.7 秒だった。今の記録は数件なので、問題にしない。

### CI に近い環境

Ubuntu 24.04(bash 5.2、jq 1.7、mawk、shellcheck 0.9.0)で、root でない利用者が、GitHub Actions の pull request と同じ変数(`GITHUB_BASE_REF=main` など)を付けて打った。

| 打ったもの | 結果 |
|---|---|
| `tests/test-outer-loop.sh` | 740 件が通過、失敗 0、飛ばした検査 0 |
| `tests/test-check-sync.sh`、`tests/test-template-purity.sh` | 終了コード 0 |
| `scripts/check-sync.sh` | 終了コード 0 |
| `10-plan-path-citations.sh` | 終了コード 0。比べた先は origin/main の a055cff2 |

検査を打つ workflow は `verify.yml` だけで、`fetch-depth: 0` で履歴を全部取る。`release.yml` は検査を打たない。

### ほかの作業への影響

- 計画を `archive/` に移したあとも、新しい検査は通る
- まだ merge されていない `feat/runtime-check` と `fix/watch-stall` にこのブランチを取り込むと、衝突はなく、新しい検査は通り、知らせは出ない

### 記録の扱い

- 30 万字の 1 行と、2 万行の出力を `record-failure` に渡すと、2 秒以内に終わり、残す行は 160 字以内に収まる。壊れた文字が混ざっても止まらない
- 同じ種類の案 2 つに続けて答えても、回数は二重に減らない。そのあと 1 件では出ず、2 件で知らせが出る
- 報告書の `Kind` の欄に空白を含む文を書いても、知らせには出ない。その行は飛ばし、標準エラーに場所を出す

足した行に、個人のパス、会社名、本物のメールアドレスはなかった。コミットに帰属の行はない。

## merge のあとに見えること

main の worktree には、同じ種類のメモがすでに 2 件以上ある。merge のあと、main で最初に新しく開くセッションでは知らせが 1 行出る。これは実際の記録によるもので、A1 の再発ではない。

## 確かめていないこと

- GitHub Actions での実行と、フルの test
- codex の座席で `note` や `propose` を打ったときの実際の動き
- `compare` の実行。有料なので打っていない
