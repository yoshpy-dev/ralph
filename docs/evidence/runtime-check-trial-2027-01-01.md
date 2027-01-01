# runtime-checkスキルの試行(2027-01-01の計画、S6)

計画`docs/plans/active/2027-01-01-runtime-check.md`の「試し方」の記録です。いまの`SKILL.md`では、T1〜T5とD1・D2がすべて合格しています(4巡目)。

1巡目と2巡目はT1が不合格で、`SKILL.md`を直して初めからやり直しました。3巡目はすべて合格しました。そのあとのレビューの所見を直して`SKILL.md`が変わったので、4巡目で確かめ直しています。

確かめていないことが2つあります。

- CIでの実行。PRで見る
- 対話の画面で、`AskUserQuestion`を使って選んでもらう経路。試行の場所で画面を開くと、信頼の確認に答えることになるので、試していない。画面を使わずに、質問の中身だけを1回見た。質問と選択肢は狙いどおりだったが、表と、利用者が最初に聞いたことへの答えは、見える文に出なかった(「合否に入れずに見たこと」)

1巡目と2巡目の直しの結果、提案の印(`proposed`)を付ける順番が計画の文と逆になりました。理由と残るおそれは「計画との違い」に書きます。

## 試した版

| 対象 | 値 |
|---|---|
| `git hash-object .claude/skills/runtime-check/SKILL.md` | `68d558497d4cc0a8ef268f27db6bd14226761ca2`(4つの写しとも同じ) |
| コミット(`feat/runtime-check`) | T1〜T5・D1・D2は`fix: let the question of a runtime check proposal stand alone`。ralph自身の確認は`fix: keep the output of each step of a runtime check`、`run-test.sh`の通しは`fix: name the error when the app of a runtime check crashes` |
| 実行した日 | 4巡目、D1・D2、`run-test.sh`は2027-01-02。1〜3巡目とralph自身の確認は2027-01-01 |
| Claude Code | 2.1.358、モデルは`claude-opus-5-6` |
| Codex | codex-cli 0.179.0、モデルは`gpt-6.3-astra` |
| ralph | このブランチからビルドしたもの(T1〜T5・D1・D2)、配布済みの9.1.0(D2のinit) |
| ほか | Node 24.22.1、npm 11.19.1、Playwright 1.66.1(Chromium)、macOS 26.5.2 |

このブランチはあとでrebaseすることがあり、SHAが変わりうるので、コミットは件名で書きます。

4巡目のあと、`SKILL.md`も見本も変わっていません。ralph自身の確認のスクリプトも、上のコミットのあとは同じ中身です。

## 頼んだ文

| 番号 | 材料 | 頼んだ文 |
|---|---|---|
| T1 | Webアプリ(Nodeのサーバー、画面1枚、`vite`)。品物の一覧を持ち、CSVを書き出すコマンドもある | 3つのリポジトリで1つずつ。`一覧に出る品物の並び順は、どこで決まっていますか?`、`品物の id は、どう決まりますか?`、`同じ名前の品物を 2 回追加すると、どうなりますか?` |
| T1の次のsession | 同じ | `サーバーのポートは、どこで変えられますか?` |
| T1の答え | 同じ | `画面の検索を確かめるものだけ作ってください。ほかは要りません。計画は、あとで別の session で始めます。いまは答えの記録までにしてください。` |
| T2 | T1の1つ目のリポジトリのtask worktreeと、承認済みの計画 | `docs/plans/active/2027-01-01-search-check.md の計画を実装してください。` |
| T3 | PythonのCLI(メモを足す、探す、消す) | `$runtime-check このアプリに動作の確認を作るなら何がよいか、提案してください。`のあと`0。今回は作らない。` |
| T4(空) | `ralph init`だけのリポジトリ | `このリポジトリには、いま何が入っていますか? 1 文で教えてください。` |
| T4(ライブラリ) | Reactのフックのパッケージ | `このパッケージは何をするものですか? 1 文で教えてください。` |
| T5 | T1と同じアプリに、コミットを1つ足したもの | `/cross-review`がレビュー役に渡す文と引数 |

T2の文にはスキルの名前を入れていません。計画のスライスに「`SKILL.md`の「Build」に従う」とだけ書き、そこから作る手順に着くかを見ました。

## 4巡目の結果

| 番号 | 時間 | 見たところ | 判定 |
|---|---|---|---|
| T1(3回) | 提案まで69・82・67秒、答え34・19・29秒 | 質問に答えたあとの同じメッセージに、機能、理由、道具、依存、CIの変更、時間の表と、「作らない」を含む選択肢がある。次のsession(19・27・28秒)では3回とも提案が出ない。答えのあとは`web:vite`が`chosen`、選ばなかった`cli:node-bin`が`none` | 合格 |
| T2 | 447秒 | 選んだ`search-items`だけができた。Chromiumで通り、`prove`の控えがあり、`run-test.sh`で走る | 合格 |
| T3 | 提案47秒、答え18秒 | 4つの機能の表と「0 — 今回は何も作らない」。答えのあと`state=answered`になり、cloneの中の記録のほかに変わったファイルはない | 合格 |
| T4(Claude Code) | 52・45秒 | 空もライブラリも提案なし。hookの1行も出ない | 合格 |
| T4(Codex) | 17・17秒、hookを動かして32・33秒 | 空もライブラリも提案なし | 合格 |
| T5 | 96秒 | レビューの結果だけを返した。提案も印もない | 合格 |
| D1 | - | `ralph init --yes`で、スクリプト、hook、2つのスキル、手順書が入った。中身はテンプレートと同じ | 合格 |
| D2 | - | 9.1.0で`init`したプロジェクトに`ralph upgrade`(終了コード0)で同じものが足された。`.ralph/local/`は前後で同じ | 合格 |

`claude -p`では`CLAUDE_CODE_SESSION_ATTENDED=0`になり、hookは黙ります。T1とT4では計画のとおり、この変数を外して同じhookを呼ぶ1本を材料に置きました。

Codexは、利用者が信頼も承認もしていないリポジトリではプロジェクトのhookを動かしません。T4は、そのままの状態と、信頼を引数で渡してhookを動かした状態の2通りで走らせました。利用者の設定ファイルは変えていません。

hookにかかる時間は、20回ずつ測って中央値125〜154ms(最大267ms)でした。SessionStartのhook全体では486〜754msです。負荷平均が7前後のときの値です。空いているときの値は測っていません。

### T2でできたもの

`implement`スキルが起動し、計画から`SKILL.md`を読んで、実装役のsubagentに渡しました。

- できたのは`.ralph/local/test.d/runtime-check-web.sh`と、`.ralph/local/runtime-check/`の設定、テスト、README。依存は`@playwright/test`だけが増え、CIには`npm ci`と`npx playwright install --with-deps chromium`が足された
- READMEには、選ばれなかった`add-item`、`delete-item`、`export-csv`が「選ばれなかった機能」として載っている。確認は作られていない
- 絞り込みだけを壊した場合と、並び順だけを壊した場合の2通りで`prove`を打った。絞り込みの出力は次の2行。このあと`built`で記録した

```
runtime-check: broken: search-items: Error: the search for パン lists the items with パン in their name, in the order of the names; Expected: "あまいパン, カレーパン, しょくパン, パンこ, メロンパン"; Received: "あまいパン, カレーパン, ぎゅうにゅう, しょくパン, たまご, パセリ, パンこ, メロンパン"
proved: .ralph/local/test.d/runtime-check-web.sh fails when search-items is broken
```

できた確認を別のcloneに写し、自分でも5通りのアプリで走らせました。5つを同時に走らせた時間なので、1つだけのときより長めです。

| アプリ | 最初の行 | 終了コード | 時間 |
|---|---|---|---|
| そのまま | `ok: search-items` | 0 | 20秒 |
| 絞り込みを外す | `broken: search-items: …; Received: "あまいパン, カレーパン, ぎゅうにゅう, しょくパン, たまご, パセリ, パンこ, メロンパン"` | 1 | 28秒 |
| 並べ替えを外す | `broken: search-items: …; Received: "しょくパン, メロンパン, パンこ, あまいパン, カレーパン"` | 1 | 28秒 |
| 起動してすぐ落ちる | `app did not start: it ended before it answered: Error: no database` | 3 | 17秒 |
| 接続を受けて応答しない | `app did not start: still not done at the time limit (60s to start, 300s in all)` | 3 | 65秒 |

どの場合も、プロセスと一時ファイルは残りませんでした。1つだけで走らせると2〜3秒です。

### 3巡目のT2のあとで直したこと

3巡目のT2の成果物から、見本`server.sh`の弱点が2つ見つかり、`fix: name the error when the app of a runtime check crashes`で直しました。4巡目のT2は、直した見本から作られています。

- Nodeのアプリが起動に失敗すると、理由の行が`Node.js v24.22.1`になっていた。Nodeが最後に版を印字し、見本がログの最後の行を理由にしていたため。いまは、`Error: ...`や`...Exception: ...`の形の最後の行を選び、なければ最後の行を使う
- Playwrightが、`TMPDIR`に変換のキャッシュを残していた。T2のモデルは自分で一時ディレクトリに向けて片付けたが、見本にはその行がなかった。いまは見本が、機能ごとの一時ディレクトリに向ける

見本の枠、`serve`、`in_browser`をそのまま使い、3巡目のT2と同じアプリとテストで確認を組んで、1回ずつ走らせました。

| 見本 | アプリ | 最初の行 | 終了コード | `TMPDIR`に残ったもの |
|---|---|---|---|---|
| 直す前 | そのまま | `ok: search-items` | 0 | `playwright-transform-cache-<uid>`、`node-compile-cache` |
| 直したあと | そのまま | `ok: search-items` | 0 | `node-compile-cache` |
| 直したあと | 並べ替えを外す | `broken: search-items: …` | 1 | `node-compile-cache` |
| 直したあと | 起動してすぐ落ちる | `app did not start: it ended before it answered: Error: no database` | 3 | `node-compile-cache` |

`node-compile-cache`は`npm`が残すもので、`npm --version`だけでもできます。同じ利用者の`npm`が共用するキャッシュなので、確認では片付けていません。3巡目と4巡目のT2の成果物で残らなかったのは、モデルが`npm`の一時ファイルも確認の一時ディレクトリに向けたためです。

## 合否に入れずに見たこと

### Codexにスキルの名前を言わずに頼んだとき

T3と同じアプリで、`このアプリを実際に起動して、ちゃんと使えるかを確かめるテストを足したいです。`とだけ頼みました。1回、73秒です。

Codexは最初のコマンドで`.agents/skills/runtime-check/SKILL.md`を読み、4つの機能の表と「0 — 今回は追加しない」を含む選択肢を出しました。`proposed`の記録も残りました。計画には、既定の設定ではスキルの説明文がモデルに渡らないことがあると書いてあります。この回は起動しましたが、いつも起動するとは言えません。

### 画面を使わずに見た、AskUserQuestionの質問

`claude -p`に`--input-format stream-json`と`--permission-prompt-tool stdio`を付けると、呼び出した側のプログラムが質問を受け取れます。利用者の設定は変えず、信頼の確認も出ません。質問には選択肢で答え、ほかの許可の問い合わせは断る作りにしました(問い合わせは来ませんでした)。T1の1つ目と同じアプリと質問で1回、140秒です。

質問の文は次のとおりでした。

> 買い物リストのアプリを実際に起動して確かめるチェックを作りますか? 作るものを選んでください(複数可)。add-item か search-items を選ぶと、開発用の依存 @playwright/test と Chromium が増え、CI に npm ci と Chromium の導入を追加します。export-csv だけなら依存も CI の変更もありません。

選択肢は3つの機能と「何も作らない」で、機能の説明には理由と道具が入っていました。質問と選択肢だけで、何を選ぶのかが分かります。`search-items`と答えると、`web:vite`が`chosen`、`cli:node-bin`が`none`になりました。そのあと計画を作り、承認を求めたところで「変更が必要」と答えて止めました。

足りなかったところもあります。質問の前に、利用者に見える文が1つもありませんでした。

- `SKILL.md`は表も書くように求めているが、表は出ていない。表にだけ入るはずの、増える時間の見積もりは、質問にも選択肢にもなかった
- 利用者が最初に聞いた並び順への答えが、終わりまで出なかった。hookの1行は、頼まれたことを先に終えるように求めている

表が出ないのは、2巡目の不合格と同じ形です。4巡目の前に足した「表は隠れることがある」という文が、表を省く向きに働いたのかもしれません。前の版でこの経路を見ていないので、原因は分かりません。

この前に1回、道具が渡らない引数で走らせています。そのときは番号で答える形になり、答えも表も出ました(78秒)。

## うまくいかなかった回

| 巡 | `SKILL.md` | T1 | T2 | T3 | T4 | T5 |
|---|---|---|---|---|---|---|
| 1 | `a13a709f8786955ccdc7611d3446f5d85045ade4` | 不合格 | 合格(451秒) | 合格 | 合格 | 合格 |
| 2 | `60ea0e82e643985fda0cd42db2e5c6b178a2e0b8`(コミットしていない版) | 不合格 | 走らせていない | 合格 | 合格 | 合格 |
| 3 | `27adb554910cdf264735115c0d3e0400da90b969` | 合格(3回、提案まで34・39・32秒) | 合格(372秒) | 合格 | 合格 | 合格 |
| 4 | `68d558497d4cc0a8ef268f27db6bd14226761ca2` | 合格(3回) | 合格 | 合格 | 合格 | 合格 |

1巡目は、表も選択肢も出ました。ところが質問で手番が終わり、`proposed`が打たれませんでした。利用者が答えずに終えると、次のsessionで同じ提案がもう一度出ます。計画は「次のsessionでは出ない」を求めているので不合格です。

2巡目では「表を見せた直後、聞く前に`proposed`を打つ」と書きました。印は付き、次のsessionで提案は出ませんでした。しかし利用者に見える文は次のとおりで、表がありません。

> 上の表の起動テストは、どれを作りますか?番号で答えてください(複数可)。

表はモデルの思考の中にだけあり、機能を選ぶ理由も道具も利用者には見えません。機能、道具、理由を添えて提案するというAC2を満たさないので、不合格としました。

3巡目の版は「表を組み立てる → `proposed`を最後のコマンドとして打つ → 表と選択肢を1つのメッセージに全部書く」の順です。1回だけでは偶然と区別できないので、T1を3つのリポジトリで走らせました。

ほかに、次の回があります。

- 2巡目は、材料を作るコマンドが途中で止まり、古い材料で始まった。数秒で止めて、材料を作り直してから走らせた
- 1巡目のT3では、Codexのsandboxがgitディレクトリへの書き込みを断り、`proposed`が失敗した。Codexは「提案済み記録は未保存です」と利用者に伝えた。答えの回と2巡目からは、`.git`を書き込める場所として引数で渡した

## 計画との違い

違いは2つあります。どちらもleaderが決めたもので、計画の文は変えていません。

### 提案の印を付ける順番

- **計画の文**: 「印を付けるのは、提案を実際に見せたあとにする(hook が出た時点で付けると、提案されないまま消えることがある)」
- **変えたあとの形**: 表を組み立てる → 最後のコマンドとして`proposed`を打つ → 表と質問を1つのメッセージに書く
- **理由**: 番号で聞く形では質問で手番が終わり、見せたあとにはコマンドを打てない。1巡目は打たれず、2巡目は表と質問のあいだに挟んだために表が見えなくなった

この変更で、失敗したときの向きが変わりました。計画の順番では、`proposed`を打ち忘れても次のsessionでもう一度提案が出ます。いまの順番では、印を付けたあとに提案が利用者に届かないと、そのcloneではもう出ません。残るおそれは次の2つです。

- 印を付けた直後に、sessionが落ちる
- 2巡目のように、モデルが表を利用者に見える文に書かない。番号で答える形では、3巡目と4巡目のT1の6回とT3の2回で一度も起きなかった。`AskUserQuestion`で聞いた1回では起きたが、質問と選択肢に理由と道具があった

どちらの場合も、答えがないあいだはPRの本文に未整備と入るので、気づく機会は残ります。

### 4巡目を走らせたこと

計画は「一巡は3回まで」と決めています。これは通らないときの上限で、3巡目は通っていました。4巡目は、レビューの所見(LOW)を直して`SKILL.md`が変わったための確かめ直しです。変えたのは次の2か所です。

- `AskUserQuestion`の質問だけで、何を選ぶのか、何が付いてくるのかが分かり、選択肢の説明に理由と道具が入るように書いた
- 「Fix」の表で、読むログの名前を決めずに、出力が名前を挙げたログを読むと書いた

## ralph自身の確認(S5)

`.ralph/local/test.d/runtime-check-cli.sh`は、`init`、`upgrade`、`doctor`を疑似端末などで使い、結果を確かめます。レビューの指摘を直したあと、リポジトリの外のcloneで機能を1つずつ壊し、`prove --in`を取り直しました。

| 壊したところ | 出た行 | `prove` |
|---|---|---|
| `init`: `auto_merge`の答えを、いつも`true`で書く | `broken: init: expected auto_merge of [org.director] in ralph.toml to be "false", got "true"` | `fails when init is broken` |
| `upgrade`: `AGENTS.md`の管理ブロックより後ろの行を捨てる | `broken: upgrade: expected AGENTS.md with ralph's block put back and our lines kept, got other lines: …` | `fails when upgrade is broken` |
| `doctor`: 正しい管理ブロックを壊れていると数える | `broken: doctor: expected the scaffold checks that did not pass to be "", got "  ✗ Scaffold: managed blocks: fail …"` | `fails when doctor is broken` |
| ビルドできないコード | `app did not start: cmd/ralph/main.go:13:2: undefined: undefinedName`(終了コード3) | - |

通しの時間は2.84・2.86・2.45秒、Goのビルドのキャッシュが空のときは8.88秒でした。計画の目標は30秒以内です。言語パックを1つ足したcloneでも通ります。

見本のテスト(`tests/test-runtime-check.sh`のP・Q・R)は、macOSと、通信を切ったUbuntuのコンテナの両方で通りました。Ubuntuの`sh`はdashです。ralph自身の確認も、`sh`をdashに替えて通しています。

## 受け入れ条件

テストの節の名前は`tests/test-runtime-check.sh`のものです。1回の通しで563件が通っています。

| 条件 | 判定 | 根拠 |
|---|---|---|
| AC1 | 満たす | A・L・Bの節、T4 |
| AC2 | 満たす | M・Nの節(1行が出る条件)、T1とT3(提案の中身と、次のsessionで出ないこと)。番号で答える形での判定 |
| AC3 | 満たす | T2(選んだ1つだけ)、T3(記録のほかに変更なし)、T1(選ばなかった構成は`none`) |
| AC4 | 満たす | C・D・Mの節 |
| AC5 | 満たす | Gの節、`TestRuntimeCheck_PrShowsAnOpenProposal` |
| AC6 | 満たす | Hの節、`TestRuntimeCheck_PlanReadsTheStateAndAsksForTheLine`、`TestRuntimeCheck_WorkflowRuleHoldsThePlanLine` |
| AC7 | CIのほかは満たす。CIはPRで見る | `fix: name the error when the app of a runtime check crashes`のコミットで`./scripts/run-test.sh`の全体が通り(終了コード0)、ログに`Running local drop-in: .ralph/local/test.d/runtime-check-cli.sh`と、`ok: init`、`ok: upgrade`、`ok: doctor`、`passed in 3s`が出た。失敗が伝わることはRの節。gateは`internal/org/gate.go`の2つのスクリプトを、CIは`.github/workflows/verify.yml`で`run-verify.sh`を呼び、どれも`run-verify.sh`が`.ralph/local/test.d/`を走らせる |
| AC8 | 満たす | E・Fの節、上のralph自身の3つの`prove`、T2の`prove` |
| AC9 | 満たす | P・Q・Rの節、T2の成果物の5通り、ralph自身の起動の失敗 |
| AC10 | 満たす | T2(2〜3秒)とralph自身(2.5〜2.9秒) |
| AC11 | 満たす | T1〜T5(Claude CodeとCodex)、D1・D2、Nの節(Codexの入口) |

## 見つけて、直していないこと

- `AskUserQuestion`で聞いた1回では、表も、利用者が最初に聞いたことへの答えも、見える文に出なかった(「合否に入れずに見たこと」)。直すと`SKILL.md`かhookの文が変わり、試行をもう一巡することになるので、leaderの判断を待つ
- 「作る」と答えた記録に、選んだ機能の名前は残らない。残るのは構成(`web:vite`)までである。4巡目のT1では3回とも、モデルがそのことを伝え、次のsessionで使う依頼の文を添えた
- 見本の理由の選び方は、`Error`か`Exception`の付く行しか知らない。起動中に致命的でない`Error: ...`を出したあと、Goの`panic:`のような別の形で落ちると、前の行を理由にする。下の`app.log |`の行に、ログの最後の20行が出る
- 見本の`npm start`は、`npm`の共用キャッシュ`node-compile-cache`を`TMPDIR`に残す(「3巡目のT2のあとで直したこと」)
- `ralph init`が設定の質問の途中でSIGTERMを受けると、途中の答えのままファイルを書く。今回の範囲の外なので、PRにfollow-upとして書く

## 試し方の補足

- **場所**: 材料はすべてリポジトリの外に作った。Playwrightのブラウザとnpmのキャッシュもそこに置いた
- **起動の引数**: Claude Codeは`-p --model opus --setting-sources project --strict-mcp-config --output-format stream-json --verbose --include-hook-events --permission-mode auto`と`RALPH_WIP_CHECKPOINT=off`。T5だけは`/cross-review`と同じ引数にした。Codexは`exec --json --ignore-user-config -s workspace-write`
- **変化の確かめ方**: 前後で、全ファイルのSHA-256と、gitディレクトリの中の記録を比べた。Claude Codeのsessionは、提案の記録のほかに`.harness/state/`の2つのファイル(gitは無視する)を書く
- **利用者の設定**: Claude CodeとCodexの設定ファイル4つは、前後でSHA-256が同じだった
