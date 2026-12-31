# 配る Codex の設定を直す

- Status: Approved
- Approved: 2027-01-01 sha256:1feefd32240a
- Owner: codex-config の leader
- Date: 2027-01-01
- Related request: 分割計画 codex-config の機能 codex-config
- Related issue: #388、#391
- Type: fix
- Branch: fix/codex-config

## Objective

ralph が配る `.codex/config.toml` を直す。モデルを指定しなくても Codex が動き、スキルの説明文がモデルに渡るようにする。

## Scope

- `.codex/config.toml` と `templates/base/.codex/config.toml`(同じ中身): 先頭の `model` と、`[profiles.*]` の例の `model` を消す。`[features]` に `omit_skill_descriptions = false`、`[skills]` に `max_context_tokens = 10000` を足す。値の横に理由を書く
- `internal/scaffold/embed_test.go`: `TestTemplateBaseCodexTomlFilesParse` の確かめる中身
- `docs/specs/2026-05-07-codex-cli-parity.md`: F-6 の既定のモデル、ユーザーストーリー 4、未解決の課題の 3 行に、日付つきの注記を足す
- `docs/tech-debt/README.md`: `[profiles.*]` の行に、今回わかったことを足す(表を消すかどうかは決めない)
- `docs/evidence/codex-config-2027-01-01.md`: 測った結果と試した結果

## Non-goals

- 個人の `~/.codex/config.toml` の変更
- `[profiles.*]` の表を消すかどうかの判断
- `[reviewer].codex_model` と `[org.role_models]` のモデル名
- `.codex/README.md` と `docs/recipes/codex-setup.md` の直し(別の org の予約。PR の follow-up に書く)
- `internal/upgrade/notes/` への記入とリリース

## Assumptions

計画の前に、main と同じ `f1d9bd12` と codex-cli 0.179.0 で確かめた。S2 と S3 で、直したコミットを使って取り直す。

- 今の配布の設定で `codex exec` を打つと、`The 'gpt-5.6-sol' model is not supported when using Codex with a ChatGPT account.` で終わる。`model` を消すと、個人の設定なしでは `gpt-6.3-astra`、ありでは個人の設定のモデルで成功した
- `[skills].max_context_tokens` の上限は 10,000 で、20,000 を書いても結果は同じだった。0 は起動時のエラーになる
- 説明文の長さの中央値は、123 件の環境で 0 → 229 文字、18 件の環境で 0 → 267 文字だった
- 0.128.0、0.154.0、0.174.0、0.180.0 は、直した設定でも設定の読み込みで止まらなかった。0.128.0 の macOS 版は、署名の証明書が失効していて macOS が起動を止める。Linux のコンテナで試した
- `codex --profile <名前>` は `$CODEX_HOME/<名前>.config.toml` を読む形に変わっている。個人の `config.toml` に `[profiles.<名前>]` があると、`--profile <名前>` はエラーで終わる。今のコメントの「個人の設定に写せば使える」は、0.179.0 では正しくない

## Affected areas

配る設定、そのテスト、仕様書の注記、tech-debt の 1 行、evidence。Go の実装は変えない。

## Visual review

`.harness/state/plan-visual/codex-config.html`。描き方と確かめた結果は、承認の QUESTION に書く。

## Design decisions

Critical forks: None(設定の値と、`model` を消すことは人が決めた)

- **設定のコメントにモデル名を書かない**: 「固定した名前が 2 回古くなった」とだけ書き、名前と経緯は #156 と #391 に任せる。設定のファイルからモデル名が 1 つもなくなり、確かめやすい
- **`[profiles.*]` のコメントを直す**: 表は残す。使い方の説明だけを、0.179.0 で確かめた動きに合わせる
- **「設定の前」の作り方**: 直した設定から、足した 2 つだけを除いたものを使う。今の配布の設定はモデルのところで失敗し、モデルが違うと入力の量も変わるので、比べる相手にならない
- **もう 1 つのスキルは `spec`**: 質問の文にスキルの名前と同じ言葉が入らず、説明文を読まないと選びにくいので、説明文の効果が見える

## Acceptance criteria

- [ ] AC1: 配る `.codex/config.toml` が、モデル名を固定していない。`[profiles.*]` の例にも、使えないモデル名が残っていない
- [ ] AC2: `ralph init` した直後のプロジェクトの設定で、モデルを指定せずに `codex exec` が成功する。個人の設定に `model` があれば、そのモデルで動く
- [ ] AC3: `.codex/agents/` のエージェントが、同じモデルを引き継いで動く
- [ ] AC4: スキルの説明文がモデルに渡る(`codex debug prompt-input` で確かめる)。スキルが多い環境では、上限を配る前より説明文が長く渡る
- [ ] AC5: この設定を知らない古い Codex でも、起動が失敗しない(確かめた版を記録する)
- [ ] AC6: 設定で増える量を、このリポジトリと `ralph init` した直後のプロジェクトで測り、記録している
- [ ] AC7: `explain` と `spec` で、設定の前後の起動した回数を比べて記録している。`explain` は、設定を入れた状態で 3 回試し、1 回以上起動すれば合格とする
- [ ] AC8: `ralph upgrade` で既存のプロジェクトにどう届くかを、設定を手で変えた場合も含めて確かめ、結果に合うリリースノートの項目がこの計画の Rollout に書いてある

## Implementation outline

1. **S1 設定とテスト**(AC1、AC4 の設定)。先にテストを変えて落ちることを見てから、設定を直す。テストは、配る設定の最上位と `[profiles.*]` のどの表にも `model` がないこと、`features.omit_skill_descriptions` が真偽値の `false` であること、`skills.max_context_tokens` が整数の `10000` であることを確かめる。TOML として読めることの確かめは残す。関数の前の説明も合わせる。仕様書の 3 行の注記と、tech-debt の 1 行もこのスライスで直す — verify: `test -z "$(gofmt -l internal/scaffold)" && go vet ./internal/scaffold/ && GOFLAGS="-timeout=30m $(go env GOFLAGS)" go test ./internal/scaffold/ && cmp .codex/config.toml templates/base/.codex/config.toml && ! grep -nE 'gpt-|^model' .codex/config.toml && ./scripts/check-sync.sh`
2. **S2 モデルを呼ばない確かめ**(AC4〜AC6、AC8)。evidence を新しく書く。下の「試し方」の A — verify: `f=docs/evidence/codex-config-2027-01-01.md; test -s "$f" && ! grep -nE '/Users/|[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+\.[A-Za-z]{2,}|[[:space:]]+$' "$f"`
3. **S3 モデルを呼ぶ確かめ**(AC2、AC3、AC7)。同じ evidence に足す。下の「試し方」の B — verify: S2 と同じコマンド

### 試し方

共通の決まり:

- 一時のものは `/tmp` の下に作る。パスに `.` を入れない(`-c` のキーが読めなくなる)
- 個人の `~/.codex/config.toml` は読むだけにし、前後の SHA-256 が同じことを記録する。`codex exec --trust` は個人の設定に書くので使わない。`auth.json` は複製しない
- evidence には、個人のスキルの名前とホームのパスを書かない。件数、文字数、バイト数だけにする
- 1 回の実行に期限を付ける

A(モデルを呼ばない。一時の `CODEX_HOME` を使う):

- 信頼: 信頼していないプロジェクトの設定は読まれない。一時の `CODEX_HOME` の `config.toml` に `[projects."<パス>"]` と `trust_level = "trusted"` を書く。試す設定は、いつもプロジェクトの `.codex/config.toml` に置く。版ごとに、プロジェクトの設定が読まれた証拠(`exec` の頭の `sandbox: danger-full-access`、または `prompt-input` に出る sandbox の値)を記録してから判定する
- 量: 「前」と「後」の設定で `codex debug prompt-input x` を打ち、全体のバイト数、スキルの一覧の文字数、件数、説明文の長さの中央値を比べる。場所は、このリポジトリと `ralph init` した直後のプロジェクト。`HOME` は、空のものと実際のものの 2 通り。実際の `HOME` では、`omit_skill_descriptions = false` だけの場合も測る(AC4 の後半)
- 古い Codex: 0.128.0(Linux のコンテナ)、0.154.0、0.174.0、0.180.0 で、前後の設定ごとに `features list`、`debug prompt-input x`、`exec` を打つ。ログインしていないので `exec` は認証で終わる。設定の読み込みで止まらないことを見る。0.128.0 の macOS 版の止めは外さない。オプションの `--strict-config` は、知らないキーをエラーにするので対象にしない
- upgrade: v9.1.0 の `init` のあと、このブランチのバイナリで `upgrade` する。変えていない、`model` を手で変えた、`eject` した、の 3 通りで、終了コード、設定の中身、報告書の載り方を記録する

B(モデルを呼ぶ。`CODEX_HOME` は変えない。合わせて 20 回まで、同時に 3 つまで):

- 信頼は `-c 'projects={"<パス>"={trust_level="trusted"}}'` で渡す。`--ignore-user-config` を付け、`--ephemeral` でセッションを残さない
- AC2: `ralph init` した直後のプロジェクトで、今の配布の設定(失敗の対照)、直した設定、直した設定で `--ignore-user-config` なし、の 3 回。起動時の `model:` の行と終了コードを記録する
- AC3: 親を、Codex が選ぶ既定とは違うモデル(`-m gpt-6.1-sol`)で起動し、`--subagents` を付けて `reviewer` のエージェントを 1 つ起動させる。子の `turn_context.model` が親と同じことを見る。この確かめだけは `--ephemeral` を付けない。セッションの記録からは、モデル、役割、親子の関係だけを読む(0.179.0 でこの形が通ることは確かめた)
- AC7: このブランチの全履歴の clone に、`feat/explain-skill` の `explain` を写して使う。effort は `high`、sandbox は read-only、`--ignore-rules --disable hooks --json` を付ける。前後の設定で、次の 2 つの質問を 3 回ずつ、計 12 回打つ
  - `explain`: `ralph upgrade は、利用者が書き換えたファイルをどう扱う?なぜそういう扱いになったのかも教えて。`
  - `spec`: `このリポジトリを、初めて使う人にもっと親切にしたい。何をどう変えるかは、まだ決まっていない。`
  - そのスキルの `SKILL.md` を読んだら「起動した」と数え、そこで止めてよい。読まずに答え終われば「起動せず」。10 分で終わらなければ数えずに、1 回だけやり直す
- `explain` が 3 回とも起動しなければ、試行を増やさずに BLOCKED を上げる

## Verify plan

- Static analysis checks: `./scripts/run-static-verify.sh`(`check-sync.sh` を含む)
- Spec compliance criteria to confirm: AC1〜AC8
- Documentation drift to check: 設定のモデルや profile に触れる文書。予約の外は follow-up に書く(今わかっているのは、`.codex/README.md` の信頼の説明の `model`、`docs/recipes/codex-setup.md` の「project-level model」、`README.md` のファイル一覧の `# model, sandbox, approval`)
- Evidence to capture: `docs/evidence/codex-config-2027-01-01.md`

## Test plan

- Unit tests: `TestTemplateBaseCodexTomlFilesParse`
- Integration tests: evidence の A(`ralph init`、`ralph upgrade`、`codex debug prompt-input`)
- Regression tests: `./scripts/run-test.sh`(gate で 1 回)
- Edge cases: 設定を手で変えたプロジェクト、`eject` したプロジェクト、設定を知らない古い Codex、`[profiles.*]` に戻された `model`、文字列で書かれた `"false"`
- Evidence to capture: 上の evidence と gate の log

## Risks and mitigations

- **人によって使うモデルが変わる**: 人が受け入れた引き換え。設定のコメントとリリースノートに書く
- **入力が増える**: `init` した直後のプロジェクトで、スキルの一覧が約 6,500 文字増える。スキルが多い環境では最大 10,000 トークンになる。測った値をリリースノートに書く
- **設定を手で変えたプロジェクトには届かない**: upgrade は手を入れたファイルを残す。手での直し方をリリースノートに書く
- **Codex がまた設定の形を変える**: 知らないキーは、試した版では無視された。確かめた版を evidence に残す
- **gate がこの機械で落ちる**: 決まりの「この機械で落ちるテスト」の 3 本だけなら、一覧と log のパスを書いて BLOCKED を上げる。ほかに落ちたものは先に直す

## Rollout or rollback notes

戻すときは PR を revert する。リリースは人がする。PR の本文の「リリースノートの項目」には次を書く。数値は S2 の結果で確かめ、違えば S2 の値にする。

- 配る `.codex/config.toml` が、モデル名を固定しなくなりました。個人の `~/.codex/config.toml` に `model` があればそのモデル、なければ Codex が選ぶモデルで動きます。同じプロジェクトでも、人によってモデルが変わることがあります。前の版の `gpt-5.6-sol` は ChatGPT アカウントでは使えず、起動しても失敗していました
- スキルの説明文が Codex のモデルに渡るようになりました(`omit_skill_descriptions = false` と `max_context_tokens = 10000`)。`ralph init` した直後のプロジェクトでは、スキルの一覧が約 6,500 文字増えます(codex-cli 0.179.0)。スキルが多い環境では、一覧は最大で 10,000 トークンになります
- この 2 つの設定の働きは、Codex の版で変わります。0.179.0 と 0.180.0 では両方が働きます。0.154.0 と 0.174.0 は、もともと説明文を渡しています。説明文が長くなるのはスキルが多い環境(試したのは約 120 件)だけで、0.174.0 では、文脈の大きいモデルを使うと変わりません。0.128.0 では、どちらも無視され、何も変わりません
- `ralph upgrade` は、`.codex/config.toml` を変えていないプロジェクトでは新しい設定に置き換えます
- `.codex/config.toml` を手で変えたプロジェクトでは、upgrade はファイルを残し、未解決の drift として知らせて終了コード 3 で終わります。`model` の行を消し、上の 2 つの設定を手で足してください。手で直したファイルは配る設定と違うままなので、次の upgrade でも同じ知らせと終了コード 3 が出ます。`ralph eject .codex/config.toml` を打つと、次から 0 で終わります。自分の変更が要らなければ、`ralph adopt .codex/config.toml` で新しい設定に置き換えられます。未コミットの変更があると、`ralph adopt` は何もせずに終了コード 1 で終わるので、先にコミットしてください
- `ralph eject` したプロジェクトでは、upgrade はファイルを残し、違いを報告書の Advisories に載せます。同じように手で直してください

## Open questions

なし

## Progress checklist

- [ ] Plan reviewed
- [ ] Plan approved
- [ ] Branch created
- [ ] Implementation started
- [ ] Review artifact created
- [ ] Verification artifact created
- [ ] Test artifact created
- [ ] PR created

## 全機能の座席に適用する決まり

```
## 目的

ralph が配る `.codex/config.toml` を直す。モデルを指定しなくても Codex が動き、スキルの説明文がモデルに渡るようにする。

## 全機能の決まり

- 計画、報告書、PR の本文は日本語、コミットは英語の Conventional Commits で書く。帰属の行(Co-Authored-By など)は付けない
- このリポジトリは公開されている。会社名、個人のメールアドレス、下流のプロジェクトの名前や内容を、コミット、PR、報告書に書かない
- 予約したパスと共有のパスだけを変える。ほかのファイルの変更が要ると分かったら、変えずに BLOCKED を上げる
- 共有のパスは、別の分割計画 flow-improve の org も同時に変える。変更は必要な行だけにし、並べ替えや書き直しをしない
- ルートと `templates/base/` の写しをそろえる
- 利用者に見える変化は、PR の本文の「リリースノートの項目」に書く。`internal/upgrade/notes/` には書かず、リリースもしない
- GitHub に書き込む `gh` は、同じコマンドの中で先に `gh auth switch --hostname github.com --user yoshpy-dev` を打つ
- push の前に `./scripts/secret-scan-branch.sh --strict` を打ち、終了コードが 0 のときだけ push する。force push と `--no-verify` は使わない
- 変更は小さい。計画と報告書も、それに合わせて短くする

## この機械で落ちるテスト

`tests/test-secret-scan.sh`、`tests/test-detect-changed-languages.sh`、`tests/test-xreview-helpers.sh` の 3 本は、この機械の設定が原因で、変更前の main でも落ちる。CI では通る。

- 直しは別の org の `feat/scripted-checks` にある。ここでは、テスト、git の設定、`rm` の確認用スクリプトを変えない
- gate が落ちたら、落ちたテストの一覧と log のパスを BLOCKED に書いて上げる。3 本のほかに落ちたテストがあれば、先に直す
```

## 機能のタスクの決まり

- `[profiles.*]` の例は残し、使えないモデル名の行だけを消す。表ごと消すかどうかは、`docs/tech-debt/README.md` に残っている別の判断なので、ここでは決めない
- `TestTemplateBaseCodexTomlFilesParse` は、配る設定に `model` があることを確かめている。モデル名を固定していないことと、上の 2 つの設定があることを確かめる形に変える
- 値の横のコメントに、なぜそうしたかを書く(固定した名前が 2 回古くなったこと、説明文を渡す理由、上限が最大の量であること)
- 個人の `~/.codex/config.toml` は変えない。試すときは一時の `CODEX_HOME` と一時のプロジェクトを `/tmp` の下に作る。ログイン情報(`auth.json`)は複製しない。モデルを呼ぶ試行では、`CODEX_HOME` を変えずに `--ignore-user-config` と `-c` を使う
- `explain` スキルは別の org のブランチ `feat/explain-skill` にある。main に入っていなければ、`git show feat/explain-skill:<パス>` で一時のプロジェクトに写して試す
- `.codex/README.md` と `docs/recipes/codex-setup.md` は別の org が予約している。直しが要ると分かったら、変えずに PR の follow-up に書く
