---
name: implement
description: Execute an approved plan in small coherent slices from an isolated task worktree, updating progress, evidence, and docs as implementation evolves. Invoke automatically after an approved plan exists and the task worktree is ready.
---
Work from the active plan, not from memory alone.

## Steps

1. **Resolve the target plan path** (must run before any branch or plan-file operations):
   - `/implement` operates on single-file plans (`docs/plans/active/<date>-<slug>.md`) only.
   - Enumerate candidates: `.md` files directly under `docs/plans/active/` (excluding `.gitkeep`). **Ignore directories** — if a directory is the only entry, stop and report: this looks like a Ralph Loop directory plan (`_manifest.md` + `slice-*.md`); Ralph Loop's autonomous execution system was retired (see git history for the removed orchestration scripts, and `internal/org` for the current autonomous execution surface, `/org`). Convert the plan to a single-file plan via `/plan` and re-run `/implement`, or use `/org` for autonomous multi-seat execution.
   - If exactly one candidate file exists, use it.
   - If multiple candidate files exist, ask via AskUserQuestion which plan this `/implement` run targets, and use the selected path.
   - If none exist, stop and ask the user to run `/plan` first.
   - Downstream steps in this skill — and downstream skills (`/cross-review`, `/pr`) — MUST use this resolved path instead of rescanning `docs/plans/active/`.
2. **Resolve or resume the task worktree**, based on the plan resolved in Step 1:
   a. Read the resolved plan to extract metadata (type, issue number, slug).
   b. Determine branch name by running `./scripts/branch-name.sh from-plan <resolved-plan-path>`.
   c. Branch names must validate with `./scripts/branch-name.sh validate <branch-name>`. Allowed user-facing branch shapes are `<type>/<issue>/<slug>` (with issue) or `<type>/<slug>` (without issue), where `<type>` is one of `feat`, `fix`, `docs`, `chore`, `refactor`, `test`, `ci`, `build`, `perf`, `release`, or `security`.
   d. Run `./scripts/ralph-worktree.sh current`. If it returns a state file for the current worktree, use that state id. Otherwise run `./scripts/ralph-worktree.sh ensure --id plan-<slug> --kind standard --branch <branch-name> --path .claude/worktrees/<slug> --plan-path <absolute-plan-path> --canonical-ref <issue/spec/request reference> --cleanup-policy pr-success` unless a matching task worktree state already exists.
   e. If this `/implement` invocation is already running inside the returned worktree path, continue. If it is running outside that path, switch all subsequent commands and edits to the returned worktree path.
   f. If the resolved plan file is a legacy plan outside the task worktree, stop and migrate it intentionally instead of silently copying it; new `/plan` runs should already create plans inside the task worktree.
   g. Update the resolved plan file inside the task worktree: replace `Branch: TBD` (or any TBD variant) with the actual branch name.
3. **Pin the plan identity and initialize the pipeline cycle counter** (enforces the pipeline cycle cap):
   a. Create `.harness/state/standard-pipeline/` if missing (`mkdir -p`). This directory is already covered by the existing `.harness/state/` gitignore.
   b. Write the Step-1 resolved absolute path plus worktree metadata to `.harness/state/standard-pipeline/active-plan.json` as `{"plan_path": "<absolute-path>", "worktree_path": "<absolute-worktree-path>", "branch": "<branch>", "base_sha": "<base-sha>", "worktree_state_id": "plan-<slug>", "created_at": "<UTC ISO8601>"}`. If the file already exists with a different `plan_path` or `worktree_state_id`, warn the user and ask whether to overwrite (resume) or abort.
   c. Handle `.harness/state/standard-pipeline/cycle-count.json`:
      - If the file is missing: initialize as `{"plan_path": "<absolute-path>", "cycle": 1}`.
      - If the file exists AND its `plan_path` matches the pinned plan: **preserve the existing counter** (do NOT reset to 1). This keeps the cap effective when the user resumes a plan after context compaction or a later session. Keep the file as it is, its `cap` included when it has one: `/cross-review` writes `cap` when the user raises the cap for this task (its step 9), so do not rewrite the file without it. Inform the user of the resumed cycle number.
      - If the file exists AND its `plan_path` differs from the pinned plan: warn and prompt via AskUserQuestion whether to reset the counter for the new plan or abort. A reset writes the missing-file form above, without the other plan's `cap`.
      - The counter reflects the **current** pipeline run (1 = first run, 2 = one re-run after cross-review ACTION_REQUIRED).
4. Read the current active plan using the path recorded in `active-plan.json`, then check that it passed the `/plan` approval gate (`/plan` step 12). Run this check on every `/implement` start, resumes included:
   - Read the plan's `- Status:` and `- Approved:` lines and run `./scripts/plan-visual.sh digest <plan-path>`.
   - The plan is approved when `Status` is `Approved` and the `sha256:` value on the `- Approved:` line equals the digest. Continue.
   - Otherwise (no `- Approved:` line, `TBD`, another status, or a digest mismatch, which means the plan text changed after approval; ticking checkboxes such as acceptance criteria does not change the digest), tell the user which case it is and ask with `AskUserQuestion` (Codex: numbered options):
     1. Redo the visual review and approval — run `/plan` steps 10 and 12 on this plan, then continue
     2. Continue without approval — note that choice under the plan's `## Progress checklist`
     3. Stop
5. Confirm acceptance criteria, verify plan, and test plan before editing code.
6. Implement in small slices that can be reviewed and verified independently. **Delegate each implementation slice to the `implementer` subagent** (Claude Code: `Task(subagent_type="implementer")`; Codex: the `.codex/agents/implementer.toml` custom agent) with a structured handoff carrying: plan path, slice objective, acceptance criteria addressed, files in scope, exact verification commands, and commit message format. The exact verification commands are the slice's command from the plan's `## Implementation outline` (the item's "— verify: `<command>`"), the narrowest check that covers the slice's files. If the plan has no command for the slice (a plan approved before the template asked for one), pick the narrowest command that covers the slice's files and write it under the plan's `## Progress checklist` before dispatching (for an inline slice, before implementing it); this needs no re-approval, because the approval digest skips that section. Use the full `./scripts/run-verify.sh` as a slice command only when nothing narrower covers the slice's files. The main session (orchestrator) stays on decomposition, handoff authoring, report adjudication, and plan upkeep. Inline implementation is allowed only for (a) trivial single-file edits where a handoff costs more than the change, or (b) implementer dispatch failure (fall back inline and note the fallback in the report, same convention as the post-implementation pipeline). See `.claude/rules/ralph/model-routing.md` and `.claude/rules/ralph/subagent-policy.md`. Before dispatching, commit any outstanding plan/bookkeeping edits (or confirm they do not overlap the slice's files in scope) so the implementer starts from an unambiguous baseline; the uncommitted changes a resume hands over (step 7) are the one exception.
7. **Commit gate after each slice (Validation Gate):**
   - **Delegated slices**: the implementer has already run the handoff's verification commands and committed. The orchestrator's gate is adjudication: check the returned report (verification evidence present; mechanical self-check result present, with a result for each of its five items and no item found and not fixed; commit-boundary evidence shows no in-scope or unexpected dirt (pre-existing out-of-scope bookkeeping noted in the report is acceptable); commit SHA is the new branch `HEAD` — `git rev-parse HEAD` matches the reported SHA (an existing-but-stale SHA would still satisfy `git log -1`)), and spot-check by re-running a verification command when the report leaves doubt. If an item is found and not fixed, have it fixed as its own slice (a new handoff and a new commit) before the next slice. For the last slice, do it before step 13. If the implementer stopped without committing (a verification failure it could not fix within scope, or a secret in the staged diff it could not remove within scope), there is no new commit to check. First take a secret out of the worktree (edit the value out, or delete a new untracked file that holds it): the session-end and pre-compaction `wip:` checkpoints stage everything with `git add -A`. Then narrow the slice or revise the plan (step 10) if needed, and dispatch the slice again as a resume, with a handoff that names the uncommitted changes the stopped implementer left in the files in scope as the slice's own, so the new implementer takes them over instead of stopping at its check for pre-existing changes. When narrowing drops a file from the slice, discard its changes (`git restore --staged --worktree -- <file>` for a tracked file; delete an untracked one) or give them a slice of their own. Do not re-stage or re-commit the slice; one slice = one commit, owned by the implementer.
   - **Inline slices** (trivial edit / dispatch-failure fallback): run the slice's verification command from the plan (step 6), then stage the slice's files and do the same mechanical self-check the implementer does on the staged diff (`git diff --cached`): unnecessary changes, typos and copy-paste errors, debug leftovers, secrets, and files outside the slice. If the check changed anything, re-run the verification command and re-stage. Note the result for each item (clean, fixed, or found and not fixed; name a secret by its file and line, never by its value) under the plan's `## Progress checklist`; fix an item found and not fixed as its own slice before the next slice (for the last slice, before step 13). If a secret cannot be removed within scope, do not commit: unstage it, take it out of the worktree as for a delegated slice, and stop. Then commit with conventional format: `<type>: <description>`.
   - If verification fails in either mode, fix before proceeding. Do not accumulate unverified changes. See `.claude/rules/ralph/git-commit-strategy.md`.
8. Update the plan's progress checklist while working.
9. If the task splits cleanly, delegate focused research or review to subagents.
10. If repeated failures occur, reduce scope, inspect evidence, and revise the plan instead of thrashing.
11. Keep docs, contracts, and tests aligned with behavior changes.
12. Before presenting completion, confirm that every slice's verification passed: the verification evidence in each delegated report, and the notes of the inline slices under `## Progress checklist`. Do not run the full `./scripts/run-verify.sh` here; step 13 runs the static checks and the tests right after, with `./scripts/run-checks.sh`.
13. After criteria met, run the post-implementation pipeline per `.claude/rules/ralph/subagent-policy.md`:
    a. **`./scripts/run-checks.sh`**: run it yourself, not through a subagent. It runs the static checks and the tests, and it refuses to start while a change is uncommitted, so commit everything first. In Claude Code, run it in the background (Bash `run_in_background`) and wait for the notification that it ended: a Bash call in the foreground is cut off after 10 minutes, and a run that was cut off leaves no result. Then run `./scripts/run-checks.sh --status`, and go on only when it exits 0. The exit code of the run is not enough: the result can be stale by then, and exit code 2 stands for two cases, a run that did not start and a change that no check covers. Otherwise read what the run printed and the log it names, fix what failed, commit the fix, and start again from a. When no check covers the change, add one where the output says; there is no way around a check that fails or is missing.
    b. `reviewer` → `/self-review`: stop for a CRITICAL finding or a criterion that is `not met`. Fix it and commit. When `./scripts/run-checks.sh --status` still exits 0, which it does after a fix in docs or records only, run b again with a new `/self-review`, else start again from a. A criterion that only the pull request can show is fixed in the plan, which then needs a new approval; the report says so.
    c. `doc-maintainer` → `/sync-docs`. It edits docs and commits nothing. For each row under `## Stale, but not a doc` in its report, either fix it now, commit, and start again from a, or write it into `docs/tech-debt/` for later. Before d, commit what is not committed yet as one commit: the edited docs, the reports, the insight events, and the plan, in which `/sync-docs` ticks boxes. Step 2 of `/self-review` has already committed the report and the events of the checks. `/cross-review` reads only commits. Then run `./scripts/run-checks.sh --status` once more, and start again from a unless it exits 0: an edit of `/sync-docs` can change what the checks have to cover.
    For b and c, use `Task(subagent_type=...)` calls in Claude Code. In Codex,
    use the matching `.codex/agents/` custom agents and keep the same order. If
    a subagent dispatch fails, run that step inline and note the fallback in the
    report.
    d. **Invoke `/cross-review` via the Skill tool** (inline). The review runs when `[standard].cross_review` is on, the reviewer CLI exists, and the diff against the base branch is not empty; otherwise `/cross-review` records the skip in its triage report and goes on to `/pr`. The skill reads `cycle-count.json` and enforces the pipeline cap: the larger of `[standard].max_pipeline_cycles` (default 2) and the `cap` in `cycle-count.json`, when it has one. On re-run after ACTION_REQUIRED fixes, `/cross-review` increments `cycle-count.json`.
    e. **Invoke `/pr` via the Skill tool** — do NOT run `gh pr create` directly. The `/pr` skill enforces the Japanese template, pre-checks, plan archiving, and task worktree/local branch cleanup. On success, `/pr` deletes `active-plan.json`, `cycle-count.json`, and `checks-result` from `.harness/state/standard-pipeline/`.

## Scope discipline

- Work only on items listed in the plan's scope. If you discover work outside scope, record it in the plan's open questions or tech-debt, do not implement it.
- Each slice should map to one or more acceptance criteria. If a slice does not advance any criterion, question whether it belongs.

## Plan drift detection

- Before each major slice, re-read the plan to confirm alignment.
- If your implementation diverges from the plan (new files, changed interfaces, different approach), update the plan FIRST with a deviation note before continuing.
- Ticking checkboxes (acceptance criteria, checklists) does not change the plan's digest, so marking acceptance criteria done is fine. Any other change to the plan body does, including a deviation note, so the approval no longer matches: after writing it, redo `/plan` steps 10 and 12 for the affected figures before the next slice. Notes that only record progress go under `## Progress checklist`, which the digest skips.
- Never silently drift. The plan is the contract.

## Uncertainty management

- If you encounter ambiguity that the plan does not address, check repo context and subagents first (anti-bottleneck).
- If still uncertain, record the uncertainty in the plan's open questions and make the smallest safe choice.
- Do not make large irreversible decisions under uncertainty — flag them.

## Completion gate

Do NOT present a task as complete unless ALL of the following are true:

- [ ] Every slice's verification command passed (the full static and test checks are `./scripts/run-checks.sh`, step 13)
- [ ] `./scripts/run-checks.sh --status` exited 0 (step 13)
- [ ] Each slice is individually committed with a conventional commit message
- [ ] The active plan's progress checklist is fully updated
- [ ] Any discovered tech debt is recorded in `docs/tech-debt/`

If a slice's verification or the pipeline's checks have not run, say so explicitly instead of claiming done.

## Anti-bottleneck

Before asking the user for confirmation, next steps, or choices, first check whether you can resolve the question through verification, repo context, subagents, or reasonable defaults. See the `anti-bottleneck` skill for the full checklist.

## Strong defaults

- One slice at a time
- Evidence before confidence
- Versioned plan over chat-only plan
- Smaller diffs over heroic rewrites
- Delegated slices over orchestrator-written code

## CLI execution modes

This skill runs under both Claude Code and Codex. The execution mode follows
the conventions in AGENTS.md and `.codex/AGENTS.override.md`.

| Aspect | Claude Code | Codex |
|--------|-------------|-------|
| Skill invocation | `/skill-name` slash command | `$skill-name` mention or the `/skills` menu (avoid the `/skill-name` form — it collides with built-ins) |
| Skill body path | `.claude/skills/<name>/SKILL.md` | `.agents/skills/<name>/SKILL.md` |
| Subagent mechanism | `Task(subagent_type=...)` when a policy delegates | `.codex/agents/` custom agents when a policy delegates |
| Structured prompts | `AskUserQuestion` | Numbered options printed to stdout, awaiting a digit reply |
| Artifacts | `docs/reports/`, `docs/plans/`, `docs/specs/` (shared) | Same (CLI-agnostic) |

The drift check (`./scripts/check-skill-sync.sh`) cross-checks both bodies and
invocation metadata — editing only one side will fail CI.
