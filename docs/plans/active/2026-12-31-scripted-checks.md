# 静的検査とテストをスクリプトで走らせ、モデルの確認を2つのレビューに絞る

- Status: Approved
- Approved: 2027-01-01 sha256:2fbb74f22672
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
- スキル `/verify` と `/test` の削除。片方だけ走らせたい人には、`run-static-verify.sh` と `run-test.sh` を案内する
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
- 文書を調べる今のテストの削除。全部残す(人の決定)。消えるスキルと定義の文を読む確認だけは、消えたことの確認か、移した先の確認に替える
- `docs/specs/` と `docs/roadmap/harness-maturity-model.md` の変更。前者は過去の記録。後者には消えるスキルの名前が 1 行残るが、予約の外なので Follow-ups に書く

## Assumptions

- 検査の結果を手で書き換える人やエージェントは想定しない。`run-checks.sh` が防ぐのは取り違えと打ち忘れで、改ざんではない
- `run-static-verify.sh` と `run-test.sh` は、落ちたら 0 以外で終わり、log のパスを `Evidence saved to: <パス>` の行で出す(`scripts/run-verify.sh:304`)
- `jq` は insight event の追記にすでに要る。`run-checks.sh` は、検査を走らせることと結果を残すことには `jq` を要らないようにする

## Affected areas

| 領域 | ファイル |
| --- | --- |
| スクリプト | `scripts/run-checks.sh`(新規)、`insights-append.sh`、`check-pipeline-sync.sh`、`check-template.sh`、`check-sync.sh` |
| スキル(4 面) | `self-review`、`sync-docs`、`implement`、`cross-review`、`pr`、`plan`(雛形)、`audit-harness` の変更、`verify`、`test` の削除 |
| エージェント(4 面) | `reviewer`、`doc-maintainer` の変更、`verifier`、`tester` の削除 |
| 規則 | `post-implementation-pipeline.md`、`subagent-policy.md`、`model-routing.md`、`git-commit-strategy.md`、`ralph-workflow.md` |
| Go | `internal/insights/`、`internal/cli/insights.go`、`internal/cli/cli_test.go`、`internal/scaffold/embed_test.go` |
| 文書 | `README.md`、`AGENTS.md`、`.ralph/core/AGENTS.core.md`、`docs/quality/`、`docs/insights/README.md`、`docs/reports/`(README と templates)、`docs/recipes/codex-setup.md`、`docs/architecture/repo-map.md`、`.codex/` の 2 つの文書、`docs/plans/templates/feature-plan.md` |

4 面は `.claude`、`.agents`(エージェントでは `.codex`)と、それぞれの `templates/base/` 側を指す。

## Visual review

図解ページは `.harness/state/plan-visual/scripted-checks.html`(git には入れない)。図は draw.io で 6 枚描いた。やさしい図が 3 枚、詳しい図が 3 枚。`plan-visual.sh lint` は 0 で終わり、全部の図を撮影して読んだ。

## Design decisions

### 分かれ目(人が決めた)

2027-01-01 の DECISION で、4 つとも決まった。

**FORK 1: `/verify` と `/test` を直接呼んだときの動き → 両方のスキルを消す**

- 4 面とも消す。`ralph upgrade` で下流からも消える
- 片方だけ走らせたい人には、`./scripts/run-static-verify.sh` と `./scripts/run-test.sh` を案内する。案内は `post-implementation-pipeline.md` と `README.md` に書く
- 選ばなかった案: スクリプトを 1 回打つだけのスキルとして残す

**FORK 2: 検査のあとに変わっても、結果を今のものとみなすファイル → 記録と文書**

- 文書の範囲は D13 で決める。`/sync-docs` が文書を直しても、検査は 1 回で済む
- このリポジトリのテストは規則、スキル、README の文も読むので、文書の直しで落ちることがある。それは PR の CI(全範囲で走る)が見つける。人はそれを承知で選んだ
- 選ばなかった案: 記録だけを許し、文書を直したら検査をもう 1 回打つ(このリポジトリでは 20〜30 分)

**FORK 3: PR を作るまで確かめられない受け入れ条件の扱い → 判定は `met` と `not met` の 2 つ**

- 受け入れ条件には、PR の前に確かめられるものだけを書く。PR の本文や CI の結果に関することは、計画の Rollout に書く。この決まりを計画の雛形と `/self-review` に書く
- PR がないと確かめられない条件が計画に残っていれば、`not met` になって止まる。その条件を Rollout に移し、計画の承認を取り直して進む
- 選ばなかった案: 3 つ目の判定 `after-pr` を設け、PR を作った直後に確かめる

**FORK 4: 検査が落ちたまま PR に進める例外 → 作らない**

- 検査が通るまで `/pr` は進まない。コードを変えたのに走る検査がないとき(終了コード 2)も止まり、端末と報告書に検証の足し方(`.ralph/local/verify.d/` と `test.d/`)を出す
- 文書だけの変更で検査が 1 つも走らないときは、今の `run-verify.sh` と同じく通す(終了コード 0)。報告書には、走った検査がないと書く
- 影響: 検証対象がない下流のプロジェクトは、今は `/verify` の partial の判定で通ることがあるが、検証を足すまで進めなくなる
- 選ばなかった案: 人が決めたときだけ `--accept '<理由>'` で進める

### 決めたこと(分かれ目ではないもの)

- **D1: 1 つのスクリプトに 3 つの使い方を持たせる。** 引数なしで検査、`--status` で結果が今のものか、`--pr-gate` で PR に進めるか。記録と文書のパスの一覧を 1 か所に置くため、分けない
- **D2: 静的検査が落ちてもテストを走らせる。** 直す前に落ちたものが全部見えるほうが、打ち直しの回数が減る
- **D3: コミットしていない変更があれば走らせない。** 記録以外の変更か未追跡のファイルがあれば、一覧を出して終了コード 2 で止まる。結果をコミットに結び付けられないため。記録は、`docs/reports/` の直下の報告書(README を除く)、`docs/evidence/`、`docs/insights/events/`、`docs/plans/active/` と `archive/` の計画を指す。検査の途中で HEAD か記録以外のファイルが変わったら、結果を fail にする
- **D4: 結果は内容で比べる。** `git diff --name-only <検査のコミット> HEAD` と作業ツリーの変更に、記録でも文書でもないパスが 1 つもなければ今の結果とみなす。名前の変更は移動元も見る(`--no-renames`)。付けないと、コードを `docs/` へ移した変更が文書だけに見える。記録や文書のコミットと、内容の変わらない rebase では古くならない。検査のコミットが見つからなければ古いとみなす。中身が同じでも、比べる基準のブランチが変わると走らせる範囲が変わる。そこで `scripts/detect-changed-languages.sh` の出力のうち `scope`、`languages`、`<言語>_roots` を控え、`--status` で同じスクリプトを打って、違えば古いとみなす。`reason` は文書を足すだけで変わりうるので比べない。全範囲(`RALPH_VERIFY_SCOPE=full`)で走らせた結果には、この比較は要らない。`packs/languages/` の README のように、直すと範囲の判定が全体に切り替わる文書では、打ち直しになる
- **D5: 結果の置き場所は `.harness/state/standard-pipeline/checks-result`。** `key=value` の行で持ち、走り始めに消し、終わりに一時ファイルから置き換える。途中で止まった検査の結果は残らない。worktree ごとにロック(ディレクトリと pid)を取り、検査が走っているあいだは、2 つ目の検査を終了コード 2 で断り、`--status` と `--pr-gate` も 1 で終わる。持ち主のプロセスがないロックは外して進む。`/pr` が成功したら、`active-plan.json` と `cycle-count.json` と一緒に消す
- **D6: event の phase は `verify` と `test` のまま 2 件書く。** 過去の推移とつながり、`phase` の一覧も変わらない。`source` は `pipeline`(スクリプトが書いた、の意味)にする。`docs/insights/README.md` は今 `pipeline` を「退役した書き手だけが使う」と定義しているので、S3 で書き換える
- **D7: 報告書は `docs/reports/checks-<日付>-<slug>.md` の 1 つにする。** コミット、2 つの検査の終了コードと時間と log のパス、走らせた範囲、判定を書く。検査の出力は写さない(公開のリポジトリに手元のパスや秘密情報を載せないため)。同じ日に打ち直せば上書きし、前の結果は git の履歴に残る
- **D8: 端末への出力を短くする。** 検査の全部の出力は log に送り、端末には進み具合と判定を、落ちたときは log の末尾 60 行を出す。エージェントが読む量を減らすため
- **D9: self-review は受け入れ条件を表に 1 件ずつ書く。** 行の形は `| AC1 | met | <根拠> |` とし、根拠の欄にはファイルと行、テスト名、log のどれかを書く。判定は `met` と `not met` の 2 つ(FORK 3)。番号は計画の `## Acceptance criteria` の並び順。報告書の先頭には、見たコミット(`- Reviewed commit:`)と計画の digest(`- Plan digest:`、`scripts/plan-visual.sh digest` の値)を書く
- **D10: `--pr-gate` は self-review の報告書も読む。** 次のどれかに当たれば 1 で終わる。CRITICAL の指摘がある。`met` でない条件がある。条件の番号が、計画の件数に対して AC1 から欠けも重複もなくそろっていない。`- Plan digest:` が今の計画の digest と違う。`- Reviewed commit:` のあとに、記録でも文書(D13)でもないファイルが変わった。digest はチェックの印と Progress checklist を含まないので、進み具合を書いても変わらない
- **D11: 種類は表の `Area` の列を `Kind` に改めて書く。** 列は増やさない。event では任意の欄 `finding_kinds`(`{"error-handling": 2}` の形)に入れ、`schema` は 1 のままにする。種類を付けるのは self-review と cross-review の指摘
- **D12: 種類の語は、推奨の一覧から選び、合うものがなければ足してよい。** 一覧は `docs/insights/README.md` に置き、スクリプトは語の形(小文字とハイフン、40 字まで)だけを検査する。一覧にない語を断ると、プロジェクトに固有の誤りを表せない。同じ誤りに違う語が付くおそれは、スキルに「先に一覧から選ぶ」と書いて減らす。あとから一覧だけに絞っても、古い event は読める
- **D13: プログラムに埋め込まれる `.md` は、文書に数えない。** `internal/org/prompts/` のような `.md` は、変えるとプログラムの動きが変わるので、コードと同じに扱う。配るスクリプトは、どの `.md` が埋め込まれるかを言語ごとに調べられない。そこで置き場所で決め、次のものだけを文書とみなす
  - リポジトリの直下の `docs/` の全部と、下の階層にある `docs/` の `*.md`
  - リポジトリの直下の `*.md` と、どの階層でも `README.md`、`AGENTS.md`、`CLAUDE.md`
  - どの階層でも `.claude/`、`.agents/`、`.codex/`、`.ralph/`、`.github/` の下の `*.md`

  ほかの場所の `*.md` は、埋め込まれていなくてもコードと同じに扱う。その誤りで増えるのは検査の打ち直し 1 回で、見逃しは増えない。`/sync-docs` が直す規則、スキル、README と、それらの `templates/base/` の写しは文書に入る。`detect-changed-languages.sh` の表(`*.md` を全部文書に数える)は、`run-verify.sh` の動きを変えないために直さない。そのため、埋め込みの `.md` だけを変えたブランチでは、今と同じく、手元の検査では Go のテストが走らず、CI が全範囲で走らせる

### 計画助言の所見と扱い

相手は codex(gpt-6-astra)。所見は 3 件で、すべて反映した。

| 所見 | 反映 |
| --- | --- |
| HIGH: 件数だけの照合では、条件を重複させたり差し替えたりした報告書が通る | D9、D10。計画の digest と、条件の番号の一致を見る |
| HIGH: 検査が並行して走ると、失敗した結果を成功した結果が上書きできる | D5。worktree ごとのロック。同時に 1 つしか走らないので、実行 ID は付けない |
| MEDIUM: 中身が同じでも、基準のブランチが変われば走らせる範囲が変わる | D4。範囲の判定の出力を控えて比べる |

### 規則で守るもの(スクリプトでは止められない)

このリポジトリのスキルと規則は `.md` なので、レビューのあとにスキルの本文を直しても、`--pr-gate` は `/sync-docs` の直しと見分けられない。`--pr-gate` は変わった文書の一覧を出し、`/pr` のスキルに「`/sync-docs` が変えたもの以外があれば、最初からやり直す」と書く。例外は `docs/tech-debt/` で、行の追加だけなら通す。`/self-review` と `/implement` が、先送りする問題をレビューのあとに書き足すため。検査の結果も同じで、文書の直しでは古くならない(FORK 2)。cross-review の指摘でスキルや規則を直したときに最初からやり直す決まりは、今のまま残す。

## Acceptance criteria

- [x] 1つのコマンドで静的検査とテストが走り、報告書とinsight eventが残る
- [x] 静的検査かテストが落ちたら、コマンドが0以外で終わり、PRの作成に進まない
- [x] コードを直したあとは、スクリプトからやり直す。古い結果のままPRに進めない
- [x] verifierとtesterのエージェント定義が、Claude Code側とCodex側、ルートと `templates/base/` のすべてから消えている
- [x] `/self-review` が、計画の受け入れ条件を1件ずつ、根拠を付けて確かめる。満たしていない条件が残っていれば、PRの作成に進まない
- [x] `/sync-docs` が、変更で古くなった文書を探して直す
- [x] insight eventに指摘の種類が残り、`ralph insights` で種類ごとの件数を読める。種類のない古いeventも読める
- [x] `/verify` と `/test` を直接呼んだときの動きが決まっている。スキルを残して中身をスクリプトの実行にするか、消すかは計画で決める
- [x] 順番を書いた文書とテストが、新しい順番にそろっている
- [x] リリースノートの項目が、既存のプロジェクトで実際に `ralph upgrade` を打った結果と合う形で、この計画の Rollout に書いてある(人の決定で、PR の前に確かめられる形に直した。分割計画の文は「変化が、PRのリリースノートの項目に書いてある」)

## Implementation outline

`<sync>` は `./scripts/check-sync.sh && ./scripts/check-skill-sync.sh` を指す。スキルを変えるスライスは `.claude/skills/` と `templates/base/.claude/skills/` を直し、`scripts/sync-skills.sh` で `.agents` 側を作る。TASK に写すときは `<sync>` を展開する。

0. **S0 この機械で落ちる 3 本のテストを直す**: 人の決定。main のチェックアウトの `.harness/state/gate-baseline/known-tests-fix.patch` の中身を確かめて当て、`test:` の独立したコミットにする。`test-secret-scan.sh` は、偽の token をコミットする場面だけを、git の設定を切り離したあとへ移す。前の場面は利用者の設定で走らせる意図があるので動かさない。`test-detect-changed-languages.sh` と `test-xreview-helpers.sh` は、代わりの `rm` に `/usr/bin:/bin` の `rm` を使う。確かめるスクリプトは変えない — verify: `shellcheck tests/test-secret-scan.sh tests/test-detect-changed-languages.sh tests/test-xreview-helpers.sh && ./tests/test-secret-scan.sh && ./tests/test-detect-changed-languages.sh && ./tests/test-xreview-helpers.sh`
1. **S1 検査を走らせて結果を残す**: `scripts/run-checks.sh`(引数なしと `--status`、ロック)と `templates/base/` の写し、`tests/test-run-checks.sh`。`check-sync.sh` の除外に `docs/reports/checks-` を、`check-template.sh` と `embed_test.go` の必須の一覧に `run-checks.sh` を足す(AC1、AC2、AC3)— verify: `shellcheck scripts/run-checks.sh tests/test-run-checks.sh && ./tests/test-run-checks.sh && ./tests/test-check-template.sh && ./scripts/check-sync.sh && test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestReportNames'`
2. **S2 PR に進めるかの判定**: `run-checks.sh` の `--pr-gate`(AC2、AC3、AC5)— verify: `shellcheck scripts/run-checks.sh tests/test-run-checks.sh && ./tests/test-run-checks.sh && ./scripts/check-sync.sh`
3. **S3 指摘の種類**: `insights-append.sh` の `--kind <種類>=<件数>`、Go の `finding_kinds` の読み取りと集計、`ralph insights` の表と `--json`、`docs/insights/README.md`(AC7)— verify: `shellcheck scripts/insights-append.sh tests/test-insights-append.sh && ./tests/test-insights-append.sh && ./scripts/check-sync.sh && test -z "$(gofmt -l internal/insights internal/cli)" && go vet ./internal/insights/ ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/insights/ ./internal/cli/`
4. **S4 self-review**: スキルと雛形、`reviewer` の定義(opus)、`docs/reports/templates/review-report.md`、`model-routing.md` の表、`test-self-review-scope.sh`、`test-agent-models.sh`。雛形の表を `--pr-gate` が読めることを `test-run-checks.sh` で確かめる(AC5、AC7)— verify: `./tests/test-self-review-scope.sh && ./tests/test-agent-models.sh && ./tests/test-run-checks.sh && ./tests/test-skill-insight-cycle.sh && <sync>`
5. **S5 sync-docs**: 変わった動き・コマンド・パス・名前で文書を探す手順、報告書、`doc-maintainer` の定義、`tests/test-sync-docs-scope.sh`(AC6)— verify: `./tests/test-sync-docs-scope.sh && ./tests/test-skill-insight-cycle.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'SyncDocs'`
6. **S6 verifier と tester、`/verify` と `/test` の削除**: エージェント 8 ファイル、スキル 16 ファイル(2 つのスキルの `SKILL.md` と `template.md` を 4 面)、`docs/reports/templates/` の `verify-report.md` と `test-report.md` を消す。`subagent-policy.md`、`model-routing.md`、`test-agent-phase-boundaries.sh`(消えた定義とスキルが 4 面のどこにもないことの確認に替え、残る役割の確認は残す)、`test-agent-models.sh`、`test-skill-insight-cycle.sh`(`verify` と `test` の確認を、`run-checks.sh` が同じ番号の付け方を使うことの確認に替える)、`embed_test.go`、`cli_test.go`。`ralph upgrade` のあとに空のディレクトリ `.claude/skills/verify` と `test` が残るので、`check-template.sh` が中身のないスキルのディレクトリを飛ばすようにし、`test-check-template.sh` に場面を足す(AC4、AC8、AC10)— verify: `shellcheck scripts/check-template.sh tests/test-check-template.sh tests/test-agent-phase-boundaries.sh tests/test-skill-insight-cycle.sh && ./tests/test-check-template.sh && ./tests/test-agent-phase-boundaries.sh && ./tests/test-agent-models.sh && ./tests/test-skill-insight-cycle.sh && <sync> && test -z "$(gofmt -l internal/scaffold internal/cli internal/config)" && go vet ./internal/scaffold/ ./internal/cli/ ./internal/config/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ ./internal/cli/ ./internal/config/`
7. **S7 新しい順番(規則とスキル)**: `post-implementation-pipeline.md`、`implement`(手順 12 と 13、Completion gate)、`cross-review`(読む報告書、`Kind` の列、やり直しの起点)、`pr`(Pre-checks は `--pr-gate`、本文の雛形、状態ファイルの片付け)、計画の雛形(受け入れ条件には PR の前に確かめられるものだけを書き、PR の本文に関することは Rollout に書く決まり、コメント、Progress checklist)、片方だけ走らせたいときの案内、`cross-review-triage-report.md`、`test-slice-verification.sh`。`post-implementation-pipeline.md` の並びを読む `check-pipeline-sync.sh` の正規表現も同じスライスで新しい順番に替え、`tests/test-check-pipeline-sync.sh` を足す。分けると、間のコミットで静的検査が落ちる(AC2、AC3、AC5、AC9)— verify: `shellcheck scripts/check-pipeline-sync.sh tests/test-check-pipeline-sync.sh && ./tests/test-check-pipeline-sync.sh && ./scripts/check-pipeline-sync.sh && ./tests/test-slice-verification.sh && ./tests/test-skill-insight-cycle.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/config/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestPlanDigest|TestOrgSkill|TestRenderRolePrompt'`
8. **S8 新しい順番(文書)**: `README.md`、`AGENTS.md`、`AGENTS.core.md`、`ralph-workflow.md`、`git-commit-strategy.md`、`repo-map.md`、`docs/quality/`、Codex の文書、`docs/reports/README.md`、`audit-harness`、`post_tool_failure_feedback.sh`。`check-pipeline-sync.sh` に、参照する各ファイルが `run-checks` を挙げていることと、古い順番(`self-review → verify → test`)が残っていないことの検査を足す(AC9)— verify: `shellcheck scripts/check-pipeline-sync.sh tests/test-check-pipeline-sync.sh && ./tests/test-check-pipeline-sync.sh && ./scripts/check-pipeline-sync.sh && ./tests/test-slice-verification.sh && <sync> && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ -run 'TestReportNames|TestOrgSkill'`
9. **S9 通しの確かめ**: 一時リポジトリで通しに動かし、結果を `docs/evidence/scripted-checks-live-2026-12-31.md` に書く。中身は Test plan の「通し」。`ralph upgrade` の結果が Rollout のリリースノートの項目と違っていたら、leader が計画を直し、承認を取り直す(承認のあとに計画を変えると digest が変わるため)(AC1〜AC3、AC7、AC10)— verify: `test -s docs/evidence/scripted-checks-live-2026-12-31.md && ./scripts/check-sync.sh`

S7 は S1、S2、S4〜S6 のあとに行う。S8 は S7 のあとに行う。途中で止まっても、S6 までは古い順番の規則とスキルが残る。S6 だけを入れて S7 を入れない状態は、消えたエージェントとスキルを古い手順が呼ぶので、S6〜S8 は同じ PR に入れる。

## Verify plan

- Static analysis checks: reviewer の座席が `./scripts/run-static-verify.sh` を走らせる
- Spec compliance criteria to confirm:

| 条件 | 確かめ方 |
| --- | --- |
| AC1 | 一時リポジトリで `run-checks.sh` を 1 回打ち、報告書 1 つと event 2 行ができる |
| AC2 | 静的検査だけ、テストだけ、両方を落とした 3 通りと、コードを変えたのに走る検査がないときで、終了コードが 0 以外、`--pr-gate` は 1。文書だけの変更で検査が 1 つも走らないときは 0 |
| AC3 | 通ったあとにコードを 1 行変えると `--status` と `--pr-gate` が 1。`internal/` の下の `.md` を変えたときも 1。HEAD が同じでも、基準のブランチを変えて範囲が変わると 1。検査が走っているあいだも 1。報告書、`docs/`、`README.md`、スキルの本文だけのコミットでは 0 のまま |
| AC4 | `git ls-files \| grep -E 'agents/(verifier\|tester)\.'` が何も出さない |
| AC5 | `not met` の行、行の不足、件数の合う重複(AC1 が 2 つで AC2 がない)、件数を保った計画の条件の差し替え、`met` と `not met` のほかの判定、CRITICAL の指摘のそれぞれで `--pr-gate` が 1 |
| AC6 | スキルの手順の文を `test-sync-docs-scope.sh` が固定し、`verify` から移した確認が残っている |
| AC7 | 種類のある event とない event を混ぜたディレクトリで、`ralph insights` と `--json` が件数を出す |
| AC8 | 決まりは「スキルを消し、2 つのスクリプトを案内する」(FORK 1)。`git ls-files \| grep -E 'skills/(verify\|test)/'` が何も出さず、`post-implementation-pipeline.md` と `README.md` に `run-static-verify.sh` と `run-test.sh` の案内がある。`test-agent-phase-boundaries.sh` が両方を固定する |
| AC9 | `check-pipeline-sync.sh` が通り、古い順番を 1 行戻すと落ちる |
| AC10 | v9.1.0 の下流を作って `ralph upgrade` を打ち、消えたファイル、残ったファイル、Advisories を、Rollout のリリースノートの項目と突き合わせる。手を入れていない下流と、消えるファイルに手を入れた下流の 2 つで行う |

- Documentation drift to check: `git grep` で `verifier`、`tester`、`/verify`、`/test` を引き、残ったものが過去の記録(報告書、仕様、テストのコメント)か、消えたことの説明であることを確かめる
- Evidence to capture: gate の log、`docs/evidence/scripted-checks-live-2026-12-31.md`

## Test plan

- Unit tests: `tests/test-run-checks.sh` は一時リポジトリに `run-static-verify.sh` と `run-test.sh` の代わりを置いて走らせる。このリポジトリの検査は呼ばない。Go は `internal/insights` と `internal/cli`
- Integration tests: 通し(S9)。開発版の `ralph init` で作った一時リポジトリで、成功、失敗、コードの直し、文書の直しを順に試す。PATH の `ralph` が v9.1.0 なら、それで作った下流に開発版の `ralph upgrade` を打つ
- Regression tests: `run-verify.sh` を使う既存のテスト、`internal/org` の gate と役割の雛形のテスト。フルの test は reviewer の gate で 1 回走らせる。S0 のあとは 3 本のテストも通るはずで、落ちたら原因を調べる
- Edge cases: コミットしていない変更、未追跡のファイル、空白や日本語を含むパス、検査の途中の中断、検査の同時の起動、持ち主のいないロック、検査が作業ツリーを変えたとき、検査のコミットが消えたとき、コードを `docs/` へ移したとき、D13 の表の内と外の `.md`、文書の直しで範囲の判定が全体に切り替わるとき、文書だけの変更で検査が 1 つも走らないとき、計画がない・2 つあるとき、同じ slug の self-review の報告書が 2 つあるとき(ファイル名の日付が新しいほうを読む)、`jq` がないとき、検証対象がなく終了コード 2 のとき、`--kind` の形の誤りと重複、`finding_kinds` が空の event
- Evidence to capture: 各スライスの検証コマンドの結果、S9 の記録

## Risks and mitigations

| リスク | 対応 |
| --- | --- |
| 検査に時間がかかり、Bash ツールの上限(10 分)で切れる | `/implement` に、Claude Code では `run_in_background` で走らせると書く。中断した検査は結果を残さない(D5) |
| 検査のあとの文書の直しで、文書を調べるテストが落ちる | PR の CI が全範囲で走って見つける(人が承知で選んだ)。下流に配る `verify.yml` の雛形も全範囲で走る。この雛形を使わない下流では見つからないので、リリースノートの項目に書く |
| 下流で手を入れたスキルと定義は `ralph upgrade` で消えない。`/verify` か `/test` の片方の面だけが残ると、`check-skill-sync.sh` が落ちる | 事前に試して確かめた。`ralph adopt` でも消えず、手で消すと次の `ralph upgrade` が残りなしで終わる。リリースノートの項目に消し方を書く |
| `docs/` と `.codex/AGENTS.override.md` は seed なので、下流の古い順番の文が残る。Codex では、消えたエージェントを呼ぶ指示が残る | リリースノートの項目に、手で直すファイルを書く。Advisories に差分が出ることを S9 で確かめる |
| コードはあるのに検証対象がない下流では、`run-verify.sh` が 2 で終わり、PR に進めなくなる | FORK 4 の決定の結果として受け入れる。端末と報告書に検証の足し方を出し、リリースノートの項目に書く |
| 作業中の計画に、PR がないと確かめられない受け入れ条件が残っている | `not met` で止まる。`/self-review` に、条件を Rollout に移して承認を取り直す手順を書き、リリースノートの項目にも書く |
| 報告書の表の書き方がずれて `--pr-gate` が読めない | 読めない行は落とす側に扱い、どの行かを出す。雛形をテストで読ませる(S4) |
| この worktree のスキルと定義が、作業中の座席に読み込まれる | 座席は役割の指示と TASK に従う。leader の sync-docs は、指示を呼び出しの文に書いて渡す |
| 共有のパスで、並行する機能の org と衝突する | 必要な行だけを変える。rebase のあと、`check-pipeline-sync.sh` と `<sync>` を打ち直す |
| `outer-loop`、`runtime-check`、`trunk-delivery` がこの形に頼る | `finding_kinds`、`checks-result`、終了コードの意味を `docs/insights/README.md` とスクリプトの冒頭に書く |

## Rollout or rollback notes

- 1 つの PR で入れる。戻すときは PR を revert する。event の `finding_kinds` は任意の欄なので、残っても古い ralph は無視する
- 作業中の標準フローのタスクは、次の `/pr` で検査の結果を求められる。`run-checks.sh` を 1 回打ち、`/self-review` をやり直せば進める
- PR の本文に書くこと: 下のリリースノートの項目、3 本のテストの修正(S0)、`Closes #382`、`tests/test-detect-changed-languages.sh` と `tests/test-xreview-helpers.sh` の変更と CI の結果
- リリースノートの項目。`ralph upgrade` に関する行は、2 つのスキルと 2 つのエージェントを消した試しの版を v9.1.0 の下流に当てて確かめた。S9 で、できあがった版を当ててもう一度確かめ、手で直す文書の一覧を結果に合わせた(`docs/evidence/scripted-checks-live-2026-12-31.md` の 3 と 6):
  - 実装のあとの順番が `run-checks.sh → /self-review → /sync-docs → /cross-review → /pr` に変わる
  - スキル `/verify` と `/test` が消える。両方走らせるには `./scripts/run-checks.sh`、片方だけなら `./scripts/run-static-verify.sh` か `./scripts/run-test.sh` を打つ
  - エージェント verifier と tester が消える
  - 消えるファイルに手を入れていた場合、`ralph upgrade` はそのファイルを残し、終了コード 3 で終わる。`ralph adopt` では消えないので、手で消すか、`ralph eject` で自分のものとして残す。`/verify` か `/test` の片方の面だけが残ると `check-skill-sync.sh` が落ちるので、スキルは消す
  - `/self-review` が受け入れ条件も確かめ、reviewer が opus で動く。利用枠の減り方が変わる
  - 計画の受け入れ条件には、PR の前に確かめられるものだけを書く。PR がないと確かめられない条件が残っていると止まるので、Rollout に移して承認を取り直す
  - 検査の結果が古いか落ちていると `/pr` が止まる。コードを変えたのに走る検査がないプロジェクトも、検証を足すまで止まる。文書だけの変更は今までどおり通る
  - 検査のあとに文書だけを直しても、検査は打ち直さない。文書を調べるテストがあるプロジェクトでは、PR の CI で全部の検査を走らせておく
  - 次の文書は自動では直らない。`ralph upgrade` の報告書の Advisories に差分が出るので、手で直す: `.codex/AGENTS.override.md`、`docs/insights/README.md`、`docs/plans/templates/feature-plan.md`、`docs/quality/definition-of-done.md`、`docs/quality/quality-gates.md`、`docs/recipes/codex-setup.md`、`docs/reports/README.md`、`docs/reports/templates/cross-review-triage-report.md`、`docs/reports/templates/review-report.md`。差分が出るのは 1 回目の報告書だけなので、終了コード 3 のあとに打ち直したときは、1 回目の報告書を見る
  - `docs/reports/templates/` の `verify-report.md` と `test-report.md` は下流に残る。使わないので消してよい
  - `ralph insights` に指摘の種類の表が増える

## Open questions

- なし。分かれ目は 4 つとも決まった(Design decisions の FORK 1〜4)

## Follow-ups

- `docs/roadmap/harness-maturity-model.md` の 15 行目(Level 2 のスキルの一覧)に、消える `/verify` と `/test` が残る。予約の外なので、この PR では変えない
- #384 の本文は `/verify` と `/test` のスキルを前提にした文を含む。`.ralph/local/test.d/` を `run-test.sh` が読む仕組みは変わらないので、設計には響かない。機能 `runtime-check` の計画で、呼び方を `run-checks.sh` に読み替える

## Progress checklist

- [x] Plan reviewed
- [x] Plan approved
- [x] Branch created
- [x] Implementation started
- [x] Review artifact created
- [x] Verification artifact created
- [ ] Test artifact created
- [ ] PR created
