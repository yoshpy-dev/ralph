# レビュー: 見本の名前(A1・A2)と日付のテスト(W1)の直し

- 日付: 2027-01-02
- TASK_ID: review-fix-xreview-c1
- 計画: `docs/plans/active/2027-01-01-runtime-check.md`
- 範囲: `git diff ca1baa80 HEAD`(`c3dff039` が見本の名前と Go のテスト、`e2b79142` が日付のテスト、`c94893cf` が記録)
- HEAD: `c94893cf`
- BASE: `777af5de420eaa3d6cf2dca35f2b4f713daa303a`

## 結論

静的検査は通り、A1、A2、W1 は直りました。記録も今の版と合っています。

広めに見て、同じ種類の見落としが 3 件見つかりました。cross-review の前に N1 と N2 を直すのがよいです。どちらも数行で済み、`SKILL.md` は変わらないので、試行のやり直しは要りません。N3 は直さなくても構いません。

Merge: N1 を直してから。

## ゲート

| コマンド | 結果 |
|---|---|
| `./scripts/run-static-verify.sh` | pass(exit 0)。`docs/evidence/verify-2027-01-01-185105.log` |

## 所見

| # | 重大度 | Kind | 場所 | 内容 |
|---|---|---|---|---|
| N1 | MEDIUM | compatibility | `scripts/detect-changed-languages.sh:362` | 「作らない」の記録が、文書だけの変更を検査で落とす |
| N2 | LOW | compatibility | `.claude/skills/runtime-check/samples/drive-terminal:1`(4 つの写しと `.ralph/local/runtime-check/drive-terminal`) | pre-commit の定番の検査が、配った先で新しく落ちる |
| N3 | LOW | compatibility | `.ralph/local/runtime-check/*.mjs`(下流に作られるもの) | 型の情報を使う ESLint が、作った Web の確認を読めずに落ちる |

### N1: 答えの記録がコードの変更と数えられる

`/plan` は、利用者が「作らない」と答えると `.ralph/local/runtime-check/answers` を計画と一緒にコミットさせます。`detect-changed-languages.sh` はこのファイルを文書とも ralph の配布物とも見なさないので、文書だけの変更が「コードの変更」になります。言語パックも自前の検査もないプロジェクトでは、検査が 1 つも走らず、終了コード 2 で止まります。

計画 1 つと文書 1 つのブランチで比べました。

| ブランチの中身 | `run-verify.sh` | `run-checks.sh` | `--status` |
|---|---|---|---|
| 計画と文書 | 0 | 0 | 0 |
| それに「作らない」の記録を足す | 2 | 2 | 1 |
| 同じ中身で、直し方の案を入れる | 0 | 0 | 0 |

出る文は `No verifier ran for code-like changes (for example: .ralph/local/runtime-check/answers).` です。利用者が書いていないファイルの名前が出るので、原因が分かりにくくなります。PR の判定も CI も止まります。起きるのは、答えの記録を初めて載せる 1 回だけです。言語パックがあるプロジェクトでは通りますが、検査の範囲が全体に広がります。

計画の前提は、このファイルで検査の結果が古くなることには触れていますが、この場合には触れていません。

直し方の案: `is_docs_file` の一覧に `.ralph/local/runtime-check/answers` を足す。このファイルはどの検査の結果も変えません。`templates/base/` の写しと、`tests/test-detect-changed-languages.sh` の 1 件も要ります。このスクリプトが予約の範囲に入るかは、leader が確かめてください。

### N2: 1 行目の `#!` と実行権が合わない

`drive-terminal` の 1 行目は `#!/usr/bin/env python3` ですが、`ralph init` は `.sh` で終わらない名前に実行権を付けません。pre-commit の `check-shebang-scripts-are-executable` は、main の版の init のあとでは通り、この版では `.claude/` と `.agents/` の 2 件で落ちます。記録の「見つけて、直していないこと」は、この種の検査を「試していない」としています。

直し方の案: 1 行目を消す。見本は `"$python" "$helpers/drive-terminal"` と呼ぶので、この行は使われていません。消した写しで、Go のテスト、`check-sync.sh`、R と S の節(135 件)が通りました。記録の 1 項目も直してください。

### N3: 型の情報を使う ESLint

`typescript-eslint` 8.79.0 の `recommendedTypeChecked` と `projectService` を使うプロジェクトで、見本どおりに Web の確認を作ると、`eslint .` が `was not found by the project service` で落ちます。TypeScript は `.` で始まるディレクトリを既定の対象に入れないためです。init と upgrade だけなら通ります。

確認を作るときに lint が落ちて気づけ、プロジェクトの ESLint の設定で `.ralph/` を外せば済みます。見本の側では直せません。書くなら、`docs/recipes/runtime-check.md` に 1 文です。

## 直ったことの確かめ

小さなプロジェクトで、main の版の init、この版への upgrade、見本から Web の確認を 1 つ写したあと、の 3 段階を比べました。

- **A1・A2**: Vitest 5.1.2 と 3.2.7、Jest 30.5.2 と 29.7.0、ESLint 10.17.0 は、3 段階とも終了コード 0。Playwright 1.66.1 の一覧は、3 段階とも利用者の 1 件だけ
- **作った確認が動くこと**: 見本から組んだ確認は Chromium で通った。検索を壊すと `broken: search` が出て、`prove` と `built` も通った。同じプロジェクトの `run-test.sh` は、Vitest の 1 件と確認の両方が通る
- **Go のテスト**: 見本を直す前の形に戻すと 4 つ落ちる。`feature.spec.mjs` に戻しただけでも、`templates/base/` に `.TS` のファイルを足しただけでも落ちる
- **W1**: 始まってすぐ日付が変わる形で、直す前は 8 件が落ち、直したあとは通る。スクリプトに違う日付を書かせると、比べる 8 件がすべて落ちるので、見逃すようにはなっていない
- **通し**: `tests/test-runtime-check.sh` は 579 件が通り、失敗 0(41 秒)

## ほかの道具

main の版と、この版の init の結果を比べました。次のものは、この版で増えた失敗がありません。

- **言語の判定**: どちらも、選ばれる言語はなし
- **型の検査**: TypeScript 5.9.3(`allowJs` と `checkJs` あり)は 3 段階とも通る
- **どちらの版でも通るもの**: ruff、black、codespell、typos。pre-commit の空白、改行の混在、JSON、TOML、YAML の検査
- **main の版でも落ちるもの**: Prettier、markdownlint、Deno の整形の検査は、新しい `SKILL.md` と手順書の 3 ファイルが一覧に加わる。Biome の指摘は同じ。shellcheck は warning 以上の指摘がどちらも 0 件で、info の指摘があるファイルが 11 から 16 に増える

言語パックのないプロジェクトで確認を 1 つ足すと、`run-test.sh` と `run-verify.sh` は通り、`run-static-verify.sh` は終了コード 2 になります。コードの変更に静的検査がないときの、前からの決まりです。

## 記録

- **ハッシュ**: `SKILL.md` は 4 つの写しとも `18959234` で、記録と同じ。見本 5 つも、写しどうしが一致する
- **数**: 7 巡の表、提案の 29 回、T1 の 12 回、配られる 16 ファイル、テストの 579 件は、本文や手元の結果と合う
- **計画との違い**: 4 つとも今の版のとおり。見本の名前の項も、計画の文と変えた理由が合っている

## 受け入れ基準

判定が変わったものはない。

## 確かめていないこと

- 7 巡目の T1〜T5 のログと、Ubuntu のコンテナでの結果(557 件)。記録を読んだだけです。
- `./scripts/run-test.sh` の通し、GitHub Actions での実行。
- 上に挙げていない道具と、利用者が設定を変えた場合。
