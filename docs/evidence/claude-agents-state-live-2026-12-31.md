# 公式の状態を読む send・resume・status --live の実機の通し(計画 2026-12-31 の S5)

計画 `docs/plans/active/2026-12-31-seat-claude-state.md`(issue #386 の段階 1)の
AC9 の記録。2027-01-01 の 13:52〜14:18 に、分離した herdr に Claude Code の座席を
立て、コミット `2eabd3c7` を build した ralph で打った。計画の前に取った記録は
`docs/evidence/claude-agents-state-probe-2026-12-31.md` にある。

結果を先に書く。

- Monitor を残した座席には、手番の終わりの行がある画面、recap が出た画面、入力の
  候補が出た画面のどれでも届いた。14 回の send がすべて終了コード 0 で、座席が
  返事をした。
- 下書きのある座席(Monitor あり)、`/config` を開いた座席、許可待ちの座席には、
  どの条件でも何も打たず、`sent` も残らなかった。
- 短い手番のあとに終わりの行が出ない画面は、2.1.357 でも 2.1.358 でも再現
  できなかった。同じ理由(`no turn-end line after the last prompt`)になる別の画面
  3 種類には届いた。
- Monitor のない座席に下書きがあると、send は打ち、下書きと本文が 1 つの文として
  送信された。計画の表のとおりだが、AC9 の「下書きがある座席には
  何も打たない」は、この座席では満たさない(「見つけたこと」の 1)。

## 環境

- macOS(Darwin 25.5.0)、herdr 0.7.5、Claude Code 2.1.358(座席 `old` だけ
  2.1.357)。座席のモデルは `haiku`(footer の表示は `Haiku 5.5`)。
- 分離は `docs/recipes/isolated-herdr-server.md` のとおり。専用の場所は `/tmp/cs5` で、
  herdr、台帳、agmsg の写し、見張り、`osascript` のシムをこの中に置いた。座席の cwd は
  scratch の git repo である。
- pane は 54 桁 24 行だった。画面の行は、この幅で折り返したものになる。
- 座席は `ralph org spawn` で立てた。1 つの org に 1 席で、座席の id はどれも `a`
  なので、下の表では org の名前で呼ぶ。`perm` だけは権限のモードを `guarded` にし、
  ほかは `autonomous` にした。
- herdr server は、`CLAUDE_CONFIG_DIR` に既定の `~/.claude` とは別の、ログイン済みの
  設定ディレクトリを渡して起動した。ralph を打つ側の環境には、この変数がない。
- Monitor を張らせる文は、6 席(`mon`、`perm`、`short`、`sugg`、`draft`、`recap`)には
  `ralph org send --raw` で送った。立てたばかりの座席(`idle` / `idle`)に 6 回とも
  終了コード 0、2.3〜5.2 秒で届き、Details は `raw=true claude_state=idle` で始まった。
  `/config`、`/recap`、下書き、Tab、Esc は、`herdr pane send-text` と `send-keys` で
  入れた。
- 公式の状態は `claude agents --json` の `status` と `waitingFor`。送る前、終わった
  直後、約 10 秒後の 3 回、herdr の状態と画面と一緒に読んだ。

表の「公式 / herdr」は send を打つ直前の状態、「秒」は send の始まりから終わりまで
の時間である。send の条件は、書いていなければ既定(`--timeout-ms` 30000)。

## 1. Monitor を残した座席に届く

すべて終了コード 0。届いたことは、本文で頼んだ語を座席が返したことで確かめた。

| 画面 | 座席 | send の条件 | 公式 / herdr | 秒 | sent の Details |
|---|---|---|---|---|---|
| 終わりの行がある | mon | 既定 | `busy` / `done` | 6.2 | `claude_state=busy` |
| 同じ | short | 既定 | `busy` / `done` | 6.5 | `claude_state=busy` |
| 同じ | mon | `--no-screen-fallback` | `busy` / `done` | 8.4 | `claude_state=busy` |
| 同じ | short | `--timeout-ms 10000` | `busy` / `done` | 7.5 | `claude_state=busy` |
| 同じ | short | `--timeout-ms 10000`(2 回目) | `busy` / `done` | 7.4 | `claude_state=busy` |
| 自動の recap がある | mon | 既定 | `busy` / `done` | 7.0 | `claude_state=busy` |
| 同じ | short | `--no-screen-fallback` | `busy` / `done` | 6.8 | `claude_state=busy` |
| 同じ | mon | `--timeout-ms 10000` | `busy` / `done` | 6.7 | `claude_state=busy` |
| 入力の候補がある | sugg | 既定 | `busy` / `done` | 5.6 | `claude_state=busy` |
| 候補とアンケートの行がある | sugg | `--timeout-ms 10000` | `busy` / `done` | 5.8 | `claude_state=busy` |
| 入力の候補がある | sugg | `--no-screen-fallback` | `busy` / `done` | 6.7 | `claude_state=busy` |
| `/recap` の答えがある | recap | 既定 | `busy` / `idle` | 8.6 | `claude_state=busy` |
| 同じ | recap | `--no-screen-fallback` | `busy` / `idle` | 6.7 | `claude_state=busy` |
| 同じ | recap | `--timeout-ms 10000` | `busy` / `idle` | 5.7 | `claude_state=busy` |

もう 1 回、手番を Esc で止めた座席 `old`(2.1.357、Monitor あり)にも、既定の条件で
9.6 秒で届いた。

画面の終わりは次の形だった(入力欄の上だけ)。

```
✻ Brewed for 17s · done 1:56 PM · 1 monitor still
  running
```

```
※ recap: Goal: keep a Monitor running that prints
  events on a schedule, replying "ok" to each. …
  (turn off recaps in /config)
```

```
❯ /recap
  ⎿  The goal was a 15-minute tick monitor, which is
     armed now …
```

```
  ⎿  $ sleep 55
  ⎿  Interrupted · What should Claude do instead?
```

下の 3 つの画面は、`status --live` の SCREEN がどれも
`unknown (no turn-end line after the last prompt: …)` になる。短い手番のあとに
終わりの行が出ない画面と同じ理由である。

### 短い手番で終わりの行が出ない画面

計画の前の記録では、Monitor の知らせに短く答えた leader の画面に、終わりの行が
なかった。この通しでは再現できていない。

- 2.1.358 の座席で、Monitor の知らせに 1 語で答える手番を 8 回起こした。長さは
  1〜4 秒で、8 回とも `✻ Worked for 1s · done 2:10 PM` のような行が出た。
- 2.1.357 の座席でも 3 回起こし(2〜11 秒)、3 回とも行が出た。
- モデルを `haiku` から変えることは試していない。

### recap と候補の出し方

- recap は、`ESC [ O`(端末のフォーカスが外れた印)を pane に送って出した。
  Claude Code の文書では、最後の手番から 3 分以上たち、端末にフォーカスがなく、
  手番が 3 回以上あるときに出る。2 席で、3 分あまり待つと出た。次に出すときは、
  印を送り直した。
- 候補は、`sugg` では 4 回目の手番のあとに初めて出て、そのあとも 3 回見た。
  4 回目は「次に何をするか」を聞いた手番だった。環境変数
  `CLAUDE_CODE_ENABLE_PROMPT_SUGGESTION=1` を渡した `sugg2` でも、出たのは同じ問いの
  あとだったので、変数の影響は分からない。

## 2. 打たない座席

すべて終了コード 1 で、台帳にその org の新しいイベントは 1 つもなかった。

| 場面 | 座席 | send の条件 | 公式 / herdr | 秒 |
|---|---|---|---|---|
| 入力欄に下書きがある(Monitor あり) | draft | 既定 | `busy` / `done` | 29.4 |
| 同じ | draft | `--no-screen-fallback` | `busy` / `done` | 27.4 |
| 同じ | draft | `--timeout-ms 10000` | `busy` / `done` | 6.8 |
| `/config` を開いた | conf | 既定 | `waiting`(`dialog open`)/ `idle` | 29.0 |
| 同じ | conf | `--no-screen-fallback` | `waiting`(`dialog open`)/ `idle` | 27.4 |
| 同じ | conf | `--timeout-ms 10000` | `waiting`(`dialog open`)/ `idle` | 6.7 |
| `/config` の検索欄に文字がある | conf | 既定 | `waiting`(`dialog open`)/ `idle` | 29.3 |
| Bash の許可待ち | perm | 既定 | `waiting`(`permission prompt`)/ `blocked` | 30.4 |
| 同じ | perm | `--no-screen-fallback` | `waiting`(`permission prompt`)/ `blocked` | 31.9 |
| 同じ | perm | `--timeout-ms 10000` | `waiting`(`permission prompt`)/ `blocked` | 11.6 |
| 候補を Tab で受け入れた | sugg2 | `--timeout-ms 15000` | `busy` / `done` | 12.7 |
| `!` で始まる下書き(shell mode) | sugg2 | `--timeout-ms 12000` | `busy` / `done` | 11.1 |
| 手番の途中(前面の `sleep`) | mon | `--timeout-ms 10000` | `busy` / `working` | 11.7 |
| 同じ | mon | `--no-screen-fallback`、12000 | `busy` / `working` | 12.7 |

下書きと `/config` の座席では、送る前と後の画面が 1 文字も違わなかった。許可待ちの
画面は 3 回のうち 2 回で違ったが、差は `⏺` の点滅だけだった。shell mode の画面の
差は、入力欄の上の案内(`ctrl+y to paste deleted text`)が消えたことだけである。
手番の途中の画面は動いていたが、終わったあとの画面に本文はない。

エラーは公式の状態を言った。3 つの形を、公式の状態を言う部分だけ写す。

```
claude agents --json: waiting (dialog open); herdr state: idle or done; the screen was not read
```

```
claude agents --json: waiting (permission prompt); herdr state: neither idle nor done; the screen was not read
```

```
claude agents --json: busy; herdr state: idle or done; too little of --timeout-ms was left to read the screen twice again;
before that, the screen was unknown (input box has text: "これは人が打った下書きです。まだ送らないで"),
and not all of the text is dim, as a suggestion of Claude Code's is
```

14 回のうち 3 回は、期限の近くで一覧の読みが時間切れになった。そのときのエラーは
`busy, kept from an earlier read since the latest one failed (…)` のように、前に
読めた状態を保ったと言い、何も打たなかった。

## 3. 別の CLAUDE_CONFIG_DIR の server

| server の変数 | ralph の変数 | `status --live` の CLAUDE / JUDGED_BY |
|---|---|---|
| ある | ない | `busy` など / `claude agents`(1 と 2 の全座席) |
| ない | ない | `idle` / `claude agents` |
| ない | 別の設定ディレクトリ | `idle` / `claude agents` |

- 2 行目と 3 行目は、通しの前に変数なしで起動した server の座席 1 席(`cfg0`)で
  測った。この座席はログインしていない。測ったあとに server を止め、1 行目の変数を
  渡して起動し直した。ほかの節の結果は、すべて起動し直した server のものである。
- 1 行目の server の座席 9 席は、変数なしの `claude agents --json` には 1 行も出ず、
  server の値を渡すと 9 行出た。ralph は server の値で読めていた。値は空白を含む
  パスだった。
- doctor は、どちらの server でも pass で、読んだ環境と件数を言った。

## 4. 一覧が使えないとき

`agents` のときだけ 1 で終わり、ほかは本物に渡す `claude` を、ralph の `PATH` の
先頭に置いた。

- send: Monitor を残した座席(`busy` / `idle`)に、終了コード 0、1.9 秒で届いた。
  `sent` の Details に `claude_state=` はない。
- `status --live`: CLAUDE は
  `unreadable (claude agents --json: claude: exit status 1: …)`、JUDGED_BY は `screen`。
- doctor: 次の warn を 1 行出し、終了コードは 0 だった。

```
⚠ Claude seat state (claude agents --json): warn — not usable, so ralph org send, resume, and status --live go by herdr's state and the seat's screen alone: claude agents --json: claude: exit status 1: …
```

## 5. 字の属性(`--format ansi`)

入力欄の行を `herdr pane read --format ansi` で読んだ。薄い字(`ESC[2m`)は、候補だけ
だった。

| 入力欄の中身 | 薄い字か |
|---|---|
| 候補(`check whether the tick monitor is still running`) | 薄い。`❯` のあとに `ESC[0m ESC[2m` |
| `sugg2` の候補 `run the pytest command` | Tab の前は薄い。受け入れたあとは属性なし |
| 日本語の下書き、英語の下書き、`/reca`、`@hel` | 薄くない。属性なし |
| `ultrathink about it` | 薄くない。1 字ごとに色が付く |
| 30 行の貼り付け(`[Pasted text #1 +29 lines]`) | 薄くない。属性なし |

`! ls -l` の下書きでは、入力欄の印が `❯` でなく `!` になり、画面の判定は
`unknown (no input box)` だった。

## 6. status --live と resume --dry-run

Monitor を残した座席 `mon` の行(列の区切りを ` | ` に変え、pane の ID を伏せた)。

```
a | probe | claude | haiku | spawned (active) | <pane> | done | idle (the turn ended: "✻ Worked for 2s · done 2:05 PM · 1 monitor still") | busy | claude agents
mismatch: seat a: claude agents --json says busy but herdr says done and the screen waits for input; ralph org send types into the seat if its screen does not change
```

ほかの座席の `mismatch:` の行は、send が実際にしたことと合っていた。

| 座席 | SCREEN | `mismatch:` の行が言う send の動き |
|---|---|---|
| recap と候補の画面 | `unknown` | types into the seat if its screen does not change |
| 下書き(Monitor あり) | `unknown (input box has text: …)` | types nothing into the seat: …not all of the text is dim… |
| `/config` | `unknown (no input box)` | types nothing into the seat while it waits for a person |
| 許可待ち | `choice` | 行は出ない(herdr も `blocked` で、食い違いがない) |

`ralph org resume --dry-run` は、`mon`、`recap`、`draft`、`conf`、`perm` の 5 席とも
`skipped` で、終了コード 0 だった。理由は、`mon` と `recap` が
`no known stop sentence above the input box`、`draft` が `input box has text`、`conf` が
`no input box`、`perm` が `herdr reports blocked` である。どれも画面か herdr の段階で
外れるので、公式の状態で外れる座席はこの通しにない。

## leader の観察

動いている org の leader が自分の pane を見て伝えた結果で、この通しで測ったもの
ではない。

- 手番の途中に読んだ 57 枚の画面は、すべて `busy` と判定された。
- 待っているあいだは公式が `busy`、herdr が `done` で、画面は約 9 分変わらなかった。

## 見つけたこと

1. Monitor のない座席(公式は `idle`)の入力欄に下書きがあると、send は画面を見ずに
   打つ。座席は `❯ DRAFT by a person, not finishedTYPE: DECISION` という 1 つの文を
   受け取り、send は終了コード 0、3.4 秒、`claude_state=idle` で終わった。計画の
   「send の動き」の表と `internal/org/send_ready.go` の表では、`idle` は「打つ(今と
   同じ)」で、この動きはそのとおりである。前の版の ralph では測っていない。
   `status --live` は SCREEN に `input box has text` と出すが、`mismatch:` の行は
   出さない。

   再現の手順: 空いた座席の入力欄に、Enter を押さずに文字を入れ、その座席に
   `ralph org send` を打つ。
2. `/config` は、Esc を 1 回押しただけでは閉じなかった。検索欄から抜けるだけで、
   公式の状態は `waiting`(`dialog open`)のままである。

## 確かめていないこと

- 短い手番のあとに、終わりの行が自然に出ない画面(1 の節)
- 手番の終わった座席を、herdr が `working` と報告し続ける場面(issue #308)
- API のエラーか利用上限で止まった座席への `resume`
- pane のロックを取ったあとに、公式の状態か画面が変わる場面
- `/config` を開いた座席に、公式の状態が読めないまま打つ対照。設定ディレクトリが
  実物で、Enter で設定が変わるおそれがあるので打たなかった
- `haiku` 以外のモデル、54 桁より広い pane、macOS 以外

## 片付け

9 つの org を解散し、見張りと専用の herdr server を止め、`/tmp/cs5` を使うプロセスが
ないことを見てから `/tmp/cs5` を消した。元から動いていた herdr は、終わったあとも
動いていた。Claude Code の設定ディレクトリには、座席のセッションの記録が残っている。
