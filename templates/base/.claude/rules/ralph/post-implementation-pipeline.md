# Post-implementation pipeline order

Single source of truth for the post-implementation pipeline (standard flow, `/implement`).

## Canonical order

```
./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review → /pr
```

No step may be skipped. If any step triggers a fix-and-revalidate cycle (e.g., cross-review ACTION_REQUIRED), the **full pipeline** re-runs from `./scripts/run-checks.sh` onwards, except for the record-only fixes below. One more case is shorter: when `/self-review` stopped the pipeline and the fix changed only docs or records, so that `./scripts/run-checks.sh --status` still exits 0, it re-runs from `/self-review`.

`./scripts/run-checks.sh` runs the static checks and the tests, the project's runtime checks (`.ralph/local/test.d/runtime-check-*.sh`) included, and records the commit they ran on. `./scripts/run-checks.sh --status` tells whether that result still holds: a record (a report, an insight event, a plan) or a doc may change after it, and any other change makes it stale. `./scripts/run-checks.sh --pr-gate` tells whether the PR may be made. The header of the script has the details.

`/cross-review` always runs, but it calls the other CLI's reviewer only when `[standard].cross_review` in `ralph.toml` is on (default off; read with `ralph config get`) and that CLI is available. Otherwise it writes a triage report that records the skip (`Reviewer status: skipped (<reason>)`) and hands off to `/pr`, which carries the outcome into the PR body's Verification.

### Exception: fixes confined to this task's pipeline records

A fix skips the full re-run only when all three of these hold:

1. The finding is about the record itself (a report's wording, an insight
   event's value), not about code, scripts, skills, rules, other docs, or the
   plan.
2. The fix commit changes only this task's records: report files directly
   under `docs/reports/` named after the plan slug (`<kind>-<date>-<slug>.md`,
   such as the self-review and sync-docs reports), and
   `docs/insights/events/<date>-<slug>.jsonl`. It does not touch
   `docs/reports/cross-review-triage-<slug>.md`, which holds the cross-review
   classifications and receives the check result below, nor
   `docs/reports/checks-<date>-<slug>.md`, which only `./scripts/run-checks.sh`
   writes: never edit that one by hand, a full re-run writes it anew.
   `docs/reports/templates/` is an input that skills read, so it is never
   covered.
3. The fix changes no verdict and nothing else that `/pr`'s pre-checks read:
   the severities, the verdicts of the acceptance criteria, and the lines
   `- Reviewed commit:`, `- Plan digest:`, and `Merge:` of the self-review
   report, and the line `- Reviewed commit:` and the list under
   `## Changed docs` of the sync-docs report.

To check, commit the triage report first if it is not committed yet, make the
fix a single commit `<commit>`, then:

- `git diff --name-only <commit>^ <commit>` lists only the paths in condition 2.
- `git show --stat <commit>` shows the same files.
- `git diff <commit>^ <commit> -- <report>` for the self-review and sync-docs
  reports changes nothing of condition 3. In a table row, compare the cells: a
  changed evidence cell shows the whole row.

Record the result (the `git show --stat` output and the result for condition 3)
in a separate commit `<record>` that only appends to the triage report
`<triage>` (`docs/reports/cross-review-triage-<slug>.md`):
`git diff --name-only <record>^ <record>` lists only `<triage>`, and the old
`<triage>` is a byte prefix of the new one, so text was added only at the end
and no existing line (an `After triage:` line, a classification) changed or
moved:

```
d=$(mktemp -d); git cat-file -e <record>^:<triage> && git show <record>^:<triage> > "$d/old" && git show <record>:<triage> > "$d/new" \
  && [ -z "$(tail -c1 "$d/old")" ] && head -c "$(wc -c < "$d/old")" "$d/new" | cmp -s - "$d/old"; rc=$?; rm -rf "$d"
```

`rc=0` means an append at the end. `git cat-file -e` requires the triage
report to exist before `<record>` (a record commit that creates it does not
qualify). The `tail -c1` test requires the old file to end with a newline (or
be empty); otherwise an append could extend its last line and still pass the
prefix check.

A diff that shows added lines only is not enough: a line inserted above the
`After triage:` line also shows as added only, and the triage parser reads the
first `After triage:` line. Say in the PR body that the exception was used.
`cycle-count.json` is not incremented. If any condition fails, or `<record>`
is not an append at the end, re-run the full pipeline (see "Re-run after
cross-review ACTION_REQUIRED fix" below).

Only `/cross-review` offers this exception (steps 8 and 9 of
`.claude/skills/cross-review/SKILL.md`). `./scripts/run-checks.sh` and
`/self-review` write their own report for the current run, so they need none.

### CLI execution mode

Both Claude Code and Codex run the same canonical order, but the execution
model differs:

| Step | Claude Code (`/implement`) | Codex |
|------|------------------------|-------|
| `./scripts/run-checks.sh` | the main session runs it, in the background | the main session runs it |
| `/self-review` | `Task(subagent_type="reviewer")` | `.codex/agents/reviewer.toml` custom agent |
| `/sync-docs` | `Task(subagent_type="doc-maintainer")` | `.codex/agents/doc-maintainer.toml` custom agent |
| `/cross-review` | inline; calls `codex exec review` | inline; calls `claude -p` reviewer prompt |
| `/pr` | inline | inline |

Reports go to `docs/reports/` (CLI-neutral path) so the pipeline cycle counter
and PR pre-checks behave identically. The driver detection used by
`/cross-review` is documented in `.claude/skills/cross-review/SKILL.md`.

## Step responsibilities

| Step | Agent | Purpose | Stop condition |
|------|-------|---------|----------------|
| `./scripts/run-checks.sh` | none (a script) | Static checks and tests; changed-language scope by default | `--status` does not exit 0 |
| `/self-review` | `reviewer` | Diff quality + each acceptance criterion, with evidence; no tests/static/doc-drift/broad audit | CRITICAL finding, or a criterion that is `not met` |
| `/sync-docs` | `doc-maintainer` | Find the docs the change left stale and fix them | — |
| `/cross-review` | inline | Cross-model second opinion using pinned plan/worktree state | ACTION_REQUIRED triggers re-run |
| `/pr` | inline | PR creation + plan archival + task worktree/local branch cleanup | `./scripts/run-checks.sh --pr-gate` does not exit 0 |

### Only the static checks, or only the tests

To run only the static checks, run `./scripts/run-static-verify.sh`; to run
only the tests, run `./scripts/run-test.sh`. That is for work in progress:
neither leaves a result, so the pipeline still needs `./scripts/run-checks.sh`.

## Re-run after cross-review ACTION_REQUIRED fix

When fixing cross-review findings, the re-run includes **all** steps:

```
fix → ./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review
```

That holds for a fix in docs too, skills and rules included, although the result of the checks would still count: the PR gate cannot tell such a fix from an edit of `/sync-docs`, so nothing else has it checked and reviewed. The `/sync-docs` step must be included because fixes may change behavior that requires documentation updates.

### Pipeline cycle cap (default 2 total runs)

The post-implementation pipeline is capped at **2 total runs by default**: the initial run plus at most one fix-and-revalidate re-run. After the second run, the pipeline does not automatically regress even if cross-review still reports ACTION_REQUIRED.

The counter is persisted to `.harness/state/standard-pipeline/cycle-count.json`, keyed by the pinned plan path and task worktree state in `.harness/state/standard-pipeline/active-plan.json`. The cap is the larger of `[standard].max_pipeline_cycles` (in `ralph.toml`, default `2`, or in `ralph.local.toml` in the main worktree's root to change it on one machine only) and the `cap` in that `cycle-count.json` when it holds one that is a positive integer; with no such `cap`, the cap is the configured value. When the cap is reached, `/cross-review` drops the "fix" option from Case A/B and offers: (1) raise the cap and re-run, for which `/cross-review` writes `cap` = the current cycle + 1 into this task's `cycle-count.json` and does not increment `cycle`, (2) fix records only (see "Exception: fixes confined to this task's pipeline records"; it stays available at the cap because it does not start a new run), (3) proceed to `/pr` and record remaining findings as known gaps, (4) abort.

Raise the cap only when you consciously accept additional churn; the default is a deliberate "fail fast, hand back to the operator" stance. A raised cap holds for that task only: `/pr` deletes `cycle-count.json` on success, and after an abort the file stays for the resumed task. No environment variable sets the cap: ralph no longer reads `RALPH_STANDARD_MAX_PIPELINE_CYCLES`, and `ralph doctor` warns when it is still set.

See `.claude/rules/ralph/subagent-policy.md` for execution model details.

## Where this order is referenced

If you update this order, update all of these locations:
- `.claude/skills/implement/SKILL.md` (Step 13)
- `.claude/skills/cross-review/SKILL.md` (Case A and Case B re-run)
- `.claude/rules/ralph/subagent-policy.md` (Post-implementation pipeline table)
- `.claude/rules/ralph/ralph-workflow.md` (Default behavior)
- `.codex/AGENTS.override.md` (Codex execution model)
- `docs/quality/definition-of-done.md` (Pipeline order)
- `README.md` (Quick start and Operating loop sections)
- `AGENTS.md` (Primary loop section)
