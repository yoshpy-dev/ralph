# レビュー: watch-stall のスライス S1〜S4(TASK review-s1-s4)

- 日付: 2027-01-02
- レビューした座席: reviewer(claude、opus)
- HEAD: e9528ed6ff12e4aa653a1f558f2486e48c89ac55
- BASE: a055cff2f03ccbc6b2cb4db2667be8019aaeea45(origin/main)
- 計画: `docs/plans/active/2027-01-01-watch-stall.md`
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-165152.log`)
- 所見: CRITICAL 0、HIGH 1、MEDIUM 2、LOW 3
- Merge: H1 を直すまでは merge しない。M1 と M2 は、直すか計画に書いて受け入れるかを leader が決める

9 件の誤報はどれも、直したあとの見張りでは記録の時刻に立たない。一方で、利用上限で止まった座席があると、その件を閉じたあと、leader にも人にも何も届かなくなる(H1)。変更の前は leader の stall が届いていたので、この PR で新しくできた穴である。

レビュー中に HEAD は `09c25fa6` へ進んだ。差は計画の 4 行だけで、コードは同じ。そのあと作業ツリーに出てきた S5 の未コミットの変更は見ていない。

## 所見

### H1(HIGH): 利用上限の件を閉じると、止まったままの org から何も届かない

場所は `internal/org/watch_leader_stall.go:305`(`leaderAwaitsResult`)。

`leaderAwaitsResult` は、利用上限で止まった座席も「結果を待っている TASK」を持つ座席に数える。その座席がいる限り、leader の `idle` の stall は立たない。座席のほうも、利用上限の画面では stall と `result_missing` が立たず、`usage_limited` は同じ座席が止まったままなら出し直されない(`internal/org/watch_usage_limit.go:223`)。残る通知は、初めに出た `usage_limited` の件 1 つだけになる。

変更の前と後のコードの写しに同じ筋書きを流して比べた。実装の座席が利用上限で止まったまま、件を 30 分に resolve し、leader は 25 分ごとに Monitor で動く。設定は既定のまま、1 分を 1 周期として 300 分進めた。

| | 出た件 | resolve のあとの 270 分 |
|---|---|---|
| origin/main | leader の stall 2 件、`usage_limited` 1 件 | 51 分に leader の stall の件が出て、open のまま 9 回 `recurred` |
| e9528ed6 | `usage_limited` 1 件 | 何も出ない |

`/director` の skill は、この件への対応を「リセットを待って続ける」か「別のアカウントで立て直す」の 2 つとし、`ralph org resume` は人が頼んだときだけ打つと書いている。待つと決めて件を閉じ、そのあと resume を忘れると、org は止まったまま誰にも知らされない。

直し方の案: `leaderAwaitsResult` で、その周期の `cycle.usageLimited` に入った座席を飛ばす。写しで当てると、上の筋書きの件は origin/main と同じ 3 件に戻り(閉じたあとの leader の件は 66 分)、`TestWatch_LeaderStall*`・`TestWatch_UsageLimit*`・`TestWatch_Repeat*` は通った。`usage_limited` は変えないという計画の決めごとにも触れない。ただし、`usage_limited` の件と同じころに leader の stall の件も出る(origin/main と同じ)。それを避けたければ、`usage_limited` の件が open か acked のあいだだけ待ちと数える。どちらでも、この筋書きのテストを足してほしい。

### M1(MEDIUM): 用の済んだ座席の stall も、30 分ごとに leader を起こす

場所は `internal/org/watch.go:1489`(`evaluateSeatStall` の出し直し)と `internal/org/watch_recurrence.go:322`(`stallRepeatDue`)。

出し直しは、TASK をまだ受けていない座席や、RESULT を送り終えた座席にも当たる。reviewer が待っているあいだに implementer が 180 分働く筋書きでは、reviewer の ALERT が 1 回から 6 回(16、46、76、106、136、166 分)に増えた。そのたびに leader の手番が始まり、見張りは調べ役の `claude -p` も起動する(1 回から 6 回)。leader が `watchdog` に返事をしなければ、10 分後に件にもなる。

計画の D3 と AC10 の文のとおりの動きなので、実装の誤りではない。ただ、leader はその座席を待っていないので、通知が消える穴をふさぐ役には立っていない。出し直しを、最後の TASK の結果が届いたと分かっている座席と、TASK のない座席では行わないようにすると、上の 5 回はなくなる。計画と AC10 の文も変わるので、leader が決めてほしい。

### M2(MEDIUM): 15 分より短い間隔で動き続け、RESULT を送らない座席は、誰にも知らされない

場所は H1 と同じ `leaderAwaitsResult`。

implementer が 10 分ごとに 1 周期だけ動き、RESULT を送らない筋書きを 300 分流した。origin/main では leader の stall の件が 1 つ出て、28 回 `recurred` になった。e9528ed6 では ALERT も件も 0 だった。座席の stall と `result_missing` の時計は動くたびに戻り、leader は結果待ちと見られるためである。

Monitor や定期の確かめを残したまま TASK を終えたつもりの座席で起きうる。実際の org で見た例はない。直すなら、待ちと数える時間に上限を置く。直さないなら、計画の「既知の限界」と S5 の文書に書いてほしい。今はどちらにも書かれていない。

### L1(LOW): herdr が `working` のまま画面が選択画面の leader は、30 分を過ぎても立たない

場所は `internal/org/watch_leader_stall.go:279` と `:373`。画面が手番の終わりや選択画面なら理由は `idle` になり、時計は `MovedAt` から数える。`agent get` の文が変わり続けると `MovedAt` が毎周期進むので、`idle` にも `long_turn` にもならない。180 分流して 0 件だった。origin/main でも 0 件なので悪くはなっていないが、「既知の限界」に足しておくとよい。

### L2(LOW): codex の leader が利用上限のほかの API エラーで止まっても、`stopped_on_error` にならない

場所は `internal/org/resume_screens.go:383`。codex の停止の文は利用上限の 2 つしか登録がない。`■ stream disconnected before completion: ...` で終わる画面を作って流すと、判定は `unknown` になった。origin/main では 16 分に leader の件が出たが、e9528ed6 では結果待ちのあいだ出ない。座席が結果を送らなければ `result_missing` の件が人に届くので、通知が消えるわけではなく、遅れる。この文は私が作ったもので、codex の実際の画面では確かめていない。S6 の実機の確かめで画面が取れたら足すとよい。

### L3(LOW): `watchdog` の履歴を、返事待ちの ALERT 1 件ごとに読む

場所は `internal/org/watch.go:2044`(`leaderWroteToWatchdogSince`)。座席の履歴と leader の履歴は 1 周期に 1 回で使い回すが、`watchdog` の履歴は使い回さない。1 回の読みは 0.6〜2.3 秒だった(load average 8.5 のとき)。周期の中で覚えておけば、ALERT が何件あっても 1 回で済む。

## 見てほしいと言われた点への答え

### 通知が消える経路

leader が結果待ちで黙るあいだに、待たれている座席も止まった場合を分けて見た。deadman_minutes は既定の 10 分。

| 座席の様子 | 届くもの |
|---|---|
| プロセスが終わった | 座席の liveness。leader も待ちと見られず、stall が立つ |
| 入力待ちで結果を送っていない | `result_missing`。15 分で立ち、以後 30 分ごと |
| herdr が `working` のまま文が変わらない | 座席の stall。以後 30 分ごと |
| QUESTION か BLOCKED で答えを待つ、履歴が読めない、遡れない | leader の stall |
| 利用上限で止まった | `usage_limited` の件が 1 回。閉じたあとは何も出ない(H1) |
| 15 分より短い間隔で動き続ける | 何も出ない(M2) |
| 手番が終わらず、文が変わり続ける | 何も出ない。origin/main でも同じ |

### leader 以外の座席のテストと、2 つの fake

期待値の変更はない。変わったのは leader の 2 本(`TestWatch_ResultMissing_DoesNotHoldTheLeadersStall` の分と、`TestWatch_Recurrence_AFlappingLeaderStallIsOneAlertItemUntilItIsResolved` の時計の進め方)と、`CAUSE` の行の追加だけである。

fake の変更で弱くなったテストも見つからなかった。

- 前のコードに新しい fake 2 つを入れると、`Watch|ResultMissing|Deadman|UsageLimit` のテストはすべて通る
- 新しいコードに前の `fakeWatchAgmsg` を戻すと、落ちるのは `TestWatch_Deadman_HistoryWindowEviction_DoesNotFalselyClearPendingAlert` の 1 本だけ。前の fake は誰の履歴を聞かれてもチームの行を返すので、`leader → seat-1` の行が `watchdog` 宛ての返事に数えられる。実際の履歴は相手ごとに分かれるので、fake を直すのが正しい

### 閉じた件と「同じ状態」

3 つの場合とも、計画の決まりと合っている。

- 立ったまま理由が変わる: 閉じた件と `CAUSE` が違えば、30 分を待たずに新しい件になる。件が open か acked なら `recurred` の note に理由が入る
- いったん下りて立つ: `leaderStallAsClosed` が、resolve のあとの leader の event、org の `sent`、座席からの行を見て、どれかがあれば新しい件にする。履歴が読めないときも新しい件にする
- 前の版の状態ファイルと件: `CAUSE` のない件は、下りて立てばすぐ新しい件になる。状態ファイルで立ったままの stall だけは「同じ理由」と見て、件の resolve から 30 分待つ。遅れは最大 30 分で、受け入れ済みの判断の範囲に入る

### 読みの回数と 1 周期の上限

履歴は、読めたのに遡れないときだけ 50 行、200 行、1,000 行と読み直す。失敗や 10 秒の打ち切りでは 1 回で止まる。1 周期に増える読みの上限は、座席 1 つに 3 回、leader に 3 回、返事待ちの ALERT 1 件に 3 回、色付きの画面の読みが 1 回で、どれも 1 回 10 秒まで。

見張りの生存の印は、全 org の周期の終わりに 1 度だけ書かれ、古いと見なすのは 10 分。普段の読みの速さでは届かない。agmsg の読みがどれも 10 秒近くかかるような状態が続くと、org と ALERT の数によっては超えうる(計算だけで、実行はしていない)。

### 変異の抜き取り

5 件を写しで試し、どれもテストが落ちた。41 件、27 件、59 件の全部は確かめていない。

| スライス | 変えたところ | 落ちたテスト |
|---|---|---|
| S2 | `updateLeaderClocks` で番号が変わっても数え直さない | `TestUpdateLeaderClocks`、`..._ALongTurnIsRaisedOnceItIsOverItsLimit` |
| S3 | QUESTION と BLOCKED の座席も結果待ちと数える | `..._WhatDoesNotShowThatTheLeaderWaitsRaisesIt` |
| S4 | resolve のあとの org の `sent` を見ない | `..._AClosedStallComesBackAfter30Minutes/a_DECISION_to_a_seat` |
| S4 | 返事待ちの ALERT があっても出し直す | `TestWatch_Repeat_.../the_ALERT_waits_for_the_leader` |
| S4 | 履歴が読めないとき同じ状態と見る | `..._AClosedStallComesBackAfter30Minutes/the_history_cannot_be_read` |

## 受け入れ条件

| 条件 | 判定 | 根拠 |
|---|---|---|
| AC1 | met | `inbox.jsonl` と `manifest.jsonl` を読み、9 件の ALERT の時刻、最後の event の時刻、経過した分が `docs/evidence/watch-leader-stall-causes-2027-01-01.md` と一致した。9 件のテストは `TestWatch_LeaderStall_TheItemsOf20261231AreNotRaised` と `..._TheItemsOf20261231ThatWaitedForAResultAreNotRaised` |
| AC2 | met | `TestWatch_LeaderStall_ALongTurnIsRaisedOnceItIsOverItsLimit`、`TestUpdateLeaderClocks`。例外は L1 |
| AC3 の前半 | met | `TestWatch_LeaderStall_ALongTurnWithAResultToComeIsRaisedForClaudeOnly` |
| AC3 の後半 | まだ | S3b |
| AC4 | met | `TestWatch_LeaderStall_ALeaderThatWaitsForAResultIsNotRaised`。条件は満たすが、そのせいで H1 と M2 が起きる |
| AC5 | met | `TestWatch_LeaderStall_WhatDoesNotShowThatTheLeaderWaitsRaisesIt`。並んだ 5 つはどれも届く。利用上限の座席はこの 5 つに入っていない(H1) |
| AC6 | met | `TestWatch_LeaderStall_ALeaderStoppedOnAnAPIErrorIsRaisedWhateverItWaitsFor`。codex の利用上限以外のエラーは L2 |
| AC7 | met | `TestWatch_LeaderStall_ALeaderWhoseProcessEndedGetsItsLivenessAtOnce`、`..._AnIdleLeaderIsRaisedStallMinutesAfterItLastMoved` |
| AC8 | met | 上の「leader 以外の座席のテストと、2 つの fake」 |
| AC9 | met | `TestWatch_LeaderStall_AClosedStallComesBackAfter30Minutes` |
| AC10 | met | `TestWatch_Repeat_ASeatThatStaysStoppedIsSentToTheLeaderAgain`、`..._ALeaderThatAnswersTheWatchdogGetsNoItem`。文のとおりに動くが、M1 の副作用がある |
| AC11 | met | `internal/config/config_test.go`、`internal/config/defaults_sync_test.go` |
| AC12 | まだ | S6 |
| AC13 | まだ | S5 |

テストは、写しで `Watch|ResultMissing|LastSeatLine|UpdateLeaderClocks|LeaderWrote|Deadman|UsageLimit` に絞って走らせ、通った。

## 差分のほかの点

命名、誤字、デバッグの残り、秘密情報、例外処理、security に所見はない。新しく外から受け取る入力は agmsg の履歴と画面の文だけで、どちらも前からある読み方を通り、コマンドには渡らない。コミットの文に帰属の行はない。

## 確かめていないこと

- `go test ./...` の全体と `./scripts/run-test.sh`。TASK の CHECKS に入っていない
- 実際の herdr と agmsg での動き(S6)
- M2 の座席が実際の org で起きるかどうか

## このあと

1. H1 を直し、筋書きのテストを足す
2. M1 と M2 を、直すか計画に書くか決める
3. L1 と L2 を、計画の「既知の限界」と S5 の文書に足す
4. S3b、S5、S6 のあとのレビューで、AC3 の後半、AC12、AC13 と、H1 の直しを見る
