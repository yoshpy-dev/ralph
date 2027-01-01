# 新しい画面で止まった座席を `ralph org resume` で続ける、実機の確かめ(2027-01-01、#389)

計画 `docs/plans/active/2027-01-01-resume-new-screen.md` の S6(AC7)の記録。この branch のコミット「feat: close the usage limit menu and resume the seat」を build した `ralph` を、分離した herdr で動かした。画面の形は、計画の前に採った記録 `claude-error-screens-probe-2027-01-01.md` にある。

1〜3 は、Esc のあとの待ちの上限が 5 秒だったときの記録である。この結果を受けて上限を 10 秒に延ばし(S7)、同じ日に測り直した。その結果は 4 にある。今の上限は 10 秒である。

## 結果

- 通信断で止まった座席は、`ralph org resume` で続き、頼んだ作業を終えた。API は本物。
- 利用上限の選択画面で止まった座席には、Esc 1 回で画面を閉じたあと、続行の文が届いた。上限が 5 秒のとき、6 席で 3 周、合わせて 18 回のうち 17 回。残りの 1 回は 5 秒に収まらず、何も打たずに `failed` になった。その座席は、もう一度の resume で続いた。
- 背景のコマンドを残した座席は、Esc から打つまでに 3.5〜4.9 秒かかった。5 秒の上限では余裕が小さかった。
- 上限を 10 秒にしたあとは、背景のコマンドか Monitor を残した 6 席で 2 周、12 回のすべてで続行の文が届いた。機械が混んでいた 1 周目の 3 回は、Esc から打つまでに 5.1〜5.6 秒かかった。
- 下書きのある座席と、自動の待ちの座席には、何も打たなかった。
- 本物の利用上限の画面は見られなかった。利用上限は、どれも偽の API サーバーの 429 で起こした。

## 環境と分離

- macOS 26.5、herdr 0.7.5、Claude Code 2.1.358、モデルは Haiku 5.5。
- `docs/recipes/isolated-herdr-server.md` のとおり、`/tmp` の下の専用のディレクトリに、herdr の server、台帳、agmsg の写し、横断の見張りを置いた。動いている org の座席と台帳には触れていない。
- 環境は 2 つ作った。ralph は動いている server の `CLAUDE_CONFIG_DIR` を使って Claude Code の状態を読むので、設定が違えば server も分ける必要がある。
  - 本物の API の側。ログイン済みの設定と、手元の CONNECT プロキシ(`HTTPS_PROXY`)を使う。org は 1 つ、座席は 1 つ。
  - 偽の API の側。空の設定と偽の token で、`ANTHROPIC_BASE_URL` を `127.0.0.1` のサーバーに向ける。org は 8 つ、座席は 1 つずつ。
- `ralph.toml` は `api_wait_minutes = 1`、`interval_seconds = 15`、`stall_minutes = 1`、`watcher_enabled = false`。
- 時刻は、ralph が呼ぶ `herdr` と `claude` の前に、呼び出しの始まりと終わりを書き残す包みを置いて測った。1 周目と 2 周目は、herdr の状態と `claude agents --json` を読み続ける観測も並べた。

## 1. 通信断で止まった座席

プロキシを止めてから、座席に「`done.txt` を作って DONE と答える」作業を送った。

1. 再試行のあいだ、画面は `✻ Connection refused — a firewall or proxy may be blocking it (ECONNREFUSED) · retrying in 4s · attempt 5/6`。resume の結果は `waiting`(`herdr reports working`)。
2. 送ってから 38 秒で手番が終わり、herdr は `idle` になった。画面は次の形で、`--dry-run` は `would_resume` を出した。

   ```text
   ∷ API Error: Connection refused — a firewall
     or proxy may be blocking it (ECONNREFUSED)

   ─────────────────────────────────────────────────────
   ❯ Send a message to try again
   ─────────────────────────────────────────────────────
   ```

3. プロキシを戻して `ralph org resume` を打った。1.9 秒で `resumed` が出た。
4. 5 秒ほどで `done.txt` ができ、中身は `ok`。座席は `DONE` と答えて手番を終えた。

`docs/specs/2026-11-07-org-seat-resume.md` の AC-10 が残していた「座席が続きを最後まで進める」も、これで確かめた。

## 2. 利用上限の選択画面

解除が 5 日先の週の上限を、429 で返した。`api_wait_minutes = 1` の再試行が終わると、6 席とも選択画面になった。

| | herdr | `claude agents --json` |
| --- | --- | --- |
| 再試行のあいだ | `working` | 見ていない |
| 選択画面(Esc の前) | `blocked` | `waiting`、`dialog open` |
| Esc のあと、何も残していない座席 | `idle` か `done` | `idle` |
| Esc のあと、背景のコマンドを残した座席 | `idle` か `done` | `busy` |

- 再試行のあいだ、resume は `waiting for the usage limit to reset: ✻ Weekly limit reached · retrying in 47s (Jan 6 at 7:15pm) · attempt 1/6` を出し、何も打たなかった。
- 選択画面では、`--dry-run` が 6 席とも `would_resume` を出した。
- 見張りは、この 6 席と自動の待ちの 1 席を `usage_limited` の件にした。件の文は `⎿ You've hit your weekly limit · resets Jan 6 at 7:16pm (Asia/Tokyo)` のように、解除の時刻を含む。
- 続行の文のあとも、背景のコマンドは動いていた。

### Esc のあと、状態が変わるまで

1 周目に観測した 4 席では、herdr は Esc から 0.07〜0.24 秒で `blocked` を抜けた。`claude agents --json` は、Esc のあとに初めて読めた値(0.10〜0.22 秒)から `idle` か `busy` だった。

ralph の読みも合う。1 周目と 3 周目では、Esc の 0.03〜0.05 秒後の herdr はまだ `blocked` で、0.19〜0.36 秒後の 2 回目の読みでは、3 周目の 3 席を除いて変わっていた。その 3 席も、3 回目の読み(0.74〜0.79 秒)では変わっていた。2 周目は読みの間隔が開いたが、どの座席も 2 回目の読み(0.26〜2.69 秒)までに変わっていた。Claude Code の状態が、Esc のあとも `waiting` のままだった読みは、3 周を通して 1 回もない。

### Esc から続行の文を打つまで

| 周 | 座席 | 秒 |
| --- | --- | --- |
| 1(観測あり) | 何も残していない 3 席 | 0.25、0.28、0.30 |
| 1(観測あり) | 背景のコマンドを残した 3 席 | 3.54、3.96、4.20 |
| 2(観測と別の調べものあり) | 何も残していない 3 席 | 0.42、1.59、3.21 |
| 2(観測と別の調べものあり) | 背景のコマンドを残した 3 席 | 3.90、4.86、`failed` |
| 3(観測なし) | 背景のコマンドを残した 6 席 | 3.98、4.00、4.05、4.07、4.67、4.71 |

`busy` の座席では、ralph は止まった画面を初めて見てから 3 秒のあいだ画面が同じことを求め、約 0.75 秒ごとに見直す。初めて見るのが 0.2〜0.95 秒後なので、合わせて 3.5〜4.7 秒になる。

2 周目の `failed` では、1 回見たあと、2 回目の見直しの途中で 5 秒が過ぎた。ふだん 0.12〜0.14 秒の `claude agents --json` に、この周では最大で 1.5 秒かかっていた(呼び出しの始まりから終わりまで。前後の待ちを入れると約 1.8 秒)。計測の負荷が重なった回だが、座席の多い機械でも同じことは起こりうる。出た文は次のとおり。

```text
failed   b1/w  claude  pressed Esc once to close the usage limit menu, but 5s later it was not safe to type: claude agents --json: busy; the screen was not the same on two reads 3s apart; nothing was typed and Enter was not pressed; read the pane with ralph org read --org-id b1 --seat w
```

終了コードは 1。選択画面は閉じていて、上限の行の下に空の入力欄が残っていた。もう一度 `ralph org resume` を打つと続いた。

5 秒は計画で承認された値なので、この確かめでは変えず、延ばすかどうかを leader に問い合わせた。そのあと計画を直し、10 秒にした(4)。

### 送信の確かめ

17 回のうち 16 回で `the submit was not confirmed` の `note:` が出た。画面では、どの座席も続行の文を受けて返事を終えていた。偽の API はすぐに返事を終えるので、herdr が手番の始まりを報告する前に終わったとみられる(確かめていない)。本物の API の 1 では出なかった。

## 3. 何も打たない座席

| 座席 | 画面 | resume の結果 |
| --- | --- | --- |
| 下書きがある | `∷ API Error: …` の下の入力欄に「下書きです。まだ送らないで」 | `skipped`、`unknown screen: input box has text, and not all of the text is dim, as a suggestion of Claude Code's is` |
| 自動の待ち | 入力欄の下に `⚠ Usage limit reached · limit resets 9:16pm` と `Continuing automatically at 9:16pm` | `waiting`、`waiting for the usage limit to reset: …` |

3 周とも、ralph がこの 2 つの pane にキーか文字を送った回数は 0。最後に読んだ画面でも、下書きと自動の待ちが残っていた。

## 4. 上限を 10 秒にして測り直す(S7)

コミット「fix: tell the usage limit menu from a dialog below a quote of it」に S7 の直し(待ちの上限を 10 秒にする)を入れて build した `ralph` で、2 の偽の API の側と同じ環境を作り直した。座席は 6 つで、3 つは `run_in_background` のコマンド(`sleep 900`)を、3 つは Monitor(`sleep 901`、期限 20 分)を残して、利用上限の選択画面で止めた。観測は並べていない。

12 回とも、Esc の前は herdr が `blocked`、`claude agents --json` が `waiting`、`dialog open`。Esc のあとは `idle` か `done` と、`busy` になった。Monitor を残した座席も、背景のコマンドを残した座席と同じ動きである。

Esc から続行の文を打つまでの秒数。

| 周 | 座席 | 秒 | 平均負荷(1 分) |
| --- | --- | --- | --- |
| 1 | 背景のコマンドを残した 3 席 | 4.59、4.64、5.62 | 打つ前 36、打ったあと 23 |
| 1 | Monitor を残した 3 席 | 4.94、5.11、5.53 | 同じ |
| 2 | 背景のコマンドを残した 3 席 | 4.01、4.13、4.73 | 打つ前 13、打ったあと 8 |
| 2 | Monitor を残した 3 席 | 3.33、4.02、4.64 | 同じ |

- 12 回とも `resumed` で、`failed` はない。終了コードは 2 周とも 0。
- 1 周目は、この確かめと関係のない仕事で機械が混んでいた。見直しの間隔が、ふだんの約 0.75 秒から最大 1.6 秒まで延びている。上限が 5 秒のままなら、5 秒を超えた 3 席は `failed` だったとみられる。
- 座席ごとに、ralph が送ったのは 1 周につき Esc 1 回、続行の文 1 回、Enter 1 回だった。
- 続行の文のあとも、背景のコマンドと Monitor は 6 つとも動いていた。画面の下の行には `1 monitor` か `1 shell` が残っていた。
- `the submit was not confirmed` の `note:` は、12 回のうち 9 回で出た。画面で確かめた 2 席(背景のコマンド 1、Monitor 1)は、文を受けて返事を終えていた。

## 確かめていないこと

- 本物の利用上限。選択画面も自動の待ちも、偽の API サーバーで起こした。
- 背景の subagent を残した座席。`busy` になるもののうち、試したのは背景のコマンドと Monitor だけ。
- 10 秒の上限を使い切って `failed` になるところ。実機では起きず、短い上限を渡したテストで見ている。
- headless の director、leader、codex の座席。
- 選択肢が 3 つの画面。この確かめで出たのは 2 つの画面だけで、3 つの画面は前の記録の fixture で見ている。

## 片付け

- org をすべて disband し、`ralph org watch --all --stop` のあと、`ralph status` は両方の環境で `org watch: not running` を出した。
- herdr の server、偽の API サーバー、プロキシを止めた。プロセス、18396 番と 18765 番の待ち受け、専用のディレクトリを開いているプロセスは残っていない。
- 専用のディレクトリは 2 つとも消した。4 で作り直した 1 つも、同じ手順で止めて消した。
- ログイン済みの設定ディレクトリに、座席のセッションの記録が 1 つ残っている。フォルダの信頼の項は前の確かめのものを使い、足していない。
