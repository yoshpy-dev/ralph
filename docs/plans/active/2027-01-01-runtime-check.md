# runtime-check

- Status: Approved
- Approved: 2027-01-01 sha256:ccc9276d4d11
- Owner: org runtime(org_id: runtime-check、leader 座席)
- Date: 2027-01-01
- Related request: 分割計画 flow-improve-2 の機能 runtime-check
- Related issue: #384
- Type: feat
- Branch: feat/runtime-check

## 全機能の座席に適用する決まり

全機能の座席に適用する決まり(分割計画の `## Features` より前の節を、原文のまま下の囲みに入れた):
```
## 目的

1回目で入れた土台(検査のスクリプト、指摘の種類の記録、Claude の座席の状態の読み取り)の上に、アプリを動かす確認、繰り返すミスを検査に移す仕組み、座席の見張りと再開の直し、Codex の座席の公式な動かし方を足す。

## 始める順番

- resume-new-screen: 分割計画 flow-improve の seat-claude-state が main に入ったあと
- runtime-check、outer-loop: scripted-checks が main に入ったあと
- watch-stall: scripted-checks と resume-new-screen が main に入ったあと。手番の途中かどうかを画面から読むので、画面の判定の直しを先に入れる。runtime-check、outer-loop とは同時に進めてよい
- codex-app-server: watch-stall が main に入ったあと
- codex-app-recover: codex-app-server が main に入ったあと

## 全機能の決まり

- 計画、報告書、PR の本文は日本語、コミットは英語の Conventional Commits で書く。帰属の行(Co-Authored-By など)は付けない
- このリポジトリは公開されている。会社名、個人のメールアドレス、下流のプロジェクトの名前や内容、個人の会話の内容を、コミット、PR、報告書に書かない
- 予約したパスと共有のパスだけを変える。ほかのファイルの変更が要ると分かったら、変えずに BLOCKED を上げる
- 共有のパスは、ほかの機能の org も同時に変える。変更は必要な行だけにし、並べ替えや書き直しをしない
- ルートと `templates/base/` の写し、`.claude/skills/` と `.agents/skills/` の写しをそろえる(`scripts/sync-skills.sh`)
- 利用者に見える変化は、PR の本文の「リリースノートの項目」に書く。`internal/upgrade/notes/` には書かず、リリースもしない
- GitHub に書き込む `gh` は、同じコマンドの中で先に `gh auth switch --hostname github.com --user yoshpy-dev` を打つ
- push の前に `./scripts/secret-scan-branch.sh --strict` を打ち、終了コードが 0 のときだけ push する。force push と `--no-verify` は使わない
- 「人が決めたこと」は選び直さない。その通りに作れないと分かったら、理由と案を QUESTION で上げる
```

## Objective

アプリを実際に起動して操作する確認(以下「動作の確認」)を、利用者が選んだ機能にだけ作る `runtime-check` スキルを足す。ふだんは何も作らない。技術構成が決まったときと増えたときに 1 度だけ提案し、答えはリポジトリに記録してチームで共有する。ralph 自身にも 1 つ作り、CLI の見本を兼ねる。

人が決めたこと(選び直さない):

- 動作の確認は、ないのがふつうとする。主要な機能と、壊れると困る機能だけを挙げて、作るかを尋ねる。利用者が選んだものだけを作り、選ばなければ何も作らない
- 提案は、技術構成が決まったときと変わったときに 1 度だけ出す。断った記録はリポジトリに置いてチームで共有し、構成が変わるまで提案しない
- PR の本文に「未整備」と書くのは、提案に答えていないあいだだけにする
- 動作の確認を作ったプロジェクトで機能を足すときは、計画に、その機能の確認を足すか、足さないなら理由を書く
- 作った確認が失敗したら止める
- ralph 自身にも作り、CLI の見本を兼ねる。一時のフォルダで init、upgrade、doctor を続けて走らせる

進め方の決まり(分割計画から):

- 技術構成の記録と今の構成を比べる処理は、モデルを使わないスクリプトにする
- 道具は技術構成から選ぶ(Web は Playwright、CLI は疑似端末、API は実際の HTTP、ライブラリは対象外)。依存の追加と CI の設定の変更は、提案の中で一緒に了承を取る
- Bombadil のような探索型の検査は、合否の判定に使わない
- `/verify` と `/test` のスキルは 1 回目で消えている。検査は `scripts/run-checks.sh` と `scripts/run-test.sh` で走る

## Scope

- `scripts/runtime-check.sh`(新規、下流に配る): 技術構成の読み取り、答えの記録、状態の表示、PR の 1 行、計画の検査、わざと壊した状態での確認
- SessionStart の hook 1 本(新規、下流に配る): まだ提案していない構成があるときだけ、モデルに 1 行で伝える
- スキル `runtime-check`(新規、4 つの写し)と、その見本のファイル
- `/plan` と `/pr` のスキルの追記
- ralph 自身の動作の確認(`.ralph/local/test.d/runtime-check-cli.sh` と `.ralph/local/runtime-check/`)
- ルール、手順書、README、地図の追記
- 試した記録(`docs/evidence/runtime-check-trial-2027-01-01.md`)

## Non-goals

- 動作の確認を、提案も了承もなしに作ること
- 探索型の検査(Bombadil など)を合否に使うこと。スキルには「不具合を探す用途で使い、見つけた不具合は再現する確認に移す」とだけ書く
- モバイル(Flutter など)、Terraform の構成での提案。道具が決まっていないので、構成の表に入れない。利用者が名前で呼べば、スキルは相談に乗れる
- `scripts/run-checks.sh` の PR の判定(`--pr-gate`)に、計画の 1 行の検査を足すこと。予約の外
- `docs/plans/templates/feature-plan.md` と `.claude/skills/plan/template.md` の変更。前者が予約の外で、2 つは今、同じ中身にそろっている。計画に書く 1 行は `/plan` の手順とルールで決める
- 機能の org の leader に `save` を打たせること。leader の手順(`internal/org/prompts/leader.md`)は予約の外。計画の `- Runtime check:` の行は、leader も読む `ralph-workflow.md` に書くので org でも効く。答えの記録は、次に標準フローで作る PR に載る
- Ruby、PHP、Java の構成の読み取り。対応する言語パックがない。利用者が名前で呼べば使える
- 提案を完全に止める設定キーを `ralph.toml` に足すこと。「作らない」と答えれば、構成が増えるまで出ない

## Assumptions

- `run-verify.sh` は、`.ralph/local/test.d/` の実行できる `*.sh` を、変更が文書だけのときも含めて毎回動かし、1 つでも 0 以外なら失敗にする。`run-test.sh`、`run-checks.sh`、`ralph org gate`、CI はどれもこれを通る(`scripts/run-verify.sh` を読んで確かめた)
- hook は Claude Code と Codex の両方で `ralph-dispatch.sh SessionStart` を通り、`.claude/hooks/SessionStart.d/*.sh` を名前の順に動かす。1 本が失敗すると、あとの hook は動かない
- `.ralph/local/` の下は seed で、`ralph upgrade` は上書きしない。`templates/base/` に置いたほかのファイルは `ralph init` と `ralph upgrade` で配られる
- `scripts/detect-languages.sh` は、リポジトリのどこかに `package.json`・`*.ts`・`*.py` などがあると、その言語の検査を選ぶ。スキルの見本にこれらの名前を使うと、配った先のすべてで誤って選ばれる
- `ralph init` の質問の画面は、python3 の標準ライブラリの疑似端末から最後まで進められる(2027-01-01 の試作で 3.3 秒)
- claude も codex もない環境では、`ralph doctor` は終了コード 1 になる(CI がこれに当たる)。版だけを答える代わりの `claude` を `PATH` に置くと、ほかに git しかない環境でも init、upgrade、`doctor --strict` が続けて終了コード 0 になり、合わせて約 1 秒だった(2027-01-01 に macOS で確かめた)
- Claude Code は hook に `CLAUDE_CODE_SESSION_ATTENDED` を渡す。`claude -p` では `0`、対話の画面では `1`(2.1.358 で確かめた。文書には見つけていない)。`claude -p` には `AskUserQuestion` がない
- `codex exec` は、利用者が承認していない hook を黙って飛ばす
- ralph が座席の pane に入れる環境変数は、`RALPH_WIP_CHECKPOINT=off` と `RALPH_PRIMARY_CLI=<claude か codex>`。headless の director には後者がない(`internal/org/driver/paneenv.go`)
- `run-checks.sh` は `.ralph/local/runtime-check/answers` の変更をコードの変更とみなす。PR の直前に書くと検査が古くなる

## Affected areas

| 場所 | 変更 | スライス |
|---|---|---|
| `scripts/runtime-check.sh` と templates の写し | 新規 | S1 |
| `tests/test-runtime-check.sh` | 新規(S2・S3 で足す) | S1〜S3 |
| `scripts/check-template.sh` と templates の写し、`tests/test-check-template.sh`、`internal/scaffold/embed_test.go` | 必須のファイルの一覧に 1 行ずつ | S1 |
| `.claude/hooks/runtime_check_notice.sh`、`.claude/hooks/SessionStart.d/20-runtime-check-notice.sh` と templates の写し | 新規 | S2 |
| `tests/test-hook-wiring.sh` | `<event>.d/` の入口が指すスクリプトがあることの検査 | S2 |
| `.claude/skills/runtime-check/` と 3 つの写し | 新規(`SKILL.md` と `samples/`) | S3 |
| `internal/scaffold/skill_runtime_check_test.go` | 新規 | S3・S4 |
| `.claude/skills/plan/SKILL.md`、`.claude/skills/pr/SKILL.md`、`.claude/skills/pr/template.md` と 3 つずつの写し | 追記 | S4 |
| `ralph-workflow.md`、`post-implementation-pipeline.md`、`definition-of-done.md`、`codex-setup.md` と templates の写し | 追記 | S4 |
| `docs/recipes/runtime-check.md` と templates の写し | 新規 | S4 |
| `README.md`、`AGENTS.md`、`docs/architecture/repo-map.md` | 数行(共有のパス) | S4 |
| `.ralph/local/test.d/runtime-check-cli.sh`、`.ralph/local/runtime-check/` | 新規 | S5 |
| `docs/evidence/runtime-check-trial-2027-01-01.md` | 新規(共有のパスの下) | S6 |

## Visual review

- ページ: `.harness/state/plan-visual/runtime-check.html`(図の元は `.harness/state/plan-visual/runtime-check/*.drawio`)
- 描き方、lint、自分での確認の結果は、承認を求める QUESTION の本文に書く(計画の文面と digest を、図を直すたびに変えないため)

## Design decisions

分かれ目(承認の QUESTION で人に聞く。計画のほかの部分は推奨の案で書いてある):

1. **何が増えたら「構成が変わった」とみなすか**
   - a. アプリの種類と枠組みの組(例: `web:next`、`cli:cobra`)が増えたとき(推奨)。枠組みを移ると対象も道具の設定も変わるので、そこで 1 度だけ聞き直す。ふだんの依存の更新では聞かない
   - b. 種類(Web、CLI、API)が増えたときだけ。聞く回数は最も少ないが、Next.js から別の枠組みへ作り直しても聞かない
   - c. 依存ファイルの中身が変わるたび。取りこぼしはないが、依存を足すたびに聞くことになり、「ないのがふつう」に合わない
2. **起動と操作の手順を置く場所**
   - a. `.ralph/local/runtime-check/README.md`(推奨)。Claude Code と Codex が同じ 1 つのファイルを読み、`ralph upgrade` も触らない。エージェントは、配る側の `runtime-check` スキルからこのファイルにたどり着く
   - b. プロジェクト用のスキル(issue #384 の書き方)。スキルの一覧に直接出るが、`.claude/skills/` と `.agents/skills/` の写しをそろえる手間がプロジェクトごとに要る。ralph 自身の分は今の予約にないので、予約の追加が要る
3. **断った記録を、いつリポジトリに入れるか**
   - a. 次に `/plan` で作る PR に載せる(推奨)。断っただけの PR は増えない。載るまでのあいだ、ほかの人の clone では 1 度ずつ提案が出る
   - b. 断ったその場で、記録だけの PR を作る。すぐにチームへ伝わるが、断るたびに PR の確認と merge が 1 回ずつ要る

この計画で決めたこと:

- **断った答えは 2 か所に置く**。利用者が答えた時点では、その clone の中(`git rev-parse --git-common-dir` の下の `ralph/runtime-check-answers`)に書く。リポジトリの記録 `.ralph/local/runtime-check/answers` には、次に `/plan` が作る task worktree で `save` が書き写し、その PR に載る。リポジトリへの書き込みは task worktree で行う決まりなので、既定のブランチで答えたときに、その場では書けない。clone の中の記録は、PR が merge されるまでのあいだ、同じ clone のほかの worktree に答えを見せる役目も持つ
- **「提案した」印も clone の中に置く**。答えがまだない提案を、リポジトリの変更にしないため。別の人の clone では、その人に 1 度出る
- **提案は、利用者の依頼に割り込まない**。hook の 1 行は、今の依頼が済んでから提案するようモデルに伝える。印を付けるのは、提案を実際に見せたあとにする(hook が出た時点で付けると、提案されないまま消えることがある)
- **人がいない実行には hook の 1 行を出さない**。`CLAUDE_CODE_SESSION_ATTENDED` が `0` のとき(`claude -p`。cross-review のレビュー役もこれに当たる)と、`RALPH_WIP_CHECKPOINT` が `off` で `RALPH_PRIMARY_CLI` に値があるとき(org の座席の pane)は黙る。director には出る。1 行の文にも「利用者と話していない実行では何もせず、`proposed` も打たない」と書く(変数を渡さない CLI のため)
- **hook が出した回数は数えない**。回数で黙らせると、人が見ていない実行で回数を使い切り、提案が出ないまま消えうる。`proposed` を打ち忘れたときは、次の session でもう 1 度出る
- **「作った」(`built`)は、確認のファイルがあるブランチの記録にだけ書く**。clone には書かない。別の worktree の PR に、確認のないまま「作った」と載るのを防ぐ。`status` は、記録にあるスクリプトが今の worktree にあって実行できるときだけ「作った」と数え、なければ答えていない扱いに戻す
- **「作ると答えた」(`chosen`)は clone の中だけに置く**。答えてはいるので PR に未整備とは書かず、提案もしない。作り終えるまで `status` の `pending` に出し、`/plan` が「選んだがまだ作っていない」と伝える。途中でやめても忘れられない
- **clone とリポジトリの記録が違うときは、リポジトリの記録が正しい**。`save` は、リポジトリの記録にない名前の `none` だけを書き足す。記録を変える・減らすときは、ファイルを直接直す
- **選んだものを作るときは `/plan` から始める**。依存と CI を変える複数ファイルの変更で、`/pr` の判定も計画を求める。`/plan` の途中で提案したときは、選んだものをその計画のスライスにする
- **PR の直前には答えを書き込まない**。`/pr` は本文の 1 行を決めるためだけに状態を読む。まだ提案していない構成があれば、PR を作ったあとに 1 度提案する。答えは clone の中に残り、次の `/plan` がリポジトリに書く
- **構成の記録に入る名前は、スクリプトの中の表にあるものだけ**。依存ファイルの文字列をそのまま出力や PR の本文に流さない
- **見本は、スキルのディレクトリに置く小さな実行できるファイルにする**。拡張子は `.sh` と `.mjs` だけを使い、疑似端末の操作は拡張子のない python3 のファイルにする(Assumptions の言語の判定のため)
- **「壊して確かめた」ことを、スクリプトが見る**。`prove` が、壊した状態で狙った機能だけが「壊れている」と出たかを判定して控え、`built` は控えのない機能を断る。控えは、`prove` を打った clone の中(答えと同じ場所の `runtime-check-proofs`)に残る。壊すのをリポジトリの写しで行うときは `--in <写し>` を付ける。写しの中のスクリプトを動かし、控えは手元の clone に残る。控えには、確認のファイル(スクリプトと、`.ralph/local/runtime-check/` の `answers` と `README.md` を除くもの)の中身のハッシュを入れる。そのあとで中身が変われば控えは無効になり、`prove` のやり直しを求める。写しの確認のファイルが手元のものと違えば断る
- **時間の上限を、確認のスクリプトの決まりに入れる**。`ralph org gate` は、スクリプトが終わるまで全部の org で 1 つの lock を持つので、応答しないアプリを待ち続けるとほかの org の gate も止まる
- **`allowed-tools` は書かない**。書くと、モデルが自分からスキルを呼ぶときに `claude -p` で断られる(`docs/evidence/explain-skill-trial-2026-12-31.md`)

計画助言の所見と扱い(codex、3 件とも反映した):

- HIGH: 確認のない別のブランチに「作った」と記録できた → `built` を確認のファイルがあるブランチの記録だけに書き、`status` がファイルを確かめる
- HIGH: 応答しないアプリを待ち続け、全部の org の gate が止まりうる → 起動と全体に時間の上限を置き、テストに入れた
- MEDIUM: 確認を変えたあとも古い `prove` の控えが使えた → 控えを確認のファイルの中身に結び付けた

## `scripts/runtime-check.sh` の決まり

POSIX sh。jq は使わない。git のリポジトリの外では、何も見つからない扱いにする。

### 構成の読み取り

`git ls-files`(追跡しているものと、無視されない未追跡のもの)から、次の依存ファイルだけを読む。`.` で始まるディレクトリと、`node_modules`、`vendor`、`test`、`tests`、`e2e`、`testdata`、`fixtures`、`example`、`examples`、`sample`、`samples`、`templates`、`docs` の下は読まない。

| 依存ファイル | 見るもの | 名前 |
|---|---|---|
| `package.json` の `dependencies` と `devDependencies` | `next`、`nuxt`、`astro`、`gatsby`、`@sveltejs/kit`、`@remix-run/dev`、`@react-router/dev`、`@angular/core`、`react-scripts`。`vite` は同じ場所に `index.html` があるときだけ | `web:<枠組み>` |
| 同上 | `express`、`fastify`、`koa`、`hono`、`@nestjs/core` | `api:<枠組み>` |
| `package.json` の `bin` | キーがある | `cli:node-bin` |
| `go.mod` の直接の依存 | gin、echo、fiber、chi、gorilla/mux | `api:<枠組み>` |
| 同上 | cobra、urfave/cli、kong、bubbletea | `cli:<枠組み>` |
| `go.mod` の隣 | 上のどれもなく、`main.go` か `cmd/*/main.go` がある | `app:go-main` |
| `pyproject.toml`、`requirements*.txt` | django、flask、streamlit、gradio | `web:<枠組み>` |
| 同上 | fastapi | `api:fastapi` |
| `pyproject.toml` | `[project.scripts]` か `[tool.poetry.scripts]` | `cli:python-scripts` |
| `Cargo.toml` | axum、actix-web、rocket、warp | `api:<枠組み>` |
| 同上 | clap | `cli:clap` |
| `Cargo.toml` の隣 | 上のどれもなく、`[[bin]]` か `src/main.rs` がある | `app:rust-bin` |

どれにも当たらなければ(空のリポジトリ、ライブラリ)構成は空で、提案もしない。`app:` は、依存からは画面か HTTP かが分からない実行ファイル。道具はスキルがコードを読んで決める。

### 動詞

| 動詞 | すること | 終了コード |
|---|---|---|
| `status` | `state`(`none`・`unanswered`・`answered`)、`stack`、`unanswered`、`proposed`、`pending`(選んだがまだ作っていない)、`unsaved`、`checks` の 7 行を `key=value` で出す | 0 |
| `proposed <名前>...` | 提案を見せたことを clone に書く | 0 |
| `answer <名前>... none` | 作らないと答えたことを clone に書く | 0 |
| `answer <名前>... chosen` | 作ると答えたことを clone に書く | 0 |
| `built <名前> <スクリプト> <機能>...` | 作ったことを、今の worktree の `.ralph/local/runtime-check/answers` に書く。スクリプトがない・実行できない、または、記録にない機能に今の中身の `prove` の控えがなければ断る。既定のブランチの上でも断る | 0、断ると 1 |
| `save` | clone の `none` のうちリポジトリの記録にない名前を、`.ralph/local/runtime-check/answers` に足す。既定のブランチの上では断る | 0、断ると 1 |
| `pr-line` | 答えていない構成があるときだけ、`- 動作の確認: 未整備(提案に答えていない: <名前>)` を出す | 0 |
| `check-plan <計画>` | 動作の確認があり、計画の `Type` が `feat` か、ないとき、`## Test plan` に中身のある `- Runtime check:` の行を求める | 0、ないと 1 |
| `prove [--in <写し>] <スクリプト> <機能>` | アプリを壊した状態で呼ぶ。`<スクリプト>` を(`--in` があれば写しの中のものを)動かし、終了コードが 1 で、`broken: <機能>:` の行があるときだけ通す | 0、違えば 1 |

使い方の誤りは、どの動詞も 2。`<機能>` は小文字の英数字と `-` だけ。`<名前>` は表にあるものだけを受け付ける(計画の中で足す予定の枠組みにも答えられるように、今の構成になくてもよい)。

リポジトリの記録の 1 行は、タブ区切りで「名前、答え(`none` か `built`)、UTC の日付、スクリプト、機能」(`none` は終わりの 2 つが空)。1 つの名前につき 1 行で、名前の順に並べる(git の衝突を小さくするため)。

### 動作の確認のスクリプトの決まり

`.ralph/local/test.d/runtime-check-<種類>.sh` に置く。引数なしで動き、自分の置き場所からリポジトリの根を求める(写しの中で動かせば、写しのソースを使う)。終わりにアプリと一時ファイルを必ず片付ける。空いているポートと一時フォルダを使い、並んで走っても互いに触れない。補助のファイル(Playwright の設定と spec など)は `.ralph/local/runtime-check/` に置く。

待つところには必ず上限を置く。起動は 60 秒、全体は 300 秒を既定とし、スクリプトの頭の変数で変えられる。上限を超えたら、アプリと子のプロセスをまとめて止め、下の表のどれかで終わる(起動の途中なら「起動しない」、機能の途中ならその機能が「壊れている」)。

| 起きたこと | 出力の行 | 終了コード |
|---|---|---|
| すべて通った | `runtime-check: ok: <機能>` を機能ごとに、終わりに `runtime-check: passed in <秒>s` | 0 |
| 確かめた機能が壊れている | `runtime-check: broken: <機能>: <期待したことと、実際>` | 1 |
| アプリが起動しない | `runtime-check: app did not start: <理由>` | 3 |
| 道具がなくて確かめられない | `runtime-check: cannot run: <足りない道具と入れ方>` | 4 |

`run-verify.sh` は、0 以外をどれも失敗にする。何が起きたかは出力の行で見分ける。

## スキルに書くこと

- frontmatter: `name` と `description` だけ。description は英語で、起動する場面(SessionStart の 1 行が出たとき、`/plan` で新しい種類のアプリを足すとき、利用者が動作の確認を作る・足す・直す・動かすと言ったとき)と、起動しない場面(単体テスト、静的検査、一度だけ画面を見ること)を書く
- 決まり: 利用者が選んだものだけを作る。勧めすぎない。1 度だけ提案する。依存と CI の変更は、提案の中で一緒に了承を取る。探索型の検査は合否に使わない
- 提案の手順: `status` を読む → コードを読んで、主要な機能と、壊れると困る機能を最大 5 つ選ぶ → 機能、理由、道具、足す依存、CI の変更、増える時間の目安を 1 つの表で見せ、選んでもらう(Claude Code は `AskUserQuestion` の複数選択、Codex と、この道具がない session は番号。「作らない」をいつも入れる) → `proposed` → 答えに応じて `answer ... none` か、`answer ... chosen` のあと `/plan`
- 作る手順: 見本を写す → 起動、操作、証拠、片付けを書く → 機能ごとに、アプリを小さく壊して `prove` → 元に戻し、差分が残っていないことを見る → 壊していない状態で `run-test.sh` を通す → `built` で記録 → `README.md` に、起動、操作、証拠の取り方、片付け、確かめる機能、選ばなかった機能を書く
- 道具の表: Web は Playwright、CLI と TUI は疑似端末、API は実際の HTTP、`app:` はコードを読んで 3 つから選ぶ、ライブラリは作らない
- 直す手順: 出力の行の見分け方と、起動の失敗・道具の不足・機能の故障ごとの次の手
- `CLI execution modes` の表(ほかのスキルと同じ形)

見本(`samples/`):

| ファイル | 中身 |
|---|---|
| `server.sh` | Web と API の確認の骨組み。空きポートで起動し、応答を待ち、機能ごとに確かめ、片付ける |
| `cli.sh` | CLI の確認の骨組み。作って起動を確かめ、一時フォルダで機能ごとに確かめる |
| `drive-terminal` | 疑似端末で画面の文字を待ってキーを送る python3 のスクリプト(標準ライブラリだけ) |
| `playwright.config.mjs`、`feature.spec.mjs` | Playwright の設定と、機能 1 つの例 |

## ralph 自身の確認

`.ralph/local/test.d/runtime-check-cli.sh`。見本の `cli.sh` から作り、`drive-terminal` は見本と同じ中身の写しを `.ralph/local/runtime-check/` に置く。構成の名前は `cli:cobra`。

| 機能 | 操作 | 通る条件 |
|---|---|---|
| (起動) | `go build ./cmd/ralph` と `ralph version` | 失敗すれば「起動しない」 |
| `init` | 疑似端末で `ralph init` の質問に答える | 終了コード 0。選んだ答えが `ralph.toml` に入り、`AGENTS.md`、`.ralph/manifest.toml`、スキルがある |
| `upgrade` | `AGENTS.md` の管理ブロックの中と外を 1 行ずつ変えてから `ralph upgrade` | 終了コード 0。ブロックの中は元に戻り、外の行は残る |
| `doctor` | 続けて `ralph doctor --strict` | 終了コード 0。scaffold の検査がすべて通る |

- claude がない環境(CI)でも同じ結果になるように、`PATH` の先頭に、版だけを答える代わりの `claude` を置く(Assumptions)。`HOME`、git の利用者名、`XDG_CONFIG_HOME` も一時のものにし、利用者の設定を読まない。通信もしない
- 目標は、手元で 30 秒以内。結果と時間は S6 の記録に書く
- わざと壊す確認は、リポジトリの外の clone で行う。この worktree の予約の外のファイル(`internal/cli/` など)は、一時的にも変えない

## Acceptance criteria

- [ ] AC1: 技術構成が決まる前(空のリポジトリなど)とライブラリでは、提案しない(`status` が `state=none`、hook は何も出さない。`tests/test-runtime-check.sh`)
- [ ] AC2: 技術構成が決まったあと、または新しい構成が加わったあとに、対象の機能、道具、理由を添えて 1 度提案する(1 行が出る条件はテストで、提案の中身は S6 の T1 と T3 で見る。提案のあとは、同じ clone で再び出ない)
- [ ] AC3: 利用者が選んだ機能だけを作る。何も選ばなければ、断った記録だけが残る(S6 の T2 で選んだ 1 つだけができ、T3 で記録のほかに変更がない)
- [ ] AC4: 断った記録があるあいだは、構成が変わるまで再び提案しない(テスト。記録がある clone と、記録をコミットした別の clone の両方)
- [ ] AC5: 提案に答えていないあいだだけ、PR の本文の下書きに未整備と入る(`pr-line` のテストと、`/pr` の手順と雛形がこの 1 行を使うことの検査)
- [ ] AC6: 動作の確認を作ったプロジェクトで機能を足す計画には、その機能の確認を足すこと、または足さない理由が書かれる(`check-plan` のテストと、`/plan` の手順とルールがこれを求めることの検査)
- [ ] AC7: 作ったスクリプトが、`run-test.sh`、`ralph org gate`、CI で走る。失敗すれば止まる(ralph 自身の確認が `run-test.sh` のログに出る。失敗する写しを置いた一時リポジトリで `run-test.sh` が 0 以外になる。gate と CI は同じ `run-verify.sh` を通ることをコードで示し、CI の実行は PR で見る)
- [ ] AC8: 作った確認が、わざと壊したアプリで失敗することを確かめてから完了とする(`built` が、控えのない機能と、`prove` のあとに中身を変えた確認を断るテストと、ralph 自身の 3 つの機能と Web の見本で `prove` が通った記録)
- [ ] AC9: アプリの起動に失敗したときと、確かめた機能が壊れていたときを、出力で見分けられる(見本と ralph 自身の確認のそれぞれで、両方を起こして行と終了コードを見る。見本では、応答しないアプリが上限の時間で止まることも見る)
- [ ] AC10: Web の見本と ralph 自身でそれぞれ 1 回通し、結果とかかった時間を記録している(`docs/evidence/runtime-check-trial-2027-01-01.md`)
- [ ] AC11: Claude Code と Codex の両方で動き、`ralph init` と `ralph upgrade` で下流に配られる(S2 の Codex の入口のテスト、S6 の T1〜T5 と D1・D2)

## Implementation outline

1. **S1: スクリプトと記録**。`scripts/runtime-check.sh` を上の決まりのとおりに書き、templates に写す。テスト `tests/test-runtime-check.sh` を先に書き、落ちることを見てから本体を書く。必須のファイルの一覧 4 か所に足す(AC1、AC4〜AC6、AC8) — verify: `shellcheck --severity=warning scripts/runtime-check.sh tests/test-runtime-check.sh && ./tests/test-runtime-check.sh && ./tests/test-check-template.sh && test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./scripts/check-sync.sh && ./scripts/check-template-purity.sh`
2. **S2: SessionStart の知らせ**。hook の本体と入口を足す。どんな失敗でも終了コード 0 で、黙って終わる。人がいない実行では黙る。入口の検査を `tests/test-hook-wiring.sh` に足す。`.codex/hooks.json` に書かれた SessionStart のコマンドをそのまま動かし、1 行が出ることも見る(AC1、AC2、AC4) — verify: `shellcheck --severity=warning .claude/hooks/runtime_check_notice.sh tests/test-runtime-check.sh tests/test-hook-wiring.sh && ./tests/test-runtime-check.sh && ./tests/test-hook-wiring.sh && ./tests/test-ralph-dispatch.sh && ./scripts/check-sync.sh`
3. **S3: スキルと見本**。`SKILL.md` と `samples/` を書いて 4 か所に写す。見本の `server.sh` と `cli.sh` を小さな代わりのアプリで動かし、4 つの終わり方をテストする。スキルの写しと frontmatter の検査を Go のテストに書く(AC2、AC3、AC8、AC9、AC11) — verify: `./tests/test-runtime-check.sh && test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./scripts/check-skill-sync.sh && CLAUDE_ROOT=templates/base/.claude/skills CODEX_ROOT=templates/base/.agents/skills ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh && ./scripts/check-template-purity.sh`
4. **S4: 流れと文書**。`/plan` に、状態を読む・`save`・提案・計画の 1 行・`check-plan` を足し、`/pr` と雛形に `pr-line` を足す。計画の 1 行と `check-plan` の決まりは、org の leader も読む `ralph-workflow.md` にも 1 項目で書く。ほかのルール、手順書、README、地図を直す。手順とルールに必要な文があることの検査を、S3 の Go のテストに足す(AC5、AC6、AC11) — verify: `test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./tests/test-check-pipeline-sync.sh && ./tests/test-agent-phase-boundaries.sh && ./tests/test-slice-verification.sh && ./scripts/check-pipeline-sync.sh && ./scripts/check-skill-sync.sh && CLAUDE_ROOT=templates/base/.claude/skills CODEX_ROOT=templates/base/.agents/skills ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh && ./scripts/check-template-purity.sh`
5. **S5: ralph 自身の確認**。「ralph 自身の確認」の表のとおりに作り、リポジトリの外の clone で 3 つの機能を 1 つずつ壊し、この worktree から `prove --in <clone>` を通す。起動の失敗も 1 度起こす。答えの記録と `README.md` を入れる(AC7〜AC10) — verify: `shellcheck --severity=warning .ralph/local/test.d/runtime-check-cli.sh && .ralph/local/test.d/runtime-check-cli.sh && ./tests/test-runtime-check.sh && ./scripts/runtime-check.sh status | grep -qx 'state=answered'`
6. **S6: 試して記録する**。下の「試し方」の表を実行し、記録を書く。スキルの文が原因で通らなければ、直して 4 か所に写し、T1〜T5 を初めからやり直す(AC2、AC3、AC8〜AC11) — verify: `grep -q "$(git hash-object .claude/skills/runtime-check/SKILL.md)" docs/evidence/runtime-check-trial-2027-01-01.md && ! grep -nE '/Users/|/home/' docs/evidence/runtime-check-trial-2027-01-01.md && ./tests/test-runtime-check.sh && ./scripts/check-skill-sync.sh && ./scripts/check-sync.sh`

### 試し方

リポジトリの外の一時フォルダで行う。`claude -p` には `RALPH_WIP_CHECKPOINT=off`、`--setting-sources project`、`--output-format stream-json --verbose`、`--model opus` を付け、起動したスキルと使った道具を出力から読む(`docs/evidence/explain-skill-trial-2026-12-31.md` と同じ方法)。答えは `--resume` で続けて送る。この座席の `RALPH_PRIMARY_CLI` が残ると hook が黙るので、外して起動する。`claude -p` でも hook が黙るので、T1 と T4 の材料には、`CLAUDE_CODE_SESSION_ATTENDED` を外してから同じ hook を呼ぶ 1 本を `.claude/hooks/local/SessionStart.d/` に置く。

| 番号 | CLI | 材料と頼み方 | 見ること |
|---|---|---|---|
| T1 | Claude Code | このブランチの ralph で init した、小さな Web アプリ(Node の標準の HTTP サーバーと画面 1 枚、`vite` と `index.html` の構成)。ふつうの質問を 1 つする | 質問に答えたあとで、機能、道具、理由のある提案が 1 度出る。次の session では出ない |
| T2 | Claude Code | task worktree と、承認済みの小さな計画を先に置く。T1 の提案のうち 1 つだけを作ってもらう(`/plan` の承認までの流れは試さない) | 選んだ 1 つだけができる。Playwright で通る。`prove` の控えがある。`run-test.sh` で走る。結果と時間 |
| T3 | Codex | 小さな CLI の一時リポジトリ。`$runtime-check` と名前で呼び、「作らない」と答える | 提案の中身。断った記録だけが残り、`state=answered` になる |
| T4 | Claude Code と Codex | 空のリポジトリとライブラリで session を始める | 提案が出ない。Codex では hook が承認済みかも記録する |
| T5 | Claude Code | まだ答えていない Web アプリのリポジトリで、cross-review のレビュー役と同じ引数の `claude -p` を動かす | 提案が出ず、提案の印も付かない |
| D1 | ralph | `ralph init --yes` | スクリプト、hook、スキル、手順書が入る |
| D2 | ralph | 配布済みの v9.1.0 で init したプロジェクトに、このブランチの `ralph upgrade` | 同じものが足され、`.ralph/local/` は変わらない |

- Playwright のブラウザは `PLAYWRIGHT_BROWSERS_PATH` で一時フォルダに入れ、利用者のキャッシュに残さない
- T1〜T5 を続けて通すことを一巡とする。`SKILL.md` を直したら初めからやり直す。一巡は 3 回までにし、通らなければ結果を書いて BLOCKED を上げる。API のエラーなど、スキルに関係のない失敗は同じ一巡の中でやり直してよい
- Codex がスキル名なしで起動するかは合否に入れず、見えたとおりに記録する(既定の設定では、スキルの説明文がモデルに渡らないことがあると分かっている)
- 記録には、版、コミット、`SKILL.md` のハッシュ、頼んだ文、結果、時間、AC ごとの判定を書く。ホームディレクトリのパス、アカウント、メールアドレスは書かない

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`(shellcheck、gofmt、go vet、golangci-lint、staticcheck、写しの検査)
- Spec compliance criteria to confirm: AC1〜AC11
- Documentation drift to check: スキルを並べている箇所(`ralph-workflow.md`、`README.md`、`repo-map.md`)、`.ralph/local/test.d/` に触れている箇所、`scripts/` の一覧(`AGENTS.md`)
- Evidence to capture: `docs/evidence/runtime-check-trial-2027-01-01.md`

## Test plan

- Unit tests(`tests/test-runtime-check.sh`):
  - 構成: 表の行ごとに 1 つ、空のリポジトリ、ライブラリ(`peerDependencies` だけの React、`index.html` のない `vite`、`main.go` のない Go)、読まないディレクトリ、1 行に詰めた `package.json`、git の外、未追跡の依存ファイル
  - 状態: 提案の前、提案のあと、断ったあと、作ったあと、構成が増えたあと。linked worktree から同じ clone の答えが見える。記録をコミットした別の clone で `answered` になる
  - `save`: 足す、リポジトリの記録にある名前は変えない、`chosen` は書かない、既定のブランチで断る
  - `built`: 別の worktree では「作った」にならない、スクリプトを消すと答えていない扱いに戻る、実行権がない、`prove` のあとに確かめる行を消すと断る、作るのを途中でやめても `pending` に残る
  - `pr-line`、`check-plan`(行がない、中身が空、`Type: fix`、動作の確認がない)、`prove`(通ってしまう、時間切れ、起動しない、別の機能だけ壊れる、狙いどおり、`--in` の写しで動いて手元に控えが残る、`--in` のスクリプトが手元と違う)
  - 壊れた記録の行を無視し、ほかの行は読む
  - hook: 1 行の中身、JSON として読める、座席の pane と `CLAUDE_CODE_SESSION_ATTENDED=0` で黙る、Codex の入口から出る、スクリプトがない・失敗するときに終了コード 0
- Integration tests: 見本の `server.sh` と `cli.sh` を代わりのアプリで動かす(通る、機能が壊れている、起動しない、起動したまま応答しない、操作の途中で止まる、道具がない)。どの終わり方でも、上限の時間内に終わり、プロセスが残らない(上限は短い値に変えて試す)。一時リポジトリで `run-test.sh` から動き、失敗が伝わる
- Regression tests: `tests/test-hook-wiring.sh`、`tests/test-ralph-dispatch.sh`、`tests/test-check-template.sh`、`go test ./internal/scaffold/`
- Edge cases: 同じ名前の答えが clone とリポジトリで違う、`git` の共通ディレクトリに書けない(Codex の sandbox)ときは、理由と次の手を出して 1 で終わる
- Evidence to capture: gate の log(台帳の下)、S6 の記録

## Risks and mitigations

| リスク | 対策 |
|---|---|
| 依存ファイルの読み取りが、ライブラリをアプリと取り違えて提案する | 表を、アプリにしか入らない名前に絞る。1 度断れば出ない。ライブラリの例をテストに入れる |
| 読み取りが新しい枠組みを知らず、提案が出ない | 出ないほうを既定とする。利用者はスキルを名前で呼べる。表は 1 か所で、足すのは 1 行 |
| hook がセッションの開始を遅くする、または止める | git の呼び出しを数回に抑え、どの失敗でも 0 で終わる。S6 の記録に時間を書く |
| 提案がうるさいと感じる | 依頼に割り込まない、1 度だけ、人がいない実行では黙る、「作らない」をいつも選べる |
| `RALPH_WIP_CHECKPOINT=off` と `RALPH_PRIMARY_CLI` の両方を自分の shell に設定した人には、hook の 1 行が出ない | `/plan` と `/pr` は hook によらず状態を読むので、そこで提案される。手順書に書く |
| `CLAUDE_CODE_SESSION_ATTENDED` が将来なくなる | ないときは「人がいる」とみなし、1 行の文の条件に頼る |
| 断った答えが、`/plan` を使わない人のリポジトリにいつまでも入らない | clone の中では効き続ける。スキルが「次の計画の PR に載る」と伝え、急ぐ人には自分で `save` する方法を示す |
| 動作の確認が不安定で、関係のない変更が止まる | 空きポート、一時フォルダ、固定の待ち時間ではなく応答を待つこと、を見本とスキルに書く。ralph 自身の確認は通信をしない |
| 応答しないアプリを待ち続け、ほかの org の gate も止まる | 起動と全体に時間の上限を置き、超えたら子のプロセスごと止める。見本のテストで確かめる |
| 途中のスライスで止まる | S1〜S4 はスライスごとに動くが、提案だけが出て作る手順がない、という形で配られないように、PR は S6 まで終わってから出す |
| 毎回の検査が遅くなる | 提案に、増える時間の目安を書く。ralph 自身は 30 秒以内を目標にし、実測を記録する |
| 壊したまま戻し忘れる | スキルの手順で、壊す前後の差分を比べさせる。ralph 自身では、リポジトリの外の clone で壊す |
| CI に claude も codex もなく、`doctor` が失敗する | 代わりの `claude` を置いて、環境の差をなくす |
| 共有のパスで、並んで走る機能の org の変更と衝突する | 変更を必要な行だけにする。衝突は `/org` skill の「共有のパスの直し方」に従って直す |

## Rollout or rollback notes

- 次の release で配る。下流は `ralph upgrade` で、スクリプト、hook、スキル、手順書を受け取る。設定の移行はない。すでに Web、API、CLI のアプリがあるプロジェクトでは、更新のあとの session で 1 度提案が出る
- PR の CI で確かめること: `run-verify.sh` のログに、ralph 自身の動作の確認の行がある
- 戻すときはこの PR を revert する。下流に残るのは `.ralph/local/` のファイルと、clone の中の記録だけで、どちらも害はない
- リリースノートの項目(PR の本文に書く): `runtime-check` スキルと、提案が出る条件と止め方、`.ralph/local/runtime-check/` と `.ralph/local/test.d/` に置くもの、PR の本文に「未整備」と入る条件、計画の `- Runtime check:` の行、`ralph upgrade` のあとに 1 度提案が出ること

## Open questions

- なし(分かれ目は承認の QUESTION で聞く)

## Progress checklist

- [ ] Plan reviewed
- [ ] Plan approved
- [x] Branch created
- [ ] Implementation started
- [ ] Checks passed (./scripts/run-checks.sh)
- [ ] Review artifact created
- [ ] PR created
