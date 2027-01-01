# Cross-review triage report: runtime-check c2

- Date: 2027-01-02
- Reviewer: reviewer 座席 reviewer(claude、opus)
- Triager: reviewer 座席 reviewer
- Reviewer status: complete
- HEAD: 751021fca5d0fc11139a97fe78b1488bd757eb52
- Base: origin/main
- Cycle: 2/2
- Total reviewer findings: 2
- After triage: ACTION_REQUIRED=0, WORTH_CONSIDERING=0, DISMISSED=2

## Triage context

- Diff: origin/main...751021fca5d0fc11139a97fe78b1488bd757eb52
- Review report: docs/reports/review-2027-01-02-runtime-check-names2.md
- Summary: 差分を読み終えた。前の回の A1・A2・W1 と、そのあとのレビューの N1〜N3・K1 は直っている。いま直す所見はない。

読むだけで決められないところは、repo の外の clone で動かして確かめた。HOME、`XDG_*`、`GIT_CONFIG_GLOBAL` は使い捨ての場所に移した。

| 疑ったこと | 結果 |
|---|---|
| SessionStart の hook が、大きいリポジトリで始まりを遅くする | `status` は 0.37 秒(3 万ファイル、`package.json` が 300 個)。1 行に依存が 3000 件ある `package.json` でも 0.21 秒 |
| Go のキャッシュがない機械で、ralph 自身の確認が起動の上限(60 秒)に届く | 全体で 13 秒 |
| `tests/test-runtime-check.sh` の `git config --global` が本人の設定に書く | 書かない。`GIT_CONFIG_GLOBAL` を使い捨てのファイルに向け、`XDG_*` も外している |
| 見本とスキルの写しがずれている | 4 か所とも同じ。`SKILL.md` は試行の記録にある `18959234` のまま |
| スキルの一覧に `/runtime-check` の書き漏れがある | ない |
| 差分に秘密や個人の情報が入っている | `secret-scan-branch.sh --strict` は exit 0。手元のパス、会社名、個人のメールアドレスもない |

この HEAD で、`tests/test-runtime-check.sh`(584 件)、`tests/test-hook-wiring.sh`、`tests/test-check-template.sh`、`go test ./internal/scaffold/` が通った。`./scripts/run-test.sh` の通しと GitHub Actions での実行は見ていない。

## ACTION_REQUIRED

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## WORTH_CONSIDERING

| # | Reviewer finding | Triage rationale | Affected file(s) |
|---|-------------------|------------------|-------------------|

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| D1 | LOW: `go.mod` のようなマニフェストの名前で、ディレクトリを指す symlink があると、macOS の awk が読み取りエラーで止まる。ほかのアプリも見つからず、`status` は `state=none`、exit 0 になる(`scripts/runtime-check.sh:238` の `exists`) | 手元で起こせるが、マニフェストの名前をディレクトリへの symlink に付ける使い方は考えにくい。ファイルへの symlink と、`index.html` という名前のディレクトリでは起きない。起きても提案が出ないだけで、スキルの名前を呼べば作れる。作った確認の一覧は別の記録から読むので影響を受けない | context-aware-safe |
| D2 | LOW: この計画自身が `check-plan` で exit 1 になる。`Type: feat` で、`## Test plan` に `- Runtime check:` の行がない(`docs/plans/active/2027-01-01-runtime-check.md`) | 承認のときは確認がまだなく、行を求められなかった。計画が作るのがその確認で、中身は「ralph 自身の確認」の節にある。`check-plan` を打つのは承認を聞く前だけで、gate、CI、`/pr` は打たない。足すと承認の digest が変わる | context-aware-safe |
