# sync-docs: explain-skill

- Date: 2027-01-01
- 対象: `git diff origin/main...HEAD`(HEAD `f0cc9956`、issue #383)
- 計画: `docs/plans/active/2026-12-31-explain-skill.md`(変更していない)

## 結果

予約したパスの中に、直すべきずれはなかった。ファイルは 1 つも変えていない(この report を除く)。

`explain` の `SKILL.md` は 4 つの写しとも `18dd80f4a15385a6ba069a91406f9da77d5e8bc2` で、試行の記録に書いたハッシュと同じである。試行の一巡をやり直す必要はない。

## 確かめたこと

- スキルを名前で並べる場所: `.claude/rules/ralph/ralph-workflow.md` とその `templates/base/` の写し、`docs/architecture/repo-map.md`、`README.md` には `/explain` が載っている
- `AGENTS.md`、`templates/base/AGENTS.md`、`.codex/README.md`、`docs/recipes/`、`docs/quality/` には、全スキルを列挙して `explain` の追記が要る箇所は見つからなかった。`AGENTS.md` に `explain` の使いどころを足さないことは、計画で決まっている
- スキルの数を本文に書いた箇所は、調べた範囲(スキル名を 5 つ以上含むファイルの一覧と、スキルの数の grep)では見つからなかった
- `README.md` の「Every step in the loop ... is auto-invoked」と「`/release` is the only manual-trigger skill」は、今も正しい

## 検査

| コマンド | 結果 |
|---|---|
| `./scripts/check-skill-sync.sh` | ok(16 スキル) |
| `CLAUDE_ROOT=templates/base/.claude/skills CODEX_ROOT=templates/base/.agents/skills ./scripts/check-skill-sync.sh` | ok(15 スキル) |
| `./scripts/check-sync.sh` | PASS(DRIFTED 0、ROOT_ONLY 0) |

Go のテストと静的解析は打っていない(コードを変えていないため)。

## スキル本文について気づいた点

cross-review の 2 件目(`docs/reports/review-xreview-2027-01-01-explain-skill-c1.md`、LOW)にある、検索が断られたか出力が切れたときの読み直しの手順は、`SKILL.md` に今もない。明らかな誤りではないので、変えていない。別の理由で `SKILL.md` を直すときに一緒に直すのがよい。

## 予約外の文書の follow-up

- `.claude/skills/drawio-figures/SKILL.md`: 説明文の「ほかの図の頼みには使わない」、「Who uses it」の表、置き場所の表、draw.io が使えないときの一覧に、`/explain` で図を頼まれた場合がない
- `.agents/skills/drawio-figures/SKILL.md`: 同上(上の写し)
- `templates/base/.claude/skills/drawio-figures/SKILL.md`: 同上(上の写し)
- `templates/base/.agents/skills/drawio-figures/SKILL.md`: 同上(上の写し)
- `README.md`(`ralph upgrade` の箇条書き): drift したパスへのテンプレート側の変更も advisory diff に記録すると書いているが、`internal/upgrade/replaceplan.go` の `classifyCore` は drift を `plan.Drift` にだけ入れ、`internal/upgrade/report.go` はハッシュの表だけを書く。この機能より前からあるずれ
- `README.md`(`explain` の段落): 個人のスキルには触れているが、プロジェクトに自作の `.claude/skills/explain/` か `.agents/skills/explain/` がある場合に触れていない。cross-review の実測では、`ralph upgrade` が終了コード 3 で終わる(今回は再実行していない)。PR の本文のリリースノートの項目にも入れるのがよい
- `README.md`(`explain` の段落): 「Codex does not always start it on its own」は、issue #388 の直しが入ったら見直す
