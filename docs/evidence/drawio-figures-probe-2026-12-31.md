# draw.io CLIの実測と見本の確認(2026-12-31)

計画`docs/plans/active/2026-12-31-drawio-figures.md`の設計の根拠と、受け入れ条件AC6・AC11の確認の記録です。PNGはコミットしていません。

## 環境

- macOS(Darwin 25.5.0)、Homebrewの`/opt/homebrew/bin/drawio`
- 午前の実測はdraw.io 32.6.10、スクリプトと見本の確認は33.0.9で行った。同時実行の測定で画面を開いたときに、draw.ioが自動で更新されたため

## 壊れた入力でも終了コードは0

`drawio -x -f svg`に渡した結果です(32.6.10)。`check`のD1〜D7は、この表の失敗を書き出しの前に見つけます。

| 入力 | 終了コード | 書き出されたSVG |
|---|---|---|
| 正しい図(箱2つ、線1本) | 0 | 全部の部品がある |
| `<mxGeometry>`のない線 | 0 | 線の`<g>`はあるが、線は描かれない |
| 存在しない接続先(`target="nope"`) | 0 | 線が消える |
| 重なったid | 0 | 2つ目の箱のidが`2`に変わる |
| 属性の中の裸の`<`と`&` | 0 | 図が空になる |
| 存在しない親 | 0 | その箱が消える |
| `html=1`のラベルの`&lt;slug&gt;` | 0 | `<slug>`の文字が消える |
| 知らないオプション(`--nosuch`) | 0 | 黙って無視される |

## 書き出しのふるまい

- `--svg-theme light`を付けないSVGは`light-dark()`を含み、暗い設定のChromeでは暗く描かれる。スクリプトは`--svg-theme light`を付けていて、33.0.9で埋め込んだページに`light-dark()`は残らなかった
- 1枚の書き出しは0.8秒、8枚の同時実行は2.5秒で、draw.ioの画面を開いたままでも成功した
- Codexのsandboxの中では、2.7秒で終了コード134になった。`/plan`と`/pr`がinline SVGに戻る手順は、この場面で使う

## 見本6枚(AC6)

`scripts/drawio-figures.sh check`は6枚とも出力なし、終了コード0です。33.0.9で書き出したPNGを1枚ずつ読み、はみ出し、重なり、箱に届かない矢印がないことを見ました。

| 見本 | 見たところ |
|---|---|
| `easy-before-after.drawio` | 前後の2行、人のアイコン、箱4つ |
| `sequence.drawio` | 4者の生存線、番号つきの呼び出し、破線の返り |
| `state.drawio` | 始点と終点、足した状態、曲がる線のラベルの位置 |
| `data-structure.drawio` | 項目の行とキーの線の高さがそろっている |
| `module-boundary.drawio` | 前後の2面、消した線の✕が箱に重ならない |
| `file-map.drawio` | 3つの面、スライスの印と矢印が重ならない |

## `ralph init`で入るもの(AC11)

このブランチで作った`ralph`で、一時フォルダに`ralph init --yes`を実行しました。`.claude/skills/drawio-figures/`と`.agents/skills/drawio-figures/`、実行権限のついた`scripts/drawio-figures.sh`が入りました。

## 確かめていないこと

- 画面のないLinuxでの本物のdraw.ioの書き出し。CIは偽の`drawio`を使う
- `/spec`がPRに貼った`.drawio.png`から、GitHubが図のXMLを消すかどうか
- 本物の利用者の依頼で`/spec`を最後まで通すこと。図の手順は架空の仕様でPRの直前までなぞった
