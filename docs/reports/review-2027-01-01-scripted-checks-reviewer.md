# レビュー報告書: scripted-checks(review-1)

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- TASK: review-1
- HEAD: 3016a37f751c3d6eb084264846953671b9fae883
- Base: ec594dc9fb83ecc630c8239259d57f42e3430baf(origin/main)
- Plan: docs/plans/active/2026-12-31-scripted-checks.md(digest `2fbb74f22672`、`- Approved:` の行と一致)
- 範囲: `origin/main...HEAD` の全体(18 コミット、147 ファイル、追加 7,395 行、削除 1,844 行)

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
