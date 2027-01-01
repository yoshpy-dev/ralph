# resume-new-screen

- Status: Approved
- Approved: 2027-01-01 sha256:e3d14e6649c3
- Owner: Claude Code
- Date: 2027-01-01
- Related request: issue #389(分割計画 flow-improve-2 の機能 resume-new-screen)
- Related issue: 389(PR の本文に `Closes #389` を書く)
- Type: fix
- Branch: fix/resume-new-screen

## Objective

Claude Code 2.1.357 以降の座席が API エラーか利用上限で止まったとき、人が「続けて」と頼めば `ralph org resume` で続くようにする。今は、新しい版の画面を知らない画面とみなし、何も打たない。

実機で採った画面は `docs/evidence/claude-error-screens-probe-2027-01-01.md` にある。今の判定で読めない画面は 3 種類だった。

| 画面 | 変わったところ | 今の動き |
| --- | --- | --- |
| API エラーで止まった | エラーの行の頭が `∷`。入力欄に薄い字の案内 `Send a message to try again` | 「入力欄に文がある」として飛ばす |
| 手番の中で再試行している | 行が小文字の `retrying in` | 打たないが、理由が「待ち中」でなくなり、見張りも利用上限と読めない |
| 24 時間より先に解除される上限で止まった | 選択画面が開き、herdr は `blocked` と報告する | 画面を読まずに飛ばす。見張りも利用上限と読めない |

## タスクの受け入れ条件

分割計画の原文。

- 新しい版の画面を、API のエラーで止まった画面と判定する
- 入力欄の薄い字の案内を、人の下書きと取り違えない。人の下書きがある座席には、今までどおり打たない
- 前の版の画面の判定が変わらないことを、今のテストで確かめている
- 分離した herdr の実機で、止まった座席が `ralph org resume` で続くことを確かめ、記録している
- 利用上限で止まった画面も同じ版で確かめ、形が変わっていれば同じように直す。上限を実際に起こせないときは、確かめられなかったと記録する

## 全機能の座席に適用する決まり

分割計画 `flow-improve-2.md` の `## Features` より前の節の写し(原文のまま)。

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

## Scope

### S1 エラーの行と再試行の行

- `∷` を claude の印の表(`StopGlyphs` と `ItemGlyphs`)に足す。prompt の行のすぐ下に空行なしで来る形も、独立したまとまりとして読む
- `∷` は、画面の 1 桁目にあるときだけエラーの印と数える。Claude Code は返事の 2 段落目以降を 2 桁字下げして描くので、返事が画面を引用しただけの行は数えない。`⏺` と `⎿` の数え方は変えない
- 新しい再試行の行を「待ち中」と読む。入力欄のすぐ上のまとまりが、claude の状態行の記号(`✻` など)で始まり、`retrying in` と `attempt` を含むときだけ当てる。`send` も同じ行を手番の途中と読み、打たない
- 小文字の `retrying in` を文の表には足さない。`send` は表の文を今の手番のすべてのまとまりから探すので、返事の中の同じ語まで拾い、今打てている座席に打てなくなる

### S2 薄い字の案内

- `sendWithoutSuggestion` の「すべての字が薄い」を、カーソルの分だけ緩める。入力の先頭の 1 字は、反転(`ESC[7m`)なら薄くなくてよい。残りに薄い字が 1 つ以上あり、残りの全部が薄いことは必ず求める
- resume は、claude の座席の入力欄に文があるときだけ、pane を `--format ansi` で読み直す。案内か候補と分かれば、入力欄を空とみなして判定し直す。読み直しは、ロックの前と下の両方で行う
- 色を読めない、2 回の読みのあいだに画面が変わった、貼り付けの印がある、のどれかなら下書きとみなし、打たない
- Enter だけを求める画面では、入力欄に案内か候補があれば Enter も押さない。Enter が候補を送るおそれがある
- text の読み、必要なときの ansi の読み、判定を 1 つの関数にまとめる。次の機能 watch-stall が見張りから同じ判定を使えるようにするためで、この PR では resume だけが使う
- `sendWithoutSuggestion` は `send` と共用なので、`send` もフォーカスのある pane の候補を候補と読むようになる。下書きには打たないままにする

### S3 利用上限の読み方

- `UsageLimitScreen` に 2 つの形を足す
  - 再試行の行そのものが `<種類> limit reached · retrying in … (<時刻>) · attempt n/m` の形。手番の中の `You've hit …` の行は求めない
  - 利用上限の選択画面(次の S4 の照合)
- どちらも見張りの `usage_limited` と resume の理由の文にそのまま出る。通信断の再試行は利用上限と読まない

### S4 利用上限の選択画面(FORK 1 の案 a)

画面の照合。次のすべてを満たすときだけ、利用上限の選択画面と読む。

- 画面の最後のまとまりが `enter to confirm · esc to cancel`
- その上に `What do you want to do?` の行と、`▔` が 10 個以上並ぶ罫線がある
- 選択肢の 1 つが `Stop and wait for limit to reset` で始まる。数と並びは見ない
- 罫線のすぐ上のまとまりが、今の判定で「利用上限で止まった」と読める

resume の動き。

1. herdr が `blocked`、`idle`、`done` のどれかで、画面が上の選択画面なら進む。`blocked` でほかの画面なら、今までどおり飛ばす
2. Claude Code 自身の状態が `waiting` なら、`waitingFor` が `dialog open` のときだけ進む。`busy` なら、今の規則と同じく、間をあけた 2 回の画面が同じときだけ進む。初めから読めないときは画面で決める
3. `--dry-run` は `would_resume` と上限の行を出し、何も押さない
4. pane のロックを取り、1 と 2 をもう一度確かめ、同じ上限の行の選択画面のままなら Esc を 1 回押す
5. ロックを持ったまま、最大 10 秒、herdr の状態、画面、Claude Code 自身の状態を読み直す。次のすべてがそろったら、今の手順で続行の文を打つ
   - herdr が `idle` か `done`
   - 画面が、押す前と同じ上限の行で「利用上限で止まった」と読める
   - Claude Code 自身の状態が、Esc のあとの読みで `idle`。`busy` なら、Esc のあとの間をあけた 2 回の画面が同じ。初めから読めなかった座席では、この条件を見ない
6. 10 秒たってもそろわなければ、文も Enter も打たない。前の `waiting` が残ったとき、別の確認待ちに変わったとき、読めなくなったときも同じ。結果は `failed`、終了コードは 1 で、Esc を押したことと pane の読み方を出す。Esc は 2 回押さない
7. 続けた座席の `resumed` の記録に、選択画面を閉じたことを残す

### S5 文書

- 仕様 `docs/specs/2026-11-07-org-seat-resume.md` の FR-2 と FR-3、非機能要件に改訂を足す。`docs/specs/2026-08-01-org-runtime.md` の `usage_limited` にも足す
- `/director` と `/org` の skill、`.claude/rules/ralph/agent-messaging.md`、`README.md` を新しい動きに合わせ、写しをそろえる。`ralph org resume` の help は S4 で直す
- `docs/tech-debt/README.md` に、直さずに残す 3 点(Non-goals の初めの 3 つ)を書く

### S6 実機の確かめ

分離した herdr と scratch のリポジトリで、この branch の binary を使う。確かめる場面は AC7 に書いた。

### S7 Esc のあとの待ちを 10 秒にする

S6 の測定を受けて足した(理由は「決めたこと」の初めの項)。S4 の手順 5 と 6 の上限を、5 秒から 10 秒に変える。

- コード(`defaultLimitMenuWait`)、help、README、2 つの仕様、`/director` と `/org` の skill の秒数をそろえ、写しを合わせる
- 分離した herdr で、背景のコマンドを残した座席と Monitor を残した座席に 3 回以上ずつ打ち、S6 の記録に結果を足す。Monitor の座席は S6 で見ていない

## Non-goals

- 返事が `⏺ API Error:` を段落で引用した画面を、止まったと読む穴。前の版からあり、「今まで読めていた画面の判定は変えない」に当たるので残す
- 人が自動の待ちを Esc で取り消した画面(`∷ Automatic continue cancelled · …`)。前の版でも読めず、取り消すのは人の操作なので、知らない画面のままにする
- 起動から間もない座席に出る `◐ medium · /effort` の行。しばらくすると消え、次の resume で読める
- 狭い pane で 2 段に割れた、新しい再試行の行。採った画面では割れていない
- `status --live` の画面の欄の変更、見張りからの自動の resume、解除の時刻の解釈
- Claude Code の設定(`autoContinueAtUsageLimit` など)を ralph が変えること

## Assumptions

- 本物の利用上限の画面は、偽の API サーバーの 429 で出た画面と同じ形である。本物は見ていない。違えば、知らない画面として打たない側になる
- `∷` は CLI が出す行の頭だけに付く。2 つの版で採った画面ではすべてそうだった

## Affected areas

- `internal/org/resume_screens.go`、`internal/org/usage_limit_screen.go`、`internal/org/send_typeable.go`、`internal/org/send_screen.go`、`internal/org/resume.go`、新しいファイル `internal/org/claude_limit_menu.go`
- `internal/org/testdata/resume/`(採った画面を、text と ansi の組で足す)
- `internal/cli/org_resume.go`(help)
- S5 の文書とその写し、`docs/evidence/`

`internal/org/resume_screens.go` は 935 行あり、目安の 800 行を超えている。選択画面の照合と閉じ方は新しいファイルに置く。

## Visual review

- 図解ページ: `.harness/state/plan-visual/resume-new-screen.html`

## Design decisions

### FORK 1: 利用上限の選択画面で止まった座席を、resume がどう扱うか

解除が 24 時間より先の上限(主に週の上限)で起きる。ralph が起こした claude の座席は、再試行の待ちが切れたあとこの画面で止まる。仕様は「選択画面には何も打たない」と決めているので、案 a はそれを 1 つの画面に限って緩める。

- a. **Esc を 1 回押して閉じ、止まった画面に戻ったことを確かめてから続行の文を打つ(推奨)**。人が「続けて」と言うだけで続く。押す直前に画面が変わると、別の画面に Esc が届く。手番の途中なら中断になり、自動の待ちなら取り消しになる。照合を 4 つの条件に限り、ロックの下で読み直した直後に 1 回だけ押して、その幅を小さくする
- b. 何も押さず、利用上限の選択画面で止まっていることを理由に出す。誤って押すことはない。人が座席ごとに pane を開いて Esc を押し、もう一度 resume を頼む必要がある
- c. 読むこともせず、記録だけ残す。今と同じく「herdr が blocked」と出て、見張りも利用上限と知らせない

案 b でも c でもない理由は、この機能の目的が「止まった座席が resume で続くこと」で、週の上限では a でないとそうならないため。S1〜S3 は、どの案でも変わらない。案 b なら S4 の照合と理由の文だけを作り、案 c なら S4 と、S3 の選択画面の形を外す。

2027-01-01 に案 a に決まった(初めの計画の承認による)。

### 決めたこと

- Esc のあとの待ちを、初めの 5 秒から 10 秒に延ばす(S7)。S6 の測定では、背景のコマンドを残した `busy` の座席で、Esc から文を打つまで 3.5〜4.9 秒かかり、機械が混んだ 1 回は 5 秒に収まらず `failed` になった(12 回のうち 1 回。もう一度の resume で続いた)。画面が 3 秒変わらないことを求めるので、残りの余裕が小さい。Monitor を張って待つ leader も `busy` と報告されるので、同じ形になる。条件がそろえばすぐ打つので、続けられる座席の待ちは変わらず、`failed` になる座席の待ちだけが長くなる。pane のロックを持つ時間も延びるが、`ralph org send` と resume がロックを待つ 30 秒に収まる- 薄い字の案内は、文の一致でなく色で見分ける。文で見分けると、同じ文を下書きした座席に打ってしまい、文が変わるたびに直すことになる
- 番号キーと Enter は使わない。選択肢の数と並びが画面によって違い、`Upgrade your plan` を選ぶおそれがある
- 利用上限の読み方(S3)は FORK 1 の答えを待たずに入れる。読むだけで、何も押さない
- 計画助言(codex)の指摘を採り、Esc のあとに Claude Code 自身の状態も読み直す条件を S4 と AC6 に入れた。今の resume は一度読んだ `waiting` を保つので、読み直しを決めておかないと、選択画面を閉じただけで止まるか、打たない条件を迂回する実装になる。助言は Esc のあとの `busy` でも打たないことを求めたが、そこは今の `busy` の規則に合わせた。Monitor を残して手番を終えた leader は、止まっていても `busy` と報告され、一律に打たないと leader だけが続かない
- consult の判定は「直してから進める」だった。指摘を受けて、解除が近い上限でも画面を採り直し、選択画面が 24 時間より先のときだけ開くことを確かめた

## Acceptance criteria

- [x] AC1: 2 つの版の API エラーの画面(空行あり、空行なし、ツールのあと、529)を「止まった」と判定し、偽の herdr を使った `ralph org resume` が続行の文を打って Enter を 1 回押す。pane のフォーカスの有無によらない
- [x] AC2: 次のどの画面にも resume は何も打たない。下書き(日本語、`/` で始まる、案内と同じ文、案内と同じ文でカーソルが先頭、1 文字でカーソルが先頭)、貼り付けの印、色の読みの失敗、2 回の読みのあいだの変化。ロックの前は案内でロックの下では下書き、という変化も含む
- [x] AC3: 前の版の画面の fixture と、それを使う今のテストの期待値を 1 つも変えずに、全部が通る
- [x] AC4: 新しい再試行の行(通信断、週の上限、5 時間の上限)を resume は「待ち中」と出し、`send` は打たない。上限の行は `UsageLimitScreen` が利用上限と読み、通信断の行は読まない。返事の文に `retrying in` があるだけの画面では、`send` の判定が変わらない
- [x] AC5: 利用上限の選択画面(選択肢が 2 つと 3 つ)を `UsageLimitScreen` が利用上限と読み、見張りが `usage_limited` に数える。フォルダの信頼、hook の確認、許可の確認の画面は、今の判定のまま
- [x] AC6: resume が S4 の手順のとおりに動く。Esc は 1 回で、閉じたことを確かめられなければ文を打たない。ロックの下で画面が変われば Esc も押さない。Esc のあとの Claude Code 自身の状態が `idle`、`busy`(画面が同じ、違う)、`waiting` のまま、別の確認待ち、読めない、初めから読めない、のそれぞれをテストが固定する
- [x] AC7: 分離した herdr の実機で次を確かめ、`docs/evidence/` に記録する
  - 通信断で止まった座席が `ralph org resume` で続き、作業を終える。本物の API につなぎ、途中のプロキシを止めて起こす
  - 利用上限の選択画面で止まった座席に、選択画面を閉じて続行の文が届く。偽の API サーバーで起こす。背景のコマンドを残した座席でも確かめ、Esc の前後の Claude Code 自身の状態を記録する
  - 下書きがある座席と、自動の待ちの座席には何も打たない
  - 本物の利用上限を見られなければ、確かめられなかったと書く
- [x] AC8: 仕様、skill、rule、README、help が新しい動きを言い、写しがそろう

## Implementation outline

1. S1 `∷` の行と再試行の行(AC1 の判定、AC3、AC4) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
2. S2 薄い字の案内と resume の読み(AC1、AC2) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
3. S3 `UsageLimitScreen` の 2 つの形と選択画面の照合(AC4、AC5) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
4. S4 resume が選択画面を閉じる(AC6) — verify: `test -z "$(gofmt -l internal/org internal/cli)" && go vet ./internal/org/ ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test -run Resume ./internal/cli/`
5. S5 文書と写し(AC8) — verify: `./scripts/check-sync.sh && ./scripts/check-skill-sync.sh && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test -run 'Skill|Prompt|Messaging' ./internal/org/`
6. S6 実機の確かめと記録(AC7) — verify: `test -s docs/evidence/claude-error-screens-live-2027-01-01.md && go build ./...`
7. S7 Esc のあとの待ちを 10 秒にし、秒数をそろえて測り直す(AC6、AC7、AC8) — verify: `test -z "$(gofmt -l internal/org internal/cli)" && go vet ./internal/org/ ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test -run 'Resume|LimitMenu|Skill|Prompt' ./internal/org/ ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./scripts/check-sync.sh && ./scripts/check-skill-sync.sh`

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`
- Spec compliance criteria to confirm: AC1〜AC8。既存の fixture と期待値に変更がないことを `git diff origin/main -- internal/org/testdata` と既存のテストの差分で見る
- Documentation drift to check: 2 つの仕様、`/director` と `/org` の skill、`agent-messaging.md`、README、help。「選択の画面には打たない」と書いた文が、例外を言っているか
- Evidence to capture: S6 の記録

## Test plan

- Unit tests: 採った画面の fixture ごとの判定(API エラー、再試行、選択画面、取り消し、引用)。色の読み(反転と薄い字の組、下書きの 7 通り、色の指定の中の 2 と 7)
- Integration tests: 偽の herdr で resume を通す。案内、下書き、ロックの下の変化、選択画面を閉じる、閉じない、Esc の失敗、herdr が `blocked` のまま、Esc のあとの herdr・画面・Claude Code 自身の状態の組、`--dry-run`。見張りが選択画面の座席を `usage_limited` に数える
- Regression tests: 今の resume、send、見張り、status --live のテストを期待値を変えずに通す
- Edge cases: 画面の幅で案内が 2 行に割れる、選択肢が折り返す、選択画面の上が利用上限でない、codex の座席、headless の director、ansi を読めない herdr の client
- Evidence to capture: テストの出力。新しい条件を 1 つ外すとテストが落ちることの確かめ

## Risks and mitigations

- 読みと Esc のあいだに画面が変わる: ロックの下で読み直した直後に 1 回だけ押す。pane のロックは人の打鍵を止めないので、幅は 0 にならない。Esc のあとで止まった画面に戻らなければ、文を打たずに知らせる
- Esc のあとの 10 秒のあいだ、headless の director の pane のロックが空かない: push の起こしがロックを待つのは 10 秒なので、1 回あきらめることがある。起こしは 5 分あけてやり直され、受信箱の件は残る。待ちが上限まで延びるのは `failed` になるときだけである
- Claude Code が記号や文をまた変える: 知らない画面として打たない側になる。文と印の表には版と記録を書く
- `send` が、フォーカスのある pane の候補を候補と読むようになる: 打つのは、残りの条件(Claude Code の状態、herdr の状態、3 回同じ画面)をすべて満たすときだけで、そこは変えない
- 本物の上限の画面が偽の 429 の画面と違う: 打たない側になる。見られなければ PR に未確認と書く
- 実機の確かめが週の利用上限に当たって最後まで進まない: 短い作業と軽いモデルで行う。進まなければ、確かめたところまでを記録する

## Rollout or rollback notes

- 設定は増やさない。新しい binary で有効になる。見張りは、入れ替えたあとに立て直すと新しい読み方になる。座席の立て直しは要らない
- revert すると今の判定に戻る。S1〜S4 はそれぞれ単独で戻せる順に積む。途中で止めても、S1 と S2 まで入っていれば API エラーの座席は続けられる
- リリースノートの項目: 新しい Claude Code の API エラーの画面で resume が続けること、利用上限の選択画面を resume が Esc で閉じること、見張りがその画面を `usage_limited` に数えること

## Open questions

- なし(FORK 1 は案 a に決定)

## Progress checklist

- [x] Plan reviewed — 計画助言: codex(gpt-6-astra、xhigh)。MEDIUM 1 件を採り、Esc のあとの Claude Code 自身の状態の読み直しを S4 と AC6 に入れた
- [x] Plan approved
- [x] Branch created
- [x] Implementation started
- [x] Review artifact created
- [x] Verification artifact created
- [ ] Test artifact created
- [ ] PR created
