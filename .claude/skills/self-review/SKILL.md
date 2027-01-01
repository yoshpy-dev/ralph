---
name: self-review
description: Review the committed change against its plan. Covers the quality of the diff (naming, readability, null safety, exception handling, security, and maintainability) and each acceptance criterion, with evidence. Runs no tests or static analysis. Invoke automatically after the slices of /implement are committed and ./scripts/run-checks.sh has passed.
allowed-tools: Read, Grep, Glob, Bash, Write
---
Review the current change against its plan and write a report to `docs/reports/`.

## Review scope — the diff and the acceptance criteria

Judge two things: the quality of the diff, its tests included, and whether the
change meets each acceptance criterion of the plan. `./scripts/run-checks.sh`
has already run the static checks and the tests: read its report, and do not run
them again. Do NOT run tests, static analysis, formatters, linters, type checks,
documentation drift checks, or broad unrelated repo audits. Judge from
`git diff`, searches, and targeted file reads only. Leave stale docs to
`/sync-docs`, but report one if you happen to see it in the diff.

### The diff

Evaluate the diff for:
1. **Naming** — clarity, consistency with surrounding code, grep-ability
2. **Readability** — function length, nesting depth, comment quality
3. **Null safety and defensive checks** — missing guards at boundaries
4. **Exception handling** — swallowed errors, generic catches, missing error paths
5. **Security** — injection risks, XSS, CSRF, unsafe deserialization, path traversal
6. **Maintainability** — tight coupling, hidden side effects, magic numbers

The implementing side (the implementer, or the orchestrator for an inline
slice; `/implement` step 7) checks unnecessary changes, typos and copy-paste
errors, debug leftovers, secrets, and files outside the slice before each
commit. Secrets are also scanned by the static checks' branch secret scan and
CI's secret scan. Do not search for these here, but report one if you happen to
see it in the diff.

### The acceptance criteria

Judge every checkbox under the plan's `## Acceptance criteria`, one at a time.
They are numbered `AC1`, `AC2`, ... from the top, nested ones and those under a
`###` heading included.

- Find the evidence yourself. One of these is enough: the file and line that
  does it, the test that checks it, or a log. A ticked box, a commit message,
  and the implementer's report are claims, not evidence.
- The verdict is `met` or `not met`, and nothing else. One you cannot confirm is
  `not met`. So is one that is met in part. Write in `Evidence` what is missing.
- When a mistake or a gap in the change is the reason, write it into the
  findings table too, with the number of the criterion (`AC2`) in `Finding` and
  the kind of its cause, or `spec-gap` when no other kind names it.
- A criterion that only the pull request can show (its body, its CI) is
  `not met`. Say so in the report: the caller moves it to the plan's
  `## Rollout or rollback notes`, has the plan approved again (`/plan` steps 10
  and 12), and runs this review again.

### The tests

Compare the plan's `## Test plan` with the tests in the diff. A test that the
plan names and the change does not have, and a new behavior that no test checks,
are findings with the kind `test-gap`. A test that was there before and already
covers it counts. Read the tests, do not run them.

## Review method

1. Run `./scripts/run-checks.sh --status`, which runs no check. Unless it exits
   0, stop before you look, and write neither a report nor an event. Return to
   the caller the line it printed, and that `./scripts/run-checks.sh` has to run
   once before the review starts again. When a check failed, the code has to be
   fixed before that.
2. Commit everything before you look: with the checks passed, only reports,
   insight events, and docs can be left in `git status --porcelain`. Leave out a
   file that is not part of this task, and name it in the report.
3. Read the plan (`plan_path` in
   `.harness/state/standard-pipeline/active-plan.json`, else the one plan in
   `docs/plans/active/`), the checks report
   (`docs/reports/checks-<date>-<slug>.md`), and the change
   (`git diff <base branch>...HEAD`).
4. Judge the diff, the tests, then each criterion. Prefer evidence from the diff and
   repository contracts over intuition.
5. Write the report from [template.md](template.md), in the form below. Separate
   blocking issues from follow-up suggestions.
6. If any finding represents deferred work, known shortcuts, or accumulated complexity, append it to `docs/tech-debt/README.md` or create a dedicated file in `docs/tech-debt/`.
7. If there are no findings, say what was checked and what evidence supports that conclusion.

After a fix, review again from step 1: every criterion too, since a fix can
break one that was met. Rewrite the same report to say what holds now, with the
day of this review on the `- Date:` line. Keep its file name on a later day too:
other reports and the plan can name it. Do not add a section for the second
review: it would make two tables of criteria, which the PR gate refuses. Git and
the insight events keep what the first one said.

## The form of the report

`./scripts/run-checks.sh --pr-gate` reads the report before the pull request is
made. It fails for a CRITICAL finding, a criterion that is not `met`, and
anything it cannot read, with the line. The header of `scripts/run-checks.sh`
has the whole form.

- `- Reviewed commit:` is what `git rev-parse HEAD` prints after step 2, not
  `HEAD` or a branch name.
- `- Plan digest:` is what `./scripts/plan-visual.sh digest <plan>` prints.
- `Severity` is `CRITICAL`, `HIGH`, `MEDIUM`, or `LOW`, with nothing added. A
  number such as `F-1` goes into `Finding`.
- Take the `Kind` from the list "Finding kinds" in `docs/insights/README.md`
  first, so that the same mistake always gets the same word. When two fit, take
  the one that names the cause.
- The findings table holds what is still open. A finding that was fixed leaves
  the table and is told in words under `## Fixed findings`, with the SHA of the
  commit that fixed it. With no open finding, keep the table with no rows.
- The criteria table has one row for each criterion:
  `| AC1 | met | <file and line, test, or log> |`.
- Write a `|` inside a cell as `\|`.

## Output

- `docs/reports/self-review-<date>-<slug>.md`: the day of the first review in
  UTC, as in the report of the checks, and the slug of the plan's file name.
  Step 2 of the next review commits it with its event, or `/implement` step 13.c
  when no other review follows
- findings with a severity and a kind
- a verdict with evidence for each acceptance criterion
- merge or no-merge recommendation: no merge with a CRITICAL finding or a
  criterion that is `not met`
- tech-debt entries in `docs/tech-debt/` if deferred work was identified

## Insight event (best-effort)

After writing the report, append one insight event (errors are non-fatal):
```
./scripts/insights-append.sh --slug <slug> --flow standard --phase self_review \
  --verdict <pass|fail> --critical <N> --high <N> --medium <N> --low <N> \
  --kind <kind>=<N> --cycle auto --source skill || true
```
Use `--verdict fail` when the report has a CRITICAL finding or a criterion that is `not met`, else `--verdict pass`. Take the counts from the findings table, with one `--kind` for each kind in it (`--kind error-handling=2 --kind naming=1`), and none when the table has no rows. `--cycle auto` reads the pipeline cycle from `.harness/state/standard-pipeline/` and falls back to 1.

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
