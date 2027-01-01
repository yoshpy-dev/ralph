# Repo map

## Core files

- `AGENTS.md`: vendor-neutral map; user-owned skeleton + a managed block whose content is sourced from `.ralph/core/AGENTS.core.md`
- `CLAUDE.md`: minimal seed (imports `AGENTS.md`); ralph's always-on guidance auto-loads as a project rule from `.claude/rules/ralph/ralph-workflow.md`
- `README.md`: human entry point

## Claude control plane

- `.claude/rules/ralph/`: shipped ralph guidance, path-scoped or topic-scoped (read by both agents); language pack rules also render here as `<lang>.md`
- `.claude/skills/`: Claude-side skill bodies (mirrored to `.agents/skills/`)
- `.claude/agents/`: Claude Code subagent definitions
- `.claude/hooks/`: hook implementations plus `<event>.d/` dispatch entries; `.claude/settings.json` points every event at the single `ralph-dispatch.sh <event>` entry point, which fans out in order through `.claude/hooks/<event>.d/` (core) → `.ralph/local/hooks/<event>.d/` (downstream local, committed) → `.claude/hooks/local/<event>.d/` (downstream local, gitignored)
- `.claude/settings.json`: hook and permission configuration

## Overlay layout (`.ralph/`)

- `.ralph/core/`: generation sources `ralph init` consumes (e.g. `AGENTS.core.md`, the managed-block content for `AGENTS.md`)
- `.ralph/local/`: downstream extension points (`hooks/<event>.d/`, `verify.d/`, `test.d/`) that the hooks dispatcher and `scripts/run-verify.sh` execute after core processing (`hooks/<event>.d/` wiring runs under both Claude Code and Codex — both route through `ralph-dispatch.sh`); `runtime-check/` holds the record and the helper files of the runtime checks in `test.d/`

## Codex control plane

- `.agents/skills/`: Codex-side skill bodies (kept in lock-step with `.claude/skills/` via `scripts/check-skill-sync.sh`)
- `.codex/`: project-level Codex config for the meta-repo itself (`config.toml`, `hooks.json`, `agents/`, `hooks/`, `AGENTS.override.md`, `README.md`); `hooks.json` is the hooks source of truth (routes `PostToolUse`, `PreToolUse`, `SessionStart`, and `UserPromptSubmit` through `ralph-dispatch.sh`; `config.toml` keeps only a reference comment); `agents/` contains Codex custom agent definitions; same shape as `templates/base/.codex/` so ralph dogfoods the parity it ships
- `templates/base/.codex/`: `ralph init` source for the same surface; root `.codex/` and template `.codex/` are kept byte-identical, validated by `scripts/check-sync.sh` (no KNOWN_DIFFS today)

## Process artifacts

- `docs/specs/`: spec files produced by `/spec`
- `docs/plans/active/`: in-flight plans
- `docs/plans/archive/`: completed plans
- `docs/reports/`: checks, self-review, sync-docs, cross-review triage, and walkthrough reports
- `docs/quality/`: definition of done and gates
- `docs/tech-debt/`: known debt and follow-ups
- `docs/evidence/`: what counts as evidence
- `docs/recipes/`: hands-on recipes (Codex setup, Codex seat permissions, agent teams, language packs, worktrees, the headless director's `launch_cmd` terminal, waking the director by push with `wake_cmd`, running the org runtime in an isolated headless herdr server, runtime checks that start the app)
- `docs/roadmap/`: maturity-model and future direction documents
- `docs/research/`: approach comparisons and investigation notes
- `docs/references/`: source notes and external reference links

## Skills

- `.claude/skills/spec/`: refine vague ideas into detailed specifications (auto-invoked when a request is too vague for /plan)
- `.claude/skills/plan/`: create plans, build the visual review page (`diagrams.md`, `visual-template.html`), and gate on user approval (auto)
- `.claude/skills/drawio-figures/`: how the figure steps of `/plan`, `/spec`, and `/pr`, and the pages a feature org's leader and `/director` draw by `/plan`'s `diagrams.md`, draw a figure with draw.io, and how `/explain` draws one the user asks for (`style.md`: colors and styles; `samples/`: `.drawio` files to start from) (auto; not for other requests for a diagram)
- `.claude/skills/implement/`: create branch and execute plans interactively (auto)
- `.claude/skills/org/`: autonomous multi-seat execution via `ralph org` verbs (auto)
- `.claude/skills/director/`: promote the current session to the director of every feature org, or run as the headless director that `ralph org director start` launches in herdr or with `[org.director].launch_cmd` in a terminal that command opens; it registers with `ralph org director attach` (promotion), handles the org inbox, and reports progress (auto)
- `.claude/skills/self-review/`: self-review diff quality and each acceptance criterion (auto)
- `.claude/skills/cross-review/`: cross-model second opinion via the other agent (Claude → Codex; Codex → Claude) (auto; calls the reviewer only when `[standard].cross_review` is on and that CLI is available, otherwise records the skip)
- `.claude/skills/pr/`: create PRs, archive plans, hand off (auto)
- `.claude/skills/sync-docs/`: documentation sync (auto)
- `.claude/skills/audit-harness/`: harness consistency audit (auto)
- `.claude/skills/explain/`: explain how code works and how it came to be that way, by reading only (auto; a figure only when the user asks for one)
- `.claude/skills/runtime-check/`: propose, build, and fix scripts that start the app and use it the way a user does, for the features the user picks (`samples/`: what they are made from) (auto; proposes once per stack)
- `.claude/skills/anti-bottleneck/`: reduce unnecessary human interruptions (internal)
- `.claude/skills/outer-loop/`: move a mistake that came back into a check, or drop rule text that shows no effect, once the user accepts it (auto; repo-only, not distributed via template)
- `.claude/skills/release/`: cut a Homebrew release tag (manual trigger; repo-only, not distributed via template)

## Extensions

- `packs/languages/`: stack-specific rules and verification
- `scripts/`: init/bootstrap/install (`init-project.sh`, `bootstrap.sh`, `install.sh`), plan creation and archival (`new-feature-plan.sh`, `archive-plan.sh`), branch/worktree/PR guards (`branch-name.sh`, `ralph-worktree.sh`, `ensure-pr-ready.sh`, `ensure-pr-title-prefix.sh`), verification (`run-verify.sh`, `run-static-verify.sh`, `run-test.sh`, `verify.local.sh`; `run-checks.sh` runs the static checks and the tests for the standard flow, records the result, and answers `--status` and `--pr-gate`), CI and drift checks (`check-coverage.sh`, `check-pipeline-sync.sh`, `check-skill-sync.sh`, `check-sync.sh`, `check-template.sh`, `check-template-purity.sh`), secret and commit safety (`secret-scan.sh`, `secret-scan-branch.sh`, `pre-commit-secret-guard.sh`, `commit-msg-guard.sh`, `prepare-commit-msg-secret-guard.sh`, `pre-merge-commit-secret-guard.sh`), language detection (`detect-languages.sh`, `detect-changed-languages.sh`), language pack creation (`new-language-pack.sh`), plan visual review page open/screenshot/lint/approval digest (`plan-visual.sh`), draw.io figure check/page embed/PNG export (`drawio-figures.sh`), the record of runtime checks (`runtime-check.sh`: the stack, the user's answers, and what was built and proven), the settings reader (`ralph-config.sh`: `ralph_setting <key>` and `ralph_setting_or_fail <key>` read a key of `ralph.toml` and `ralph.local.toml` with `ralph config get`, `[standard].max_pipeline_cycles` and the `[reviewer]` keys for the skills, and the keys only `ralph.local.toml` may set, `[plan_visual]`, `[standard].base_branch`, and `[verify]`, for `plan-visual.sh`, `xreview-helpers.sh`, `detect-changed-languages.sh`, and `run-verify.sh`) and cross-review and shared helpers (`xreview-helpers.sh`, `ralph-common.sh`), skills-mirror generation (`sync-skills.sh`), artifact retention (`gc-artifacts.sh`), insight events (`insights-append.sh`), Codex availability check (`codex-check.sh`)
- `.github/workflows/`: CI checks (verify.yml, check-template.yml) and release automation (release.yml for goreleaser)

## Outer loop (repo-only)

- `docs/outer-loop/`: what is counted, how a passage is compared, and the limits (`README.md`), and the passages that are never removed (`protected-rules.tsv`)
- `scripts/outer-loop.sh`: counts the mistakes, keeps the proposals, and runs the comparison
- `evals/`: the comparison of results with and without a passage (`compare.sh`) and its materials (`edge-case-rule/`)
- `.ralph/local/hooks/`: the notice at the start of a session and the record of failed commands
- `.ralph/local/verify.d/`: the check for added lines that cite a plan by its path under `docs/plans/active/`
- `.harness/state/outer-loop/`: notes, failures, proposals, and comparison results, in the main worktree; not committed

## Tests

- `tests/`: shell test suites (`tests/test-*.sh`) and fixtures (`tests/fixtures/`, incl. `cli-stubs/`) covering scripts, hooks, and pipeline behavior
- `tests/lib/`: helpers the shell tests source; `fake-ralph.sh` is the stand-in `ralph` that answers `ralph config get` per key, so the tests of the scripts that read `ralph.local.toml` keys never reach an installed `ralph`

## Runtime state

- `.harness/state/`: transient markers and summaries
- `.harness/state/standard-pipeline/`: standard-flow post-implementation pipeline cycle-cap state (`active-plan.json`, `cycle-count.json`) and the result of `scripts/run-checks.sh` (`checks-result`)
- `.harness/state/plan-visual/`: `/plan` visual review page (`<slug>.html`), the draw.io files its figures are made from (`<slug>/<figure-id>.drawio`; none when they are drawn as inline SVG), and its screenshots (`*.png`); not committed
- `.harness/state/org/`: org runtime manifest, saga records, receipts, watchdog state; one ledger in the main worktree, shared by its linked worktrees (resolution order in the `/org` skill's prerequisites)
- `.harness/logs/`: local logs
