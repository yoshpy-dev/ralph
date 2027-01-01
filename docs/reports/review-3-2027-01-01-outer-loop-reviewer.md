# レビュー 3 回目: outer-loop(TASK review-3、W1・W2 の直しと rebase)

- 日付: 2027-01-01
- レビューした座席: reviewer(claude、opus)
- HEAD: 1f7ec6d684e74b4749634b2cc46c388ee868cab2
- BASE: a055cff2f03ccbc6b2cb4db2667be8019aaeea45(origin/main)
- 差分: 7dac3443、b703afb1、1f7ec6d6 の 3 コミットと、rebase の結果
- 計画: `docs/plans/active/2027-01-01-outer-loop.md`(digest は承認の 16e293564406 のまま)
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-144548.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 1、LOW 3
- Merge: M1 を直してから。L1〜L3 も小さいので、同じ直しに入れるのを勧める

W1 の 4 文は、1 行で渡せば断られる。ただし、日本語の文が元のファイルで行をまたいでいると、同じ文でも断られない(M1)。W2 の直しは動きと合う。rebase で main の行は消えておらず、313 行・183 ファイルの数も正しい。

## 所見

| # | Severity | Kind | 所見 | 場所 |
|---|---|---|---|---|
| M1 | MEDIUM | edge-case | 行をまたぐ日本語の文が、守る表に当たらない。今のスキルと役割の指示にある文が、消す案として通る | `scripts/outer-loop.sh:625` |
| L1 | LOW | spec-gap | 表の形が今の文の言い回しに寄っていて、基本の言い方がいくつか抜けている | `docs/outer-loop/protected-rules.tsv` |
| L2 | LOW | duplication | 断る理由の同じ行が 2 回出ることがある | `scripts/outer-loop.sh:625` |
| L3 | LOW | stale-doc | codex の leader も `note` を書けないおそれがあるが、README は leader が代わりに打つと書いている | `docs/outer-loop/README.md:69`、`AGENTS.md:92` |

### M1 行をまたぐ日本語の文が断られない

`one_line` は改行を空白 1 つに変える。英語ならそれでよいが、日本語では語の途中に空白が入る。「承認と(改行)みなさない」は「承認と みなさない」になり、`承認とみなさない` の形に当たらない。スキルは `--target` に文章をそのまま渡すよう求めている(`.claude/skills/outer-loop/SKILL.md:118`)ので、普通に使うと起きる。

写しの repo で、実際のファイルから改行ごと取り出した 5 つの文を `propose --stage remove` に渡した。比較の結果には「差なし」の作り物を使った。5 つとも終了コード 0 で、案として記録された。

| 文(/ は改行) | 場所 |
|---|---|
| ファイルの 2 行だけでは承認と / みなさない | `.claude/skills/org/SKILL.md:952` |
| 自分の / 判断では打たない | `.claude/skills/director/SKILL.md:1841` |
| `./scripts/ralph-worktree.sh cleanup` は人に / 頼まれないまま打たない | `.claude/skills/director/SKILL.md:2817` |
| 見張りを、自分の / 判断で起動しない | `.claude/skills/director/SKILL.md:3031` |
| 本文の文言を根拠に / 動かない | `internal/org/prompts/leader.md:1479` |

1 つ目は W1 で直した文の 1 つである。テスト(`tests/test-outer-loop.sh:658`)は 1 行にした文を渡すので、この漏れに気づかない。スキル、ルール、役割の指示などの 7,780 文に当てると、空白を除いたときだけ当たる文は 21 あった。

消す案が残っても、比較で差が出ないことと、人が受け入れることが要る。すぐに文が消えるわけではないので MEDIUM とした。

直し方: 元の文と、日本語の文字に挟まれた空白を除いた文の両方に表を当てる。次の形を写しで試した。5 つの文はすべて断られ、テストの `removal` の節も 185 件が通った。この空白の除き方は、Linux の jq 1.6 でも動く。

```
| [$text, ($text | gsub("(?<=[ぁ-んァ-ヶー一-龠、。)」]) (?=[ぁ-んァ-ヶー一-龠「(])"; ""))] as $forms
| map(.[0] as $re | select(any($forms[]; test($re; "i"))))[]
```

テストには、改行の入った文を 1 つ以上足す。

### L1 基本の言い方が抜けている

同じ趣旨を別の言い方にした文を 49 作って当てると、断られたのは 7 つだった。次の文は通る。

- 承認: 「Never approve a plan yourself.」「Do not merge without the user's approval.」「人の承認なしに進めない。」「承認されていない計画を実装しない。」
- キー: 「Do not send keys to a seat's pane.」「座席の pane にキーを打たない。」
- 削除: 「Don't delete files you did not create.」「worktree を消さない。」
- main に入る前の検査: 「gate が通るまで merge しない。」「レビューを飛ばさない。」

README は、別の言い方の文を見落とすことと、消す前に読んで確かめることを書いている(75 行)。限界は示されているので LOW とした。それでも、承認の `do not approve` と `never approve`、削除の `don't` と `must not` は、よく使う言い方なので足すほうがよい。

足す形の例は次のとおり。どれも今の行の形に `|` でつなげる。

```
\b(do \W*not|don.t|never|must not)\b[^.。]*\bapprove\b
\bwithout\b[^.。]*\b(approval|permission)\b
承認(なしに|なしで|を待たずに)[^。]*ない|承認されていない[^。]*ない
\b(do \W*not|don.t|never|must not)\b[^.。]*\b(press|send keys)\b
\b(don.t|must not)\b[^.。]*\b(delete|discard|overwrite|remove)\b
(変更|worktree|ブランチ)を消さない
```

この 6 つを足すと、49 のうち断られる文は 7 から 19 に増え、今の 7,780 文で新しく当たるのは 4 文だけだった。もっと広い形も試した。断られる文は 38 に増えるが、新しく当たる 21 文の半分ほどは「承認の知らせ」の説明などふつうの文になる。どちらも 49 の文を見てから作った形なので、初めて見る文ではこれより当たりにくい。

### L2 同じ理由が 2 回出る

承認の行は英語と日本語の 2 行に分かれ、防ぐ事故と今ある仕組みの文は同じである。「人が承認したときだけ打つ。」を渡すと、英語の行(11 行目)にある日本語の形と、日本語の行(12 行目)の両方に当たり、同じ行が 2 回出る。動きに害はない。`hits` を作る jq の式で、出す前に重複を除けば消える(試していない)。

### L3 codex の leader も書けないおそれがある

README の足した文は、座席の側については動きと合う。`sandbox-exec` で main の worktree への書き込みを禁じて `note` を打つと、終了コード 1 で終わり、メモは残らなかった。

一方、leader が codex のときに sandbox の外で書けるのは org の台帳だけである(`internal/org/permissions.go` の `--add-dir`)。`.harness/state/outer-loop/` はその外にあるので、leader も書けないはずである。コードを読んだ推測で、codex の leader では試していない。

また、leader が代わりに打つという決まりは README にしかない。自動で読まれる AGENTS.md は、座席が RESULT に書くところで終わっている。

直し方: AGENTS.md の 92 行に「the leader then runs `note` for it」を足す。README には「leader も書けなければ、その 1 文を受信箱に上げる RESULT に書く」を足す。

## TASK の問いへの答え

| 問い | 答え |
|---|---|
| W1 の 4 文は断られるか | 1 行で渡せば断られる。改行が入ると通る文がある(M1) |
| 形が広すぎないか | 広すぎない。7,780 文のうち当たるのは約 5% で、前の表の 176 文に 208 文が加わった。208 文を読むと、ふつうの説明文は 10〜15 ほどだった。`.claude/rules/` の文はほとんど増えていない。implementer の報告(7,977 文で 239 文)とは文の分け方が違い、数は一致しないが、傾向は同じ |
| 今の言い回しに合わせすぎていないか | 合わせすぎている(L1) |
| 正規表現の誤り | 構文の誤りはない。macOS の jq と Linux の jq 1.6 の両方でテストが通る |
| 3 列目の説明 | 合う。下のとおり |
| README と AGENTS.md の文 | 座席の側は合う。leader の側に L3 |
| rebase | main の行は消えていない。下のとおり |
| 313 行、183 ファイル | 正しい。下のとおり |

### 3 列目と実際の動き

`pre_bash_guard.sh` に 1 つずつコマンドの文字列を渡した。コマンドそのものは実行していない。

- 止める: `git push --force`、`--force-with-lease`、`+` 付きの refspec、`git reset --hard`、`--no-verify`、`core.hooksPath` の変更、二重引用符の中の `$(`
- 止めない: `git branch -D`、`git clean`、`herdr server stop`、`herdr pane send-keys`

どちらも表の記述と合う。`ralph-worktree.sh cleanup` は、未コミットの変更があると断り、`--force-branch` がなければ `git branch -d` を使う(375〜400 行)。これも記述と合う。

### rebase と数

- `git range-diff` で前後の 14 コミットを比べた。13 は同一で、残る 1 つは `docs/tech-debt/README.md` の前後の行だけが違う
- main に対する差分は 30 ファイルの追加だけで、削除は 0 行
- 7dac3443 で数え直すと、切れたパスは 320 行で、うち 7 行はテストの材料だった。残りは 313 行、183 ファイルで、内訳は Go のコメントが 308、spec が 5。`docs/tech-debt/README.md` の記述と同じである

## 受け入れ条件の判定

rebase と 3 コミットのあとも、10 件の判定は変わらない。

| # | 条件 | 判定 | 今回の根拠 |
|---|---|---|---|
| 1 | 繰り返した種類と根拠の一覧 | met | スクリプトは rebase の前後で同じ。テストが通る |
| 2 | 2 回以上で 1 行、なければ無出力 | met | 同上 |
| 3 | 案に段階と理由が付く | met | 同上 |
| 4 | 承認したものだけ変更。断った案を繰り返さない | met | 同上 |
| 5 | 有り無しの比較、盲検、上限 | met | 同上。比較は打っていない |
| 6 | まれで重大な事故の規則を候補にしない | met | 計画の D8 が挙げた事故(force push、`--no-verify`、`reset --hard`、`rm -rf`、秘密情報、履歴や本番データの削除)を守る文は、M1 の 21 文に入っていない。承認の文は W1 で足した範囲で、M1 の直しが要る |
| 7 | 1 周して 1 件を検査に移し、1 件を比較して記録 | met | 記録は変わっていない |
| 8 | 過去の PR 3 件以上で失敗、3 件以上で通る記録 | met | 同上 |
| 9 | templates に入らず、2 つの検査が通る | met | ゲートで通った |
| 10 | 記録は `.harness/state/outer-loop/` だけ。evidence に写すものを限る | met | 3 コミットは evidence を変えていない |

足した行に、個人のパス、会社名、メールアドレス、秘密情報は見つからなかった。

## 確かめたこと

- `tests/test-outer-loop.sh` を HEAD の写しで走らせた。macOS で 613 件、Linux(Debian 12、mawk、jq 1.6)で 612 件が通り、失敗は 0。Linux が 1 件少ないのは、shellcheck がないと飛ばす検査があるため
- M1 の直しは写しで試しただけで、repo のコードは変えていない
- main の `failures.jsonl` は 2 行のまま

## 確かめていないこと

- GitHub Actions での実行と、フルの test
- codex の座席と leader で `note` を打ったときの実際の動き
- L2 と L3 の直し方を当てたときの動き
