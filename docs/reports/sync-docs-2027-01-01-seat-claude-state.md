# sync-docs: Claude の座席の状態を読む(seat-claude-state)

- Date: 2027-01-01
- Plan: `docs/plans/active/2026-12-31-seat-claude-state.md`(変えていない)
- Base: `origin/main`(HEAD は `7308c018`)

## 確かめた範囲

- `docs/specs/2026-08-01-org-runtime.md` の「2027-01-01 改訂」を `internal/org/send_ready.go`、`send_typeable.go`、`claude_state.go`、`resume.go`、`status_live.go`、`internal/cli/doctor_claude_agents.go` と突き合わせた。fix のコミット 19301595 の内容(Enter の前後の余裕)は入っていた。dc0ca530 と 591cb3dc の内容(ロックの下の読みが失敗したときの herdr の待ち直し)は書かれていなかった
- `/org` と `/director` の skill、`internal/org/prompts/leader.md`、`README.md`、`AGENTS.md`、`docs/tech-debt/README.md` の、このブランチの差分の記述
- `docs/architecture/repo-map.md` は `internal/org/` のファイルを列挙していないので、直していない
- `docs/evidence/` の実機の記録と、reviewer の報告は変えていない

## 直したもの

- 仕様の改訂 (c): send の herdr の道で、ロックの下の読みが失敗し、保つ `waiting` か `busy` もないときは、打つ前に herdr の `idle` / `done` をもう一度待つことを足した
- `/org`(4 か所の写し)、`/director`(4 か所の写し)、`leader.md`: `busy` の座席に打つ画面を「入力待ち」とだけ書いていた。コードは、手番の終わりの行がないだけの画面にも打つ(`sendTypeableScreen`、仕様の (e))ので、括弧で補った

## 打った検査

- `./scripts/check-sync.sh`: 終了コード 0(DRIFTED 0、ROOT_ONLY 0)
- `./scripts/check-skill-sync.sh`: 終了コード 0(16 skill)
- `go test ./internal/org/ -run 'Skill|Sync'`: ok
- `go test ./internal/org/ -run 'Prompt|Render|Template'`: ok

## 確かめていないこと

- 文書の内容はコードを読んで突き合わせた。実機の動きは打っていない

## 予約外の文書の follow-up

- .claude/rules/ralph/agent-messaging.md: 「How send types a message」に、claude の `waiting` の座席と、打てる状態でない `busy` の座席に打たない条件がない。Enter の前の確かめを screen path だけのものと書いている(`busy` の座席でも確かめる)
- templates/base/.claude/rules/ralph/agent-messaging.md: 同じ内容で古い
- docs/recipes/isolated-herdr-server.md: 「When herdr keeps reporting a seat as working」で、`status --live` の `CLAUDE` と `JUDGED_BY` の列がない。画面の確かめで打つとだけ書いていて、`busy` の claude の座席には herdr が `working` のままなら打たないことがない
- templates/base/docs/recipes/isolated-herdr-server.md: 同じ内容で古い
- docs/recipes/codex-seat-permissions.md: `ralph org status --live` の説明に `CLAUDE` と `JUDGED_BY` の列がない
- templates/base/docs/recipes/codex-seat-permissions.md: 同じ内容で古い
- docs/specs/2026-11-07-org-seat-resume.md: Send の説明と FR-2 の resume の判定に、Claude Code 自身の状態がない(本文は書き換えず、`docs/specs/2026-08-01-org-runtime.md` の改訂を指す追記が要る)
