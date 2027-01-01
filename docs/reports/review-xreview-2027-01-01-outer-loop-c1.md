# Cross-review triage report: outer-loop c1

- Date: 2027-01-01
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 2d8744e970830c98efe8545cb5ee7bdde9309dbb
- Base: origin/main
- Cycle: 1/2
- Total reviewer findings: 5
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=2, DISMISSED=3

## Triage context

- Diff: origin/main...2d8744e970830c98efe8545cb5ee7bdde9309dbb
- Review report: docs/reports/review-2-2027-01-01-outer-loop-reviewer.md(1 回目は docs/reports/review-2027-01-01-outer-loop-reviewer.md)
- Summary: コード、hook、検査、スキル、手引き、1 周の記録を読み終えた。テストは共通の関数と、案、対応済み、hook、比較の節を読んだ。merge を止める所見はない。W1 は 2 回目のレビューで見落としたもので、1 回目の M1 と同じ種類の穴が 1 行分残っている

## ACTION_REQUIRED

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| W1 | spec-gap | LOW。人の承認を守る禁止文を、消す案にできる。`protected-rules.tsv` の 11 行目は「人の承認や決定を偽って、承認されていない作業が進む」事故を防ぐ行だが、`/director` の「自分の判断で承認しない」や `/outer-loop` の「Run `accept` or `decline` only after the user has answered」には当たらない。詳細は下 | 問題は本当にある。写しの repo で `propose --stage remove` が通った。いま直すかは迷う。消すには「差なし」の比較、利用者の承認、PR のレビューが要り、すぐに文が消えることはない | `docs/outer-loop/protected-rules.tsv:11`、`tests/test-outer-loop.sh` |
| W2 | stale-doc | LOW。`AGENTS.md` は、座席も `note` を打ってよいと書いている。書き込みを worktree に限られた座席では、main の worktree の `.harness/state/outer-loop/` に書けず、メモは残らない。詳細は下 | 同じ制限を真似た環境では、終了コード 1 でメモが残らなかった。codex の座席そのものでは試していない。失われるのはメモだけで、作業は止まらないので、いま直すかは迷う | `AGENTS.md:90`、`docs/outer-loop/README.md:69` |

### W1: 人の承認を守る文が、守る表から漏れている

写しの repo で、判定を「差なし」にした比較の結果を付けて `propose --stage remove` を打った。次の文は断られず、案として残った。

- `.claude/skills/director/SKILL.md:2981` の「自分の判断で承認しない(分割計画の 2 行も `ralph org approve` も)」
- `.claude/skills/director/SKILL.md:1634` の「人か、人がはっきり承認と答えたときの director」
- `.claude/skills/director/SKILL.md:2197` の「codex を起動して hook を承認することもしない」。`internal/org/prompts/leader.md:1615` にも同じ内容の文がある
- `.claude/skills/outer-loop/SKILL.md:15` の「Run `accept` or `decline` only after the user has answered about that proposal」

11 行目の語の形は `user approved` や「人が承認」のように、承認が済んだことを述べる文に当たる。承認を禁じる文には当たらない。表の 3 列目にあるとおり、人が決めたかどうかを見分ける仕組みはないので、これらの文が唯一の守りになる。

直し方: 11 行目の語の形に、次を `|` でつないで足す。

```
(自分の判断|勝手に)[^.。]*承認|(人|利用者)がはっきり承認|hook を[^.。]*承認することも|\bonly after the (user|human)\b|\bbefore the (user|human) has\b
```

この形だけを、ルール、スキル、役割プロンプト、`AGENTS.md`、`CLAUDE.md` の 6,976 文に当てると 7 文に当たった。6 文は承認を守る文で、残る 1 文は `/outer-loop` の説明文(frontmatter の `description`)だった。この 7 文は、今の表ではどれも守られていない。テストの「消す案を断る文」に上の 4 文を足し、README の「分かっている限界」に、表に当たらない大事な文もありうると 1 行書くとよい。

### W2: 書き込みを worktree に限られた座席では、メモが残らない

`note` は、どの worktree から打っても main の worktree に書く。codex の座席に ralph が足す書き込み先は org の台帳のディレクトリだけで(`internal/org/permissions.go:248`)、渡す相手も leader と、機能の org の reviewer に限られる。implementer には渡らない。

main の worktree への書き込みを `sandbox-exec` で禁じて `note` を打つと、`Operation not permitted` と出て終了コード 1 になり、メモはどこにも残らなかった。既定の役割の設定では、`claude` が使えればどの座席も claude になるので、起きるのは codex を選んだ org に限られる。

直し方: README の「メモは漏れる」の項に、codex の座席では書けないことがあると足す。書けなかった座席は RESULT にその 1 文を書き、leader が代わりに `note` を打つ、と決めておけば記録は残る。

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| D1 | 却下した削除の案を、種類だけ変えてもう一度記録できる。写しで確かめた | 断るのは種類、段階、対象が同じ案だけだと、README と `--help` に書いてある。言い換えは、案を考える前に却下した案を読むスキルの手順 2 で防ぐ。1 回目のレビューで条件 4 を met としたときの判断と変わらない | already-addressed |
| D2 | 狭い検査を 1 つ承認すると、同じ種類のほかのミスの回数も対応済みになる | 計画が決めた数え方で、README の「知らせが出てから変更するまで」にもある。そのあと 2 回出れば、また知らせる | context-aware-safe |
| D3 | 比較で渡す文章には `Contents of .claude/rules/ralph/testing.md` の見出しが付くので、「差あり」が 1 文の効き目とは限らない | 1 周の記録の「この結果から言えないこと」に書いてある。「差あり」は文を残す側の判定なので、誤っても大事な文は消えない | already-addressed |

## 確かめたこと

- **Linux での動き。** HEAD の写しを Debian 12 のコンテナ(mawk、bash 5.2.15、jq 1.6)に入れて打った。`tests/test-outer-loop.sh` は 541 件すべて通り、31 秒で終わった。`10-plan-path-citations.sh` は `GITHUB_BASE_REF=main` で終了コード 0、`history 'plans/active'` は 1 周の記録と同じ 19 の仕事、24 件を返した。CI の ubuntu そのものではない
- **進行中のほかのブランチへの影響。** 手元の worktree にある `feat/runtime-check` と `fix/watch-stall` に新しい検査を当てると、どちらも終了コード 0 だった。この PR が先に merge されても、今の中身ならこの検査では落ちない
- **知らせにかかる時間。** `notice` は 3 回とも約 0.4 秒だった
- **git の状態。** 読む前と後で同じだった

## 確かめていないこと

- GitHub Actions での実行
- codex の座席で `note` を打ったときの実際の動き(W2 はコードと、同じ制限を真似た環境からの判断)
- `compare` の実行。有料なので打っていない

## このレビューが残した記録

レビュー中に hook がコマンドを 2 回止めたので、`AGENTS.md` の決まりに従って `note` を 2 件残した。種類はどちらも `hook-false-positive` で、2 回になったため、merge のあとに main で新しく開くセッションには知らせが出る。
