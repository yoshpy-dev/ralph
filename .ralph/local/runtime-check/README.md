# Runtime check of ralph

`.ralph/local/test.d/runtime-check-cli.sh` builds `ralph` and uses it the way a
user does. `./scripts/run-test.sh` and `./scripts/run-verify.sh` run it with the
tests, here and in CI. To run it alone:

```sh
.ralph/local/test.d/runtime-check-cli.sh
```

How to extend, fix, and prove a check is in
`.claude/skills/runtime-check/SKILL.md`; the recipe for people is
`docs/recipes/runtime-check.md`.

## What it checks

The three features use one new project, one after the other.

| Feature | What it does | It is broken when |
|---|---|---|
| `init` | answers every question of `ralph init` in a terminal | the exit code is not 0, an answer is missing from `ralph.toml`, or `AGENTS.md`, the manifest, a skill, or the picked language pack is missing |
| `upgrade` | adds a line before and after ralph's block in `AGENTS.md`, changes a line in the block, and runs `ralph upgrade` | the exit code is not 0, the block is not as it was, or one of our lines is gone |
| `doctor` | runs `ralph doctor --strict` in that project | the exit code is not 0, or a check named `Scaffold: ...` does not pass |

`doctor` runs on a project that is in order, so this does not show whether
`ralph doctor` finds a broken one. The tests in `internal/cli/` cover that.

## How it starts ralph

`go build ./cmd/ralph` into the temporary directory of the run, then
`ralph version`. When one of them fails, the check ends with exit code 3.

It needs `go`, `git`, and `python3`, and nothing from the network once the
modules of `go.mod` are on the machine.

## How it uses ralph

- `drive-terminal`, a copy of the one in
  `.claude/skills/runtime-check/samples/`, runs `ralph init` in a terminal. It
  waits for a text on the screen before it presses a key. When a question of
  `ralph init` changes, change the steps in `init()`.
- ralph gets a home directory of its own and no variable of the user but `PATH`,
  so it reads no settings of the user. It finds the other tools on `PATH`, so
  some lines of `ralph doctor`, such as the one on herdr, differ between
  machines. None of them decides whether the check passes.
- `claude` and `codex` are two small stand-ins that only print a version. With
  them the result is the same on a machine that has neither, such as the one of
  CI.

## What it keeps, and how it cleans up

- Everything it makes is below one temporary directory, which it removes at the
  end, with every process it started.
- When something is broken, the output of the steps is kept in
  `.harness/state/runtime-check/runtime-check-cli/`, which git ignores. The line
  `evidence:` names it. The next failure replaces it.
- It may take 60 seconds to start and 300 seconds in all.

## Not picked

No other command has a check here: `adopt`, `config`, `eject`, `insights`, `org`,
`pack`, and `status`. Only `init`, `upgrade`, and `doctor` were asked for.
