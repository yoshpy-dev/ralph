# Test report: drawio-figures

- Date: 2026-12-31(`run-verify.sh` は 14:15:24〜14:37:11 JST)
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Tester: tester サブエージェント(`/test`)。パイプライン 1 回目(`cycle-count.json` は cycle 1)
- Scope: HEAD `5f0e3e09`、base は origin/main `dfef00a4`。`./scripts/run-verify.sh` を 1 回通し、AC12 の実行と `run-test.sh` の代わりを兼ねた。`run-verify.sh` は静的な検査とテストの両方を全言語で走らせる。`run-test.sh` はテストだけを変更のあった言語で走らせるが、この差分では `.drawio` の拡張子が分類になく、範囲が full に広がる(`detect-changed-languages.sh` の出力は `scope=full`)。打つテストは同じなので、`run-test.sh` は別には打っていない。ほかに、本物の draw.io での見本の書き出し、`ralph init`、壊した写し 21 通りを回した
- Evidence: `docs/evidence/test-2026-12-31-drawio-figures.log`(gitignore の対象)。`run-verify.sh` の出力の後ろに、この回のほかの結果を足した。wrapper 自身の log は `docs/evidence/verify-2026-12-31-051525.log`

結果: `run-verify.sh` は終了コード 1 で、AC12 は満たしていない。落ちた 3 本のシェルテストは origin/main でも同じ所で落ち、原因はこの Mac の設定にある。この差分が原因の失敗はない。

## Test execution

| Suite / Command | Tests | Passed | Failed | Skipped | Duration |
| --- | --- | --- | --- | --- | --- |
| `./scripts/run-verify.sh`(all、full) | 下の 3 行の合計 | — | シェル 3 本 | 2 | 1,307 s、終了コード 1(`==> Some verifiers failed.`) |
| 静的な検査(shellcheck、同期、gofmt、golangci-lint、secret scan) | — | 全部 | 0 | 0 | 上に含む |
| `tests/test-*.sh` | 47 本 | 44 本 | 3 本 | 2 件(下) | 約 11 分 |
| `go test ./...` | 11 パッケージ | 11 | 0 | 0 | 約 11 分。`internal/org` 650.2 s、`internal/cli` 638.1 s。`(cached)` は 0 |

Skip の 2 件は、ブラウザの自動検出(`test-plan-visual.sh`)と、2.41 より古い本物の git の場合(`test-secret-scan-branch.sh`)で、どちらも前の回と同じ。

この差分に関わるテストはすべて通った。

| テスト | 結果 |
| --- | --- |
| `tests/test-drawio-figures.sh`(新規) | 279 件すべて pass。単独では 22 s |
| `tests/test-plan-visual.sh` | 350 件すべて pass |
| `tests/test-check-template.sh` | 61 件すべて pass |
| `tests/test-pr-owner-lookup.sh`、`tests/test-skill-insight-cycle.sh` | 20 件ずつすべて pass |
| `internal/scaffold`(必須スクリプトの一覧)、`internal/org`(leader と director の雛形) | ok |

### 本物の draw.io と `ralph init`(Test plan の Integration)

- draw.io 33.0.9 で、見本 6 枚を `check`、`png`、`embed` に通した。すべて終了コード 0。PNG は幅 2242 px で、図の XML を含む。1 枚あたり `png` は約 3 s、`embed` は約 1 s
- `embed` は空白を含むパスのページで試した。置き換えた `<svg>` の外は 1 バイトも変わらず、2 回目の結果も同じ。cell の id はすべて SVG にあり、`light-dark` と「Text is not SVG」は 0 件。6 枚を入れたページの `lint` は終了コード 0
- PNG 6 枚と、ページを `shot` で撮った 2 枚(`overview`、`detail-4`)を読んだ。はみ出し、重なり、箱に届かない矢印はない
- HEAD で作った `ralph` の `init --yes` は終了コード 0。`scripts/drawio-figures.sh` は `-rwxr-xr-x` で元と同じ。スキルは `.claude/` と `.agents/` に 8 ファイルずつ入り、元と同じ。そのプロジェクトの中で `embed` と `lint` も通った

## Coverage

- Statement / Branch / Function: シェルスクリプトを測る道具がないので、数字はない。Go の変更はテストの 1 行だけ
- Notes: 代わりに `scripts/drawio-figures.sh` を 1 か所ずつ壊した写しで `tests/test-drawio-figures.sh` を走らせた。落ちるはずの対照 3 通りは 3 つとも落ちた。テストがないと見て選んだ 18 通りは、18 とも通ってしまった(下の Test gaps)。18 は疑わしい所だけを選んだ数で、テスト全体の検出率ではない

## Failure analysis

3 本とも、テストのファイルも試す対象のスクリプトも、この差分では変わっていない。origin/main を `git archive` で一時フォルダに出して同じ 3 本を打つと、同じ所で落ちた。

| Test | Error | Root cause | Proposed fix |
| --- | --- | --- | --- |
| `test-detect-changed-languages.sh`「no ralph on PATH writes nothing on stderr」(235/236) | stderr に `rm: Claude Code's rm check ran 200 times, …` | Claude Code が Bash の PATH の先頭に置く `rm` の確認用スクリプト(作成日は 12-24)。テストは `command -v rm` で見つけたそれを `exec` で包み、その包みだけの PATH で走らせる。確認用スクリプトは次の `rm` を探して包みに戻り、200 回で止まる | `rm` だけは包まず `ln -s "$(command -v rm)"` にする。その形に変えた写しは 236/236 で終了コード 0。`rm` の確認は働いたまま |
| `test-xreview-helpers.sh`「3f. no ralph on PATH writes nothing on stderr」(52/53) | 同上 | 同上 | 同上。変えた写しは 53/53 で終了コード 0 |
| `test-secret-scan.sh`(5 件 pass のあと中断) | 「range added secret exits 1」の準備の `git commit` が失敗し、`set -e` で終わる | git の個人設定にある pre-commit の hook(`hook.dena-secret-scan`、gitleaks)が、偽の token のコミットを止める。設定ファイルの更新日は 11-30。この場合だけは、設定を切り離す節より前にある | この場合を、設定を切り離す節の後ろに移す(未実行)。hook を外して試すことはせず、この 1 件だけを抜いた写しを走らせて、残りの 122 件が pass、終了コード 0 になるのを見た。同じ `--range` の検査は、残りの中に何件もある |

2 本の `rm` の件は Claude Code の Bash から打ったときだけ起きる。`test-secret-scan.sh` の件は、この Mac ならふつうの端末でも起きるはず(未確認)。CI にはどちらの設定もないので通ると見ているが、これも未確認。

Go のテストに失敗はなく、打ち直しもしていない。

## Regression checks

| Previously broken behavior | Status | Evidence |
| --- | --- | --- |
| inline SVG のページの `lint` の判定が変わらない | OK | `test-plan-visual.sh` 350 件 |
| leader と director の雛形が `diagrams.md` と `visual-template.html` を指す | OK | `internal/org` ok |
| 時間切れの後始末中の TERM で draw.io の子が残る(self-review LOW 1) | OK | 直しを外した写しは「the child of draw.io is gone」で落ちる |
| 並行の `embed` で図が消える(self-review LOW 2) | OK | `cmp` を外した写しは 4 件落ちる |

## Test gaps

### テストが見ていない分岐

どの行も、その 1 か所を壊した写しで 279 件がすべて通った。今のスクリプトの動きは正しい。G16 のほかは、案の fixture で元と写しの結果が分かれることも確かめた。

| # | 重さ | 見ていない分岐(行は `scripts/drawio-figures.sh`) | 壊れたときに起きること | 塞ぐ fixture の案 |
| --- | --- | --- | --- | --- |
| G1 | MEDIUM | draw.io の案内がない SVG の扱い(`:587`) | 終了コード 0 のまま、ページに `<?xml` から始まる壊れた中身が入る。`html=1` のラベルがない図では、33.0.9 も案内を書かないので、実際に通る | 偽の `drawio` に案内を書かない設定を足し、`embed` の結果をバイト単位で比べる |
| G2 | LOW | `</svg>` のない SVG(`:586`) | 途中で切れた SVG がページに入る | 最後の `</svg>` を落とす設定。終了コード 1 でページは前のまま |
| G3 | LOW | ページの `<script>` の中を読まない(`:524`) | 中の `<figure id=…>` を数えて「2 figures」で止まる | `<script>/* <figure id="fig-a"> */</script>` を前に置いたページ |
| G4 | LOW | 自分で閉じる `<style/>`(`:524`) | 後ろの図が見つからない | 前の図の `<svg>` に `<style/>` を入れたページ |
| G5 | LOW | id のない cell を欠けと数えない(`:468`) | 正しい図が「left out cells」で止まる | `id` のない箱を 1 つ持つ図の `png` |
| G6 | LOW | 2 段以上うえが隠れている cell(`:421-424`) | 同上 | 隠したレイヤーの中のグループの中の箱を `FAKE_DROP` で落とす |
| G7 | LOW | 親が輪になった図(`:421` の `n < NCELL`) | `check` が終わらない | `p` の親が `q`、`q` の親が `p` の図の `check` |
| G8 | LOW | `target` も点もない線の D4(`:446`) | 所見が出ない(`source` の側だけテストがある) | `source` だけを書いた線 |
| G9 | LOW | draw.io が残すタグの一覧(`:315`) | `<div>` や表のラベルに誤った D6 が出る。今のテストが使うタグは `br`、`b`、`font` だけ | 一覧のタグを全部並べたラベルで、出力なしを見る |
| G10 | LOW | `png` の出力先がディレクトリ(`:811`) | 中に `figure.png` を作って終了コード 0 | `x.png/` を作ってから `png` |
| G11 | LOW | 書き込めない既存の PNG(`:816`) | 読み取り専用のファイルを置き換えて終了コード 0 | `chmod 444` の PNG へ `png` |
| G12 | LOW | `embed` に無い図を渡す(`:755`) | 終了コードは 1 のまま、「fix the findings above」と誤って案内する | 無いファイルで `embed` し、「figure not found」を見る |
| G13 | LOW | HUP と INT(`:123`) | bash の sh では終了コードだけが変わる。dash では後始末も飛ぶはず(未確認) | TERM の場合を HUP でも回す |
| G14 | LOW | 元の cell の一覧を作る awk の失敗(`:706`) | 一覧が空になり、cell が欠けた図を通す | `mode=cells` のときだけ失敗する awk と `FAKE_DROP` |
| G15 | LOW | `png` の 2 回目の起動だけが失敗(`:822`) | 失敗した PNG で前のものを置き換える | `png` のときだけ、PNG を書いてから 3 で終わる設定 |
| G16 | LOW | 閉じない引用符の扱い(`:185`) | 結果が変わる入力を作れていない | 優先しない |
| G17 | LOW | ページは書けるがディレクトリに書けない(`:721`) | 何もせずに終了コード 0 で終わりうる | `chmod 555` のディレクトリのページへ `embed` |
| G18 | LOW | `png` の知らないオプション(`:797`) | 打ち間違いを黙って無視する(`embed` の側はテストがある) | `png … --scal` |

ほかに、`tests/test-drawio-figures.sh:699`(「the watch slept during that run」がちょうど 2)は時間に頼る。偽の `drawio` の 0.4 s の実行が 1 s を超えると 3 になる。この回の 23 回では落ちていないが、重い機械では揺れうる。1 以上を見れば足りる。

### 本物の draw.io で見つかった、スクリプトの穴

`check` が何も出さない図を本物の draw.io 33.0.9 に通した。どれも AC2 の 7 種類の外にあり、AC の違反ではない。

| # | 重さ | 図 | 結果 | 直し方の案 |
| --- | --- | --- | --- | --- |
| B1 | LOW | `vertex="1"` を書き忘れた箱 | 箱が描かれないのに `embed` は終了コード 0。SVG に空の `<g data-cell-id="n-new-b"/>` が残るので、欠けの検査を通り、`lint` も箱と数える | `value` があって `vertex` も `edge` もない cell を所見にする |
| B2 | LOW | `<mxGeometry>` がない箱、幅と高さがない箱 | 枠が消えて文字だけが残り、終了コード 0 | D3 を箱にも広げ、`width` と `height` を見る |
| B3 | LOW | `</mxCell>` の閉じ忘れ、同じ属性が 2 つ、コメントの中の `--` | `embed` は 1 で止まり、ページは前のまま。ただし文言は「left out cells」か「draw.io failed (exit 1)」で、スキルの表の最後の行に当たる。XML の書き間違いなのに、ページの図を全部 inline SVG で描き直すことになる | 前の `mxCell` が閉じる前に次が始まったら所見にする。属性の重なりも同じ |

INFO: ページがシンボリックリンクのとき、`embed` はリンクを普通のファイルに置き換え、リンク先は古いまま残る。`/plan` のページはリンクではないので、今の使い方では起きない。

### 確かめていないこと

- この Mac の設定がない環境(CI、画面のない Linux)での `run-verify.sh`
- draw.io 33.0.9 のほかの版と、Codex の sandbox での動き
- 本物の依頼で `/plan`、`/spec`、`/pr` を最後まで通すこと。GitHub が PNG の中の XML を消すかどうか
- `scripts/plan-visual.sh` の L4 を壊した写し。この回は `scripts/drawio-figures.sh` だけを見た

## Verdict

- Verdict: fail(AC12 が未達。`./scripts/run-verify.sh` は終了コード 1)
- Pass: この差分に関わるテスト、Go の全パッケージ、静的な検査、Integration の項目(見本 6 枚と `ralph init`)
- Fail: シェルテスト 3 本。原因はこの Mac の設定で、origin/main でも同じ所で落ちる
- Blocked: `/pr` に進むには、次のどちらかを人か orchestrator が選ぶ。(1) 上の Proposed fix でテストの準備を直し、`run-verify.sh` を打ち直す。直しは 3 本で 1 か所ずつ。(2) 3 本を既知の失敗として PR 本文に書き、CI の結果で判断する
- 残ったもの: 背景で起動したプロセスはすべて終わった。一時フォルダは消した
- Insight event: `./scripts/insights-append.sh --slug drawio-figures --flow standard --phase test --verdict fail --cycle auto --source skill` で 1 行
