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
