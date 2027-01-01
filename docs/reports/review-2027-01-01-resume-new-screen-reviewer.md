# レビュー: resume-new-screen(TASK review-1)

- 日付: 2027-01-01
- レビューした座席: reviewer(claude、opus)
- HEAD: 8f74cab046ac8c6c6969239d6ccd8f2a1f4e2d35
- BASE: 78305f06096d812a69e0a11a3ee6642d847a2dce(origin/main)
- 計画: `docs/plans/active/2027-01-01-resume-new-screen.md`
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-103918.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 3
- Merge: merge してよい。S7 の差分は別に見る

S1〜S6 は計画のとおりに実装されている。人の下書きに打つ道と、ほかの画面に Esc が届く道は、採った画面の範囲では見つからなかった。LOW の 3 件は、起きにくい画面への備えが 1 件と、文言の直しが 2 件である。

レビューのあいだに HEAD が `64676e8d` へ進んだ。変わったのは計画の承認の 3 行だけで、コードと文書は `8f74cab0` と同じである。

## 所見

### L1(LOW): 質問と選択肢のほかに文があっても、利用上限の選択画面と読む

場所は `internal/org/claude_limit_menu.go:57`(`claudeLimitMenu`)と `:71`(`claudeLimitMenuOffersWait`)。

照合は、最後の `▔` の罫線から下の、初めのまとまり(質問)と最後のまとまり(操作の案内)と、待つ選択肢の有無を見る。あいだに選択肢でない文があっても断らない。そのため、次の画面を利用上限の選択画面と読んだ。

1. 返事が、上限の行、`▔` の罫線、質問、選択肢を段落で引用している
2. その下に、`Switch model?` のような別の確認が開いている
3. その確認は自分の `▔` の罫線を持たず、操作の案内が小文字の `enter to confirm · esc to cancel` と一致する

この形の画面を作り、`claudeLimitMenu` が true を返すことを確かめた。別の確認が自分の `▔` の罫線を持つときは false になる。

確認が開いていれば Claude Code 自身の状態は `waiting` になるので、resume が Esc まで進むのは、理由が `dialog open` のときか、状態を読めないときである。許可の確認は理由が `permission prompt` なので止まる。3 の形の確認は、採った画面にも fixture にもない。前の版の確認は案内が大文字の `Enter to confirm · Esc to cancel` で、一致しない。起きにくいので LOW とした。

直し方の案: 質問と操作の案内のあいだのまとまりが、どれも番号の付いた選択肢の行で始まることを条件に足す。選択肢の折り返しは空行を挟まないので、採った 3 枚の画面は今までどおり読める。

### L2(LOW): Enter を求める画面に案内があるとき、飛ばした理由が下書きと同じ文になる

場所は `internal/org/seat_screen.go:44`。

`Press enter to continue` の画面で入力欄に案内か候補があると、resume は計画どおり Enter を押さない。このときの理由は `unknown screen: input box has text` だけで、うしろに説明が付かない。仕様の FR-2 の改訂は「そう判断した訳が付く」と書き、`/director` の skill はこの文を下書きがあるときのものと説明している。読んだ人は、入力欄にない下書きを探すことになる。

直し方の案: この分岐で `s.resume.Reason` に、画面が Enter を待っていて、Enter が候補を送るおそれがあることを足す。

### L3(LOW): 文の誤りが 2 か所ある

- `internal/org/usage_limit_screen.go:53` のコメントは、5 つの読み方をこの順に試すと書いている。実際には、`:213` で 4 つ目を 3 つ目より先に試す。2 つの形は重ならないので、結果は変わらない。
- 計画の 171 行目で、2 つの箇条書きが `30 秒に収まる- 薄い字の案内は…` とつながっている。改行を入れると承認のダイジェストが変わるので、直すかどうかは leader が決める。

## 重く見てほしい点への答え

1. **人の下書きに打つ道**: 見つからなかった。
   - 先頭の 1 字を除くのは、その字が反転していて、うしろに文字があり、その全部が薄いときだけである。1 文字の下書きと、案内と同じ文の下書きは、カーソルが先頭にあっても下書きになる。
   - text と ansi の 2 回の読みは、色を除いた文字が同じでなければ下書きとみなす。ロックの下でも 2 回とも読み直す。
   - send は同じ関数を使い、ほかの条件(3 回同じ画面、herdr、Claude Code の状態)は変わっていない。
   - 1 文字だけ打ち、カーソルをその字に戻し、うしろに薄い補完が残っている画面は、候補と読む。Claude Code がこの画面を出すかは未確認で、補完はふつうカーソルのうしろに出るため、所見にはしない。
2. **ほかの画面に Esc が届く道**: L1 の形だけだった。
   - ロックの下では、Claude Code の状態、herdr、画面の順に読み、すぐに Esc を 1 回押す。種類か上限の行が違えば押さない。
   - Esc のあとは、herdr、同じ上限の行、Esc のあとに読んだ Claude Code の状態の 3 つがそろうまで打たない。前に読んだ `waiting` は使わず、読めなくなったときも打たない。
   - 閉じたあとの入力欄に下書きが戻っていれば、打たずに `failed` になる。
3. **前の版の判定(AC3)**: 変わっていない。`testdata` の変更は追加の 53 件だけである。base の test と fixture を HEAD のコードに重ねて打ち、関係する 327 本がすべて通った。前からあるテストの変更は、期待値の追加、コメント 1 行、新しい 6 枚を分ける分岐、偽の herdr の Esc への応答である。
4. **codex、director、見張り**:
   - codex の座席では、色の読みも選択画面の照合も走らず、`blocked` は今までどおり飛ばす。
   - headless の director も選択画面を閉じて続ける。記録を残さないのは前と同じである。
   - 見張りは選択画面と新しい再試行の行を `usage_limited` に数え、通信断の再試行は stall のままにする。herdr が `blocked` の座席も、stall の条件がそろったときに画面を読むので数えられる。
5. **文書と公開できない情報**: 仕様 2 つ、skill 2 つ、rule、README、AGENTS.md、help は実装と合う(L2 の理由の文を除く)。写しは `check-sync.sh` と `check-skill-sync.sh` が一致と報告した。追加した 3,831 行とコミットの文に、会社名、メールアドレス、ホームのパス、pane や session の id、帰属の行はない。

## 受け入れ条件

| 条件 | 判定 | 根拠 |
|---|---|---|
| AC1 | 満たす | `TestOrgResume_ErrorScreens`(2 つの版、空行なし、ツールのあと、529、フォーカスの有無) |
| AC2 | 満たす | `TestOrgResume_Draft` の 11 通り |
| AC3 | 満たす | 上の 3 |
| AC4 | 満たす | `TestClaudeRetryLine`、`TestClaudeRetryLine_OnlyTheStatusLine`、`TestUsageLimitScreen_RetryLineNamesTheLimit` |
| AC5 | 満たす | `TestClaudeLimitMenu_Screens`、`TestWatchUsageLimit_TheMenuAndTheNewRetryLine`、`TestOrgResumeLimitMenu_NoOtherDialog` |
| AC6 | 満たす(待ちの 10 秒は S7) | `internal/org/resume_limit_menu_test.go` |
| AC7 | 満たす(Monitor の座席は S7) | `docs/evidence/claude-error-screens-live-2027-01-01.md`。記録を読んだだけで、打ち直していない |
| AC8 | 満たす(秒数は S7) | 上の 5 |

## 確かめたこと

`CHECKS:` の外で打ったもの。worktree の外に置いた写しと偽の herdr だけを使い、動いている座席と記録には触れていない。

- base の test と fixture を HEAD のコードに重ねた。`internal/org` の resume、send、利用上限、stall、result_missing と、`internal/cli` の resume、status、send の 327 本が通った。
- 条件を 1 つずつ外した 12 通りのうち、11 通りで新しいテストが落ちた。落ちなかったのは「codex の `blocked` は読まずに飛ばす」で、外しても、あとの判定が同じ理由で飛ばす。
- L1 と L2 の画面を作り、結果を読んだ。

## 確かめていないこと

- フルの test。gate の TASK で走る。
- 実機の動きと、本物の利用上限の画面。
- macOS 以外での動き。

# review-2: 所見の直しと、待ちの上限の 10 秒(S7)

- HEAD: b1bd4bfe47d3982fe749d8bb16ea602cff7870be(見た差分は `4b6106cb..b1bd4bfe`)
- BASE: 78305f06096d812a69e0a11a3ee6642d847a2dce(origin/main)
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-112123.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 1
- Merge: merge してよい

L1、L2、L3 のコメントは直っている。上限の 10 秒は、コード、help、文書でそろっている。新しい所見は、10 秒にしたことでほかの待ち時間と並んだ点が 1 件ある。

## 新しい所見

### N1(LOW): resume が選択画面を閉じているあいだに、push の起こし口がロックを取れず、5 分遅れることがある

場所は `internal/org/claude_limit_menu.go:103-110`(`defaultLimitMenuWait`)と `internal/org/director_wake.go:604`(`lockDirectorWakePane`)。

定数のコメントは、ロックを待つ側として send とほかの resume の 30 秒だけを挙げている。headless の director の pane では、見張りの push の起こし口も同じロックを待ち、その上限は 10 秒である。resume は Esc のあと最大 10 秒待ち、続けて文の入力と送信の確かめまでロックを持つので、合わせると 10 秒を超えうる。取れなかった起こし口は何も打たず、次に試すのは 5 分後になる(`directorWakeRetry`)。

起きるのは、利用上限の選択画面で止まった headless の director を resume が続けている数秒に、起こす件が重なったときだけである。打ち間違いにはならず、起こすのが遅れるだけなので LOW とした。コードを読んだだけで、実行していない。

待ちの長さは変えなくてよい。コメントに起こし口の 10 秒を足すか、`docs/tech-debt/README.md` の行に書けば足りる。

## 見てほしい点への答え

1. **L1 の直し**: 直っている。review-1 の画面は、質問が別のまとまりでも、選択肢と同じまとまりでも、選択画面と読まれなくなった。
   - 採った 3 枚は今までどおり読める。カーソルを 2 つ目と 3 つ目に移しても、行末に空白や CR があっても同じだった。
   - 選択肢の折り返し、選択肢のあいだの空行、番号が 2 桁の選択肢、選択肢のすぐ下の説明も読める。
   - 読まなくなった形は、選択肢のあとに空行を挟んで説明が続くものである。採った画面にはない。この形が出ると、resume は `skipped` にし、見張りは `usage_limited` に数えない。打つ側には誤らない。
   - 引用の下の別の確認を選択画面と読む形は、作れば 3 つ残る。確認に題がなく選択肢だけのとき、題が `1.` のような番号で始まるとき、引用との間に空行がないときである。どれも採った画面にないので、所見にしない。番号が前の選択肢より大きいことも求めれば、3 つとも外れる。
2. **L2 の理由の文**: FR-2 の改訂と `/director` の説明に合う。期待値を変えた `TestOrgResume_PressEnter_SuggestionInTheInputBox` は、main にはなく、この branch で足したものである。help のテストの「5 秒」の行も、この branch で足したものだった。
3. **秒数**: 今の上限は、コード、help、README、仕様 2 つ、skill 2 つとその写しのすべてで 10 秒である。残る「5 秒」は、計画、実機の記録の 1〜3、FR-5b の経緯、定数のコメントにあり、どれも前の上限か実測と読める。`internal/org/resume_limit_menu_test.go:263` の 5 秒は、2 回の画面の読みの間隔で、上限とは関係がない。
4. **受け入れ条件**: 次の表のとおり、すべて満たす。

| 条件 | 判定 | review-1 から足した根拠 |
|---|---|---|
| AC1〜AC5 | 満たす | 判定のコードの変更は L1 の条件と L2 の理由だけ。AC3 は下の「確かめたこと」 |
| AC6 | 満たす | 上限は 10 秒。Esc のあとの状態ごとのテストは変わらず通る |
| AC7 | 満たす | 実機の記録の 4。Monitor と背景のコマンドを残した 3 席ずつで 2 周、12 回とも届いた。本物の利用上限は確かめられなかったと書いてある |
| AC8 | 満たす | 上の 3。写しは `check-sync.sh` と `check-skill-sync.sh` が一致と報告した |

## 確かめたこと

`CHECKS:` の外で打ったもの。worktree の外の写しと偽の herdr だけを使い、動いている座席と記録には触れていない。

- base の test と fixture を今のコードに重ね、review-1 と同じ 327 本が通った。fixture は review-1 のあと変わっていない。
- 今の HEAD の関係するテスト 447 本が通った(`internal/org` 378 本、`internal/cli` 69 本)。
- 条件を 1 つずつ変えた 4 通りのうち、3 通りでこの branch のテストが落ちた。足した条件、折り返しの扱い、L2 の理由である。落ちなかったのは上限を 5 秒に戻したもので、定数と help の秒数を結ぶテストはない。次に秒数を変えるときは、手でそろえることになる。
- 追加した 115 行とコミットの文に、会社名、メールアドレス、ホームのパス、pane や session の id、帰属の行はない。

## 確かめていないこと

- フルの test。gate の TASK で走る。
- 実機の動き。記録を読んだだけで、打ち直していない。

# review-3: main(PR #397)への rebase のあと

- HEAD: 4a9481e44787c180ae347b181265d7ac4f5aa786
- BASE: b9ad7acee85c9a83e326160e57649fc7b11da37b(origin/main)
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-113948.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 0
- Merge: merge してよい

rebase で中身は変わっていない。増えた 2 コミットの文は、コードと記録に合う。

## 見てほしい点への答え

1. **rebase の前後**: 変わっていない。
   - `git range-diff 78305f06..84572c99 origin/main..HEAD` では、前の 17 コミットのうち 16 が同じで、違うのは「docs: describe how resume reads and closes the new screens」だけだった。違いは `docs/tech-debt/README.md` の前後の行である。
   - main と rebase 前の先頭を `git merge-tree` で機械的にマージし、増えた 2 コミットの手前の内容と比べた。違いは、`docs/tech-debt/README.md` の衝突の印の 4 行だけだった。両方が変えた `AGENTS.md` と `README.md` も一致する。
   - `docs/tech-debt/README.md` には、main が足すか書き直した 6 行と、この branch の 2 行がすべてあり、main が消した行は戻っていない。
2. **増えた 2 コミット**: 合っている。
   - N1 の記録は、ロックの待ちが既定で 10 秒(`defaultDriverCallTimeout`)、失敗のあとの再試行が 5 分(`directorWakeRetry`)であることと合う。コードの変更はコメントだけである。(g) は、実行せずコードを読んで見つけたことも書いている。
   - 実機の記録は、コミットを題名で指すようになった。2 つの題名に当たるコミットは、この branch に 1 つずつあり、どちらも rebase の前と同じ変更である。
3. **PR #397 との食い違い**: 直すものはない。
   - この branch が足した文に、廃止された `/verify`、`/test`、`verifier`、`tester` はない。PR #397 は、`internal/org`、`/org` と `/director` の skill、`agent-messaging.md`、仕様を変えていない。
   - 計画の Progress checklist には、前のひな形の `Verification artifact created` と `Test artifact created` が残っている。今のひな形では `Checks passed (./scripts/run-checks.sh)` の 1 項目である。項目の文を直すと承認のダイジェストが変わるので、所見にしない。

## この報告書の前の節にあるコミット ID

review-1 と review-2 の ID は rebase の前のもので、今はどのブランチにもない。今のコミットとの対応は次のとおり。前の節は、見たときの記録として書き換えない。

| 前の ID | 今の ID | 題名 |
|---|---|---|
| `8f74cab0` | `99553d2f` | docs: plan a 10 second wait after the Esc of resume |
| `64676e8d` | `169fc879` | docs: approve the 10 second wait of the resume-new-screen plan |
| `4b6106cb` | `4a12114c` | docs: review slices S1 to S6 of resume-new-screen |
| `b1bd4bfe` | `8a02aa24` | docs: record the live check of the 10 second wait |

## 確かめていないこと

- rebase のあとのテスト。gate の TASK で走る。PR #397 が変えた Go のコードは `internal/cli` の insights、`internal/insights`、`internal/scaffold` のテストで、この branch が変えたファイルとは重ならない。

# review-4: gate-1 の失敗の直し

- HEAD: 40a3abac7b51719d87b4830fa023fdb076e85a4b
- BASE: b9ad7acee85c9a83e326160e57649fc7b11da37b(origin/main)
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-130728.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 2
- Merge: merge してよい(もう一度の gate が通ることが前提)

見たのは d5b1646c、40a3abac、973ed745 の 3 コミット。計画の digest は、コマンドで計算しても `e3d14e6649c3` だった。

## 前の節の訂正

gate-1 で落ちた `TestOrgHelp_ClaudesOwnState` は、review-1 の時点の差分でもう落ちる状態だった。review-1〜3 と cross-review c1 では関係するテストを選んで打ち、help の文を求めるこのテストを含めていなかった。前の節の「通った」は、そこに書いた範囲だけを指す。

## 見てほしい点への答え

1. **help の直し**: 合っている。
   - `TestOrgHelp_ClaudesOwnState` は通った。このテストのファイルは origin/main から変わっていない。help だけを直す前に戻すと落ちるので、直しが効いている。
   - 元の 1 文はそのまま残り、例外は「The usage limit menu above is the one open dialog it does not skip.」という別の文になった。コードも、Enter だけを求める画面を除けば、`waiting` の座席のうち、利用上限の選択画面で理由が `dialog open` のものだけを進める(`waitsForPerson`)。許可の確認を待つ座席は、選択画面が見えていても飛ばす。help の文はそこを「open dialog」に限っているので、食い違わない。
2. **README と tech-debt**: 合っている。
   - README の終了コードの文は、Esc のあとに打てなかった座席も `Errs` に入り、終了コードが 1 になることと合う。
   - 「だけ」を付けない判断もよい。選択画面が残った座席は、次の resume が同じ手順で閉じる。別の画面に変わった座席には続けられると言っていない。
   - tech-debt の (c) は、実機の記録の 2 と 4 に合う。`busy` を見たのは Esc のあとで、初めから `busy` の座席として記録されたものはない。ただ、2 周目に `failed` になった座席は、背景のコマンドを残し、選択画面が閉じたあとの上限の行で止まったまま、もう一度の resume で続いた。初めから `busy` だったとみられるが、そのときの状態は記録にないので、今の書き方のままでよい。
3. **失敗の文が挙げる場所**: 1 か所漏れている(M1)。ほかは、help、README、2 つの仕様、2 つの skill とその写しで、全部そろっている。定数を 5 秒に変えると、このテストは落ちる。
4. **まだ打っていないテスト**: 見つからなかった。
   - gate-1 は、shell のテスト 50 本を全部と、Go の全パッケージを打ち、落ちたのは上の 1 本だけである。そのあとに変わったのは、help、`README.md`、`docs/tech-debt/README.md`、テスト 1 本と、report と計画の checkbox だけになる。
   - implementer の一覧にないのは、`internal/insights`、`internal/gitroot`、`internal/toolchain` と shell のテストである。`internal/org/driver` と `internal/org/protocol` は、含めて打ったかが分からない。この 5 つのパッケージを打ち、全部通った。shell のテストは、変わった文書か写しを読む 10 本を選んで打ち、全部通った。
   - `internal/cli` は help と resume の 84 件、`internal/org` は文書・skill・選択画面の 260 件を打ち、全部通った(件数はサブテストを含む)。

## 所見

| # | 重大度 | 場所 | 所見 | 直し方 |
|---|---|---|---|---|
| M1 | LOW | `internal/org/claude_limit_menu_test.go:162` | 失敗の文に `docs/tech-debt/README.md` がない。582 行目の (g) が「up to 10 s after the Esc」と書いている。定数の名前も書いてあるので、名前で検索すれば見つかる | 場所の並びに `docs/tech-debt/README.md` を足す |
| M2 | LOW | `.claude/skills/org/SKILL.md:396`(と写し 3 つ) | `resume` の行の終わりは、終了コード 1 を「打つか `resumed` の記録に失敗した座席があるか台帳を読めなければ」と言う。Esc のあとに何も打たずに `failed` になった座席も 1 になるが、そう読めない。README は 40a3abac で同じ所を直した | 「`failed` の座席があるか、`resumed` の記録に失敗したか、台帳を読めなければ 1」にする |

どちらも文だけで、動きの誤りではない。この PR で直すかどうかは leader に任せる。

## 確かめていないこと

- フルのテスト。gate の TASK で走る。implementer が全部打ったという報告は、leader の TASK の文で読んだだけで、出力は見ていない。

# review-5: M1 と M2 の直し

- HEAD: cd778b5c6af90da32fb4d3ee815ad7645ea55aeb
- BASE: b9ad7acee85c9a83e326160e57649fc7b11da37b(origin/main)
- GATE: pass(`./scripts/run-static-verify.sh`、終了コード 0、記録は `docs/evidence/verify-2027-01-01-131709.log`)
- 所見: CRITICAL 0、HIGH 0、MEDIUM 0、LOW 0
- Merge: merge してよい(もう一度の gate が通ることが前提)

見たのは cd778b5c の 1 コミット。計画の digest は `e3d14e6649c3` のまま。

1. **M1 と M2**: どちらも直っている。
   - 10 秒のテストの失敗の文に `docs/tech-debt/README.md` が入った。定数を 5 秒に変えて打つと、テストは落ち、その文が出る。
   - `/org` skill の終了コードの文は、3 つの条件を並べる形になり、写し 3 つも同じ内容である。
   - `internal/org/resume.go` が `Errs` に足すのは 2 か所で、3 つの条件と合う。1 つは manifest を読めないとき(310 行目)。もう 1 つは `resumeOne` がエラーを返したとき(324 行目)で、中身は `failed` の座席か、`resumed` の記録の失敗である。記録に失敗した座席の結果は `resumed` のままなので、`failed` と分けて書くのは正しい。CLI は `Errs` が空でなければ終了コード 1 を返す。
   - 「台帳を読めない」は manifest を指す。`director.jsonl` を読めないときは警告だけで、終了コードは変わらない。この書き方は前からあり、今回の変更ではない。
2. **仕様の 2 つの文**: どちらもコードと合う。
   - `docs/specs/2026-11-07-org-seat-resume.md` の FR-7 の改訂は、上の 3 つの条件と同じことを言い、Esc のあと何も打たずに終わった座席を `failed` に含めている。元の文は残してある。
   - `docs/specs/2026-08-01-org-runtime.md` の表の `failed`(終了コード 1)も、同じ経路である。

関係するテスト(`internal/org` 260 件、`internal/cli` 21 件、shell 4 本)は全部通った。件数はサブテストを含む。フルのテストは打っていない。
