---
name: sync-docs
description: Find the docs that a change left stale, fix them, and write a report. Searches the docs for each behavior, command, flag, setting, path, and name that the change added, altered, or removed. Also covers harness-internal consistency after skill, hook, rule, or script changes. Edits docs only. Invoked after /self-review and before /cross-review as the doc-maintainer agent; inline execution is only a dispatch-failure fallback.
allowed-tools: Read, Grep, Glob, Write, Edit, Bash
---
Find the docs that the change left stale, fix them, and write a report to `docs/reports/`. Write the report even when no doc needed a fix.

The caller can set limits, such as the files you may edit, files to leave alone, or no insight event. Where they differ from this skill, the caller's limits win. A stale doc that a limit keeps you from editing goes into the report, under the heading the caller names, else under `## Left as they are`.

## Edit docs only

The checks and the review of this change are done. Their results still hold after an edit of a doc, but not after an edit of code. These files are docs:

- everything in the root's `docs/`, and `*.md` in a `docs/` further down
- `*.md` in the root
- `README.md`, `AGENTS.md`, and `CLAUDE.md` in any directory
- `*.md` anywhere under `.claude/`, `.agents/`, `.codex/`, `.ralph/`, or `.github/`

Every other file counts as code: a script and the comments in it, a help text, a settings file, and a `*.md` in any other place, because a program can embed it. When you find one of them stale, do not fix it. Write it under `## Stale, but not a doc` in the report, and tell the caller. With a fix, the work would start again from `./scripts/run-checks.sh`, so the caller decides.

Write in a doc what the code does. When the code does not do what the plan says, report that under `## Stale, but not a doc` too, and do not write the plan's words into a doc as if they were true.

In the plan, change only ticked boxes and `## Progress checklist`. Any other edit changes the plan's digest, and the PR gate fails.

## Find the stale docs

1. Run `./scripts/run-checks.sh --status`, which runs no check, and note whether it exits 0.
2. Read the change (`git diff <base branch>...HEAD`). List every behavior, command, flag, settings key, default, path, and name that it added, altered, or removed. For a name that is gone or was changed, list the old name too. Pass over the records in the change: reports, insight events, and the plan.
3. Search the docs for each item on the list, one at a time. This command leaves out the records of earlier work, which stay as they were written, like the old entries of a changelog:
   ```
   git grep -n -F -e '<word>' -- '*.md' docs \
     ':(exclude,glob)docs/reports/[a-z]*.md' ':(exclude)docs/evidence' \
     ':(exclude)docs/insights/events' ':(exclude)docs/plans/archive'
   ```
   - Search for a short word. A longer phrase can be broken across two lines.
   - For a behavior that has no name, search for the words the docs use for it, in each language they are written in.
   - For a name that is gone, also search the whole repository (`git grep -n -F -e '<old name>'`), to find stale code to report.
4. Read each place the search found, with the text around it. Fix it, or write down why it can stay.
5. Check whether the behavior changes are reflected in docs, contracts, and rules. A new behavior that no doc mentions is drift too, and the search does not show it.
6. Go through the two lists below.
7. When a doc has copies that have to stay equal, change every copy. After an edit of a skill, run `./scripts/check-skill-sync.sh`.
8. When step 1 exited 0, run `./scripts/run-checks.sh --status` again. If it now says that files that are neither records nor docs changed, undo your edits of such files and report them instead. It names only one of them, so repeat this until it exits 0 or gives another reason. Tell the caller about another reason, and about a step 1 that did not exit 0: the checks have to run. Do not run the static checks or the tests yourself: the pull request's CI runs them with the edited docs.

## Product-level sync

Update, as needed:
- active plan progress
- `README.md`
- `AGENTS.md`
- `CLAUDE.md`
- `.claude/rules/`
- `docs/quality/`
- `docs/reports/` links or references

Keep `AGENTS.md` short and stable. If a new rule is path- or topic-specific, put it in `.claude/rules/` instead.

## Harness-internal sync

When skills, hooks, rules, scripts, or language packs changed, also check the list below. What is wrong in code (`.claude/settings.json`, a script) goes into the report, like any other stale code:

- **Skills added/removed/renamed**: Does `AGENTS.md` Repo map still reflect the skill set? Does `README.md` list the current operating loop?
- **Hooks added/removed**: Does `.claude/settings.json` reference the correct hook scripts? Are removed hooks cleaned out?
- **Rules added/removed**: Does `.claude/rules/` match the languages and topics actually in the project? Are `paths:` globs still accurate?
- **Language packs added/removed**: Does `scripts/detect-languages.sh` detect the language? Is there a matching `.claude/rules/ralph/<lang>.md`? Does `packs/languages/<lang>/verify.sh` run a real verifier (not the placeholder)?
- **Scripts added/removed**: Does `README.md` Quick Start still reference valid scripts? Does `docs/architecture/repo-map.md` list the current scripts?
- **Quality gates changed**: Does `docs/quality/definition-of-done.md` match the actual completion workflow in `/implement`? Does `docs/quality/quality-gates.md` list verifiers that actually exist?
- **PR skill consistency**: Does `/pr` SKILL.md pre-checks align with the reports of `./scripts/run-checks.sh` and `/self-review`? Does the PR template match the current plan template fields? Does `AGENTS.md` primary loop include the PR step?

## Report

Write `docs/reports/sync-docs-<date>-<slug>.md` from [template.md](template.md), with today's date in UTC, as in the report of the checks, and the slug of the plan's file name.

- `- Reviewed commit:` is the one in the self-review report. When there is no such report, do not stop: write `none` with the reason, and list the docs that this run changed.
- `## Searched words` has a row for every item of step 2, with all the words you searched for it and what came of the search.
- `## Changed docs` has every doc you changed, one path per line from the root, as `git diff --name-only` prints it, with each copy and each new file on its own line. Leave out records: this report, the insight event, and the plan. With no edit, write `none`.
- List only your own edits. `/pr` compares this list with the docs that changed after the review, to find a change that nobody reviewed. If you paste in a doc that someone else changed, `/pr` cannot find it.
- `## Left as they are` has the places that are about something the change touched and can stay, with the reason. One row can cover several places with the same reason. A place that only shares a common word with the change needs no row.
- `## Stale, but not a doc` has what you found stale in code, with the file and line.

When this skill runs again for the same plan, rewrite the same report, with the day of this run on the `- Date:` line, and keep its file name on a later day too. Search again and write every section anew, but keep the docs of the earlier run in `## Changed docs` when both runs have the same commit as `Reviewed commit`. After a new review, or with `none`, list only the docs of this run.

Do not commit. The caller commits the edited docs, the report, and the insight event before `/cross-review`, which reads only commits.

End your answer to the caller with the number of things you did not fix, also when it is 0: the rows under `## Stale, but not a doc`, and the stale docs that the caller's limits kept you from editing.

## Insight event (best-effort)

After the report is written, append one insight event (errors are non-fatal):
```
./scripts/insights-append.sh --slug <slug> --flow standard --phase sync_docs \
  --verdict pass --cycle auto --source skill || true
```
`/sync-docs` has no stop condition, so the verdict is always `pass`. `--cycle auto` reads the pipeline cycle from `.harness/state/standard-pipeline/` and falls back to 1.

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
