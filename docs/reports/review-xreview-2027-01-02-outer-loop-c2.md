# Cross-review triage report: outer-loop c2

- Date: 2027-01-02
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: a072c6570db610f780fb8cc7c7c6bc7faa9acd50
- Base: origin/main
- Cycle: 2/2
- Total reviewer findings: 3
- After triage: ACTION_REQUIRED=1, WORTH_CONSIDERING=2, DISMISSED=0

## Triage context

- Diff: origin/main...a072c6570db610f780fb8cc7c7c6bc7faa9acd50
- Review report: docs/reports/review-4-2027-01-02-outer-loop-reviewer.md(その前は review-3、review-2、review-2027-01-01 の 3 本)
- Summary: 差分を読み終えた。A1 は、1 つの仕事を 3 つの仕事と数え、起きていない繰り返しを知らせる不具合。今の HEAD をそのまま merge すると、最初に開くセッションでこの誤った知らせが出る。review-3 と review-4 で受け入れ条件 1 と 2 を met としたのは、この座席の見落としだった

## ACTION_REQUIRED

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| A1 | spec-gap | MEDIUM。`review-2-<日付>-<org>-reviewer.md` のように番号が日付の前に付く報告書が、別の仕事として数えられる。詳細は下 | 本当の問題で、今の HEAD で起きる。計画の D1 は、2 回目のレビューにあっても 1 回と決めている。回数はこの仕組みの土台で、merge の直後に誤った知らせが出る。直しは 1 行とテスト 1 語で済む | `scripts/outer-loop.sh:292`、`tests/test-outer-loop.sh:253` |

### A1: 同じ仕事のレビューが、別の仕事として数えられる

`slug_of` は報告書の名前から仕事の名前を取る。`review-` を外したあと、先頭が日付のときだけ日付を落とす。番号が先にあると日付が残り、仕事の名前が変わる。

| 報告書 | 取れる名前 | 正しい名前 |
|---|---|---|
| `review-2027-01-01-outer-loop-reviewer.md` | `outer-loop` | `outer-loop` |
| `review-3-2027-01-01-outer-loop-reviewer.md` | `3-2027-01-01-outer-loop` | `outer-loop` |
| `review-4-2027-01-02-outer-loop-reviewer.md` | `4-2027-01-02-outer-loop` | `outer-loop` |

メモも失敗の記録もない HEAD の写しで `notice` を打つと、次の行が出た。

```
2 回以上出た指摘の種類が 3 つあります(edge-case 3、spec-gap 2、stale-doc 2)。内容を見るには /outer-loop
```

根拠はどれも、この org の 1 つの仕事のレビューだった。正しく数えれば 9 つの種類はすべて 1 回で、何も出ない。受け入れ条件 2(2 回以上出た種類がなければ何も出さない)に反する。`history` が出す仕事の数にも、同じ `slug_of` を使う。

この形の名前を使ったのは、repo の履歴ではこの org の 3 本だけである。同じ日に 2 回目のレビューをすると、役割の雛形の名前では前の報告書と重なるので、番号を付ける org はまた出る。

直し方: 日付の前に番号があってもよいことにする。

```
sub(/^([0-9]+-)?[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]-/, "", name)
```

テストは、`section_org_reports` の名前の並びに `review-2-2027-01-02-my-task-reviewer` を足す。写しで試すと、この検査は直す前に落ち(1 のはずが 2)、直したあとに通った。`org_reports`、`together`、`reviews`、`history` の 4 つの節も 43 件すべて通り、`notice` は何も出さなくなった。

報告書の名前を `…-reviewer-2.md` の形に変えても、この 3 本は正しく数えられる。ただし、次に同じ名前を付けた org でまた起きるので、スクリプトを直すほうがよい。

## WORTH_CONSIDERING

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| W1 | edge-case | LOW。守る表の `(worktree\|ブランチ)は消さない` は空白を許さないので、「worktree は消さない」が当たらない。review-4 の L1 と同じ | 問題は本当にあるが、今の文に漏れはない。A1 を直すなら、` ?` を足すだけなので一緒に直せる | `docs/outer-loop/protected-rules.tsv:14` |
| W2 | error-handling | LOW。記録のディレクトリに書けないと、`propose`、`accept`、`decline`、`later` が約 40 秒待ち、ないロックを消すよう求める。詳細は下 | 写しで確かめた。起きるのは、書き込みを worktree に限られた環境で案を記録するときだけで、記録は壊れない | `scripts/outer-loop.sh:543` |

### W2: 書けないときに、誤った理由で長く待つ

`take_lock` は、ロックのディレクトリを作れない理由を見分けない。記録のディレクトリを書き込み禁止にして `propose` を打つと、40 秒後に次の文が出た。

```
waited too long for …/proposals.lock (pid unknown). If that process is not this script, remove the directory
```

`proposals.lock` はそもそも作られていないので、README の「困ったとき」に従っても直らない。

直し方: 繰り返しの中の `tries` を増やす行の前に、次の 1 行を足す。

```
[ "$same" -lt 20 ] || [ -d "$LOCK_DIR" ] || die "$LOCK_DIR cannot be made"
```

写しでは 3 秒で `cannot be made` と出て終わり、同時に書くテスト(`together`)も通った。

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|

1 回目の D1〜D3 は、今の HEAD でも判断が変わらないので、ここでは数えていない。

## 確かめたこと

- **ほかのブランチへの影響。** まだ merge されていない `feat/runtime-check` と `fix/watch-stall` に `10-plan-path-citations.sh` を当てると、どちらも終了コード 0 だった
- **CI の前提。** `verify.yml` は `fetch-depth: 0` で履歴を全部取るので、この検査は merge base を読める
- **名前の規則。** `docs/reports/review-*.md` の 19 本を `slug_of` に通した。仕事の名前を取り違えるのは、番号が日付の前に付く 3 本だけだった。insight event の仕事の名前に、数字で始まるものはなかった
- **テスト。** `tests/test-outer-loop.sh` は、スクリプトと表が同じ bc6cb185 の写しで、macOS 729 件、Linux 728 件が通っている(review-4)。A1 の形の名前を試すテストはなかった
- **git の状態。** 読む前と後で同じだった

## 確かめていないこと

- GitHub Actions での実行と、フルの test
- codex の座席で `note` や `propose` を打ったときの実際の動き
- `compare` の実行。有料なので打っていない
