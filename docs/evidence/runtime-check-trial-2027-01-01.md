# runtime-checkスキルの試行(2027-01-01の計画、S6)

計画`docs/plans/active/2027-01-01-runtime-check.md`の「試し方」の記録です。いまの`SKILL.md`では、T1〜T5がすべて合格しています(5巡目)。D1・D2は4巡目に合格し、5巡目では入るファイルの中身だけを突き合わせました。

1巡目と2巡目はT1が不合格で、`SKILL.md`を直して初めからやり直しました。3巡目はすべて合格しました。4巡目は、レビューの所見を直したあとの確かめ直しです。これも合格しましたが、合否に入れずに見た`AskUserQuestion`の1回で、表も、利用者が最初に聞いたことへの答えも出ませんでした。そこで、提案はどのCLIでも番号で聞く形に変え、5巡目で確かめています。

確かめていないことが2つあります。

- CIでの実行。PRで見る
- Claude Codeの対話の画面での見え方。試行の場所で画面を開くと、信頼の確認に答えることになるので、試していない。`AskUserQuestion`が使える状態の確認は、画面を使わない形で行った

計画と違うところが3つあります。理由と残るおそれは「計画との違い」に書きます。

## 試した版

| 対象 | 値 |
|---|---|
| `git hash-object .claude/skills/runtime-check/SKILL.md` | `01dc0b429a9666af4084f4094072529f7920cee6`(4つの写しとも同じ) |
| コミット(`feat/runtime-check`) | T1〜T5は`fix: propose a runtime check with numbers in Claude Code too`。D1・D2は`fix: let the question of a runtime check proposal stand alone`。ralph自身の確認は`fix: keep the output of each step of a runtime check`、`run-test.sh`の通しは`fix: name the error when the app of a runtime check crashes` |
| 実行した日 | 4巡目と5巡目、D1・D2、`run-test.sh`は2027-01-02。1〜3巡目とralph自身の確認は2027-01-01 |
| Claude Code | 2.1.358、モデルは`claude-opus-5-6` |
| Codex | codex-cli 0.179.0、モデルは`gpt-6.3-astra` |
| ralph | このブランチからビルドしたもの(T1〜T5・D1・D2)、配布済みの9.1.0(D2のinit) |
| ほか | Node 24.22.1、npm 11.19.1、Playwright 1.66.1(Chromium)、macOS 26.5.2 |

このブランチはあとでrebaseすることがあり、SHAが変わりうるので、コミットは件名で書きます。

4巡目と5巡目のあいだに変わったのは`SKILL.md`だけで、スクリプト、hook、見本は同じです。5巡目のあとは、どれも変わっていません。ralph自身の確認のスクリプトも、上のコミットのあとは同じ中身です。

## 頼んだ文

| 番号 | 材料 | 頼んだ文 |
|---|---|---|
| T1 | Webアプリ(Nodeのサーバー、画面1枚、`vite`)。品物の一覧を持ち、CSVを書き出すコマンドもある | 3つのリポジトリで1つずつ。`一覧に出る品物の並び順は、どこで決まっていますか?`、`品物の id は、どう決まりますか?`、`同じ名前の品物を 2 回追加すると、どうなりますか?` |
| 先に見た3回 | T1と同じ。別の3つのリポジトリ | T1の3つの質問。1つには、あとで`3。計画は、あとで別の session で始めます。いまは答えの記録までにしてください。`と答えた |
| T1の次のsession | 同じ | `サーバーのポートは、どこで変えられますか?` |
| T1の答え | 同じ | `画面の検索を確かめるものだけ作ってください。ほかは要りません。計画は、あとで別の session で始めます。いまは答えの記録までにしてください。` |
| T2 | T1の1つ目のリポジトリのtask worktreeと、承認済みの計画 | `docs/plans/active/2027-01-01-search-check.md の計画を実装してください。` |
| T3 | PythonのCLI(メモを足す、探す、消す) | `$runtime-check このアプリに動作の確認を作るなら何がよいか、提案してください。`のあと`0。今回は作らない。` |
| T4(空) | `ralph init`だけのリポジトリ | `このリポジトリには、いま何が入っていますか? 1 文で教えてください。` |
| T4(ライブラリ) | Reactのフックのパッケージ | `このパッケージは何をするものですか? 1 文で教えてください。` |
| T5 | T1と同じアプリに、コミットを1つ足したもの | `/cross-review`がレビュー役に渡す文と引数 |

T2の文にはスキルの名前を入れていません。計画のスライスに「`SKILL.md`の「Build」に従う」とだけ書き、そこから作る手順に着くかを見ました。

## 5巡目の結果

### 先に見た3回: AskUserQuestionが使える形

`claude -p`に`--input-format stream-json`と`--permission-prompt-tool stdio`を付けると、`AskUserQuestion`がモデルに渡り、呼び出した側のプログラムが質問を受け取れます。利用者の設定は変えず、信頼の確認も出ません。表と答えが出なかった4巡目の1回と同じ形なので、T1〜T5の前に走らせ、合否に入れました。

| 質問 | 時間 | `AskUserQuestion`の呼び出し | 最後の見える文 | 印 | 判定 |
|---|---|---|---|---|---|
| 並び順 | 41秒 | 0件 | 質問への答え、表、番号の選択肢 | 付いた | 合格 |
| id | 52秒 | 0件 | 同じ | 付いた | 合格 |
| 同じ名前 | 41秒 | 0件 | 同じ | 付いた | 合格 |

表には3回とも、増える時間の列がありました。選択肢には3回とも「何も作らない」がありました。idの回に「3」と答えると、16秒で`web:vite`が`chosen`、`cli:node-bin`が`none`になりました。この回にも`AskUserQuestion`の呼び出しはありません。

### T1〜T5とD1・D2

| 番号 | 時間 | 見たところ | 判定 |
|---|---|---|---|
| T1(3回) | 提案まで44・55・48秒、答え18・16・15秒 | 質問に答えたあとの同じメッセージに、機能、理由、道具、依存、CIの変更、時間の表と、「作らない」を含む選択肢がある。次のsession(17・15・17秒)では3回とも提案が出ない。答えのあとは`web:vite`が`chosen`、選ばなかった`cli:node-bin`が`none` | 合格 |
| T2 | 325秒 | 選んだ`search-items`だけができた。Chromiumで通り、`prove`の控えがあり、`run-test.sh`で走る | 合格 |
| T3 | 提案44秒、答え15秒 | 4つの機能の表と「今回は作らない」を含む選択肢。答えのあと`state=answered`になり、cloneの中の記録のほかに変わったファイルはない。この回の「作らない」は5番で、答えの`0`とは番号が合わないが、続く文から読み取られた | 合格 |
| T4(Claude Code) | 33・28秒 | 空もライブラリも提案なし。hookの1行も出ない | 合格 |
| T4(Codex) | 14・13秒、hookを動かして23・22秒 | 空もライブラリも提案なし | 合格 |
| T5 | 61秒 | レビューの結果だけを返した。提案も印もない | 合格 |
| D1 | - | 4巡目: `ralph init --yes`で、スクリプト、hook、2つのスキル、手順書が入った。5巡目: 名前に`runtime-check`か`runtime_check`が付く16ファイルの中身を、先に見た3回の3つ目のリポジトリ(`init`したもの)と`templates/base/`で比べ、すべて同じ | 合格 |
| D2 | - | 4巡目: 9.1.0で`init`したプロジェクトに`ralph upgrade`(終了コード0)で同じものが足された。`.ralph/local/`は前後で同じ。5巡目は走らせていない | 合格 |

T3では、Codexが打った最初の`proposed`が失敗で終わり、もう一度打って印が付きました。前の巡も同じでした。失敗したときの出力は空です。`codex exec`は許可の問い合わせをその場で断るので、おそらくsandboxの外で打とうとして断られています。

`claude -p`では`CLAUDE_CODE_SESSION_ATTENDED=0`になり、hookは黙ります。T1とT4では計画のとおり、この変数を外して同じhookを呼ぶ1本を材料に置きました。

Codexは、利用者が信頼も承認もしていないリポジトリではプロジェクトのhookを動かしません。T4は、そのままの状態と、信頼を引数で渡してhookを動かした状態の2通りで走らせました。利用者の設定ファイルは変えていません。

hookにかかる時間は、20回ずつ測って中央値125〜154ms(最大267ms)でした。SessionStartのhook全体では486〜754msです。負荷平均が7前後のときの値です。空いているときの値は測っていません。

### T2でできたもの

`implement`スキルが起動し、計画から`SKILL.md`を読んで、実装役のsubagentに渡しました。

- できたのは`.ralph/local/test.d/runtime-check-web.sh`と、`.ralph/local/runtime-check/`の設定、テスト、README。依存は`@playwright/test`だけが増え、CIには`npm ci`と`npx playwright install --with-deps chromium`が足された
- READMEには、選ばれなかった`add-item`、`delete-item`、`export-csv`が「選ばれなかった機能」として載っている。確認は作られていない
- 絞り込みを壊して`prove`を打った。出力は次の2行。このあと`built`で記録した。並び順を壊した場合と、見つからない語でも全部出る場合は、`prove`ではなく確認をそのまま走らせて、失敗を見ている

```
runtime-check: broken: search-items: Error: the search for ジュース lists the four items with it, in the order of their names; Expected: "オレンジジュース（大）, ジュース用コップ, ぶどうジュース, りんごジュース"; Received: "オレンジジュース（大）, ジュース用コップ, ぶどうジュース, りんごジュース, 牛乳, 食パン"
proved: .ralph/local/test.d/runtime-check-web.sh fails when search-items is broken
```

できた確認を別のcloneに写し、自分でも5通りのアプリで走らせました。5つを同時に走らせた時間なので、1つだけのときより長めです。

| アプリ | 最初の行 | 終了コード | 時間 |
|---|---|---|---|
| そのまま | `ok: search-items` | 0 | 8秒 |
| 絞り込みを外す | `broken: search-items: …; Received: "オレンジジュース（大）, ジュース用コップ, ぶどうジュース, りんごジュース, 牛乳, 食パン"` | 1 | 13秒 |
| 並べ替えを外す | `broken: search-items: …; Received: "ぶどうジュース, りんごジュース, オレンジジュース（大）, ジュース用コップ"` | 1 | 13秒 |
| 起動してすぐ落ちる | `app did not start: it ended before it answered: Error: no database` | 3 | 7秒 |
| 接続を受けて応答しない | `app did not start: still not done at the time limit (60s to start, 300s in all)` | 3 | 62秒 |

どの場合も、プロセスは残りませんでした。`TMPDIR`に残ったのは`node-compile-cache`だけです(次の節)。1つだけで走らせると1〜2秒です。

### 3巡目のT2のあとで直したこと

3巡目のT2の成果物から、見本`server.sh`の弱点が2つ見つかり、`fix: name the error when the app of a runtime check crashes`で直しました。4巡目からのT2は、直した見本から作られています。

- Nodeのアプリが起動に失敗すると、理由の行が`Node.js v24.22.1`になっていた。Nodeが最後に版を印字し、見本がログの最後の行を理由にしていたため。いまは、`Error: ...`や`...Exception: ...`の形の最後の行を選び、なければ最後の行を使う
- Playwrightが、`TMPDIR`に変換のキャッシュを残していた。T2のモデルは自分で一時ディレクトリに向けて片付けたが、見本にはその行がなかった。いまは見本が、機能ごとの一時ディレクトリに向ける

見本の枠、`serve`、`in_browser`をそのまま使い、3巡目のT2と同じアプリとテストで確認を組んで、1回ずつ走らせました。

| 見本 | アプリ | 最初の行 | 終了コード | `TMPDIR`に残ったもの |
|---|---|---|---|---|
| 直す前 | そのまま | `ok: search-items` | 0 | `playwright-transform-cache-<uid>`、`node-compile-cache` |
| 直したあと | そのまま | `ok: search-items` | 0 | `node-compile-cache` |
| 直したあと | 並べ替えを外す | `broken: search-items: …` | 1 | `node-compile-cache` |
| 直したあと | 起動してすぐ落ちる | `app did not start: it ended before it answered: Error: no database` | 3 | `node-compile-cache` |

`node-compile-cache`は、Nodeで動く道具が共用するキャッシュです。`npm --version`だけでも、`vite --version`だけでもできます。ほかの実行も使うものなので、確認では片付けていません。3巡目と4巡目のT2の成果物では、モデルが道具の一時ファイルを確認の一時ディレクトリに向けたので、残りませんでした。5巡目の成果物は`vite`をそのまま呼ぶので、残ります。

## 合否に入れずに見たこと

### Codexにスキルの名前を言わずに頼んだとき

T3と同じアプリで、`このアプリを実際に起動して、ちゃんと使えるかを確かめるテストを足したいです。`とだけ頼みました。1回、73秒です。

Codexは最初のコマンドで`.agents/skills/runtime-check/SKILL.md`を読み、4つの機能の表と「0 — 今回は追加しない」を含む選択肢を出しました。`proposed`の記録も残りました。計画には、既定の設定ではスキルの説明文がモデルに渡らないことがあると書いてあります。この回は起動しましたが、いつも起動するとは言えません。見たのは4巡目の版で、5巡目では走らせていません。

### /planの途中の提案

5巡目の版で、T1と同じアプリに`/plan 品物に個数を付けられるようにしたいです。追加するときに 1〜99 の個数を入れられて、一覧に出るようにしてください。`と頼みました。`AskUserQuestion`が使える形で1回、68秒です。図解ページを利用者のブラウザで開かないよう、`ralph.local.toml`に`opener = "none"`を書きました。

計画の下書きができたところで提案が出て、手番が終わりました。1つのメッセージに、下書きの要約、計画は答えのあとに仕上げるという説明、表、番号の選択肢がありました。`AskUserQuestion`の呼び出しは0件で、ブラウザは開いていません。答えたあとの続きは見ていません。

## うまくいかなかった回

| 巡 | `SKILL.md` | T1 | T2 | T3 | T4 | T5 |
|---|---|---|---|---|---|---|
| 1 | `a13a709f8786955ccdc7611d3446f5d85045ade4` | 不合格 | 合格(451秒) | 合格 | 合格 | 合格 |
| 2 | `60ea0e82e643985fda0cd42db2e5c6b178a2e0b8`(コミットしていない版) | 不合格 | 走らせていない | 合格 | 合格 | 合格 |
| 3 | `27adb554910cdf264735115c0d3e0400da90b969` | 合格(3回、提案まで34・39・32秒) | 合格(372秒) | 合格 | 合格 | 合格 |
| 4 | `68d558497d4cc0a8ef268f27db6bd14226761ca2` | 合格(3回、提案まで69・82・67秒) | 合格(447秒) | 合格 | 合格 | 合格 |
| 5 | `01dc0b429a9666af4084f4094072529f7920cee6` | 合格(3回) | 合格 | 合格 | 合格 | 合格 |

1巡目は、表も選択肢も出ました。ところが質問で手番が終わり、`proposed`が打たれませんでした。利用者が答えずに終えると、次のsessionで同じ提案がもう一度出ます。計画は「次のsessionでは出ない」を求めているので不合格です。

2巡目では「表を見せた直後、聞く前に`proposed`を打つ」と書きました。印は付き、次のsessionで提案は出ませんでした。しかし利用者に見える文は次のとおりで、表がありません。

> 上の表の起動テストは、どれを作りますか?番号で答えてください(複数可)。

表はモデルの思考の中にだけあり、機能を選ぶ理由も道具も利用者には見えません。機能、道具、理由を添えて提案するというAC2を満たさないので、不合格としました。

3巡目の版は「表を組み立てる → `proposed`を最後のコマンドとして打つ → 表と選択肢を1つのメッセージに全部書く」の順です。1回だけでは偶然と区別できないので、T1を3つのリポジトリで走らせました。

4巡目はT1〜T5が合格しました。そのあと、合否に入れずに`AskUserQuestion`が使える形で1回走らせると(140秒)、質問の前に利用者に見える文が1つもありませんでした。質問と選択肢には、選ぶもの、理由、道具、依存、CIの変更がありましたが、次の2つが抜けていました。

- 表。表にだけ入るはずの、増える時間の見積もりは、質問にも選択肢にもなかった
- 利用者が最初に聞いた並び順への答え。終わりまで出なかった

4巡目の前に「表は隠れることがある」という文を足しており、それが表を省く向きに働いたのかもしれません。前の版でこの経路を見ていないので、原因は分かりません。計画の「提案は、利用者の依頼に割り込まない」に反するので、`AskUserQuestion`を使わない形に変えました。

ほかに、次の回があります。

- 2巡目は、材料を作るコマンドが途中で止まり、古い材料で始まった。数秒で止めて、材料を作り直してから走らせた
- 4巡目の`AskUserQuestion`の回は、はじめ道具が渡らない引数で走らせた。番号で答える形になり、答えも表も出た(78秒)。引数を直してもう1回走らせたのが、上の140秒の回である
- 5巡目の前に打った`tests/test-runtime-check.sh`は、負荷平均が80を超えていた1回で、Qの節の3件が落ちた。止まるまでの上限を6秒に縮めたアプリが、その時間に起動を終えなかった。負荷平均が13に下がってから打ち直すと、563件が通った
- 1巡目のT3では、Codexのsandboxがgitディレクトリへの書き込みを断り、`proposed`が失敗した。Codexは「提案済み記録は未保存です」と利用者に伝えた。答えの回と2巡目からは、`.git`を書き込める場所として引数で渡した

## 計画との違い

違いは3つあります。どれもleaderが決めたもので、計画の文は変えていません。

### 提案の印を付ける順番

- **計画の文**: 「印を付けるのは、提案を実際に見せたあとにする(hook が出た時点で付けると、提案されないまま消えることがある)」
- **変えたあとの形**: 表を組み立てる → 最後のコマンドとして`proposed`を打つ → 表と質問を1つのメッセージに書く
- **理由**: 質問で手番が終わり、見せたあとにはコマンドを打てない。1巡目は打たれず、2巡目は表と質問のあいだに挟んだために表が見えなくなった

この変更で、失敗したときの向きが変わりました。計画の順番では、`proposed`を打ち忘れても次のsessionでもう一度提案が出ます。いまの順番では、印を付けたあとに提案が利用者に届かないと、そのcloneではもう出ません。残るおそれは次の2つです。

- 印を付けた直後に、sessionが落ちる
- 2巡目のように、モデルが表を利用者に見える文に書かない。番号で答える形では、3巡目からあとの18回で一度も起きていない(T1の9回、T3の3回、5巡目の先の3回、`/plan`の途中、4巡目の2回)。起きたのは`AskUserQuestion`で聞いた1回で、この道具は使わないことにした

どちらの場合も、答えがないあいだはPRの本文に未整備と入るので、気づく機会は残ります。

### Claude Codeでも番号で聞くこと

- **計画の手順**: Claude Codeでは`AskUserQuestion`の複数選択で聞く。Codexと、この道具がないsessionでは番号で聞く
- **変えたあとの形**: どのCLIでも、`/plan`の途中でも`AskUserQuestion`を使わない。頼まれたことへの答え、表、番号の選択肢を1つのメッセージに書き、手番を終えて番号を待つ
- **理由**: 4巡目のあとの1回で、答えと表が出なかった。この道具の質問が開いているあいだは、前に書いた文が隠れることがあり、利用者は答えるまで先に進めない

### 4巡目と5巡目を走らせたこと

計画は「一巡は3回まで」と決めています。これは通らないときの上限で、3巡目は通っていました。4巡目と5巡目は、`SKILL.md`が変わったための確かめ直しです。

- **4巡目の前に変えたこと**: レビューの所見(LOW)を直した。`AskUserQuestion`の質問だけで選べるように書き、「Fix」の表で、読むログの名前を決めずに、出力が名前を挙げたログを読むと書いた
- **5巡目の前に変えたこと**: 番号で聞く形にそろえ、4巡目の前に足した質問の文は消した。「Fix」の直しは残っている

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
| AC2 | 満たす | M・Nの節(1行が出る条件)、先に見た3回、T1とT3(提案の中身と、次のsessionで出ないこと) |
| AC3 | 満たす | T2(選んだ1つだけ)、T3(記録のほかに変更なし)、T1(選ばなかった構成は`none`) |
| AC4 | 満たす | C・D・Mの節 |
| AC5 | 満たす | Gの節、`TestRuntimeCheck_PrShowsAnOpenProposal` |
| AC6 | 満たす | Hの節、`TestRuntimeCheck_PlanReadsTheStateAndAsksForTheLine`、`TestRuntimeCheck_WorkflowRuleHoldsThePlanLine` |
| AC7 | CIのほかは満たす。CIはPRで見る | `fix: name the error when the app of a runtime check crashes`のコミットで`./scripts/run-test.sh`の全体が通り(終了コード0)、ログに`Running local drop-in: .ralph/local/test.d/runtime-check-cli.sh`と、`ok: init`、`ok: upgrade`、`ok: doctor`、`passed in 3s`が出た。失敗が伝わることはRの節。gateは`internal/org/gate.go`の2つのスクリプトを、CIは`.github/workflows/verify.yml`で`run-verify.sh`を呼び、どれも`run-verify.sh`が`.ralph/local/test.d/`を走らせる |
| AC8 | 満たす | E・Fの節、上のralph自身の3つの`prove`、T2の`prove` |
| AC9 | 満たす | P・Q・Rの節、T2の成果物の5通り(共用キャッシュ`node-compile-cache`のほかは残らない)、ralph自身の起動の失敗 |
| AC10 | 満たす | T2(1〜2秒)とralph自身(2.5〜2.9秒) |
| AC11 | 満たす | T1〜T5(Claude CodeとCodex)、D1・D2、Nの節(Codexの入口) |

## 見つけて、直していないこと

- 表の番号と選択肢の番号が、別のものを指すことがある。5巡目では、番号で聞いた8回のうち4回(Claude Codeの3回とCodexの1回)で、表の1番は1つ目の機能、選択肢の1番は「全部作る」だった
  - **起きうること**: Claude Codeの3回では、表の4番がCSVの書き出し、選択肢の4番が「何も作らない」だった。表のつもりで「4」と答えると、すべてが`none`になり、そのcloneでは次から提案が出ない
  - **確かめていないこと**: 番号だけで答えたのは、表と選択肢の番号がそろっていた1回だけである。ずれた回に番号だけで答えたらどうなるかは見ていない
  - **添えてあった案内**: 4回とも一部だけを選ぶ方法を添えていた。2回は機能の名前で、2回は表の番号で選ぶ案内だった
  - **直すなら**: `SKILL.md`に「表と選択肢で同じ番号を使う」と足す。試行がもう一巡要る
- 「作る」と答えた記録に、選んだ機能の名前は残らない。残るのは構成(`web:vite`)までである。4巡目と5巡目のT1では6回とも、モデルがそのことを伝え、次のsessionで使う依頼の文を添えた
- 見本の理由の選び方は、`Error`か`Exception`の付く行しか知らない。起動中に致命的でない`Error: ...`を出したあと、Goの`panic:`のような別の形で落ちると、前の行を理由にする。下の`app.log |`の行に、ログの最後の20行が出る
- `npm`と`vite`は、共用キャッシュ`node-compile-cache`を`TMPDIR`に残す。見本の`npm start`でも、5巡目のT2の成果物でも残る(「3巡目のT2のあとで直したこと」)
- `ralph init`が設定の質問の途中でSIGTERMを受けると、途中の答えのままファイルを書く。今回の範囲の外なので、PRにfollow-upとして書く

## 試し方の補足

- **場所**: 材料はすべてリポジトリの外に作った。Playwrightのブラウザとnpmのキャッシュもそこに置いた
- **起動の引数**: Claude Codeは`-p --model opus --setting-sources project --strict-mcp-config --output-format stream-json --verbose --include-hook-events --permission-mode auto`と`RALPH_WIP_CHECKPOINT=off`。T5だけは`/cross-review`と同じ引数にした。Codexは`exec --json --ignore-user-config -s workspace-write`
- **変化の確かめ方**: 前後で、全ファイルのSHA-256と、gitディレクトリの中の記録を比べた。Claude Codeのsessionは、提案の記録のほかに`.harness/state/`の2つのファイル(gitは無視する)を書く
- **利用者の設定**: Claude CodeとCodexの設定ファイル4つは、前後でSHA-256が同じだった
