# drawio-figures

- Status: Approved
- Approved: 2026-12-31 sha256:c1a9b1d8d813
- Owner: Claude Code
- Date: 2026-12-31
- Related request: 仕様作成・設計・PR で作る図を、draw.io で描く図解スキルで作る。スキルはこのリポジトリに他のスキルと同じ形で定義する(2026-12-31 ユーザー依頼。参考: https://github.com/nntto/skills/tree/main/skills/explanatory-diagrams)
- Related issue: N/A
- Type: feat
- Branch: feat/drawio-figures

## Objective

`/plan` の図解ページ、`/pr` の全体図、`/spec` の最終確認に出す図を、draw.io で描いて作る。描き方は新しいスキル `drawio-figures` に定め、`ralph init` で配るスキルと同じ 4 か所に置く。

## Scope

- 新しいスクリプト `scripts/drawio-figures.sh`(`check` / `png` / `embed`)とそのテスト
- 新しいスキル `drawio-figures`(`SKILL.md`、`style.md`、`samples/*.drawio`)。`.claude/skills/` を元に、`.agents/skills/`、`templates/base/.claude/skills/`、`templates/base/.agents/skills/` へ写す
- `/plan`: `SKILL.md` の手順 10、`diagrams.md`、`visual-template.html`。図は draw.io で描いてページに埋め込む
- `scripts/plan-visual.sh lint`: draw.io の図でも L4(箱は 5 つまで)を数える
- `/pr`: `SKILL.md` の手順 5.a。全体図は今までどおり図解ページの 1 枚目を `shot` で撮って貼る。実装に合わせて図を直すときは、図の `.drawio` を直して埋め込み直す
- `/spec`: `SKILL.md` の手順 4・5・8。最終確認で図を見せ、docs/spec PR の本文に貼る
- 文書: `ralph-workflow.md`(と templates の写し)、`AGENTS.md`、`README.md`、`docs/architecture/repo-map.md`

## Non-goals

- nntto/skills の文章と見本の PNG を写すこと(ライセンスの表記がない)
- ユーザースコープの `explanatory-diagrams` を変えること、消すこと
- 仕様書や計画に図のファイルをコミットすること
- issue だけを作る `/spec`(Issue-only)で issue に図を貼ること
- org の leader が作る PR に図を貼ること(今も貼っていない)。leader と director の図解ページは `diagrams.md` を読むので、この変更がそのまま効く
- draw.io の場所や使う・使わないを決める設定キーを `ralph.toml` に足すこと
- 数字のグラフ、画像の埋め込み、クラウドのアイコンの一覧

## Assumptions

- draw.io デスクトップ版の CLI は `drawio` が PATH にあるか、macOS では `/Applications/draw.io.app/Contents/MacOS/draw.io` にある
- 手元の版は 32.6.10。古い版にない `--theme` は、`--help` に載っているときだけ渡す
- draw.io の SVG は、描いた cell ごとに `<g data-cell-id="<id>">` を出す(32.6.10 で確認)

## Affected areas

| 場所 | 変更 |
|---|---|
| `scripts/drawio-figures.sh`、`templates/base/scripts/drawio-figures.sh` | 新規 |
| `tests/test-drawio-figures.sh` | 新規 |
| `scripts/check-template.sh`(と写し)、`tests/test-check-template.sh` | 必須ファイルに 1 行 |
| `.claude/skills/drawio-figures/` と 3 つの写し | 新規 |
| `scripts/plan-visual.sh`(と写し)、`tests/test-plan-visual.sh` | L4 の数え方 |
| `.claude/skills/plan/`(`SKILL.md`、`diagrams.md`、`visual-template.html`)と 3 つの写し | 図の描き方 |
| `.claude/skills/pr/SKILL.md` と 3 つの写し | 全体図の直し方 |
| `.claude/skills/spec/SKILL.md` と 3 つの写し | 図の手順を足す |
| `.claude/rules/ralph/ralph-workflow.md`(と写し)、`AGENTS.md`、`README.md`、`docs/architecture/repo-map.md` | 記述 |

## Visual review

- ページ: `.harness/state/plan-visual/drawio-figures.html`(図の元は `.harness/state/plan-visual/drawio-figures/*.drawio`)
- 図 4 枚は、この計画の方式を先に試すため draw.io で描き、試作の手順で埋め込んだ
- lint: 終了コード 0(L4 の箱の数え方は S3 で変えるので、今の lint は draw.io の箱を数えていない。目で数えて、かんたん版は 4 つと 3 つ)
- 自分での確認: 全体と図ごとの PNG を読み、はみ出し・重なり・外れた矢印がないことを見た

## Design decisions

ユーザーが決めたこと(2026-12-31):

- **載せ方**: ralph 用に書き下ろす。nntto/skills にはライセンスの表記がなく、ralph は公開リポジトリ(MIT)で Homebrew と `ralph init` で配るため。考え方の出典としてリンクだけを残す
- **替える範囲**: 図解ページの図(かんたん版と詳細図)と PR の全体図の全部
- **/spec**: 最終確認で図を見せ、仕様を PR にするときは本文にも貼る。図のファイルはコミットしない

実装の側で決めたこと:

- **スキルの名前は `drawio-figures`**: Claude Code は同じ名前のスキルがあると、プロジェクトより個人のスキルを使う(code.claude.com/docs/en/skills の「Two of enterprise, personal, and project」の行)。`explanatory-diagrams` のままだと、個人のスキルを入れている人の環境で ralph の決まりが読まれない
- **draw.io が使えないときは、そのページの図を全部、今の inline SVG で描く**: 下流には draw.io を入れていない人や、Linux、sandbox の中の座席がいる。1 ページに 2 種類の描き方を混ぜない。`/spec` では図を省き、理由を書く。Codex の sandbox の中では draw.io が 3 秒弱で異常終了した(終了コード 134、2026-12-31 に確認)ので、この戻り先は実際に通る
- **ページには SVG を埋め込む**: `lint` が図の文字を読めて(L3)、ページは 1 ファイルのまま
- **PR の全体図は今の `shot` のまま**: ページに draw.io の図が入るので、撮った画像も draw.io の図になる。見出しと用語の説明も一緒に写る。draw.io から直接 PNG にする道を足すと、`shot` も戻り先に残るので `/pr` の手順が 2 本になる(consult の助言で変えた)。`png` は、ページを作らない `/spec` だけが使う
- **スキルが起動する場面を `/plan`・`/spec`・`/pr` の図の手順に絞る**: 「図にして」のような頼みでは、個人のスキル(`explanatory-diagrams` など)とぶつかる
- **図は幅 1080 の枠の上に描く**: ページは SVG を列の幅いっぱいに広げるので、図の幅がまちまちだと文字の大きさが揃わない。見えない枠の cell(`id="frame"`)で幅を決める
- **1 回の起動で 1 枚を書き出す**: 1 枚で 0.8 秒、8 枚同時で 2.5 秒、draw.io の画面を開いたままでも成功した(2026-12-31、32.6.10)。まとめて書き出す形は要らない
- **図の書き出しは検査つきのスクリプトを通す**: draw.io の CLI は、XML が壊れていても、線の接続先がなくても、部品の欠けた図を終了コード 0 で出す(32.6.10 で確認)。書き出しの前に XML を調べ、書き出したあとに、元の cell の id が SVG に全部あるかを比べる
- **`/spec` の図はリポジトリの外で描く**: 図を見せる手順 5 は、worktree を作る手順 7 より前にあり、承認の前はリポジトリに書かない決まりがある。エージェントの作業場所(なければ `mktemp -d`)で描いて見せ、docs/spec PR を作るときだけ PNG を spec の worktree の `.harness/state/specs/` に写して貼る。直しの依頼では同じ場所の図を直す。取り消しと Issue-only では、リポジトリに何も残らない(計画助言の指摘で明記した)
- **箱の役割は cell の id の接頭辞で書く**(`n-new-*`、`n-old-*`、`n-fail-*`): 今の HTML の class と同じ名前なので、`lint` の L4 が同じ決まりで数えられる
- **見本は PNG でなく `.drawio`(XML のテキスト)で持つ**: 差分が読めて小さい。参考元の見本は PNG で約 8 MB あり、4 か所に置くと実行ファイルも大きくなる

Critical forks: 上の 3 点のほかになし

## Acceptance criteria

- [x] AC1: `drawio-figures` スキルが 4 か所にあり、`./scripts/check-skill-sync.sh` と `./scripts/check-sync.sh` が通る。nntto/skills の文章と見本を含まず、出典のリンクと「写していない」ことを書いている
- [x] AC2: `drawio-figures.sh check <file>` が次を 1 行 1 件で出して 1 で終わり、問題がなければ何も出さずに 0 で終わる: 重なった id、存在しない親、`<mxGeometry>` のない線、存在しない接続先、属性の中の裸の `<` と `&`、`html=1` のラベルで消えるタグ(`&lt;slug&gt;`)、図形が 1 つもないファイル
- [x] AC3: `png` と `embed` は、`check` が 1 件でも出したら書き出さずに 1 で終わる。draw.io がなければ 2 で終わる。書き出しに失敗したとき、60 秒で終わらないとき、元の cell が SVG に欠けているときは 1 で終わり、出力先のファイル(ページ、PNG)を前のまま残す
- [x] AC4: `embed <page> <figure-id> <file> [--label <text>]` が、その `<figure>` の `<svg>` だけを置き換える。同じ図を 2 回埋め込んでも結果は変わらず、ほかの図とページの残りはバイト単位で同じ。埋め込んだ SVG は明るい配色に固定され、draw.io の「Text is not SVG」の案内を含まない。`aria-label` は `--label` の値、なければ前の値になる
- [x] AC5: `plan-visual.sh lint` が、draw.io の図の `n-*` の cell を箱として数え、6 つ以上で L4 を出す。draw.io の図に `n-*` の cell が 1 つもないときも L4 を出す。今の inline SVG のページの判定は変わらない
- [x] AC6: `samples/` の見本がすべて `check` を通り、手元の draw.io で書き出した PNG に、文字のはみ出し・重なり・外れた矢印がない
- [x] AC7: `/plan` の手順 10 と `diagrams.md` が、図ごとの `.drawio` の置き場所、`embed` の打ち方、draw.io が使えないときの描き方を書いている
- [x] AC8: `/pr` が、図を実装に合わせて直すとき、`.drawio` があればそれを直して `embed` し、なければ今までどおりページの SVG を直す。撮り方と貼り方は変わらない
- [x] AC9: `/spec` が、最終確認の前に図を描くかを決め、描いたら PNG を開いて見せ、docs/spec PR の本文に貼る。描かない・描けないときは理由を言う。承認の前の図はリポジトリの外に置き、直し・取り消し・Issue-only・PR のそれぞれで、図をどこに置いてどう片付けるかを書いている
- [x] AC10: draw.io のない環境で `/plan` と `/pr` が今と同じに動く(`embed` が 0 以外で終わったときの手順が書いてあり、`visual-template.html` の inline SVG の見本が残っている)
- [x] AC11: `ralph init` で作ったプロジェクトに、スキルとスクリプト(実行権限つき)が入る
- [x] AC12: `./scripts/run-verify.sh` が通る

## Implementation outline

1. **S1: 書き出しのスクリプト**。`scripts/drawio-figures.sh` に `check` / `png` / `embed` を作り、偽の `drawio` を使うテストを書く。`check-template.sh` の必須ファイルに足し、templates に写す(AC2、AC3、AC4、AC11) — verify: `./tests/test-drawio-figures.sh && ./tests/test-check-template.sh && shellcheck scripts/drawio-figures.sh tests/test-drawio-figures.sh && cmp scripts/drawio-figures.sh templates/base/scripts/drawio-figures.sh`
2. **S2: スキルと見本**。`SKILL.md`、`style.md`、見本 6 枚(かんたん版の前後の比較、やり取りの順序、状態、データの構成、依存の向き、ファイルの地図)を書き、4 か所に写す。見本を手元の draw.io で書き出して目で見る(AC1、AC6) — verify: `for f in .claude/skills/drawio-figures/samples/*.drawio; do ./scripts/drawio-figures.sh check "$f" || exit 1; done && ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh`
3. **S3: /plan と lint**。`plan-visual.sh lint` の L4、`/plan` の手順 10、`diagrams.md`、`visual-template.html` のコメント(AC5、AC7、AC10) — verify: `./tests/test-plan-visual.sh && ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh && go test ./internal/org/ -run 'Prompt|Skill'`
4. **S4: /pr と /spec**(AC8、AC9、AC10) — verify: `./tests/test-pr-owner-lookup.sh && ./tests/test-skill-insight-cycle.sh && ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh`
5. **S5: 文書**。`ralph-workflow.md`、`AGENTS.md`、`README.md`、`repo-map.md` — verify: `./scripts/check-sync.sh && ./scripts/check-template.sh && ./scripts/check-template-purity.sh`

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`(shellcheck、sh -n、同期、`go vet`)
- Spec compliance criteria to confirm: AC1〜AC12
- Documentation drift to check: スキルの一覧、`plan-visual` と図を説明する行、`/pr` と `/spec` の手順番号への参照
- Evidence to capture: `docs/evidence/` に検査の出力、見本の PNG を見た結果の一覧(PNG はコミットしない)

## Test plan

- Unit tests: `tests/test-drawio-figures.sh`(偽の `drawio`)。スキルの補助ファイルが 4 か所で同じこと(`check-skill-sync.sh` は `prompts/` のほかの補助ファイルを比べない)、`check` の 7 種類の所見、正しいファイル、`embed` の置き換えと 2 回目、`--label`、属性の引用符の違い、`png` の引数
- Integration tests: 手元の draw.io で見本 6 枚を `png` と `embed` に通す。`ralph init` で一時フォルダに作り、スクリプトの実行権限とスキルの 4 ファイル種を見る
- Regression tests: `tests/test-plan-visual.sh`(inline SVG のページの判定が変わらない)、`go test ./internal/org/`(leader と director の雛形が `diagrams.md` を指す)
- Edge cases: draw.io がない、終わらない、0 で終わるが図が欠ける、ページに図の id がない、図に `<svg>` がない、パスに空白がある、ラベルに `"`・`&`・`<` がある、書き込めない出力先
- Evidence to capture: `docs/evidence/` のテストの出力

## Risks and mitigations

| リスク | 対策 |
|---|---|
| draw.io の版が変わり、SVG の `data-cell-id` やオプションの名前が変わる | 欠けた cell の検査は「足りない」側に外れて 1 で終わるので、欠けた図を黙って使わない。スキルは inline SVG に戻る |
| draw.io が Codex の sandbox や画面のない Linux で終わらない | 60 秒で止めて 1 を返し、inline SVG に戻る |
| 1 ページに最大 8 枚を XML で描くので `/plan` が長くなる | 見本を写して直す手順にする。図の枚数と「描かなくてよい計画」の決まりは変えない |
| `embed` がページを壊す | 一時ファイルに書いてから置き換え、図の `<svg>` の外をバイト単位で変えないことをテストで見る |

## Rollout or rollback notes

- 次の release で配る。下流は `ralph upgrade` で新しいスキルとスクリプトを受け取る。設定の移行はない
- 戻すときはこの PR を revert する。図解ページは commit しないので、残るデータはない
- release のノートに「draw.io デスクトップ版があれば図は draw.io で描く。なければ今までどおり」と書く(`/release` のとき)

## Open questions

- `/spec` が PR に貼った `.drawio.png` から GitHub が XML を消すかは未確認。消えても図は見える

## Progress checklist

- [x] Plan reviewed — plan advisory: ran with codex。所見 1 件(MEDIUM: `/spec` は worktree を作る前に図を書くことになる)。Design decisions と AC9 に反映した
- [x] Plan approved
- [x] Branch created
- [x] Implementation started
  - [x] S1(8e2f9d71、c2470d04): `scripts/drawio-figures.sh` とテスト。`internal/scaffold/embed_test.go` の必須スクリプトの一覧に 1 行足した(計画の Affected areas にないファイル)
  - [x] S2(e26ff5ee): スキルと見本 6 枚。6 枚の PNG を見て、はみ出し・重なり・外れた矢印がないことを確かめた
  - [x] S3(78f1c971): `/plan` の手順 10、`diagrams.md`、テンプレート、`lint` の L4。線の役割を 2 つ(足した線、消した線)足した
  - [x] S3b(d96b83e3): `docs/tech-debt/README.md` の「Test gaps of the plan-visual-easy PR」の行が、`lint_page` を次に変えるときを返済の時期としているので、その (a)(b)(e) を返した — verify: `./tests/test-plan-visual.sh && ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh`。負債の行の更新は `/sync-docs` でする
  - [x] S4(6b03b483): `/pr` の手順 5.a と `/spec` の「The spec figure」
  - [x] S5(03b43645): 文書。計画の Affected areas にない `docs/plans/templates/feature-plan.md` と plan スキルの `template.md` のコメントも、手順 10.d に合わせた
  - `/sync-docs` への申し送り: `[plan_visual].opener` の説明(`README.md`、`templates/base/ralph.toml`、`internal/config/config.go`)は `/plan` のページだけを挙げているが、`/spec` の図も同じコマンドで開く。`docs/recipes/codex-setup.md` は、Codex の sandbox で図が inline SVG になることに触れていない
  - 実測と見本の確認の記録: `docs/evidence/drawio-figures-probe-2026-12-31.md`
  - 直し 1(712ada35): self-review の LOW 6 件
  - 直し 2(9399c2d6): `/test` で見つかった `check` の抜けとテストの穴。`check` の所見は AC2 の 7 種類(D1〜D7)に、箱の印や大きさがない cell(D8、D9)と、閉じ忘れなどの書き間違い(D10)を足して 10 種類になった
  - 計画との違い: Assumptions は「`--theme` を条件つきで渡す」と書いたが、`--theme` を知らない版が値を入力ファイルと取り違えるので、`--svg-theme light` をいつも渡す
  - `run-verify.sh` は、この Mac では `origin/main` でも落ちるシェルテストが 3 本ある(会社の secret scan の hook と、`rm` の確認用スクリプトのため)。どちらの設定も変えず、設定のない Linux のコンテナと CI で確かめる
  - `/sync-docs`(cycle 1): 上の申し送りと、verify の V1〜V4・V11、台帳の行を反映した。記録は `docs/reports/sync-docs-2026-12-31-drawio-figures.md`
  - `/cross-review`(cycle 1): codex の指摘は 0 件。記録は `docs/reports/cross-review-triage-drawio-figures.md`
  - AC12: 文書を直したあとの 0c11c897 で、設定のない Debian 13 のコンテナで `RALPH_VERIFY_SCOPE=full ./scripts/run-verify.sh` を打ち直し、終了コード 0(Go 11 パッケージ ok、secret scan は clean。golangci-lint と staticcheck はコンテナにないので飛んだ)
- [x] Review artifact created
- [x] Verification artifact created
- [x] Test artifact created
- [x] PR created(#380)
