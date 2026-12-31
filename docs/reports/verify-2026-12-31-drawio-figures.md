# Verify report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Verifier: verifier サブエージェント(`/verify`)。パイプライン 1 回目(`cycle-count.json` は cycle 1)
- Scope: `git diff origin/main...HEAD`(origin/main dfef00a4 から HEAD a7a8a72d まで、77 ファイル)。仕様への適合(AC1〜AC11 と、AC12 の静的な側)、静的解析、文書のずれを見た。テストは走らせていない(`/test` の担当)。diff の質は self-review の担当
- 再検証(同じ cycle 1): `git diff 5f0e3e09 -- scripts tests .claude docs/plans` を、HEAD 97057bb5 に `scripts/drawio-figures.sh` と写しの未コミットの変更(コメントと `--help` の D10 の説明)を足した作業ツリーで見た。静的解析と、変更が触る AC2・AC3・AC4・AC6 を打ち直し、下の行を今の結果に書き換えた。ほかの AC と文書の行は a7a8a72d で確かめたままで、その対象のファイルは 5f0e3e09 から変わっていない。まとめは「再検証(D8〜D10)」
- 3 回目(同じ cycle 1、範囲は `/sync-docs` の差分): HEAD 2cf91f0b に、コミット前の `/sync-docs` の変更と `docs/reports/sync-docs-2026-12-31-drawio-figures.md` を足した作業ツリーで見た。前回(ef7c404b)からの差はこれと test・self-review のレポートだけで、スクリプトとテストは変わっていない。まとめは「`/sync-docs` の差分の検証」。所見の今の状態もそこの表が正で、下の「所見」の表は見つけた時点の文を残す
- Evidence: `docs/evidence/verify-2026-12-31-drawio-figures.log`(gitignore の対象)。`run-static-verify.sh` の出力と probe の結果。再検証と 3 回目の分は末尾に足した。wrapper 自身の log は `docs/evidence/verify-2026-12-31-050450.log`(1 回目)

## Spec compliance

「met」は、実装を読んだうえで、この回に打ったコマンドか目で見た結果で確かめたという意味。テストの名前は、固定するテストがあることを読んで確かめたもので、通ることは `/test` が見る。probe はリポジトリの外の一時フォルダで行い、draw.io(33.0.9)は `scripts/drawio-figures.sh` からだけ動かした。

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: スキルが 4 か所にあり、同期の検査が通る。参考元の文章と見本を含まず、出典と「写していない」ことを書いている | met | `diff -r` で `.claude/skills/drawio-figures/` と 3 つの写しが同じ(各 8 ファイル)。`check-skill-sync.sh` は 15 skill で rc=0、`check-sync.sh` は DRIFTED 0 で rc=0。出典は `SKILL.md:148-154`(リンク、「No text, table, or sample is copied from it」)。参考元との照合は下の「参考元との照合」 |
| AC2: `check` が 7 種類の所見を 1 行 1 件で出して 1、問題がなければ無出力で 0 | met(所見は 10 種類に増えた) | 手で作った図で確かめた。重なった id は D1、存在しない親は D2、`<mxGeometry>` のない線は D3、存在しない接続先は D4、裸の `<` と `&` は D5、`&lt;slug&gt;` は D6、図形なしは D7 で、どれも rc=1。所見が 2 つある図は 2 行。正しい図と、`&amp;lt;slug&amp;gt;` と書いた図は無出力で rc=0。所見は stdout に出て、stderr は空。9399c2d6 で D8〜D10 が加わったあとも、D1〜D7 の図 12 個の出力と終了コードは前の版(5f0e3e09)と同じ。計画の AC2 は 7 種類のままで、10 種類になったことは Progress checklist に書いてある。テスト: `tests/test-drawio-figures.sh:366-553` |
| AC3: 所見があれば書き出さずに 1、draw.io がなければ 2、失敗・60 秒・cell の欠けは 1 で、出力先は前のまま | met | 偽の `drawio` を PATH の先頭に置いて `embed` と `png` を打った。所見あり、終了コード 3、0 で終わるがファイルなし、cell の欠けはどれも rc=1。draw.io なし(`DRAWIO_APP` の行だけ変えた写しと `PATH=/usr/bin:/bin`)は rc=2。止まらない `drawio` への `embed` は 63 秒で rc=1 になり、偽の `drawio` のプロセスも残らなかった。どの場合もページと PNG は `cmp` で前と同じで、一時ファイルも残らない。再検証では、終了コード 3、ファイルなし、cell の欠け、draw.io なしを打ち直して同じ結果だった。D8・D9・D10 の図も `png` は rc=1 で、ファイルを書かない。60 秒の件は打ち直していない(`drawn_cells` から後ろの行は 5f0e3e09 と同じ)。実装は `scripts/drawio-figures.sh:706-786`、置き換えは `:844-849` と `:895-897`。テスト: `:664-945` |
| AC4: `embed` がその図の `<svg>` だけを置き換え、2 回目も同じ結果。明るい配色、案内なし、`aria-label` | met | 本物の draw.io で、`visual-template.html` の写し(空白を含むパス)の 3 つの図に埋め込んだ。`overview` に 2 回埋め込んだ結果は `cmp` で同じ。3 つとも、置き換えた `<svg>` の前と後ろのバイト列は埋め込みの前と同じ。`light-dark` は 0 件、`color-scheme: light` あり、「Text is not SVG」と `svg-export-text-problems` は 0 件。`--label 'a "b" & <c>'` は 1 回だけエスケープされて入り、`--label` なしでは前の値が残った。再検証では、テンプレートの写しの `overview` と 2 つの図だけの小さいページに 2 回ずつ埋め込み、同じ結果だった。ページも読む共通の字句解析(`TAG_AWK`)が変わったので、`--` を含むコメント、図を含むコメント、属性の重なり、開始のない終了タグをページに置いて前の版と比べ、できたページは同じバイト列だった。テスト: `:555-683` |
| AC5: lint が draw.io の `n-*` の cell を箱と数え、6 つ以上と 0 個で L4。inline SVG の判定は変わらない | met | 本物の draw.io で書き出した図では、箱 5 つは rc=0、6 つは `overview: L4: 6 boxes (cell id n-*), at most 5`、0 個は `overview: L4: no box: …` で rc=1。origin/main の `plan-visual.sh` と HEAD のものを、inline SVG の 5 ページ(両方の版のテンプレート、箱 10 個、パスあり、箱なし)にかけ、終了コードも出力も同じ。実装は `scripts/plan-visual.sh` の `count_box` と `check_easy` |
| AC6: 見本がすべて `check` を通り、書き出した PNG に崩れがない | met | 6 枚とも `check` は無出力で rc=0(D8〜D10 を含む今の版でも同じ)。今の作業ツリーのスクリプトで 6 枚を `png` に通し(rc=0、幅 2242 px)、並べて読んだ。文字のはみ出し、重なり、箱に届かない矢印はない。1 回目には、`overview` と `detail-1` は、ページに埋め込んだものを `shot` で撮って同じ見た目になることも確かめた |
| AC7: `/plan` の手順 10 と `diagrams.md` が、置き場所、`embed` の打ち方、使えないときの描き方を書いている | met | `.claude/skills/plan/SKILL.md:70`(10.b)と `:72`(10.d)。`diagrams.md:70-91`「Drawing the figures」に置き場所とコマンドと戻り方、`:93-109`「Inline SVG only」に inline SVG の決まり。戻るかどうかの見分け方は `drawio-figures/SKILL.md:91-114` の表 |
| AC8: `/pr` が、`.drawio` があれば直して `embed`、なければページの SVG を直す。撮り方と貼り方は変わらない | met | `.claude/skills/pr/SKILL.md:39`(5.a)。`.drawio` がなくても draw.io が書いた `<svg>`(`data-cell-id` がある)なら全部を inline SVG で描き直す分岐がある(self-review の LOW 4 の直し)。撮り方の行(`:42`)は括弧の説明が 1 つ増えただけで、コマンドは同じ。5.b と 5.c は変更なし |
| AC9: `/spec` が、描くかを決め、見せ、PR に貼る。理由を言う。置き場所と片付けを場合ごとに書いている | met | `.claude/skills/spec/SKILL.md:60`(手順 4)、`:64`(手順 5)、`:99`(手順 8)と、`:111-178`「The spec figure」。承認の前はリポジトリの外(`:135-139`)。直しの依頼 `:152-154`、取り消し `:155-156`、Issue-only `:160-161`、PR `:162-173`、`/plan` への引き渡し `:174-175`。貼る PNG の置き場所 `.harness/state/specs/` は gitignore の対象(`git check-ignore`) |
| AC10: draw.io のない環境で `/plan` と `/pr` が今と同じに動く | met(手順の文と、終了コードと、見本の確かめ) | `embed` は draw.io がなければ 2 で終わり、ページは変わらない(AC3)。0 以外で終わったときの手順は `drawio-figures/SKILL.md:91-114`。`visual-template.html` の差分は、コメント、凡例の 2 つ、線の CSS だけで、inline SVG の見本の行は消えていない。戻り先のページ(HEAD のテンプレート)は lint が rc=0。draw.io のない環境で `/plan` を最後まで通すことはしていない |
| AC11: `ralph init` のプロジェクトに、スキルとスクリプト(実行権限つき)が入る | met | HEAD で作った binary の `init --yes`(rc=0)で、`.claude/` と `.agents/` の `skills/drawio-figures/` が元と同じ 8 ファイル、`scripts/drawio-figures.sh` は `-rwxr-xr-x`。`ralph` 9.0.0 で作ったプロジェクトを HEAD の binary で `upgrade` しても同じものが入った(rc=0、created 17、updated 15)。必須の一覧は `scripts/check-template.sh:54` と `internal/scaffold/embed_test.go:76` |
| AC12: `./scripts/run-verify.sh` が通る | met(この Mac を除く) | `./scripts/run-static-verify.sh` は 3 回とも rc=0。テストを含む結果は test レポートを読んだもので、`/verify` では打っていない: 設定のない Debian 13 のコンテナでは、81169db1 の `run-verify.sh` が終了コード 0。この Mac では、origin/main でも落ちる 3 本のために 1 で終わる。CI の結果はまだない |

参考元との照合(AC1、`/tmp/ed-upstream` の 5 ファイル):

- `SKILL.md`、`style.md`、見本 6 枚、`diagrams.md`、`plan`・`pr`・`spec` の `SKILL.md`、`drawio-figures.sh` を、語の並びで参考元と比べた。続けて 6 語以上が一致したのは、見本の XML の属性名の並び 1 か所(6 語)だけ。見出し、style の文字列、ラベルに同じものはなく、同じ色は白(`#ffffff`)だけ
- 参考元は日本語、こちらは英語なので、語の照合では翻訳は見つからない。両方を通して読み、文章の構成、表の項目、見本の題材が違うことを確かめた。重なるのは、図の種類を示すものから選ぶことと変更を色で示すこと(どちらも Credit に書いてある)、それに draw.io の仕様に当たるところ(書き出しのオプション、`<` の二重のエスケープ、遷移のラベルの UML の書き方)
- ブランチに画像などのバイナリのファイルはない

## 再検証(D8〜D10)

手で作った図 27 個を、前の版(5f0e3e09)と今の作業ツリーの版の `check` に通して比べた。

| 図 | 前の版 | 今の版 |
| --- | --- | --- |
| 正しい図、D1〜D7 の図 12 個、`layer` を足した図、線の上のラベル(`relative="1"`)、ふつうのコメント、引用符の書き間違い(D5)に別の間違いを重ねた図(計 17 個) | それぞれの rc | 出力も終了コードも同じ |
| `vertex` も `edge` もない cell | rc=0 | D8 で rc=1 |
| `<mxGeometry>` のない箱、幅と高さがない箱、高さだけない箱 | rc=0 | D9 で rc=1 |
| `</mxCell>` の閉じ忘れ、余分な `</mxCell>`、同じ属性が 2 つ、コメントの中の `--`、`-->` のないコメント | rc=0 | D10 で rc=1 |
| 属性の間に空白がなく、タグの外に裸の `&` と `<` がある図 | rc=0 | rc=0(コメントのとおり、見つけない) |

- 見本 6 枚と、計画の図解ページの図 4 枚(`.harness/state/plan-visual/drawio-figures/*.drawio`)は、今の版でも無出力で rc=0
- `check` が見つけない書き間違いを本物の draw.io に通すと、属性の間の空白がない図とタグの外の裸の `<` は「left out cells」、裸の `&` は「draw.io failed (exit 1)」で、どれも `png` は rc=1、ファイルは書かれなかった。ここで使った図は `<mxfile><diagram>` で包んだもの。見本と同じ `<mxGraphModel>` から始まる図では、裸の `&` は終了コード 0 で欠けもない(3 回目に確かめた)。self-review の LOW 7 が「確かめていない」としていた点の答えになる

説明と実装の突き合わせ:

| 説明 | 実装と合うか |
| --- | --- |
| スクリプトの冒頭のコメントの D8(根と `layer` は除く)、D9(`relative="1"` は大きさがいらない) | 合う(`check_cells` の `:513-514`、`start_tag` の `:461-464`)。ただし、線の上のラベルでないふつうの箱も、`relative="1"` があれば見逃す(V10) |
| 同じコメントの D10(4 つの列挙)、`--help` の D10 | 列挙した 4 つは合う。列挙にない `-->` のないコメントも D10 になる(V12) |
| 同じコメントの「引用符の書き間違い(D5)があれば D8〜D10 は出さない」 | 合う。実装の条件はもう少し広く、値のない属性(`vertex` だけ)でも出さない(V12) |
| `drawio-figures/SKILL.md` の「箱には `vertex="1"` と幅と高さ、線には `edge="1"`」 | 決まりは合う。続く「draw.io leaves out what lacks them」は、大きさのない箱では枠だけが消えて文字が残るので、少し違う(V11) |

テストの差分も読んだ。D8 は 3 件、D9 は 5 件、D10 は 15 件あり、`embed` と `png` が D8・D9・D10 の図を断ることも固定している。draw.io が自分で保存する形(`object` に入った根と `layer`、グループ、線のラベル、port)に所見が出ないことを見る場合もある。

## `/sync-docs` の差分の検証

足した文を、実装とスキルの手順に 1 つずつ当てた。

| 足した文 | 照らしたもの | 結果 |
| --- | --- | --- |
| `drawio-figures` の `description`・使い手の表・置き場所の表に leader と `/director` | `leader.md:416-421`(per-plan のときだけ `<slug>.html`)、`director/SKILL.md:599-602`(分割計画の `<id>.html`)、`diagrams.md:77-79`(`<slug>` はページのファイル名) | 合う。「To go on without draw.io」の一覧にも、V14 の直しで 2 つが入った |
| `/spec` の PNG を `plan-visual.sh open` で開く。HTML に限らない | `cmd_open`(`plan-visual.sh:232-251`)。見るのはファイルがあることだけで、種類は見ない | 合う |
| 印のない cell は消え、大きさのない箱は枠が描かれず文字は残りうる。終了コードは 0 | V10 の PNG、test レポートの B1 と B2(4d91a015 の版) | 合う |
| `pr/template.md` の PNG のパスと、図がないときの 1 行 | `spec/SKILL.md:162-173` | 合う(`.harness/state/specs/<date>-<slug>.drawio.png`) |
| `codex-setup.md`(2 か所の写し)の、Codex の sandbox では `$plan` は inline SVG、`$spec` は図なし | スキルの「When draw.io does not work」。終了コード 134 は `docs/evidence/drawio-figures-probe-2026-12-31.md:29` | 合う。134 は打ち直していない |
| `README.md`・`templates/base/ralph.toml`・`config.go` の `opener` | `cmd_open` と `/spec` の手順 5 | 合う。`config.go` の変更はコメントだけ |
| 台帳の数字(1012 → 1204、1221 のまま、920、992、残りの 3 ファイルは触っていない) | `wc -l`(dfef00a4 と今)、`git diff --name-only` | 合う |

台帳の 285 行目の (a)(b)(e) は、d96b83e3 で返済されている。

- (a): 行が挙げる 10 個の間違い(L1e、L2c、L4f、L5b、O6、O7、O9、O11、B3、T4)を、`plan-visual.sh` の写しに 1 つずつ入れ、d96b83e3 が足した図とページで `lint` を打った。10 個とも、出力か終了コードがテストの期待と変わった。テストは走らせず、fixture の文字列だけを使った
- (b): `templates/base/scripts/plan-visual.sh` の `lint` を、9 ページで元の版と比べる行がある
- (e): 読まないと決めた 3 つの書き方が `diagrams.md:285-290` にあり、テストが 1 つずつある
- (c)(d) を残した理由も合う。`/plan` の手順 10.c、`/pr` の `detail-overview` の見分け方、`--help` は、この PR で変わっていない

所見の今の状態:

| # | 状態 |
| --- | --- |
| V1 | 直った(残っていた 1 か所は V14 で直った) |
| V2 | ほぼ直った。`open` が PNG も開くことを、スクリプトではなく SKILL.md、`README.md`、`ralph.toml` に書いた。`plan-visual.sh` の `--help` とコメントは `open <html>` のまま(残りは INFO) |
| V3、V5、V6、V7、V11 | 直った |
| V4 | 台帳の 420 行目と 558 行目に、当たったことと返さない理由が入った。800 行を超えた 2 ファイルも 420 行目に加わった。返済は先送り |
| V8 | 直った。行の中の「4.a」は残るが、今は 5.a だと書き足してある |
| V9 | 開いたまま(`/pr` の前に付ける) |
| V10、V12、V13 | 直さずに台帳の 577 行目に書いた |
| V14 | 直った。一覧の行の頭が「`/plan`, `/pr`, a leader, and `/director`」になり、4 か所の写しは `diff -r` で同じ |
| V15 | 直った。(c) の最後の文は実測(`<mxGraphModel>` から始まる図は 0、`<mxfile><diagram>` の中では 1)と合い、Why deferred も見つけた順番と合う |

## Static analysis

| Command | Result | Notes |
| --- | --- | --- |
| `./scripts/run-static-verify.sh`(3 回目。HEAD 2cf91f0b と未コミットの変更) | pass(`rc=0`、`All verifiers passed.`) | scope は full。DRIFTED 0、ROOT_ONLY 0、`gofmt: ok`、golangci-lint は `0 issues.`、branch secret scan は `dfef00a4..2cf91f0b` で clean |
| `check-skill-sync.sh`、`check-sync.sh`、`check-template-purity.sh`、`check-template.sh`(3 回目) | どれも rc=0 | |
| `plan-visual.sh digest <plan>`(3 回目) | `c1a9b1d8d813` | 承認の行と同じ |
| `./scripts/run-static-verify.sh`(再検証。HEAD 97057bb5 と未コミットの変更) | pass(`rc=0`、`All verifiers passed.`) | scope は 1 回目と同じ理由で full。DRIFTED 0、ROOT_ONLY 0、check-skill-sync は 15 skill、`gofmt: ok`、golangci-lint は `0 issues.`、branch secret scan は `dfef00a4..97057bb5` で clean |
| `shellcheck` 2 本、`check-template.sh`、`plan-visual.sh digest`、写しの `cmp`・`diff -r`(再検証) | 所見なし、rc=0、`c1a9b1d8d813`、同じ | digest は `- Approved:` の行と同じ。Progress checklist への追記は digest の外 |
| `./scripts/run-static-verify.sh`(1 回目。既定の changed scope、HEAD a7a8a72d) | pass(`rc=0`、`All verifiers passed.`) | `.drawio` の拡張子が分類にないので、scope は full に広がった(`full fallback (unclassified:….drawio)`)。shellcheck は `scripts/*.sh` と `tests/test-*.sh` の glob なので新しい 2 本を含む。check-sync(DRIFTED 0、ROOT_ONLY 0)、check-pipeline-sync、check-skill-sync(15 skill)、check-template-purity、tech-debt の計画への参照はすべて OK。`gofmt: ok`、golangci-lint は `0 issues.` |
| branch secret scan(上の中) | clean | `scanned dfef00a4..a7a8a72d against origin/main` |
| `shellcheck`(重さを絞らずに 4 本) | `drawio-figures.sh` と `test-drawio-figures.sh` は所見なし | `plan-visual.sh` と `test-plan-visual.sh` は SC1091 が 1 件ずつで、origin/main と同じ |
| `./scripts/check-template.sh` | pass(rc=0) | |
| `./scripts/plan-visual.sh digest <plan>` | `c1a9b1d8d813` | `- Approved:` の行の digest と同じ。承認のあとに計画の本文は変わっていない |
| `./scripts/plan-visual.sh lint`(計画の図解ページ) | pass(rc=0) | 新しい L4 で数えた結果。計画の Visual review の節は「今の lint は箱を数えていない」と書いた時点のもの |

## Documentation drift

1 回目のずれは LOW 5 件(V1〜V5)、再検証で LOW 1 件(V10)と INFO 3 件(V11〜V13)、3 回目で LOW 2 件(V14、V15)。計画の申し送りの 2 つは、どちらもそのとおりだった(V6、V7)。今の状態は「`/sync-docs` の差分の検証」の表にある。

| Doc / contract | In sync? | Notes |
| --- | --- | --- |
| スキルの一覧(`ralph-workflow.md:8-12`、`repo-map.md:46`)、`README.md`、`AGENTS.md` | yes(呼び手の範囲は V1) | スキルを並べている生きた文書はこの 2 つだけ。`README.md:241` の「`/release` だけが手で起動」は今も正しい |
| `/plan` step 10・12.a、`/pr` step 5.a〜5.c、`/spec` step 4・5・8 への参照 | yes | どの手順も今の番号で残っている。`diagrams.md`・`drawio-figures`・`spec` の節の名前への参照(引用符つき)を機械で突き合わせ、無い節を指すものはなかった。スキルの間の相対リンクも 4 か所すべてで開ける |
| `internal/org/prompts/leader.md:416`、`.claude/skills/director/SKILL.md:599` | yes | どちらも `diagrams.md` と `visual-template.html` をファイル名で指すだけで、節の名前は書いていない。2 つのファイルは残っている |
| `drawio-figures` の `description` と表 | yes(V1 と V14 は直った) | leader と `/director` が入った |
| `scripts/plan-visual.sh` の `open` | yes(V2。`--help` は `open <html>` のまま) | PNG も開くことは SKILL.md、`README.md`、`ralph.toml` にある |
| `.claude/skills/pr/template.md:7` のコメント | yes(V3 は直った) | docs/spec PR の図とパスが入った |
| `docs/tech-debt/README.md` | yes(V15 は直った) | 285・376・420・558 行目の追記は確かめたとおり(V4、V8) |
| 計画の Assumptions | yes(V5 は直った) | `--theme` の扱いが違うことを、理由と一緒に Progress checklist に書いた |
| D8〜D10 の説明(スクリプトのコメント、`--help`、`drawio-figures/SKILL.md`) | yes(細かい所は V11、V12) | 「再検証(D8〜D10)」の表。D1〜D7 だけを挙げる文が残る生きた文書はない(計画の AC2 と Test plan の「7 種類」は、Progress checklist で補っている) |
| `docs/evidence/drawio-figures-probe-2026-12-31.md` | yes | 712ada35 より前の実測だが、見本と init の結果は HEAD で取り直して同じだった |

### 所見

| # | 重さ | 内容 | 直し方の案 |
| --- | --- | --- | --- |
| V1 | LOW | `drawio-figures` の `description`(`SKILL.md:3`)は「`/plan`・`/spec`・`/pr` の手順のときだけ読む」と書き、呼び手の表(`:13-17`)と置き場所の表(`:80-83`)もこの 3 つだけを挙げる。`ralph-workflow.md:11-12` と `repo-map.md:46` も同じ。ところが、機能の org の leader(`leader.md:416`)と `/director`(`director/SKILL.md:599`)も `diagrams.md` に沿って図解ページを描き、`diagrams.md:72-75` はこのスキルで描くように言う。計画の Non-goals も「この変更がそのまま効く」としている。`description` を字のとおりに読む leader は、このスキルを読まずに inline SVG で描きうる | `description` と表に「`diagrams.md` に沿って図解ページを描く leader と `/director`」を足し、`ralph-workflow.md` と `repo-map.md` の文も合わせる。4 か所の写しに反映する |
| V2 | LOW | `scripts/plan-visual.sh` の `open` は、冒頭のコメント(`:4-19`)でも `--help`(`:77`)でも `open <html>` で、「計画の図解ページ(HTML)を開く」とだけ書く。`/spec`(`spec/SKILL.md:150`)は PNG を渡す。動きに問題はない(パスを出して opener に渡すだけ)。申し送りの `[plan_visual].opener` の件(V6)と同じ原因で、申し送りの一覧には入っていない | V6 と一緒に、`open` が `/spec` の図の PNG も開くことを 1 文足す(`templates/base/scripts/` の写しも) |
| V3 | LOW | `/spec` の docs/spec PR は `/pr` の本文の形を使うが、`pr/template.md:7` のコメントは「/plan の図解ページの全体図を /pr が載せる」とだけ書く | 「docs/spec PR では `/spec` の図」を足す(4 か所の写し) |
| V4 | LOW | tech-debt の 420 行目(「Five files went past the 800-line guide」)は、挙げた 5 ファイルのどれかを次に変えるときを返済の時期とし、`tests/test-plan-visual.sh` を含む。この PR はそのファイルを 1012 行から 1204 行に増やした。計画の申し送りにも self-review にも、この行の記録がない。前の手順が見落とした行をあとの手順が見つけたので、558 行目(返済の時期を手で探していること)の条件にも当たる。新しいファイルでは `scripts/drawio-figures.sh`(920 行。1 回目は 850 行)と `tests/test-drawio-figures.sh`(992 行。1 回目は 819 行)が 800 行を超える。2 つとも self-review の LOW 8 が挙げ、台帳に 1 行足すように書いている | `/sync-docs` で 285 行目と一緒に、420 行目と 558 行目へ、当たったことと返さない理由(または返したこと)を書き足す |
| V5 | LOW(直った) | 計画の Assumptions(39 行目)は「`--theme` は `--help` に載っているときだけ渡す」とするが、実装は `--svg-theme light` をいつも渡す(`drawio-figures.sh:773-775`)。再検証の時点では、Progress checklist に「計画との違い」として理由と一緒に書いてある。理由はコードのコメントと evidence にあり、33.0.9 で配色が固定されることも確かめた(AC4)。1 回目には、計画の側に変えた記録がなかった | Progress checklist の S1 の行に 1 文足す(この節は digest の外なので、承認は有効なまま) |
| V6 | INFO | 申し送りの 1 つ目(`[plan_visual].opener` の説明が `/plan` のページだけを挙げる)はそのとおり。場所は `README.md:155`、`templates/base/ralph.toml:86-92`、`internal/config/config.go:105-107` と `:120` | `/sync-docs` で直す(V2 も一緒に) |
| V7 | INFO | 申し送りの 2 つ目(`docs/recipes/codex-setup.md` が、Codex の sandbox での戻り先に触れていない)もそのとおり。同じ節(`:52-59`)に `$spec` の行もあり、Codex の sandbox では `/spec` の図は inline SVG にならず、省かれて理由が書かれる | 直すときに `$plan`(inline SVG)と `$spec`(図なし)の両方を書く。`templates/base/` の写しも |
| V8 | INFO | tech-debt の 285 行目のうち、(a) の 10 個の fixture、(b) の写しの実行、(e) の判断(読まないと決めて `diagrams.md:285-290` とテストで固定)は、d96b83e3 に入っている。(c)(lint のない古い版と、ページの前の形を見分ける手順にテストがない)と (d)(fold が開くことを Chrome だけで見た)は残る。(c) が言う「`/pr` step 4.a」は、この PR より前から 5.a | 行を書き直すときに、残りを (c) と (d) に絞り、番号を 5.a に直す |
| V9 | INFO | AC のチェックボックスは `[ ]` のまま。付けても digest は変わらない | `/pr` の前に付ける |
| V10 | LOW | (再検証)D9 は、`relative="1"` の箱を、親が線でなくても見逃す(`drawio-figures.sh:463`)。親が `1` の箱に `<mxGeometry x="200" y="10" relative="1" as="geometry"/>` を付けた図は `check` も `png` も rc=0 で、PNG には文字だけが残って枠がなかった。スキルは線に必ず `relative="1"` を書かせるので、線の行を写して箱にすると起きうる。コメントは「`relative="1"` は大きさがいらない」と書いているので説明とは合う。AC の違反でもない。手順 5 で画像を見れば気づく | 大きさを省けるのを、親の cell が線のときに絞る(`port` は大きさを持つので、今のテストの図には影響しないはず。未確認)。直さないなら、コメントの「needs none」に「ふつうの箱でも見逃す」と足す |
| V11 | INFO | (再検証)`drawio-figures/SKILL.md:123-124` の「draw.io leaves out what lacks them」は、大きさのない箱では正確でない。消えるのは枠だけで、文字は残る(`/test` の B2、V10 の PNG)。`check` の文言は「its box is not drawn」と書き分けている | 「Without them draw.io does not draw the box or the line, and still exits 0」のように、消えるものを箱と線にする |
| V12 | INFO | (再検証)D10 の説明は、コメントの間違いを「`--` を含む」だけとするが、`-->` のないコメントも D10 になる(所見の文には両方書いてある)。D8〜D10 を出さない条件も、「引用符の書き間違い」だけでなく、値のない属性など D5 の「`name="value"` でない文字」全部。どちらも害はない | コメントと `--help` に「or without its `-->`」を足す。D5 の側は「stray text」にする |
| V13 | INFO | (再検証)`check` が見つけない書き間違い(属性の間の空白がない、タグの外の裸の `<`、`<mxfile><diagram>` の中の裸の `&`)は、`embed` と `png` が 1 で止める。`<mxGraphModel>` から始まる図の裸の `&` は 0 で、図も欠けない。文言は「left out cells」か「draw.io failed」なので、スキルの表の最後の行に当たり、XML を直せば済むのに全部の図を inline SVG で描き直すことになりうる(`/test` の B3 の残り) | 表の最後の行に「まず、名前の出た cell の XML を読み直す」を足す |
| V14 | LOW(直った) | (3 回目)`drawio-figures/SKILL.md:107-113` の「To go on without draw.io」は、`/plan` と `/pr`、`/spec` だけを挙げる。使い手の表と置き場所の表には leader と `/director` が入ったので、2 つには draw.io が動かないときの行がない。描き方は `diagrams.md:86-91` にあるので図は描けるが、先に書いた `.drawio` の片付けは `diagrams.md` もこの一覧に任せている。片付けないと、あとで図を直すときに、古い `.drawio` を元の図と取り違えうる(一覧の `/plan`・`/pr` の行が挙げる理由と同じ) | 行の頭を「`/plan`, `/pr`, a leader, and `/director`」にする(4 か所の写し) |
| V15 | LOW(直った) | (3 回目)台帳の 577 行目の (c) は、裸の `&` で `draw.io failed (exit 1)` になったのを「同じ図に裸の `<` もあったから」と読める形で書く。`/verify` が使ったのは `&` だけの図で、原因は違う。打ち直すと、`<mxfile><diagram>` で包んだ図は `&` だけでも 1(6 通りを 2 回ずつ)、見本と同じ `<mxGraphModel>` から始まる図は 0 で欠けもない(3 通り)。test レポートの「終了コード 0」もこれで説明がつく(test が使った図の形は未確認)。同じ行の Why deferred の「last step before `/pr`」も違う。見つけたのは `/verify` と `/test` で、あとに `/sync-docs` と `/cross-review` がある | (c) の最後の文を「A bare `&` outside the tags loses nothing in a figure that starts with `<mxGraphModel>`, as the samples do; inside `<mxfile><diagram>` draw.io fails (exit 1)」にする。Why deferred は「found after the fix slices of this cycle」のように直す |

## Observational checks

- 見本 6 枚の PNG(幅 2242px)と、ページに埋め込んだ `overview`・`detail-1` を撮った PNG を読んだ。色、線の種類、文字の大きさは、テンプレートの inline SVG の役割と合っている
- probe に使ったファイルはすべて `$TMPDIR` の下に置き、終わってから消した。draw.io の画面は開いていない。残ったプロセスもない

## Coverage gaps

- CI での `run-verify.sh`。コンテナの結果は test レポートを読んだだけで、`/verify` では打っていない。`/sync-docs` の変更を入れた木でのテストは、`/sync-docs` のレポートに 2 本と Go の 2 パッケージの結果がある
- 本物の依頼で `/plan`・`/spec`・`/pr` を最後まで通すこと。とくに `/spec` の PR に PNG を貼るところと、GitHub が PNG の中の XML を消すかどうか(計画の Open questions)
- draw.io のない Linux と、Codex の sandbox での動き。Codex の sandbox の終了コード 134 は、evidence の記録を読んだだけで打ち直していない
- draw.io 32.6.10 での動き。手元はもう 33.0.9 なので、この回は 33.0.9 だけで確かめた
- V1 が実際に起きるか(leader がこのスキルを読むか)。leader を立てる確かめはしていない
- 足すと効き目が大きい最小の確かめ: `/pr` の前に、この計画の図解ページを `/pr` step 5.a のとおりに実装と見比べ、合わない図の `.drawio` を直して `embed` と `lint` と `shot` まで通すこと。AC8 の手順を本物で 1 回踏むことになる

## Verdict

- Verdict: pass
- 再検証の結果: 判定は変わらず pass。D1〜D7 の動きは前の版と同じで、D8〜D10 は見本 6 枚と計画の図 4 枚に出ない(この版は ef7c404b でコミット済み)
- 3 回目の結果: 判定は変わらず pass。`/sync-docs` が足した文は実装と手順に合い、台帳の (a)(b)(e) は返済されている。新しい LOW 2 件(V14、V15)は、同じコミット前の変更の中で直り、その 2 か所だけを見直した(`./scripts/run-static-verify.sh` は rc=0、計画の digest は `c1a9b1d8d813`)
- Verified: AC1〜AC11(上の表)。AC2・AC3・AC4・AC6 は再検証で打ち直した。`./scripts/run-static-verify.sh` は 3 回とも rc=0。参考元の文章と見本を写していないこと。手順の番号と節の名前への参照が切れていないこと。計画の digest が承認のときと同じこと
- Partially verified: AC12(静的な側は `/verify`、残りは test レポートのコンテナの結果。CI はまだ)。AC10 は手順の文、終了コード、見本の確かめで、draw.io のない環境で `/plan` を通してはいない
- Not verified: CI、本物の依頼での通し、画面のない Linux での draw.io、GitHub が PNG の XML を消すかどうか
- Findings: LOW 8 件(V1〜V5、V10、V14、V15)、INFO 7 件(V6〜V9、V11〜V13)。開いている LOW はない。V4 と V10 は台帳に記録して先送り。コードと AC の食い違いはない
- Insight event: 1 回目に `./scripts/insights-append.sh --slug drawio-figures --flow standard --phase verify --verdict pass --cycle auto --low 5 --source skill` で足した 1 行を使う。再検証と 3 回目は同じ cycle なので行を足さず、その行の `low` を 6、次に 8 に直した(直ったものも数え、INFO は数に入れない)
