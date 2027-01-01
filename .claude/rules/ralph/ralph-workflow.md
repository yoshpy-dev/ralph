# Ralph workflow

This file is auto-loaded as a project rule; it carries the always-on ralph
workflow guidance formerly in CLAUDE.md.

## Default behavior

- All skills (`/spec`, `/plan`, `/implement`, `/self-review`, `/sync-docs`,
  `/cross-review`, `/pr`, `/audit-harness`, `/org`, `/director`,
  `/drawio-figures`, `/explain`, `/runtime-check`) are auto-invoked. The scaffold
  ships no manual-trigger skill. `/drawio-figures` is only for the figure steps
  of `/plan`, `/spec`, and `/pr`, for the pages a feature org's leader and
  `/director` draw by `/plan`'s `diagrams.md`, and for a figure the user asks
  for in an `/explain` explanation, not for other requests for a diagram.
- Use `/spec` when the request is too vague for `/plan`. `/spec` refines
  abstract ideas through decision-tree questioning with recommended answers,
  codebase exploration, web research, and interactive clarification. Issue-only
  specs use a temporary clean-base worktree and cleanup; saved specs either
  create a docs/spec PR or hand off to `/plan` in the same task worktree. A
  spec that needs a figure shows one, drawn with draw.io, in the final review
  and, when `gh` supports `--attach`, in the docs/spec PR; where draw.io does
  not work, it goes without.
- Use `/plan` before risky, ambiguous, or multi-file work. `/plan` ensures a
  clean-base task worktree before writing plan artifacts, then shows a visual
  review page (diagrams of what will be built, drawn with draw.io, or as inline
  SVG where draw.io does not work) and asks for approval
  (Approve / Needs changes) before `/implement`. Approval is recorded as
  `Status: Approved` plus a digest on the plan's `- Approved:` line.
- `/implement` resumes the task worktree and starts interactive implementation.
  It first checks that digest and asks whether to redo the review or continue
  when the plan is unapproved or changed after approval. Post-impl pipeline
  runs via subagents.
- Autonomous multi-seat execution outside this interactive flow is the org
  runtime's job (`ralph org spawn/send/wait/...`). See the org runtime spec
  shipped with your project and `.claude/rules/ralph/agent-messaging.md`.
- `/director` promotes the current interactive session to the director, the
  one session the human talks to for every feature org: it registers with
  `ralph org director attach`, handles the org inbox, and reports progress.
  A human can instead launch a headless director with
  `ralph org director start` (same skill, ended with `director stop`).
- `/explain` answers how code works and how it came to be that way, by reading
  only, in the language of the question. It changes no file, writes no
  `path:line`, says so when no reason is on record, and draws a figure only
  when the user asks for one.
- `/runtime-check` proposes, once per stack, scripts that start the app and use
  it the way a user does, and builds only what the user picks. In a project that
  has one, a plan that adds a feature (`Type: feat`) has the line
  `- Runtime check: <what to add to the check>` or
  `- Runtime check: none, because <reason>` under `## Test plan`, and passes
  `./scripts/runtime-check.sh check-plan <plan>` before anyone is asked to
  approve it. The leader of a feature org does the same with its plan.
- After `/implement`, the post-implementation pipeline runs
  `./scripts/run-checks.sh`, then subagents (`/self-review` → `/sync-docs`),
  then `/cross-review` (inline, switch-gated), then `/pr`.
- `./scripts/run-checks.sh` runs the static checks and the tests.
  `/self-review` judges the quality of the diff and each acceptance criterion,
  and runs neither. Each produces a separate report.
- The other-model reviews are switch-gated. `/plan`'s plan advisory and
  `/cross-review` ask the other CLI (Claude Code → Codex, Codex → Claude) for
  a second opinion when `[standard].plan_advisory` / `[standard].cross_review`
  in `ralph.toml` is on (default off; read with `ralph config get`) and that
  CLI is available (for `/cross-review`, also when the diff is not empty).
  Otherwise the step is skipped and the skip is recorded (the plan's
  Progress checklist, the cross-review triage report, the PR body's
  Verification); the flow continues.
- The other model's findings are presented to the user for judgment — never
  auto-applied.
- `/pr` creates the pull request (attaching the plan's overview diagram when
  `gh` supports `--attach`, after fixing, in draw.io or inline SVG, the
  diagrams that no longer match the diff), archives the plan, cleans up the
  task worktree/local branch, and completes the hand-off. A task is "done" when
  the PR is created and cleanup has either succeeded or reported recoverable
  state.
- Subagent execution model: in `/implement`, the post-impl pipeline runs
  `./scripts/run-checks.sh` itself and the next two steps via
  `Task(subagent_type=...)` calls (`reviewer`, `doc-maintainer`).
  See `.claude/rules/ralph/subagent-policy.md`.
- Run `./scripts/run-verify.sh` or an equivalent deterministic check before
  claiming success.
- Edit tracked files with the Edit/Write tools (`apply_patch` under Codex),
  not with shell in-place edits (`sed -i`, ad-hoc scripts): the PostToolUse
  hooks, such as the mojibake check, run only on those tools. Scripts a skill
  tells you to run (for example `scripts/sync-skills.sh`) are fine; the rule
  is about rewriting a tracked file's contents in place with shell commands.
- If context is getting crowded, checkpoint progress in the active plan before
  compaction.
- Keep this file small; if a rule grows, move it out.

## Claude Code surfaces

- `.claude/rules/` — conditional rules (also read by Codex)
- `.claude/skills/` — Claude Code skill bodies (mirrored in `.agents/skills/`; regenerate with `scripts/sync-skills.sh`)
- `.claude/agents/` — Claude Code subagent definitions (Codex custom agents live under `.codex/agents/`)
- `.claude/hooks/` — Claude Code runtime hooks (Codex equivalents in
  `.codex/hooks.json`)
