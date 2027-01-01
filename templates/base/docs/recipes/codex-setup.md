# Codex setup recipe

Operate ralph from OpenAI Codex in a project that was scaffolded with
`ralph init`. Both Claude Code and Codex are first-class drivers — pick the
one you prefer and the standard flow is identical.

## Prerequisites

- Codex **>= 0.128.0** on `$PATH` (`codex --version`).
- A project that has been initialized with a recent `ralph` (`ralph init` or
  `ralph upgrade` produces `.codex/` and `.agents/skills/`).
- Ralph CLI for `ralph doctor` (optional but recommended).

## One-time setup

```sh
cd <project>
codex trust .                  # required: only then are .codex/config.toml
                               # and .codex/hooks.json actually loaded
ralph doctor                   # confirms Claude Code or Codex is usable
                               # (either one passes unless ralph.toml
                               # requires one), hooks=true,
                               # hooks.json dispatcher wiring
```

`ralph doctor` warns if the project is unwritten / untrusted, if
`[features] hooks` is explicitly `false` or set to a non-boolean value
(an absent key is left to Codex's own undocumented default), or if
`.codex/hooks.json` is missing,
invalid, or not routed through the dispatcher. Codex hooks separately
require a one-time approval inside an interactive `codex` session
(`codex exec` silently skips an unapproved hook). When `codex` is in
`[org].driver_pool`, doctor's `Codex hook trust` check looks up the approval
key of each hook in codex's user config and warns when one is missing or
the hook is turned off; it does not compare the hash, so a hook edited
since its approval still passes. See `.codex/README.md`'s Hooks section for
the full trust UX. Resolve every doctor warning before relying on
hook-driven safety, except one: on a machine that has only Codex, the
`Claude Code CLI` line is a `warn` and doctor still passes. It only means the
plan advisory and cross-review steps that call claude will not run. This holds
while `require_claude_cli` in `ralph.toml` is `false`, which is what
`ralph init --yes` writes. The interactive `ralph init` sets it to `true` when
you chose Claude Code or both, and `require_codex_cli` to `true` when you
chose Codex or both; doctor then fails when a required CLI is not usable. Set
the key back to `false` to use the project on a Codex-only machine.

## Daily flow

Inside a `codex` session, kick off the standard flow with skill mentions:

```
$spec       # optional; uses an isolated spec worktree for issue/spec outputs
$plan       # ensures a clean-base task worktree, creates docs/plans/active/<date>-<slug>.md, shows a visual review page, asks for approval
$implement  # resumes the task worktree, implements, runs the post-impl pipeline, then hands off to PR
```

`$plan` asks for approval with numbered options (reply with a digit). If Codex
cannot read the page screenshot, the self-check of the page is skipped and noted
in the plan's `## Visual review` section.

draw.io aborts inside the Codex sandbox (exit code 134 in the ralph
repository's probe), so there `$plan` draws the figures of its page as inline
SVG, and `$spec` leaves its figure out and says why.

`$runtime-check` proposes scripts that start the app and use it, with numbered
options too. It notes your answer in the git directory of the clone. The
sandbox may refuse that write; the script then says so, and Codex asks you to
run the command outside the sandbox. See [runtime-check.md](runtime-check.md).

After `$implement` completes implementation, the standard pipeline runs
`./scripts/run-checks.sh` (the static checks and the tests), then
`self-review → sync-docs` through Codex custom agents,
then runs `$cross-review` and `$pr` inline. Invoke individual phase skills
manually only when recovering from a failed or interrupted run.

Important: do **not** type `/spec`, `/plan`, etc. `/plan`, `/review`, and
`/status` are Codex built-in slash commands — leading-slash invocation will
trigger the wrong handler. Use `$skill-name` mention syntax or pick from the
`/skills` menu.

## Cross-review pairing

Codex-driven flow uses Claude as the cross-reviewer when
`[standard].cross_review` in `ralph.toml` is on (default off), `claude` is
available, and the diff is not empty; otherwise `$cross-review` records the
skip in its triage report. `$plan`'s plan advisory pairs the same way under
`[standard].plan_advisory`, with no diff condition.

1. `$cross-review` takes the CLI running it, codex, as the driver
   (`RALPH_PRIMARY_CLI` overrides it; `.codex/AGENTS.override.md` tells
   Codex to set `RALPH_PRIMARY_CLI=codex`).
2. The skill calls `claude -p` with an adversarial reviewer prompt and feeds
   the diff between the local base branch (`git diff <base>...HEAD`) and
   `HEAD`.
3. Findings are triaged in the same Codex session and written to
   `docs/reports/cross-review-triage-<slug>.md`. The triage report header
   carries `Driver: codex  Reviewer: claude` so the artifact is
   self-describing.

A Claude Code-driven flow asks Codex the same way (driver claude, reviewer
codex), with no variable to set.

## Subagents

Codex supports subagents and project-scoped custom agents under
`.codex/agents/`. The standard ralph post-implementation pipeline uses those
agents by default, after `./scripts/run-checks.sh`: `reviewer` → `doc-maintainer`.
Keep that order so phase boundaries, report writes, and the cycle cap stay
predictable.

If Codex cannot dispatch a subagent, run that step inline and record the
fallback in the report. The cycle cap (`[standard].max_pipeline_cycles` in
`ralph.toml`, or a larger `cap` that `$cross-review` wrote into the task's
`.harness/state/standard-pipeline/cycle-count.json`) still applies, so a
fix-and-revalidate run cannot exceed two passes by default.

## Running `codex exec` from an agent's Bash tool

`/plan`'s plan advisory and `/cross-review`, when codex is the reviewer, both
call `codex exec` from a Bash tool, not an interactive session. Close stdin
with `</dev/null` so codex never blocks on "Reading additional input from
stdin...". Run `command codex` (not a bare `codex`) so a shell alias that
injects its own `-m` cannot collide with the explicit one below (codex
rejects a duplicated flag). Pass an explicit `-m` and `-c
model_reasoning_effort=` with the values of `[reviewer].codex_model` and
`[reviewer].codex_effort` in `ralph.toml` (read with `ralph_setting` of
`scripts/ralph-config.sh`) so the call does not depend on
`.codex/config.toml`'s project-level model. Run the
commands both calls execute in a read-only sandbox, which blocks file
writes and, by default, network access: the advisory passes
`--sandbox read-only`, and the reviewer passes `-c sandbox_mode=read-only`
because `codex exec review` has no `--sandbox` flag. Without it the
reviewer inherits `.codex/config.toml`'s
`sandbox_mode = "danger-full-access"`, and `codex exec` never asks for
approval, so an instruction hidden in the diff under review could run any
command. Keep every `-c` before `exec`: on codex-cli 0.154.0 a `-c` placed
after `exec` makes codex discard all the `-c` options given before it (the
sandbox and the reasoning effort included). Both calls also pass
`--ignore-rules`, so an `allow` rule in a user or project execpolicy
`.rules` file cannot run a matching command outside the sandbox. Neither
flag covers MCP servers from the user-level config, which still start
and whose tools run outside the sandbox, and the sandbox does not stop
reads, so the reviewer can still read files outside the repository.
Write the final answer with `-o <file>` (or `--output-last-message`)
instead of parsing the log, after `rm -f`-ing that file first so
"non-empty" means "written by this run". Run long calls in the background
with a watchdog (a `sleep 1200 && kill` in the same background shell) so a
hang becomes a normal non-zero exit instead of an unbounded wait — only
exit 0 plus a fresh, non-empty `-o` file count as complete, otherwise the
call is incomplete, never "no findings".

## Drift safety

`scripts/check-skill-sync.sh` compares `.claude/skills/<name>/SKILL.md` and
`.agents/skills/<name>/SKILL.md` on six axes: inventory, body,
frontmatter `name`, frontmatter `description`, implicit-invocation
policy (`disable-model-invocation` ⇔ `policy.allow_implicit_invocation`),
and `prompts/` directory parity (every file must exist on both sides and
be byte-identical).
CI fails on drift, so always edit both sides whenever you touch a skill.

## Recovery from a half-applied upgrade

`ralph upgrade` represents the `codex-review` → `cross-review` rename as an
`add` plus a `remove`. If a run is interrupted between the two:

1. Re-run `ralph upgrade` — it is idempotent and will finish the rename.
2. Run `git status` to confirm both `cross-review/` is present and any leftover
   `codex-review/` residue is gone.
3. Run `./scripts/check-skill-sync.sh`. A clean run prints
   `[ok] check-skill-sync: N skill(s) in lock-step`.

If `ralph upgrade` is unavailable or refuses to converge, restore from a
pre-upgrade commit (`git restore --source=<sha> -- .claude .codex .agents`)
and retry once you can run the upgrade end-to-end.

## If `.codex/config.toml` changes on its own

Symptom: `ralph-worktree.sh ensure` (via `/plan`, `/spec`) or
`validate-clean-base` stops with an "uncommitted changes" error, and
`.codex/config.toml` has lost some or all of its comment/blank lines and/or
gained a trailing `[shell_environment_policy]` table it did not have
before, with at least one comment/blank line actually dropped or at least
one policy table actually appended, and every other line otherwise
byte-for-byte identical to the tracked version. `ralph-worktree.sh`
recognizes exactly that shape and explains it directly in the error
message with recovery commands. Anything else — a changed or added
comment, re-indentation, a line-ending change, an appended table that is
not `shell_environment_policy`, a comment appended after one, a mode-only
change, a trailing newline added or removed with nothing else changed, or
only blank/whitespace-only lines appended — is reported as an ordinary
uncommitted change instead (the generic "has uncommitted changes"
message), same as any other kind of dirty state.

Check the diff before doing anything else:

```sh
git diff -- .codex/config.toml
```

If the diff is only the known rewrite, restore the tracked version:

```sh
git checkout -- .codex/config.toml
git status --porcelain   # should print nothing
```

(When developing ralph itself — not a scaffolded project — you can also
confirm parity with `cmp .codex/config.toml templates/base/.codex/config.toml`.)

Cause: not yet identified. Ruled out: the Claude Code `openai-codex` and
`everything-claude-code` plugins (neither writes to the *project's*
`.codex/config.toml`; `everything-claude-code` does insert/append
non-MCP base settings — the `[features]`, `[profiles.*]`, and `[agents.*]`
tables plus root-level keys — into the user-level config, never a
`shell_environment_policy` table, but that is a different file from the
project's), ralph's own Go code (only reads
`.codex/config.toml`), and `codex features enable ...` (one of codex's
config-writing subcommands, not all of them): in an isolated probe it
writes the user-level config regardless of whether the project is marked
trusted, and never touches the project one. Remaining candidates: an
interactive codex TUI dialog (project trust, hook trust, model migration),
the Codex desktop app or IDE extension, or config migration on a codex
version update.
See `docs/evidence/codex-config-rewrite-2026-09-30.md` for the
full write-up and what evidence to capture if it happens again.

## See also

- [codex-seat-permissions.md](codex-seat-permissions.md) — verify codex seat
  permission modes (autonomous / edits) on this machine; if they do not pass,
  set `[org.permissions].codex_verified` (default `true`) to `false`.
