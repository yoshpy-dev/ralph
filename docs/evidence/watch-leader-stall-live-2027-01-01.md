# 長い手番の leader に見張りが出す件の、実機の確かめ(issue #390)

計画 `docs/plans/active/2027-01-01-watch-stall.md` の S6(AC12)の記録。2027-01-02 の 3:04 から 3:22(JST)に、分離した herdr の上で `ralph org watch --all` を動かして確かめた。`ralph` はコミット `30c866e9`(件名 `fix: keep a usage-limited seat from silencing the leader stall`)から build した。

## 結果

- claude の leader が 1 つの手番を 5 分 35 秒続けたとき、`stall_minutes`(1 分)を過ぎても件は出ず、`leader_turn_minutes`(3 分)を超えた周期に `CAUSE: long_turn` の件が 1 つ出た。手番の終わりまで、2 つ目は出なかった。
- 結果の届いていない TASK を持つ座席があるあいだ、手番を終えた leader の stall は 7 分 15 秒のあいだ一度も出なかった。待つものがないときは、手番の終わりから 63 秒で `idle` が出ている。
- leader の名前で `watchdog` に 1 行送ると、座席の ALERT は `deadman_minutes`(2 分)を過ぎても件にならなかった。1 行を送らなかった次の ALERT は、127 秒後に件になった。
- codex の leader は、実機では確かめられなかった。codex がフォルダの信頼と hook の承認を求める画面を出し、どちらも承認しないと決めていたためである。代わりに、実物の codex の画面を使うテストで確かめた(4)。

## 環境

- macOS 26.5.2、herdr 0.7.5、Claude Code 2.1.358、codex-cli 0.179.0。claude の座席のモデルは `haiku`(表示は `Haiku 5.5`)。
- `docs/recipes/isolated-herdr-server.md` のとおり、`/tmp` の下の専用のディレクトリに、herdr の server、使い捨ての git リポジトリ、台帳、agmsg の写し、`osascript` の shim、`ralph` のバイナリを置いた。
- `ralph.toml` は `interval_seconds = 5`、`stall_minutes = 1`、`leader_turn_minutes = 3`、`deadman_minutes = 2`。異常のたびに `claude -p` を呼ぶ watcher は切った(`watcher_enabled = false`)。
- 座席は `ralph org spawn --role probe` で立てた。役割の雛形は渡していない。見張りは、座席の id が `leader` かどうかで leader を見分ける。
- herdr の状態は、`herdr agent get` を約 2 秒ごとに読む観測で残した。ALERT と件の時刻は、台帳の `inbox.jsonl`、見張りの状態のファイル、agmsg の履歴から取った。

## 1. 1 つの手番が続く claude の leader

`ralph org send` で、前面の Bash で 330 秒かかるスクリプト(15 秒ごとに 1 行出す)を 1 回だけ動かすように頼んだ。この org の座席は leader だけで、待つ TASK はない。

| 時刻(JST) | 手番の始まりから | 起きたこと |
| --- | --- | --- |
| 3:06:50 | | herdr が `working`、`state_change_seq` は 10。見張りが覚えた手番の始まりは 3:06:51 |
| 3:08:22 | 1 分 31 秒 | `stall_minutes` を過ぎた。見張りの条件の記録は空で、受信箱のファイルもまだない |
| 3:09:53 | 3 分 2 秒 | ALERT。`CONDITION: stall`、`CAUSE: long_turn` |
| 3:09:55 | 3 分 4 秒 | 受信箱に件 `e1`。`REASON: leader_is_anomaly_subject` |
| 3:12:25 | 5 分 34 秒 | 手番が終わり、herdr が `idle`、`state_change_seq` は 13 |
| 3:13:29 | | 同じ件 `e1` に `recurred`。note は `CAUSE: idle` |

- 手番のあいだ、2 秒ごとの観測では `working` と 10 の組は変わらなかった。`agent get` の返事の文は 159 回変わっている。番号が 10 から 13 に飛んだのは、herdr の server が番号を全座席で通しに振るためで、11 と 12 は同じころに立てた codex の座席(4)に付いていた。
- 件の本文は `one turn of the leader has run for 3 minutes; it may still be working, so read its screen first`。
- 3:13:29 の `idle` は、待つもののない leader が手番を終えたあとの stall である。ALERT の時刻は 3:13:28 で、手番の終わりから 63 秒だった。`e1` がまだ閉じていなかったので、新しい件にはならず、原因だけが書き足された。2 の対照になる。

## 2. 結果の届いていない TASK があるあいだの leader

`e1` を閉じ、座席 `w` を足して TASK `t1` を送った。`w` には、画面に受け取ったと書くだけで RESULT を送らないように頼んだ。leader の pane には何も打っていない。

| 時刻(JST) | 起きたこと |
| --- | --- |
| 3:13:37 | `e1` を ack、resolve |
| 3:13:44 | TASK `t1` を `w` に送った。3 秒後に `w` の手番が終わった |
| 3:14:52 | `w` の `result_missing` の ALERT(`TASK_ID: t1`)が leader に届いた |
| 3:17:27 | TASK `t2` を `w` に送った。3 秒後に `w` の手番が終わった |
| 3:18:30 | `w` の `result_missing` の ALERT(`TASK_ID: t2`) |
| 3:20:59 | 観測の終わり |

3:13:44 から 3:20:59 までの 7 分 15 秒、leader は `idle` のままで、`agent get` の返事も変わらなかった。`stall_minutes` の 7 倍の長さだが、leader の stall は ALERT も件も `recurred` も出ていない。

`e1` を閉じたことで黙っていたのではない。閉じた件と同じ stall を 30 分出さない決まりは、閉じたあとに org の中で送信があると当てはまらず、ここでは `t1` の送信と `w` の HELLO がそのあとにある。

## 3. `watchdog` への 1 行

2 の 2 つの ALERT で、1 行を送る場合と送らない場合を比べた。

| ALERT | leader からの 1 行 | `deadman_minutes` を過ぎたあと |
| --- | --- | --- |
| `t1`(3:14:52) | 3:14:56 に `w の画面を読んだ。待つ` | 3:17:26 に見ると、返事を待つ ALERT の記録は消えていた。件は終わりまで出ていない |
| `t2`(3:18:30) | なし | 3:20:37 に件 `e2`。`REASON: deadman_timeout` |

`t1` の 1 行は、leader の pane の外から、写しの agmsg の `send.sh` を leader の名前で打った。leader に頼むと、そのための `ralph org send` と leader の手番も見張りには leader の活動に見え、1 行で消えたのかを見分けられないためである。見張りは、leader が agmsg に書いた行の数と、`watchdog` 宛ての行の両方を見る。どちらで消えたかは区別していない。

座席から送れることは別に確かめた。3:21:14 に leader に頼むと、Bash で同じ `send.sh` を打ち、終了コード 0 で、3:21:17 に `leader → watchdog` の行が履歴に載った。

## 4. codex の leader

codex の確かめは、次の 2 回とも承認を求める画面で止めた。

1. 使い捨てのリポジトリで、ralph が渡すものと同じフラグの codex を pane で起動した。更新の案内を Esc で飛ばすと、フォルダの信頼の画面(`Trust this folder?`)が出た。承認せず、Ctrl+C で終わらせた。
2. 人がすでに信頼を付けているこのリポジトリの worktree を作業場所にし、台帳、設定、socket、agmsg は専用のものを指定して、`ralph org spawn` で leader を立てた。信頼の画面は出ず、hook の承認の画面(`Hooks need review`、`11 hooks are new or changed.`)が出た。何も選ばずに Ctrl+C を送ったところ、codex は終わらずに先へ進み、頼んだ手番を始めた。すぐに `ralph org disband` で止めた。

2 回目の手番は約 1 秒で止まり、session の記録にコマンドの実行はない。`~/.codex/config.toml` と `~/.codex/hooks.json` の SHA-256、作業場所の HEAD と `git status` は、前後で同じだった。codex-cli 0.179.0 のこの画面は、Ctrl+C では終わらなかった(見たのは 1 回)。

codex の判定は、`go test ./internal/org/` の次のテストで確かめた。実機と同じコードで打ち、どれも通っている。画面は、codex-cli 0.166.0 の pane から採った実物である(`docs/evidence/org-send-screen-probe-2026-11-12.md`)。`agent get` の返事はテストが組み立てたもので、手番のあいだは文が変わらず、状態が変わるたびに `state_change_seq` が増えるという、同じ記録の観測に合わせてある。

| 確かめたこと | テスト |
| --- | --- |
| 返事の文が変わらない手番でも、`leader_turn_minutes` を超えた周期に `long_turn` が 1 つ出る | `TestWatch_LeaderStall_ALongTurnIsRaisedOnceItIsOverItsLimit` の `codex, the reply does not change` |
| TASK の結果を待つあいだは `long_turn` が出ない | `TestWatch_LeaderStall_ALongTurnWithAResultToComeIsRaisedForClaudeOnly` の `codex` |
| 結果が届いたあとは、最後に届いた行から数える | `TestWatch_LeaderStall_ACodexLeadersTurnCountsFromTheLastLineOfASeat` |
| herdr が `working` のままでも、入力待ちの画面なら `idle` と数える | `TestWatch_LeaderStall_AnIdleLeaderIsRaisedStallMinutesAfterItLastMoved` の `working, codex's screen waits for input` |

## 確かめていないこと

- 実機の codex の leader。0.179.0 の画面と `agent get` が、0.166.0 で採ったものと同じ形かも見ていない。
- 30 分たつと同じ stall をもう一度出す決まり。30 分は定数なので実機では待たず、`TestWatch_LeaderStall_AClosedStallComesBackAfter30Minutes` と `TestWatch_Repeat_` で始まる 4 つのテストで確かめた。
- 結果を待つ claude の leader の長い手番。1 では待つ TASK がなかった。テストは `ALongTurnWithAResultToComeIsRaisedForClaudeOnly` の `claude` にある。
- leader の役割の雛形を渡した座席。
- いくつものツールを続けて呼ぶ手番。1 の手番は、前面の Bash 1 回でできている。

## 片付け

- org を disband し、`ralph org watch --all --stop` のあと、`ralph status` は `org watch: not running` を出した。専用の herdr の server を止め、専用のディレクトリを開いているプロセスがないことを見てから消した。
- ユーザーの herdr の server は、前後とも同じ pid で、始まりの時刻も同じだった。ふだんの見張りも同じ pid で動いている。
- ユーザーの台帳(`manifest.jsonl`、`inbox.jsonl`)は、始める前の中身がそのまま先頭に残っていた。そのあとに足された行は動いている別の org のもので、この確かめの org の行は 1 つもない。
- ユーザーの agmsg に、この確かめの team はできていない。
- 残ったものは、claude のフォルダの信頼の項が 1 つ、claude の session の記録のディレクトリが 1 つ、codex の session の記録が 1 つ。
