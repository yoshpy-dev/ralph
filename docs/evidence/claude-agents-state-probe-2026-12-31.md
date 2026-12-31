# `claude agents --json` の状態と herdr の状態と画面(2026-12-31)

計画 `docs/plans/active/2026-12-31-seat-claude-state.md`(issue #386 の段階 1)の
前に取った記録。分離した herdr の上で Claude Code の座席を 4 つ立て、場面ごとに
`claude agents --json` の状態、herdr の `agent_status`、画面を同じころに読んで
比べた。

結果を先に書く。

- 手番の途中は `busy`、人の対応待ちは `waiting`、空いている座席は `idle` と出る。
- `busy` は、手番が終わって Monitor か `run_in_background` のコマンドだけが
  残っている座席にも出る。このとき herdr は `idle` で、画面も入力待ちだった。
  `busy` だけでは、手番の途中かどうかは決まらない。
- 人が `/config` を開いた座席を、herdr は `done` と報告した。一覧は
  `waiting`(`dialog open`)と出した。今の `ralph org send` は herdr が `done` と
  言えば画面を読まずに打つので、この座席ではダイアログに打つことになる。
- 別の `CLAUDE_CONFIG_DIR` で動く座席は、自分の設定ディレクトリの一覧に出ない。
  その座席の `CLAUDE_CONFIG_DIR` を渡して実行すると出る。
- 座席と行は、herdr の `agent_session` の session ID でも、pane の前面の
  プロセスグループの pid でも対応付けられた。

## 環境と分離

- macOS(Darwin 25.5.0)、Claude Code 2.1.357、herdr 0.7.5。座席のモデルは
  `haiku`(footer の表示は `Haiku 5.5`)。
- 分離は `docs/recipes/isolated-herdr-server.md` のとおりで、専用の場所は
  `/tmp/cs386`、サーバーは `env -i` のラッパーから起動した。ralph の台帳と agmsg は
  使っていない。座席の cwd は scratch の git repo だった。
- 座席は次の 4 つ。どれも同じ cwd で動かした。
  - a: `--permission-mode bypassPermissions`
  - b: `CLAUDE_CONFIG_DIR` だけを別のディレクトリにした。ログインしていないので
    手番は動かしていない
  - c: `--permission-mode default`
  - d: `ANTHROPIC_BASE_URL=http://127.0.0.1:9` と `CLAUDE_CODE_MAX_RETRIES=3`
- 一覧と herdr の状態は、約 0.6 秒おきに読み、変わったときだけ書き出した。
  2 つは別の呼び出しなので、最大でこの間隔だけずれる。
- 終わったあとに専用の herdr サーバーを止め、`/tmp/cs386` を消した。

## 場面ごとの状態

「一覧」は `claude agents --json` の `status` と `waitingFor`、「画面」は同じ
ころの画面を今の `ClassifySendScreen` に通した結果。`-` は画面を通していない。

| 場面 | 座席 | 一覧 | herdr | 画面 |
|---|---|---|---|---|
| フォルダの信頼を聞く画面 | a, c | 行が出ない | `blocked` | - |
| 初回の設定の画面(テーマの選択) | b | 行が出ない | `idle` | - |
| 起動直後の入力待ち | a, c | `idle` | `idle`、`done` | - |
| 手番の途中(前面の `sleep`) | a | `busy` | `working` | busy |
| Bash の許可を聞く画面 | c | `waiting`(`permission prompt`) | `blocked` | - |
| `AskUserQuestion` の画面 | c | `waiting`(`input needed`) | `blocked`(約 0.5 秒遅れ) | - |
| `/config` の画面 | c | `waiting`(`dialog open`) | `done` | unknown(no input box) |
| 手番は終わり、`run_in_background` の `sleep` が残る | a | `busy` | `idle` | - |
| 手番は終わり、Monitor が残る | a | `busy` | `idle` | idle(the turn ended) |
| 手番は終わり、バックグラウンドの subagent が残る | a | `busy` | `working` | - |
| Monitor が終わり、その知らせの手番も終わった | a | `idle` | `idle` | idle(the turn ended) |
| API に届かず再試行している | d | `busy` | `working` | - |
| API のエラーで手番が終わった | d | `idle` | `done` | unknown(input box has text) |

Monitor が残っている座席の手番の終わりの行は
`✻ Crunched for 3s · done 11:20 PM · 1 monitor still running` だった。3 秒あけて
2 回読んだ画面は、1 バイトも違わなかった。

`$CLAUDE_CONFIG_DIR/sessions/<pid>.json` の `status` は、Monitor か
`run_in_background` のコマンドが残っている座席で `shell`、手番の途中で `busy` と
なり、2 つを区別していた。このファイルは公式の文書に載っていない。

送信から一覧が `busy` になるまでと、herdr が `working` になるまでを比べると、
一覧のほうが先だった(1 回の標本で、一覧が `busy`、herdr が `idle` と `done` の
時点があった)。

## 座席と行の対応

- `herdr agent get <name>` と `herdr agent list` の `agent_session.value` は、一覧の
  `sessionId` と一致した。`/clear` で session ID が変わったあとも、次の標本
  (0.6 秒後)では両方が新しい ID だった。
- b の座席は `agent_session` が `null` だった。b の設定ディレクトリの
  `settings.json` には、session ID を herdr に伝える hook がない。このとき
  `herdr pane process-info --pane <pane>` の `foreground_process_group_id` は、
  一覧の `pid` と一致した。
- claude を終了させると、約 1.5 秒後には一覧の行も herdr の agent もなかった。

## 別の CLAUDE_CONFIG_DIR

| 実行のしかた | 座席 b の行 |
|---|---|
| 自分の設定ディレクトリで `claude agents --json` | 出ない(終了コード 0) |
| `CLAUDE_CONFIG_DIR=<b のディレクトリ> claude agents --json` | 出る(`idle`) |
| 同じで、末尾に `/` を付ける | 出る |

存在しないディレクトリを渡すと、`[]` を出して終了コード 0 で終わり、その
ディレクトリが作られた。

## 失敗のしかたと時間

- `claude` が PATH にないとき、shell の終了コードは 127。
- 知らないオプション(`--jsonx`)では、終了コード 1 と stderr の 1 行。
- 1 回の時間は、続けて 5 回で 0.16〜0.17 秒。

## 見つけたほかのこと

API のエラーで手番が終わった画面は、Claude Code 2.1.357 では次の形だった。

```
❯ say hi
∷ API Error: Connection refused — a firewall
  or proxy may be blocking it (ECONNREFUSED)
──────────────────────────────────────────────────────
❯ Send a message to try again
──────────────────────────────────────────────────────
```

行の頭が `∷` で、入力欄に placeholder `Send a message to try again` が出る。今の
`ClassifyResumeScreen` に通すと unknown になる。`ralph org resume` は、この版の
API のエラーで止まった座席に何も打たない見込み(判定の関数に通しただけで、
`resume` は実行していない)。

## 確かめていないこと

- 利用上限で止まった座席、上限のリセットを待つ座席、Enter を求める画面の状態
- `sandbox request` と `worker request` の `waitingFor`
- macOS 以外での動き
- 手番の途中の座席を、herdr が `idle` と報告し続ける場面
