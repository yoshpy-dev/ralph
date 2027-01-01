## Summary

<!-- このPRが何をするかを1〜3行で。 -->

## 全体図

<!-- /plan の図解ページの全体図を /pr が --attach で載せる。/spec の docs/spec PR では、下の画像の行を /spec の図の PNG(.harness/state/specs/<date>-<slug>.drawio.png)に置き換えて同じように載せる。載せられないとき、図がないときは理由を 1 行書く。 -->

![全体図](.harness/state/plan-visual/<slug>-overview.png)

## Background

<!-- なぜこの変更が必要か。背景や問題を簡潔に。 -->

## Changes

<!-- 主な変更点を領域ごとにまとめる。 -->

## In scope

<!-- このPRでカバーする範囲。 -->

## Out of scope

<!-- 意図的に対象外とした項目。後続タスクに送るもの。 -->

## Verification

<!-- 検査(run-checks.sh の静的検査とテスト)と /self-review の結果サマリ。レポートへのリンクを含む。計画助言と cross-review は、走ったかどうかと、飛ばしたときの理由を 1 行ずつ書く。「動作の確認」の行は、`./scripts/runtime-check.sh pr-line` が出した行に置き換える。何も出なければ消す。 -->

- Checks: `docs/reports/checks-<date>-<slug>.md`
- Self-review: `docs/reports/self-review-<date>-<slug>.md`
- Plan advisory: <ran (<reviewer>) | incomplete (<reason>) | skipped (<reason>) | not recorded>
- Cross-review: <ran (<reviewer>) | incomplete (<reason>) | skipped (<reason>) | not recorded> (`docs/reports/cross-review-triage-<slug>.md`)
- 動作の確認: 未整備(提案に答えていない: <name>)

## Risks

<!-- 既知のリスク、影響範囲、ロールバック方針。 -->

## Notes for reviewers

<!-- レビューで特に見てほしい箇所、設計上の判断理由など。 -->

## Related links

- Plan: `docs/plans/archive/<slug>.md`
- Closes #__ISSUE__

<!--
Issue reference rule:
- Use `Closes #<number>` only when this PR fully completes the issue.
- Use `Refs #<number>` for partial work or related follow-up that should keep the issue open.
- For multiple issues, repeat the keyword for each issue: `Closes #123, closes #456`.
- GitHub closing keywords only work in normal PR body text, not in HTML comments, code blocks, or block quotes.
-->

## Walkthrough

<!-- 大規模差分 (>500行) の場合は docs/reports/walkthrough-<date>-<slug>.md へのリンクを記載 -->
<!-- 小規模差分の場合はこのセクションを削除 -->
