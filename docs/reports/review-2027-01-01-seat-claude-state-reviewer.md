# レビュー: seat-claude-state(TASK review-1)

- 日付: 2027-01-01
- レビューした座席: reviewer(claude、opus)
- HEAD: 2edf1f7a456a472fc2b0f8043207422367ab5977
- BASE: f1d9bd12c8654ade19849a2a4ba961012d2c844a(origin/main)
- 計画: `docs/plans/active/2026-12-31-seat-claude-state.md`
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-054330.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 1、LOW 2
- Merge: merge してよい。ただし M1 は PR の前に直すことを勧める

send の表、resume の表、ロックの下の読み直し、状態の保持は、計画のとおりに実装されている。今打たない組で新しく打つ場所は見つからなかった。直すとよいのは、残り時間の計算に herdr の呼び出しの分が入っていない点である。

## 所見

### M1(MEDIUM): 残り時間が少ない `busy` の座席で、本文が入力欄に残ることがある

場所は `internal/org/send_ready.go:342`(`timeForRound`)と `internal/org/verbs.go:661`(打つ前の残り時間の確かめ)。

`timeForRound` は、残りが「2 回の読みの間隔 + Enter の前の待ち」より多ければ画面の確かめを始める。打つ前の確かめは、残りが Enter の前の待ちより多ければ通す。`busy` の座席では、そのほかに公式の状態の読み直し、ロックの下の画面の読み、本文の入力、Enter の前の画面の読み、Enter の送信が要るが、どちらの計算にも入っていない。足りないと、本文を打ったあとに期限が切れ、`(text typed but not submitted)` で終わる。台帳には何も残らず、入力欄の本文は手で始末することになる。人の決定(`ORIGIN: human`)なら、director は Enter も押せない。

既定の間隔(3 秒)と待ち(750 ms)のまま、herdr の呼び出しを 30 ms、一覧を 200 ms(初回だけ server の環境の読みを入れて 700 ms)に遅らせた偽の環境で、Monitor を残した座席への send を `--timeout-ms` を 50 ms 刻みで変えて打った。この機械の実測は、herdr の 1 回が 20〜30 ms、一覧の 1 回が 240〜380 ms だった。

| `--timeout-ms` | `busy` の座席(この branch) | 公式の状態を読まないとき |
|---|---|---|
| 2250〜4650 | 打たない | 送信できる |
| 4700〜4750 | 打ったが Enter を押していない | 送信できる |
| 4800〜4850 | Enter の結果が分からない | 送信できる |
| 4900〜6200 | 送信できる | 送信できる |

1000〜2200 ms では、一覧が時間内に返らず、前の判定で打って送信できた。

同じ隙間は前からあるが、前は 850 ms の 1 点だけで、使われにくい値だった。この branch では 5 秒弱にもでき、幅も 200 ms ほどある。機械の負荷で呼び出しが遅くなれば、さらに後ろへずれる。`--timeout-ms` が長くても、見直しの最後の回で座席が打てる状態になれば、同じことが起きうる。

直し方の案: Enter の前に画面を読む送信(`busy` の座席と画面の道)では、打つ前の確かめに herdr の呼び出しの余裕(たとえば 1 秒)を足す。`timeForRound` にも同じ分を足すと、間に合わない回を始めずに済む。`sendScreenReserve` は、同じ目的で読みの間隔をもう 1 つ分見込んでいる(`internal/org/send_fallback.go:88-98`)。計画の条件は「足りなければ画面を確かめずに終わる」なので、余裕を足しても打つ場面は増えない。

### L1(LOW): 期限切れのエラーが、古い `waiting` を今の状態のように言うことがある

場所は `internal/org/send_ready.go:254`(`readStateForError`)と `:406`(`waitErr`)。

1 回目に `waiting` を読んだあと、ダイアログが閉じて手番が始まり、そのまま期限が来ると、エラーは 1 回目の状態を言う。`readStateForError` が、一度でも読んだ send では読み直さないためである。`--no-screen-fallback` を付け、1 回目だけ herdr が `done`、そのあと `working` と返す偽の環境で確かめた。エラーは `claude agents --json: waiting (dialog open); herdr state: idle or done` で、どちらも期限の時点の状態ではない。既定の 30 秒でも、最後の約 10 秒にダイアログが閉じれば同じ道を通る(こちらはコードを読んだだけで、実行していない)。

`/director` の skill は、この文が出たら送り直さず人に伝えると書いている。先に pane を読む手順なので、誤送信にはならない。herdr の待ちが切れたときに状態を読み直すか、「前に見たときは」と書けば足りる。

### L2(LOW): 初めの読みが 1 回時間切れになると、長い send でも最後まで公式の状態を読まない

場所は `internal/org/send_ready.go:358-360`(`w.off`)。

初めの 3 秒には、herdr の `agent get`、server の環境の読み(`herdr`、`lsof`、`ps`)、一覧の 3 つが入る。負荷で一度間に合わないと、その send はロックの下でも読み直さず、前の判定で打つ。`/config` を開いた座席にも打てる。director の send は `--timeout-ms 1500000` なので、24 分残っていても 1 回の遅れで守りが外れる。`sent` にも stderr にも、読めなかったことは出ない。

仕様の (c) に書いてある決めごとで、前より悪くはならない。残りが十分にあるときだけロックの下でもう 1 回読む、という直しが考えられる。この PR で直さないなら、`docs/tech-debt/README.md` の行に足すのがよい。

## FOCUS への答え

1. **表との一致**: 一致する。`TestOrgSendState_Table` は公式 4 通りと配線なし、herdr 2 通り、画面 10 枚の全組を、`TestOrgResumeState_Table` は resume の全組を固定している。公式の状態が原因で打つ分岐はない。
2. **読み取りの失敗と、ロックの前後**: `waiting` と `busy` は、ロックの前でも下でも、読み取りが失敗しても保たれる。Enter を押したのに記録しない道は、前からある 2 つ(Enter の結果が分からない、台帳に書けない)だけで、どちらもエラーで知らせる。打っていないのに記録する道はない。残り時間の計算は M1。
3. **配線なしの出力**: send のエラーと呼び出しの順、resume の呼び出しの順は、前と同じことをテストが固定している。status --live は列もキーも足さず、doctor は行を出さない。前からあるテストは 1 本も書き換わっていない。
4. **一覧の呼び出し**: 1 回 3 秒の期限が付く。期限で子プロセスを止め、出力のパイプは最大 2 秒で閉じる。`env -u` は claude に置き換わるので、期限の kill は claude に届く。エラーに一覧の出力と session ID は出ない。出るのは pid と `CLAUDE_CONFIG_DIR` のパスで、パスは `ralph org reseat` も前から表示している。
5. **変更の範囲**: 変わったのは予約した範囲と計画だけである。画面を読むコードは残っている。消えた `sendWaitForSeat` の中身は `send_ready.go` に移り、`sendScreenSubmitChecks` は `sendSubmitChecks` に名前が変わった。
6. **文書**: 仕様、2 つの skill、`leader.md`、README、AGENTS.md はコードの動きと合う。skill の 4 か所の写しは同じ中身だった。追加した行とコミットの文に、ホームのパス、会社名、メールアドレス、帰属の行はない。

## 確かめたこと

どれも `CHECKS:` の外で、所見の裏付けのために打った。作業ツリーは変えていない。

- 新しいテストを `-race` で 3 回ずつ繰り返し、`internal/org`、`internal/cli`、`internal/org/driver` とも通った。
- 前からある send、resume、status --live、approve、reseat、result_missing の `internal/org` のテストを 1 回ずつ打ち、通った。
- 条件を 1 つずつ外した 6 通りの変異は、すべてテストが落ちた。外したのは、状態の保持、ロックの下の画面の比較、2 語以上の動作中の行、Enter のあとの herdr の確かめ、画面の道での `busy` の拒否、resume のロックの下の画面の比較である。
- M1 と L1 は、worktree の外に置いたテストを `go test -overlay` で重ねて測った。

## 確かめていないこと

- フルの test。gate の TASK で走る。
- 実機の動き。`docs/evidence/claude-agents-state-live-2026-12-31.md` を読んだだけで、打ち直していない。この記録は `2eabd3c7` の binary のもので、そのあと変わったのは文書と `leader.md` だけである。
- macOS 以外での動き。

## leader への申し送り

- `.claude/rules/ralph/agent-messaging.md` は予約の外にある。Enter の前の確かめを「screen path」だけのものと書いているが、`busy` の座席でも走るようになった。公式の状態で打たない動きも書かれていない。AC10 のとおり、PR の本文の「予約外の文書の follow-up」に入れる。
- AC9 には、KNOWN のとおり印を付けない。
- `waiting` か下書きのある座席に長い `--timeout-ms` で送ると、約 3 秒ごとに一覧を呼び続ける。1 回 0.2〜0.4 秒なので、所見にはしていない。
