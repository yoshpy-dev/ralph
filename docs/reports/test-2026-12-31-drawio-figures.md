# Test report: drawio-figures

- Date: 2026-12-31
- Plan: `docs/plans/active/2026-12-31-drawio-figures.md`
- Tester: tester サブエージェント(`/test`)。パイプライン 1 回目(`cycle-count.json` は cycle 1)
- Scope: 同じ cycle 1 の中で 2 度走らせた。1 度目は HEAD `5f0e3e09` で、`run-verify.sh` が終了コード 1 になり、判定は fail だった。そのあと `9399c2d6` が、1 度目の指摘(`check` の抜け B1〜B3 とテストの穴 G1〜G18)を直した。この版は 2 度目(HEAD `81169db1`、base は origin/main `dfef00a4`)の結果に書き換えたもので、1 度目の結果はそう書いて残す
- Evidence: `docs/evidence/test-2026-12-31-drawio-figures.log`(gitignore の対象)。2 度目の分は「rerun at 81169db1」から後ろ

結果: この Mac の設定がない Debian 13 のコンテナでは、`./scripts/run-verify.sh` が終了コード 0 で最後まで通った。この Mac では、差分と関係のない端末の設定のために 3 本のシェルテストが落ち、終了コードは 1 のままになる。

## Test execution

### 設定のない環境(2 度目、`81169db1`)

`golang:1.27.3`(Debian 13、arm64)のコンテナに、`feat/drawio-figures` と `origin/main` の bundle を渡し、一般ユーザー `t` で clone して走らせた。git の個人設定も hook も `rm` の確認用スクリプトもない。

| Suite / Command | Tests | Passed | Failed | Skipped | Duration |
| --- | --- | --- | --- | --- | --- |
| `RALPH_VERIFY_SCOPE=full ./scripts/run-verify.sh` | 下の 3 行の合計 | 全部 | 0 | 下 | 219 s(15:29:40〜15:33:19 JST)、終了コード 0(`==> All verifiers passed.`) |
| 静的な検査(shellcheck、同期、gofmt、go vet、secret scan) | — | 全部 | 0 | golangci-lint と staticcheck は入れていないので飛んだ | 上に含む |
| `tests/test-*.sh` | 47 本 | 47 本 | 0 | 1 件(2.41 より古い本物の git の場合) | 上に含む |
| `go test ./...` | 11 パッケージ | 11 | 0 | 下 | `internal/org` 143.4 s、`internal/cli` 141.2 s。`(cached)` は 0 |
| `all.sh`(シェルテスト 47 本だけを先に単独で) | 47 本 | 47 本 | 0 | 1 件(同じ) | 79 s(apt を含む)、終了コード 0 |

- `run-verify.sh` は 2 回打った。1 回目(258 s)も終了コード 0 だったが、clone に既定ブランチの印(`origin/HEAD`)がなく、branch の secret scan が「cannot scan」と書いて飛んでいた。印を付けて Go のキャッシュも消し、最初から打ち直したのが上の表で、scan は `dfef00a4..81169db1` を読んで clean だった
- Go の skip を `-v` で数えると、12,940 件が pass、18 件が skip だった。多くは、大文字と小文字を区別しないファイルシステム、zsh、ksh がないための skip で、`internal/scaffold` の 2 件は「EmbeddedFS not initialized」。この差分が足したり変えたりしたテストは含まない
- golangci-lint は、1 度目の `run-verify.sh` と、`/verify` の再検証(`run-static-verify.sh`、終了コード 0)が、この Mac で通している

### この Mac

| Suite / Command | HEAD | 結果 |
| --- | --- | --- |
| `./scripts/run-verify.sh`(all、full。`run-test.sh` も兼ねた) | `5f0e3e09` | 1,307 s、終了コード 1。シェルテスト 47 本のうち 3 本が落ちた。Go は 11 パッケージとも ok(`internal/org` 650.2 s、`internal/cli` 638.1 s)。2 度目は打っていない |
| `tests/test-drawio-figures.sh`(写し) | `81169db1` | 393 件すべて pass、33 s |
| `go test -count=1 ./internal/scaffold/ ./internal/upgrade/ ./cmd/ralph/` | `81169db1` | 終了コード 0、3 つとも ok |
| `go test -count=1 -v ./internal/cli/ -run 'Init\|Upgrade\|Migrate\|Scaffold\|Adopt\|Eject'` | `81169db1` | 終了コード 0、28 s。トップレベル 162 件すべて pass、skip 0 |

`5f0e3e09` のあと、Go のファイルと `go.mod` は変わっていない。

### この差分に関わるテスト(コンテナ、`81169db1`)

| テスト | 結果 |
| --- | --- |
| `tests/test-drawio-figures.sh` | 393 件すべて pass(1 度目は 279 件) |
| `tests/test-plan-visual.sh` | 356 件すべて pass |
| `tests/test-check-template.sh` | 61 件すべて pass |
| `tests/test-pr-owner-lookup.sh`、`tests/test-skill-insight-cycle.sh` | 20 件ずつすべて pass |

### 本物の draw.io(33.0.9、この Mac)

`81169db1` の `scripts/drawio-figures.sh` から動かした。

| 図 | `check` | `embed` と `png` |
| --- | --- | --- |
| 見本 6 枚 | 0、出力なし | どちらも 0。PNG は幅 2242 px。2 回目の `embed` の結果は同じ |
| `html=1` のない箱 2 つ(draw.io の案内が付かない SVG) | 0 | どちらも 0。箱は 2 つとも描かれた |
| B1: `vertex="1"` のない箱 | 1、D8 | どちらも 1。ページは前のままで、PNG はできない |
| B2: `<mxGeometry>` のない箱、大きさのない箱 | 1、D9 | 同上 |
| B3: `</mxCell>` や `</root>` の閉じ忘れ、属性の重なり、コメントの `--` | 1、D10 | 同上 |

1 度目に確かめた次の 3 つは、打ち直していない: `<svg>` の外が 1 バイトも変わらないこと、PNG 6 枚を読んで崩れがないこと、`ralph init --yes` でスキル 8 ファイルずつと実行権限つきのスクリプトが入ること。

## AC12 の判定

満たした、と判定する。

- `run-verify.sh` をまるごと、この差分と関係のない端末の設定がない環境で走らせ、終了コード 0 になった。中身ごとの結果のつなぎ合わせではない
- この Mac では今も 1 で終わる。落ちるのは下の 3 本で、同じ 3 本がコンテナでは通り(236/236、53/53、123/123)、origin/main をこの Mac で走らせても落ちる
- コンテナは CI と同じではない(Debian 13 の arm64。CI は ubuntu-latest)。最終の確認は、PR で走る CI(full)になる。CI は `run-verify.sh` のほかに `check-coverage.sh` なども走らせるが、それは打っていない

## Coverage

- Statement / Branch / Function: シェルスクリプトを測る道具がないので、数字はない。Go の変更はテストの 1 行だけ
- Notes: 代わりに、`scripts/drawio-figures.sh` を 1 か所ずつ壊した写し 25 通りで `tests/test-drawio-figures.sh` を走らせた。23 通りが落ち、2 通りが残った(下の Test gaps)

| 壊した写し | 結果 |
| --- | --- |
| G1〜G18(1 度目に 18 とも残ったもの) | 18 とも落ちた。G1 は「an svg without the notice goes in from \<svg\> to \</svg\>」で落ちる |
| B1〜B3 の直し(D8 を外す、D9 が大きさを見ない、閉じ忘れの cell を次の cell の前に閉じない) | 3 つとも落ちた |
| 新しいコードの分岐から選んだ 4 通り(N1〜N4) | N2 と N4 は落ち、N1 と N3 が残った |

## Failure analysis

2 度目に落ちたテストはない。下は、この Mac でだけ落ちる 3 本で、1 度目に切り分けた。3 本ともテストも対象のスクリプトもこの差分では変わらず、origin/main を一時フォルダに出して打っても同じ所で落ちた。

| Test | Error | Root cause | 扱い |
| --- | --- | --- | --- |
| `test-detect-changed-languages.sh`「no ralph on PATH writes nothing on stderr」(235/236) | stderr に `rm: Claude Code's rm check ran 200 times, …` | Claude Code が PATH の先頭に置く `rm` の確認用スクリプト。テストが `command -v rm` で見つけたそれを `exec` で包み、包みだけの PATH で走らせるので、呼び出しが輪になる | 端末の設定もテストの準備も変えないと orchestrator が決めた。設定のない環境では通る |
| `test-xreview-helpers.sh`「3f. no ralph on PATH writes nothing on stderr」(52/53) | 同上 | 同上 | 同上 |
| `test-secret-scan.sh`(5 件 pass のあと中断) | 「range added secret exits 1」の準備の `git commit` が失敗し、`set -e` で終わる | git の個人設定の pre-commit の hook(`hook.dena-secret-scan`、gitleaks)が、偽の token のコミットを止める | 同上 |

テストの側を直すなら、前の 2 本は `rm` だけ包まずに `ln -s` にする(その写しは通った)。3 本目は、この場合を設定を切り離す節の後ろへ移す(未実行)。

## Regression checks

| Previously broken behavior | Status | Evidence |
| --- | --- | --- |
| inline SVG のページの `lint` の判定が変わらない | OK | `test-plan-visual.sh` 356 件 |
| leader と director の雛形が `diagrams.md` と `visual-template.html` を指す | OK | `internal/org` ok |
| 時間切れの後始末中の TERM で draw.io の子が残る(self-review LOW 1) | OK | テストは 2 度目も pass。1 度目に、直しを外した写しが落ちるのを見た |
| 並行の `embed` で図が消える(self-review LOW 2) | OK | 同上 |
| B1〜B3: draw.io が部品を落とす図を `embed` が通す、書き間違いを draw.io の失敗と読む | OK | 上の「本物の draw.io」の表と、壊した写し 3 通り |

## Test gaps

1 度目の G1〜G18 と B1〜B3 は、すべて塞がった。「the watch slept during that run」がちょうど 2 を求めていた件も、1 以上に直った。残りは次のとおり。

| # | 重さ | 穴 | 起きること | 案 |
| --- | --- | --- | --- | --- |
| N1 | LOW | 属性の重なり(D10)のテストが `<mxCell>` だけ | `<mxGeometry>` などの重なりを見なくなっても、テストは通る。今の動きは正しい | `width` が 2 つある `<mxGeometry>` の `check` |
| N3 | LOW | 2 ページ目の書き間違いの引用符で D8〜D10 を出さないこと | 出る所見の数が変わるだけで、2 ページあれば D7 で必ず止まる | 優先しない |
| B4 | LOW | `relative="1"` と書いた、大きさのない箱 | `check` も `embed` も 0 で、枠が消えて文字だけが残る。線のラベルのための例外に入るため | 親が線でない箱には、`relative="1"` でも大きさを求める |
| B5 | LOW | 属性の間の空白がない、タグの外に裸の `<` がある | `check` は 0。`embed` は「left out cells」で 1 になり、ページは守られる。ただしスキルの表では draw.io の失敗に当たり、書き間違いだと分からない(self-review の LOW 7 で確かめていなかった点) | 所見を足すか、「left out cells」の文に「XML の書き間違いも見る」を足す |

タグの外の裸の `&` は、本物の draw.io でも図が欠けず、終了コード 0 だった。`</ mxCell>` は D10 で止まる。

INFO: ページがシンボリックリンクのとき、`embed` はリンクを普通のファイルに置き換え、リンク先は古いまま残る。`/plan` のページはリンクではないので、今の使い方では起きない。

### 確かめていないこと

- CI(ubuntu-latest)での結果と、`check-coverage.sh`
- この Mac での `81169db1` の `run-verify.sh`。1 で終わる見込み
- draw.io 33.0.9 のほかの版、画面のない Linux での本物の draw.io、Codex の sandbox での動き
- 本物の依頼で `/plan`、`/spec`、`/pr` を最後まで通すこと。GitHub が PNG の中の XML を消すかどうか
- `scripts/plan-visual.sh` の L4 を壊した写し。見たのは `scripts/drawio-figures.sh` だけ

## Verdict

- Verdict: pass
- Pass: 設定のない環境での `run-verify.sh`(終了コード 0。シェルテスト 47 本、Go 11 パッケージ、静的な検査、secret scan)。本物の draw.io で見本 6 枚が通り、B1〜B3 は止まる
- Fail: なし。この Mac では、差分と関係のない設定のために 3 本が落ち、`run-verify.sh` は 1 で終わる。PR 本文の Verification にそう書き、CI の結果で確かめること
- Blocked: なし
- 残ったもの: コンテナは消した。背景で起動したプロセスも一時フォルダも残っていない
- Insight event: 1 度目に足した行(`--phase test --verdict fail --cycle auto`)の `verdict` を `pass` に直した。同じ cycle なので行は足していない
