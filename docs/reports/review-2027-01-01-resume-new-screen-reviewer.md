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
