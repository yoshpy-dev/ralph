# Walkthrough: drawio-figures

- Date: 2026-12-31
- Plan: docs/plans/archive/2026-12-31-drawio-figures.md
- Base: main dfef00a4

差分は 91 ファイル、約 7,500 行。スキルとスクリプトは同じ中身を 4 か所(スクリプトは 2 か所)に置くので、写しと報告を除くと 30 ファイル、約 3,100 行になる。そのうち約 1,200 行はテスト。`.agents/` と `templates/base/` の写しは `check-skill-sync.sh` と `check-sync.sh` が比べているので、`.claude/skills/`、`scripts/`、`tests/` だけを読めば足りる。

## 1. 何が変わるか

`/plan` の図解ページの図は、エージェントが HTML の中に SVG を手で書いていた。`/spec` の最終確認には図がなかった。この変更のあとは、見本の `.drawio` を写して直し、draw.io の CLI で書き出した図を、`/spec`・`/plan`・`/pr` で使う。draw.io がない環境では、`/plan` と `/pr` は今までの inline SVG に戻り、`/spec` は図を省いて理由を伝える。

## 2. 先に読むファイル

1. `.claude/skills/drawio-figures/SKILL.md`: 誰がどのコマンドを使うか、`.drawio` の置き場所、draw.io が動かないときの見分け方
2. `scripts/drawio-figures.sh`: `check`・`embed`・`png` の 3 つ
3. `.claude/skills/plan/diagrams.md` の「Drawing the figures」と「Inline SVG only」
4. `.claude/skills/spec/SKILL.md` の「The spec figure」
5. `.claude/skills/pr/SKILL.md` の手順 5.a
6. `scripts/plan-visual.sh` の `count_box` と `check_easy`(lint の L4)

## 3. `embed` の流れ

1. `check_figure`(756 行)が XML だけを読み、間違いを 10 種類(D1〜D10)調べる。1 件でもあれば draw.io を起動せずに 1 で終わる
2. `run_drawio`(726 行)が draw.io を起動する。`watch_drawio` が 60 秒で止める
3. `export_svg`(768 行)が、描くはずの cell の id と、SVG の `data-cell-id` を比べる。足りなければ 1 で終わる
4. `inline_svg`(639 行)が SVG を整え、`cmd_embed`(800 行)がその図の `<svg>` だけを置き換える。書き込みは一時ファイルを経るので、途中で失敗してもページは前のまま

2 回調べるのは、draw.io の CLI が、XML が壊れていても部品の欠けた図を終了コード 0 で出すため。`png` も 1〜3 は同じ。

## 4. 注意して見てほしい所

- **`scan_figure`(323 行)**: XML を awk で読む。draw.io が保存する形と、手で書く形の両方を読めるかを見てほしい。正しい図を止めないことは、見本 6 枚と計画の図 4 枚、draw.io が保存した形の fixture で確かめた
- **スキル名**: 参考にしたスキルと同じ `explanatory-diagrams` にはしていない。Claude Code は同じ名前なら個人のスキルを優先するので、個人で入れている人の環境では ralph の決まりが読まれなくなる
- **起動する場面**: `description` を、`/plan`・`/spec`・`/pr` の図の手順と、機能の org の leader・`/director` の図解ページに絞った。「図にして」という頼みには使わない
- **参考元との関係**: https://github.com/nntto/skills にはライセンスの表記がない。文章と見本は写さず、リンクだけを載せた

## 5. 先に読むテスト

- `tests/test-drawio-figures.sh`(393 件): 偽の `drawio` を PATH に置いて動かすので、draw.io のない CI でも走る
- `tests/test-plan-visual.sh`: L4 の draw.io の場合。あわせて、`docs/tech-debt/README.md` に残っていた lint のテストの穴も塞いだ

## 6. 残したもの

- `relative="1"` と書いた大きさのない箱は、`check` と `embed` を通り、枠のない図になる。書き出した PNG を読む手順で気づける
- 属性の間の空白の抜けなどは、`check` を通って書き出しで止まる。そのときの文からは書き間違いだと分からない
- `scripts/drawio-figures.sh`(920 行)と、そのテスト(992 行)は 800 行の目安を超えた
- どれも `docs/tech-debt/README.md` に行がある
