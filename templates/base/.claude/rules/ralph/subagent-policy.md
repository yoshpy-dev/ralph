# Subagent Delegation Policy

When and how to delegate work to subagents. Pipeline order is defined in `post-implementation-pipeline.md`. Model tier assignment per seat is defined in `model-routing.md`.

## Post-implementation pipeline for /implement — phase roles

After `/implement` completes, run `./scripts/run-checks.sh`. It runs the static
checks (`./scripts/run-static-verify.sh`) and the tests
(`./scripts/run-test.sh`), and no subagent does. Then run
`./scripts/run-checks.sh --status`, and only when it exits 0, run the rest of
the post-implementation pipeline through the phase-specific subagents below:

| Step | Subagent | Skill | Purpose |
|------|----------|-------|---------|
| 1 | `reviewer` | `/self-review` | Diff quality + acceptance criteria |
| 2 | `doc-maintainer` | `/sync-docs` | Documentation sync |

Step 2 runs once step 1 leaves no CRITICAL finding and every criterion is
`met`. After step 2, `/cross-review` runs inline, then `/pr`;
`/cross-review` calls the other CLI's reviewer only when
`[standard].cross_review` is on and that CLI is available, and otherwise
records the skip in its triage report.
Claude Code uses the Task tool with `subagent_type` matching the agent name.
Codex uses the matching `.codex/agents/` custom agents. Do not run steps 1 and
2 in parallel: a fix after the review changes what the docs have to say, and
the sync-docs report names the commit that was reviewed.

### Execution

```
script: run ./scripts/run-checks.sh
  → it produces docs/reports/checks-*.md
  → if ./scripts/run-checks.sh --status does not exit 0: fix what the run names
    and run it again before continuing

reviewer: run /self-review for the current diff against plan <slug>
  → reviewer produces docs/reports/self-review-*.md
  → if CRITICAL findings or a criterion that is not met: stop and fix before
    continuing; after a fix in code, start again from ./scripts/run-checks.sh

doc-maintainer: run /sync-docs against plan <slug>
  → doc-maintainer produces docs/reports/sync-docs-*.md
```

### Fallback

If a subagent fails to execute (tool error, not a review finding), run the corresponding skill inline and note the fallback in the report.

## Implementation slices (/implement) — delegate to implementer

During `/implement` step 6 (implementation), each implementation slice is dispatched
to the `implementer` subagent:

- **Claude Code:** `Task(subagent_type="implementer")`
- **Codex:** `.codex/agents/implementer.toml` custom agent

The orchestrator authors the structured handoff (defined in
`model-routing.md` — "Standard flow delegation (/implement)") and does not write
slice code itself. The handoff must carry: plan path, slice objective,
acceptance criteria, files in scope, exact verification commands (the slice's
command from the plan's `## Implementation outline`), and commit message
format. The implementer returns: changed files, decisions/deviations,
verification evidence, the mechanical self-check result, commit-boundary
evidence, and commit SHA.

**Inline exceptions** (dispatch not required):

- Trivial single-file edits where the handoff cost exceeds the change cost.
- Dispatch failure → inline fallback, noted in the report.

The post-implementation pipeline (`./scripts/run-checks.sh` → `reviewer` →
`doc-maintainer`) is unchanged and remains the quality floor regardless of
whether slices were delegated or implemented inline.

## Spec — always inline

`/spec` runs in the main context because it relies heavily on `AskUserQuestion` for requirement clarification (active back-and-forth with the user) and on `AskUserQuestion` for output selection (issue-only / save spec file as docs PR / save spec file and transition to `/plan`). Subagent execution would cut off the interactive clarification loop. No agent definition exists for this skill.

## Planning — always inline

`/plan` runs in the main context because it relies heavily on `AskUserQuestion` for user interaction (task type selection, objective confirmation, critical-fork resolution during drafting, plan advisory response, the visual review approval gate). Subagent execution would add indirection without benefit. No agent definition exists for this skill.

## Cross-review triage — always inline

`/cross-review` triage runs in the main context (not delegated to a subagent) because triage accuracy depends on implementation context — knowing *why* the code was written that way, what design decisions were made, what the plan's non-goals are, and what the self-review already addressed. A subagent would lack this context and produce unreliable classifications (more false negatives in DISMISSED, more false positives in ACTION_REQUIRED).

The triage step reads existing artifacts (plan, self-review report, checks report) and produces `docs/reports/cross-review-triage-<slug>.md`. No new subagent definition is needed.

## Post-implementation pipeline under Codex

Codex supports subagents and project-scoped custom agents under
`.codex/agents/`. When ralph runs under Codex in the standard flow
(`RALPH_PRIMARY_CLI=codex` or detected at runtime), run
`./scripts/run-checks.sh` as above, then use the matching custom agents
(`reviewer`, `doc-maintainer`) in the canonical order. Each agent writes the
same reports to `docs/reports/` that the Claude Code subagent path produces.
This keeps artifact parity for `/cross-review` triage, the cycle cap, and
`/pr`.

If Codex cannot dispatch a subagent (tool error, missing agent definition, or
environment limitation), run that step inline and note the fallback in the
report. Do not silently skip the phase.

Cap protection: the same pipeline cycle cap applies (the larger of
`[standard].max_pipeline_cycles` and a positive integer `cap` in the task's
`cycle-count.json`; see `post-implementation-pipeline.md`), so a runaway
inline pipeline cannot loop more than `cap` total runs.
