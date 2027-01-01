# 検査のスクリプト化の通しの確かめ

計画 `docs/plans/active/2026-12-31-scripted-checks.md` の S9 の記録。ファイル名の
日付は計画の日付で、実際に打ったのは 2027-01-01(15:24〜)。

結果を先に書く。

- 検査、判定、集計は、計画の AC1〜AC3、AC5、AC7 のとおりに動いた(1)
- スキルの文だけを読んだ subagent は、手順 13 の a〜d と `/pr` の Pre-checks 1、2 を、
  やり直しなしで最後まで進めた。文の食い違いは見つかったが、止まったところはない(2)
- v9.1.0 の下流への `ralph upgrade` は、リリースノートの項目と 1 か所だけ違った。
  報告書の Advisories は 7 件ではなく 9 件で、`docs/reports/templates/` の
  `cross-review-triage-report.md` と `review-report.md` が項目の一覧にない(3)
- Codex の custom agent は動かせず、未確認(4)
- Linux のコンテナでは、2 つのテストがどちらも通った(5)

## 環境

- macOS(arm64)、Go 1.27.3、Claude Code、codex-cli 0.179.0、Docker 27.4.0
- 確かめたコミットは `da2c2052`。`go build -o <tmp>/bin/ralph ./cmd/ralph` で作った
  (`ralph version` は `dev`)。以下では「開発版」と書く
- PATH の ralph は 9.1.0(`f1d9bd12`)
- `<tmp>` は `$TMPDIR` の下に作った一時ディレクトリ、`<repo>` はこのリポジトリ。
  一時リポジトリはどれも `<tmp>` の下に置き、終わったあとに消した

下流の見本は、2 つの整数を足すだけの Go のコマンド `calc`(コード 2 ファイル、
テスト 1 ファイル、`docs/usage.md`)。`ralph init --yes --pack golang` で ralph の
ファイルを置いて main にコミットし、ブランチ `feat/sub` に、受け入れ条件が 2 件の
承認済みの計画と、引き算を足したコミットを置いた。`docs/usage.md` は足し算しか
書いていないままにし、古くなった文書の見本にした。

## 1. 新しい下流での検査と判定

開発版の `init` で作った下流で打った。表の「検査」は `./scripts/run-checks.sh`、
「status」は `--status`、「gate」は `--pr-gate` の終了コード。

| 場面 | 検査 | status | gate | 出た理由 |
| --- | --- | --- | --- | --- |
| 打つ前 | — | 1 | 1 | `no result: run ./scripts/run-checks.sh` |
| 両方通る | 0 | 0 | 1 | gate は self-review の報告書がないため |
| 静的検査だけ落ちる(gofmt で直る行) | 1 | 1 | 1 | `failed: the checks did not pass for <sha>` |
| 両方落ちる | 1 | 1 | 1 | 同上 |
| テストだけ落ちる | 1 | 1 | 1 | 同上 |
| 直して打ち直す | 0 | 0 | 1 | gate は報告書がないため |
| コードを 1 行直す(コミット前) | 2 | 1 | 1 | `stale: 1 file(s) ... for example calc.go`。検査はコミットしていない変更を挙げて断る |
| 同じ直しをコミットする | — | 1 | 1 | `stale` |
| 打ち直す | 0 | 0 | 1 | gate は報告書がないため |
| `docs/usage.md` だけを直す(コミットの前と後) | — | 0 | 1 | 同上 |
| `internal/prompts/x.md` を足す | — | 1 | 1 | `stale`。プログラムに埋め込まれうる場所の `.md` はコードと同じ扱い |
| それを消して元の内容に戻す | — | 0 | 1 | gate は報告書がないため |
| self-review の報告書の AC2 が `not met` | — | 0 | 1 | `<報告書>:19: AC2 is not met` |
| AC2 を `met` に直す | — | 0 | 0 | `PR gate: pass` |
| 報告書をコミットする | — | 0 | 0 | 同上 |

1 回目の検査で、報告書 `docs/reports/checks-2027-01-01-sub.md` が 1 つと、event が
2 行(`verify` と `test`、どちらも `"verdict":"pass"`、`"source":"pipeline"`)できた。
静的検査が落ちた回も、テストは続けて走った。

表のほかに、AC2 と AC3 の残りの場面を 2 つの下流で打った。

| 場面 | 検査 | status | gate |
| --- | --- | --- | --- |
| 言語 pack のない下流で、文書だけを変えた | 0 | 0 | 1(報告書がない) |
| 同じ下流で、走る検査のないコード(`tool.rb`)を足した | 2 | 1 | 1 |
| 検査が走っているあいだ | 2(2 つ目の検査) | 1(`running`) | 1 |
| 通ったあと、HEAD を変えずに main を HEAD まで進めた | — | 1(`stale: ... another scope`) | 1 |
| 報告書がそろったあと、スキルの本文、規則、`README.md` だけをコミットした | — | 0 | 0 |

1 行目の報告書には `pass (no check ran: docs-only change)` と残る。2 行目では、
端末と報告書の Notes の両方に、検証の足し方(`.ralph/local/verify.d/<name>.sh`、
`.ralph/local/test.d/<name>.sh`、`scripts/verify.local.sh`、`ralph pack add`)が出た。
最後の行では、gate は通しながら、変わった 4 つの文書を一覧に出した。

AC5 の場面は、gate が 0 になる報告書か計画を 1 か所だけ変えて打った。

| 変えたところ | gate | 出た理由 |
| --- | --- | --- |
| AC2 を `not met` にする | 1 | `AC2 is not met` |
| AC2 の行を消す | 1 | `AC2 is missing` |
| AC1 を 2 行にし、AC2 をなくす(件数は同じ) | 1 | `AC1 is there 2 times`、`AC2 is missing` |
| AC2 の判定を `partial` にする | 1 | `AC2 has the verdict "partial"; write met or not met` |
| 指摘を `CRITICAL` にする | 1 | `a CRITICAL finding` |
| AC2 の根拠を `-` にする | 1 | `AC2 has no evidence` |
| 計画の条件の文を変える(件数は同じ) | 1 | `the plan changed after the review` |
| 計画のチェックに印を付けるだけ | 0 | — |

### 指摘の種類の集計

検査の event 12 行に、種類のある event を 2 行(self_review に
`error-handling=3` と `naming=1`、cross_review に `error-handling=1` と
`test-coverage=1`)、種類のない event を 1 行(sync_docs)足した。

- `ralph insights`(終了コード 0)は 15 件を数え、表 `Finding kinds` に
  `error-handling` 4、`naming` 1、`test-coverage` 1 を出した
- `ralph insights --json`(0)の `finding_kinds` も同じ 3 件で、`total_events` は 15、
  `skipped_lines` は 0
- `--kind 'Error Handling=1'` は終了コード 1 で断られ、event は増えなかった
- 9.1.0 の `ralph insights` も同じファイルを読めた(0)。種類の表は出ない

## 2. スキルの文だけで進めた通し

1 の下流の写し(検査も報告書もまだない状態)で、手順 13 の a〜d と、`/pr` の
Pre-checks 1 と 2 を subagent に順に行わせた。下流の `SKILL.md` を読んで書いてある
とおりに進めるように伝え、Skill ツール、push、`gh`、`codex` は使わせず、
`run-checks.sh` の中も読ませなかった。`[standard].cross_review` は off のまま。
`/implement` が残すはずの `active-plan.json` は先に置いた(`cycle-count.json` は置き忘れた)。

| 手順 | 結果 |
| --- | --- |
| 13.a 検査 | `run-checks.sh` が 0、`--status` が 0 |
| 13.b self-review | `reviewer` を呼べた。CRITICAL なし、LOW 1 件(種類は `duplication`)、AC1 と AC2 は `met`。報告書は雛形の形どおりで、gate が読めた |
| 13.c sync-docs | `doc-maintainer` を呼べた。足し算しか書いていなかった `docs/usage.md` を見つけて直し、報告書の `## Changed docs` に挙げた。コミットのあとの `--status` は 0 |
| 13.d cross-review | `ralph config get standard.cross_review` が `false` なので飛ばした。`docs/reports/cross-review-triage-sub.md` に `Reviewer status: skipped (off: [standard].cross_review)`、event に `"verdict":"n/a"` が残った |
| Pre-checks 1 | `--pr-gate` が 0。レビューのあとに変わった文書として `docs/usage.md` を挙げた |
| Pre-checks 2 | 何も出ず、合格。2 つの報告書の `Reviewed commit` は同じ |

終わったあとの下流で `--status` と `--pr-gate` を打ち直し、どちらも 0 だった。
event は 5 行で、self_review の行にだけ `finding_kinds` があった。

Pre-checks 2 は別の写しでも打った。レビューのあとに `README.md` へ 1 行足すと、
`--pr-gate` は 0 のままだが、Pre-checks 2 は `README.md` を出したので、止まる。

### 食い違う文と、足りない文

直すとよいものを先に並べる。行は確かめたコミットのもので、スキルのパスは
`.claude/skills/` を省いた。

| 場所 | 内容 | 入った時期 |
| --- | --- | --- |
| `pr/SKILL.md:21` | Pre-checks 2 のコマンドは、合格のとき(何も出ないとき)に終了コード 1、止めるべきときに 0 で終わる。最後が `grep -v` のため。文は「何も出ないこと」とだけ書くので、終了コードで見ると逆に読む | この機能 |
| `implement/SKILL.md:53` | d の前にコミットするものに、計画のファイルがない。`/sync-docs` は計画のチェックに印を付けるので、書いてあるとおりだと計画だけがコミットされずに残る | この機能 |
| `self-review/SKILL.md:115-116` | 報告書は「次のレビューか `/pr` がコミットする」と書くが、`implement/SKILL.md:53` では 13.c がコミットする | この機能 |
| `implement/SKILL.md:53` | 記録を 1 つのコミットにすると書くが、検査の報告書と event は `/self-review` の手順 2 が先にコミットするので、2 つに分かれる | この機能 |
| `self-review/SKILL.md:114` | 報告書の日付の時間帯を書いていない。検査と sync-docs の報告書は UTC なので、日本の 0 時から 9 時までは日付がずれうる | この機能 |
| `.claude/rules/ralph/subagent-policy.md:9` | 検査が 0 で終わったら続きを走らせると書くが、`implement/SKILL.md:51` は、終了コードだけでは足りず `--status` が 0 のときだけ進むと書く | この機能 |
| `pr/SKILL.md:11` と `28` | 11 行目は、落ちたら直して最初からやり直すと書き、28 行目は、止まって足りないものを説明すると書く。この通しでは通らなかった道筋 | 11 行目はこの機能、28 行目は前から |
| `cross-review/SKILL.md:120` | `Driver:` と `Reviewer:` を 1 行に書くと言うが、雛形は 2 行 | 前から |

subagent が迷って自分で決めた文は、ほかに次のとおり。

- `implement/SKILL.md:52` の「the first step of b」。b には番号の付いた手順がない
- `implement/SKILL.md:45`。計画の Progress checklist に、手順 13 のあいだは誰が印を付けるか
- `cross-review/SKILL.md:36` と `132`。飛ばすときの `Base branch:` と
  `Self-review cross-ref:` に何を書くか、報告書を誰がコミットするか
  (`/pr` の手順 2 が拾う)
- `self-review/SKILL.md` の `- Merge:` に書く語、Test plan が空のときの扱い、
  コミットメッセージの形
- `sync-docs/SKILL.md:47`。印を付けるチェックに受け入れ条件を含むか
- `sync-docs/SKILL.md:35` と `38`。`add` のような短い語は、関係のないスキルの文に
  たくさん当たり、全部は読めない
- `self-review/SKILL.md:80` の `docs/tech-debt/README.md` と、`sync-docs/SKILL.md:65` の
  `docs/architecture/repo-map.md`。作ったばかりの下流にはどちらもない

この通しで分かることには限りがある。通ったのは成功する道筋だけで、検査の失敗、
CRITICAL の指摘、`not met`、エージェントを呼べないときの分岐は通っていない。
subagent には、このリポジトリの同じ規則が会話の文脈として先に入っていた。
エージェントの定義は下流からでなくこのリポジトリから読まれたが、2 つのファイルは
下流のものと同じ内容だった。

## 3. v9.1.0 の下流への upgrade

9.1.0 の `init` で作った下流を 2 つに写し、開発版の `ralph upgrade` を打った。
片方はそのまま、もう片方は消えるファイル 3 つ(`.claude/skills/verify/SKILL.md`、
`.claude/agents/tester.md`、`.codex/agents/verifier.toml`)に 1 行足してから打った。

| | 手を入れていない下流 | 手を入れた下流 |
| --- | --- | --- |
| 1 回目の終了コード | 0 | 3 |
| created / updated / deleted | 3 / 33 / 12 | 3 / 33 / 9 |
| 残った定義とスキル | なし | 手を入れた 3 ファイル |
| 空で残ったディレクトリ | `.claude/skills/` と `.agents/skills/` の `verify`、`test` の 4 つ | `.claude/skills/verify` を除く 3 つ |
| 残った雛形 | `docs/reports/templates/` の `verify-report.md`、`test-report.md` | 同じ |
| Advisories | 9 件 | 同じ 9 件 |
| `check-skill-sync.sh` | 0 | 1(`skill 'verify' exists in .claude/skills but not in .agents/skills`) |
| `check-template.sh` | 0 | 0 |
| `./scripts/run-static-verify.sh` | 0 | 0 |
| 手で消したあと(手を入れていないほうはそのまま)の 2 回目の upgrade | 0(no-op) | 0 |
| 2 回目のあとの `check-skill-sync.sh`、`check-template.sh`、`run-static-verify.sh` | 0、0、0 | 0、0、0 |

- 消えたのは、スキル `verify` と `test` の `SKILL.md` と `template.md` が 2 面で 8 つ、
  エージェント verifier と tester の定義が 2 面で 4 つ
- 増えたのは `scripts/run-checks.sh` と、`sync-docs` の `template.md` の 2 面
- 空のディレクトリは git が記録しないので、コミットには現れない
- 手を入れた下流で `ralph adopt <path>` を打つと、3 ファイルとも終了コード 1 で
  `retired` と出て、ファイルは残った。続けて打った upgrade も 3
- エージェントの定義 2 つを `ralph eject` し、スキルを手で消すと、upgrade は 0。
  定義 2 つは下流のものとして残った
- upgrade した下流で、引き算を足すブランチを作って `run-checks.sh` を打つと 0、
  `--status` も 0 だった

### リリースノートの項目との突き合わせ

計画の Rollout にある項目を、上から順に見た。

| 項目 | 結果 |
| --- | --- |
| 実装のあとの順番 | 合う。下流の `post-implementation-pipeline.md` に新しい順番がある |
| `/verify` と `/test` が消え、3 つのスクリプトを使う | 合う。同じ規則に、片方だけ走らせる 2 つのスクリプトの案内がある |
| verifier と tester が消える | 合う |
| 手を入れたファイルの扱い(残る、3、adopt では消えない、eject、`check-skill-sync.sh`) | 合う |
| `/self-review` が受け入れ条件も見て、reviewer が opus で動く | 合う。定義の `model:` が `sonnet` から `opus` になった |
| 受け入れ条件には PR の前に確かめられるものだけを書く | 合う。計画の雛形は seed なので、下流では手で直すまで古い文のまま |
| 検査が古いか落ちていると止まる。走る検査がないコードの変更も止まる。文書だけなら通る | 合う(1 の表) |
| 検査のあとの文書の直しでは打ち直さない。PR の CI で全部の検査を走らせておく | 合う。下流に配る `verify.yml` は `run-verify.sh` を打ち、その既定は全範囲 |
| Advisories を見て手で直す文書 7 つ | **違う**。7 つに加えて `docs/reports/templates/cross-review-triage-report.md` と `docs/reports/templates/review-report.md` も出た |
| `verify-report.md` と `test-report.md` が残る | 合う。消しても upgrade は 0 のまま |
| `ralph insights` に種類の表が増える | 合う(1) |

足りない 2 つのうち、`cross-review-triage-report.md` は新しい `/cross-review` が
雛形として読む。下流で直さないと、`Kind` の列と `Checks report` の行がない。
`review-report.md` を読むスキルはない。人がこれを写して書くと、`--pr-gate` が要る
`Reviewed commit`、`Plan digest`、受け入れ条件の表がない。

Advisories が出るのは 1 回目の報告書だけだった。手を入れた下流の 2 回目の報告書では、
文書をまだ直していないのに 0 件になった。終了コード 3 のあとに打ち直す人は、1 回目の
報告書を見る必要がある。

### 古い順番が残る下流での check-pipeline-sync.sh

このスクリプトは下流にも配られるが、ほかのスクリプト、hook、CI からは呼ばれない。
手で打つと、upgrade のあとの下流では終了コード 1 で、次の 5 行が出た。

```
FAIL: .codex/AGENTS.override.md: missing pipeline step reference(s): run-checks
FAIL: .codex/AGENTS.override.md: the old order, self-review → verify, is still there (the lines above)
FAIL: docs/quality/definition-of-done.md: missing pipeline step reference(s): run-checks
FAIL: docs/quality/definition-of-done.md: the old order, self-review → verify, is still there (the lines above)
FAIL: README.md: missing pipeline step reference(s): run-checks, self-review, sync-docs, cross-review
```

前の 4 行は、Advisories の 9 つの文書を新しい文に差し替えると消えた。最後の行は
下流のプロジェクトの README の話で、9.1.0 でも同じ理由で 1 だった。README に順番を
1 行書くと 0 になる。開発版の `init` で作ったばかりの下流も、この行だけで 1 になる。

### このリポジトリの AC4、AC8、AC9

- `git ls-files | grep -cE 'agents/(verifier|tester)\.'` と
  `git ls-files | grep -cE 'skills/(verify|test)/'` は、どちらも 0 件
- `post-implementation-pipeline.md` と `README.md` の両方に、`run-static-verify.sh` と
  `run-test.sh` の案内がある
- `git archive HEAD` の写しで `check-pipeline-sync.sh` は 0。
  `docs/quality/definition-of-done.md` に古い順番を 1 行足すと 1

## 4. Codex の custom agent(未確認)

`reviewer` と `doc-maintainer` を 1 回ずつ
`codex exec --subagents --sandbox workspace-write` で呼んだが、どちらも数秒で
終了コード 1 になり、エージェントは動かなかった。

```
ERROR: The 'gpt-5.6-sol' model is not supported when using Codex with a ChatGPT account.
```

下流の `.codex/config.toml` が `model = "gpt-5.6-sol"` を指定していて、この機械の
アカウントではそのモデルを使えない。認証は通っている。モデルを替えたやり直しは
していないので、報告書の形を `--pr-gate` が読めるかは、Codex の側では未確認。
origin/main では #393 でこの指定がなくなっているが、確かめたコミットには入っていない。
rebase のあとか、`-m` でモデルを渡せば打てる見込みがある。

2 回とも、ログに `hook: SessionStart Failed` が 2 行と `hook: UserPromptSubmit Failed` が
1 行あった。利用者の側の hook と下流の hook のどちらが落ちたのかは調べていない。

この 2 回の前に、信頼の設定を渡す `-c` の書き方を誤って起動前に終わった回が 2 回ある。
利用者の `~/.codex/config.toml` は、前後でハッシュが同じだった。

## 5. Linux のコンテナ

`git archive HEAD` を `ubuntu:24.04`(aarch64、`/bin/sh` は dash、awk は mawk、
git 2.43.0、jq 1.7)に渡し、root でない利用者で 1 回ずつ打った。

| テスト | 終了コード | 結果 |
| --- | --- | --- |
| `tests/test-run-checks.sh` | 0 | PASS 532、FAIL 0 |
| `tests/test-check-pipeline-sync.sh` | 0 | 225 passed、0 failed |

## 確かめの途中の誤り

- 1 の表の「元の内容に戻す」は、最初は commit-msg の hook に断られてコミットできなかった。
  コミットの型に、下流が認めない `revert:` を使ったため。`chore:` に直して打ち直した

## 未確認

- Codex の custom agent が書く報告書の形(4)
- スキルの文のうち、失敗したときの分岐(2)
- 下流の seed の文書に利用者が手を入れていた場合の Advisories の差分
- 実際の PR の作成(push と `gh` は打っていない)と、CI での全部の検査
