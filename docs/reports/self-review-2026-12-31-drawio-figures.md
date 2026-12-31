# Self-review report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Reviewer: reviewer サブエージェント(`/self-review`)。パイプライン 1 回目(cycle 1)
- Scope: `git diff origin/main...HEAD`(base `dfef00a4`、HEAD `a1cfdba2`)の diff の質。仕様の適合、テストの網羅、文書のずれは見ていない。`.agents/` と `templates/base/` の写しは元と同じとして読んでいない(同期は check-sync の範囲)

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

## Positive notes

- ページと PNG の置き換えは、出力先と同じディレクトリの一時ディレクトリに書いてから `mv` する形で、書き出し、SVG の照合、PNG の署名の確認がすべて済んでから行う。途中で失敗しても元のファイルに触らない
- draw.io が終了コード 0 で部品を落とす前提で、`check`(書き出しの前)と `data-cell-id` の照合(後)の 2 段になっている
- ファイル名は awk の引数にせず stdin で渡し、`--label` と figure id は `ENVIRON` で渡している。`a=b.drawio` やバックスラッシュを含む値が解釈されない
- `count_box` は図ごと、id ごとに数え、inline SVG のページの数え方と文言は変わらない
- テストは偽の `drawio` の設定(`FAKE_MODE` など)が冒頭のコメントにまとまっていて、失敗の場面ごとに「元のファイルが残る」「一時ファイルが残らない」を同じ helper で見ている

## Tech debt identified

| Debt item | Impact | Why deferred | Trigger to pay down | Related plan/report |
| --- | --- | --- | --- | --- |

後回しに決めた項目はないので、`docs/tech-debt/` には足していない。上の LOW を直さずに進める場合は、行き先を台帳に書く。`scripts/drawio-figures.sh` は 830 行で、800 行の目安を少し超える(awk の共通部分と 3 つのサブコマンドで構成されていて、今は分ける理由は弱いと判断した)。

## Recommendation

- Merge: 可。CRITICAL 0、HIGH 0、MEDIUM 0、LOW 6
- Follow-ups: LOW 1、2、3 はスクリプトの小さい直し(または 1 文)、LOW 4、5、6 はスキルの 1 文ずつ
