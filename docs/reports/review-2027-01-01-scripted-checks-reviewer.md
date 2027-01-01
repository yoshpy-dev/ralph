# レビュー報告書: scripted-checks(review-1)

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- TASK: review-1
- HEAD: 3016a37f751c3d6eb084264846953671b9fae883
- Base: ec594dc9fb83ecc630c8239259d57f42e3430baf(origin/main)
- Plan: docs/plans/active/2026-12-31-scripted-checks.md(digest `2fbb74f22672`、`- Approved:` の行と一致)
- 範囲: `origin/main...HEAD` の全体(18 コミット、147 ファイル、追加 7,395 行、削除 1,844 行)
- 2 回目(review-2、HEAD e50646c5)は末尾の「2 回目」の節。それより上は 1 回目の記述のまま

## 結論

merge してよい。CRITICAL と HIGH はなく、受け入れ条件は 10 件とも met。

所見は MEDIUM が 1 件、LOW が 6 件。MEDIUM の R1 は、PR の前に直すことを勧める。
`/sync-docs` が一度直したスキルや規則は、そのあと誰かが書き換えても `/pr` の確認を
全部通る。計画の D13 が「最初からやり直す」と決めた場面にあたる。

## ゲート

| コマンド | 結果 |
| --- | --- |
| `./scripts/run-static-verify.sh` | 終了コード 0。開始と終了の HEAD はどちらも 3016a37f。log は `docs/evidence/verify-2027-01-01-071514.log`(git には入らない) |

1 回目の実行中に計画の承認のコミットが入ったので、3016a37f で打ち直した。上の行は
2 回目の結果。

## 所見

| # | Severity | 所見 | Evidence | 直し方 |
| --- | --- | --- | --- | --- |
| R1 | MEDIUM | `/pr` の Pre-checks 2 はパスの名前だけを比べる。`/sync-docs` の報告書の `## Changed docs` にあるファイルなら、そのあとの書き換えが出てこない。一時プロジェクトで、`/sync-docs` が直した `.claude/skills/pr/SKILL.md` を別のコミットで 1 行に置き換えたところ、`--status` は 0、`--pr-gate` も 0、Pre-checks 2 の出力は空だった | `.claude/skills/pr/SKILL.md:12-21`、計画の 167 行(D13)。再現は下の「R1 の再現」 | `/sync-docs` の報告書を入れたコミットからの差分も見て、文書が出たら止める。足さないなら、この限界を Pre-checks 2 に書く |
| R2 | LOW | 飛ばされたテストが、どの報告書にも出なくなった。前の `/test` は「skipped (with reason)」を書く決まりだったが、`run-checks.sh` の報告書は終了コード、時間、log だけを持つ。`t.Skip` のテストを足して打つと判定は pass で、報告書に skip の語はない。やめるとも、別の場所に移すとも、計画に書いていない | `scripts/run-checks.sh:473-485`、origin/main の `.claude/skills/test/SKILL.md:18` | 計画か `docs/tech-debt/` に、落とした役目として 1 行書く |
| R3 | LOW | tech-debt の 159 行は、`TestTemplateBaseCodexAssetsExist` に次に触るときに `.codex/agents/implementer.toml` を一覧へ足す、と決めている。このブランチはそのテストから 2 行を消したが、足しておらず、持ち越しの記録もない。同じ行は消えた `tester.toml` と `verifier.toml` を今も一覧にあると書き、390 行は検査の場所を `/verify` と `/test` と書いている | `internal/scaffold/embed_test.go:219-228`、`docs/tech-debt/README.md:159`、`docs/tech-debt/README.md:390` | テストに 1 行足し、159 行を解決済みにする。390 行は `./scripts/run-checks.sh` に直す |
| R4 | LOW | `finding_kinds` の値が文字列、小数、配列だと、その event の全体が読み飛ばされ、重大度の件数も集計から消える。負の数は確かめずに足すので、表に `naming -3` と出る。`insights-append.sh` はどちらの形も断るため、手で書いた event でだけ起きる | `internal/insights/reader.go:73-76`、`internal/insights/aggregate.go:189`、`scripts/insights-append.sh:165-189` | 1 より小さい件数は足さない。読み飛ばしは今のままでよく、README に 1 文書けば足りる |
| R5 | LOW | `run-checks.sh` の冒頭は、報告書の形に合わないものは見逃さず落とす、と書く。実際には、Findings の表の外に `- CRITICAL: ...` と箇条書きにした所見を、`--pr-gate` は何も言わずに通す。表の行に書けば落ちる | `scripts/run-checks.sh:59-60`、同じ入力で箇条書きと表の行を試した | 冒頭の文に、表の外の文は読まないと書く |
| R6 | LOW | リリースノートの項目に、upgrade のあと `check-pipeline-sync.sh` が終了コード 1 になることがない。`.codex/AGENTS.override.md` と `docs/quality/definition-of-done.md` を手で直すまで続く。証跡と tech-debt には書いてある | 計画の 257 行の項目、証跡の 222-237 行。9.1.0 の下流で同じ 4 行を確かめた | 手で直す文書の項目に 1 文足す |
| R7 | LOW | 証跡が、リリースノートの項目は結果と 1 か所違う(文書が 7 つでなく 9 つ)と書いたままになっている。計画はそのあと c42d4c2f で 9 つに直したので、AC10 の根拠として読むと、まだ違うように見える | `docs/evidence/scripted-checks-live-2026-12-31.md:13-16` と `366` | 直したコミットを 1 文で添える |

### R1 の再現

9.1.0 の `ralph init` で作った下流に、この HEAD から作った `ralph upgrade` を当てて試した。

1. 検査を通し、AC が全部 met の self-review の報告書を置く。`--pr-gate` は 0
2. `.claude/skills/pr/SKILL.md` に 1 行足し、sync-docs の報告書の `## Changed docs` に
   そのパスを書いて、1 つのコミットにする。Pre-checks 2 は何も出さない
3. 同じファイルの中身を別の 1 行に置き換えてコミットする。`--status` は 0、`--pr-gate` も
   0、Pre-checks 2 は何も出さない
4. 2 のコミットからの `git diff --name-only` には、このファイルが出る

一覧にない文書を変えたときは、Pre-checks 2 がそのパスを出した。

cross-review の指摘で直したときは最初からやり直す、という決まりが別にあるので、手順を
守っていればここには来ない。Pre-checks 2 はその決まりを飛ばしたときに気づくための
確認なので、同じファイルの 2 回目の変更にも気づけるほうがよい。

## 受け入れ条件

| AC | 判定 | 根拠 |
| --- | --- | --- |
| AC1 1 つのコマンドで検査とテストが走り、報告書と event が残る | met | `scripts/run-checks.sh:505`(`run_checks`)、`tests/test-run-checks.sh:270`(`case_pass`)。下流で打つと、報告書 1 つと event 2 行(`verify`、`test`)ができた |
| AC2 落ちたら 0 以外で終わり、PR に進まない | met | `tests/test-run-checks.sh:327`(`case_fail`)と `993`(`case_gate_checks`)。下流でテストを落とすと、検査、`--status`、`--pr-gate` がどれも 1 |
| AC3 コードを直したら最初からやり直す | met | `scripts/run-checks.sh:374`(`check_status`)、`tests/test-run-checks.sh:447`(`case_after_a_change`)。下流でコードを 1 行足すと、`--status` と `--pr-gate` が 1 |
| AC4 verifier と tester の定義がすべて消えている | met | `git ls-files` に `agents/(verifier\|tester)\.` が 0 件。`tests/test-agent-phase-boundaries.sh` が 4 面を固定している |
| AC5 self-review が条件を 1 件ずつ確かめ、残れば PR に進まない | met | `.claude/skills/self-review/SKILL.md:100-120`、`tests/test-run-checks.sh:1127`(`case_gate_criteria`)。AC2 を `not met` にした報告書で `--pr-gate` が 1、`met` に直すと 0 |
| AC6 sync-docs が古い文書を探して直す | met | `.claude/skills/sync-docs/SKILL.md:25-42`。証跡の 2 と 6 で、Claude Code と Codex の doc-maintainer がどちらも、古い `docs/usage.md` を見つけて直した。この座席では打っていない |
| AC7 種類が event に残り、件数を読める。古い event も読める | met | `internal/insights/event.go:28`、`internal/insights/aggregate.go:218`、`TestAggregate_FindingKindsSummedMostFrequentFirst`、`TestInsightsCmd_FindingKindsTable`。欄のない event と空の event も集計に入った |
| AC8 `/verify` と `/test` を直接呼んだときの動きが決まっている | met | 計画の FORK 1(両方消す)。`skills/(verify\|test)/` は 0 件で、代わりの 2 つのスクリプトの案内が `.claude/rules/ralph/post-implementation-pipeline.md:108` と `README.md:125` にある |
| AC9 順番を書いた文書とテストがそろっている | met | `./scripts/check-pipeline-sync.sh` が 0(参照する 8 ファイル)。`tests/test-check-pipeline-sync.sh` は 240 件とも通り、古い順番を戻すと落ちることも見ている。R3 の 390 行は負債の記録で、この検査の対象ではない |
| AC10 リリースノートの項目が upgrade の結果と合う | met | 9.1.0 の下流で打ち直した。手を入れていない下流は 0(created 5、updated 34、deleted 12)、消えるファイル 3 つに手を入れた下流は 3 で、3 つとも残った。Advisories は 9 件で、計画の一覧の 9 つと同じ。足りない 1 文は R6 |

## とくに頼まれた 5 点

1. **古い、落ちた、走行中の結果が 0 になる道筋**: 見つからなかった。結果は検査の前に消し、
   終わってから置き換える。名前の変更、index だけの変更、未追跡のファイル、検査の途中で
   動いた HEAD、消えたコミット、変わった範囲は、どれも落ちる側に入る
2. **誰もレビューしていない文書が通る道筋**: 1 つある(R1)
3. **消したスキルとエージェントの役目**: 移っていないのは、飛ばされたテストの報告(R2)。
   UI や動きの観測は計画の Non-goals で #384 の範囲。「likely」と「unknown」の区別は
   FORK 3 の決定で、どちらも `not met` になる
4. **4 面の写し**: `.claude` と `templates/base/.claude`、`.agents` と
   `templates/base/.agents`、`.codex/agents` の 2 面は、変えたファイルがどれも同じ内容。
   `.claude` と `.agents` の違いは `allowed-tools` の 1 行だけで、生成の決まりどおり。
   `check-sync.sh` と `check-skill-sync.sh` は 0
5. **insights の古い event と壊れた `finding_kinds`**: 古い event は読める。壊れた値は R4

## 打ったテスト

どれも 3016a37f で打ち、全部通った(macOS)。

| テスト | 件数 |
| --- | --- |
| `tests/test-run-checks.sh` | 532 |
| `tests/test-self-review-scope.sh` | 364 |
| `tests/test-sync-docs-scope.sh` | 265 |
| `tests/test-check-pipeline-sync.sh` | 240 |
| `tests/test-detect-changed-languages.sh` | 236 |
| `tests/test-slice-verification.sh` | 166 |
| `tests/test-insights-append.sh` | 126 |
| `tests/test-secret-scan.sh` | 123 |
| `tests/test-agent-phase-boundaries.sh` | 112 |
| `tests/test-check-template.sh` | 65 |
| `tests/test-xreview-helpers.sh` | 53 |
| `tests/test-agent-models.sh` | 41 |
| `tests/test-skill-insight-cycle.sh` | 18 |
| `go test ./internal/insights/ ./internal/scaffold/`(キャッシュの結果) | 通過 |
| `go test ./internal/cli/ -run 'Insights\|ExecuteInit_RendersCodexSurfaces'` | 通過 |

差分に、利用者名の入ったパス、実在のメールアドレス、token の値、デバッグの残りはなかった。

## PR の前に整えるもの

計画の Progress checklist は `Branch created` だけに印があり、受け入れ条件の 10 件にも
印がない。Progress checklist の項目は前の手順の名前(`Verification artifact created` など)
だが、この org は前の手順で進めるので、そのままでよい。

## 未確認

- フルのテスト(`./scripts/run-test.sh`)。TASK の指示で gate に任せた
- Linux での実行。証跡の 5 は文の直しの前の 225 件で、今の 240 件は CI で初めて走る
- スキルの文の、失敗したときの分岐(検査の失敗、CRITICAL、エージェントを呼べないとき)を
  エージェントに通しで読ませること。証跡でも未確認
- Codex の座席での手順 13 の通し。証跡にあるのは 2 つの agent の 1 回ずつ
- 実際の PR の作成と、CI での全部の検査
- 下流が seed の文書に手を入れていた場合の Advisories の差分

## 2 回目(review-2)

- TASK: review-2
- HEAD: e50646c5511f6dba232eb7ba1d48fee3c6645395
- Base: ec594dc9fb83ecc630c8239259d57f42e3430baf(origin/main)
- 範囲: `d88782a6..HEAD` の 2 コミット(a7689721 と e50646c5)

### 2 回目の結論

merge してよい。1 回目の R1〜R5 と R7 は片付いた。R6 は計画を変えず、leader が PR の本文に
書く。新しい所見は LOW が 1 件(N1)で、merge を止めるものではない。受け入れ条件 10 件の
判定は、どれも met のままで変わらない。

### 2 回目のゲート

`./scripts/run-static-verify.sh` は終了コード 0。開始と終了の HEAD はどちらも e50646c5。
log は `docs/evidence/verify-2027-01-01-075544.log`(git には入らない)。

### 1 回目の所見の片付き具合

| # | 状態 | 確かめたこと |
| --- | --- | --- |
| R1 | 片付いた | `.claude/skills/pr/SKILL.md:12-29`。下流で同じ場面を作ると、`--status` と `--pr-gate` は 0 のままだが、Pre-checks 2 が書き換えた `.claude/skills/pr/SKILL.md` を出した。`/sync-docs` の直後と、そのあと triage の報告書を足したときは何も出ない。4 面は同じ内容 |
| R2 | 片付いた | `docs/tech-debt/README.md:579` に、落とした役目、log にも出ないこと、次に見るきっかけが書いてある |
| R3 | 片付いた | `internal/scaffold/embed_test.go:225` に `implementer.toml` が入った。tech-debt の 159 行は解決済みになり、390 行は `./scripts/run-checks.sh` に直った |
| R4 | 片付いた | `internal/insights/aggregate.go:190-194`。`{"naming":-3,"typo":1}` の event で、表に `naming` は出ず `typo 1` だけが出た。形の違う値で event の全体を読み飛ばすことは `docs/insights/README.md:87-89` に書いてあり、テストも 2 つ増えた |
| R5 | 片付いた | `scripts/run-checks.sh:84-86` に、箇条書きの `- CRITICAL: ...` は読まないと書いてある |
| R6 | PR の本文で対応 | 本文はまだないので、確かめていない |
| R7 | 片付いた | 証跡の 16-17 行と 368-370 行に、計画を 9 つに直したコミットが書いてある |

### 新しい所見

| # | Severity | 所見 | Evidence | 直し方 |
| --- | --- | --- | --- | --- |
| N1 | LOW | sync-docs の報告書のファイル名が変わると、Pre-checks 2 の起点 `synced` が、名前を変えたコミットに移る。その前か同じコミットで書き換えた文書は出てこない。`git log` が今の名前のパスだけを見るため。`/sync-docs` は「あとの日に打っても名前を変えない」と決めているので、その決まりを破ったときにだけ起きる | `.claude/skills/pr/SKILL.md:23`(`synced=` の行)、`.claude/skills/sync-docs/SKILL.md:80`。一覧にあるスキルの書き換えと、報告書の日付の変更を 1 つのコミットにすると、出力は空だった | `git log` に渡すパスを `"$report"` から `'docs/reports/sync-docs-*.md'` に変える。下の 16 の場面で試し、この場面だけが止まる側に変わり、ほかの結果は同じだった。直さないなら、PR の本文の「分かっている穴」に足す |

### Pre-checks 2 を試した場面

スキルの文からコマンドを取り出し、一時リポジトリで sh、bash、zsh、dash で打った。
4 つの shell の出力は、どの場面でも同じだった。

| 場面 | 出力 |
| --- | --- |
| `/sync-docs` のコミットの直後 | なし |
| そのあとに triage の報告書と、tech-debt の 1 行を足す | なし |
| 一覧にあるスキルをあとで書き換える(コミットの前と後) | そのスキル |
| さらに sync-docs の報告書の文を直す | そのスキル。起点は動かない |
| 埋めた SHA が短く、報告書の SHA が長い | なし |
| 埋めた SHA が長く、報告書の SHA が短い(分かっている穴) | `not committed, or about another review` |
| 書き換えと、報告書の日付の変更を 1 つのコミットにする | なし(N1) |
| 別の文書が merge で入る | その文書 |
| sync-docs のコミットが merge で入り、そのあと一覧のスキルを書き換える | そのスキルと、レビューのあとに変わったコード |
| 書き換えを sync-docs のコミットに `--amend` で混ぜる | なし(分かっている穴の、コミットまでの書き換えと同じ) |
| 報告書を、直した文書より先にコミットする | 直した文書。`/implement` の 13.c は 1 つのコミットにすると決めている |
| 直した文書を、報告書より先にコミットする | なし |
| `log.showSignature`、`color.ui=always` などの利用者の設定 | 正しく出る |
| 一覧にある文書を消す | その文書 |
| 未追跡の文書を足す | その文書 |

所見にしなかったもの: 証跡の 135 行と 303 行は、Pre-checks 2 が何も出さないとき終了コード 1
で終わると書いている。今のコマンドは 0 で終わるが、どちらもその時点のコミットの記録で、
スキルは出力で判断すると書いているので、読み違えても結果は変わらない。

### 2 回目に打ったテスト

どれも e50646c5 で打ち、全部通った(macOS)。

| テスト | 件数 |
| --- | --- |
| `tests/test-check-pipeline-sync.sh` | 254(14 件増えた) |
| `tests/test-run-checks.sh` | 532 |
| `tests/test-self-review-scope.sh` | 364 |
| `tests/test-sync-docs-scope.sh` | 265 |
| `tests/test-agent-phase-boundaries.sh` | 112 |
| `go test ./internal/insights/ ./internal/scaffold/`(キャッシュの結果) | 通過 |
| `go test ./internal/cli/ -run 'Insights\|ExecuteInit_RendersCodexSurfaces'` | 通過 |

### 2 回目の未確認

- フルのテスト。TASK の指示で gate に任せた
- 足した 14 件の Linux での実行
- 新しい Pre-checks 2 の文を、エージェントに読ませて進める通し
- PR の本文(R6 の 1 文と、分かっている穴 3 つ)
- 1 回目の未確認のうち、ほかのものは変わらない

## 3 回目(review-3)

- TASK: review-3
- HEAD: 52c44b3e8d77e91805522f1c6d2baf160c2405a8
- Base: ec594dc9fb83ecc630c8239259d57f42e3430baf(merge-base)
- 範囲: `91b3833d..HEAD` の 1 コミット(52c44b3e)

### 3 回目の結論

merge してよい。cross-review c1 の WORTH_CONSIDERING 2 件は、どちらも片付いた。2 件目は
2 回目の N1 と同じものなので、N1 も片付いた。新しい所見は LOW が 1 件(N2)で、merge を
止めるものではない。受け入れ条件 10 件の判定は、どれも met のままで変わらない。

### 3 回目のゲート

`./scripts/run-static-verify.sh` は終了コード 0。開始と終了の HEAD はどちらも 52c44b3e。
log は `docs/evidence/verify-2027-01-01-081838.log`(git には入らない)。

### cross-review の 2 件の片付き具合

| # | 状態 | 確かめたこと |
| --- | --- | --- |
| c1-1(手順 3 のあとの gate) | 片付いた | `.claude/skills/pr/SKILL.md:46`。手順 2 か 3 でコミットを足したか書き換えたとき、手順 3 で base を取り込んだときに、push の前に `--pr-gate` を打ち直すと読める。下流で試すと、`.gitallowed` か `.gitattributes` の直しでは 1、記録のコミットと記録の書き換えでは 0 だった。1 のときに従う先(Pre-checks 1)も書いてある。`.gitallowed` を足したあと検査とレビューをやり直すと 0 に戻るので、同じところを回り続けることはない |
| c1-1(手順 8 の「gate は除く」) | 正しい | `.claude/skills/pr/SKILL.md:75`。計画を移したあとの gate は、直すものがなくても 1 になる(`no single plan`)。ほかの計画が 1 つ `docs/plans/active/` にあると、その計画を読んで別の理由で 1 になる。「計画が見つからない」という理由の文とは少し違うが、gate を打たないという結論は同じ |
| c1-2、N1(報告書の名前) | 片付いた | `.claude/skills/pr/SKILL.md:15`、`:24`、`:26`。名前の変更と書き換えを 1 つのコミットにしても、別々のコミットにしても、書き換えた文書が出る。下の表のとおり、通常の流れと別のタスクの報告書では止まらない |

4 面のコマンドは同じ内容。

### 3 回目の新しい所見

| # | Severity | 所見 | Evidence | 直し方 |
| --- | --- | --- | --- | --- |
| N2 | LOW | 利用者の git の設定が `grep.patternType=fixed` だと、Pre-checks 2 が正しい報告書でも必ず止まる。足した `git grep -q` は、この設定を読んでパターンをただの文字列として探すため。出る文は `not committed, or about another review` なので、やり直しても同じところで止まり、原因も分からない。見逃す側には働かない。前のコマンドは `git log -G` だけで、この設定を読まなかった | `.claude/skills/pr/SKILL.md:26`。`/sync-docs` のコミットの直後に設定だけを変えて打った。`default`、`basic`、`extended`、`perl` では何も出ず、`fixed` でだけ止まった | `git grep -qG` と書き、正規表現の種類を固定する。この形では `fixed` でも何も出ず、別のレビューの報告書は止まった。この設定を使う人は少ないので、後続に回してもよい |

### 前のコマンドと比べた場面

91b3833d と 52c44b3e のコマンドを、一時リポジトリの同じ場面で打った。今のコマンドは
sh、bash、zsh、dash で打ち、出力は同じだった。

| 場面 | 前 | 今 |
| --- | --- | --- |
| `/sync-docs` の直後。そのあとに triage の報告書と tech-debt の 1 行を足す | なし | なし |
| 2 回目のレビューと `/sync-docs`(同じ名前、別の名前) | なし | なし |
| 報告書の名前だけを変えてコミットする | なし | なし |
| 名前の変更と書き換えを 1 つのコミットにする | なし | 書き換えた文書 |
| 書き換えのコミットのあとに、名前を変える | なし | 書き換えた文書 |
| 前の報告書を消し、別の名前で書き直して、文書も書き換える | なし | 書き換えた文書 |
| merge コミットの中で、名前を変えて書き換える | `not committed` の行 | 書き換えた文書 |
| 別のタスクの報告書が先にある。それをあとで直す | なし | なし |
| `/sync-docs` のあとに main を merge し、別のタスクの報告書だけが入る | なし | なし |
| 別のタスクの報告書を渡す。報告書が前のレビューのまま | `not committed` の行 | `not committed` の行 |
| 同じレビューのまま、別の名前で 2 回目の `/sync-docs` を打つ | なし | 2 回目に直した文書 |
| 別の名前の報告書が、先に同じレビューを名指している | なし | `/sync-docs` が直した文書 |

余計に止まるようになったのは、最後の 2 行だけ。下から 2 行目は、受け入れると決まっている
「同じレビューのまま直しを足すと止まる」と同じ場面で、名前を変えると通り抜けていたものが、
決まりどおりに止まるようになった。最後の行は、2 つの報告書が同じコミットを名指すときにだけ
起き、見逃す側には働かないので、所見にしない。

もう 1 つ、手順 3 で文書だけの base を取り込むと、gate は 0 のまま、取り込んだ文書を一覧に
出す。Pre-checks 2 は打ち直さないので、そのまま進む。base の文書はそれぞれの PR で見て
いるので、所見にしない。この動きは今回の直しの前から変わらない。

### 3 回目に打ったテスト

どれも 52c44b3e で打ち、全部通った(macOS)。

| テスト | 件数 |
| --- | --- |
| `tests/test-check-pipeline-sync.sh` | 266(12 件増えた) |
| `tests/test-agent-phase-boundaries.sh` | 112 |
| `tests/test-skill-insight-cycle.sh` | 18 |
| `tests/test-pr-owner-lookup.sh` | 20 |
| `tests/test-check-skill-sync.sh` | 通過 |
| `go test ./internal/scaffold/` | 通過 |

### 3 回目の未確認

- フルのテスト。TASK の指示で gate に任せた
- 足した 12 件の Linux での実行
- 新しい手順 3 の文を、エージェントに読ませて進める通し
- PR の本文(R6 の 1 文、分かっている穴)
- origin/main は 78305f06(#395)まで進んだ。両方が変えたファイルは `AGENTS.md`、`README.md`、`docs/tech-debt/README.md` の 3 つで、試しの merge では `docs/tech-debt/README.md` だけが衝突した。取り込んだあとの内容は見ていない

## 4 回目(review-4)

- TASK: review-4
- HEAD: 3ea0560b01d36b16c0eaea8acd204bae399e2f9f
- Base: 78305f06096d812a69e0a11a3ee6642d847a2dce(origin/main。#395 まで)
- 範囲: main への rebase(前の HEAD は ed0c6f7f、前の base は ec594dc9)と、N2 の直しの 1 コミット(3ea0560b)
- これより前の節の SHA は rebase 前のもの。今の SHA は、3016a37f が 7768ae1b、a7689721 が 3bb998d8、e50646c5 が 607bec95、52c44b3e が 60958b03

### 4 回目の結論

merge してよい。rebase で変わったのは衝突を直したコミットだけで、main の行もこの機能の行も
残っている。#395 との食い違いはなく、N2 は片付いた。新しい所見はない(CRITICAL、HIGH、
MEDIUM、LOW とも 0 件)。受け入れ条件 10 件の判定は、どれも met のままで変わらない。

### 4 回目のゲート

`./scripts/run-static-verify.sh` は終了コード 0。開始と終了の HEAD はどちらも 3ea0560b。
log は `docs/evidence/verify-2027-01-01-083529.log`(git には入らない)。

### rebase

- `git range-diff ec594dc9..ed0c6f7f origin/main..HEAD` では、25 コミットのうち 24 が同じ。
  違いが出たのは 607bec95 の `docs/tech-debt/README.md` だけで、変わったのは足した行の前後の
  文脈。足した行そのものは同じ。26 番目の 3ea0560b は rebase のあとのコミット
- 両方が変えたファイルは `AGENTS.md`、`README.md`、`docs/tech-debt/README.md` の 3 つ。どれも、
  rebase の前と後で、この機能が足した行と消した行が一致し、main が足した行と消した行も
  一致した
- main だけが変えた 45 ファイルは、origin/main と同じ内容。この機能だけが変えたファイルで
  rebase の前と違うのは、N2 の直しの 5 つだけ
- 衝突の印は残っていない。`docs/tech-debt/README.md` の表は行が 1 つ増え、末尾に #395 の行(579 行目)と
  この機能の行(580 行目)が並ぶ。重複した行はなく、2 行とも列は 5 つ
- 計画の digest は `2fbb74f22672` で、`- Approved:` の行と一致する

### #395 との食い違い

- `AGENTS.md`: #395 が変えたのは Repo map の `internal/org/` の行だけ。この機能が変えたのは
  Primary loop の順番などで、同じ行は変えていない
- `README.md`: #395 は `ralph doctor` の行と、`send`、`resume` の段落に、claude の座席の状態の
  説明を足した。この機能が変えた順番の説明とは別の段落で、食い違いはない
- `docs/tech-debt/README.md`: 2 つの行は別の話で、互いを指していない
- #395 が足した行のうち、報告書、計画、証跡を除いたものに、消えたスキルとエージェントの
  名前(`/verify`、`/test`、verifier、tester)はない
- Go では、#395 は `internal/org/` と `internal/cli/` の doctor と org を、この機能は
  `internal/insights/`、`internal/scaffold/` のテスト、`internal/cli/` の insights を変えた。
  同じファイルはなく、両方のテストが通る

### N2

片付いた。`.claude/skills/pr/SKILL.md:26` が `git grep -qG` になり、4 面とも同じ内容。
一時リポジトリで、`grep.patternType` を設定しない場合と、`default`、`basic`、`extended`、
`fixed`、`perl` にした場合を、sh、bash、zsh、dash で打った。

| 場面 | 直す前 | 今 |
| --- | --- | --- |
| 正しい報告書(`fixed`) | `not committed` の行 | なし |
| 正しい報告書(ほかの 5 通り) | なし | なし |
| 別のレビューの報告書(6 通りとも) | `not committed` の行 | `not committed` の行 |
| `fixed` で、一覧にある文書をあとで書き換える(コミットの前と後) | `not committed` の行 | 書き換えた文書 |
| `fixed` で、レビューだけをやり直す | `not committed` の行 | `not committed` の行 |

足したテストは、`fixed` の設定で正しい報告書が止まらないことを確かめる。

### 受け入れ条件 10 の打ち直し

#395 も配るスキルを変えたので、9.1.0 の下流に 3ea0560b の開発版の `ralph upgrade` を打ち直した。
手を入れていない下流は終了コード 0 で 12 ファイルが消え、3 ファイルに手を入れた下流は 3 で
9 ファイルが消えた。Advisories の文書はどちらも 9 つで、計画のリリースノートの項目の一覧と
一致する。

### 4 回目に打ったテスト

どれも 3ea0560b で打ち、全部通った(macOS)。

| テスト | 件数 |
| --- | --- |
| `tests/test-check-pipeline-sync.sh` | 267(1 件増えた) |
| `tests/test-run-checks.sh` | 532 |
| `tests/test-self-review-scope.sh` | 364 |
| `tests/test-sync-docs-scope.sh` | 265 |
| `tests/test-slice-verification.sh` | 166 |
| `tests/test-agent-phase-boundaries.sh` | 112 |
| `tests/test-agent-models.sh` | 41 |
| `tests/test-skill-insight-cycle.sh` | 18 |
| `tests/test-check-skill-sync.sh` | 13 |
| `go test ./internal/insights/ ./internal/scaffold/`(キャッシュの結果) | 通過 |
| `go test ./internal/cli/`(insights、init、claude の座席の状態の分) | 通過 |
| `go test ./internal/org/`(報告書の名前、スキル、役割の雛形、claude の座席の状態の分) | 通過 |

### 4 回目の未確認

- フルのテスト。TASK の指示で gate に任せた
- 3 回目と今回に足したテスト 13 件の Linux での実行
- #395 の中身のよしあし。ここでは、この機能との食い違いだけを見た
- PR の本文(R6 の 1 文、分かっている穴)
