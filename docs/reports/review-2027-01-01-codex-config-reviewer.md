# レビュー: codex-config の S1〜S3

- Date: 2027-01-01
- Reviewer: reviewer 座席(claude、opus)
- 範囲: `566e811c..d4867cfe`(`89b9e01a`、`b0f89c01`、`d4867cfe`)。Rollout は、直したあとの `e626b34a` の文を見た
- Plan: `docs/plans/active/2027-01-01-codex-config.md`
- Merge: 可。ただし、下の M1 を PR の本文で直してから

## 結論

AC1〜AC8 は満たしている。設定、テスト、evidence は互いに合っていて、測り直した値も evidence と一致した。所見は MEDIUM 1 件、LOW 2 件で、CRITICAL と HIGH はない。

M1 は、設定を手で変えた利用者に向けたリリースノートの文の抜け。書いてあるとおりに手で直しても、置き場所を間違えると、設定が効かないか、Codex が起動しなくなる。

## ゲート

`./scripts/run-static-verify.sh` は終了コード 0(HEAD `e626b34a`、BASE `f1d9bd12`)。golangci-lint は 0 件、`check-sync.sh` は DRIFTED 0、secret scan は clean。log は `docs/evidence/verify-2026-12-31-180026.log`。検査の途中で HEAD が `c0552e35` から `e626b34a` に進んだが、差は計画の `Approved:` の行だけだった。

`run-test.sh` と `go test` は、TASK の `CHECKS:` にないので打っていない。

## 所見

### M1(MEDIUM): 手で足す 2 つの設定の置き場所が、リリースノートに書かれていない

- 状態: 未確認。leader が PR の本文で直す(計画は変えない)
- 場所: 計画の Rollout、134 行目と 135 行目(PR の本文に写す文)
- 134 行目は「`model` の行を消し、上の 2 つの設定を手で足してください」と書く。上の 131 行目にあるのは `omit_skill_descriptions = false` と `max_context_tokens = 10000` だけで、`[features]` と `[skills]` という表の名前がない
- v9.1.0 の設定から `model` の行を消し、2 つの設定を 3 通りの間違った場所に足して、codex-cli 0.179.0 の `codex debug prompt-input x` を打った

| 足した場所 | 終了コード | 結果 |
|---|---:|---|
| ファイルの最上位(`model` があった所) | 0 | 説明文は 0 文字のまま。警告も出ない |
| 2 つとも、もとからある `[features]` の中 | 1 | `invalid type: integer 10000, expected a boolean` |
| ファイルの末尾に `[features]` と `[skills]` を足す | 1 | `TOML parse error`(`[features]` が 2 つになる) |

- 影響: この文を読むのは、upgrade で新しい設定が届かなかった人だけで、手で直すしかない。3 つ目は、表の名前を知っている人でも起こす
- 直し方: PR の本文に、次の内容を足す。`omit_skill_descriptions = false` は、もとからある `[features]` の表の中に書く。`[skills]` の表は新しく作り、`max_context_tokens = 10000` を書く。TOML の例を載せると確実になる。計画の本文を直すと承認の digest が変わるので、PR の本文だけで足すかどうかは leader が決める

### L1(LOW): `[skills]` のコメントが、版とモデルによる違いを書いていない

- 状態: `7c6fd6c7` で直った。直した文に、小さい言い過ぎが 1 つ残る(「再レビュー」の R1)
- 場所: `.codex/config.toml:58-61`(`templates/base/` も同じ。行番号は直す前のもの)
- コメントは「既定はモデルの文脈の 2% で、スキルが多いと説明文が少ししか残らない」と言い切っている。evidence の 74 行目と 79 行目では、0.174.0 が選ぶ `gpt-6.2-sol` だと、既定のままでも 229 文字で、10000 を書いた場合と変わらない
- 「10000 が上限」も、確かめたのは 0.179.0 だけ(evidence 54 行目)。すぐ上の `omit_skill_descriptions` のコメントには版が書いてあり、こちらにはない
- 直し方: `(codex-cli 0.179.0)` を足し、`with many skills` を `with many skills on a model with a smaller context window` のように直す。次にこのファイルを変えるときでもよい

### L2(LOW): 0.179.0 で警告が出たことが、evidence に書かれていない

- 状態: `7c6fd6c7` で直った
- 場所: `.codex/config.toml:71-73`、`docs/evidence/codex-config-2027-01-01.md:96-105`(行番号は直す前のもの)
- コメントは、`Ignored unsupported project-local config keys ...: profiles` の警告を 0.179.0 でも見たと書く。evidence の profile の表にあるのは「エラーにならず、`danger-full-access` のまま」で、警告の文はない
- 主張は正しい。S3 の `codex exec` の記録(一時ディレクトリの 4 回分)に、同じ文が出ていた。`codex debug prompt-input` では出ない
- 直し方: evidence の 105 行目の下に、`codex exec` で警告が出たことを 1 行足す

## AC ごとの根拠

「測り直した」は、この座席が一時の `CODEX_HOME` と一時のプロジェクトで打ち直したもの。「記録で確かめた」は、S3 の実行が残したファイルを読んだもの。

| AC | 判定 | 根拠 | 確かめ方 |
|---|---|---|---|
| AC1 | 満たす | `.codex/config.toml:12-19`、`:81-90`、`internal/scaffold/embed_test.go:296-319` | `gpt-` と行頭の `model` は 0 件。ルートと `templates/base/` は同じ中身 |
| AC2 | 満たす | evidence 123〜125 行目 | 記録で確かめた。3 回の `model:` の行と結果が表と同じ |
| AC3 | 満たす | evidence 133〜134 行目 | 記録で確かめた。親子 2 組の `turn_context.model` が一致し、子の役割は `reviewer`。`.codex/agents/*.toml` に `model` はない |
| AC4 | 満たす | evidence 34〜50 行目 | 測り直した。18 件で 0 → 267 → 267 文字、123 件で 0 → 100 → 229 文字 |
| AC5 | 満たす | evidence 63〜66 行目、72〜76 行目 | 0.154.0、0.174.0、0.180.0 は記録で確かめた。0.128.0 は evidence を読んだだけ |
| AC6 | 満たす | evidence 34〜55 行目 | 測り直した。`HOME` が空の場合の一覧の増え方は、`init` の直後もこのリポジトリも 6,476 文字で、evidence と同じ |
| AC7 | 満たす | evidence 144〜150 行目 | 記録で確かめた。12 回とも、該当する `SKILL.md` を読むコマンドがある |
| AC8 | 満たす(M1 あり) | evidence 87〜94 行目、計画 130〜135 行目 | 測り直した。結果は次の節 |

AC7 は合格の条件を満たすが、起動した回数は前後とも 3 回中 3 回で、設定の効果は回数に出ていない。evidence の 148 行目はそう書いていて、Rollout も起動しやすくなったとは書いていない。PR の本文でも、この書き方を保つこと。

## 設定のコメントと Rollout

設定のコメントは、L1 と L2 を除いて evidence か Issue で裏づけられている。

- モデルの選ばれ方(`:14-17`): evidence 123〜125 行目、133〜134 行目。固定した名前が 2 回古くなったことは #391 に書いてある
- `omit_skill_descriptions`(`:51-55`): evidence 75〜76 行目
- 上限(`:58-60`): 0.179.0 で 10000 と 20000 を測り直し、一覧は同じ 35,485 文字だった。0 は起動時のエラーになる
- Profiles(`:71-78`): 0.179.0 で 4 通りを打ち直し、evidence 102〜105 行目と同じ結果になった

Rollout の項目は、M1 の抜けを除いて evidence と合っている。upgrade は、v9.1.0 の `init` と、このブランチのバイナリ(版は 9.2.0 とした)で打ち直した。

| プロジェクト | 終了コード | 設定ファイル |
|---|---:|---|
| 変えていない | 0 | 新しい設定に置き換わる |
| `model` を手で変えた | 3 | 残る |
| 正しい場所に手で直した | 3。`eject` のあとは 0 | 残る |
| `eject` した | 0 | 残る。差分が Advisories に載る |
| 未コミットの変更がある状態で `adopt` | 1 | 残る |
| コミットしてから `adopt` | 0。次の upgrade も 0 | 新しい設定に置き換わる |

## 差分の品質

命名、読みやすさ、不要な変更、誤字、null の扱い、デバッグの残り、例外処理、保守性に、上のほかの所見はない。`codexConfigProblems` は、表がない場合と型が違う場合も問題として返す。`TestCodexConfigProblems` は、計画の Edge cases にある `[profiles.*]` の `model` と文字列の `"false"` を含む 10 通りを持つ。仕様書と tech-debt の追記は、どちらも evidence の profile の表と合う。

公開してはいけないものは、差分とコミットメッセージに見つからなかった。ホームのパス、会社名、メールアドレス、個人のスキルの名前を探した。コミットの作者のアドレスは GitHub の noreply。evidence の 125 行目には個人の設定の `model` の値(`gpt-6.1-sol`)が載っているが、禁止の一覧にはなく、AC2 と AC3 の根拠に要る。

## follow-up

- `README.md:200`、`.codex/README.md:19`、`docs/recipes/codex-setup.md:122` は、まだプロジェクトの設定に `model` がある前提で書かれている。計画の Verify plan に載っている 3 か所と同じで、ほかには見つからなかった
- `sandbox_mode` の上のコメントの `approval: never` は、0.154.0 では今も正しい(記録に出ている)。0.179.0 と違うのは版の差なので、直すときは版を書き分けるとよい

## 確かめていないこと

- フルのテスト(あとの gate で 1 回走る)
- API キーでログインした場合の `gpt-5.6-sol`。evidence も ChatGPT アカウントだけで、Rollout もそう限っている
- AC2、AC3、AC7 の再実行。モデルを呼ぶ回数の枠を使い切っているので、記録との突き合わせにとどめた

## 再レビュー(TASK review-2)

- Date: 2027-01-01
- 範囲: `7c6fd6c7`(L1 と L2 の直し)だけ
- Merge: 可。M1 を PR の本文で直すことは、前と同じく条件に残る
- ゲート: `./scripts/run-static-verify.sh` は終了コード 0(HEAD `7c6fd6c7`、BASE `f1d9bd12`)。log は `docs/evidence/verify-2026-12-31-181654.log`

L1 と L2 は直っている。新しい所見は LOW 1 件(R1)で、直さずに進めてもよい。

**L1**: コメント(`.codex/config.toml:58-62`)に `codex-cli 0.179.0` が入り、既定の 2% で足りるかがモデルで変わることも書かれた。evidence の版ごとの表のうち、0.154.0 の 100 → 230、0.174.0 の 229 → 229、約 20 件での 267 → 267 と合う。2 つの写しは同じ中身で、モデル名はない。

**L2**: evidence の 107 行目に、17 回とも警告が出たと書かれた。S3 の記録を数えると、AC2 の 3 回、AC3 の 2 回、AC7 の 12 回のすべてに同じ文があった。

### R1(LOW): 文脈の大きいモデルでも、スキルが多いと説明文は短くなる

- 状態: `11dcc65f` で直った。新しい文は、下の表とも evidence の版ごとの表とも合い、2 つの写しは同じ中身(TASK review-3。`./scripts/run-static-verify.sh` は HEAD `11dcc65f` で終了コード 0、log は `docs/evidence/verify-2026-12-31-182018.log`)
- 場所: `.codex/config.toml:60-62`(`templates/base/` も同じ。コメントの引用は直す前のもの)
- コメントは、既定の 2% で説明文が短くなるのは「スキルが多く、文脈が大きくないモデルのときだけ」(`only`)と書く。文脈の大きいモデルでも、スキルが多ければ短くなる
- 0.179.0 で、`max_context_tokens` を書かずに `codex debug prompt-input x` を打ち、ralph の 14 件の説明文が元の長さで渡るかを数えた

| モデル | スキル | 中央値 | 短くなった ralph のスキル |
|---|---:|---:|---:|
| `gpt-6.2-sol`(文脈が大きい) | 123 件 | 229 文字 | 14 件中 6 件 |
| `gpt-6-astra` | 123 件 | 100 文字 | 14 件中 14 件 |
| `gpt-6.2-sol` | 18 件 | 267 文字 | 0 件 |

- 1 行目は、10000 を書いた場合と同じ結果になる。文脈の大きさで決まるのは、短くなるかどうかではなく、10000 を書くと既定より長くなるかどうか
- 影響: 設定の値と動きは正しい。コメントを読んだ人が、文脈の大きいモデルなら説明文が全部渡ると受け取るおそれがあるだけ
- 直し方: `which cuts the descriptions short only with many skills on a model whose context window is not large` を、`which is less than 10000 on a model whose context window is not large, so many skills get shorter descriptions there` のように直す。次にこのファイルを変えるときでもよい
