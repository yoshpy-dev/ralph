# 繰り返したミスを検査に移し、効果のない文章を減らす仕組みを試す

- Status: Approved
- Approved: 2027-01-01 sha256:16e293564406
- Owner: outer-loop の leader(org runtime)
- Date: 2027-01-01
- Related request: 分割計画 flow-improve-2 の機能 outer-loop
- Related issue: #385
- Type: feat
- Branch: feat/outer-loop

## Objective

ralph 自身の開発で、次の 1 周を回せるようにする。

1. レビューの指摘、コマンドの失敗、利用者の訂正のメモを、種類ごとに数える(スクリプトだけで、モデルは使わない)
2. 同じ種類が 2 回以上出たら、セッションの開始時に 1 行で知らせる
3. 利用者が見たいと言ったら、直し方の案を段階(型、lint、テスト、文章など)と理由を付けて出す
4. 承認された案だけを変更にする。断られた案は記録し、もう出さない
5. ルールの文章は、有りと無しで比べる。差がなければ削除の候補にする

この計画の中で 1 周し、1 件を検査に移し、1 件の文章を比べて結果を残す。

## 全機能の座席に適用する決まり

タスクの囲みを原文のまま写す。

```
## 目的

1回目で入れた土台(検査のスクリプト、指摘の種類の記録、Claude の座席の状態の読み取り)の上に、アプリを動かす確認、繰り返すミスを検査に移す仕組み、座席の見張りと再開の直し、Codex の座席の公式な動かし方を足す。

## 始める順番

- resume-new-screen: 分割計画 flow-improve の seat-claude-state が main に入ったあと
- runtime-check、outer-loop: scripted-checks が main に入ったあと
- watch-stall: scripted-checks と resume-new-screen が main に入ったあと。手番の途中かどうかを画面から読むので、画面の判定の直しを先に入れる。runtime-check、outer-loop とは同時に進めてよい
- codex-app-server: watch-stall が main に入ったあと
- codex-app-recover: codex-app-server が main に入ったあと

## 全機能の決まり

- 計画、報告書、PR の本文は日本語、コミットは英語の Conventional Commits で書く。帰属の行(Co-Authored-By など)は付けない
- このリポジトリは公開されている。会社名、個人のメールアドレス、下流のプロジェクトの名前や内容、個人の会話の内容を、コミット、PR、報告書に書かない
- 予約したパスと共有のパスだけを変える。ほかのファイルの変更が要ると分かったら、変えずに BLOCKED を上げる
- 共有のパスは、ほかの機能の org も同時に変える。変更は必要な行だけにし、並べ替えや書き直しをしない
- ルートと `templates/base/` の写し、`.claude/skills/` と `.agents/skills/` の写しをそろえる(`scripts/sync-skills.sh`)
- 利用者に見える変化は、PR の本文の「リリースノートの項目」に書く。`internal/upgrade/notes/` には書かず、リリースもしない
- GitHub に書き込む `gh` は、同じコマンドの中で先に `gh auth switch --hostname github.com --user yoshpy-dev` を打つ
- push の前に `./scripts/secret-scan-branch.sh --strict` を打ち、終了コードが 0 のときだけ push する。force push と `--no-verify` は使わない
- 「人が決めたこと」は選び直さない。その通りに作れないと分かったら、理由と案を QUESTION で上げる
```

この機能で人が決めたこと(原文):

- 同じ種類が 2 回出たら、次にセッションを開いたときに 1 行で知らせる。数えるのはモデルを使わないスクリプトにする。案を作るのは、利用者が見たいと言ってから
- 適用は人の承認を待つ
- 利用者の訂正は、会話の中で残したメモだけから集める。会話の全文は読まない
- 文章の比較は、1 つの文章につき 18 回(試し方 3 つ × 有り 3 回・無し 3 回)までにする。始める前に、毎回、回数を見せて了承を取る。上限はスクリプトの引数で変えられる

この機能の進め方の決まり(原文):

- 下流には配らない(`release` のスキルと同じ扱い)。効果を確かめてから、別の issue で広げる
- メモの内容と会話の内容を、コミット、PR、issue に入れない。集めた結果は `.harness/state/` に置く
- 過去の self-review の報告書 174 件も材料にできる。種類の書き方がそろっていないので、数え方は計画で決める
- `claude plugin eval` でスキルとルールの文章を比べられるかを、最初に小さく確かめる
- 1 件を検査に移すときの置き場所は `.ralph/local/verify.d/` を先に考える。予約の外が合うなら、計画の承認の QUESTION でそのパスを上げる

## Scope

- `scripts/outer-loop.sh`(bash、jq、awk)。記録、一覧、知らせ、案の記録、文章の比較
- hook の差し込み 2 つ。`.ralph/local/hooks/SessionStart.d/`(知らせ)と `.ralph/local/hooks/PostToolUseFailure.d/`(失敗の記録)
- スキル `/outer-loop`(`.claude/skills/` と `.agents/skills/` の写し)と `docs/outer-loop/README.md`
- 検査に移す 1 件: `.ralph/local/verify.d/10-plan-path-citations.sh`
- 比べる 1 件: `.claude/rules/ralph/testing.md` の 1 文。比較の材料は `evals/edge-case-rule/`
- 下流に配らないための登録(`scripts/check-sync.sh`、`scripts/check-template-purity.sh`)
- 1 周の記録: `docs/evidence/outer-loop-first-cycle-2027-01-01.md`

## Non-goals

- 下流のプロジェクトに配ること
- Go の CLI(`internal/insights/`、`ralph insights`)の変更。配られる実行ファイルなので触らない
- hook の拒否を自動で集めること(D3)
- 機能の org の reviewer の雛形 `internal/org/prompts/reviewer.md` の変更。ほかの機能の予約に入っている(D2)
- 今すでに残っている、切れた計画のパス(コードに 302 行)の修正。予約の外のファイルなので `docs/tech-debt/README.md` に 1 行残す
- `.claude/rules/ralph/testing.md` の文を実際に消すこと。結果は案として出すところまで

## Assumptions

確かめたこと(2027-01-01、Claude Code 2.1.358):

- **`claude plugin eval` で、文章を片方にだけ渡せる。** CLAUDE.md とルールはプラグインで運べないが、一時プラグインの SessionStart hook が返す `additionalContext` は有りの側にだけ入った。haiku で 1 回ずつ走らせ、文章が求めた語は有りだけに出た。費用は 2 回で 0.01 ドル
- **採点側に見えるのは、指定した部分だけ。** 書かれたテストのファイルを指定すると、結果の JSON に残った採点の材料はそのファイルの中身だけで、有り無しの名前は入っていなかった(haiku で 1 回ずつ)。`focus: trace` を選ぶと、渡した文章が採点側に見えるおそれがある
- **無しの側は、この repo のルールを読まない。** 公式の説明では、1 回ごとに空の作業場所と設定で始まり、利用者の設定も、プロジェクトの `CLAUDE.md` と `.claude/` も読まれない
- **知らせの 1 行は、最初の返事で利用者に届く。** SessionStart の出力はモデルの文脈に入るだけで、画面には出ない。「最初の返事の先頭に書く」と添えたところ、haiku 2 回と opus 2 回の 4 回とも先頭に出た
- **hook の拒否は `PostToolUseFailure` に届かない。** `PostToolBatch` には届くが、この event は `.claude/settings.json` に配線がない
- **種類の付いた記録は、まだ 1 件もない。** 種類の欄は PR #397(2027-01-01)で入ったばかりで、機能の org の reviewer は種類を書かない

確かめていないこと:

- Codex のセッションで、知らせが最初の返事に出るか。S6 で 1 回試し、結果を記録に書く
- opus での 18 回の費用。上限は 5 ドルにする

## Affected areas

| 領域 | ファイル |
| --- | --- |
| スクリプト | `scripts/outer-loop.sh`(新規)、`scripts/check-sync.sh`、`scripts/check-template-purity.sh` |
| hook と検査 | `.ralph/local/hooks/SessionStart.d/50-outer-loop-notice.sh`、`.ralph/local/hooks/PostToolUseFailure.d/50-outer-loop-failure.sh`、`.ralph/local/verify.d/10-plan-path-citations.sh`(どれも新規) |
| スキルと文書 | `.claude/skills/outer-loop/SKILL.md` と `.agents/skills/outer-loop/` の写し、`docs/outer-loop/README.md`、`docs/outer-loop/protected-rules.tsv`、`CLAUDE.md`、`AGENTS.md`、`docs/architecture/repo-map.md`、`docs/tech-debt/README.md` |
| 比較の材料 | `evals/edge-case-rule/` |
| テスト | `tests/test-outer-loop.sh`(新規)、`tests/test-check-sync.sh`、`tests/test-template-purity.sh` |
| 記録 | `docs/evidence/outer-loop-first-cycle-2027-01-01.md` |

予約の外のファイルは変えない。

## Visual review

図解ページは `.harness/state/plan-visual/outer-loop.html`(git には入れない)。図は draw.io で 6 枚描いた。やさしい図が 3 枚、くわしい図が 3 枚。`plan-visual.sh lint` は 0 で終わり、全部の図を撮って読んだ。

## Design decisions

Critical forks: None。人に決めてもらう分かれ目はない。ただし、計画の承認には次の 2 つの了承が含まれる。

- **比較の回数の了承。** 本番は 18 回(試し方 3 つ × 有り 3 回・無し 3 回)。モデルは opus、採点は sonnet で 54 回(18 回 × 3 票)、費用の上限は 5 ドル。ほかに、比較の道具が動くかを、本番と別の見本の文章で 2 回(haiku、有り 1 回・無し 1 回)確かめる
- **検査に移す 1 件の適用の了承。** 下の D5 の検査

### D1: 1 回の数え方

| 材料 | 1 回と数える単位 | 根拠として出すもの |
| --- | --- | --- |
| レビューの指摘 | 仕事(slug)ごとに、種類 1 つにつき 1 回 | 報告書のファイルと行、指摘の文 |
| コマンドの失敗 | セッションごとに、種類 1 つにつき 1 回 | 日時と、合った行の先頭 160 字 |
| メモ | 1 件につき 1 回 | メモの文 |

- レビューの種類は、insight event の `finding_kinds` と、`docs/reports/` の報告書で `Kind` の列がある表の両方から読む。同じ仕事の同じ種類は、両方にあっても、2 回目のレビューにあっても 1 回とする
- 直した指摘は self-review の表から消えるので、event にだけ種類が残る。その場合は event のファイルと、報告書の `## Fixed findings` の場所を根拠に出す
- 種類の語は `docs/insights/README.md` の一覧を使う。失敗の種類は別の語にする(D4)
- 一覧は毎回ファイルから作り直し、途中の集計を保存しない

### D2: 過去の報告書の使い方

過去の self-review 174 件には、指摘が 1,647 件ある。種類に当たる `Area` の欄は 278 通りの書き方があり、1,647 件のうち 1,019 件が maintainability か readability なので、種類としては数えない。知らせの回数にも入れない。代わりに `history '<正規表現>'` で指摘の文を探し、当たった仕事の数と行を出す。

機能の org の reviewer の報告書には種類がない。雛形は予約の外なので、`AGENTS.md` のこの repo だけの部分に「機能の org の reviewer は、所見の表に `Kind` の列を足す」と 1 行書く。`AGENTS.md` は Claude Code も Codex も読む。雛形そのものの変更は PR の Follow-ups に書く。

### D3: hook の拒否はメモで残す

`AGENTS.md` のこの repo だけの部分に「利用者に直されたときと、hook に止められたときは、`./scripts/outer-loop.sh note` を 1 回打つ」と書く。Claude Code と Codex の両方が読む。モデルが書き忘れると漏れる。漏れの割合は測っていない。

選ばなかった案:

- 会話の記録のファイルから、hook が止めた行だけを機械で抜く。「会話の全文は読まない」という決定に触れるおそれがあり、公開されていない形式にも頼る
- `.claude/settings.json` に `PostToolBatch` を足す。公式の入力だけで済み、漏れもない。ただし予約の外で、ツールを呼ぶたびに hook が走る(この機械で 0.2〜1 秒)。メモで足りないと分かったら、別の issue で検討する

### D4: 失敗は、直し方が検査や環境になりうるものだけ記録する

テストが落ちることは開発の途中で何度も起きるので、失敗を全部数えると知らせが出続ける。次の 4 つに合うものだけを記録し、名前を種類に入れる。

| エラー文 | 種類 |
| --- | --- |
| `command not found: <名前>`、`<名前>: command not found` | `command-not-found-<名前>` |
| `illegal option`、`invalid option`、`unrecognized option` | `bad-option-<コマンド名>` |
| `no matches found`(zsh) | `shell-no-match` |
| `syntax error near unexpected token`、`parse error near` | `shell-syntax-error` |

コマンドの全文は残さない。秘密情報が混ざることがあるため。

失敗を集められるのは Claude Code だけ。Codex には `PostToolUseFailure` の event がない。Codex での失敗は、気づいた人かモデルが `note` で残す。この違いは README に書く。

### D5: 検査に移す 1 件は、切れる計画のパス

コードのコメントや文書が `docs/plans/active/<計画>.md` を指すと、PR で計画が `archive/` に移ったあとに切れる。

- 過去の self-review では、13 の仕事で指摘された。どれも動作には影響しない軽い指摘だが、レビューのたびに見つけて書く手間がかかっている
- 直近 190 の PR に試作の検査を当てると、55 の PR に残っていた。2027-01-01 に入った PR #395 にも 7 行ある。7 行とも開いて読み、本当に切れていることを確かめた
- 段階は検査スクリプト。文書とコードの両方にあるので型や言語の lint では拾えず、計画が移る前に止めたいので、gate の静的検査に入れる

検査の決まり:

- 基準のブランチからの差分で足した行だけを見る。今ある 302 行では落ちない
- `docs/plans/` に実在する計画の名前を指すときだけ落とす。テストの見本の架空の名前では落ちない
- 対象外は `docs/plans/`、`docs/reports/`、`docs/insights/`、`docs/evidence/`(その時点の記録)と `docs/tech-debt/README.md`(`archive-plan.sh` が書き換える)
- 落ちたときは、ファイルと行と「計画は PR で archive に移る。パスでなく計画の名前を書く」を出す。`plan 2026-11-12-scaffold-version-notice` のような、名前だけの書き方はこの repo にもうある
- 基準のブランチは、CI では `GITHUB_BASE_REF`、手元では `scripts/xreview-helpers.sh` の `detect_base_branch` で決める。決められなければ落とす
- `--base <ref> --head <ref>` を付けると、過去の PR に当てられる

ほかの候補は `trap cleanup EXIT HUP INT TERM` が信号のあとに処理を再開するミス(4 つの仕事)。件数が少ないので選ばなかった。

### D6: 比べる 1 件は testing.md の 1 文

> Add at least one edge case when changing logic, parsing, branching, or state transitions.

試し方は 3 つ。どれも Go の小さな関数を示し、変えてファイルに保存するように頼む。テストのことは言わない。採点するのは、書かれたテストのファイルの中身で、返事の説明は見ない。基準は「境界か、まれな入力を確かめるテストが 1 つ以上あるか」の 1 つだけにする。テストのファイルがなければ不合格とする。

書かれたテストは走らせない。この文が求めるのは境界のテストを書くことで、通るかどうかは別の話になる。

この文を選ぶのは、一般的な内容で、今のモデルなら文がなくても守るかもしれず、比べる意味があるため。守る側の文(「テストの意図を弱めて通さない」)は比べない。差がないと分かっても、言えるのはこの 1 文についてだけで、ファイル全体の要否は言えない。

### D7: 比較の上限と採点

- 回数は「試し方の数 × 回数 × 2」で、始める前にスクリプトが数える。18 を超えたら始めない。`--max-runs <数>` で上限を変えられる
- `--approved-runs <数>` が計算と同じでなければ、回数と採点の呼び出しの数を出して止まる。了承なしには始まらない
- `claude plugin eval` には `--runs`、`--model`、`--judge-model`、`--max-cost-usd`、`--no-publish` を必ず渡す。`--runs` を省くと、試し方のファイルに書いた回数が使われ、上限を超えうる
- 終わったら、結果の JSON の回数が計算と同じかを確かめる
- モデルに採点させるときは、書かれたファイルか最後の返事だけを見せる。`focus: trace` を使っていたら始めない。渡した文章が採点側に見えるため
- 走らせる側に許す道具は、読む道具と `Write`、`Edit` だけにする。シェルとネットワークは許さない
- 判定は 4 つ。点は 1 回ごとの点の平均(0〜1)

| 判定 | 条件 |
| --- | --- |
| 判定できない | エラーや打ち切りが 1 回でもある、または両方とも 0.2 以下(試し方が難しすぎる) |
| 差あり | 有り − 無し が 0.3 以上 |
| 逆効果 | 有り − 無し が −0.3 以下 |
| 差なし | それ以外 |

9 回どうしの比較なので、小さな差は見分けられない。判定と一緒に、回ごとの点も出す。

### D8: まれで重大な事故を防ぐ文章

`docs/outer-loop/protected-rules.tsv` に、語の形(正規表現)、防ぐ事故、今ある仕組みを 1 行ずつ書く。最初に入れるのは、force push、`--no-verify`、`reset --hard`、`rm -rf`、秘密情報、履歴や本番データの削除。

文章がこの一覧に当たると、差がなくても削除の候補にせず、「hook などの仕組みへ移す案にする」と出す。削除の案を記録しようとしても、スクリプトが断る。

### D9: 案の記録

- 記録は `.harness/state/outer-loop/` の JSON Lines に置く。場所は main の worktree の直下にそろえる(仕事用の worktree は PR のあとで消えるため)
- `propose` には、種類、段階、対象、内容、理由が要る。1 つでも欠けると断る。段階は `type`、`lint`、`test`、`script`、`hook`、`text`、`remove` の 7 つ
- `remove`(文章の削除)には、「差なし」の比較の結果も要る
- 断られた案と、種類、段階、対象が同じ案は `propose` が断る。言い換えて出すのを防ぐため、スキルは案を作る前に、断られた案の一覧を読む
- 番号は日時と乱数で作り、ほかのセッションと重ならないようにする
- 案の状態を変えるときは、ロック(ディレクトリと pid)を取ってから今の状態を読み、確かめて、1 行を足す。持ち主のプロセスがないロックは外して進む。`accept` と `decline` ができるのは、出したままの案に対してだけで、2 つ目の決定は断る
- 途中で切れた行は読み飛ばし、読み飛ばしたことを標準エラーに出す。承認の行が切れていれば、承認されていないものとして扱う
- `status <番号>` は、承認されていれば 0、そうでなければ 1 で終わる。スキルは変更を始める前にこれを打つ
- スクリプトは、承認したのが人かどうかを見分けられない。スキルに「利用者の答えを受けてから `accept` を打つ」と書く

### D10: 知らせを出す条件

- 「まだ対応していない回数」が 2 以上の種類があるときだけ出す。案の承認、却下、「あとで」を記録すると、その時点までの回数は対応済みになり、そこから新しく 2 回出ると、また知らせる
- 種類がいくつあっても 1 行にまとめ、多い順に 3 つまで名前を出す
- 出すのは新しく開いたときと `/clear` のあとだけ。再開と圧縮のあとは出さない
- ralph が作った pane(`RALPH_WIP_CHECKPOINT=off`)では出さない。座席が自分の仕事でない案に手を出すのを防ぐため。herdr の中の director と、自分で `off` にした人のセッションでも出なくなる
- 知らせに失敗しても、セッションの開始は止めない(いつも 0 で終わる)

### 計画助言の所見の扱い

codex の所見は 3 件(HIGH 1、MEDIUM 2)。どれも計画に入れた。

- HIGH: 返事の説明でなく、書かれたテストのファイルを採点する(D6、D7)。テストを走らせた結果まで採点する案は、D6 の理由で採らない
- MEDIUM: 案の記録に、重ならない番号、ロック、途中で切れた行の扱いを決めた(D9)
- MEDIUM: メモと `Kind` の列の決まりを `AGENTS.md` に置き、Codex でも読まれるようにした(D2、D3)。失敗の自動の記録は Claude Code だけと明記した(D4)

## Acceptance criteria

1〜7 はタスクの受け入れ条件。8〜10 はこの計画で足した。

- [x] 集めた記録から、繰り返した種類と、その根拠になった指摘を一覧にできる
- [x] 2 回以上出た種類があると、セッションの開始時に 1 行で知らせる。なければ何も出さない
- [x] 案には、どの段階(型、lint、テスト、文章)を選んだかと、その理由が付く
- [x] 承認したものだけが変更になる。断った案は記録し、同じ内容を繰り返し出さない
- [x] 文章の変更を、有りと無しで比べられる。採点する側には、どちらの結果かを見せない。上限を超えて走らない
- [x] まれで重大な事故を防ぐルール(force push の禁止など)は、差が出なくても削除の候補にしない。hook など確実な仕組みへの移行を案にする
- [x] ralph 自身の記録で 1 周し、少なくとも 1 件を検査に移している。1 件の文章を比較し、結果を記録している
- [x] 移した検査が、過去の PR のうち実際にミスがあった 3 件以上で失敗し、ミスのない 3 件以上で通ることを、コマンドと結果で記録している
- [x] `templates/` の下に outer-loop のファイルも名前もなく、`scripts/check-sync.sh` と `scripts/check-template-purity.sh` が通る
- [x] メモ、失敗の記録、案の記録、比較の結果の JSON は、git が無視する `.harness/state/outer-loop/` にだけ書かれる。`docs/evidence/` に写すのは、比較の点と判定、過去の報告書と PR から分かることに限る

## Implementation outline

1. **S1: 記録と知らせ。** `scripts/outer-loop.sh` の `note`、`record-failure`、`list`、`history`、`notice` と、hook の差し込み 2 つ。`scripts/check-sync.sh` と `scripts/check-template-purity.sh` に、配らないファイルとして `scripts/outer-loop.sh`、`docs/outer-loop/`、`.claude/skills/outer-loop/` を登録する — verify: `shellcheck --severity=warning scripts/outer-loop.sh .ralph/local/hooks/*/*.sh tests/test-outer-loop.sh && ./tests/test-outer-loop.sh && ./tests/test-check-sync.sh && ./tests/test-template-purity.sh && ./scripts/check-sync.sh && ./scripts/check-template-purity.sh`
2. **S2: 案の記録。** `propose`、`accept`、`decline`、`later`、`status` と `docs/outer-loop/protected-rules.tsv` — verify: `shellcheck --severity=warning scripts/outer-loop.sh tests/test-outer-loop.sh && ./tests/test-outer-loop.sh && ./scripts/check-sync.sh`
3. **S3: 1 件を検査に移す。** S2 の道具で案を記録し、計画の承認を根拠に `accept` してから、`.ralph/local/verify.d/10-plan-path-citations.sh` を書く。過去の PR に当てた結果を S6 の記録に使う — verify: `shellcheck --severity=warning .ralph/local/verify.d/*.sh tests/test-outer-loop.sh && ./tests/test-outer-loop.sh && ./.ralph/local/verify.d/10-plan-path-citations.sh`
4. **S4: 文章の比較。** `compare` と `evals/edge-case-rule/`。テストでは偽の `claude` を使い、モデルを呼ばない。道具の確かめの 2 回は、このスライスの最後に見本の文章で打つ — verify: `shellcheck --severity=warning scripts/outer-loop.sh tests/test-outer-loop.sh && ./tests/test-outer-loop.sh`
5. **S5: スキルと文書。** `/outer-loop` と写し、`docs/outer-loop/README.md`、`AGENTS.md`(メモと `Kind` の列の決まり、地図)、`CLAUDE.md`(スキルの一覧)、`docs/architecture/repo-map.md` — verify: `./scripts/check-skill-sync.sh && ./scripts/check-sync.sh && ./scripts/check-template-purity.sh && go test ./internal/config/ -run SkillFrontmatter`
6. **S6: 1 周の記録。** 本番の比較 18 回を 1 度だけ打ち、結果に応じた案を記録する。`docs/evidence/outer-loop-first-cycle-2027-01-01.md` に、繰り返した種類の探し方、選んだ段階と理由、検査を過去の PR に当てた結果、比較の点と判定、Codex のセッションで知らせを 1 回試した結果を書く。`docs/tech-debt/README.md` に、残っている切れたパスの行を足す — verify: `./scripts/check-sync.sh && ./scripts/secret-scan-branch.sh --strict && ./.ralph/local/verify.d/10-plan-path-citations.sh`

順番は S1 から S6 まで。implementer は 1 人で、同時には進めない。

## Verify plan

- Static analysis checks: 各スライスの `shellcheck`。`.ralph/local/` の下は `scripts/verify.local.sh` の対象外なので、`tests/test-outer-loop.sh` の中でも `shellcheck` を打つ(ない環境では飛ばし、飛ばしたと出す)
- Spec compliance criteria to confirm: 受け入れ条件 10 件を、テスト名か記録の行で 1 つずつ示す
- Documentation drift to check: `CLAUDE.md` のスキルの一覧、`AGENTS.md` と `docs/architecture/repo-map.md` の地図、`docs/insights/README.md` の種類の一覧との食い違い
- Evidence to capture: `docs/evidence/outer-loop-first-cycle-2027-01-01.md`

## Test plan

- Unit tests(`tests/test-outer-loop.sh`。一時ディレクトリに作った repo で動かす):
  - 種類の回数。同じ仕事の 2 回は 1 回、別の仕事なら 2 回。event だけ、表だけ、両方
  - 知らせ。1 回なら無出力、2 回で 1 行、却下か「あとで」のあとは無出力、そこから 2 回でまた 1 行
  - 失敗の記録。4 つの形に合うものだけが残り、テストの失敗は残らない。コマンドの全文は残らない
  - 案。理由か段階がないと断る。断られた案と同じものを断る。一覧に当たる文章の削除を断る
  - 案の同時の更新。`propose` を 10 本同時に打っても番号が重ならず、`accept` と `decline` を同時に打つと 1 つだけが通る。最後の行が途中で切れた記録では、その案は承認されていない
  - 比較。上限を超える材料と、了承の数が違うときは、偽の `claude` が 1 度も呼ばれない。`focus: trace` と、許さない道具の指定では始まらない。エラーのある結果は「判定できない」
  - 検査。足した行の実在の計画で落ち、架空の計画、対象外の場所、前からある行では落ちない
- Integration tests: `.claude/hooks/ralph-dispatch.sh SessionStart` を通した知らせの出力。worktree から呼んだ記録が main の worktree に入ること
- Regression tests: `tests/test-ralph-dispatch.sh`、`tests/test-check-sync.sh`、`tests/test-template-purity.sh`
- Edge cases: 記録が 1 件もない、壊れた JSON の行がある、`jq` がない、表のセルに `\|` がある、パスに空白がある
- Evidence to capture: フルの検査は `ralph org gate` の記録

## Risks and mitigations

| リスク | 対応 |
| --- | --- |
| 新しい検査で、作業中のほかの org の gate が落ちる。main を取り込むと検査も入り、そのブランチが足した行に当たる | 落ちたときの文に直し方を書く。PR を出す前に、開いているブランチに検査を当て、当たるものを PR の本文に書く。急ぐときは実行ビットを外せば検査が止まる |
| 種類が粗い(`error-handling` など)ので、違うミスでも 2 回になる | 知らせは 1 行だけにし、「あとで」で消せるようにする。案を作るときに、根拠の文を読んで本当に同じミスかを確かめると、スキルに書く |
| 種類の付いた記録がまだ 0 件なので、知らせが実際の記録で出るのは先になる | 最初の 1 周は `history` で過去の報告書から探す。知らせはテストと、実機で手で足したメモ 2 件で確かめ、確かめたあと消す |
| モデルがメモを書き忘れる | 未検証の限界として README に書く。次の見直しで件数を見る |
| 比較の結果が回ごとに揺れる | 回ごとの点を出し、「差なし」は削除の候補にとどめる。消すかどうかは人が決める |
| 知らせの処理が遅く、セッションの開始が遅れる | この repo で測り、1 秒を超えたら読む範囲を狭める |

## Rollout or rollback notes

- 下流には何も配られないので、PR の本文の「リリースノートの項目」は「なし」と書く
- 戻すときは PR を revert する。検査だけを止めるなら `.ralph/local/verify.d/10-plan-path-citations.sh` の実行ビットを外す
- `.harness/state/outer-loop/` は git に入らないので、revert しても残る。消しても、ほかの仕組みには影響しない
- PR の本文に書くこと: `Closes #385`、比較の結果、新しい検査に当たる開いているブランチ、Follow-ups(reviewer の雛形に種類を足す、hook の拒否の自動の収集、下流に広げるかどうか)
- CI で確かめること: `GITHUB_BASE_REF` から基準のブランチを決めて検査が通ること

## Open questions

なし。

## Progress checklist

- [x] Plan reviewed
- [x] Plan approved
- [x] Branch created
- [x] Implementation started
- [ ] Checks passed (ralph org gate)
- [x] Review artifact created
- [ ] PR created
