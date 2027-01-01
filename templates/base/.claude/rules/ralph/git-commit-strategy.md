# Git Commit Strategy

Single source of truth for when and how to commit in all flows.

## Validation Gate (Standard Flow — /implement)

Commit after each slice passes verification, not at the end:

1. Implement a slice (one or more acceptance criteria)
2. Run the slice's verification command from the plan: the narrowest check
   that covers the files the slice touches (see `## Implementation outline`
   in the plan template, `docs/plans/templates/feature-plan.md`). The full
   static and test checks run later, in `./scripts/run-checks.sh`
3. If verification passes → stage and commit with conventional format
4. If verification fails → fix before committing
5. Repeat for the next slice

This produces a clean history of individually verified changes.

Delegated slices (/implement step 6, `implementer` subagent) follow the same
one-commit-per-slice boundary, but the implementer runs the verification and
owns the commit; the orchestrator adjudicates the returned report instead of
re-staging or re-committing (see `.claude/skills/implement/SKILL.md` step 7).

## Org Runtime Commits

Org runtime seats commit the same way as the standard flow above: implement,
verify, commit with conventional format, and do not leave uncommitted changes
between steps. There is no separate iteration-commit mechanism — a seat's
work is recorded in the org saga manifest (`.harness/state/org/manifest.jsonl`)
and receipts alongside its git commits, not in a `progress.log`.

ralph turns off the end-of-session and pre-compaction WIP commits below in
every herdr pane it creates (org seats, leaders included, and a herdr
headless director) and in the launch script of a director started with
`[org.director].launch_cmd` (see there), so changes a seat leaves
uncommitted stay uncommitted until a seat commits them.

## End-of-Session / Pre-Compaction WIP Commits

When a session ends or context compaction occurs on a feature branch:

- Automatically commit uncommitted changes with `wip:` prefix
- Only on feature branches (never on main/master)
- Message format: `wip: checkpoint before <reason>`
- These are safe to squash later
- Skipped when `RALPH_WIP_CHECKPOINT` is exactly `off`: the hook still
  writes its summary (`.harness/state/session-end.md` or
  `.harness/state/precompact-checkpoint.md`) and, when there are uncommitted
  changes, notes `- WIP commit: skipped (RALPH_WIP_CHECKPOINT=off)` in it,
  but runs no `git add` or `git commit`. Any other value (`on`, `OFF`,
  empty) or none commits as above
- ralph sets `RALPH_WIP_CHECKPOINT=off` in every herdr pane it creates (org
  seats, leaders included, and a herdr headless director) and in the launch
  script of a director started with `[org.director].launch_cmd`, so a seat's
  session does not commit a feature org's uncommitted work in the worktree
  the seats share. ralph checks `--env` for each subcommand that makes a
  pane (`workspace create`, `pane split`, `tab create`); a herdr whose
  subcommand has no `--env` creates that pane without it, and ralph warns
  on stderr, naming the subcommand. Either way, a feature org's
  leader looks for `wip:` commits on its branch after its reviewer's gate
  passes and again before it pushes, and raises a BLOCKED instead when it
  finds one (steps 12 and 14 of its role prompt)

## Safety Bracket (Guidance)

Before risky or hard-to-reverse operations:

- Large refactors spanning many files
- Dependency upgrades
- Schema migrations
- Configuration changes affecting multiple systems

Create a checkpoint commit first: `chore: checkpoint before <operation>`.
This is guidance, not enforced by tooling.

## Safe Quoting for Commit Messages

Shell command substitution inside double-quoted `git commit -m "..."` can leak secrets. For example, backticks or `$(...)` inside double quotes are interpreted by the shell, potentially expanding environment variables (API keys, tokens) into the commit message.

**Background:** In the Apache httpd incident, a commit message containing `` `set` `` inside double quotes caused all environment variables to be expanded and published in the commit history.

**Rules:**

- **Multiline messages:** Always use HEREDOC with single-quoted delimiter:
  ```sh
  git commit -m "$(cat <<'EOF'
  feat: add feature

  Details here with `backticks` safely preserved.
  EOF
  )"
  ```
- **Single-line messages:** Prefer single quotes: `git commit -m 'fix: description'`
- **Run the commit as its own command:** `pre_bash_guard.sh` denies the HEREDOC form when the same Bash call also runs a command that is neither `git` nor a read-only one such as `echo` or `grep` (`make test && git commit -m "$(cat <<'EOF' ...`); after such a command use `git commit -F <file>`
- **Never:** Place backticks or `$(...)` inside double-quoted `-m "..."` arguments
- **Enforcement:** `pre_bash_guard.sh` blocks dangerous patterns at command time; `commit-msg-guard.sh` scans for leaked secrets at commit time

## Commit Format

Follow Conventional Commits (see `git-workflow.md`):

```
<type>: <description>

<optional body>
```

Types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`, `ci`, `wip`

The `wip` type is reserved for automated checkpoints only.
