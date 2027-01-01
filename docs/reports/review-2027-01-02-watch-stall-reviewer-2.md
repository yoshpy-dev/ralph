# レビュー 2 回目: watch-stall のスライス S5、S3b、S4b(TASK review-s5-s4b)

- 日付: 2027-01-02
- レビューした座席: reviewer(claude、opus)
- HEAD: 30c866e9858c5b235dac2bb3ab8b9fb7a342f433
- BASE: a055cff2f03ccbc6b2cb4db2667be8019aaeea45(origin/main との merge-base)
- 計画: `docs/plans/active/2027-01-01-watch-stall.md`(sha256:a0628d5f443b)
- 対象: S5 e4a02f81、S3b 6ff36e87、S4b 30c866e9。S1〜S4 は `docs/reports/review-2027-01-02-watch-stall-reviewer.md`
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-175630.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 3
- Merge: S6(AC12)が済めば merge してよい。LOW の 3 件は merge を止めない

前回の H1 と M1 は直っている。利用上限の件を閉じたあとも leader の stall の件が届き、待つ相手でない座席の ALERT は 1 回で終わる。座席の文が 1 周期だけ変わったときに増える件も、origin/main と同じ数に収まる。

## 前回の所見の直り

前回と同じ筋書きを、変更の前(a055cff2)と HEAD の写しに流した。1 分を 1 周期とし、設定は既定のまま。

| 前回の所見 | 扱い | 流し直した結果 |
|---|---|---|
| H1 利用上限の件を閉じると何も届かない | 直した | 30 分にすべて閉じたあと、66 分に leader の stall の新しい件が出て、300 分までに 9 回 `recurred` になった |
| M1 用の済んだ座席の ALERT が 30 分ごとに出る | 直した | TASK のない reviewer の ALERT は、180 分で 6 回から 1 回に戻った。調べ役の起動も 1 回 |
| M2 短い間隔で動き続ける座席 | 既知の限界 | 動きは前回のまま(300 分で 0 件)。計画、仕様 (f)、ルール、`/org` に書いてある |
| L1 選択画面のまま文が変わり続ける leader | 既知の限界 | 前回のまま。同じ 4 か所に書いてある |
| L2 codex の利用上限以外の API エラー | 既知の限界 | 前回のまま。座席の `result_missing` が届く。同じ 4 か所に書いてある |
| L3 `watchdog` の履歴の読み | 直さず PR に書く | コードは同じ |

## 所見

### L1(LOW): リセットを待つと決めたあとの leader の件を、director がどう扱うか書いていない

場所は `.claude/skills/director/SKILL.md:1312`(`idle` の項)と `:1382`(`usage_limited` の項)。

利用上限の org では、`usage_limited` の件と leader の `idle` の件が並んで出る。skill は 2 つを 1 つの問題として読むと書いているが、人がリセットを待つと決めたあと、2 つの件をいつ閉じるかは書いていない。「立て直したあと resolve する」とあるのは、座席を立て直す道だけである。

待つ道で件を閉じると、leader の件は 30 分あとにまた出る。件を出てから 5 分で閉じる筋書きでは、300 分で、動かない leader に 9 件、25 分ごとに動く leader に 6 件出た。新しい件が来るたびに、同じことを人に聞き直すおそれがある。

`long_turn` の項のように、次の件が来たときの扱いを 1 文足すとよい。たとえば「リセットを待つと決めていれば、次の件は画面を確かめて resolve し、人には送り直さない」。

### L2(LOW): 結果を送ったあとも `working` のまま動かない座席では、履歴を周期ごとに読み続ける

場所は `internal/org/watch.go:1493`(`seatTaskIsOver` の呼び出し)。

stall が立って 30 分を過ぎると、出し直さないと決めるために、30 秒ごとに履歴を 1〜3 回読む。見つけた結果を `ResultSeen` に残さないためで、残すと最初の ALERT が早まるという理由はコードに書いてある。入力待ちの座席は `result_missing` の側が結果を覚えるので、当てはまらない。1 回の読みは前回の計測で 0.6〜2.3 秒だった。数が少ない場面なので、前回の L3 と並べて PR に書けば足りる。

### L3(LOW): 文書の小さな乱れ

- `.claude/skills/org/SKILL.md:404` の `watch` の行は「立ったままの stall と `result_missing` は、30 分たつと出し直す」とだけ書き、待つ相手でない座席の例外がない。詳しい項(`:737`)には書いてあるので、読み手が誤るのはこの行だけを読んだとき
- `internal/org/prompts/leader.md:1689` に、`` `SEAT` が `` だけの行が残っている
- `.claude/rules/ralph/agent-messaging.md:302` の行が、ほかの行の折り返しより長い

直すなら、写しも同じコミットで直す。

## 見てほしいと言われた点への答え

### 座席の文が 1 周期だけ変わったとき

余分な件は、利用上限の側では origin/main と同じ数で、leader の側は 30 分の決まりで抑えられている。座席の文が決まった間隔で 1 周期だけ変わり、director が件を 5 分で閉じる筋書きを 300 分流した。

| 変わる間隔 | leader | 件の合計(前 → HEAD) | うち `usage_limited` | うち leader の stall |
|---|---|---|---|---|
| 7 分 | 動かない | 56 → 64 | 41 → 41 | 1 → 9 |
| 7 分 | 25 分ごとに動く | 64 → 58 | 41 → 41 | 12 → 6 |
| 20 分 | 動かない | 29 → 37 | 14 → 14 | 1 → 9 |
| 20 分 | 25 分ごとに動く | 34 → 28 | 14 → 14 | 12 → 6 |
| 45 分 | 動かない | 15 → 23 | 7 → 7 | 1 → 9 |
| 45 分 | 25 分ごとに動く | 22 → 16 | 7 → 7 | 12 → 6 |

動かない leader で増える 8 件は、閉じたあと 30 分で出し直す分で、計画の決めごとである。揺れの回数には左右されず、どの間隔でも 9 件だった。件を閉じなければ、揺れは `recurred` になり件は増えない(`TestWatch_LeaderStall_AClosedUsageLimitDoesNotSilenceTheOrg` の 221 分)。

文が変わった周期には、その座席の `result_missing` の ALERT も出る。その周期だけ利用上限の画面を読まないためで、回数は origin/main と同じだった。

### `seatTaskIsOver` が「分からない」を「終わった」と読む経路

見つからなかった。`true` を返すのは、今の命に TASK がない、あとに STOP がある、`ResultSeen` と一致する、履歴に結果がある、の 4 つだけである。履歴が読めない、遡れない、TASK_ID が切れている、QUESTION で待つ、は `false` になる(`internal/org/watch_result_missing.go:588`)。

`true` になる座席は、`leaderAwaitsResult` も待つ相手に数えない。このため、出し直しを止めても leader の stall は止まらない。

これを、座席 2 つの様子 11 通りの組(66 組)と、leader の様子 4 通りの総当たりで確かめた。件は 5 分で閉じ、120〜240 分に何か届くかを見た。264 通りのうち、何も届かなかったのは 39 通り。どれも次のどちらかを含む。

- 座席が実際に働いている(`working` で文が変わり続ける)
- 10 分ごとに動き続け、結果を送らない(既知の限界)

片方が利用上限で止まり、もう片方が働いている組も、働いているあいだは何も届かない。leader がその結果を待っているので、計画どおりの動きである。

### 文書とコード、写し

help、ルール、`/org`、`/director`、README、quality-gates、仕様の改訂、leader の雛形、`ralph.toml` の雛形を、コードと突き合わせた。5 行の表、`CAUSE`、30 分の決まりとその例外、codex の数え方、利用上限の座席の扱いは合っている。気づいた点は L1 と L3 だけである。

`/org` と `/director` の 4 つの写し、ルールの 2 つの写しは同じ中身だった。`quality-gates.md` は見張りの行が同じで、残りの違いは origin/main にもある。

leader が返事を送る `send.sh` は、登録のない宛先を断る。見張りは ALERT を送る前に `watchdog` を登録するので通るはずで、この org の登録にも `watchdog` がある。ただし、leader から `watchdog` への行は履歴にまだなく、実際に届いた例は見ていない。S6 で 1 行送って確かめておくとよい。

### 変えたテスト 3 か所

弱くなっていない。

- S4 のコード(e9528ed6)に変えたあとの `watch_repeat_test.go` を当てると、落ちるのは S4b で足した `TestWatch_Repeat_ASeatTheLeaderWaitsForNothingFromIsNotRepeated` だけ。変えた 3 か所は、前のコードでも今のコードでも通る
- HEAD のコードで「返事待ちの ALERT があっても出し直す」と変えると、変えた fixture を使うテストが落ちる
- 入力待ちの座席の出し直しは、この変更で stall の側から外れた。足したテストの QUESTION と履歴が読めない場合が、代わりに見ている

変異は 5 件を試し、すべて落ちた。上の 1 件のほかは、利用上限の座席を飛ばさない、分からない履歴を「終わった」と読む、codex の手番を始まりから数える、30 分を 29 分にする、の 4 件である。

## 受け入れ条件

| 条件 | 判定 | 根拠 |
|---|---|---|
| AC3 の後半 | met | `TestWatch_LeaderStall_ACodexLeadersTurnCountsFromTheLastLineOfASeat` の 8 つの場合。前半のテストも通る |
| AC4 | met | `TestWatch_LeaderStall_ALeaderThatWaitsForAResultIsNotRaised`。AC5 の場合を除くという文とも合う |
| AC5 | met | `TestWatch_LeaderStall_AUsageLimitedSeatIsNotAwaited`、`..._AClosedUsageLimitDoesNotSilenceTheOrg`、`..._WhatDoesNotShowThatTheLeaderWaitsRaisesIt`。300 分の筋書きを別に流しても同じ |
| AC8 | met | main のテスト 2 ファイルに fake の直しだけを当てて HEAD のコードで走らせると、落ちるのは leader の 2 本だけ(`..._DoesNotHoldTheLeadersStall` と `..._AFlappingLeaderStallIsOneAlertItemUntilItIsResolved`) |
| AC9 | met | `TestWatch_LeaderStall_AClosedStallComesBackAfter30Minutes`、`..._AnotherCauseThanTheClosedItemsIsRaisedAtOnce` |
| AC10 | met | `TestWatch_Repeat_ASeatThatStaysStoppedIsSentToTheLeaderAgain`、`..._ASeatTheLeaderWaitsForNothingFromIsNotRepeated`、`..._ALeaderThatAnswersTheWatchdogGetsNoItem` |
| AC12 | まだ | S6 の作業中 |
| AC13 | met | 上の「文書とコード、写し」。L1 と L3 は直すとよい点 |

AC1、AC2、AC6、AC7、AC11 は前回 met とした。該当するテストは HEAD でも通った。

AC8 では、fake も main のままにすると、leader 以外の 4 本も落ちる。どれも `watchdog` の履歴の読みを、座席の読みやチームの行として数えたためで、条件の期待値のずれではない。

写しで走らせて通ったのは、`internal/org` の見張りと雛形のテスト、`internal/cli` の `Watch|Skill|Messaging`、`internal/config` の全部。

## 差分のほかの点

命名、読みやすさ、デバッグの残り、秘密情報、例外処理、security に所見はない。文字化けと帰属の行もない。`lastSentTask` は前の `seatLastTask` の戻り値を 2 つに分けたもので、前からの呼び出しの結果は変わらない。

## 確かめていないこと

- `go test ./...` の全体と `./scripts/run-test.sh`。TASK の CHECKS に入っていない
- 実際の herdr と agmsg での動き(S6)
- 利用上限の解除を待つ座席で、`agent get` の文が周期ごとに変わるかどうか。変わるなら利用上限と読まれず、結果待ちに数えられる。`docs/tech-debt/README.md` に前からある穴である

## このあと

1. S6 の記録ができたら AC12 を見る。leader から `watchdog` への 1 行も実機で確かめる
2. L1 の 1 文を `/director` に足す。L3 も同じコミットで直せる
3. L2 と前回の L3 を PR に書く
4. `AGENTS.md` の repo map に `watch_leader_stall.go` の名前がない。文書の同期のときに足す
5. origin/main は 777af5de に進んでいる。今の HEAD とはぶつからずに merge できる
