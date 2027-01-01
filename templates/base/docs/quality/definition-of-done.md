# Definition of done

A task is done only when all applicable items are satisfied.

## For non-trivial code changes (standard /implement flow)

- [ ] Active plan exists and passed the `/plan` approval gate (`- Status: Approved` with a matching digest; or the user chose to continue without it, noted in the plan), or was explicitly deemed unnecessary
- [ ] Repo writes happened inside a clean-base task worktree, not the default checkout
- [ ] Acceptance criteria were addressed
- [ ] In a project with a runtime check, what the plan's `- Runtime check:` line adds to the check was seen to fail with that feature broken, and is recorded (`./scripts/runtime-check.sh prove` and `built`)
- [ ] Each implementation slice is individually committed (see `.claude/rules/ralph/git-commit-strategy.md`)
- [ ] The static checks and the tests passed for the current content: `./scripts/run-checks.sh --status` exits 0, and the checks report exists in `docs/reports/` (changed-language scope by default)
- [ ] Self-review artifact exists in `docs/reports/` with no CRITICAL finding and every acceptance criterion `met` (diff quality and the criteria; no test/static/doc-drift execution)
- [ ] `./scripts/run-checks.sh --pr-gate` exited 0 before the PR was created
- [ ] Docs and contracts were updated if behavior changed (`/sync-docs`)
- [ ] Remaining gaps are explicit
- [ ] PR created via `/pr` skill (includes plan archival, hand-off, and task worktree/local branch cleanup)
- [ ] PR title starts with the branch type prefix (`feat/...` -> `feat: ...`) and `./scripts/ensure-pr-title-prefix.sh` passed
- [ ] CI verify passes on the PR
- [ ] Skill mirror sync is green (CI-enforced via `./scripts/check-skill-sync.sh` in verify.yml; regenerate the mirror with `./scripts/sync-skills.sh` if needed)
- [ ] If the change touches `.claude/`, `.codex/`, `.agents/skills/`, or shared rules, both agent surfaces were exercised (or the gap is recorded explicitly)

### Post-implementation pipeline order

The full pipeline must run in this order — no steps may be skipped:

```
./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review → /pr
```

`/cross-review` runs even when its reviewer does not: with `[standard].cross_review` off in `ralph.toml` (the default), the other CLI unavailable, or an empty diff, it writes a triage report with `Reviewer status: skipped (<reason>)`. The PR body's Verification carries that outcome and the plan advisory's (`plan advisory: <outcome>` on the plan's Progress checklist).

If `/cross-review` finds ACTION_REQUIRED issues and the user chooses to fix them, the **full pipeline** re-runs from `./scripts/run-checks.sh` through `/cross-review` again. `/sync-docs` must not be skipped in the re-run. The one exception is a fix confined to this task's own pipeline records (report wording, insight event values) that changes no verdict and nothing else that `/pr`'s pre-checks read: it skips the re-run, is recorded in the cross-review triage report and the PR body, and does not raise the cycle count. The three conditions and the checks are in `.claude/rules/ralph/post-implementation-pipeline.md` ("Exception: fixes confined to this task's pipeline records").

The pipeline is capped at **2 total runs by default** (initial + 1 re-run), set by `[standard].max_pipeline_cycles` in `ralph.toml` (default `2`; `ralph.local.toml` changes it on one machine only). To raise the cap of one task, `/cross-review` writes a `cap` into that task's `.harness/state/standard-pipeline/cycle-count.json` when it reaches the cap, and the cap is the larger of the two. See `.claude/rules/ralph/post-implementation-pipeline.md` for cap semantics and state files.

Phase boundaries are part of the definition of done. A passing pipeline that
runs tests, static analysis, or broad
verification work during `/self-review` is not valid.

## For org runtime tasks (`ralph org`)

Autonomous multi-seat execution is a separate surface from the standard
`/implement` flow above; see `docs/specs/2026-08-01-org-runtime.md` and
`.claude/rules/ralph/agent-messaging.md` for its own definition of done (roster
status, manifest events, watchdog alerts).

## For risky or broad changes

Add:
- [ ] Walkthrough included in PR or `docs/reports/`
- [ ] Rollback note or recovery path
- [ ] Known follow-ups or tech debt recorded

## For docs-only changes

- [ ] Source of truth is aligned
- [ ] No commands or workflows became stale
- [ ] Any changed process still matches scripts and rules

- Evidence files committed under `docs/evidence/` must redact the local home directory (`$HOME` → `~`) before commit; session UUIDs and other machine-local identifiers should be trimmed when they carry no evidentiary value.
