# レビュー: runtime-check のブランチ全体

- 日付: 2027-01-02
- TASK_ID: review-runtime-check
- 計画: `docs/plans/active/2027-01-01-runtime-check.md`
- 範囲: `origin/main` との merge-base から HEAD まで。今回新しく読んだのは `209b57df..58b8fc46`
- HEAD: `58b8fc46ae31a13e763966a118fe71d602ca8852`
- BASE: `b9ad7acee85c9a83e326160e57649fc7b11da37b`

## 結論

静的検査は通りました。所見は CRITICAL 0 件、HIGH 0 件、MEDIUM 0 件、LOW 4 件です。受け入れ基準は、AC7 の CI の実行(PR で見る)を除いて、11 個すべてを満たしています。

前回の所見 2 件(証拠の上書き、言語パックの選び方)は直りました。試行の記録は、書いてある判定が根拠から言え、確かめていないことも冒頭にあります。ただし、計画が記録を求めた項目が 1 つ抜けています(L4)。

Merge: してよい。PR の CI で `run-verify.sh` のログに ralph 自身の確認の行が出ることを確かめてください。

LOW のうち L1 と L4 は 1 行ずつの直しで済みます。L2 と L3 は `SKILL.md` を変えることになり、計画の決まりでは試行をやり直すので、PR に follow-up として書くことを勧めます。

## ゲート

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2027-01-01-154052.log` |

試行の記録がコミットされたあとに打ちました。検査の前も後も HEAD は `58b8fc46` で、未コミットのファイルはありません。

所見の裏を取るために、repo の外の clone でも動かしました。clone の中身は `1b264c4c` か `58b8fc46` で、2 つの違いは試行の記録の文書だけです。

| テスト | 結果 |
|---|---|
| `tests/test-runtime-check.sh` | macOS の `sh` で 562 件が通り、失敗 0 件。`sh` を `dash` に替えると 559 件が通り、失敗 0 件、skip 2 件 |
| `.ralph/local/test.d/runtime-check-cli.sh` | 通過 |
| `go test ./internal/scaffold/`、`tests/test-hook-wiring.sh` | 通過 |
| `check-skill-sync.sh`、`check-sync.sh`、`check-template-purity.sh`、`check-pipeline-sync.sh` | 通過 |

## 前回の所見の判定

| 所見 | 判定 | 確かめたこと |
|---|---|---|
| S5-M1 残した証拠に、壊れた機能の出力がない | 直った | `upgrade` を壊すと `step-upgrade.log` に理由が残り、画面に出るログも壊れた手順のものだけになった。`init` を壊したときも同じ。`server.sh` はテストの P の節が同じことを見る |
| S5-L1 言語パックを足すと `init` が落ちる | 直った | `elixir` を足した clone で 3 つの機能とも通る |

`prove` の控えは、コミットした中身のハッシュ `e2b409dc` で 3 つの機能の分が取り直されていました。

## 新しいコミットを読んだ結果

- `03b723fc`(見本の python3): 直しは正しいです。利用者の `HOME` がないと動かない代わりの python3 を置くテストもあります。ralph 自身の確認と見本のずれを見る検査も入りました。
- `d67b2b58`(印を付ける順番): スキル、hook の文、hook のコメントは新しい順番にそろっています。古い説明が残っているのは L1 の 1 か所です。順番は Go のテストが見ます。
- `ca736d70`(手順ごとのログ): 上の表のとおりです。
- `1b264c4c`(起動に失敗した理由): 本物の Node で 6 通りに落として確かめました。`throw`、拒否された Promise、見つからないモジュール、`console.error` だけで終わる場合は、理由の行が正しく出ます。`cause` のある例外では内側の原因が出ます。`Error: ...` を出したあと別の形で落ちると前の行が理由になりますが、試行の記録の「見つけて、直していないこと」に書いてあります。

## 所見

行番号は `58b8fc46` のものです。

### L1(LOW): `--help` に、変える前の順番の説明が残っている

- 場所: `scripts/runtime-check.sh:132` と `templates/base/scripts/runtime-check.sh` の同じ行
- 内容: `proposed` の説明が「note that the proposal was shown」のままです。いまは提案を書く直前に打つので、スキルと hook の文に合いません。
- 影響: スキルは `--help` がコマンドを説明すると書いています。これを読んだモデルが、見せたあとに打つ順番へ戻るおそれがあります。1 巡目の不合格と同じ形です。
- 直し方の案: 「note that the proposal is about to be written」のように変える。`SKILL.md` は変わらないので、試行のやり直しは要りません。

### L2(LOW): 「Fix」の表が、CLI の確認にないログを読むように言う

- 場所: `.claude/skills/runtime-check/SKILL.md:122`(写しも同じ)
- 内容: `app did not start` の行は「Read `app.log`」と書いています。`app.log` を作るのは `server.sh` だけで、`cli.sh` から作った確認では、理由は `start-build.log` などに残ります。
- 影響: 小さいです。失敗したときの出力の各行に、ログの名前が付いています。
- 直し方の案: 「Read the log that the lines above it name」のように、名前を決めずに書く。

### L3(LOW): 対話の画面で、提案の表が見えないまま選ぶことになるおそれがある

- 場所: `.claude/skills/runtime-check/SKILL.md:56`
- 内容: Claude Code では、表を書いた直後に `AskUserQuestion` で聞く手順です。この道具の説明文には、同じ手番で先に書いた文は、質問の画面が開いているあいだ利用者に見えないことがあり、質問だけで意味が通るように書く、とあります。手順は、機能の理由と道具を選択肢の説明にも入れるようには求めていません。
- 確かめたこと: 道具の説明文を読んだだけで、実際の画面では試していません。試行の記録も、この経路を「確かめていないこと」に挙げています。
- 直し方の案: 人が対話の画面で一度試し、表が見えなければ、選択肢の説明に理由と道具を入れる一文を足す。

### L4(LOW): 計画が求めた記録が 1 つない

- 場所: `docs/evidence/runtime-check-trial-2027-01-01.md`
- 内容: 計画の「試し方」は、Codex がスキル名なしで起動するかを、合否に入れずに見えたとおり記録すると決めています。記録には、起動したかどうかも、試していないことも書かれていません。T3 はスキルの名前を呼ぶ形だけです。
- 直し方の案: 見た結果があれば 1 行で書く。なければ、冒頭の「確かめていないこと」に足す。

## 試行の記録

**判定は根拠から言えるか。** 言えます。`SKILL.md` のハッシュは、1 巡目、3 巡目ともコミットの中身と一致しました。3 巡目の 3 つのコミットで `SKILL.md` と hook が同じという記述も正しいです。挙げているテストの節と Go のテストは実在し、562 件という数も手元の結果と同じでした。

**試した版がそろっていないこと。** T2 は `1b264c4c` の直しより前の見本で走らせています。記録はそのことと、直した見本を本物の Node と Playwright で別に確かめた結果を書いています。T2 で見るのは選んだ 1 つだけができることなので、判定は変わりません。

**確かめていないこと。** CI の実行と、対話の session での選び方が冒頭にあります。足りないのは L4 だけです。

T1〜T5、D1、D2、Ubuntu のコンテナでの実行は、TASK の指示どおり走らせ直していません。これらの結果は、記録に書いてあることを読んで判定しました。

## 計画とのずれ

- **印を付ける順番**: leader が決めたとおりで、記録に理由と残るおそれがあります。
- **Codex がスキル名なしで起動するか**: 記録がありません(L4)。
- **PR の雛形**: 計画は雛形に `pr-line` を足すとしています。実装は、行が出たときだけ一覧に足すという説明を雛形のコメントに置きました。消し忘れを防ぐための変更で、AC5 の検査も合わせてあります。
- **代わりの CLI**: 計画は `claude` だけですが、`codex` も置いています。質問の答えを変えずに済み、CI との差もなくなるので問題ありません。

変更したファイルは、計画の「Affected areas」に収まっています。計画のファイルは承認のあと変わっていません。

## 受け入れ基準

テストの節は `tests/test-runtime-check.sh`、Go のテストは `internal/scaffold/skill_runtime_check_test.go` のものです。

| 基準 | 判定 | 根拠 |
|---|---|---|
| AC1 構成がなければ提案しない | 満たす | A・L・B の節(`state=none`)、M の節(hook が黙る)、試行の T4 |
| AC2 1 度だけ、理由を添えて提案する | 満たす | M・N の節、`TestRuntimeCheckSkill_NotesAProposalBeforeItWritesIt`、試行の T1 と T3。番号で選ぶ経路での判定で、対話の経路は L3 |
| AC3 選んだものだけを作る | 満たす | 試行の T2(選んだ 1 つだけ)、T3(記録のほかに変更なし) |
| AC4 断ったら、構成が変わるまで出さない | 満たす | C・D・M の節。同じ clone と、記録をコミットした別の clone の両方 |
| AC5 答えるまで PR に未整備と入る | 満たす | G の節、`TestRuntimeCheck_PrShowsAnOpenProposal` |
| AC6 機能を足す計画に 1 行が要る | 満たす | H の節、`TestRuntimeCheck_PlanReadsTheStateAndAsksForTheLine`、`TestRuntimeCheck_WorkflowRuleHoldsThePlanLine` |
| AC7 `run-test.sh`、gate、CI で走る | CI は PR で見る。ほかは満たす | R の節(失敗が `run-test.sh` に伝わる)、試行の記録の `run-test.sh` の通し、`internal/org/gate.go:39`、`.github/workflows/verify.yml:39` |
| AC8 壊して失敗することを確かめる | 満たす | E・F の節、今の中身と一致する ralph 自身の 3 つの控え、試行の T2 の `prove` |
| AC9 起動の失敗と機能の故障を見分けられる | 満たす | P・Q・R の節(上限の時間で止まることも見る)、ralph 自身で起こした両方の終わり方、試行の T2 の 5 通り |
| AC10 通した結果と時間の記録 | 満たす | 試行の記録。Web は 2〜3 秒、ralph 自身は 2.5〜2.9 秒 |
| AC11 両方の CLI で動き、下流に配られる | 満たす | N の節(Codex の入口)、試行の T1〜T5、D1、D2 |

## 文書と動きの一致

README、`AGENTS.md`、`repo-map.md`、`ralph-workflow.md`、`post-implementation-pipeline.md`、`definition-of-done.md`、2 つの手順書、スキルを、いまのスクリプト、hook、見本と突き合わせました。違っていたのは L1 と L2 だけです。

templates の写しはすべて root と同じ中身で、スキルの 4 つの写しも一致しています。

ブランチの差分とコミットの本文に、会社名、個人のメールアドレス、手元の絶対パスはありません。コミットの作者のアドレスは、GitHub の noreply の形です。

差分の質(命名、読みやすさ、不要な変更、誤字、null の扱い、デバッグの残り、秘密情報、例外処理、security、保守性)について、上の所見のほかに指摘はありません。

## 確かめていないこと

- GitHub Actions での実行(PR で見る)
- `ralph org gate` を通した実行(コードで経路を確かめただけ)
- 対話の画面での提案と選択(L3)
- 試行の生の出力(記録に書いてあることだけを読んだ)

直さないと決めたもの(S1・S2 の L5、計画に `- Runtime check:` の行がないこと、`ralph init` の SIGTERM)は、所見に数えていません。
