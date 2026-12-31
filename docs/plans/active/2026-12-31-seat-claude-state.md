# seat-claude-state

- Status: Approved
- Approved: 2027-01-01 sha256:677bb51829dd
- Owner: Claude Code
- Date: 2026-12-31
- Related request: issue #386 の段階 1(分割計画 flow-improve の機能 seat-claude-state)
- Related issue: 386(段階 2 が残るので、PR の本文は `Refs #386` と書き、`Closes` を書かない)
- Type: feat
- Branch: feat/seat-claude-state

## Objective

Claude Code の座席の状態を、公式の `claude agents --json` から読む。`ralph org send` と `ralph org resume` は、公式の状態が「人の対応待ち」の座席に文字を打たず、「動いている」座席には画面を確かめてから打つ。`ralph org status --live` は、公式の状態と、どちらの方法で判定したかを出す。公式の状態が読めないときは、今の herdr と画面の判定で動く。

## 全機能の座席に適用する決まり

分割計画 `flow-improve.md` の `## Features` より前の節の写し(原文のまま)。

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

## Scope

- S1 公式の状態の読み取りと、座席との対応付け
  - `claude agents --json` を実行し、`pid`、`sessionId`、`status`、`waitingFor` を読む
  - 座席と行は、`herdr agent get` の `agent_session` の session ID で対応付ける。ID がないか、合う行がちょうど 1 つでなければ、`herdr pane process-info` の前面のプロセスグループの ID を `pid` と比べる。作業ディレクトリは使わない
  - 座席の状態は `idle`、`busy`、`waiting`(と理由)か、「読めない」(と理由)のどれかにする。コマンドがない、失敗した、時間切れ、JSON でない、合う行がない、知らない `status` は、すべて「読めない」とする
- S2 `ralph org send` が、herdr の判定に加えて公式の状態を見る(下の表)
- S3 `ralph org resume` と `ralph org status --live` が公式の状態を見る
- S4 CLI の配線と doctor の検査
  - 座席の一覧は、herdr server の `CLAUDE_CONFIG_DIR` で読む。座席はその環境を継ぐためである。値は既にある `orgHerdrServerClaudeConfigDirReader` で読み、実在を確かめてから渡す(ない場所を渡すと claude がそこにディレクトリを作る)。server に変数がなければ、変数を外して実行する。server の環境が読めなければ、ralph 自身の環境で実行する
  - `ralph doctor` に、`claude agents --json` が使えるかの検査を足す。使えなければ warn で、「send などは herdr と画面の判定で動く」と言う。`[org].driver_pool` に claude がなければ行を出さない
- S5 分離した herdr で実機の通しをし、記録を残す
- S6 文書(仕様の改訂、`/org` と `/director` の skill、README、AGENTS.md)

### send の動き(FORK 1 は案 1 に決定)

画面の確かめは 2 種類ある。どちらも 3 秒あけて 2 回読み、2 回とも条件を満たし、同じ中身のときだけ通る。

- **入力待ち**: 今の `ClassifySendScreen` が `idle` と言う画面。今の意味のまま変えない
- **打てる画面**: 公式が `busy` で herdr が `idle` か `done` の座席だけに使う、新しい判定。次のどちらかで通る
  - 入力待ちの画面
  - `unknown` のうち、理由が `no turn-end line after the last prompt` だけの画面。この理由は、入力欄が空で、動作中の行も、選択の画面も、Enter を求める画面もないと分かったあとにだけ返る。Monitor の知らせに短い手番で答えた座席と、最後に recap の行が出た座席が、この画面になる

「打てる画面」は、`ClassifySendScreen` に次の 2 つを足して判定する。

- 入力欄の文がすべて薄い字(`ESC[2m`)なら、Claude Code が出す入力の候補とみなし、候補を除いた画面で判定する。候補かどうかは、`input box has text` のときだけ、同じ pane を `--format ansi` で読んで決める。その画面から色の情報を除いた中身が、先に読んだ画面と違えば通さない。薄くない文字が 1 つでもあるか、貼り付けの印(`[Pasted text …]`)があれば、人の下書きとみなして通さない
- 最後のかたまりの 1 行目が動作中の記号(`✻` など)で始まり、手番の終わりの行でなく、`…` を含むなら通さない。今の動作中の行の規則は、記号のあとが 1 語のときだけ合うためである

| 公式の状態 | herdr | 動き |
|---|---|---|
| 読めない | どれでも | 今と同じ |
| `idle` | `idle`、`done` | 打つ(今と同じ) |
| `idle` | `working` のまま時間切れ | 入力待ちなら打つ(今と同じ) |
| `busy` | `idle`、`done` | 打てる画面なら打つ(**今は確かめずに打つ**) |
| `busy` | `working` のまま時間切れ | 打たない(**今は入力待ちなら打つ**) |
| `waiting` | どれでも | 打たない(**今は herdr が `idle` か `done` なら打つ**) |

- 打たない座席は、`--timeout-ms` が尽きるまで、3 秒の間隔をあけて herdr の待ちからやり直す。尽きたら何も打たず、何も記録せず、終了コード 1 で終わる。エラーは公式の状態と理由、画面の判定を言う
- 残り時間が「2 回の読みの間隔 + Enter の前の待ち」に足りなければ、画面を確かめずに終わる
- pane のロックを取ったあと、herdr の `idle` か `done` をもう 1 回待ち(今と同じ)、公式の状態をもう 1 回読む。`waiting` になっていたら打たない。`busy` なら画面をもう 1 回読み、打てる画面で、ロックの前の 2 回目と同じ中身でなければ打たない。打たないときはロックを放し、残り時間があれば herdr の待ちからやり直す
- `busy` の座席に打つときの Enter の前と後の確かめは、herdr の判定で打つ今の道より弱くしない
  - Enter の前: 今の画面の道と同じく、入力欄に本文があることを確かめる(herdr の判定で打つ今の道には、この確かめがない)
  - Enter のあと: 今の herdr の確かめ(`working` か `blocked` になる)に加えて、入力欄に本文も貼り付けの印も残っていないときだけ、送信を確かめたとする。そうでなければ `submit_unconfirmed=true` を残す
- `sent` の Details に `claude_state=<状態> ` を足す(公式の状態が読めたときだけ)。今の読み手は、本文の前の `key=value` の語を読み飛ばす
- 公式の状態は、今打たない場面で打つ理由には使わない
- 1 回の send の中で `waiting` か `busy` を読んだあとに「読めない」となっても、今の判定には戻さない。次に公式の状態が読めるまで、最後に読めた状態の行のとおりに扱う(`waiting` なら打たない。`busy` なら打てる画面かを確かめる)。ロックの下で読み直すときも同じ。表の「読めない」の行は、その send で一度も `waiting` と `busy` を読んでいないときのもの

### resume の動き

| 公式の状態 | 画面が `stopped` | 画面が `enter_only` |
|---|---|---|
| 読めない、`idle` | 今と同じ | 今と同じ |
| `waiting` | 打たない(`skipped`) | 今と同じ |
| `busy` | 3 秒あけて読み直し、同じ画面なら続ける | 同左 |

ロックの前に `waiting` か `busy` を読み、ロックの下で「読めない」となったときも、send と同じく前に読めた状態で扱う。

`busy` を一律に断らないのは、Monitor を残したまま API のエラーで止まった leader を続けられるようにするためである。

### status --live の出し方

- 表に `CLAUDE`(公式の状態。読めなければその理由、claude でない座席は `-`)と `JUDGED_BY`(`claude agents` か `screen`)の列を足す。`--json` の `live` には同じ内容のキーを足す
- 公式の状態と herdr の状態か画面が食い違う座席には、何が食い違い、send がどうするかを書いた行を出す。`busy` で herdr が `idle` か `done` の座席では、send と同じ「打てる画面」の判定を使う
- 公式の状態の読み取りが配線されていない `org.Org` では、列もキーも足さない。予約の外にある `internal/cli/org_status_live_test.go` が今の表と JSON を固定していて、そのテストは変えられないため

## Non-goals

- 送信の方法を変えること。画面を読むコードを消すこと
- 見張り(`ralph org watch`)の stall、result_missing、usage_limited の条件を変えること。`busy` は、終わらないコマンドを残した座席にも出るので、stall を抑える根拠にならない
- director の push の wake と、headless の director の生死の確かめ
- `$CLAUDE_CONFIG_DIR/sessions/<pid>.json` を読むこと。手番の途中と背景のコマンドだけの状態を区別していたが、公式の文書にないファイルである
- Claude Code 2.1.357 の API のエラーの画面(`∷ API Error: …` と入力欄の `Send a message to try again`)を `resume` が読めるようにすること。承認の QUESTION で人に知らせ、別の issue にするかを聞く
- codex の座席(段階 2 の機能 codex-app-server)

## Assumptions

- 実機の確認は `docs/evidence/claude-agents-state-probe-2026-12-31.md` にある。Claude Code 2.1.357、herdr 0.7.5、macOS で見た結果で、ほかの版は確かめていない
- 座席の pane は herdr server の環境を継ぐので、座席の `CLAUDE_CONFIG_DIR` は server のものと同じである。pane の shell の設定が別の値にしている座席は、合う行が見つからず、今の判定で動く

## Affected areas

- `internal/org/driver/`: `claude agents --json` の実行と読み取り(新しいファイル)、`herdr pane process-info`
- `internal/org/`: 座席の公式の状態(新しいファイル)、`spawn.go`(`Org` の欄)、`verbs.go`、`send_fallback.go`、`resume.go`、`status_live.go` とそのテスト
- `internal/cli/`: `org.go`、`org_resume.go`、`doctor.go`、`doctor_claude_agents.go`、`doctor_claude_agents_test.go`。予約した新しいファイルはこの 2 つだけなので、配線の関数と、send と status の CLI のテストもここに置く
- `docs/specs/2026-08-01-org-runtime.md`、`/org` と `/director` の skill(4 か所の写し)、`README.md`、`AGENTS.md`、`docs/evidence/`、`docs/tech-debt/README.md`

## Visual review

`.harness/state/plan-visual/seat-claude-state.html`。図は 4 つとも draw.io で描いた。`plan-visual.sh lint` は終了コード 0。各図とページ全体の画像を見て、図 2 のラベルの重なりを直した。FORK 1 の決定に合わせて描き直し、同じ確かめをした

## Design decisions

### FORK 1: 公式の状態が `busy` の座席に、いつ打つか

`busy` は手番の途中だけでなく、手番が終わって Monitor か `run_in_background` のコマンドが残っている座席にも出る。Claude Code の leader は Monitor を張って手番を終えるので、待っているあいだは `busy` のままになる。

1. **herdr が `idle` か `done` で、画面が 2 回とも「打てる画面」なら打つ(決定)**。herdr が `working` なら、画面が入力待ちでも打たない。待っている leader に届き、herdr と公式の両方が「動いている」と言う座席には打たない。その代わり、herdr が手番の終わった座席を `working` と言い続ける場面(issue #308)で、Monitor を張った leader には届かなくなる。send はエラーで終わり、送り直せる
2. 画面が 2 回とも入力待ちなら、herdr が `working` でも打つ。issue #308 の予備が今のまま残る。その代わり、公式と herdr が「動いている」と言う座席にも、画面だけを根拠に打つ
3. `busy` なら常に打たない。規則は最も単純だが、Monitor を張って待つ leader に、承認の DECISION も届かなくなる

2026-12-31 に案 1 に決まった(受信箱の件 e6 への DECISION)。初めの案 1 は、画面が `ClassifySendScreen` の `idle` のときだけ打つとしていた。待っている leader の画面は、手番の終わりの行がなく `unknown` になることが多く、それでは今届いている DECISION が届かなくなる。このため、DECISION のとおり「打てる画面」に広げた。

DECISION は「入力欄に文がある」画面を打たない側に入れている。入力の候補は人の下書きではないので、この計画では入力欄が空の画面と同じに扱う。待っている実際の leader 1 席に、薄い字の候補が出ていた(`docs/evidence/claude-agents-state-probe-2026-12-31.md`)。候補を文とみなすと、その leader に DECISION が届かない。

### 決めたこと

- `waiting` は、理由が何であっても打たない。人が `/config` を開いた座席を herdr は `done` と報告し、今の send はそのダイアログに打ち込む
- 知らない `status` は「読めない」とし、今の判定に戻す。新しい値が増えた日に、すべての send が止まるのを避ける
- `--no-screen-fallback` が切るのは、herdr が `working` のままのときの画面の確かめだけにする。公式が `busy` のときの確かめは残し、help にそう書く
- 拒む側の状態は、読み取りの失敗では解けない(計画助言の指摘 1)。`/config` を開いた座席を herdr は `done` と言い続けるので、失敗のたびに今の判定へ戻すと、開いたままのダイアログに打ち込める
- CLI のテストは、実行環境の本物の `claude` を呼ばない。`main_test.go` は予約の外なので、`doctor_claude_agents_test.go` の `init` で読み取りを外す

## Acceptance criteria

- [ ] AC1: 公式の状態から、claude の座席が動いているか、人の対応待ちか(理由つき)、空いているかを、画面を読まずに得られる。座席と行は session ID か pid で対応付き、同じ作業ディレクトリの 2 つの座席を取り違えない
- [ ] AC2: コマンドがない、終了コードが 0 でない、時間切れ、JSON でない、合う行がない、行が 2 つ以上合う、知らない `status` のどれでも、初めから読めなければ、send、resume、status --live は今と同じ動きをする。1 回の send か resume の中で `waiting` か `busy` を読んだあとに読めなくなったときは、前の状態のまま扱う。herdr がずっと `done` と言い、公式の状態が `waiting` から「読めない」に変わる send が、時間切れまで何も打たず、何も記録しないことをテストが固定する
- [ ] AC3: `ralph org status --live` の表と `--json` が、公式の状態と、判定の方法(`claude agents` か `screen`)を座席ごとに出す。`sent` の Details に `claude_state=` が残る
- [ ] AC4: 「send の動き」の表のすべての組をテストが固定する。公式は 4 通り、herdr は 2 通りで、画面は次の 9 通りとする。入力待ち、手番の終わりの行がないだけの `unknown`(短い手番のあとと、recap のあと)、候補だけがある、下書きがある、選択、動作中、Enter を求める、入力欄がない、最後がプロンプト。同じテストが、今打たない組で新しく打つものがないことを確かめる
- [ ] AC5: `waiting` の座席、`busy` で herdr が `working` の座席、`busy` で「打てる画面」でない座席(下書き、選択、動作中、Enter を求める、入力欄がない、最後がプロンプト、2 回の画面が違う)には、send が何も打たず、何も記録せず、終了コード 1 で終わる。エラーは公式の状態を言う。ロックの下で状態が変わったときも同じ
- [ ] AC6: resume は「resume の動き」の表のとおりに動く
- [ ] AC7: 一覧は herdr server の `CLAUDE_CONFIG_DIR` で読む。値があるとき、変数がないとき、読めないとき、値のディレクトリがないときの 4 つをテストが固定する。ないディレクトリは渡さない
- [ ] AC8: `ralph doctor` が、`claude agents --json` が使えるときは pass、使えないときは warn を 1 行出す。driver_pool に claude がなければ出さない
- [ ] AC9: 分離した herdr の実機で、次を確かめて記録する。Monitor を残した座席に send が届く。画面は 4 通りを確かめる(手番の終わりの行がある、短い手番でその行が出ていない、recap が出ている、入力の候補が出ている)。入力欄に下書きがある座席には何も打たない。`/config` を開いた座席と許可待ちの座席に何も打たない。別の `CLAUDE_CONFIG_DIR` の herdr server の座席の状態が読める。`claude agents` が使えないときに今の判定で送れる
- [ ] AC10: 予約した範囲の文書が新しい動きを言い、写しがそろう。`agent-messaging.md` など予約の外の文書は、直さずに PR の本文の「予約外の文書の follow-up」に書く

## Implementation outline

1. S1 公式の状態の読み取りと対応付け(AC1、AC2 の読み取りの部分) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/... && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/...`
2. S2 `ralph org send`(AC2、AC3 の Details、AC4、AC5) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
3. S3 `ralph org resume` と status --live の org 側(AC2、AC3、AC6) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
4. S4 CLI の配線、表と JSON、help、doctor(AC3、AC7、AC8) — verify: `test -z "$(gofmt -l internal/cli)" && go vet ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/cli/`
5. S5 分離した herdr での実機の通しと記録(AC9) — verify: `test -s docs/evidence/claude-agents-state-live-2026-12-31.md && go build ./...`
6. S6 文書(AC10) — verify: `./scripts/check-sync.sh && ./scripts/check-skill-sync.sh && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/`

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`
- Spec compliance criteria to confirm: AC1〜AC10。`internal/cli/` で予約の外のファイルが変わっていないこと。画面を読むコードが消えていないこと
- Documentation drift to check: 仕様の send・resume・status --live の改訂、`/org` skill の動詞の表、`/director` skill の「答える順」、send・resume・status・doctor の help
- Evidence to capture: S5 の記録、`status --live` の出力の例

## Test plan

- Unit tests: 一覧の JSON の読み取り(空の配列、`sessionId` のない行、知らない `status`、`waitingFor` のない `waiting`、JSON でない出力)、対応付け(session ID、pid、両方なし、2 行が合う)、`CLAUDE_CONFIG_DIR` の 4 つの場合
- Integration tests: 偽の herdr と偽の一覧で、send の表の全組、ロックの下の変化(公式の状態、画面の中身)、Enter の前後の確かめ、`waiting` か `busy` のあとに読めなくなる場合(ロックの前と下)、resume の表、`status --live` の表と JSON、doctor の行
- Regression tests: 一覧の読み取りを外した状態で、今の send、resume、status --live、doctor のテストがすべて通る
- Edge cases: 一覧の呼び出しが返らない、`--timeout-ms` が短い、`--no-screen-fallback` で `busy`、2 回の読みのあいだに画面が変わる、候補が 2 行に折り返す、候補を読んだあとに下書きに変わる、貼り付けの印、記号のあとが 2 語以上の動作中の行、herdr の `agent_session` が古い、codex の座席では一覧を呼ばない
- Evidence to capture: テストの出力、表の条件を 1 つ外すと落ちることの確かめ

## Risks and mitigations

- `claude agents --json` の形が変わる: 読めなければ今の判定に戻る。doctor が warn を出す
- send が遅くなる: 一覧の 1 回は約 0.2 秒で、`busy` の座席では画面の確かめに 3 秒ほど足される。`--timeout-ms` の既定は 30 秒で収まる
- herdr が手番の終わった leader を `working` と言い続けると、send が届かない(FORK 1 の案 1): エラーが公式の状態と herdr の状態を言うので、人が画面を見て判断できる。この場面は実機で再現していない
- 「打てる画面」なのに、本当は手番の途中という場面: 手番の途中に採った自分の画面 30 枚は、すべて動作中と判定された。見つけていないが、ないとも言えない。打つには、herdr の `idle` か `done`、3 回同じ画面、動作中の行がないことがすべて要る。今は herdr の判定だけで打つので、この組で新しく打つ場面はない
- 候補の薄い字は、Claude Code の表示の決まりで、文書にはない: 薄くなくなれば下書きとみなして打たない側になり、send はエラーで終わる
- `enter_only` の画面と、背景のコマンドを残して API のエラーで止まった座席の公式の状態は、実機で見ていない。resume の表のその 2 つは、偽の画面のテストだけで確かめる

## Rollout or rollback notes

- 設定は増やさない。新しい binary で有効になる。動いている座席と見張りを立て直す必要はない
- revert すると今の判定に戻る。台帳に残った `claude_state=` は、前の版の読み手も読み飛ばす
- リリースノートの項目: send が人の対応待ちの座席に打たなくなること、`status --live` の列とキー、doctor の検査

## Open questions

- なし(FORK 1 は案 1 に決定)

## Progress checklist

- [x] Plan reviewed — 計画助言: codex(gpt-6-astra、xhigh)。HIGH 1 件を採って計画に入れた(拒む側の状態を、読み取りの失敗で解かない)
- [ ] Plan approved
- [x] Branch created
- [ ] Implementation started
- [ ] Review artifact created
- [ ] Verification artifact created
- [ ] Test artifact created
- [ ] PR created
