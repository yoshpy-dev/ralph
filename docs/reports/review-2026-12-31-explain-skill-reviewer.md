# レビュー: explain-skill の S1・S2

- 日付: 2026-12-31
- TASK_ID: review-s1-s2
- 計画: `docs/plans/active/2026-12-31-explain-skill.md`
- 範囲: `38311cb1..06f12158`(`9dcdbd95` スキルとテスト、`06f12158` ルールと文書)
- HEAD: `06f12158f464be72c3794c708a996269b9936b2b`
- BASE: `f1d9bd12c8654ade19849a2a4ba961012d2c844a`(`origin/main` との merge-base)

## 結論

ゲートは通り、CRITICAL と HIGH はありません。MEDIUM が 3 件、LOW が 9 件あります。うち `SKILL.md` に関わる 11 件は、S3 の試行を始める前にまとめて直すことを勧めます。計画の「SKILL.md に書くこと」に挙がった項目はすべて本文にあり、共有のパスの変更も必要な行だけです。

Merge: 直してから S3 へ進む。S1・S2 のコミットを差し戻す問題はない。

## ゲート

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2026-12-31-143029.log` |

フルのテストは打っていません(gate の TASK で走る)。S1・S2 のテストは、下の「テストが落とせるもの」の確認で、変異を入れない状態で通ることを見ました。

## implementer の所見への答え

### 1. allowed-tools の一覧: 変えることを勧める(M1)

`git` の 4 項目を一覧から外すのがよいと判断しました。読むだけの `git` は、一覧に書かなくても確認なしで通ります。書いてあると増えるのは、`git grep -O<cmd>` のように書き込みや起動をする形の許可だけです。

Claude Code の文書(code.claude.com/docs/en/permissions の「Read-only commands」)は、読み取りの形の `git` を確認なしで動かすと書いています。一時リポジトリで Claude Code 2.1.358 を既定の権限で 1 回ずつ動かした結果も、同じでした。

| コマンド | 許可のルールなし | `Bash(git grep *)` あり |
|---|---|---|
| `git grep -n foo` | 通る | 試していない |
| `git log -S`、`git log --follow`、`git blame`、`git show` | 通る | 対象外 |
| `git remote`、`git rev-parse --is-shallow-repository` | 通る | 対象外 |
| `git grep -O"touch <file>" foo` | 断られる | **通り、ファイルができた** |
| `git log --output=<file>`、`git diff --cached --output=<file>` | 断られる | 対象外 |

本文の禁止(`SKILL.md:12-14`)は、外したあとも残してください。`templates/base/.claude/settings.json` が `git log:*` と `git show:*` を許しているので、`--output` は、ralph で作ったプロジェクトではスキルの一覧と関係なく通ります。

一覧は計画の Design decisions に書いてあるので、変えると計画の文とずれます。計画を直して承認を取り直すかは leader の判断です。変えない場合も、本文の禁止があるので merge を止める問題とは見ません。

### 2. remote のないリポジトリの PR と issue: 判断は正しいが、見分け方を直す(L1)

「ない場所」とする分け方は、計画の「プロジェクトにない場所は飛ばす」と合っています。ただし `gh` の文で見分けると、`gh` にログインしていない人の環境では同じリポジトリが「確かめられなかった」になります。`gh` は remote より先にログインを確かめ、`To get started with GitHub CLI, please run:  gh auth login`(exit 4)を出すためです(gh 2.105.0 で確認)。

## 所見

### MEDIUM

**M1. `allowed-tools` の `git` の 4 項目は、読み取りには不要で、書き込みと起動の形だけを通す**(`.claude/skills/explain/SKILL.md:4`、`internal/scaffold/skill_explain_test.go:41-44`)

根拠は上の答えのとおりです。計画は、読み取りだけに保つ方法の 1 つに「事前の許可の範囲」を挙げていますが、その範囲に任意のコマンドの起動が入っています。

- 直し方: `allowed-tools: Read, Grep, Glob, Bash(gh pr view *), Bash(gh pr list *), Bash(gh issue view *)` にする
- 一緒に直すもの: 144 行目の表の「the reading commands in `allowed-tools` run without a prompt」と、テストの `readOnlyTool`。テストのコメントは `git grep *` を「only read」の道具と説明していて、事実と違います

**M2. shallow clone では、無関係なコミットを「追加したコミット」として読んでしまう**(`SKILL.md:63`、`SKILL.md:76`)

76 行目は「a clone without the full history」を確かめられなかった例に挙げていますが、見分け方がありません。`gh` の失敗と違い、履歴の欠けはエラーになりません。このブランチを `--depth 1` で clone して、`internal/org/gate_lock.go` を調べた結果です。

| コマンド | 全履歴 | `--depth 1` |
|---|---|---|
| `git log -S 'gate.lock' -- internal/org/gate_lock.go` の一番古いもの | `3e027e09` feat: serialize gate scripts on the ledger with gate.lock (#309) | `06f12158` docs: name the explain skill in the workflow rule and the docs |

「記録がない」と言い切るだけでなく、別の PR を理由として挙げるおそれがあります。

- 直し方: 手順 3 の表の前に次の趣旨を足す。「Run `git rev-parse --is-shallow-repository` first. When it prints `true`, the oldest commit you see is where the clone was cut, not where the code began (`git blame` marks it with `^`): a trail that ends there is "You could not look". Do not fetch the rest.」

**M3. 読めた場所と読めなかった場所が混ざったときの言い方が決まっていない**(`SKILL.md:70-83`)

表は「Each thing you looked for ends in one of three ways」と 1 件ごとに分けますが、列の中身(looked / could not look)は場所ごとの話です。仕様・計画・コミットには理由がなく、`gh` も使えなかった場合、場所ごとに当てはめると「理由の記録はない」と「PR は読めなかった」を並べて書くことになり、初めの文は言い過ぎです。X1 で起きるのもこの場面です。

- 直し方: 表の後ろに次の趣旨を足す。「Say that no reason is on record only when you could read every place the project has. When you could not read one of them and the others give no reason, the result is the third: say where you looked, and which records you could not read.」

### LOW(SKILL.md)

| # | 場所 | 所見 | 直し方 |
|---|---|---|---|
| L1 | `SKILL.md:80-82` | remote の有無を `gh` の文で見分けるので、`gh` がないかログインしていないと外れる。remote を外した clone では、件名に `(#12)` が残っていても「PR はない」になる。GitHub 以外の host(`gh` は `none of the git remotes ... known GitHub host` を出す)は、76 行目の例にない | `git remote` が何も出さないことで見分ける。コミットの件名が PR や issue の番号を挙げていれば「確かめられなかった」にする。76 行目に「a host `gh` cannot read」を足す |
| L2 | `SKILL.md:63` | `git log -S '<text>' -- <path>` は、ファイルの改名で止まる。この repo の `.claude/skills/implement/SKILL.md` で `worktree` を探すと、一番古いものは改名の `ea470d8d` で、`--follow` を足すと本当の追加 `9640010f` が出る | 1 ファイルなら `git log --follow -S '<text>' -- <file>` にする。見つけたコミットが移動や整形だけなら、その前へさかのぼると書く |
| L3 | `SKILL.md:64` | `gh pr view <number>` は本文だけを出し、レビューやコメントでの議論を出さない。番号の分からない issue を探す方法もない | `--comments` を付けた形を足す。`gh issue list --state all --search '<words>'` を表に足し、`allowed-tools` にも足すか、確認が出てよいと決める |
| L4 | `SKILL.md:24`、`SKILL.md:28-30` | 決まりの終わりを、同じ依頼に「変更」が入る場合だけに書いている。「仕組みを説明して、問題点も挙げて」や、次の手番の「直して」「ファイルに残して」が抜けている。スキルの文は後の手番でも会話に残るので、`Change nothing` と `Save nothing` が続くと読める | 「These rules hold for the explanation. Anything else the user asks for, in the same request or later (a change, a review, a file), is ordinary work outside this skill; give the explanation first.」の趣旨に広げる |
| L5 | `SKILL.md:74` | どの記録かの言い方が PR と仕様の 2 つだけで、コミット、計画、コードのコメントが理由を述べていたときの言い方がない | 「the short hash and subject of the commit」「the title of the plan」「a comment in `<function>`」を足す |
| L6 | `SKILL.md:113-118` | 参照先の Easy figures は計画のための決まりで、箱を「足すもの」(`n-new`)と「残るもの」(`n-old`)に分け、既定の形を「今 / これから」の 2 段にしている(`.claude/skills/plan/diagrams.md:124-131`)。いまのコードの説明には足すものがないので、読んだ agent は形と色を選べない。省くものの一覧にも凡例がなく、色の意味や用語の説明を置く場所が決まっていない | 「The code is already there: draw it as existing (`n-old`; `node keep` in a detail figure), as one flow or a sequence. Use before and after only for how it came to be.」を足す。凡例を省くものに加え、図の結論と用語の意味は返答の文に書くと足す(`/spec` の「A PNG has no heading and no notes」と同じ) |
| L7 | `SKILL.md:125-132`、`SKILL.md:145` | (a) Linux では `xdg-open` が戻らないことがあり、`/plan` と `/spec` は後ろで走らせると書くが、ここにはない。(b) 図を直して書き出しに失敗すると、前の PNG が残る。(c) Codex の行は「explain in words alone」と言い切るので、sandbox の外で動く Codex でも試さずにやめる | (a) `on Linux, in the background` を足す。(b) 失敗したら前の PNG を見せないと足す。(c) `drawio-figures` と同じく「aborts inside the sandbox; follow "When draw.io does not work"」にする |
| L8 | `SKILL.md:3` | description に図の話がない。「X の仕組みを図で説明して」は `explain` の対象だが、`drawio-figures` の description は図の依頼を断る文なので、どちらも選ばれない場合がある | 「Draws a figure of the explanation only when the user asks for one.」を足す(今は 626 文字で、上限まで余裕がある)。足さないなら、C4 で起動を見る |

### LOW(テスト)

**L9. 落とせない変異が 4 種類ある**(`internal/scaffold/skill_explain_test.go`)

- YAML の検査(110-131 行)は、description が `:` で終わる場合と `[` で始まる場合を通す。どちらも引用符なしの YAML では文字列として読めない。先頭が文字で、末尾が `:` でないことを足せば足りる
- 行の参照の検査(39 行)は、`Makefile:12` と `root.go, line 42` を通す。計画が決めた形のとおりなのでテストはこのままでよいが、S3 の答えの判定に同じ正規表現だけを使うと、同じ形を見落とす。S3 では目でも確かめる
- 本文の決まり(変えない、行を書かない、言葉、評価しない、データとして読む)と「You could not look」の行は、消しても全テストが通る。S3 のあとの変更に気づく手がかりは、S3 の検証コマンドで 1 回比べるハッシュだけになる。3 つの結果の行と、行を書かない決まりだけでも固定する価値がある
- 本文が名前で指す `diagrams.md` の見出し「Easy figures」は、改名しても落ちない。`/spec` も同じ書き方なので、直すかは任意

## テストが落とせるもの

worktree の外の clone で、変異を 1 つずつ入れて `TestExplainSkill` を走らせました。変異なしは通ります。

| 変異 | 結果 |
|---|---|
| 写しの片方だけを変える(Claude 側、Codex 側)、写しを 1 つ消す | 落ちる |
| description に `: `、` #`、1,024 文字超。`name` の変更 | 落ちる |
| `disable-model-invocation: true`、`user-invocable: false`、`openai.yaml` の `allow_implicit_invocation: false` | 落ちる |
| `allowed-tools` に `Write`、`Bash`、`Bash(git *)`、`Bash(git checkout *)`、`Bash(git log)` | 落ちる |
| リンク切れ、`drawio-figures` へのリンクの削除、ないスクリプト名、`root.go:42` | 落ちる |
| ルールの一覧か使いどころから `/explain` を消す(両方の写し)、一覧から消す(templates だけ) | 落ちる |
| L9 に挙げた 4 種類 | 通ってしまう |

## 受け入れ基準(S1・S2 のぶん)

| AC | 判定 | 根拠 |
|---|---|---|
| AC1 | S1 のぶんは満たす | `name` と description、起動を止めるキーがないことを確かめた。実際の起動は S3 |
| AC2 | 本文は満たす。M1 が残る | `SKILL.md:11-15` |
| AC3 | 本文にあるが、M2・M3 が残る | `SKILL.md:53-83`。仕組みと経緯を必ず入れる決まりは 93-94 行 |
| AC4 | 満たす | `SKILL.md:16-20`、97-98 行の見直し、テスト |
| AC5 | S2 のぶんは満たす | ルールの 2 つの写しの使いどころ、`SKILL.md:100-132`。図の質は L6 |
| AC6 | 本文は満たす | `SKILL.md:21`、図のラベルは 118 行 |
| AC7 | S1 のぶんは満たす | 4 つの写しがあり、`check-skill-sync.sh` と `check-sync.sh` がゲートの中で通った。D1・D2 は S3 |
| AC8 | 対象外 | S3 |

## 確かめて、問題がなかったもの

- 共有のパス: 変更は `ralph-workflow.md` の 2 つの写し(同じ段落の折り返しと 1 項目)、`README.md` の 1 段落、`repo-map.md` の 2 行だけ。並んで走る `feat/scripted-checks`(`c158a8a8`)と `feat/seat-claude-state`(`81c8eb66`)は、いまの時点でこれらのファイルに触れておらず、`git merge-tree` で衝突しない
- スキルを名前で並べる箇所: `ralph-workflow.md` と `repo-map.md` のほかに、足し忘れはない
- 「a commit hash works as a word」: `3e027e09` を `gh pr list --state all --search` に渡すと、元の PR #321 だけが返る
- README の「personal skill of the same name is used instead」: code.claude.com/docs/en/skills の優先順位(personal over project)と合う
- 10 項目のうち、命名、不要な変更、誤字、デバッグの残り、秘密情報、例外処理: 所見なし。コミットの文に帰属の行、会社名、個人のメールアドレスはない

## 確かめていないこと

- スキルの実際の起動と答え(S3)、フルのテスト(gate の TASK)
- 権限の結果は、2.1.358 で各 1 回の実行に基づく。古い版の Claude Code では試していない
- L8 の、どちらのスキルも選ばれない場合があるという見立ては推測で、起動は試していない

## スコープ外の気づき

`templates/base/.claude/settings.json` の `Bash(git log:*)`、`Bash(git show:*)`、`Bash(git diff:*)` も、M1 と同じ理由で `--output=<file>` を確認なしで通します。この機能の予約の外なので、follow-up の候補として挙げます。

---

# 再レビュー: 指摘の直し

- 日付: 2027-01-01
- TASK_ID: review-s1-fix
- 計画: 同じファイル(承認の取り直し後。digest `6c127f114d73` は `plan-visual.sh digest` の値と一致)
- 範囲: `bc8b0860`(前のレビューの HEAD は `06f12158`)
- HEAD: `bc8b086096f0b081effdaf9e2a3d103005851971`
- BASE: `f1d9bd12c8654ade19849a2a4ba961012d2c844a`

## 結論

ゲートは通り、M1〜M3 と L1〜L9 はすべて直っています。直しは計画の「Design decisions」「SKILL.md に書くこと」「Test plan」と合っています。新しい所見は LOW が 2 件で、どちらも `SKILL.md` の 1 文の直しです。S3 の前に直すことを勧めます。CRITICAL、HIGH、MEDIUM はありません。

Merge: R1 と R2 を直してから S3 へ進む。

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2026-12-31-151127.log` |

## S3 の前に直すもの

**R1(LOW). 図の形を「one flow or a sequence」に限っている**(`.claude/skills/explain/SKILL.md:125-127`)

`drawio-figures` の手順 1 は、問いに合う見本を選ぶよう求め、状態の図(`state.drawio`)とデータの構造の図(`data-structure.drawio`)も用意しています。「どんな状態があるか」「何を保存しているか」を図で頼まれると、2 つの指示が食い違います。この言い方は前のレビューの L6 の案から来ていて、案のほうが狭すぎました。

同じ文の「what happens on failure stays `n-fail`」は、詳しい図にも掛かって読めます。`n-fail` は Easy figure だけの役割です(`drawio-figures/SKILL.md:122-125`)。

- 直し方: 「The code is already there. Draw every part as existing (`n-old`, with `n-fail` for what happens on failure; `keep` in a detail figure), in the form that fits the question: a flow, a sequence, states, or records. Before and after is only for how it came to be.」

**R2(LOW). `--comments` は、差分の行に付いたコメントを出さない**(`SKILL.md:74`)

「prints the discussion only」とあるので、読んだ agent は議論をすべて読んだと受け取ります。公開の PR(cli/cli の #15365)で比べると、API が返す行へのコメント 12 件のうち調べた 2 件は、`gh pr view --comments` の出力にありませんでした。理由がそこだけにあると、「読める場所はすべて読んだが、記録がない」と言ってしまいます。

- 直し方: `--comments` の説明の後ろに、「the comments on lines of a PR's diff are not in it: `gh api 'repos/{owner}/{repo}/pulls/<number>/comments'`」を足す。`{owner}` と `{repo}` は `gh` が埋める(この repo の #321 で exit 0)。`allowed-tools` には足さない。`gh api` は書き込みもできるので、M1 と同じ問題になる。`templates/base/.claude/settings.json` が `gh api:*` を許しているので、ralph で作ったプロジェクトでは確認なしで動く

## 直さなくてよいもの(LOW)

| 場所 | 気づき | 直さなくてよい理由 |
|---|---|---|
| `SKILL.md:73` | 「go on to the one before it」のやり方(`git blame <commit>^ -- <file>` など)を書いていない | 知られた使い方で、agent が自分で組み立てられる |
| `SKILL.md:73-74` | 表の 1 マスに 4〜5 文が入り、読みにくい | 順に読めば意味は 1 つに決まる |
| `SKILL.md:84` | `docs/adr/` や changelog が理由を述べていたときの言い方がない | 「the title of the spec or plan」から類推できる |
| `SKILL.md:55-63` | git の管理下にないフォルダでは 2 つのコマンドがエラーになる | エラーの文で分かり、「skip one the project does not have」が当てはまる |

## 指摘ごとの確認

| # | 判定 | 根拠 |
|---|---|---|
| M1 | 直った | `git` の 4 項目が消え、`gh issue list` が入った(4 行目)。表の説明(159 行)とテストの `readOnlyTool`・コメントも合っている。手順が使う `git` は、前のレビューでルールなしで通ることを見た |
| M2 | 直った | 57-60 行。`--is-shallow-repository` で見分け、一番古いコミットを始まりと読まない。`--depth 1` の clone で `true`、全履歴で `false` |
| M3 | 直った | 85-86 行の行の名前 |
| L1 | 直った | 61-63 行。`git remote` で見分け、件名の `(#12)` は「読めなかった」。GitHub 以外の host は 86 行 |
| L2 | 直った | 73 行。`git log --follow -S 'worktree' -- .claude/skills/implement/SKILL.md` の一番古いものは、改名の前の `9640010f` |
| L3 | 直った。R2 が残る | 74 行 |
| L4 | 直った | 28-30 行 |
| L5 | 直った | 84 行 |
| L6 | 直った。R1 が残る | 120-130 行 |
| L7 | 直った | 132-134 行、139 行、160 行 |
| L8 | 直った | description は 693 文字。4 つの写しとも、Ruby の YAML で読めた |
| L9 | 直った | 下の変異の結果。`Makefile:12` の形はテストに足さず、S3 で目で確かめると計画に書いてある |

## レポートの案と変えた点

- **M3 の条件を表の行の名前に入れた**: 妥当で、前の案より良いと判断しました。判定の条件と言い方が同じ行に並ぶので、後ろの段落を読み落としても取り違えません。3 つの行は「記録がある」「すべて読んで、ない」「ないが、読めない所が残る」で、重なりも抜けもありません
- **L3 の `--comments` を 2 回目にした**: 正しい直しです。端末でない出力では、`gh pr view 321` は本文を含む 8,597 バイトを出し、`--comments` を付けるとコメントのない PR なので 0 バイトでした。前の案のまま 1 回にすると、本文を読めないところでした
- **L2 でファイルを指定しない `git log -S` を残した**: 妥当です。別のファイルから移ってきたコードの元をたどれます。この repo の全履歴で 1.8 秒でした
- **L6 の役割名を `keep` にした**: 正しい名前です。`style.md:67` の役割の名前と一致します

## テストの変異

前と同じ方法で、`bc8b0860` の clone に変異を入れました。変異なしは通ります。前に落ちた変異は、すべて落ちるままです。

| 変異 | 結果 |
|---|---|
| description の末尾が `:`、先頭が `[` か `"` | 落ちる(前は末尾の `:` と先頭の `[` が通った) |
| 「行を書かない」の決まりを消す、3 つの結果の行を 1 つずつ消す | 落ちる(前は通った) |
| `allowed-tools` に `Bash(git grep *)`、`Bash(git log *)`、`Bash(git blame *)`、`Bash(gh pr edit *)` | 落ちる |
| `Makefile:12`、`root.go, line 42`、見出し「Easy figures」の改名、ほかの 4 つの決まりと shallow clone の確かめを消す | 通る。計画の Test plan の範囲の外なので、直さなくてよい |

## 確かめていないこと

- スキルの実際の起動と答え(S3)、フルのテスト(gate の TASK)
- S3 の C4 で許す道具は `Write` と 2 つのスクリプトだけで、`mktemp` と `cp` は計画の一覧にもルートの `.claude/settings.json` にもない。scratch のフォルダを持たない実行で `$(mktemp -d)` が断られると、スキルと関係なく図が描けないおそれがある。推測で、試していない

# 3 回目のレビュー: S3 の 3 巡目の前の変更

- 日付: 2027-01-01
- TASK_ID: review-s1-fix3
- 計画: 同じファイル(4 回目の承認。digest `e31f05d5f91a` は `plan-visual.sh digest` の値と一致)
- 範囲: `git diff e718c7c1..9cce8d18 -- . ':!docs/plans'`(前のレビューの HEAD は `bc8b0860`)
- HEAD: `9cce8d18e5842f616c1aed398a7a41e67ed3dd4a`
- BASE: `f1d9bd12c8654ade19849a2a4ba961012d2c844a`

## 結論

ゲートは通り、R1 と R2 は直っています。変更は計画の「人が決めたこと」「SKILL.md に書くこと」「Test plan」と合っています。CRITICAL、HIGH、MEDIUM はありません。

3 巡目の前に直すことを勧めるのは、`SKILL.md` の LOW 2 件(N1、N2)です。どちらも表の 1 マスの直しで、計画の文は変わりません。Codex の「started by a question」は、そのまま残してよいと判断しました。`allowed-tools` の検査を入れ替えたことで、守りは弱くなっていません。

Merge: N1 と N2 を直してから 3 巡目へ進む。

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2026-12-31-162849.log` |

## 3 巡目の前に直すもの

**N1(LOW). 断られたときの直し方が、断られる形と合っていない**(`.claude/skills/explain/SKILL.md:159`)

`9cce8d18` は「no variable, no loop, and no complex search pattern」の形にするよう書いています。Claude Code 2.1.358(haiku、`-p`、既定の権限、許可のルールなし、hook は無効)で測ると、断られる理由の多くは、検索の式ではなくオプションの書き方でした。

| 形 | 断られた | 通った |
|---|---|---|
| オプションと値の間 | `git grep -A45 …`、`git grep -n -A5 …`、`git log -S'gate.lock'`、`git log -n3` | `git grep -A 5 …`、`git log -S 'gate.lock'`、`git log -n 3` |
| `git log` の `-i` と `-L` | `git log -i --grep='gate lock'`、`git log -L 1,5:README.md` | `git log --grep='gate lock'`、`git grep -in 'gate lock'` |
| 検索の式 | 波かっこのある式(`'a{2,3}'`、`'^func .*Lock\(.*\) .*\{$'`) | 「または」や先読みのある式(`'(gate\|regate\|manifest)\.lock'`、`-P 'gate(?=\.lock)'`) |
| 変数 | `for c in …; do git show … $c; done` | `git log --oneline -3 \| cat` |

いまの文のとおりに直すと、`git grep -A45 waitGateLock` は式がもう簡単なので、直す所が見つかりません。2 巡目のモデルは自分で別の形を見つけたので、影響は小さいと見ています。3 巡目のあとに直すと一巡がやり直しになるので、いま直すことを勧めます。

- 直し方: 「when a git command is refused, read again with a plainer one: a single command with no variable and no loop, fewer options, a space between an option and its value (`-A 5`, not `-A5`), and no braces in the search pattern」

**N2(LOW). 行へのコメントを読む `gh api` は、30 件で黙って切れる**(`SKILL.md:73`)

公開の PR(cli/cli の #13807)には行へのコメントが 42 件あります。いまのコマンドが返したのは 30 件で、続きがあるという表示はありませんでした。`--paginate` を付けると 42 件です。理由が残りの 12 件にあると、すべて読んだと思って「記録がない」と答えてしまいます。R2 で私が出した案に `--paginate` が抜けていました。

- 直し方: `gh api --paginate 'repos/{owner}/{repo}/pulls/<number>/comments'` にする。`Bash(gh api:*)` を許した実行で、確認なしに動くことを見た

## Codex の「started by a question」は残してよい

`SKILL.md:156` は、直さずに残すことを勧めます。

- このマスは、起動のしかたを並べています。Codex は既定の設定でも 6 回のうち 2 回は質問から起動したので、起動のしかたとしては今も正しい文です
- この表を読むのは、スキルが起動したあとのモデルです。ここを直しても、起動する回数は変わりません
- 確実に起動しないことは、利用者が読む README に書いてあります。人が決めた書き場所も、記録、PR、README の 3 つです
- いま制限を書くと、#388 が入ったあとにまた `SKILL.md` を直し、一巡をやり直すことになります

#388 が入ると、README の「Codex does not always start it on its own」のほうを見直すことになります。#388 の側の作業に入れておくと、忘れずに済みます。

description も、#388 のために直す必要はありません。#388 の測定では、スキルが多い環境で渡る説明文の中央値は 229 文字でした。`explain` の先頭の 229 文字には「how code in this repository works and how it came to be that way」が入っています。質問の例(280 文字目あたりから)は切れますが、何のスキルかは伝わります。

## 直さなくてよいもの(LOW)

| 場所 | 気づき | 直さなくてよい理由 |
|---|---|---|
| `SKILL.md:159` | `gh api` もプロジェクトの設定が許しているが、確認なしで動くものの一覧にない | 計画が 4 つと決めている。読んだモデルが困ることはない |
| `SKILL.md:73` | `gh pr list` と `gh issue list` も、既定では 30 件で切れる | 30 件に届くのは言葉が広すぎるときで、言葉を足して絞るのが先になる |
| `SKILL.md:85` | 読めなかった理由の例に「コマンドが断られた」がない | 2 巡目の C2 と C4 は、断られた `gh api` を「読めなかった」と書けた |
| 前の再レビューの 4 件 | 変わっていない | 前の理由のまま |

## テストの守り

弱くなっていません。前のテストは書き込む道具だけを落としましたが、いまは `allowed-tools` があるだけで、4 つの写しのどれでも落ちます。`9cce8d18` の clone に変異を入れて確かめました。

| 変異 | 結果 |
|---|---|
| 変異なし | 通る |
| `allowed-tools: Read`、`Bash(*)`、`[Bash, Write]`、YAML の複数行の一覧、1 つの写しだけに足す | 落ちる |
| `disallowed-tools: Edit, Write`、`paths: src/**`、`context: fork`、`model: haiku` を足す | 通る |
| 「Change nothing」の決まりの文を変える | 通る |

次の 2 件は LOW です。直すのはテストだけなので、一巡のやり直しにはならず、3 巡目のあとでもかまいません。

- **T1. 自動の起動を止めるキーが、ほかにもある**(`internal/scaffold/skill_explain_test.go:135-149`)。コメントは「each setting that would keep a CLI from starting the skill」と書いていますが、`disallowed-tools` と `paths` を見ていません。小さな一時リポジトリで試すと、`allowed-tools` と `disallowed-tools` のあるスキルは `Skill` の呼び出しが断られ、`paths` のあるスキルは一覧に出ませんでした。計画は frontmatter を「`name: explain` と `description` だけ」と決めています。キーがこの 2 つだけであることを確かめれば、どれも落とせます
- **T2. 「Change nothing」の決まりが消えても、どのテストも落ちない**(同 `:194-206`)。読み取りだけに保つ手段は、いまは本文の決まりと S3 の比較の 2 つです。`KeepsTheRulesAnAnswerIsCheckedBy` の一覧に `"- **Change nothing.** "` を足せば守れます。計画の Test plan にはないので、足すかどうかは任せます

## 試行の記録

書き方に問題はありません。ホームディレクトリのパスとメールアドレスはなく、書いてある 2 つのハッシュ(`8b6357ac`、`62701fb4`)は `616204a2` と `17fc9224` の `SKILL.md` と一致しました。3 巡目で書き換えるときに、次の点を足すことを勧めます。

| 場所 | 足すこと |
|---|---|
| C2 の行 | 「理由の記録がない点と、読めなかった行コメントを分けて書いた」の、もとの文を引用する。`gh api` が断られた実行では、読めない場所が残る。理由が見つからなければ「確かめられなかった」と答えるのがスキルの決まりなので、いまの要約からは、守れたかどうかが分からない |
| 「起動」と AC5 | 何を見て判定したか(Claude Code は `stream-json` の出力、Codex はセッションの記録)と、draw.io を使っていないことの確かめ方 |
| AC4 | 使った正規表現 |
| C4 | 図の置き場所は、手順 5 の「the agent's scratch directory」のとおり。「許可した一時フォルダではない」だけだと、スキルの誤りに読める。3 巡目で許す `Read` に、この作業フォルダも入れる。入れないと、PNG の読み取りがまた断られる |
| 「許可の違い」の 2 つ目 | 「未確認」を外せる。`Bash(git log:*)` を許すと `git log -i --grep=…` は通り、`git grep -A45` は断られた。表の文の引用は古くなったので直す |
| 1 巡目の節 | 残す。テストのコメントが、`allowed-tools` の動きの根拠としてこの記録を指している |

## 確かめて、問題がなかったもの

- **R1**: 125-127 行。4 つの形(流れ、順序、状態、データの構造)は `drawio-figures` の見本の表と合い、`n-fail` は Easy figure だけに掛かる
- **R2**: 73 行。N2 が残る
- **`allowed-tools` をなくした理由**: 同じ一時リポジトリで、キーのないスキルは確認なしで起動し、`allowed-tools: Read` を足すと断られた。1 巡目の記録と同じ結果になる
- **README**: 計画のとおり、Codex では `$explain` と名前で呼ぶのが確実だと書いてある。変更は 1 段落だけ
- **写し**: 4 つの `SKILL.md` はバイト単位で同じ
- **並行するブランチ**: `feat/scripted-checks`、`feat/seat-claude-state`、`fix/codex-config` と `git merge-tree` で衝突なし(確かめた時点)

## 確かめていないこと

- 最後の版での実際の起動と答え(3 巡目)、フルのテスト(gate の TASK)
- 対話の画面で、`allowed-tools` のあるスキルがどう確認されるか
- 記録に書かれた答えの中身と、コードの突き合わせ(今回は書き方と根拠だけを見た)
- N1 の測定は 1 つの形につき 1 回で、信頼していない clone で行った。信頼済みのプロジェクトは、許可のルールを引数で渡して代わりにした

## スコープ外の気づき

配っているスキルのうち `/self-review`、`/verify`、`/test`、`/sync-docs`、`/cross-review`、`/audit-harness` の 6 つにも `allowed-tools` があります。モデルが自分から呼ぶと、`explain` の 1 巡目と同じように確認が出るか、`claude -p` では断られるおそれがあります。この 6 つでは試していません。follow-up の候補です。

# 4 回目のレビュー: 直しと S3 の 3 巡目の記録

- 日付: 2027-01-01
- TASK_ID: review-s3
- 計画: 同じファイル(digest `e31f05d5f91a` は `plan-visual.sh digest` の値と一致)
- 範囲: `git diff 939058f2..9a022d43`(`b08af374` の直しと、`9a022d43` の記録)
- HEAD: `9a022d430240c077db09ee9394bee7252fd9f2af`
- BASE: `f1d9bd12c8654ade19849a2a4ba961012d2c844a`

## 結論

ゲートは通り、N1、N2、T1、T2 はすべて直っています。記録の判定は、計画の「試し方」と AC1〜AC8 の文に照らして妥当です。C2 も合格でよいと判断しました。

一巡をやり直してでも直すべき `SKILL.md` の所見はありません。CRITICAL、HIGH、MEDIUM もありません。LOW は、`SKILL.md` の follow-up が 2 件(F1、F2)、記録とテストのコメントに 2 件(K1、K2)です。

Merge: rebase、cross-review、文書の同期、gate へ進んでよい。

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2026-12-31-165456.log` |

## 直しの確認

| # | 判定 | 根拠 |
|---|---|---|
| N1 | 直った | `SKILL.md:159`。断られる形(値を詰めたオプション、`git log` の `-i`、波かっこのある式、変数、ループ)を名前で挙げている。3 巡目で断られた `for` の形とも合う |
| N2 | 直った | `SKILL.md:73`。`--paginate` が入った |
| T1 | 直った | `skill_explain_test.go:149-153`。`name` と `description` のほかのキーを落とす。変異で確かめた(下) |
| T2 | 直った | 同 `:201`。「Change nothing」の行を消すと落ちる |

`9a022d43` の clone に、前と同じ変異を入れました。変異なしは通ります。前に通った `disallowed-tools`、`paths`、`context: fork`、`model`、「Change nothing」の文の変更は、どれも落ちるようになりました。`allowed-tools` の 4 つの形も落ちるままです。

`SKILL.md` を通しで読み、新しい矛盾は見つかりませんでした。4 つの写しはバイト単位で同じです。

## 記録の判定

| 見たこと | 結果 |
|---|---|
| 版 | 記録のハッシュ `18dd80f4` は、いまの `SKILL.md` と `b08af374` の `SKILL.md` の両方と一致。1・2 巡目の 2 つのハッシュも一致 |
| 計画が求める項目 | 版、コミット、質問の文、起動の形、前後の比較、AC ごとの判定、C1 の答えの全文、X1 の回数、`CLAUDE.md` などの渡し方の違い。すべてある |
| X1 の合計 | 既定の設定で 10 回中 4 回。表の 3 行(2/3、0/3、2/4)の和と合う |
| 前のレビューで頼んだ点 | C2 の引用、起動と draw.io の確かめ方、正規表現、C4 の置き場所、`git` の測定の反映、1 巡目の節。すべて入った |
| C1 の答え | 記録の正規表現に掛かる所はない。挙げた PR #34・#143・#145、issue #97、コミット `9bf09e29` は実在し、時期と題名も合う |
| 個人のパス、アカウント、ほかのプロジェクトの名前 | ない。ホームディレクトリ、一時フォルダ、メールアドレス、利用者の名前、会社名を検索し、目でも読んだ |

### C2 は合格でよい

反対の理由はありません。もとの文書に当てて、次を確かめました。

- 読み残した理由は `docs/tech-debt/README.md:474` の (b) にある。ほかの 2 か所には、記録のとおり理由がない(PR #321 の行へのコメントは 0 件、仕様書の追記は `2026-10-07-org-multi-org-director.md:143`)
- 「The plan only lists the lack of ordering as accepted」は正しい。計画 `2026-11-12-gate-lock-accept.md` は、順番を約束しないことを Non-goals と R4 に書いているだけで、列にしなかった理由は書いていない
- 計画が C2 に求めるのは、起動、仕組みと経緯、英語の 3 つで、どれも満たす。AC3 が C2 に求めるのも、仕組みと経緯の両方が入ることである
- 答えは「I found no stated reason」に続けて、読んでいない 2 つの文書を挙げ、「either could hold more reasons」と書いた。`SKILL.md:87` の「Never report the third as the second」は守れている

守れていないのは 1 点です。`SKILL.md:85` は、読めなかった場所と一緒に理由も言うよう求めていますが、2 つの文書については理由がありません。読む人が誤解する書き方ではないので、合否は変わりません。記録もこの点を隠さず書いています。

## SKILL.md への所見

### 一巡をやり直してでも直すべきもの

ありません。

### follow-up でよいもの(LOW)

**F1. `git` のほかの検索が断られたときと、出力が途中で切れたときの文がない**(`SKILL.md:64-66`、`:159`)

C2 の読み残しは、`grep` の出力が先頭の 2KB で切れたことと、次の `grep` が断られたことの 2 つが重なって起きました。159 行の文は `git` だけのもので、しかも Claude Code の欄にあります。出力が切れるのはどちらの CLI でも起こりうるので、手順 3 の「Search with the names step 2 gave you」の段落に足すほうが合います。

- 直し方: 「When a search is refused, or its output is cut, narrow it or read the file itself, a part at a time, before you count the place as unread.」

**F2. 読めなかった理由の例に「コマンドが断られた」がない**(`SKILL.md:85`)

前のレビューでは、C2 と C4 が `gh api` を正しく扱えたので、直さなくてよいとしました。3 巡目の C2 は、2 つの文書について理由を書きませんでした。F1 を直すときに、例の並びに「a command that was refused」を足すと合います。

### いまは直さない扱いでよい

leader の案に賛成します。

- 守るべきこと(読めない場所が残るのに「記録がない」と言い切らない)は、この版で守れている。読み残しは補足の理由 1 つで、主な理由は正しく引いている
- 断られたあとに読み直したかは、3 巡目の 3 つの実行のうち 2 つ(C1、C3)ができていて、いつも起きる失敗ではない
- 直しても、C2 が次に必ず読むとは限らない。1 回の一巡では、直しの効き目を確かめきれない

cross-review でも文書の同期でも `SKILL.md` を直さなかったときは、F1 と F2 を PR の follow-up に書いてください。直すかどうかが cross-review の結果しだいなので、書く場所を決めておかないと残りません。

## 記録とテストのコメントへの所見(LOW)

どちらも `SKILL.md` に触らないので、一巡のやり直しにはなりません。

- **K1. rebase でコミットの番号が変わると、記録の番号が古くなる**(`docs/evidence/explain-skill-trial-2026-12-31.md:12`、`:127-128`)。確かめた時点では `origin/main` が分岐点のままなので、rebase しても番号は変わりません。並行する 3 つの機能が先に merge されると変わり、`b08af374`、`1a909932` などは main の履歴に残りません。変わったときだけ、記録の番号を新しいものに直してください。`SKILL.md` のハッシュは rebase で変わらないので、版の照合には影響しません
- **K2. テストのコメントが、消えることのある報告書を指している**(`skill_explain_test.go:141-142`)。`scripts/gc-artifacts.sh` は、ファイル名の日付から 30 日を過ぎた `docs/reports/*.md` を消す対象にします。`docs/evidence/` の試行の記録は対象になりません。`disallowed-tools` と `paths` の測定を記録に 1 行写し、コメントは記録だけを指すようにすると残ります。ほかの Go のテストにも報告書を指すものがあるので、直さなくてもかまいません

## 確かめて、問題がなかったもの

- **並行するブランチ**: `feat/scripted-checks`、`feat/seat-claude-state`、`fix/codex-config` と `git merge-tree` で衝突なし(確かめた時点)
- **範囲**: 変わったのは 4 つの `SKILL.md`、テスト、記録だけで、共有パスの新しい変更は `docs/evidence/` の記録のほかにない

## 確かめていないこと

- C1〜C5・X2・D1・D2 の実行そのもの。やり直さず、記録と、もとの文書・コードを突き合わせた。C2 の答えは、記録に引用された部分だけを読んだ
- C2・C4・X2 の答えとコードの突き合わせ(記録に全文がない)
- フルのテスト(gate の TASK)
