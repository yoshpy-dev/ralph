# sync-docs: 配る Codex の設定(codex-config)

- Date: 2027-01-01
- Plan: `docs/plans/active/2027-01-01-codex-config.md`
- Base: `origin/main`

## 確かめた範囲

- `.codex/config.toml` と `templates/base/.codex/config.toml`: 2 つは同じ中身。コメントは `docs/evidence/codex-config-2027-01-01.md` の結果と合う(下の `codex exec` の 1 件は計画の範囲外)
- `docs/specs/2026-05-07-codex-cli-parity.md`: `model` と `--profile` の注記はこのブランチで入っていて、追加の直しはない。174 行目の「テンプレート既定値は `workspace-write`」はこのブランチより前からのずれで、直していない
- 設定のモデル、`[profiles.*]`、信頼、スキルの説明文に触れる文書を `git grep` で探した(`README.md`、`AGENTS.md`、`.codex/`、`docs/recipes/`、`docs/architecture/`、`.claude/rules/ralph/`、skill、`templates/base/`)。過去の記録(archive、reports、evidence)は除いた

## 直したもの

なし

## 打った検査

- `./scripts/check-sync.sh`: 終了コード 0
- `./scripts/check-skill-sync.sh`: 終了コード 0

## 予約外の文書の follow-up

- README.md: 200 行目のファイル一覧の `# model, sandbox, approval` が古い(配る設定に `model` はない。skills の設定が増えた)
- .codex/README.md: 19 行目が、信頼がないと無視されるものに `model` を挙げていて古い(skills の 2 つの設定は挙がっていない)
- templates/base/.codex/README.md: 19 行目が同じ内容で古い
- docs/recipes/codex-setup.md: 121〜122 行目の「`.codex/config.toml`'s project-level model」が古い(プロジェクトの設定はモデルを指定しない)
- templates/base/docs/recipes/codex-setup.md: 121〜122 行目が同じ内容で古い
- .codex/config.toml: 24〜25 行目のコメントが `codex exec` の頭に `approval: never` と出るとしているが、0.179.0 は `on-request` と出す(計画の範囲外と決めてある)
- templates/base/.codex/config.toml: 24〜25 行目が同じ内容で古い
- .codex/AGENTS.override.md: 55 行目の表が `sandbox_mode = "workspace-write"` を「enabled」としているが、配る設定は `danger-full-access`(このブランチより前からのずれ)
- templates/base/.codex/AGENTS.override.md: 55 行目が同じ内容で古い
