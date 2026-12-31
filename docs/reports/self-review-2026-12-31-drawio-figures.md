# Self-review report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Reviewer: reviewer サブエージェント(`/self-review`)。パイプライン 1 回目(cycle 1)
- Scope: `git diff origin/main...HEAD`(base `dfef00a4`、HEAD `a1cfdba2`)の diff の質。仕様の適合、テストの網羅、文書のずれは見ていない。`.agents/` と `templates/base/` の写しは元と同じとして読んでいない(同期は check-sync の範囲)

- 追記: 下の Findings の LOW 6 件の直し(`git diff b302106d 712ada35`、HEAD `712ada35`)を同じ cycle 1 の中で確かめた。結果は「LOW 6 件の行き先」。今の判定は Recommendation の行

- 追記(直し 2): `/test` の抜けの直し(`git diff 4d91a015 9399c2d6 -- scripts tests/test-drawio-figures.sh .claude`)を同じ cycle 1 の中で見た。HEAD は `97057bb5`(`9399c2d6` の後ろは計画の記録だけ)。結果は「直し 2(D8 から D10)の確認」と Findings の表の 7、8 行目

## Evidence reviewed

- `scripts/drawio-figures.sh` の全文、`scripts/plan-visual.sh` と `scripts/check-template.sh` の差分
- `drawio-figures` スキルの `SKILL.md`、`style.md`、`samples/easy-before-after.drawio`。ほかの見本 5 枚は読んでいない
- `plan`(`SKILL.md`、`diagrams.md`、`template.md`、`visual-template.html`)、`pr`、`spec` の `SKILL.md` の差分
- `tests/test-drawio-figures.sh` の全文、`tests/test-plan-visual.sh` の差分
- `ralph-workflow.md`、`AGENTS.md`、`README.md`、`repo-map.md`、`feature-plan.md`、`embed_test.go` の差分
- 手元で確かめたこと(draw.io は起動していない):
  - 図解ページ `.harness/state/plan-visual/drawio-figures.html`(75 KB)に `page_figure` の label の読みをかけると 0.06 秒、2 倍の大きさで 0.13 秒
  - 同じページに `light-dark`、「Text is not SVG」の案内、重なった `id` はない

## Findings

| Severity | Area | Finding | Evidence | Recommendation |
| --- | --- | --- | --- | --- |
| LOW | exception-handling | 時間切れの後始末の最中に HUP、INT、TERM が来ると、TERM を無視する draw.io の子が残ることがある。watch は `stop_tree` の `sleep 1` の間に `cleanup` の TERM を受けると、`sleep` のあと trap の `exit 0` で終わり、KILL を送らない。wrapper が TERM で先に終わっていれば `_drawio_pid` はもう空で、`cleanup` も止めに行かない。起きるのは約 1 秒の窓だけ | `scripts/drawio-figures.sh:634`(trap)、`:645`(`stop_tree`)、`:660-663`、`:105-112` | `watch_drawio` で `stop_tree "$1"` の前に `trap '' TERM` を置く。`cleanup` の `wait` が KILL の完了まで待つようになる |
| LOW | maintainability | 同じページへの `embed` を並行に走らせると、片方の置き換えが終了コード 0 のまま消えることがある。`page_figure page` が読んでから `mv` するまでにロックがない。`:754` のコメントは、並行の埋め込みが残ると読める。8 枚を描く `/plan` で、agent が `embed` を同じ手番に並べると当たりうる。消えた図は PNG の自己確認で見えるが、読めない agent には見えない | `scripts/drawio-figures.sh:754-759`、`.claude/skills/drawio-figures/SKILL.md` の手順 4 | スキルと `diagrams.md` に「同じページの `embed` は 1 つずつ打つ」と書くのが小さい直し。コメントは「読み直してから `mv` するまでの間は守らない」に合わせる |
| LOW | exception-handling | 欠けた cell の検査が、`grep` 自体の失敗を通す向きになっている。パイプの終了コードは `sed` のものなので、`grep` が 2 で失敗しても `_missing` は空になり、検査を通る。末尾の `\|\| true` は働かない。また `export_svg` は awk の失敗(`scan_figure` の終了コード 2 以上)も「fix the findings above」と報告し、`cmd_check` の扱いと違う | `scripts/drawio-figures.sh:693`、`:684`(比較: `:708-711`) | `grep` の出力を `$_work/missing` に書き、終了コードが 0 と 1 以外なら `die 1` にする。`export_svg` の検査も `cmd_check` と同じ `case` にする |
| LOW | readability | `/pr` の「`.drawio` がなければページの inline SVG を直す」と、`diagrams.md` の「draw.io が書いた `<svg>` は直さない」がぶつかる場面がある。図は draw.io で描いたのに `.drawio` が残っていない場合(手で消した、別の作業ツリーでページだけ写した)で、どちらに従うかが決まらない | `.claude/skills/pr/SKILL.md:39`、`.claude/skills/plan/diagrams.md:84-85` | `/pr` の文に「`<svg>` が draw.io の出力(`data-cell-id` がある)で `.drawio` がないときは、ページの図を全部 inline SVG で描き直す」を足す |
| LOW | readability | `/spec` の手順 8 は「`/pr` の 5.a の `gh` の項、5.b、5.c」を借りるが、5.c の末尾は「Then continue with Step 6」で、`/spec` の手順 6 は出力先の選択なので読み違えうる | `.claude/skills/spec/SKILL.md:166-167`、`.claude/skills/pr/SKILL.md:55` | `/spec` 側に「5.c の最後の Step 6 は `/pr` の手順。ここでは push の確認と worktree の cleanup に進む」と 1 文足す |
| LOW | readability | 「draw.io が動かないとき」の終了コード 1 の分類に、スクリプトが出す 2 つの失敗が入っていない。「the exported SVG has no data-cell-id ... update draw.io」と「draw.io did not write a PNG file」で、`check` は 0 なので 3 番目の項に当たるはずだが、括弧内の例(失敗、60 秒、cell の欠け)には出てこない。前者は打ち直しても直らない | `.claude/skills/drawio-figures/SKILL.md:92-99`、`scripts/drawio-figures.sh:692`、`:804` | 3 番目の項の括弧に 2 つを足す |
| LOW | readability | (直し 2)D10 の説明が検出の範囲より広い。冒頭のコメントは「what else XML does not allow」、usage は「or other broken XML」と書くが、見るのは閉じ忘れ、開始のない終了タグ、属性の重なり、コメントの `--` だけ。属性の間の空白がない `id="a"vertex="1"`、タグの外の裸の `<` と `&`、`</ mxCell>` は所見なし、終了コード 0 だった。draw.io がこれらをどう扱うかは確かめていない | `scripts/drawio-figures.sh:33-37`、`:82` | 「XML の次の 4 つ」と列挙する形にして、「other broken XML」を外す |
| LOW | maintainability | (直し 2)ファイルが 800 行の目安を超えて大きくなった。スクリプトは 919 行、テストは 992 行。`scan_figure` の awk は 1 つのプログラムに D1 から D10 とタグの stack が入っている | `scripts/drawio-figures.sh`、`tests/test-drawio-figures.sh` | この PR では分けなくてよい。次に `check` の規則を足すときに、awk を別ファイルに分けるか、テストを `check` と `embed`/`png` に分ける |

## LOW 6 件の行き先(HEAD `712ada35`)

番号は Findings の表の行の順。6 件とも直った。Findings の表は指摘した時点のまま残す。

| # | 内容 | 結果 | 確かめたこと |
| --- | --- | --- | --- |
| 1 | 時間切れの後始末中のシグナル | 直った(`712ada35`) | `watch_drawio` が `stop_tree` の前に `trap '' HUP INT TERM` を置く。`cleanup` の `kill` は無視され、`wait` が KILL の完了(約 1 秒)まで待ってから watch が 0 で終わる。`: > timeout` と `trap` の間にシグナルが来た場合は、draw.io にまだ TERM を送っていないので `_drawio_pid` が残り、`cleanup` の `stop_tree` が止める |
| 2 | 並行の `embed` で図が消える | 直った(`712ada35`) | スキルに「1 つずつ打つ」を追加。スクリプトはページの写し(`old`)から新しいページを作り、`cmp` で今のページと同じときだけ `mv` する。違えば終了コード 1 でページに触らない。`cmp` と `mv` の間は守らないことがコメントに書いてある。`new` は `cp -p` で作るのでモードは保たれる |
| 3 | `grep` と awk の失敗を通す | 直った(`712ada35`) | `grep` の終了コードを 0(欠けあり)、1(欠けなし)、それ以外(失敗)に分けた。`check_figure` の `die` はサブシェルでない場所から呼ばれるので、そのままスクリプトが終わり、「fix the findings above」は出ない。`cmd_check` の終了コードは 0 と 1 のまま |
| 4 | `.drawio` がないときの `/pr` | 直った(`712ada35`) | `<svg>` に `data-cell-id` があって `.drawio` がなければ、ページの図を全部 inline SVG で描き直す。`diagrams.md` の「draw.io の `<svg>` は直さない」とぶつからない |
| 5 | `/spec` が借りる 5.c の Step 6 | 直った(`712ada35`) | 「番号は `/pr` のもの。Step 6 に進むところは、ここの項 3 に進む」が入った |
| 6 | 終了コード 1 の分類の抜け | 直った(`712ada35`) | 箇条書きが表になった。スクリプトの失敗の文言を順に当てると、`data-cell-id` なしは専用の行、PNG でない出力と比較の失敗は「anything else」の行、2 つの「page changed」は打ち直しの行に入る。行どうしの食い違いはない |

直しが作った新しい問題は見つからなかった。テストの差分は読んだが、実行していない。

## 直し 2(D8 から D10)の確認(HEAD `97057bb5`)

| 見たところ | 結果 |
| --- | --- |
| タグの stack の後始末 | `close_to` が外した段に応じて `CELL`、`CELL_LEVEL`、`LABEL`、`IN_OBJECT` を戻す。自分で閉じる cell と object は stack に積まず、その場で戻す。閉じ忘れの cell の次の cell は、先に `close_to` してから始まる。戻し忘れは見つからなかった |
| 2 ページ目 | タグを積むだけで cell は読まないので、閉じ忘れは D10 に出る。1 ページ目で開いたままの cell は `</diagram>` で閉じる。属性の所見は出ないが、2 ページ以上は D7 で必ず落ちる |
| `cells` モード | 出力の式は変わっていない。正しい図では同じ一覧になる。壊れた図では前の cell の扱いが変わるが、`check` が先に止める |
| D5 があるときに D8 から D10 を出さない | `MISREAD` が立つ 1 ページ目のタグは必ず `check_values` を通るので、D5 なしで所見だけが消えて終了コード 0 になる道はない |
| 所見の文 | どれも cell の id と直す場所が分かる。`</mxCell` の `>` が抜けた図は「closes no open <mxCell>」と出て、抜けた場所そのものは指さないが、止まる |
| テストの fixture | 所見ごとに 1 行の fixture で、名前から意図が分かる。順序のテストの期待値(`'d: D9: '"${_no_size#*: D9: }"`)は少し読みにくい。所見には数えていない |
| スキルの追加の 1 項 | ほかの項と食い違わない |

手元の probe は `check` だけで、draw.io もテストも実行していない。

## Positive notes

- ページと PNG の置き換えは、出力先と同じディレクトリの一時ディレクトリに書いてから `mv` する形で、書き出し、SVG の照合、PNG の署名の確認がすべて済んでから行う。途中で失敗しても元のファイルに触らない
- draw.io が終了コード 0 で部品を落とす前提で、`check`(書き出しの前)と `data-cell-id` の照合(後)の 2 段になっている
- ファイル名は awk の引数にせず stdin で渡し、`--label` と figure id は `ENVIRON` で渡している。`a=b.drawio` やバックスラッシュを含む値が解釈されない
- `count_box` は図ごと、id ごとに数え、inline SVG のページの数え方と文言は変わらない
- テストは偽の `drawio` の設定(`FAKE_MODE` など)が冒頭のコメントにまとまっていて、失敗の場面ごとに「元のファイルが残る」「一時ファイルが残らない」を同じ helper で見ている

## Tech debt identified

| Debt item | Impact | Why deferred | Trigger to pay down | Related plan/report |
| --- | --- | --- | --- | --- |

後回しに決めた項目はないので、`docs/tech-debt/` には足していない。最初の LOW 6 件は直った。ファイルの大きさは Findings の 8 行目。直さずに進めるなら台帳に 1 行足す。

## Recommendation

- Merge: 可(HEAD `97057bb5`)。CRITICAL 0、HIGH 0、MEDIUM 0、LOW 8。うち 6 件は `712ada35` で直り、開いているのは直し 2 の 2 件
- Follow-ups: LOW 7 はコメントと usage の文の直し。LOW 8 は次に `check` を広げるときに分ける
