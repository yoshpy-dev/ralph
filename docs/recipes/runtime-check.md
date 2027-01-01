# Runtime checks: starting the app and using it

A runtime check is a script that starts your app, uses it the way a user does,
and fails when a feature you care about does not work. It runs with the tests.
ralph does not ship one: the `runtime-check` skill proposes it once, and builds
only the features you pick. Having none is normal.

## The proposal

Once ralph can read from the project's manifests (`package.json`, `go.mod`,
`pyproject.toml`, `requirements*.txt`, `Cargo.toml`) what kind of app it is,
the agent proposes a check: at most five features, why each is worth it, the
tool, new dependencies, the change to CI, and how much longer each test run
takes. It proposes again only when another kind of app or another framework
comes in, such as a CLI next to a web app. An empty project or a library gets
no proposal.

The proposal comes at one of these times:

- after your first request in a session, because of a line that the
  SessionStart hook gives the agent
- in `/plan`, when the project, or what you plan, has an app for which nothing
  was proposed yet
- after `/pr` has created a pull request

To get one at any time, also for an app that ralph does not recognize, name the
skill: `/runtime-check` in Claude Code, `$runtime-check` in Codex.

| You answer | What happens |
|------------|--------------|
| some of the features | `/plan` plans exactly those, and they are built once you approve the plan |
| build nothing | Only the answer is kept. This clone does not ask again. The `/plan` under way, or else the next one, writes the answer into its branch, and the team has it once that PR is merged |
| nothing yet | The body of each PR says `未整備` (not set up) until you answer |

`./scripts/runtime-check.sh status` shows where things stand, and `--help`
explains the other commands. When you said "build nothing" and change your mind,
name the skill.

## What a check consists of

| Path | Content |
|------|---------|
| `.ralph/local/test.d/runtime-check-<kind>.sh` | the check; `<kind>` is `web`, `api`, `cli`, or `app` |
| `.ralph/local/runtime-check/README.md` | how it starts and uses the app, and which features you picked and did not pick |
| `.ralph/local/runtime-check/answers` | the record of the answers and of what was built |
| `.ralph/local/runtime-check/` | the other files of the check, such as the Playwright configuration |

They belong to your project: `ralph upgrade` does not change them.

If your ESLint uses type information (`projectService` of typescript-eslint), add
`.ralph/` to its `ignores`: TypeScript leaves out directories whose name starts
with a dot, so ESLint would fail on the `.mjs` files of the check.

Before a feature counts as built, the agent breaks the app on purpose, and
`./scripts/runtime-check.sh prove` sees whether the check finds exactly that
feature broken.

Once the project has a check, a plan that adds a feature (`Type: feat`) needs one
of these lines under `## Test plan`:

```
- Runtime check: <what to add to the check>
- Runtime check: none, because <reason>
```

`./scripts/runtime-check.sh check-plan <plan>` fails without it, and `/plan` runs
that before it asks you to approve the plan. `check-plan` does not see the check
of an app that ralph does not recognize, so there the line has to be written
without being asked for.

## Running it

`./scripts/run-test.sh` runs every check and fails when one fails. So do
`./scripts/run-checks.sh`, `ralph org gate`, and a CI job that runs
`./scripts/run-verify.sh`. To run only one check, run its script.

| Line | Exit code | Meaning |
|------|-----------|---------|
| `runtime-check: passed in <n>s` | 0 | every feature works |
| `runtime-check: broken: <feature>: <reason>` | 1 | the app runs, and this feature does not work |
| `runtime-check: app did not start: <reason>` | 3 | no feature was checked |
| `runtime-check: cannot run: <tool, and how to get it>` | 4 | a tool is missing on this machine |

With exit code 1 or 3, a check made from the samples ends with
`evidence: <directory>`. That directory, below `.harness/state/runtime-check/`,
has the logs and, for a web app, the screenshot and the trace. Git ignores it.

Such a check gives up when the app has not started after 60 seconds, and after
300 seconds in all. Both limits are variables at the top of the script. The
gates of all feature orgs wait for each other, so a check without an end would
hold up every `ralph org gate`.

CI needs the tools of the check, such as a browser for Playwright. The proposal
says what to add to the workflow.

## When no proposal comes

- `./scripts/runtime-check.sh status` prints `state=none`: ralph does not
  recognize the app. Name the skill.
- A name is in both `unanswered=` and `proposed=`: it was proposed in this clone
  and has no answer. Name the skill to see the proposal again.
- The hook says nothing where no user reads along: in `claude -p`
  (`CLAUDE_CODE_SESSION_ATTENDED=0`), and in the seats of an org
  (`RALPH_WIP_CHECKPOINT=off` together with a value in `RALPH_PRIMARY_CLI`). If
  you set both of these in your own shell, it says nothing to you either. `/plan`
  and `/pr` read the state without the hook, so the proposal then comes from
  them.

Codex runs commands in a sandbox that may refuse to write into the git
directory, where the clone keeps your answer. The script then says so. Allow the
command to run outside the sandbox, or run it in a terminal.
