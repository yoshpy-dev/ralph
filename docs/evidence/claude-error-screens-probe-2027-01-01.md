# Claude Code 2.1.357 と 2.1.358 の、エラーと利用上限の画面(2027-01-01、#389)

計画 `docs/plans/active/2027-01-01-resume-new-screen.md`(#389)を書く前に、実機の画面を採って今の判定に通した記録。直す前のコードは main の `78305f06`。

## 結果

- 2 つの版の画面の形は同じだった。今の判定で読めない画面は 3 種類ある。
  - API エラーで止まった画面。エラーの行の頭が `∷` で、入力欄に薄い案内が出る。
  - 手番の中で再試行している画面。再試行の行が小文字の `retrying in` に変わった。
  - 24 時間より先に解除される利用上限で止まった画面。選択画面が開き、herdr は `blocked` と報告する。
- 解除が 24 時間以内の利用上限は、今の判定でも「待ち中」と読めた。
- 利用上限は、手元の偽の API サーバーが返す 429 で起こした。本物の利用上限の画面は見ていない。

## 環境と分離

- macOS 26.5、herdr 0.7.5、Claude Code 2.1.357 と 2.1.358、モデルは Haiku 5.5。pane の幅は 51〜54 桁。
- herdr は `docs/recipes/isolated-herdr-server.md` のとおり、`/tmp` の下の専用のディレクトリに分けた。座席の cwd は、その下に作った scratch の git リポジトリ。動いている org の座席には触れていない。
- claude は、空の `CLAUDE_CONFIG_DIR` と偽の token で起動し、`ANTHROPIC_BASE_URL` を `127.0.0.1` の偽の API サーバーに向けた。本物の login は使っていない。
- 偽の API サーバーは、要求ごとに、返事、ツールの呼び出し、400、529、接続の切断、利用上限の 429 のどれかを返す。429 には `anthropic-ratelimit-unified-*` のヘッダー(上限の種類と解除の時刻)を付けた。
- 画面は `herdr pane read <pane> --source recent --lines 60` を `--format text` と `--format ansi` で続けて読んだ。ralph の読み方と同じ。
- 判定は `ClassifyResumeScreen` と `UsageLimitScreen` を、読んだ画面に直接かけた。

## 1. API エラーで止まった画面

接続の切断を返し、再試行を使い切らせた。herdr の状態は `done`、`claude agents --json` の状態は `idle`。

```text
❯ say hi net

∷ API Error: Connection dropped (ECONNRESET).
  Check the gateway set in ANTHROPIC_BASE_URL,
  then try again.

──────────────────────────────────────────────────────
❯ Send a message to try again
──────────────────────────────────────────────────────
  ⏵⏵ bypass permissions on (shift+tab to cycle)
```

- `∷` は、CLI が出すエラーと知らせの行にだけ付いた。返事とツールの行は、同じ版でも `⏺` のままだった。
- 前の版で出ていた `✻ … · done …` の行は、エラーのあとには出なかった。
- 2026-12-31 の記録(`claude-agents-state-probe-2026-12-31.md`)では、prompt の行のすぐ下に空行なしで `∷` の行が来た。今回はどの画面でも空行があった。両方の形がある。
- 400 のエラーでは、`∷ API Error: 400 …` は出たが、案内は出なかった。
- 今の判定は `unknown`(`input box has text`)。

### 入力欄の案内と下書きの色

入力欄の行を `--format ansi` で読んだ。`ESC[7m` は反転(カーソル)、`ESC[2m` は薄い字。

| 入力欄の中身 | `❯` のあとの並び |
| --- | --- |
| 案内、pane にフォーカスがある | `ESC[0m ESC[7m` `S` `ESC[0m ESC[2m` `end a message to try again` |
| 案内、フォーカスが外れた | `ESC[0m ESC[2m` `Send a message to try again` |
| 下書き(日本語、`/mod`、英語) | 属性のない文字。末尾に反転した空白 |
| 案内と同じ文の下書き | 属性のない文字。末尾に反転した空白 |
| 案内と同じ文の下書き、カーソルは先頭 | 反転した `S`、残りは属性なし |
| 1 文字の下書き、カーソルは先頭 | 反転した `S` だけ |
| 空 | 反転した空白だけ |

- 案内の 1 文字目はカーソルと重なると薄くならない。`sendWithoutSuggestion` は「すべての字が薄い」ことを求めるので、フォーカスがある pane の案内を下書きとみなした。フォーカスが外れた画面では案内と読めた。
- 下書きには薄い字が 1 つもなかった。
- 下書きを Ctrl+C で消すと、案内がまた出た。

## 2. 手番の中で再試行している画面

herdr の状態は `working`。通信断と利用上限で、行の形は同じだった。

```text
✻ Connection dropped (ECONNRESET) · retrying in 4s ·
  attempt 4/6
```

```text
✻ Weekly limit reached · retrying in 11s (Jan 6 at
  5:16pm) · attempt 1/3
```

```text
✻ 5-hour limit reached · retrying in 7s (7:27pm) ·
  attempt 1/6
```

- 2.1.316 までの行は `Retrying in` と大文字だった。今の表は大文字の文だけを持つので、判定は `unknown` になる。
- 利用上限の種類(`Weekly limit reached`)は再試行の行に入り、手番の中に `You've hit your weekly limit` の行は出なかった。`UsageLimitScreen` の 3 つ目の読み方は、その行と時刻を突き合わせるので、利用上限と読めない。

## 3. 利用上限で手番が終わった画面

ralph が claude の座席に入れる `CLAUDE_CODE_RETRY_WATCHDOG=1` を付け、待ちを 10 秒に縮めて起こした。

| 上限と解除までの時間 | 手番の終わりの画面 | herdr | 今の判定 |
| --- | --- | --- | --- |
| 5 時間の上限、12 秒 | footer に `Continuing automatically at …` | `done` | 待ち中、利用上限と読む |
| 5 時間の上限、2 時間 | 同上 | `done` | 同上 |
| 週の上限、20 時間 | 同上 | `done` | 同上 |
| 週の上限、5 日 | 選択画面 | `blocked` | `unknown`(`choice dialog`)、利用上限と読まない |

Claude Code の文書([Wait for a usage limit to reset](https://code.claude.com/docs/en/interactive-mode#wait-for-a-usage-limit-to-reset))も、解除が 24 時間より先のときは自動の待ちが始まらず、利用上限の選択のメニューが解除の区間ごとに 1 回開くと書いている。

`CLAUDE_CODE_RETRY_WATCHDOG` を付けない座席では、解除が 5 日先の上限でも選択画面は開かなかった(1 回だけ試した)。

### 選択画面

```text
❯ run echo wd

  Ran 1 shell command
  ⎿  You've hit your weekly limit · resets Jan 6 at
     5:19pm (Asia/Tokyo)

▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔▔
  What do you want to do?

  ❯ 1. Stop and wait for limit to reset
    2. Upgrade your plan

  enter to confirm · esc to cancel
```

- 選択肢は 2 つのときと 3 つのときがあった。3 つのときは、2 番が `Wait here, then continue automatically at Jan 6 at 5:17pm`、3 番が `Upgrade your plan` だった。1 番はどちらも `Stop and wait for limit to reset`。
- `claude agents --json` の状態は `waiting`、`waitingFor` は `dialog open`。
- 今の `ralph org resume` は、herdr が `blocked` と報告する座席を、画面を読まずに飛ばす。
- Esc を 1 回押すと選択画面が閉じ、上限の行と空の入力欄が残った。1 番を選んでも同じ画面になった。この画面は今の判定で「止まった」と読める。
- Esc から 0.35 秒後の読みでは、選択画面は消え、herdr はまだ `blocked` だった。0.67 秒後には `idle` に変わった(1 回の計測)。
- 2026-11-07 の記録(`org-seat-resume-live-2026-11-07.md`、2.1.312)では、同じ設定の座席が週の上限で止まったとき、選択画面は出ていない。

### 自動の待ちを取り消した画面

`Continuing automatically at …` が出ているときに Esc を押すと、footer の 2 行が消え、会話の最後に次の行が足された。

```text
∷ Usage limit reached · set to continue
  automatically at 7:15pm

∷ Automatic continue cancelled ·
  /rate-limit-options to wait again
```

今の判定は `unknown`。取り消すのは人の操作なので、座席がひとりでにこの画面になることはない。

## 4. ほかに見えたこと

- 起動から間もない座席では、入力欄の罫線のすぐ上に、右に寄せた `◐ medium · /effort` の行が出た。この行が最後のまとまりになるので、上限で止まった画面が `unknown` になった。同じ座席を後で読むと行は消えていて、「止まった」と読めた。
- 返事が、字下げした段落で `∷ API Error: Connection refused` を引用した画面を作った。Claude Code は返事の 2 段落目以降を 2 桁字下げして描く。CLI が出す `∷` の行は 1 桁目から始まる。

## 確かめていないこと

- 本物の利用上限の画面。文と形が偽の 429 と同じかどうか。
- Opus と Sonnet の上限の画面。
- 幅の広い pane と、再試行の行が 2 段に割れるほど狭い pane。
- 画面を直したあとの `ralph org resume`。計画の最後のスライスで確かめ、別の記録に書く。
