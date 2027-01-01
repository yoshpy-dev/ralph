# レビュー: 下流の検査と本人のファイルに関わる直し(N1〜N3 と `cli.sh`)

- 日付: 2027-01-02
- TASK_ID: review-fix-names2
- 計画: `docs/plans/active/2027-01-01-runtime-check.md`
- 範囲: `git diff 232a93ae HEAD`(`e8c45871` が見本・手順書・テスト、`c62d982c` が記録、`cd4aaa76` が N1 の直し、`b3a3a210` が記録)
- HEAD: `b3a3a210`
- BASE: `777af5de420eaa3d6cf2dca35f2b4f713daa303a`

## 結論

静的検査は通り、N1〜N3 と、見本 `cli.sh` が本人のファイルに書きうる弱さは直りました。N1 は人の許可の条件をすべて守っています。

新しい所見は LOW が 1 件で、見本のコメントに 1 文足す話です。cross-review の前に直すかは leader が決めてください。

Merge: してよい。cross-review の最後の回へ進めます。

## ゲート

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2027-01-01-191947.log` |

## 所見

| # | 重大度 | Kind | 場所 | 内容 |
|---|---|---|---|---|
| K1 | LOW | stale-doc | `.claude/skills/runtime-check/samples/server.sh:310`(4 つの写し) | `start_app` が HOME も XDG も移さないことを、見本のコメントから読み取れない |

### K1: `start_app` のコメント

記録には「HOME も `XDG_*` も移さずに `npm start` を打つ」とあり、理由も書いてあります。見本の側は、先頭のコメントで「HOME だけでは足りない」と言うだけです。`start_app` の上のコメントは「データを `$tmp` の下に置く」と書いているので、この見本が分けてあるように読めます。

先頭のコメントに従って `npm start` に HOME と `XDG_*` を足すと、mise の中継の環境では npm が起動しません。

直し方の案: `start_app` の上に、npm は利用者の HOME と `XDG_*` のまま動くこと、移すと中継の npm が見つからないことがあること、アプリの置き場所は `DATA_DIR` のようなアプリの設定で `$tmp` に向けることを書く。

## N1 の条件

| 条件 | 結果 |
|---|---|
| 足すのは `answers` の 1 ファイルだけ | 守られている。`is_docs_file` の一覧に 1 つ増えただけで、ほかは説明のコメント |
| `.ralph/local/runtime-check/` のほかのものはコードの変更のまま | 守られている。`drive-terminal`、`.mjs` の 2 つ、確認のスクリプトがコードと数えられる |
| 前からあるテストの行と期待を変えない | 守られている。足した行が 36、消した行が 0 |
| 予約の外で変えるのは 3 ファイルだけ | 守られている。写しは元と同じ中身 |

`ralph init` だけのプロジェクト(言語パックなし)で、同じブランチに順に足しました。値は `run-verify.sh`・`run-checks.sh`・`run-checks.sh --status` の終了コードです。CI と同じ呼び方(`GITHUB_BASE_REF=main`)の `run-verify.sh` は、どの行でも 1 つ目の値と同じでした。

| ブランチの中身 | 直す前 | 直したあと |
|---|---|---|
| 計画と文書 | 0・0・0 | 0・0・0 |
| それに「作らない」の記録を足す | 2・2・1 | 0・0・0 |
| さらに確認のスクリプトを足す | 0・2・1 | 0・2・1 |

直す前の版で作ったプロジェクトも、`ralph upgrade` を取り込むと 2 行目が 0・0・0 になりました。

## ほかの直しの確かめ

- **`cli.sh`**: 見本から作った Go の CLI の確認を、`XDG_*` を見立ての場所へ向けて走らせた。直す前は 10 件が書かれ、直したあとは 0 件。確認はどちらも通る
- **ralph 自身の確認**: 変数をすべて落としてから動かすので、同じ弱さはない。`init`、`upgrade`、`doctor` が 5 秒で通り、見立ての場所には何も書かれない
- **N2**: `check-shebang-scripts-are-executable` は、`ralph init` だけでも、言語パックを 6 つ入れても通る
- **N3**: 手順書のとおり `.ralph/` を `ignores` に足すと、型の情報を使う ESLint が通る
- **Web の確認**: 新しい `server.sh` から組んだものが Chromium で通る
- **足したテスト**: 見本だけを直す前に戻すと、Go のテストが 2 つ、R の節が 2 件落ちる。`detect-changed-languages.sh` だけを戻すと 8 件落ちる

通しは、`tests/test-runtime-check.sh` が 584 件(`c62d982c`。あとの 2 つのコミットはこのテストの対象を変えていない)、`tests/test-detect-changed-languages.sh` が 248 件通りました。判定を使う `test-run-verify-docs-only` と `test-run-verify-scope`、`go test ./internal/scaffold/ ./internal/upgrade/` も通りました。

## 記録

- 「計画との違い」は 5 つあり、節の数と、だれが決めたかの説明が合う
- N1 の表、8 件、584 件は、手元の結果と同じ
- `SKILL.md` は `18959234` のままなので、T1〜T5 を走らせ直さない判断は計画の決まりと合う

## 受け入れ基準

判定が変わったものはない。

## 確かめていないこと

- Ubuntu のコンテナでの結果(562 件)と、mise の中継で npm が止まること。記録を読んだだけです。
- `./scripts/run-test.sh` の通し、GitHub Actions での実行。CI は PR で見てください。
