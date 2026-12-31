# 静的検査とテストをスクリプトで走らせ、モデルの確認を2つのレビューに絞る

- Status: Draft
- Approved: TBD
- Owner: scripted-checks の leader(org runtime)
- Date: 2026-12-31
- Related request: 分割計画 flow-improve の機能 scripted-checks
- Related issue: #382
- Type: feat
- Branch: feat/scripted-checks

## Objective

`/verify` と `/test` をモデルの手順からスクリプトの実行に変え、モデルの確認を self-review と cross-review に絞る。実装のあとの順番は次のとおりになる。

```
scripts/run-checks.sh → /self-review → /sync-docs → /cross-review → /pr
```

検査の結果は、走らせたときのコミットの SHA と結び付けて残す。`/pr` は、その結果が今の内容に対するものかをスクリプトで確かめ、古ければ進まない。

## 全機能の座席に適用する決まり

タスクの囲みを原文のまま写す。

```
## 目的

検証をスクリプトに寄せ、実際に動かす確認と、ralph 自身を直す仕組みを足す。座席の制御は公式の手段に近づける。

## 全機能の決まり

- 計画、報告書、PR の本文は日本語、コミットは英語の Conventional Commits で書く。帰属の行(Co-Authored-By など)は付けない
- このリポジトリは公開されている。会社名、個人のメールアドレス、下流のプロジェクトの名前や内容を、コミット、PR、報告書に書かない
- 予約したパスと共有のパスだけを変える。ほかのファイルの変更が要ると分かったら、変えずに BLOCKED を上げる
- 共有のパスは、ほかの機能の org も同時に変える。変更は必要な行だけにし、並べ替えや書き直しをしない
- ルートと `templates/base/` の写し、`.claude/skills/` と `.agents/skills/` の写しをそろえる(`scripts/sync-skills.sh`)
- 利用者に見える変化は、PR の本文の「リリースノートの項目」に書く。`internal/upgrade/notes/` には書かず、リリースもしない
- GitHub に書き込む `gh` は、同じコマンドの中で先に `gh auth switch --hostname github.com --user yoshpy-dev` を打つ
- push の前に `./scripts/secret-scan-branch.sh --strict` を打ち、終了コードが 0 のときだけ push する。force push と `--no-verify` は使わない

## この機械で落ちるテスト

`tests/test-secret-scan.sh`、`tests/test-detect-changed-languages.sh`、`tests/test-xreview-helpers.sh` の 3 本は、この機械の設定が原因で、変更前の main でも落ちる。CI では通る。

- 避けるためにテスト、git の設定、`rm` の確認用スクリプトを変えない
- gate が落ちたら、落ちたテストの一覧と log のパスを BLOCKED に書いて上げる。3 本のほかに落ちたテストがあれば、先に直す
```

人の決定(2026-12-31 23:15 ごろ、`ORIGIN: human` の DECISION)が、上の囲みの「この機械で落ちるテスト」の節に優先する。3 本のテストを、git hook、git の設定、`rm` の確認用スクリプトを変えずに、テストの側で直す(S0)。直したあとは 3 本も通るはずなので、落ちたら既知の失敗とせず、原因を調べる。

この機能だけの決まり:

- `ralph org gate` が走らせる `scripts/run-static-verify.sh` と `scripts/run-test.sh` の動きは変えない
- この org の leader と座席は、変更前のスキルと定義で最後まで動く。作業中に自分の手順を新しい順番へ切り替えない
- 次のものは、名前も動きも変えない: `scripts/run-verify.sh`、`run-static-verify.sh`、`run-test.sh`、エージェント `doc-maintainer` の名前、計画の雛形の `1. <slice> — verify:` の行の形(org の leader のテストが読む)、CI の job 名 `check` と `verify`(main の必須の検査)
- `tests/test-detect-changed-languages.sh` と `tests/test-xreview-helpers.sh` が確かめるスクリプトを変えたら、変えた内容と CI の結果を PR の本文に書く

## Scope

- この機械で落ちる 3 本のテストの修正(人の決定)
- 新しいスクリプト `scripts/run-checks.sh`。静的検査とテストを続けて走らせ、報告書と insight event と結果の記録を残す。結果が今の内容に対するものかも答える
- `/verify` と `/test` を、スクリプトを 1 回走らせるだけの薄いスキルにする
- `/self-review` に受け入れ条件の確認を、`/sync-docs` に文書のずれの確認を移す
- エージェント verifier と tester の削除、reviewer のモデルの変更(sonnet から opus)
- insight event の指摘の種類と、`ralph insights` の種類ごとの集計
- 順番を書いた規則、スキル、文書、テストの更新

## Non-goals

- `scripts/run-verify.sh`、`run-static-verify.sh`、`run-test.sh` の変更
- CI の job の名前と構成の変更
- 指摘の種類からルールやテストを作る仕組み(#385)
- アプリを起動して確かめる検証(#384)、PR を使わない進め方(#387)
- `/self-review` を続けるかどうかの見直し
- org runtime の役割の雛形(`internal/org/prompts/`)の変更。機能の org は今までどおり `ralph org gate` を使う
- `docs/roadmap/harness-maturity-model.md` と `docs/specs/` の変更。前者はスキルの名前を並べているだけで、案 1a なら今の文のまま正しい。後者は過去の記録

## Assumptions

- 検査の結果を手で書き換える人やエージェントは想定しない。`run-checks.sh` が防ぐのは取り違えと打ち忘れで、改ざんではない
- `run-static-verify.sh` と `run-test.sh` は、落ちたら 0 以外で終わり、log のパスを `Evidence saved to: <パス>` の行で出す(`scripts/run-verify.sh:304`)
- `jq` は insight event の追記にすでに要る。`run-checks.sh` は、検査を走らせることと結果を残すことには `jq` を要らないようにする

## Affected areas

| 領域 | ファイル |
| --- | --- |
| スクリプト | `scripts/run-checks.sh`(新規)、`insights-append.sh`、`check-pipeline-sync.sh`、`check-template.sh`、`check-sync.sh` |
| スキル(4 面) | `verify`、`test`、`self-review`、`sync-docs`、`implement`、`cross-review`、`pr`、`plan`(雛形)、`audit-harness` |
| エージェント(4 面) | `reviewer`、`doc-maintainer` の変更、`verifier`、`tester` の削除 |
| 規則 | `post-implementation-pipeline.md`、`subagent-policy.md`、`model-routing.md`、`git-commit-strategy.md`、`ralph-workflow.md` |
| Go | `internal/insights/`、`internal/cli/insights.go`、`internal/cli/cli_test.go`、`internal/scaffold/embed_test.go` |
| 文書 | `README.md`、`AGENTS.md`、`.ralph/core/AGENTS.core.md`、`docs/quality/`、`docs/insights/README.md`、`docs/reports/`(README と templates)、`docs/recipes/codex-setup.md`、`docs/architecture/repo-map.md`、`.codex/` の 2 つの文書、`docs/plans/templates/feature-plan.md` |

4 面は `.claude`、`.agents`(エージェントでは `.codex`)と、それぞれの `templates/base/` 側を指す。

## Visual review

図解ページは `.harness/state/plan-visual/scripted-checks.html`(git には入れない)。図は draw.io で 6 枚描いた。やさしい図が 3 枚、詳しい図が 3 枚。`plan-visual.sh lint` は 0 で終わり、全部の図を撮影して読んだ。

## Design decisions

### 分かれ目(人が選ぶ)

**FORK 1: `/verify` と `/test` を直接呼んだときの動き**

- a(推奨): スキルを残し、`/verify` は `run-static-verify.sh` を、`/test` は `run-test.sh` を 1 回走らせて、合否と log のパスを伝えるだけにする。報告書、event、結果の記録は残さないので、`/pr` に進む根拠にはならない
- b: 両方のスキルを消す。`ralph upgrade` で下流からも消える
- 理由: 作業の途中で片方だけ打ちたい場面が残る。#384 も `/test` の名前を前提にしている。b はスキルが減るぶん文書が短くなるが、慣れた呼び方が前触れなく消える

**FORK 2: 検査のあとに変わっても、結果を今のものとみなすファイル**

- a(推奨): 記録だけ。`docs/reports/` の直下の報告書(README を除く)、`docs/evidence/`、`docs/insights/events/`、`docs/plans/active/` と `archive/` の計画。`/sync-docs` がほかの文書を直したら、cross-review の前に検査をもう 1 回走らせる
- b: a に加えて `docs/` の全体と `*.md` も許す。検査は 1 回で済む
- 理由: このリポジトリのテストは規則、スキル、README の文も読むので、文書の直しでも落ちうる。b はそれを見逃す。a の費用は検査の打ち直しで、モデルは使わない。このリポジトリの `run-test.sh` は過去の報告書で 1,172〜1,794 秒(20〜30 分)かかっており、文書を直したタスクはその分だけ延びる
- どちらの案でも、`.md` の直しで古くなるのは検査の結果だけで、self-review の結果は古くならない(D10)

**FORK 3: PR を作るまで確かめられない受け入れ条件の扱い**

- a(推奨): 判定を `met`、`not met`、`after-pr` の 3 つにする。`after-pr` は、PR の本文や CI の結果のように、PR がなければ確かめられない条件だけに使う。`/pr` はそれを本文に「未確認」として書き、PR を作った直後、worktree を片付ける前に確かめる。満たしていなければ完了と報告せず、worktree を残して直す。CI のように待つものは未確認のまま本文に残し、merge する人が見る
- b: 判定を `met` と `not met` の 2 つにする。PR がなければ確かめられない条件は `not met` になり、PR に進めない。計画の受け入れ条件にはそういう条件を書かず、Rollout に書く
- 理由: この計画の最後の条件(リリースノートの項目)も PR の本文が対象で、b では進めない。a の弱みは、確かめる手間を惜しんで `after-pr` にする抜け道になること。使ってよい条件をスキルに書き、`--pr-gate` が `after-pr` の行を一覧に出す

**FORK 4: 検査が落ちたまま PR に進める例外**

- a(推奨): 例外を作らない。検査が通るまで `/pr` は進まない。検証対象がないとき(終了コード 2)も止まり、端末と報告書に検証の足し方(`.ralph/local/verify.d/` と `test.d/`)を出す
- b: 人が受け入れると決めたときだけ、`run-checks.sh --accept '<理由>'` で進める。受け入れはそのコミットと落ちた検査の log に結び付け、`/pr` が理由を本文に書く
- 理由: 受け入れ条件の「落ちたら PR の作成に進まない」をそのまま満たし、作るものも減る。この機械でいつも落ちていた 3 本は S0 で直るので、b が要る場面は減った。b は、エージェントが人の決定なしに打つことを止められない
- a の影響: 検証対象がない下流のプロジェクトは、今は `/verify` の partial の判定で通ることがあるが、検証を足すまで進めなくなる

### 決めたこと(分かれ目ではないもの)

- **D1: 1 つのスクリプトに 3 つの使い方を持たせる。** 引数なしで検査、`--status` で結果が今のものか、`--pr-gate` で PR に進めるか。記録とみなすパスの一覧を 1 か所に置くため、分けない
- **D2: 静的検査が落ちてもテストを走らせる。** 直す前に落ちたものが全部見えるほうが、打ち直しの回数が減る
- **D3: コミットしていない変更があれば走らせない。** 記録以外の変更か未追跡のファイルがあれば、一覧を出して終了コード 2 で止まる。結果をコミットに結び付けられないため。検査の途中で HEAD か記録以外のファイルが変わったら、結果を fail にする
- **D4: 結果は内容で比べる。** `git diff --name-only <検査のコミット> HEAD` と作業ツリーの変更に、記録以外のパスが 1 つもなければ今の結果とみなす。名前の変更は移動元も見る(`--no-renames`)。付けないと、コードを `docs/reports/` へ移した変更が記録だけに見える。記録のコミットや、内容の変わらない rebase では古くならない。検査のコミットが見つからなければ古いとみなす。中身が同じでも、比べる基準のブランチが変わると走らせる範囲が変わる。そこで `scripts/detect-changed-languages.sh` の出力(範囲、言語、プロジェクトの場所)を控え、`--status` で同じスクリプトを打って、違えば古いとみなす。全範囲(`RALPH_VERIFY_SCOPE=full`)で走らせた結果には、この比較は要らない
- **D5: 結果の置き場所は `.harness/state/standard-pipeline/checks-result`。** `key=value` の行で持ち、走り始めに消し、終わりに一時ファイルから置き換える。途中で止まった検査の結果は残らない。worktree ごとにロック(ディレクトリと pid)を取り、検査が走っているあいだは、2 つ目の検査を終了コード 2 で断り、`--status` と `--pr-gate` も 1 で終わる。持ち主のプロセスがないロックは外して進む。`/pr` が成功したら、`active-plan.json` と `cycle-count.json` と一緒に消す
- **D6: event の phase は `verify` と `test` のまま 2 件書く。** 過去の推移とつながり、`phase` の一覧も変わらない。`source` は `pipeline`(スクリプトが書いた、の意味)にする。`docs/insights/README.md` は今 `pipeline` を「退役した書き手だけが使う」と定義しているので、S3 で書き換える
- **D7: 報告書は `docs/reports/checks-<日付>-<slug>.md` の 1 つにする。** コミット、2 つの検査の終了コードと時間と log のパス、走らせた範囲、判定を書く。検査の出力は写さない(公開のリポジトリに手元のパスや秘密情報を載せないため)。同じ日に打ち直せば上書きし、前の結果は git の履歴に残る
- **D8: 端末への出力を短くする。** 検査の全部の出力は log に送り、端末には進み具合と判定を、落ちたときは log の末尾 60 行を出す。エージェントが読む量を減らすため
- **D9: self-review は受け入れ条件を表に 1 件ずつ書く。** 行の形は `| AC1 | met | <根拠> |` とし、根拠の欄にはファイルと行、テスト名、log のどれかを書く。`after-pr`(FORK 3)では、何で確かめるかを書く。番号は計画の `## Acceptance criteria` の並び順。報告書の先頭には、見たコミット(`- Reviewed commit:`)と計画の digest(`- Plan digest:`、`scripts/plan-visual.sh digest` の値)を書く
- **D10: `--pr-gate` は self-review の報告書も読む。** 次のどれかに当たれば 1 で終わる。CRITICAL の指摘がある。`met` でも `after-pr` でもない条件がある。条件の番号が、計画の件数に対して AC1 から欠けも重複もなくそろっていない。`- Plan digest:` が今の計画の digest と違う。`- Reviewed commit:` のあとに、記録でも文書(`docs/` と `*.md`)でもないファイルが変わった。digest はチェックの印と Progress checklist を含まないので、進み具合を書いても変わらない
- **D11: 種類は表の `Area` の列を `Kind` に改めて書く。** 列は増やさない。event では任意の欄 `finding_kinds`(`{"error-handling": 2}` の形)に入れ、`schema` は 1 のままにする。種類を付けるのは self-review と cross-review の指摘
- **D12: 種類の語は、推奨の一覧から選び、合うものがなければ足してよい。** 一覧は `docs/insights/README.md` に置き、スクリプトは語の形(小文字とハイフン、40 字まで)だけを検査する。一覧にない語を断ると、プロジェクトに固有の誤りを表せない。同じ誤りに違う語が付くおそれは、スキルに「先に一覧から選ぶ」と書いて減らす。あとから一覧だけに絞っても、古い event は読める

### 計画助言の所見と扱い

相手は codex(gpt-6-astra)。所見は 3 件で、すべて反映した。

| 所見 | 反映 |
| --- | --- |
| HIGH: 件数だけの照合では、条件を重複させたり差し替えたりした報告書が通る | D9、D10。計画の digest と、条件の番号の一致を見る |
| HIGH: 検査が並行して走ると、失敗した結果を成功した結果が上書きできる | D5。worktree ごとのロック。同時に 1 つしか走らないので、実行 ID は付けない |
| MEDIUM: 中身が同じでも、基準のブランチが変われば走らせる範囲が変わる | D4。範囲の判定の出力を控えて比べる |

### 規則で守るもの(スクリプトでは止められない)

このリポジトリのスキルと規則は `.md` なので、レビューのあとにスキルの本文を直しても、`--pr-gate` は `/sync-docs` の直しと見分けられない。`--pr-gate` は変わった文書の一覧を出し、`/pr` のスキルに「`/sync-docs` が変えたもの以外があれば、最初からやり直す」と書く。検査の結果については、FORK 2 の a なら `.md` の直しも必ず古くなる。

## Acceptance criteria

- [ ] 1つのコマンドで静的検査とテストが走り、報告書とinsight eventが残る
- [ ] 静的検査かテストが落ちたら、コマンドが0以外で終わり、PRの作成に進まない
- [ ] コードを直したあとは、スクリプトからやり直す。古い結果のままPRに進めない
- [ ] verifierとtesterのエージェント定義が、Claude Code側とCodex側、ルートと `templates/base/` のすべてから消えている
- [ ] `/self-review` が、計画の受け入れ条件を1件ずつ、根拠を付けて確かめる。満たしていない条件が残っていれば、PRの作成に進まない
- [ ] `/sync-docs` が、変更で古くなった文書を探して直す
- [ ] insight eventに指摘の種類が残り、`ralph insights` で種類ごとの件数を読める。種類のない古いeventも読める
- [ ] `/verify` と `/test` を直接呼んだときの動きが決まっている。スキルを残して中身をスクリプトの実行にするか、消すかは計画で決める
- [ ] 順番を書いた文書とテストが、新しい順番にそろっている
- [ ] 既存のプロジェクトで `ralph upgrade` を実行したときの変化が、PRのリリースノートの項目に書いてある

## Implementation outline

`<sync>` は `./scripts/check-sync.sh && ./scripts/check-skill-sync.sh` を指す。スキルを変えるスライスは `.claude/skills/` と `templates/base/.claude/skills/` を直し、`scripts/sync-skills.sh` で `.agents` 側を作る。TASK に写すときは `<sync>` を展開する。

0. **S0 この機械で落ちる 3 本のテストを直す**: 人の決定。main のチェックアウトの `.harness/state/gate-baseline/known-tests-fix.patch` の中身を確かめて当て、`test:` の独立したコミットにする。`test-secret-scan.sh` は、偽の token をコミットする場面だけを、git の設定を切り離したあとへ移す。前の場面は利用者の設定で走らせる意図があるので動かさない。`test-detect-changed-languages.sh` と `test-xreview-helpers.sh` は、代わりの `rm` に `/usr/bin:/bin` の `rm` を使う。確かめるスクリプトは変えない — verify: `shellcheck tests/test-secret-scan.sh tests/test-detect-changed-languages.sh tests/test-xreview-helpers.sh && ./tests/test-secret-scan.sh && ./tests/test-detect-changed-languages.sh && ./tests/test-xreview-helpers.sh`
1. **S1 検査を走らせて結果を残す**: `scripts/run-checks.sh`(引数なしと `--status`、ロック)と `templates/base/` の写し、`tests/test-run-checks.sh`。`check-sync.sh` の除外に `docs/reports/checks-` を、`check-template.sh` と `embed_test.go` の必須の一覧に `run-checks.sh` を足す(AC1、AC2、AC3)— verify: `shellcheck scripts/run-checks.sh tests/test-run-checks.sh && ./tests/test-run-checks.sh && ./tests/test-check-template.sh && ./scripts/check-sync.sh && test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestReportNames'`
2. **S2 PR に進めるかの判定**: `run-checks.sh` の `--pr-gate`(AC2、AC3、AC5)— verify: `shellcheck scripts/run-checks.sh tests/test-run-checks.sh && ./tests/test-run-checks.sh && ./scripts/check-sync.sh`
3. **S3 指摘の種類**: `insights-append.sh` の `--kind <種類>=<件数>`、Go の `finding_kinds` の読み取りと集計、`ralph insights` の表と `--json`、`docs/insights/README.md`(AC7)— verify: `shellcheck scripts/insights-append.sh tests/test-insights-append.sh && ./tests/test-insights-append.sh && ./scripts/check-sync.sh && test -z "$(gofmt -l internal/insights internal/cli)" && go vet ./internal/insights/ ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/insights/ ./internal/cli/`
4. **S4 self-review**: スキルと雛形、`reviewer` の定義(opus)、`docs/reports/templates/review-report.md`、`model-routing.md` の表、`test-self-review-scope.sh`、`test-agent-models.sh`。雛形の表を `--pr-gate` が読めることを `test-run-checks.sh` で確かめる(AC5、AC7)— verify: `./tests/test-self-review-scope.sh && ./tests/test-agent-models.sh && ./tests/test-run-checks.sh && ./tests/test-skill-insight-cycle.sh && <sync>`
5. **S5 sync-docs**: 変わった動き・コマンド・パス・名前で文書を探す手順、報告書、`doc-maintainer` の定義、`tests/test-sync-docs-scope.sh`(AC6)— verify: `./tests/test-sync-docs-scope.sh && ./tests/test-skill-insight-cycle.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'SyncDocs'`
6. **S6 verifier と tester の削除、薄い `/verify` と `/test`**: エージェント 8 ファイル、スキルの `template.md` 8 ファイル、`docs/reports/templates/` の `verify-report.md` と `test-report.md` を消す。`subagent-policy.md`、`model-routing.md`、`test-agent-phase-boundaries.sh`(消えたことと、薄いスキルの中身を確かめるものに書き換え)、`test-agent-models.sh`、`test-skill-insight-cycle.sh`、`embed_test.go`、`cli_test.go`(AC4、AC8)— verify: `./tests/test-agent-phase-boundaries.sh && ./tests/test-agent-models.sh && ./tests/test-skill-insight-cycle.sh && <sync> && test -z "$(gofmt -l internal/scaffold internal/cli internal/config)" && go vet ./internal/scaffold/ ./internal/cli/ ./internal/config/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ ./internal/cli/ ./internal/config/`
7. **S7 新しい順番(規則とスキル)**: `post-implementation-pipeline.md`、`implement`(手順 12 と 13、Completion gate)、`cross-review`(読む報告書、`Kind` の列、やり直しの起点)、`pr`(Pre-checks は `--pr-gate`、本文の雛形、状態ファイルの片付け)、計画の雛形のコメントと Progress checklist、`cross-review-triage-report.md`、`test-slice-verification.sh`。`post-implementation-pipeline.md` の並びを読む `check-pipeline-sync.sh` の正規表現も同じスライスで新しい順番に替え、`tests/test-check-pipeline-sync.sh` を足す。分けると、間のコミットで静的検査が落ちる(AC2、AC3、AC5、AC9)— verify: `shellcheck scripts/check-pipeline-sync.sh tests/test-check-pipeline-sync.sh && ./tests/test-check-pipeline-sync.sh && ./scripts/check-pipeline-sync.sh && ./tests/test-slice-verification.sh && ./tests/test-skill-insight-cycle.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/config/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestPlanDigest|TestOrgSkill|TestRenderRolePrompt'`
8. **S8 新しい順番(文書)**: `README.md`、`AGENTS.md`、`AGENTS.core.md`、`ralph-workflow.md`、`git-commit-strategy.md`、`repo-map.md`、`docs/quality/`、Codex の文書、`docs/reports/README.md`、`audit-harness`、`post_tool_failure_feedback.sh`。`check-pipeline-sync.sh` に、参照する各ファイルが `run-checks` を挙げていることと、古い順番(`self-review → verify → test`)が残っていないことの検査を足す(AC9)— verify: `shellcheck scripts/check-pipeline-sync.sh tests/test-check-pipeline-sync.sh && ./tests/test-check-pipeline-sync.sh && ./scripts/check-pipeline-sync.sh && ./tests/test-slice-verification.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestReportNames|TestOrgSkill'`
9. **S9 通しの確かめ**: 一時リポジトリで通しに動かし、結果を `docs/evidence/scripted-checks-live-2026-12-31.md` に書く。中身は Test plan の「通し」(AC1〜AC3、AC7、AC10)— verify: `test -s docs/evidence/scripted-checks-live-2026-12-31.md && ./scripts/check-sync.sh`

S7 は S1、S2、S4〜S6 のあとに行う。S8 は S7 のあとに行う。途中で止まっても、S6 までは古い順番の規則とスキルが残る。S6 だけを入れて S7 を入れない状態は、消えたエージェントを古い手順が呼ぶので、S6〜S8 は同じ PR に入れる。

## Verify plan

- Static analysis checks: reviewer の座席が `./scripts/run-static-verify.sh` を走らせる
- Spec compliance criteria to confirm:

| 条件 | 確かめ方 |
| --- | --- |
| AC1 | 一時リポジトリで `run-checks.sh` を 1 回打ち、報告書 1 つと event 2 行ができる |
| AC2 | 静的検査だけ、テストだけ、両方を落とした 3 通りと、検証対象がないときで、終了コードが 0 以外、`--pr-gate` は 1 |
| AC3 | 通ったあとにコードを 1 行変えると `--status` と `--pr-gate` が 1。HEAD が同じでも、基準のブランチを変えて範囲が変わると 1。検査が走っているあいだも 1。報告書だけのコミットでは 0 のまま |
| AC4 | `git ls-files \| grep -E 'agents/(verifier\|tester)\.'` が何も出さない |
| AC5 | `not met` の行、行の不足、件数の合う重複(AC1 が 2 つで AC2 がない)、件数を保った計画の条件の差し替え、CRITICAL の指摘のそれぞれで `--pr-gate` が 1。`after-pr` の行は一覧に出る |
| AC6 | スキルの手順の文を `test-sync-docs-scope.sh` が固定し、`verify` から移した確認が残っている |
| AC7 | 種類のある event とない event を混ぜたディレクトリで、`ralph insights` と `--json` が件数を出す |
| AC8 | `test-agent-phase-boundaries.sh` が、薄いスキルの中身と、報告書を書かないことを固定する |
| AC9 | `check-pipeline-sync.sh` が通り、古い順番を 1 行戻すと落ちる |
| AC10 | v9.1.0 の下流を作って `ralph upgrade` を打ち、消えたファイル、残ったファイル、Advisories をリリースノートの項目と突き合わせる |

- Documentation drift to check: `git grep` で `verifier`、`tester`、`/verify`、`/test` を引き、残ったものが過去の記録か薄いスキルの説明であることを確かめる
- Evidence to capture: gate の log、`docs/evidence/scripted-checks-live-2026-12-31.md`

## Test plan

- Unit tests: `tests/test-run-checks.sh` は一時リポジトリに `run-static-verify.sh` と `run-test.sh` の代わりを置いて走らせる。このリポジトリの検査は呼ばない。Go は `internal/insights` と `internal/cli`
- Integration tests: 通し(S9)。開発版の `ralph init` で作った一時リポジトリで、成功、失敗、コードの直し、文書の直しを順に試す。PATH の `ralph` が v9.1.0 なら、それで作った下流に開発版の `ralph upgrade` を打つ
- Regression tests: `run-verify.sh` を使う既存のテスト、`internal/org` の gate と役割の雛形のテスト。フルの test は reviewer の gate で 1 回走らせる。S0 のあとは 3 本のテストも通るはずで、落ちたら原因を調べる
- Edge cases: コミットしていない変更、未追跡のファイル、空白や日本語を含むパス、検査の途中の中断、検査の同時の起動、持ち主のいないロック、検査が作業ツリーを変えたとき、検査のコミットが消えたとき、コードを記録のパスへ移したとき、計画がない・2 つあるとき、同じ slug の self-review の報告書が 2 つあるとき(ファイル名の日付が新しいほうを読む)、`jq` がないとき、検証対象がなく終了コード 2 のとき、`--kind` の形の誤りと重複、`finding_kinds` が空の event
- Evidence to capture: 各スライスの検証コマンドの結果、S9 の記録

## Risks and mitigations

| リスク | 対応 |
| --- | --- |
| 検査に時間がかかり、Bash ツールの上限(10 分)で切れる | `/implement` に、Claude Code では `run_in_background` で走らせると書く。中断した検査は結果を残さない(D5) |
| 下流で手を入れた verifier・tester の定義は `ralph upgrade` で消えず、差分として報告される | リリースノートの項目に、消し方を書く |
| `docs/` と `.codex/AGENTS.override.md` は seed なので、下流の古い順番の文が残る。Codex では、消えたエージェントを呼ぶ指示が残る | リリースノートの項目に、手で直すファイルと行を書く。Advisories に差分が出ることを S9 で確かめる |
| コードはあるのに検証対象がない下流では、`run-verify.sh` が 2 で終わり、PR に進めなくなる | FORK 4 の a の結果として受け入れる。端末と報告書に検証の足し方を出し、リリースノートの項目に書く |
| 報告書の表の書き方がずれて `--pr-gate` が読めない | 読めない行は落とす側に扱い、どの行かを出す。雛形をテストで読ませる(S4) |
| この worktree のスキルと定義が、作業中の座席に読み込まれる | 座席は役割の指示と TASK に従う。leader の sync-docs は、指示を呼び出しの文に書いて渡す |
| 共有のパスで、並行する機能の org と衝突する | 必要な行だけを変える。rebase のあと、`check-pipeline-sync.sh` と `<sync>` を打ち直す |
| `outer-loop`、`runtime-check`、`trunk-delivery` がこの形に頼る | `finding_kinds`、`checks-result`、終了コードの意味を `docs/insights/README.md` とスクリプトの冒頭に書く |

## Rollout or rollback notes

- 1 つの PR で入れる。戻すときは PR を revert する。event の `finding_kinds` は任意の欄なので、残っても古い ralph は無視する
- 作業中の標準フローのタスクは、次の `/pr` で検査の結果を求められる。`run-checks.sh` を 1 回打ち、`/self-review` をやり直せば進める
- リリースノートの項目(PR の本文に書く。S9 の結果で確かめてから確定する):
  - 実装のあとの順番が `run-checks.sh → /self-review → /sync-docs → /cross-review → /pr` に変わる
  - `/verify` と `/test` は、スクリプトを 1 回走らせるだけになる
  - エージェント verifier と tester が消える。手を入れた写しは残る
  - `/self-review` が受け入れ条件も確かめ、reviewer が opus で動く。利用枠の減り方が変わる
  - 検査の結果が古いか落ちていると `/pr` が止まる。検証対象のないプロジェクトも、検証を足すまで止まる
  - `docs/quality/`、`docs/recipes/codex-setup.md`、`.codex/AGENTS.override.md`、`docs/plans/templates/feature-plan.md` は自動では直らない
  - `ralph insights` に指摘の種類の表が増える

## Open questions

- なし。分かれ目は Design decisions の FORK 1〜4

## Progress checklist

- [ ] Plan reviewed
- [ ] Plan approved
- [x] Branch created
- [ ] Implementation started
- [ ] Review artifact created
- [ ] Verification artifact created
- [ ] Test artifact created
- [ ] PR created
