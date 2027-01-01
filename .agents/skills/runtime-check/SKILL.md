---
name: runtime-check
description: Propose, build, fix, and run runtime checks, the scripts that start this project's app and use it the way a user does, for the features the user picks. Use it when a "Runtime check" line at the start of the session says that nothing was proposed yet for a stack, when /plan adds a new kind of app to the project, when an approved plan has a slice that builds or extends one, when a runtime check fails, or when the user asks to make, extend, fix, or run a check that starts the app, such as "test that the app really works", "add E2E tests", "動作の確認を作って", or "アプリを起動して確かめるテストを足して", or names this skill. Do not use it for unit tests, for static checks, or to look at a screen once.
---
A runtime check starts the app and uses it the way a user does. It is a script in
`.ralph/local/test.d/`, so `./scripts/run-test.sh`, `ralph org gate`, and CI run
it with the tests, and stop when it fails.

`./scripts/runtime-check.sh` keeps the record: what was proposed, what the user
answered, and what was built. `--help` explains its commands. Its names, such as
`web:next`, are `<kind>:<framework>`.

## Rules

- **Build only what the user picked.** When they picked nothing, leave only the
  record of that answer.
- **Propose once, and do not press.** Give the reason for each feature, and take
  "no" as the answer.
- **Ask for everything at once.** New dependencies and changes to CI belong to the
  proposal. When you need another one later, ask again before you add it.
- **Only a repeatable script decides.** Letting a model or random input explore the
  app is for finding bugs, and never decides whether a check passes. Turn a bug
  found that way into a feature of a check that reproduces it.
- **No user, no proposal.** In a run that does not talk with a user (an org seat, a
  review, `claude -p`, `codex exec`), propose nothing, and run neither `proposed` nor
  `answer`. Building what an approved plan contains is no proposal.

## Which part to read

| Situation | Part |
|-----------|------|
| A stack has no answer yet, or the user asks for a check | [Propose](#propose) |
| An approved plan contains a check, or a feature for one | [Build](#build) |
| A check failed | [Fix](#fix) |
| The user wants to see it run | run `./.ralph/local/test.d/runtime-check-<kind>.sh`, then [Fix](#fix) if it fails |

## Propose

1. Run `./scripts/runtime-check.sh status`. Propose for the names in `unanswered`
   that are not in `proposed`; in `/plan`, also for the app that the plan adds; when
   the user asked for a check, for all they mean, whatever was answered before. The
   table `KNOWN_STACK` in the script has every name. An app that is not in it has
   none: leave out the commands below that take one. `check-plan` does not see the
   check of such an app, so write the `- Runtime check:` line into each later plan
   for a feature without being asked.
2. Read the code (screens, routes, commands, the README) and pick at most five
   features: what the app is for, and what hurts when it breaks. Give each a name of
   `a-z`, `0-9`, and `-`.
3. Work out one table with a row per feature, numbered from 1: the number, the
   feature, why it is worth a check, the tool ([Tools](#tools)), new dependencies, the
   change to CI, and about how much longer each test run takes. Have it ready, but do
   not write it to the user yet.
4. Run `./scripts/runtime-check.sh proposed <name>...` with every name you propose
   for. Make it the last command before the proposal: your turn ends with the
   proposal, and a note left for later is lost when the user does not answer. Until
   they answer, the body of each PR says that they have not.
5. End your turn with the proposal, as one message in this order: the full answer to
   what the user asked for, when that was something else (in `/plan`, that the plan
   goes on once they have answered); the whole table; and the question which rows to
   build. The number of a row is the choice, and 0 is always "build nothing"; say so.
   Write no second list of choices with numbers of its own, and give no number to a
   choice such as "all of them": the user says that in words. Then wait for the
   numbers. The user may see only this message, and nothing that you thought or wrote
   before a command, so never point to an answer or a table "above". Do not use
   `AskUserQuestion` for it, in Claude Code or in the middle of `/plan` either: its
   open question may hide what you wrote before it, and holds the user up until they
   answer.
6. Record the answer, for every name you proposed for. When a number is neither 0 nor
   a row of the table, or you cannot tell which rows they mean, ask again before you
   record anything.
   - They want nothing: `./scripts/runtime-check.sh answer <name>... none`. Tell them
     that this clone does not ask again, and that the answer reaches the repository,
     and so the team, with the PR of the next plan (in `/plan`, of this one, which
     runs `save` in its step 6). Whoever wants it there now runs
     `./scripts/runtime-check.sh save` on a branch and commits the file it names.
   - They picked some: `./scripts/runtime-check.sh answer <name>... chosen` for those
     with a picked feature, and `./scripts/runtime-check.sh answer <name>... none` for
     the others. Then `/plan` with exactly the picked features, or, when `/plan` led
     here, its plan with slices for them. Build them when the plan is approved.

## Tools

| Kind | Use it with | Samples |
|------|-------------|---------|
| `web` | a browser, through Playwright (`@playwright/test`) | `server.sh`, `playwright-config`, `playwright-feature` |
| `api` | real HTTP requests, with curl | `server.sh` |
| `cli` | the built program; one that asks questions or draws the whole screen in a pseudo-terminal | `cli.sh`, `drive-terminal` |
| `app` | read the code, and take one of the three above | |
| a library | nothing: it has no app to start, and its tests already use it | |

The samples are in `samples/`, next to this file. Use what the project already has
instead when it does the same.

## Build

Work in the task worktree of the approved plan. For one more feature of a check that
exists, start at step 2.

1. Copy the script to `.ralph/local/test.d/runtime-check-<kind>.sh`, make it
   executable, and copy its other files to `.ralph/local/runtime-check/`, each under
   the name that its first lines give (`drive-terminal` keeps its own), and never
   under one with `.spec` or `.test`: the project's own test runner would run it.
2. Write the part "yours" of the script: how the app starts, one step per feature,
   and what to keep when one fails. Its comments say what a step has to keep to. The
   frame holds the time limits (60 seconds to start, 300 in all), the four ways to
   end, and the clean-up; change only the limits.
3. Finish the files of the check before you prove them: a proof counts only for the
   files as they were. Then see each feature fail once. Commit, break the app in the
   smallest way that hurts only this feature, and run
   `./scripts/runtime-check.sh prove <script> <feature>`. Undo the break, and look at
   `git diff`: nothing of it may be left. To keep the worktree untouched, break the
   app in another clone that has the same check, and pass `--in <clone>`.
4. With the app whole again, run `./scripts/run-test.sh`. It has to pass and to show
   the lines of the check.
5. Run `./scripts/runtime-check.sh built <name> <script> <feature>...`. It refuses a
   feature without a proof.
6. Write `.ralph/local/runtime-check/README.md`: how the check starts the app, uses
   it, keeps evidence, and cleans up; the features it checks; and the ones that were
   proposed and not picked.
7. Make the change to CI the user agreed to, such as installing the browser before
   the step that runs the tests.
8. Commit all of it, the record `.ralph/local/runtime-check/answers` included.

## Fix

The `runtime-check:` lines other than `ok:` say what happened. The lines before each show
the end of the logs, and `evidence:` names the directory with the rest.

| Line | What it means | What to do |
|------|---------------|------------|
| `app did not start: ...` | No feature was checked | Read the log that the output names, and start the app by hand the way the script does. Fix the app, or the start step when the way to start it has changed |
| `broken: <feature>: ...` | The app runs, and this feature did something else than expected | Use the feature by hand. When the app is wrong, fix the app. When the feature was changed on purpose, change the check, and prove it again |
| `cannot run: ...` | A tool is missing here, and nothing was checked | Install what the line names. In CI, add it to the workflow; ask first when the user did not agree to that yet |
| `... still not done at the time limit ...` | The app, or a step, waits for something that does not come | Find out what it waits for. Raise a limit only when the work really takes longer |

Do not loosen an expectation, skip a feature, or run it again until it passes. When a
check passes only sometimes, look for a wait of a fixed time, which has to become a
wait for an answer or a text, and for something two runs share, such as a port or a
file.

## CLI execution modes

This skill runs under both Claude Code and Codex. The execution mode follows
the conventions in AGENTS.md and `.codex/AGENTS.override.md`.

| Aspect | Claude Code | Codex |
|--------|-------------|-------|
| Skill invocation | `/skill-name` slash command | `$skill-name` mention or the `/skills` menu (avoid the `/skill-name` form — it collides with built-ins) |
| Skill body path | `.claude/skills/<name>/SKILL.md` | `.agents/skills/<name>/SKILL.md` |
| Structured prompts | The row numbers of the table, and 0 for "build nothing", in the message that ends the turn, not `AskUserQuestion` | The row numbers of the table, and 0 for "build nothing", in the message that ends the turn |
| Recording an answer | `./scripts/runtime-check.sh` writes into the git directory | The sandbox may refuse that; the script then says so, and you ask to run it outside the sandbox |

The drift check (`./scripts/check-skill-sync.sh`) cross-checks both bodies and
invocation metadata — editing only one side will fail CI.
