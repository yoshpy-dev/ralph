# レビュー: runtime-check の直しと S5(途中)

- 日付: 2027-01-01
- TASK_ID: review-fixes-s5
- 計画: `docs/plans/active/2027-01-01-runtime-check.md`
- 範囲: `1a77fef2..209b57df`(`d00fb172` と `c2b2610b` は S1・S2 の所見と PR の雛形、`d22fed17` は S3・S4 の所見、`209b57df` は S5)
- HEAD: `209b57df835aacdeeb33716262b0dd2ac0e3e886`
- BASE: `b9ad7acee85c9a83e326160e57649fc7b11da37b`(`origin/main` との merge-base)

## 結論

静的検査は通りました。前の 2 つの report の所見は、直さないと決めた S1・S2 の L5 を除いて、すべて決めたとおりに直っています。

新しい所見は CRITICAL 0 件、HIGH 0 件、MEDIUM 1 件、LOW 1 件です。MEDIUM は、機能が壊れたときに残す証拠が、最後に動いた手順の出力で上書きされることです。見本の枠にある不具合で、前回のレビューで見落としていました。S6 の試行が見本を写して使うので、その前に直すことを勧めます。

S5 の確認は、利用者の設定にも、動いている ralph org にも触りませんでした。claude、codex、herdr、gh、node、mise のない環境に似せても同じ結果です。

範囲の外では、`ralph init` が質問の途中で SIGTERM を受けると、途中の答えのままファイルを書き出すことが分かりました。この差分より前からの挙動なので、別の issue にすることを勧めます。

Merge: まだ判断しない(途中のレビュー)。

## ゲート

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2027-01-01-135927.log` |

検査の前も後も HEAD は `209b57df` です。始めたときに未コミットのファイルはなく、終わったときには implementer が直している `tests/test-runtime-check.sh` の変更がありました。検査の途中で読まれた可能性がありますが、結果は pass です。`209b57df` だけを取り出した clone でも、関係する `shellcheck` は通りました。

所見の裏を取るために、`209b57df` を repo の外へ clone して、次を動かしました。

| テスト | 結果 |
|---|---|
| `tests/test-runtime-check.sh`(macOS の `sh`) | 535 件が通り、失敗 0 件 |
| 同じテスト(`sh` を `dash` に替える) | 532 件が通り、失敗 0 件、skip 2 件 |
| `go test ./internal/scaffold/` | 通過 |
| `check-skill-sync.sh`(root と templates)、`check-sync.sh`、`check-template-purity.sh`、`check-pipeline-sync.sh` | 通過 |
| `.ralph/local/test.d/runtime-check-cli.sh` | 通過。2 回目からは 2〜3 秒 |

## 前の所見の判定

### S1・S2(`review-2027-01-01-runtime-check-reviewer.md`)

| 所見 | 判定 | 確かめたこと |
|---|---|---|
| M1 並んだ答えが消える | 直った | 6 つの `answer` を同時に動かして 5 回とも 6 件が残る。`none` と `proposed` の同時も 5 回とも `none` が残る |
| M2 重なった行の順番 | 直った | `none` と `built` が並ぶ記録に別の名前を `save` しても、`built` が有効なまま |
| M3 節が途中で止まっても合格 | 直った | B 節の先頭で止めた写しが `every section ran to its end` で失敗し、exit 1 |
| L1 `prove` のあとに残るプロセス | 直った | 終わるよう頼まれてから増やす例のテストが通る。見つけられない場合はコメントにある |
| L2 読めない記録の置き換え | 直った | `cannot read ...` で断り、元の行は残る |
| L3 置き場所への出力 | 直った | `prove` が変わったファイルの名前を出して断り、控えを書かない |
| L4 TOML の見出し | 直った | `[target.'cfg(unix)'.dev-dependencies]` と `[tool.hatch.envs."py{310,311}"]` の依存を拾わない |
| L5 `check-plan` と `<!--` | 対象外 | 直さないと決めた |
| L6 引用符がある名前 | 直った | `prove` がファイルの名前を出して断る |

### S3・S4(`review-2027-01-01-runtime-check-s3-s4.md`)

| 所見 | 判定 | 確かめたこと |
|---|---|---|
| H1 `CSI Z` | 直った | 前回の bubbletea v2 のプログラムで、画面が tmux と同じ `one second` / `two gamma` になる |
| M1 選ばない構成まで chosen | 直った | `SKILL.md` の手順が、選ばれた名前を `chosen`、ほかを `none` にする。`/plan` にも取り消す手順がある |
| M2 計画から「Build」への道筋 | 文は直った | スキルの説明と `/plan` の手順 6・7 にある。実際に進むかは S6 で見る |
| M3 `drive-terminal` のテスト不足 | 直った | 分岐を 1 つずつ消した 38 通りすべてにテストが気づく(前回は 37 通り中 11 通り) |
| L1 終わった手順の番号 | 直った | 終わった手順は一覧から外れ、プロセスが残る組は外れない。テストが両方を見る |
| L2 dash での片付け | 決めたとおり | 見つけられないことをコメントに書いた |
| L3 人のいない実行 | 直った | `proposed` も `answer` も動かさないこと、承認済みの計画から作るのは提案に当たらないことを書いた |
| L4 知らない種類のアプリ | 直った | `SKILL.md` と手順書に 1 文ずつある |
| L5 上限 1 秒のテスト | 直った | 上限が 3 秒になった |

H1 の直しで、tmux と画面を比べた 107 通りのうち違うものは 19 通りから 18 通りに減りました。消えたのは `CSI Z` の 1 通りで、残りは直す前と同じです。18 通りのうち 5 通りは、前の report に書いた意図した差と行末の扱いです。13 通りは無作為に作った例で、11 通りが `CSI b`(直前の文字の繰り返し)を含みます。原因は 1 つずつ切り分けていません。

## 所見

行番号は `209b57df` のものです。

### S5-M1(MEDIUM): 残した証拠に、壊れた機能の出力がない

- 場所: `.ralph/local/test.d/runtime-check-cli.sh:194`、`.claude/skills/runtime-check/samples/cli.sh:194`、`.claude/skills/runtime-check/samples/server.sh:194`(写しも同じ)
- 内容: `run` は、どの手順の出力も同じ `$tmp/evidence/step.log` に書きます。機能が壊れても確認は次の機能へ進むので、最後の機能の出力だけが残ります。
- 起きたこと: `upgrade` だけを壊すと、残った `step.log` は `ralph doctor` の出力で、`upgrade` の理由は 1 行もありませんでした。`init` を壊したときも同じです。
- 影響: 読む人は `evidence:` の行に従って、問題のない `doctor` の結果を開きます。壊れた機能の出力は、検査のログに出る最後の 20 行しか残りません。`.ralph/local/runtime-check/README.md:54` の「the output of the steps is kept」と、`SKILL.md:113` の「`evidence:` names the directory with the rest」にも合いません。
- 直し方の案: 手順ごとに `$tmp/evidence/<機能>.log` のような別の名前で残す。`last_said` と `show_logs` は、いま動いた手順のログだけを読む。複数の機能のうち先のものだけを壊し、残った証拠にその理由があることをテストで見る。
- `server.sh` は同じ行をコードで確かめただけで、動かしてはいません。

### S5-L1(LOW): 言語パックを足すと、`init` が壊れていなくても落ちることがある

- 場所: `.ralph/local/test.d/runtime-check-cli.sh:302`
- 内容: 手順は `key down` を 1 回押して `> • golang` を待ちます。一覧は名前の順なので、`dart` と `golang` のあいだに入る名前のパックを足すと、カーソルは別の行に止まります。
- 起きたこと: `elixir` を足した clone で、`broken: init: expected "> • golang" on the screen within 60s` になりました。
- 直し方の案: `key down` を `type /golang` に替え、`wait > • golang` のあとに `key enter` を足して、一覧を絞り込んで選ぶ。同じ clone で、この形は 3 つの機能とも通りました。画面が失敗の文と一緒に出るので、直さずに残しても原因は分かります。

## 範囲の外で見つけたこと

`ralph init` は、設定の質問(2 つ目のフォーム)の途中で SIGTERM を受けると、残りの質問を既定の答えで済ませたことにして、ファイルを書き出します。`Have the other AI check each plan` に答えた直後に止めると、プロジェクトに 13 個の項目ができました。1 つ目のフォームの途中では何も書きません。

理由はコードから次のように読みました。bubbletea v2 は SIGTERM を通常の終了として扱い、huh v2 の `Run` は誤りを返しません。`internal/cli/init.go` の `runInitInteractive` は誤りの有無だけを見て `executeInit` に進みます。

`internal/cli/` はこのブランチで変わっていないので、前からの挙動です。S5 の確認には次の影響があります。`init` が途中の質問で上限に達すると `drive-terminal` が SIGTERM を送り、作りかけのプロジェクトで `upgrade` と `doctor` が `ok` になることがあります。`init` は `broken` と出て終了コードも 1 なので、失敗は見逃しません。

## とくに見るところへの答え

**利用者の設定や動いている ralph org に触らないか。** 触りません。外のコマンドの呼び出しを記録すると、ralph が呼んだのは git と `herdr status server --json` の 1 回だけでした。どちらも `HOME` は一時のもので、herdr はその下の接続先を見て `not_running` と答えます。動いている herdr のプロセスは前後で同じです。`ralph org`、gh、本物の claude と codex は呼んでいません。`XDG_CONFIG_HOME`、`CODEX_HOME`、`CLAUDE_CONFIG_DIR`、`ZDOTDIR`、`GIT_CONFIG_GLOBAL` に目印の場所を指しても、そこには何も書かれませんでした。利用者の環境で動くのは `go build` と python3 の場所を調べる 1 行だけです。

**CI で同じ結果になるか。** 似せた環境では同じです。`sh` を dash にし、`PATH` を go、git、python3 と `/usr/bin:/bin` だけにして、`LANG` をなくし、外への通信を止めて動かしました。3 つとも `ok` で、3 秒でした。Ubuntu では動かしていないので、PR の CI で確かめてください。

**`init` の質問が変わったときに、直す場所が分かるか。** 分かります。質問の文を 1 つ変えると、次の行とその時点の画面が出ました。

```
runtime-check: broken: init: expected "┃ Have the other AI review each change" on the screen within 60s, got "←/→ toggle • shift+tab back • enter next • y Yes • n No"
```

`run-verify.sh` は直前にスクリプトのパスを出し、`README.md:41` は `init()` の手順を直すと書いています。気づくまでに 60 秒かかります。

**壊していないのに落ちることがあるか。** 見つけたのは S5-L1 だけです。2 本を同時に動かすと両方が通り、一時フォルダも残りませんでした。秒数を決めて待つところはなく、画面の文字を待ちます。起動の上限 60 秒には `go build` が入りますが、Go のキャッシュを空にして並列を 2 に絞っても、全体で 13 秒でした。CI では Go の検査が先に動くので、キャッシュがある状態で始まります。ほかの重い処理と重なったときの余裕は、負荷試験をしない決まりなので測っていません。

## 受け入れ基準

| 基準 | 判定 | 根拠 |
|---|---|---|
| AC1、AC4、AC5、AC6 | 満たす | 前回までの判定のまま。直したあとのテストも通る |
| AC7 | CI を除いて満たす | ほかの検査を外した clone の `run-test.sh` で ralph 自身の確認が走り、壊していなければ exit 0、`doctor` を壊すと exit 1。失敗する確認を置いた一時リポジトリでも、終了コード 1、3、4 のどれでも exit 1。gate は `internal/org/gate.go:39` の `run-test.sh`、CI は `run-verify.sh` を通る。CI の実行は PR で見る |
| AC8 | ralph 自身の分は満たす | 控えの 3 行が、コミットした中身のハッシュ `5302546a` と一致する。別の壊し方でも 3 つの `prove` が通り、挙がった名前はその機能だけだった。Web の見本は S6 |
| AC9 | 満たす | ralph 自身では、ビルドできないコードで `app did not start`(3)、壊した機能で `broken`(1)。見本の 4 つの終わり方と上限はテストが見る |
| AC2、AC3、AC10、AC11 | S6 で決まる | 試行の記録がまだない |

`upgrade` はブロックを戻さないように、`init` は CI の答えを取り違えるように、`doctor` は管理ブロックの検査がいつも違反になるように壊しました。

## 差分の質

命名、読みやすさ、不要な変更、誤字、null の扱い、デバッグの残り、秘密情報、例外処理、security、保守性について、上の所見のほかに指摘はありません。`.ralph/local/` の枠と `drive-terminal` は見本と同じ中身で、スキルの 4 つの写しと templates の写しも一致しています。手元の絶対パスやメールアドレスは入っていません。

計画に `- Runtime check:` の行がないことと、見本とのずれの検査がまだないことは、TASK の指示どおり所見に数えていません。

## 確かめていないこと

- Ubuntu と GitHub Actions での実行
- `ralph org gate` を通した実行(コードで経路を確かめただけ)
- `03b723fc` と、作業ツリーにある未コミットの直し(範囲の外)
- スキルに従ったモデルの実際の動き(S6)
- xterm など、tmux のほかの端末との比較
