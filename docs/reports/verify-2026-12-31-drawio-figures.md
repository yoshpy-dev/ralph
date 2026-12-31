# Verify report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Verifier: verifier サブエージェント(`/verify`)。パイプライン 1 回目(`cycle-count.json` は cycle 1)
- Scope: `git diff origin/main...HEAD`(origin/main dfef00a4 から HEAD a7a8a72d まで、77 ファイル)。仕様への適合(AC1〜AC11 と、AC12 の静的な側)、静的解析、文書のずれを見た。テストは走らせていない(`/test` の担当)。diff の質は self-review の担当
- Evidence: `docs/evidence/verify-2026-12-31-drawio-figures.log`(gitignore の対象)。`run-static-verify.sh` の出力と probe の結果。wrapper 自身の log は `docs/evidence/verify-2026-12-31-050450.log`

## Spec compliance

「met」は、実装を読んだうえで、この回に打ったコマンドか目で見た結果で確かめたという意味。テストの名前は、固定するテストがあることを読んで確かめたもので、通ることは `/test` が見る。probe はリポジトリの外の一時フォルダで行い、draw.io(33.0.9)は `scripts/drawio-figures.sh` からだけ動かした。

| Acceptance criterion | Status | Evidence |
| --- | --- | --- |
| AC1: スキルが 4 か所にあり、同期の検査が通る。参考元の文章と見本を含まず、出典と「写していない」ことを書いている | met | `diff -r` で `.claude/skills/drawio-figures/` と 3 つの写しが同じ(各 8 ファイル)。`check-skill-sync.sh` は 15 skill で rc=0、`check-sync.sh` は DRIFTED 0 で rc=0。出典は `SKILL.md:142-146`(リンク、「No text, table, or sample is copied from it」)。参考元との照合は下の「参考元との照合」 |
| AC2: `check` が 7 種類の所見を 1 行 1 件で出して 1、問題がなければ無出力で 0 | met | 手で作った 11 個の図で確かめた。重なった id は D1、存在しない親は D2、`<mxGeometry>` なしは D3、存在しない接続先は D4、裸の `<` と `&` は D5、`&lt;slug&gt;` は D6、図形なしは D7 で、どれも rc=1。所見が 2 つある図は 2 行。正しい図と、`&amp;lt;slug&amp;gt;` と書いた図は無出力で rc=0。所見は stdout に出て、stderr は空。テスト: `tests/test-drawio-figures.sh:380-437` |
| AC3: 所見があれば書き出さずに 1、draw.io がなければ 2、失敗・60 秒・cell の欠けは 1 で、出力先は前のまま | met | 偽の `drawio` を PATH の先頭に置いて `embed` と `png` を打った。所見あり、終了コード 3、0 で終わるがファイルなし、cell の欠けはどれも rc=1。draw.io なし(`DRAWIO_APP` の行だけ変えた写しと `PATH=/usr/bin:/bin`)は rc=2。止まらない `drawio` への `embed` は 63 秒で rc=1 になり、偽の `drawio` のプロセスも残らなかった。どの場合もページと PNG は `cmp` で前と同じで、一時ファイルも残らない。実装は `scripts/drawio-figures.sh:656-716`、置き換えは `:774-780` と `:825-828`。テスト: `:597-770` |
| AC4: `embed` がその図の `<svg>` だけを置き換え、2 回目も同じ結果。明るい配色、案内なし、`aria-label` | met | 本物の draw.io で、`visual-template.html` の写し(空白を含むパス)の 3 つの図に埋め込んだ。`overview` に 2 回埋め込んだ結果は `cmp` で同じ。3 つとも、置き換えた `<svg>` の前と後ろのバイト列は埋め込みの前と同じ。`light-dark` は 0 件、`color-scheme: light` あり、「Text is not SVG」と `svg-export-text-problems` は 0 件。`--label 'a "b" & <c>'` は 1 回だけエスケープされて入り、`--label` なしでは前の値が残った。テスト: `:475-520` |
| AC5: lint が draw.io の `n-*` の cell を箱と数え、6 つ以上と 0 個で L4。inline SVG の判定は変わらない | met | 本物の draw.io で書き出した図では、箱 5 つは rc=0、6 つは `overview: L4: 6 boxes (cell id n-*), at most 5`、0 個は `overview: L4: no box: …` で rc=1。origin/main の `plan-visual.sh` と HEAD のものを、inline SVG の 5 ページ(両方の版のテンプレート、箱 10 個、パスあり、箱なし)にかけ、終了コードも出力も同じ。実装は `scripts/plan-visual.sh` の `count_box` と `check_easy` |
| AC6: 見本がすべて `check` を通り、書き出した PNG に崩れがない | met | 6 枚とも `check` は無出力で rc=0。HEAD のスクリプトで 6 枚を `png` に通し(rc=0)、1 枚ずつ読んだ。文字のはみ出し、重なり、箱に届かない矢印はない。`overview` と `detail-1` は、ページに埋め込んだものを `shot` で撮って同じ見た目になることも確かめた |
| AC7: `/plan` の手順 10 と `diagrams.md` が、置き場所、`embed` の打ち方、使えないときの描き方を書いている | met | `.claude/skills/plan/SKILL.md:70`(10.b)と `:72`(10.d)。`diagrams.md:70-91`「Drawing the figures」に置き場所とコマンドと戻り方、`:93-109`「Inline SVG only」に inline SVG の決まり。戻るかどうかの見分け方は `drawio-figures/SKILL.md:87-109` の表 |
| AC8: `/pr` が、`.drawio` があれば直して `embed`、なければページの SVG を直す。撮り方と貼り方は変わらない | met | `.claude/skills/pr/SKILL.md:39`(5.a)。`.drawio` がなくても draw.io が書いた `<svg>`(`data-cell-id` がある)なら全部を inline SVG で描き直す分岐がある(self-review の LOW 4 の直し)。撮り方の行(`:42`)は括弧の説明が 1 つ増えただけで、コマンドは同じ。5.b と 5.c は変更なし |
| AC9: `/spec` が、描くかを決め、見せ、PR に貼る。理由を言う。置き場所と片付けを場合ごとに書いている | met | `.claude/skills/spec/SKILL.md:60`(手順 4)、`:64`(手順 5)、`:99`(手順 8)と、`:111-178`「The spec figure」。承認の前はリポジトリの外(`:135-139`)。直しの依頼 `:152-154`、取り消し `:155-156`、Issue-only `:160-161`、PR `:162-173`、`/plan` への引き渡し `:174-175`。貼る PNG の置き場所 `.harness/state/specs/` は gitignore の対象(`git check-ignore`) |
| AC10: draw.io のない環境で `/plan` と `/pr` が今と同じに動く | met(手順の文と、終了コードと、見本の確かめ) | `embed` は draw.io がなければ 2 で終わり、ページは変わらない(AC3)。0 以外で終わったときの手順は `drawio-figures/SKILL.md:87-109`。`visual-template.html` の差分は、コメント、凡例の 2 つ、線の CSS だけで、inline SVG の見本の行は消えていない。戻り先のページ(HEAD のテンプレート)は lint が rc=0。draw.io のない環境で `/plan` を最後まで通すことはしていない |
| AC11: `ralph init` のプロジェクトに、スキルとスクリプト(実行権限つき)が入る | met | HEAD で作った binary の `init --yes`(rc=0)で、`.claude/` と `.agents/` の `skills/drawio-figures/` が元と同じ 8 ファイル、`scripts/drawio-figures.sh` は `-rwxr-xr-x`。`ralph` 9.0.0 で作ったプロジェクトを HEAD の binary で `upgrade` しても同じものが入った(rc=0、created 17、updated 15)。必須の一覧は `scripts/check-template.sh:54` と `internal/scaffold/embed_test.go:76` |
| AC12: `./scripts/run-verify.sh` が通る | 静的な側だけ met | `./scripts/run-static-verify.sh` が rc=0。残りは `/test` と合わせて判定する |

参考元との照合(AC1、`/tmp/ed-upstream` の 5 ファイル):

- `SKILL.md`、`style.md`、見本 6 枚、`diagrams.md`、`plan`・`pr`・`spec` の `SKILL.md`、`drawio-figures.sh` を、語の並びで参考元と比べた。続けて 6 語以上が一致したのは、見本の XML の属性名の並び 1 か所(6 語)だけ。見出し、style の文字列、ラベルに同じものはなく、同じ色は白(`#ffffff`)だけ
- 参考元は日本語、こちらは英語なので、語の照合では翻訳は見つからない。両方を通して読み、文章の構成、表の項目、見本の題材が違うことを確かめた。重なるのは、図の種類を示すものから選ぶことと変更を色で示すこと(どちらも Credit に書いてある)、それに draw.io の仕様に当たるところ(書き出しのオプション、`<` の二重のエスケープ、遷移のラベルの UML の書き方)
- ブランチに画像などのバイナリのファイルはない

## Static analysis

| Command | Result | Notes |
| --- | --- | --- |
| `./scripts/run-static-verify.sh`(既定の changed scope、HEAD a7a8a72d) | pass(`rc=0`、`All verifiers passed.`) | `.drawio` の拡張子が分類にないので、scope は full に広がった(`full fallback (unclassified:….drawio)`)。shellcheck は `scripts/*.sh` と `tests/test-*.sh` の glob なので新しい 2 本を含む。check-sync(DRIFTED 0、ROOT_ONLY 0)、check-pipeline-sync、check-skill-sync(15 skill)、check-template-purity、tech-debt の計画への参照はすべて OK。`gofmt: ok`、golangci-lint は `0 issues.` |
| branch secret scan(上の中) | clean | `scanned dfef00a4..a7a8a72d against origin/main` |
| `shellcheck`(重さを絞らずに 4 本) | `drawio-figures.sh` と `test-drawio-figures.sh` は所見なし | `plan-visual.sh` と `test-plan-visual.sh` は SC1091 が 1 件ずつで、origin/main と同じ |
| `./scripts/check-template.sh` | pass(rc=0) | |
| `./scripts/plan-visual.sh digest <plan>` | `c1a9b1d8d813` | `- Approved:` の行の digest と同じ。承認のあとに計画の本文は変わっていない |
| `./scripts/plan-visual.sh lint`(計画の図解ページ) | pass(rc=0) | 新しい L4 で数えた結果。計画の Visual review の節は「今の lint は箱を数えていない」と書いた時点のもの |

## Documentation drift

ずれは LOW 5 件(V1〜V5)。計画の申し送りの 2 つは、どちらもそのとおりだった(V6、V7)。

| Doc / contract | In sync? | Notes |
| --- | --- | --- |
| スキルの一覧(`ralph-workflow.md:8-12`、`repo-map.md:46`)、`README.md`、`AGENTS.md` | yes(呼び手の範囲は V1) | スキルを並べている生きた文書はこの 2 つだけ。`README.md:241` の「`/release` だけが手で起動」は今も正しい |
| `/plan` step 10・12.a、`/pr` step 5.a〜5.c、`/spec` step 4・5・8 への参照 | yes | どの手順も今の番号で残っている。`diagrams.md`・`drawio-figures`・`spec` の節の名前への参照(引用符つき)を機械で突き合わせ、無い節を指すものはなかった。スキルの間の相対リンクも 4 か所すべてで開ける |
| `internal/org/prompts/leader.md:416`、`.claude/skills/director/SKILL.md:599` | yes | どちらも `diagrams.md` と `visual-template.html` をファイル名で指すだけで、節の名前は書いていない。2 つのファイルは残っている |
| `drawio-figures` の `description` と「Who uses it」の表 | no(V1) | leader と director の図解ページが入っていない |
| `scripts/plan-visual.sh` の `open` の help | no(V2) | `/spec` が PNG を渡すようになった |
| `.claude/skills/pr/template.md:7` のコメント | no(V3) | docs/spec PR の図に触れていない |
| `docs/tech-debt/README.md` | no(V4、`/sync-docs` に回す) | 285 行目のほかに、返済の時期に当たった行がある |
| 計画の Assumptions | no(V5) | `--theme` の扱いが実装と違う |
| `docs/evidence/drawio-figures-probe-2026-12-31.md` | yes | 712ada35 より前の実測だが、見本と init の結果は HEAD で取り直して同じだった |

### 所見

| # | 重さ | 内容 | 直し方の案 |
| --- | --- | --- | --- |
| V1 | LOW | `drawio-figures` の `description`(`SKILL.md:3`)は「`/plan`・`/spec`・`/pr` の手順のときだけ読む」と書き、呼び手の表(`:13-17`)と置き場所の表(`:80-83`)もこの 3 つだけを挙げる。`ralph-workflow.md:11-12` と `repo-map.md:46` も同じ。ところが、機能の org の leader(`leader.md:416`)と `/director`(`director/SKILL.md:599`)も `diagrams.md` に沿って図解ページを描き、`diagrams.md:72-75` はこのスキルで描くように言う。計画の Non-goals も「この変更がそのまま効く」としている。`description` を字のとおりに読む leader は、このスキルを読まずに inline SVG で描きうる | `description` と表に「`diagrams.md` に沿って図解ページを描く leader と `/director`」を足し、`ralph-workflow.md` と `repo-map.md` の文も合わせる。4 か所の写しに反映する |
| V2 | LOW | `scripts/plan-visual.sh` の `open` は、冒頭のコメント(`:4-19`)でも `--help`(`:77`)でも `open <html>` で、「計画の図解ページ(HTML)を開く」とだけ書く。`/spec`(`spec/SKILL.md:150`)は PNG を渡す。動きに問題はない(パスを出して opener に渡すだけ)。申し送りの `[plan_visual].opener` の件(V6)と同じ原因で、申し送りの一覧には入っていない | V6 と一緒に、`open` が `/spec` の図の PNG も開くことを 1 文足す(`templates/base/scripts/` の写しも) |
| V3 | LOW | `/spec` の docs/spec PR は `/pr` の本文の形を使うが、`pr/template.md:7` のコメントは「/plan の図解ページの全体図を /pr が載せる」とだけ書く | 「docs/spec PR では `/spec` の図」を足す(4 か所の写し) |
| V4 | LOW | tech-debt の 420 行目(「Five files went past the 800-line guide」)は、挙げた 5 ファイルのどれかを次に変えるときを返済の時期とし、`tests/test-plan-visual.sh` を含む。この PR はそのファイルを 1012 行から 1204 行に増やした。計画の申し送りにも self-review にも、この行の記録がない。前の手順が見落とした行をあとの手順が見つけたので、558 行目(返済の時期を手で探していること)の条件にも当たる。新しいファイルでは `scripts/drawio-figures.sh`(850 行、self-review が分けない理由を書いた)のほかに `tests/test-drawio-figures.sh`(819 行)が 800 行を超える | `/sync-docs` で 285 行目と一緒に、420 行目と 558 行目へ、当たったことと返さない理由(または返したこと)を書き足す |
| V5 | LOW | 計画の Assumptions(39 行目)は「`--theme` は `--help` に載っているときだけ渡す」とするが、実装は `--svg-theme light` をいつも渡す(`drawio-figures.sh:703-705`)。理由はコードのコメントと evidence にあり、33.0.9 で配色が固定されることも確かめた(AC4)。計画の側に、変えた記録がない | Progress checklist の S1 の行に 1 文足す(この節は digest の外なので、承認は有効なまま) |
| V6 | INFO | 申し送りの 1 つ目(`[plan_visual].opener` の説明が `/plan` のページだけを挙げる)はそのとおり。場所は `README.md:155`、`templates/base/ralph.toml:86-92`、`internal/config/config.go:105-107` と `:120` | `/sync-docs` で直す(V2 も一緒に) |
| V7 | INFO | 申し送りの 2 つ目(`docs/recipes/codex-setup.md` が、Codex の sandbox での戻り先に触れていない)もそのとおり。同じ節(`:52-59`)に `$spec` の行もあり、Codex の sandbox では `/spec` の図は inline SVG にならず、省かれて理由が書かれる | 直すときに `$plan`(inline SVG)と `$spec`(図なし)の両方を書く。`templates/base/` の写しも |
| V8 | INFO | tech-debt の 285 行目のうち、(a) の 10 個の fixture、(b) の写しの実行、(e) の判断(読まないと決めて `diagrams.md:285-290` とテストで固定)は、d96b83e3 に入っている。(c)(lint のない古い版と、ページの前の形を見分ける手順にテストがない)と (d)(fold が開くことを Chrome だけで見た)は残る。(c) が言う「`/pr` step 4.a」は、この PR より前から 5.a | 行を書き直すときに、残りを (c) と (d) に絞り、番号を 5.a に直す |
| V9 | INFO | AC のチェックボックスは `[ ]` のまま。付けても digest は変わらない | `/pr` の前に付ける |

## Observational checks

- 見本 6 枚の PNG(幅 2242px)と、ページに埋め込んだ `overview`・`detail-1` を撮った PNG を読んだ。色、線の種類、文字の大きさは、テンプレートの inline SVG の役割と合っている
- probe に使ったファイルはすべて `$TMPDIR` の下に置き、終わってから消した。draw.io の画面は開いていない。残ったプロセスもない

## Coverage gaps

- テストの実行(`/test`)。`run-verify.sh` を通した結果(AC12 の残り)も、そこで合わせて見る
- 本物の依頼で `/plan`・`/spec`・`/pr` を最後まで通すこと。とくに `/spec` の PR に PNG を貼るところと、GitHub が PNG の中の XML を消すかどうか(計画の Open questions)
- draw.io のない Linux と、Codex の sandbox での動き。Codex の sandbox の終了コード 134 は、evidence の記録を読んだだけで打ち直していない
- draw.io 32.6.10 での動き。手元はもう 33.0.9 なので、この回は 33.0.9 だけで確かめた
- V1 が実際に起きるか(leader がこのスキルを読むか)。leader を立てる確かめはしていない
- 足すと効き目が大きい最小の確かめ: `/pr` の前に、この計画の図解ページを `/pr` step 5.a のとおりに実装と見比べ、合わない図の `.drawio` を直して `embed` と `lint` と `shot` まで通すこと。AC8 の手順を本物で 1 回踏むことになる

## Verdict

- Verdict: pass
- Verified: AC1〜AC11(上の表)。`./scripts/run-static-verify.sh` は rc=0。参考元の文章と見本を写していないこと。手順の番号と節の名前への参照が切れていないこと。計画の digest が承認のときと同じこと
- Partially verified: AC12(静的な側だけ)。AC10 は手順の文、終了コード、見本の確かめで、draw.io のない環境で `/plan` を通してはいない
- Not verified: テストの実行、本物の依頼での通し、画面のない Linux、GitHub が PNG の XML を消すかどうか
- Findings: LOW 5 件(V1〜V5)、INFO 4 件(V6〜V9)。コードと AC の食い違いはない
- Insight event: `./scripts/insights-append.sh --slug drawio-figures --flow standard --phase verify --verdict pass --cycle auto --low 5 --source skill` で 1 行(INFO は数に入れない)
