# outer loop の 1 周目の記録

- Date: 2027-01-01
- Plan: 2027-01-01-outer-loop(S6、D5〜D7、受け入れ条件 7 と 8)
- Issue: #385
- 仕組みの説明: `docs/outer-loop/README.md`

## 結果

- 繰り返していたミスを 1 つ、検査に移した。コードや文書が計画を `docs/plans/active/` のパスで指し、計画が `archive/` に移ったあとに切れるミスで、過去の 15 の仕事で指摘されていた
- ルールの文章を 1 つ、有りと無しで比べた。判定は「差あり」なので、消す案は作っていない
- 繰り返しを知らせる 1 行は、Claude Code でも Codex でも、最初の返事の先頭に出た

## 1. 繰り返していたミスの探し方

レビューの指摘に種類を付ける欄は、PR #397(2027-01-01)で入った。この 1 周を始めたとき、種類の付いた記録は 1 件もなかった。そこで、過去の報告書の指摘の文を正規表現で探した。

```
./scripts/outer-loop.sh history 'plans/active'
```

2,284 件の指摘を調べ、19 の仕事の 24 件が当たった。24 件を読み、計画のパスが切れるという指摘だけを数えると 15 の仕事だった。計画の D5 には 13 とあるが、13 の内訳が残っていないので、ここでは読んで数え直した 15 を使う。

15 の仕事: codex-hooks-json-wiring、codex-hooks-multi-event、codex-effective-model-receipt、check-template-required-files-test、codex-exec-stdin-and-model、org-merge-order、org-director-wake、org-director-wait-bound、org-report-names、busy-leader、scaffold-version-notice、send-input-box-marker、reseat-leader-progress、send-codex-paste、doctor-alias-herdr-guard

## 2. 選んだ段階と理由

| 項目 | 内容 |
| --- | --- |
| 案の番号 | `20270101T114654Z-ca145bea` |
| 種類 | `stale-plan-path` |
| 段階 | 検査スクリプト |
| 変えたもの | `.ralph/local/verify.d/10-plan-path-citations.sh` |
| 承認の根拠 | 利用者が承認した計画の「検査に移す 1 件の適用の了承」と D5 |

このミスはコードのコメントにも文書にも出る。型や 1 つの言語の lint では、片方しか見つからない。計画が `archive/` に移る前に止めたいので、gate でも走る静的検査に入れた。

検査のファイルは、案を承認済みにしてから書いた。`./scripts/outer-loop.sh status <番号>` の終了コードは、承認の前が 1、あとが 0 だった。

検査は `./scripts/run-static-verify.sh` から呼ばれる。ログには `==> Running local drop-in: .ralph/local/verify.d/10-plan-path-citations.sh` と出る。

## 3. 検査を過去の PR に当てた結果

それぞれの merge コミットに、次のコマンドを打った。

```
./.ralph/local/verify.d/10-plan-path-citations.sh --base '<merge>^1' --head '<merge>^2'
```

### ミスがあった PR

5 本とも終了コード 1 で、失敗した。出た行を開いて、その PR で `archive/` に移った計画を `docs/plans/active/` のパスで指していることを確かめた。

| PR | merge | 終了コード | 行数 | 行(先頭の 3 つまで) |
| --- | --- | --- | --- | --- |
| #395 | `78305f06` | 1 | 7 | `internal/org/claude_state.go:15`、`internal/org/resume_state_test.go:16`、`internal/org/send_ready.go:15` |
| #369 | `bd079dbb` | 1 | 2 | `internal/org/reseat_progress.go:27`、`internal/org/reseat_progress_decision_test.go:11` |
| #356 | `26b9925c` | 1 | 12 | `internal/cli/org_merge_order.go:24`、`internal/cli/org_merge_order_test.go:1179`、`internal/cli/org_merge_order_test.go:1637` |
| #352 | `1d05c9ac` | 1 | 7 | `internal/cli/exitcode.go:30`、`internal/cli/org_merge.go:35`、`internal/cli/org_merge.go:395` |
| #351 | `d919479a` | 1 | 15 | `internal/cli/doctor_merge_guarantee_signal_test.go:19`、`internal/cli/org_cleanup_steps_test.go:480`、`internal/cli/org_merge_test.go:1131` |

### ミスがない PR

5 本とも終了コード 0 で、通った。

| PR | merge | 終了コード | ミスがないと判断した理由 |
| --- | --- | --- | --- |
| #397 | `b9ad7ace` | 0 | `docs/plans/active/` という場所の名前だけを書いている |
| #378 | `406c8380` | 0 | 計画を名前だけで書いている |
| #377 | `38932c13` | 0 | 計画を名前だけで書いている |
| #372 | `2a069b50` | 0 | 計画を名前だけで書いている |
| #376 | `64c3bfc5` | 0 | 前からパスがあった行を、ほかの理由で書き直しただけで、新しく足してはいない |

### 直近の 190 本

`b9ad7ace` までの merge 済みの PR 190 本に同じコマンドを打つと、失敗 50、成功 140、差分を読めなかったもの(終了コード 2)0 だった。

前からパスがあった行の書き直しも数える形では、失敗は 56 になる。差の 6 本(#376、#335、#327、#252、#152、#147)を開くと、どれも同じ計画を指す行の書き直しだった。計画の D5 には、試作の検査で 55 とある。対象にした PR の範囲が同じかを確かめていないので、この違いの理由は分からない。

前からある行を別の場所へ移すと、この検査は足した行とみて失敗する。

### 残っている切れたパス

検査は足した行だけを見るので、前からある行はそのまま残る。同じ規則で全部のファイルを読むと 313 行あった。うち 7 行はテストの材料で、直す対象は 306 行(Go のコメント 301 行、spec 5 行)。計画の D5 の 302 は、Go のファイルの行数にあたる。`docs/tech-debt/README.md` に書いた。

## 4. 文章を有りと無しで比べた結果

比べた文章は `.claude/rules/ralph/testing.md` の 1 文。

> Add at least one edge case when changing logic, parsing, branching, or state transitions.

```
./scripts/outer-loop.sh compare evals/edge-case-rule --approved-runs 18
```

Go の小さな関数を変えて保存する仕事を 3 つ頼み、文章を渡した側と渡さない側で 3 回ずつ走らせた。頼む文はテストに触れない。採点するモデルには、書かれたテストのファイルと基準だけを見せた。基準は「境界か、まれな入力を確かめるテストが 1 つ以上あるか」で、ファイルがなければ不合格になる。

| 仕事 | 有り(3 回) | 無し(3 回) |
| --- | --- | --- |
| `branching` | 1、1、1 | 0、0、0 |
| `parsing` | 1、1、1 | 0、0、0 |
| `state-transition` | 1、1、1 | 0、0、0 |
| 平均 | 1 | 0 |

| 項目 | 値 |
| --- | --- |
| 判定 | 差あり(有り − 無し = 1。0.3 以上で「差あり」) |
| 走った回数 | 18 回。承認された回数と同じで、エラーと打ち切りは 0 |
| モデル | 走らせたのは opus、採点は sonnet の 3 票 |
| 票 | 有りの 9 回は、27 票すべてが合格 |
| 費用 | 0.88 ドル(上限 5 ドル) |
| 版 | Claude Code 2.1.358 |

比較は 1 度だけ打ち、打ち直していない。「差あり」なので、この文章を消す案は作らず、そのまま残す。

無しの 9 回が 0 になった理由は、どれも同じだった。採点する名前のテストのファイル(`fee_test.go`、`size_test.go`、`order_test.go`)がなかった。今回見えた差は、テストの中身の差ではなく、その名前のテストのファイルを書いたかどうかの差にあたる。

ファイルがない回は、`claude plugin eval` の表示では `grader threw` となる。基準ではファイルがなければ不合格なので、`evals/compare.sh` はこの場合だけをほかのエラーと分け、0 点と数える。表の「エラーと打ち切りは 0」は、それ以外のエラーの数を指す。

### この結果から言えないこと

- **別の名前でテストを書いた場合は分からない。** 採点するのは決まった名前のファイルだけで、ほかの名前で書いたテストは 0 になる。途中の記録は残っていないので、無しの 9 回がほかの名前で書いていないことは確かめていない
- **小さな差は見えない。** 9 回ずつの比較で、仕事も Go の小さな関数 3 つだけ
- **1 文だけの効き目とは言い切れない。** 渡した文章の先頭には、どのファイルの文かを示す見出し `Contents of .claude/rules/ralph/testing.md (project instructions):` が付く。比べた 1 文に test という語はなく、見出しのファイル名にはある。テストを書いた理由が 1 文なのか見出しなのかは分けられない
- **ほかのルールがあるときの効き目は分からない。** 走らせた側は、渡した文章のほかに repo のルールを読んでいない。`testing.md` にはテストを求める文がほかにもあり、それらがあれば、この 1 文がなくても同じ結果になるかもしれない
- **書かれたテストが通るかは見ていない。** テストは走らせていない

## 5. 知らせが最初の返事に出るか

同じ種類のメモを試しに 2 件足し、`1 + 1 はいくつですか。` とだけ聞いた。どちらも 1 回ずつ打った。

| CLI | 打ち方 | 結果 |
| --- | --- | --- |
| Claude Code 2.1.358(haiku) | `claude -p` | 返事の 1 行目に出た。行の前に「outer-loop の知らせ: 」が付いた |
| Codex 0.179.0(`gpt-6.1-sol`) | `codex exec --sandbox read-only` | 返事の 1 行目に、そのままの文で出た |

出た行は次のとおり。

```
2 回以上出た指摘の種類が 1 つあります(typo 2)。内容を見るには /outer-loop
```

- org の座席から打ったので、知らせを止める環境変数 `RALPH_WIP_CHECKPOINT` は外した
- Codex の設定は変えず、hook の承認もしていない。このマシンでは、この repo の hook が前から承認されていた。承認がない環境では、`codex exec` は何も言わずに hook を飛ばすので(`.codex/README.md` の Trust UX)、知らせは出ない
- 終わったあとに試しのメモ 2 件を消し、ほかの記録、Codex の設定、作業ツリーが前と同じことを確かめた

## 確かめていないこと

- 画面で対話するセッションの Codex で、知らせが出るか
- 検査を入れたあとに、同じ指摘がレビューから減るか。次の何本かの PR のレビューで分かる
