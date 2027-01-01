# Cross-review triage report: watch-stall c1

- Date: 2027-01-02
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: c8b96e300a85586907efcdc1978576848ad4dfbc
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 4
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=2

## Triage context

- Diff: origin/main...c8b96e300a85586907efcdc1978576848ad4dfbc
- Review report: docs/reports/review-2027-01-02-watch-stall-reviewer.md、docs/reports/review-2027-01-02-watch-stall-reviewer-2.md、docs/reports/review-2027-01-02-watch-stall-reviewer-3.md、docs/reports/review-2027-01-02-watch-stall-reviewer-4.md
- Summary: 40 ファイルの差分を読み終えた。HIGH と MEDIUM の所見はない。残った 4 件はどれも LOW で、コードの誤りを指すものはない。HEAD の写しでは、見張り・雛形・設定・scaffold・help のテストが通り、leader の stall と出し直しのテストは `-race` でも通った。ゲート、`go test ./...` の全体、実機の codex の leader は、この TASK では確かめていない。

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|
| 1 | LOW: repo map の `internal/org/` の項に `watch_leader_stall.go` がない。同じ項は `watch_usage_limit.go` や `watch_result_missing.go` を役割つきで挙げているので、leader の stall を決める場所だけが地図から引けない。直し方は、見張りの並びに「`watch_leader_stall.go` が leader の stall を `CAUSE` で決める」と 1 句足すこと | 抜けは事実。動きは変わらず、今ある文に誤りもないので、今の回で直すかは leader が決めてよい。`AGENTS.md` はこの機能の共有のパスなので、sync-docs で直せる | `AGENTS.md:106` |
| 2 | LOW: 実機の記録が、build に使った版を `30c866e9` と書いている。rebase のあと、このコミットは枝の祖先ではなくなり、merge 後の読み手はたどれない。直し方は、コミットの件名 `fix: keep a usage-limited seat from silencing the leader stall` を添えること。今の枝では `37662a90` にあたるが、もう 1 度 rebase すると SHA はまた変わる | たどれないのは事実。`internal/` と `cmd/` の中身は 2 つのコミットで同じなので、記録の結論には響かない | `docs/evidence/watch-leader-stall-live-2027-01-01.md:3` |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 3 | LOW: 見張りが agmsg の履歴を読む回数が増える。返事待ちの ALERT があるあいだは周期ごとに `watchdog` の履歴を読み、結果を送ったあとも `working` のまま動かない座席では、周期ごとにその座席の履歴を読む | 前の 2 つのレビューで挙げ、leader が PR の本文に書くと決めている。読みは 1 周期に座席ごと 1 回まで、行数の上限も 1,000 行で、判定の正しさには関わらない | already-addressed |
| 4 | LOW: stall の件を閉じたあと、leader が手番を 1 つ終えてまた待つと、送信も座席からの行もなければ「閉じたときと同じ様子」と読まれる。`idle` の時計も数え直すので、次の件は 30 分より最大 15 分ほど遅れる | 計画の既知の限界と仕様の改訂に書いてある動きで、通知は遅れても届く。`TestWatch_LeaderStall_AClosedStallComesBackAfter30Minutes` もこの遅れを期待値にしている | context-aware-safe |
