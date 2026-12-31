# Sync-docs report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Branch: `feat/drawio-figures`
- HEAD: `2cf91f0b`(この回の変更はコミット前)
- Author: doc-maintainer サブエージェント(`/sync-docs`、パイプライン 1 回目)

## 直したもの

| ファイル | 内容 | 理由 |
| --- | --- | --- |
| `drawio-figures/SKILL.md`(4 か所の写し) | description と「Who uses it」の表、置き場所の表に、`diagrams.md` に沿ってページを描く機能の org の leader と `/director` を足した。ほかの図の依頼には使わないという限定は残した | verify V1 |
| `ralph-workflow.md`(root と templates/base)、`docs/architecture/repo-map.md` | 使い手の範囲を同じにした | verify V1 |
| `drawio-figures/SKILL.md` | `/spec` が PNG を `plan-visual.sh open` で開くことを 1 文足した | verify V2。`--help` は変えていない |
| `drawio-figures/SKILL.md` | 「draw.io leaves out what lacks them」を、印のない cell は消え、大きさのない箱は枠が描かれない(文字は残りうる)という書き方にした | verify V11 |
| `pr/template.md`(4 か所) | docs/spec PR では画像の行を `/spec` の図の PNG に置き換えることをコメントに足した | verify V3 |
| `README.md`、`templates/base/ralph.toml`、`internal/config/config.go` | `[plan_visual].opener` が `/spec` の図も開くことを足した。コメントと文だけで、値と動きは変えていない | 計画の申し送り(V6) |
| `docs/recipes/codex-setup.md`(と templates/base) | Codex の sandbox では `$plan` の図が inline SVG になり、`$spec` の図は省かれる | 計画の申し送り(V7) |
| `docs/tech-debt/README.md` | 下の「台帳」 | verify V4・V8、test の残った穴 |
| 計画の `## Progress checklist` | この回の 1 行を足し、review・verify・test の 3 項目に印を付けた | 3 つのレポートがある |

## 台帳

| 行(見出し) | 更新 |
| --- | --- |
| Test gaps of the plan-visual-easy PR | (a)(b)(e) を d96b83e3 で返済として打ち消し。(a) は 10 個の fixture、(b) は templates/base の写しを 9 ページで走らせる検査、(e) は `diagrams.md` の文と 3 件のテストがあることを差分で確かめた。(c)(d) は読み直した結果を足して残した(`/pr` の手順は今は 5.a) |
| Five files went past the 800-line guide | この回に当たったことを足した。`tests/test-plan-visual.sh` 1012 → 1204、`config.go` 1221 行のまま。`scripts/drawio-figures.sh`(920)と `tests/test-drawio-figures.sh`(992)をこの行に加えた |
| The tech-debt rows whose Trigger a branch meets are found by hand | 条件に当たる(800 行の行を計画と self-review が挙げず、verify が見つけた)。返していないことを足した |
| The recipes under `templates/base/docs/recipes/` cite `docs/evidence/` | この回の `codex-setup.md` の編集で当たる。引用は足していないので、行は開いたまま |
| 新しい行 2 つ | `check` が通す、または言い方が狭い間違い(B4 = V10、V12、B5 = V13)と、テストの穴(N1、N3) |

## 確かめ

| コマンド | 終了コード | 結果 |
| --- | --- | --- |
| `./scripts/check-skill-sync.sh` | 0 | 15 skill |
| `./scripts/check-sync.sh` | 0 | PASS |
| `./scripts/check-template-purity.sh` | 0 | PASS |
| `./scripts/plan-visual.sh digest <計画>` | 0 | `c1a9b1d8d813`(承認のときと同じ) |
| `tests/test-drawio-figures.sh` | 0 | 393 件 pass |
| `tests/test-plan-visual.sh` | 0 | 350 件 pass、1 件 SKIP(この Mac には `/Applications` にブラウザがあるので、検出の場合は飛ぶ)。`/test` のコンテナでは 356 件 |
| `go test -count=1 ./internal/config/ ./internal/scaffold/` | 0 | ok |
| `gofmt -l internal/config` | 出力なし | |

`run-verify.sh` は打っていない。

## 直さずに残したもの

- `internal/org/prompts/leader.md` と `.claude/skills/director/SKILL.md`: `diagrams.md` を指していて、`diagrams.md` が draw.io を指す。本文に嘘になる所はない
- `scripts/drawio-figures.sh` の `--help` とコメント(V12)、D9(B4)、失敗の文言(B5): スクリプトは変えない決まりなので、台帳に書いた
- スキルの「When draw.io does not work」の表: B5 の場合に XML を読み直す案は、台帳の新しい行の返し方に入れた
- AC のチェックボックス(V9): 計画は `## Progress checklist` だけを変える決まり。`/pr` の前に付ける
- `/test` が確かめていないもの(`plan-visual.sh` の L4 を壊した写し、CI、画面のない Linux、本物の依頼での通し)は、test レポートに残っている

## 判定

文書は差分と合っている。次は `/cross-review`。
