# watch-stall

- Status: Approved
- Approved: 2027-01-02 sha256:a0628d5f443b
- Owner: Claude Code
- Date: 2027-01-01
- Related request: issue #390(分割計画 flow-improve-2 の機能 watch-stall)
- Related issue: 390(PR の本文に `Closes #390` を書く)
- Type: fix
- Branch: fix/watch-stall

## Objective

leader が考えているか待っているだけのときに、停滞(stall)の件が届かないようにする。本当に止まった leader の通知は、今と同じ条件で届ける。

2026-12-31 の 9 件の理由は `docs/evidence/watch-leader-stall-causes-2027-01-01.md` にまとめた。見張りが数える 15 分は「台帳で leader 宛ての event が最後に付いてから」だけで、画面の側は約 30 秒前との比較だった。そのため、手番の途中の leader(4 件)、自分が頼んだ相談を待つ leader(1 件)、TASK の結果を待って手番を終えた leader(4 件)が、どれも止まったと読まれた。

直したあとの leader の stall は、次の表で決まる。上の行から順に当てる。

| leader の様子 | 通知するとき |
| --- | --- |
| 画面が利用上限で止まっている | 今のまま(org の条件 `usage_limited`) |
| 画面が API のエラーで止まっている | 今と同じ早さ。待っているとは見ない |
| 手番の途中 | 同じ手番が 30 分(`leader_turn_minutes`)を超えたとき |
| 手番を終え、TASK の結果か、上げた件の返事を待っている | 通知しない。相手の座席が利用上限で止まっていれば、その結果は待っていないと見る(D5) |
| 手番を終え、待っているものがない | 最後に動いてから 15 分(`stall_minutes`)たったとき |

## タスクの受け入れ条件

分割計画の原文。

- 2026-12-31 の 9 件が出た理由を、台帳の記録から説明している
- 手番の途中の leader には、30 分までは stall の件を出さない。超えたら出す
- ほかの座席の結果を待って手番を終えた leader には、stall の件を出さない
- プロセスが終わった、API のエラーで止まった、結果を待っている TASK がないのに入力待ちのまま動かない、のどれでも、今と同じ条件で通知が届く
- 結果を待っている相手の座席のほうが止まったときは、その座席の通知(liveness、result_missing、stall)が今と同じように届く
- 閉じた件と同じ状態が 30 分続いたら、新しい件が出る。30 分の前には出ない
- 設定の説明、仕様、`/director` と `/org` のスキルが、実際の動きと合っている

人が決めたこと(原文):

- 手番の途中の leader には通知しない。ただし、手番が 30 分続いたら通知する。この時間は `ralph.toml` で変えられる
- 停滞の件を閉じたあとも同じ状態が 30 分続いたら、新しい件として通知する

進め方の決まり(原文):

- TASK の結果がまだ届いていない座席があれば、leader は待っていると見る。その座席が裏のコマンドの終わりを待って手番を終えていても同じにする
- leader の画面が API のエラーで止まったと読めるときは、待っていると見ず、今と同じ早さで通知する
- `claude agents --json` の `busy` だけで「動いている」と決めない。背景の処理だけが残った座席も `busy` になる
- codex の座席でも働くようにする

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

### 1. leader の様子を読む

見張りの状態ファイル `watch-status-<org_id>.json` の座席の記録に、leader の 2 つの時刻を足す。どちらも空なら書かないので、前の版のファイルも読める。

- 手番の始まり: `herdr agent get` の `agent_status` が `working` で、`state_change_seq` が前の周期と同じあいだを 1 つの手番と数え、最初の周期の時刻を覚える。`working` でなくなれば消し、`state_change_seq` が変われば数え直す。この番号は claude でも codex でも状態が変わるたびに増えるので、手番の途中に文が変わらない codex でも働く。番号のない返事では `working` が続いたことだけで数える
- 最後に動いた時刻: `agent get` の文が前の周期と違った最後の周期の時刻

画面は、時間の条件のどちらかが成り立った周期にだけ 1 回読む。今の利用上限の読みと同じ 1 回を使い、読んだ文から利用上限、API のエラー、手番の終わりを見分ける。読み方は `ralph org resume` と同じ `readSeatScreen` にする。claude の入力欄に文字があるときだけ、その 1 回の中で色付きの読みが 1 回増える(API のエラーで止まった画面の薄い案内を、下書きと見分けるため)。

### 2. leader の stall を決める

Objective の表の順で決め、理由を `CAUSE` として持つ。

- `stopped_on_error`: `ClassifyResumeScreen` が `stopped` か `enter_only`。時間の条件は今のまま(文が前の周期と同じで、最後の event から `stall_minutes`)。ほかの座席が動いている、片付いていない件がある、結果を待っている TASK がある、のどの除外も当てない
- `long_turn`: herdr が `working` で、画面が手番の終わり(`idle`)とも選択画面(`choice`)とも読めない。画面が読めないときも herdr を信じる。同じ手番が `leader_turn_minutes` を超えたときだけ立てる。文が変わり続けていても立てる。ほかの座席が動いていても、片付いていない件があっても立てる。例外は D1
- `idle`: 上のどれでもない。時計は、台帳の leader 宛ての最後の event、最後に動いた時刻、座席から leader への最後の行(agmsg の履歴)のうち、いちばん遅いものから数える。`stall_minutes` を過ぎ、今の 2 つの除外(ほかの座席が動いている、leader が上げた件が片付いていない)にも、下の 3 の除外にも当たらなければ立てる

`claude agents --json` は見張りに入れない。

leader の stall の ALERT と、受信箱の件の本文に、`CAUSE: <stopped_on_error|long_turn|idle>` の見出しを足す。本文の文も理由ごとに変え、`long_turn` では「止まった」と言わず、手番が何分続いているかを書く。

### 3. 結果を待っている TASK

leader 以外の座席が次をすべて満たすとき、leader はその結果を待っていると見る。

- 台帳で active で、この周期の `agent get` が通った(プロセスが終わった座席は数えない)
- 今の命で受けた最後の TASK があり、あとに STOP がない(`seatLastTask`)
- その TASK の RESULT も REVIEW も、座席の agmsg の履歴にない
- 座席が QUESTION か BLOCKED を送って leader の答えを待っているのではない
- この周期に、画面が利用上限で止まったと読まれた座席(`usage_limited` に入る座席)ではない(D5)

`result_missing` と同じ読み(`seatLinesToLeader`、`ResultSeen`、`ResultOutOfReach`、送信の 10 秒のずれ)を使い、判定を写さない。履歴は、leader の stall がほかの条件で立つときにだけ、1 周期に座席ごとに 1 回まで読む。履歴が読めないか遡れないときは、待っているとは見ない(通知する)。

### 4. 閉じたあとの通知

30 分は定数にする。

- leader の stall: 同じ条件の最後の件が resolve されてから 30 分は、同じ状態なら新しい ALERT も件も出さない。条件がいったん下りて立ったときも同じ。30 分を過ぎて条件が成り立っていれば、立ったままでも新しい件を出す
- 同じ状態とは、`CAUSE` が閉じた件と同じで、resolve のあとに、leader 宛ての event も、org の `sent` も、座席から leader への行もないこと。`stopped_on_error` では、resolve のあとに leader が動いていないことも加える(続けたあとにまた止まったら、30 分を待たずに出す)。閉じた件に `CAUSE` がない(前の版の件)ときと、受信箱が読めないときは、同じ状態とは見ない
- ほかの座席の stall と `result_missing`: 条件が立ったままで、最後の ALERT の時刻と、その件の resolve の時刻の遅いほうから 30 分たったら、もう 1 度 ALERT を leader に送る。ALERT が leader の返事待ちのあいだと、件が open か acked のあいだは送らない。条件が下りて立ったときは今のまま(抑えない)。leader が結果を待っていないと分かっている座席には送り直さない。今の命で TASK を受けていない座席、最後の TASK のあとに STOP を受けた座席、最後の TASK の RESULT か REVIEW が届いた座席の 3 つ。どれか分からないとき(履歴が読めない、遡れない、TASK_ID が読めない)は送り直す
- leader の stall の件が open か acked のあいだに、違う理由で立ったら、`recurred` の note に今の理由を書く
- leader の返事: ほかの座席の ALERT に対し、leader が見張りの名前(`watchdog`)宛てに agmsg で送った行が ALERT の時刻よりあとにあれば、leader が動いたとみなし、件にしない。今の判定(チーム全体の直近 20 行にある leader の行の数)は、古い行が押し出されると増えないので、時刻で見る判定を足す。leader の雛形に、画面を読んで待つと決めたら `watchdog` に 1 行返すことを書く。返したあとも座席が止まったままなら、上の 30 分の再通知が届く
- liveness、scope_change、usage_limited は変えない

### 5. 設定

`[org.watchdog].leader_turn_minutes` を足す。既定は 30、1 以上。`stall_minutes` の説明を、実際の数え方に合わせて書き直す。

### 6. 文書

`ralph org watch --help`、`templates/base/ralph.toml`、`.claude/rules/ralph/agent-messaging.md`、`/org` と `/director` のスキル、`docs/quality/quality-gates.md`、`docs/specs/2026-08-01-org-runtime.md`(改訂の節を足す。本文は書き換えない)、README、leader の役割の雛形(座席の ALERT がもう 1 度届いたときと、待つと決めたときの `watchdog` への返事)、`docs/tech-debt/README.md` の関係する 2 行。写しもそろえる。

## Non-goals

- leader 以外の座席の stall、liveness、`result_missing` が最初に立つ条件は変えない
- 裏で走らせた Bash だけを待つ leader を見分けること。herdr は `done` と報告し、画面の規則も要る。この場面は `idle` の 15 分のあとに通知する
- 座席を自動で再開すること
- `claude agents --json` を見張りで読むこと

## Assumptions

- herdr 0.7.5 の `agent get` は `agent_status` と `state_change_seq` を返し、番号は状態が変わるたびに増える(claude と codex で確認済み。`docs/evidence/org-send-screen-probe-2026-11-12.md` の 3 節)
- claude の leader は、役割の指示のとおり、座席を待つときは手番を終える。手番の中で座席を待つのは、Monitor のない codex の leader だけ

## Affected areas

- `internal/config/config.go`、`internal/config/defaults_sync_test.go`、設定のテスト、`templates/base/ralph.toml`
- `internal/org/watch.go`、`watch_recurrence.go`、`watch_result_missing.go`、`watch_usage_limit.go`、leader の stall の新しいファイル(例 `watch_leader_stall.go`)、それぞれのテスト、`internal/org/prompts/leader.md`
- `internal/cli/org_watch.go` の help とそのテスト
- Scope 6 の文書と写し、`docs/evidence/`

## Visual review

`.harness/state/plan-visual/watch-stall.html`(git が無視する場所)。結果は承認の QUESTION に書く。

## Design decisions

Critical forks: None

コード、決まり、標本のどれかで決まったか、あとから小さく直せるので、人に選んでもらう分かれ目はない。次の 5 つは、受け入れ条件の読み方に関わるので、承認のときに見てもらう。

- D1 長い手番と結果待ちが重なったとき。claude の leader は、結果の届いていない TASK があっても、手番が 30 分を超えたら通知する。codex の leader だけは、結果の届いていない TASK があるあいだ通知しない。codex は手番の中で座席を待つので、通知すると長い TASK のたびに誤報になる。claude を同じにしないのは、手番の途中の claude では `agent get` の文が変わり続け、見張りが「leader が動いた」と読んで座席の ALERT を消すためで、固まった leader を知らせる道がなくなる。codex では文が変わらないので、座席の ALERT が `deadman_minutes` のあとに件になる。director の DECISION が届いて消えたときは、D3 の再通知が道になる。結果が届いたあとの codex の leader は、手番の始まりと、座席から leader への最後の行の遅いほうから `leader_turn_minutes` を数える(2027-01-02 に足した)。手番の始まりから数えると、30 分を超えた TASK の結果が届いた次の周期に必ず件が出て、避けたい誤報が待ちの終わりに移るだけになる。このため、結果を受け取った直後に固まった codex の leader の通知は、結果が届いてから 30 分後になる。履歴が読めないときは手番の始まりから数える
- D2 入力待ちの時計の起点。今は、15 分より長い手番を終えた leader に、終えて約 30 秒で件が出る。最後に動いてから 15 分を数えるように直すので、この場面の通知は最大 15 分遅くなる。今の設定の説明(台帳と画面のどちらも 15 分変わらない)と同じ動きになる。API のエラーで止まった leader は、今の時計のままにする
- D3 ほかの座席の再通知。leader が結果を待つあいだ黙るので、座席の ALERT が一度消えると、どこからも通知が出なくなる。今は leader の stall がその代わりをしていた。座席の条件が続いていれば 30 分ごとに leader に ALERT を送り直し、この穴をふさぐ。leader が結果を待っていない座席では穴ができないので、送り直さない(2027-01-02 に狭めた)。狭める前は、TASK 待ちの reviewer の ALERT が 180 分で 1 回から 6 回に増え、そのたびに leader の手番と調べ役が起動した。抑える側(30 分の前には出さない)は leader の stall だけにする。ほかの座席は ALERT で起こされないので、条件が下りて立つのは実際に動いた印で、抑えると今は届く通知が届かなくなる
- D4 判定が分からないときは、通知する向きにする。履歴が読めない、受信箱が読めない、閉じた件の理由が分からない、のどれでも待っているとも同じ状態とも見ない。例外は画面が読めない `working` の leader で、手番の途中と見る(30 分で区切られる)
- D5 利用上限で止まった座席(2027-01-02 に足した)。「TASK の結果がまだ届いていない座席があれば待っていると見る」という決まりから、利用上限で止まった座席だけを外す。その座席には stall も `result_missing` も立たず、`usage_limited` は同じ座席のままなら出し直されない。待っていると見ると、`usage_limited` の件を閉じたあと、止まったままの org から何も届かなくなる。外すと、`usage_limited` の件と並んで leader の stall の件も 1 つ出る。これは今の動きと同じ。codex の leader の `long_turn` の例外でも、同じように外す

計画助言(codex、2027-01-01)の所見は 1 件(MEDIUM)で、反映した。codex の leader は、座席の画面を読んで待つと決めても、台帳にも `agent get` にも跡が残らない。そのため、正常な gate を待つあいだも ALERT が `deadman_minutes` のあとに件になり、D3 の再通知で繰り返す、という指摘だった。Scope 4 の「leader の返事」を足し、返した leader は件にせず、返せない leader は件にする。AC10 に両方のテストを足した。

既知の限界:

- 背景の subagent だけが残った leader は、herdr が `working` のまま同じ番号を返すので、前の手番の続きに数える。subagent を挟んで続く手番も 1 つに数え、合わせて 30 分を超えると通知する
- herdr が手番の終わりを取りこぼし(issue #308)、画面の判定も `unknown` のときは、手番の途中と見るので、通知が 15 分から 30 分に延びる
- codex が通信の回復を待っている(`Reconnecting...`)leader も、手番の途中と見るので 30 分になる
- leader が待つものなしに入力待ちで、Monitor の張り直し(25 分ごと)で動くと、`idle` の時計はそこから数え直す。閉じた件から 30 分のあとの通知は、最大で 15 分遅れる
- 座席が 15 分より短い間隔で動き続け、RESULT を送らないと、座席にも leader にも通知が出ない。結果を待つ時間に上限は置かない。置くと、長い TASK のたびに誤報が出る。今は leader の stall の件が出ていた場面で、実際の org で見た例はない
- herdr が `working` のままで画面が選択画面か手番の終わりの leader は、`agent get` の文が変わり続けるあいだ、どの理由でも立たない(今と同じ)
- codex の leader が利用上限のほかの API のエラーで止まると、codex の停止の文の表にその文がないので、`stopped_on_error` にならない。結果を待っている TASK があるあいだは leader の通知が出ず、座席の `result_missing` が先に届く
- `deadman_minutes` が 1 未満だと、座席の ALERT は件にならず、leader の返事待ちのまま送り直しもされない。結果を待つ leader とその座席が両方止まると、どこからも件が出ない

## Acceptance criteria

- [ ] AC1 `docs/evidence/watch-leader-stall-causes-2027-01-01.md` が、9 件それぞれの ALERT の時刻、最後の event、そのときの leader の様子と、共通の原因を書いている。9 件の様子を表に並べたテストがあり、どの件も、直したあとの見張りでは記録の時刻に stall を立てない
- [ ] AC2 手番の途中の leader(`working` で同じ `state_change_seq`)に、`leader_turn_minutes` までは ALERT も件も出ず、超えた周期に `CAUSE: long_turn` の件が 1 つ出る。`agent get` の文が変わり続ける claude の画面でも、変わらない codex の画面でも同じになる。番号が変わると数え直す
- [ ] AC3 leader の手番が 30 分を超え、結果の届いていない TASK があるとき、claude の leader では件が出て、codex の leader では出ない。結果が届いたあとの codex の leader には、届いた時刻から `leader_turn_minutes` までは件が出ず、超えた周期に `CAUSE: long_turn` の件が出る。claude の leader は、結果が届いても手番の始まりから数える。座席の履歴が読めないときは、codex の leader も手番の始まりから数える
- [ ] AC4 手番を終えた leader に、結果の届いていない TASK を持つ座席があるあいだ、stall の件が出ない(AC5 の場合を除く)。その座席が手番を終えて待っていても同じ。RESULT か REVIEW が届いたあとは、届いた時刻から `stall_minutes` を過ぎるまで出ない
- [ ] AC5 次のどれでも、leader が待っているとは見ず、通知が届く。座席の `agent get` が失敗した、履歴が読めない、履歴が遡れない、座席が QUESTION か BLOCKED で leader の答えを待っている、TASK のあとに STOP が送られた、座席の画面が利用上限で止まっている。最後の場合は、`usage_limited` の件を resolve したあとも座席が止まったままなら、leader の stall の件が届くことと、codex の leader の長い手番にも件が出ることを確かめる
- [ ] AC6 API のエラーで止まった画面の leader に、結果を待っている TASK、動いている座席、片付いていない件のどれがあっても、今の時間の条件で `CAUSE: stopped_on_error` の件が出る
- [ ] AC7 leader のプロセスが終わったときの liveness の件が、今と同じ周期に出る。待っているものがない入力待ちの leader には、最後に動いてから `stall_minutes` を過ぎた周期に `CAUSE: idle` の件が出る
- [ ] AC8 leader 以外の座席の liveness、stall、`result_missing` が最初に立つ条件を確かめる今のテストが、期待値を変えずに通る
- [ ] AC9 leader の stall の件を resolve したあと、同じ状態が続くと、30 分の前には、条件が下りて立っても新しい件が出ず、30 分を過ぎた周期に新しい件が 1 つ出る。理由が違うとき、resolve のあとに DECISION や座席の行があったとき、続けたあとに API のエラーでまた止まったときは、この 30 分で抑えない
- [ ] AC10 leader 以外の座席の stall と `result_missing` が立ったまま、最後の ALERT と件の resolve の遅いほうから 30 分たつと、ALERT がもう 1 度 leader に届く。返事待ちのあいだと、件が open か acked のあいだは届かない。leader が動いて ALERT が消えた場合も、件が resolve された場合も通す。TASK を受けていない座席、TASK のあとに STOP を受けた座席、最後の TASK の結果が届いた座席には、最初の ALERT だけが届き、30 分たっても送り直されない。履歴が読めないときは送り直される。`agent get` の文が変わらない codex の leader で、座席の ALERT ごとに `watchdog` へ 1 行返すと、`deadman_minutes` を過ぎても件にならず、再通知も同じになる。返さなければ件になる。履歴が 20 行を超えていても同じ
- [ ] AC11 `leader_turn_minutes` は、省けば 30、`ralph.toml` で変えられ、0 以下は読み込みで断られる。ひな形の値と既定値のそろいをテストが確かめる
- [ ] AC12 分離した herdr の実機で、短くした設定の見張りを動かし、手番の途中の leader に `leader_turn_minutes` の前は件が出ず、超えると出ることを、claude と codex の leader で確かめて記録している。確かめられない CLI があれば、その理由を記録している
- [ ] AC13 Scope 6 の文書と help が、上の動き(5 つの行の表、`CAUSE`、30 分の決まり、`leader_turn_minutes`)と合い、写しがそろっている

## Implementation outline

既存の leader の stall のテストは、`agent get` の文が変わらなければ 2 周期目で立つことを前提にしている。D2 で起点が変わるので、時計の進め方だけを直し、立つ・立たないの意図は変えない。変えたテストの名前と理由は RESULT に書く。

1. S1 設定 `leader_turn_minutes` とその説明(AC11) — verify: `test -z "$(gofmt -l internal/config)" && go vet ./internal/config/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/config/`
2. S2 手番と静止の時計、画面の 1 回の読み、`CAUSE` と本文(AC2、AC6、AC7、AC1 の手番の途中の 4 件と相談待ちの 1 件) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
3. S3 結果を待っている TASK と codex の例外(AC3、AC4、AC5、AC1 の結果待ちの 4 件) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
   - S3b 結果が届いたあとの codex の手番の時計(AC3 の後半、D1)。S4 のあとに別のコミットにする — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
4. S4 閉じたあとの 30 分、ほかの座席の再通知、leader の返事(AC8、AC9、AC10) — verify: `test -z "$(gofmt -l internal/org)" && go vet ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/`
   - S4b 利用上限の座席を待ちに数えないこと(AC5、D5)と、再通知の狭め(AC10、D3)。S5 と S3b のあとに別のコミットにし、S5 で書いた文のうち、この 2 つに関わる文も同じコミットで直す — verify: `test -z "$(gofmt -l internal/cli internal/org)" && go vet ./internal/cli/ ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test -run 'Watch|Skill|Prompt|Messaging' ./internal/cli/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./scripts/check-sync.sh && ./scripts/check-skill-sync.sh`
5. S5 help、雛形、文書と写し(AC13) — verify: `test -z "$(gofmt -l internal/cli internal/org)" && go vet ./internal/cli/ ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test -run 'Watch|Skill|Prompt|Messaging' ./internal/cli/ ./internal/org/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && ./scripts/check-sync.sh && ./scripts/check-skill-sync.sh`
6. S6 実機の確かめと記録(AC12) — verify: `test -s docs/evidence/watch-leader-stall-live-2027-01-01.md && go build ./...`

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`
- Spec compliance criteria to confirm: AC1〜AC13。AC8 は、leader 以外の座席のテストの期待値が変わっていないことを `git diff origin/main -- internal/org/*_test.go` で見る
- Documentation drift to check: 「leader の stall を立てないのは 2 つの場合だけ」「閉じたあとに立てば新しい件」「stall_minutes は両方が変わらない時間」と書いた文が、新しい動きと合っているか。`grep -rn 'stall'` で README、AGENTS.md、スキル、rule、仕様、quality-gates、help を見る
- Evidence to capture: 9 件の記録、S6 の記録

## Test plan

- Unit tests: 手番の時計(番号が同じ、変わる、ない、見張りの立て直しをまたぐ、JSON でない返事)、静止の時計、`CAUSE` の決まる順、結果待ちの判定、同じ状態の判定
- Integration tests: 偽の herdr・agmsg・受信箱で `evaluateCycle` を周期ごとに進める。claude と codex の実際の画面の fixture を使う。9 件の様子の表。閉じたあとの 29 分と 31 分。Monitor で 25 分ごとに動く leader。座席の ALERT が leader の返事で消えたあとの再通知。座席が利用上限で止まったまま `usage_limited` の件を resolve し、leader が 25 分ごとに動く 300 分の筋書き(途中で座席の文が 1 度変わる周期も入れる)
- Regression tests: 今の stall、liveness、`result_missing`、`usage_limited`、受信箱、deadman のテスト。変えるのは leader の時計の進め方だけ
- Edge cases: RESULT が届いた直後の周期、TASK の前の版の件(`CAUSE` なし)、前の版の状態ファイル、herdr が `working` のままで画面が手番の終わり、画面が読めない、選択画面、2 つの座席のうち 1 つだけが結果を送った
- Evidence to capture: テストの出力。条件を 1 つ外すとテストが落ちることの確かめ

## Risks and mitigations

| リスク | 手当て |
| --- | --- |
| 黙る場面が増え、本当に止まった leader を見落とす | 黙るのは「結果の届いていない TASK がある」あいだだけで、その座席の条件が別に通知し、続けば 30 分ごとに送り直す(D3)。続けて通知する条件のない利用上限の座席は、待ちに数えない(D5)。API のエラーと長い手番は待ちの除外を受けない |
| API のエラーの文を引用しただけの leader を、止まったと読む | 判定は `ralph org resume` が使うものと同じで、最後の返事・結果・エラーの行の頭だけを読む。新しい文の表は足さない |
| 長い gate を待つ reviewer の ALERT が 30 分ごとに leader に届く | leader の雛形に、画面を読み、待つと決めたら `watchdog` に 1 行返すと書く。返せば件にならない(Scope 4、AC10)。返せない leader のときだけ件になる |
| 履歴の読みが増え、周期が延びる | leader の stall が立つときだけ読み、1 周期に座席ごとに 1 回。呼び出しは今の 10 秒で打ち切る |
| 手番の途中の判定が herdr の版で変わる | 番号がなければ `working` の続きだけで数える。実機で確かめる(S6) |

## Rollout or rollback notes

- 見張りは起動時のバイナリで動き続けるので、入れ替えたあとに `ralph org watch --stop` と `ralph org watch --all --detach` で立て直す。PR の本文の「リリースノートの項目」に書く
- リリースノートの項目: `leader_turn_minutes`、入力待ちの通知の起点の変化(D2)、`CAUSE` の見出し、ほかの座席の再通知(D3)。`ralph upgrade` は今ある `ralph.toml` に新しいキーを足さない(書かなければ 30)
- 戻すときは PR を revert する。状態ファイルに足した欄は前の版が読み飛ばす
- PR の本文で確かめること: `Closes #390`、日本語、リリースノートの項目

## Open questions

なし

## Progress checklist

- [ ] Plan reviewed
- [ ] Plan approved
- [x] Branch created
- [ ] Implementation started
- [ ] Checks passed (./scripts/run-checks.sh)
- [ ] Review artifact created
- [ ] PR created
