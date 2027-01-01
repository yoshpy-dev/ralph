# Sync-docs report: watch-stall(issue #390)

- Date: 2027-01-01(UTC。ファイル名の日付は依頼どおり 2027-01-02)
- Plan: docs/plans/active/2027-01-01-watch-stall.md(変えていない)
- Reviewed commit: 116e21e3f2b1be4f7a14bba7fa272c33cfe61fcc
- Base branch: origin/main
- Author: doc-maintainer

このブランチに self-review の report はない。レビューは `docs/reports/review-2027-01-02-watch-stall-reviewer*.md` と `review-xreview-2027-01-02-watch-stall-c1.md` にあるので、`Reviewed commit` には依頼で指定された HEAD を書いた。

`./scripts/run-checks.sh --status` は、編集の前も後も `no result: run ./scripts/run-checks.sh`(終了コード 1)だった。静的検査とテストは打っていない。

## Searched words

| Word | What changed | Result |
| --- | --- | --- |
| `leader_turn_minutes`、`[org.watchdog]` | 新しい設定(既定 30) | README、仕様、ルール、スキル、quality-gates、tech-debt に反映ずみ。`/org` の hook の件の箇条に例外を足した |
| `CAUSE`、`stopped_on_error`、`long_turn`、`idle` | leader の stall の理由の見出し | 反映ずみ |
| `stall_minutes`、`stall`、`停滞`、`無音`、`quiet` | leader の stall の決め方、結果待ちの除外 | `/org` の 1 か所と tech-debt の行を直した。ほかは残せる(下の表) |
| `leader の stall`、`leader's stall` | 同上 | 同上 |
| `30 分`、`30 minutes`、`recurred`、`result_missing` | 立ったままの stall と `result_missing` の出し直し | 反映ずみ。tech-debt の 566 行に、出し直しで watcher がまた起動することを足した |
| `deadman_minutes` | watchdog への 1 行を leader の返事とみなす | 反映ずみ |
| `watch_usage_limit`、`watch_result_missing`、`watch_recurrence`、`watch_scope`、`watch_leader_stall` | 新しいファイル `watch_leader_stall.go` | `AGENTS.md` の repo map に 1 句足した |
| `RunWatchAll`、`watch_usage_limit`(repo map の写し) | 同上 | `docs/architecture/repo-map.md`、`templates/base/AGENTS.md`、両方の `AGENTS.core.md` に同じ並びはないので、足していない |
| `evaluateSeat`、`leaderIsWaiting`、`leaderActedSinceAlert`、`watchEscalationBody`、`readUsageLimitScreen`、`raiseOrClear`、`sendAlert` | 関数の分割と変更(`evaluateSeatStall`、`evaluateLeaderStall`) | tech-debt の 467・492・493・516・566 行に追記した |

## Changed docs

```text
.agents/skills/org/SKILL.md
.claude/skills/org/SKILL.md
AGENTS.md
docs/evidence/watch-leader-stall-live-2027-01-01.md
docs/tech-debt/README.md
templates/base/.agents/skills/org/SKILL.md
templates/base/.claude/skills/org/SKILL.md
```

- `/org` の 4 つの写し: hook の承認の知らせの箇条が「件が resolve されないあいだ、leader が止まっても知らせない」のままだった。`/director` と同じ例外(API エラー、`leader_turn_minutes` を超えた手番)を足した。`internal/org/prompts_notice_test.go` が固定している文は変えていない。
- `AGENTS.md`: `watch_leader_stall.go` を 1 句で足した(cross-review の所見 1)。
- 実機の記録: 3 行目の `30c866e9` にコミットの件名を添えた(所見 2)。
- tech-debt: 解消した行はない。467・492・493・516・566 行の末尾に、この機能で何が条件を満たし、何が直っていないかを追記した。

## Left as they are

| Place | Why it can stay |
| --- | --- |
| `docs/specs/2026-08-01-org-runtime.md` の 2027-01-02 より前の改訂 | 本文を書き換えない決まりで、2027-01-02 改訂の末尾が読み替えを書いている |
| `docs/specs/2026-11-07-org-seat-resume.md:34`、`docs/specs/2026-10-07-org-multi-org-director.md` | 書いた時点の現状と決定の記録 |
| README、`agent-messaging.md`、quality-gates、`/director`、`/org` のその他の箇所 | 機能の差分で直してある。`/director` の hook の箇条には例外が書いてある |
| tech-debt の 380 行と 511 行(解消ずみの行)の leader の待ちの文 | 解消した時点の記録 |
| tech-debt の 455・456・459 行 | 455 と 456 は機能の差分で直してある。459(自動の resume)は変わっていない |
| tech-debt の 88、182、212、358、362、468、483、491、567 行 | 「次に `watch.go` などを触ったら」の型の条件は、満たした可能性がある。どれも解消はしていない。条件を 1 行ずつは確かめておらず、追記もしていない |

## 予約外の文書の follow-up

- なし

## Stale, but not a doc

| Place | What is stale |
| --- | --- |
| `internal/org/prompts/leader.md:1627` | hook の承認の知らせの QUESTION に書かせる文が「この件が resolve されないあいだ、……leader が止まっても知らせない」のままで、API エラーと長い手番の例外がない。`internal/org/prompts_notice_test.go:385` がこの文を固定している。resolve を促す文なので、害は小さい |
