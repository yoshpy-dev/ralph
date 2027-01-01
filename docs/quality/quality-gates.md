# Quality gates

## Inner loop: fast and local

Use these for rapid feedback:
- hook guardrails
- targeted linting
- targeted type checks
- targeted tests
- plan and report updates

## Outer loop: stricter and broader

Use these in CI or later-stage review:
- wider test suites
- integration and e2e checks (when implemented)
- architecture or structure checks
- secret scanning, dependency checks, and broader security scans (when implemented)
- deployment validation (when implemented)

## Suggested gate policy

### Must pass locally before "done"

- `./scripts/run-verify.sh` (all checks, backward-compatible)
- `./scripts/run-checks.sh` (the static checks and the tests of the standard flow: runs the two scripts below, writes the checks report, and records the result that `--status` and `--pr-gate` read)
- `./scripts/run-static-verify.sh` (static analysis only — wrapper for `HARNESS_VERIFY_MODE=static ./scripts/run-verify.sh`, changed-language scope by default, used by `./scripts/run-checks.sh`)
- `./scripts/run-test.sh` (tests only — wrapper for `HARNESS_VERIFY_MODE=test ./scripts/run-verify.sh`, changed-language scope by default, used by `./scripts/run-checks.sh`)
- project-specific local checks
- plan and docs sync if behavior changed

`run-static-verify.sh` and `run-test.sh` must stay non-overlapping:
- static mode runs format checks, linters, static analyzers, type checks,
  syntax checks, and drift checks; it must not run behavioral tests
- test mode runs behavioral unit, integration, and regression tests; it must not
  run format checks, linters, static analyzers, type checks, syntax-only gates,
  or drift checks
- `run-verify.sh` without `HARNESS_VERIFY_MODE` remains the backward-compatible
  aggregate and may run both static verification and tests
- `run-verify.sh` defaults to `RALPH_VERIFY_SCOPE=full`; the static and
  test wrappers default to `RALPH_VERIFY_SCOPE=changed`. Changed scope runs
  only language packs affected by the current git diff while always running
  project-local gates. Shared or ambiguous changes fall back to full scope.
  The diff is taken from the merge-base of HEAD and the pull request's base
  `GITHUB_BASE_REF` when CI sets it (as `scripts/secret-scan-branch.sh` reads
  it; `ralph` is not asked then), else `[verify].base` of `ralph.local.toml`
  when set, otherwise the default branch (origin's, else the current branch's
  tracked remote's, else local main/master), plus uncommitted and untracked
  files. When
  `ralph config get verify.base` fails (for example, a `ralph.toml` or
  `ralph.local.toml` that fails validation), the scope falls back to full, not
  to a diff against the default branch. With no remote default branch and no
  tracked remote (for example a repo with no remote), a HEAD on local
  main/master or detached at its tip is its own base, so only uncommitted and
  untracked files count and the result can be `no_changes`; set
  `[verify].base` in `ralph.local.toml` or `RALPH_VERIFY_SCOPE=full` to cover
  committed changes.
- When no verifier runs (no language pack verifier, no
  `scripts/verify.local.sh`, no `.ralph/local/` drop-in), both scopes decide
  from that same change set whether the change is docs only: every path a
  docs file (`*.md`, `docs/`, `.harness/`) or a ralph scaffold file (a path
  `.ralph/manifest.toml` lists, the manifest itself, `.ralph/baseline/`)
  exits 0; a code-like path exits 2 and is named; a change set that could not
  be read (no base, no merge-base, a failed `git` listing, a settings error)
  also exits 2, with the reason. A pull request that changes code therefore
  fails in CI as it does locally, committed or not, and one that only adds or
  updates ralph's scaffold passes. A CI checkout without the base branch
  cannot be read; `.github/workflows/verify.yml` checks out with
  `fetch-depth: 0`.

### Must pass in CI before merge

- `./scripts/secret-scan.sh --range <merge-base>..HEAD` — pull request secret leak scan (`.github/workflows/verify.yml`); the range scan pins the local git settings and attribute files that change which added lines `git log -p` prints (a local `diff.<driver>.binary` goes back to git's own content check, and the user-level and system-wide attributes files are dropped), so on git 2.41 or later a local run scans the same added lines as CI, apart from `.git/info/attributes`: git reads that file under every setting, and CI's clone has none. It exits 3 (not clean) when git cannot read the range. It reads HEAD's attributes, while CI checks out the PR merge commit; the local mirror below reads the merge's attributes when the base changed `.gitattributes`, and does not scan while `.git/info/attributes` holds a rule (details in the `scripts/secret-scan.sh` and `scripts/secret-scan-branch.sh` headers and `docs/tech-debt/README.md`)
  - Local mirror of this same range scan: `./scripts/secret-scan-branch.sh` runs automatically from `./scripts/run-verify.sh` (static and all modes, default mode — an unscannable state is a one-line notice, not a failure) and again with `--strict` from `/pr` right before push. While `.git/info/attributes` holds a rule it does not scan ("cannot scan", so `--strict` exits 3); the range scan itself reads that file as git does, so the merge guard hook is not blocked by an unrelated rule there. When the base changed `.gitattributes` after the branch forked, it reads the attributes of `git merge-tree --write-tree <base> HEAD`, as CI's merge commit has them; a conflicting merge reads HEAD's, with a notice. `--strict` exits 3 when that merge cannot be computed the way CI's is (a local merge driver, a git older than 2.41, merge-tree failing), and merging or rebasing the base into the branch clears it. Locally the base is `[standard].base_branch` of `ralph.local.toml` when set; when `ralph config get standard.base_branch` fails (for example, a `ralph.toml` or `ralph.local.toml` that fails validation), it does not scan ("cannot scan", so `--strict` exits 3) instead of scanning from an automatic base. In CI, `GITHUB_BASE_REF` names the base and `ralph` is not asked
- `RALPH_VERIFY_SCOPE=full ./scripts/run-verify.sh` (`.github/workflows/verify.yml`)
- `./scripts/check-template.sh` (`.github/workflows/check-template.yml`)
- `./scripts/check-sync.sh` — templates/root parity (`.github/workflows/check-template.yml`)
- `./scripts/check-coverage.sh` — language-pack coverage gate (graceful skip if no packs) (`.github/workflows/verify.yml`)
- `./scripts/check-pipeline-sync.sh` — pipeline order consistency across 8 reference files (`.github/workflows/verify.yml`)
- `./scripts/check-skill-sync.sh` — `.claude/skills/` ↔ `.agents/skills/` mirror parity (`.github/workflows/verify.yml`)

### Not yet implemented in CI

The following are aspirational gates listed for future adoption:
- broader test coverage (unit, integration, e2e)
- dependency vulnerability scans and broader security scans beyond secret leak detection
- org or repo-specific policy checks

## Org runtime gates

Autonomous multi-seat execution (org runtime, `ralph org` verbs) enforces its
own gates deterministically, independent of any LLM judgment:

| Gate | Mechanism | On failure |
|------|-----------|------------|
| Envelope validation | model pool / role pool / `max_seats` / `max_orgs` / `max_total_seats` / `--reserve` path overlap with another running org, checked by `ralph org spawn` | Spawn rejected, recorded in manifest; a retry of a seat whose earlier spawn is unfinished (last state event `spawn_started` or `spawn_step`) that fails the pool, role, permission, or `--scope` check is refused with nothing recorded, so the pane on record stays for `ralph org stop` |
| Split plan approval | `ralph org start --plan` reads the split plan from `<state dir>/splits/<id>.md`, compares its body digest (the rule of `scripts/plan-visual.sh digest`) with the `- Approved:` line, runs the spawn checks above before any side effect, and reuses a feature worktree only when its `ralph-worktree.sh` record and checkout match | Start refused with the reason, no ledger record, worktree, or herdr call; a refusal after the worktree exists leaves it and the message says how to reuse or remove it |
| Watchdog pulse layer | `ralph org watch --all`, one process per ledger under `watch.lock`: every running org's stall / liveness / scope-change / usage_limited / result_missing ALERT, and an ALERT the leader did not act on within `[org].deadman_minutes` (or one about the leader, or a usage_limited one, which is recorded in the same cycle) recorded as an `ALERT` item of the inbox that reaches the human by the inbox's rules (`escalations.jsonl` directly when the inbox cannot take it), plus the inbox deadlines (`[org.director]` `ack_minutes` for an open item never notified, `resolve_minutes` for an item not resolved). An ALERT that fires again while an item of the same org, seat, and condition is not resolved is a `recurred` count on that item, not a new ALERT or item (`result_missing` is counted per `TASK`: a rise for another `TASK` is a new ALERT and a new item, and only a rise for the same `TASK` is a `recurred` count on its own item); a leader's stall is decided by what the leader is doing and names its cause in a `CAUSE` header (`stopped_on_error`, `long_turn` after `[org.watchdog].leader_turn_minutes` in one turn, or `idle`), and a leader whose turn ended raises none while its org has an unresolved QUESTION, BLOCKED, or RESULT item, while the result of a `TASK` is still to come from a seat not stopped on a usage limit, or while another seat is working; a stall or `result_missing` that stays up is raised again 30 minutes after the later of its last ALERT and the resolve of that ALERT's item (not for a seat the leader waits for nothing from: no `TASK` since it started, a `STOP` after its last one, or the result of it sent); a seat's ALERT that the leader answers with one agmsg line to `watchdog` becomes no item; seats of an org whose screen shows a usage limit raise no stall but one usage_limited item for the org (a seat that joins them while that item is open is a `recurred` note on it, and one that joins while it is acked or resolved is a new item), a seat other than the leader that waits for input for `[org.watchdog].stall_minutes` without having sent the leader the `RESULT` or `REVIEW` of its last `TASK` gets a `result_missing` ALERT with that `TASK_ID` (its stall is held while that clock runs), and an org with a reservation raises a scope-change only for paths outside it. With `[org.director].enabled` (default true) and such a watch accepting work, `ralph org escalate` only records an item (delivery `deadline`), so the ack deadline is what brings an item no director acked to the human; with no watch accepting work, or `enabled = false`, escalate sends it at once (`inbox_no_watch`, `inbox_director_disabled`) | ALERT to leader; unanswered alerts become inbox `ALERT` items for the director or the human; an item past a deadline is sent to the human (`escalations.jsonl`, the watch's stderr, desktop notification; the ALERT items of one deadline sweep or of one org's deadman step share one notification, none with `[org.watchdog].alert_notify = "off"`) and recorded as `notified` |
| Cross-org watch gate | `ralph org spawn`, both forms of `ralph org start`, a real `ralph org reseat` (a `--dry-run` refuses only a watch that is stale, stopping, or a `--once` run, and notes when none runs), `ralph org director start`, and a `TASK` sent with `ralph org send` (typed, or `--raw` with `TYPE: TASK` on its first line) need a watch on the ledger that accepts work: `ralph org watch --all` running, not stopping, not a `--once` run (judged from `watch.lock` and `watch-alive.json`); `start`, a real `reseat`, and `director start` launch one when none runs | Refused with exit 1 and nothing recorded (no manifest event, no receipt, no herdr or agmsg call), `--dry-run` included; the error says how to start the watch, stop a stale one, or wait for one that is ending. `stop`, `disband`, `escalate`, `approve`, `gate`, `merge-order`, `regate`, `merge`, `cleanup`, `resume`, the `director` verbs other than `start`, the inbox verbs, and the `followup` verbs work with no watch (`director attach` registers anyway and warns on stderr that escalate then sends items at once) |
| Herdr server gate | `ralph org start` (both forms), `ralph org spawn` (not `--dry-run`), a real `ralph org reseat` (before it stops any seat, and, with `--restart-herdr`, again once it has stopped the server), and `ralph org director start` (in herdr, not with `launch_cmd`) read `herdr status server --json` before they ask herdr to make anything; when no server runs, they start `herdr server` detached (in `HOME`, with the environment less the herdr pane variables and Claude Code's session variables, except that `ralph org reseat --claude-config-dir <dir>` sets `CLAUDE_CONFIG_DIR` to `<dir>`, or removes it when given `''`), wait up to 10 s for it to answer, and print one stderr line | The command fails with nothing made (no worktree or branch for `start --plan`, no registration for `director start`, no record for `spawn`, no seat stopped for `reseat`) when the status cannot be read, `herdr` is not on PATH, or the server does not answer within 10 s. The exception is the gate that `reseat --restart-herdr` runs a second time: it runs after the seats and the server are stopped, so its failure leaves the seats stopped and starts none, and the error prints the reseat command that starts them (without `--restart-herdr`, since the server was seen stopped; with `--claude-config-dir` when given). A herdr without `status server --json` gets one warning line and the command goes on as before |
| Feature plan approval | In an org `ralph org start --plan` started in approval mode `per-plan` (`[org.approval].mode`, the default, recorded in the org's feature binding at start), `ralph org spawn` of a seat whose role is `implementer`, and a `TASK` to such a seat (typed or `--raw`), need a plan a human approved with `ralph org approve`: a `plan_approved` record in the org's current life (after its last `disbanded`) for the path and digest of the TASK's one `PLAN: <path> sha256:<digest>` header (for a spawn, any approval of the org), the file's digest and whole-content hash unchanged since, and the plan's `- Status: Approved` line and an `- Approved:` line that is exactly `<YYYY-MM-DD> sha256:<digest>` with that digest. In every org `start --plan` started, any seat but the leader is also refused while the org's leader seat is not running | A `TASK` is refused with exit 1 and nothing recorded, `--dry-run` included; a spawn is refused with a `rejected` event and a receipt, as the envelope checks are. The error says what the check found, then `refused by the approval check` and the one next step for that reason (wait for the human's answer, or escalate a BLOCKED when an approving `DECISION` came without the record; write and commit the plan's two header lines; undo the change or ask for a new approval; for the `TASK`'s `PLAN:` header, put one right after `TASK_ID:` when there is none, two, or a malformed one, or change its digest to the current one when it names an old or mistyped digest of a plan whose current version is its latest approval and passes the check, never to an earlier approved version; escalate a BLOCKED for anything else), and tells the leader never to run `ralph org approve` itself and, for a `TASK`, never to send it with `--raw`. approve's check of the caller's herdr pane (`HERDR_PANE_ID`) is a tripwire, not a boundary; the record keeps who ran it, for audit. approve only records: it messages no leader and resolves no inbox item, and prints the `ralph org send` `DECISION` and then the `ralph org inbox resolve` to run once that send exited 0 and `ralph org read` shows the `DECISION` was submitted, not left in the leader's input box, so an item whose `DECISION` was never sent stays under the inbox deadlines, because `ralph org inbox resolve` refuses an approved item (exit 1, nothing written) until a real `ralph org send` of that `DECISION` to the org's leader is recorded after the approval, with the `text_sha256` of the whole message (`--without-decision` resolves it on purpose; a send by a ralph from before this check carries no `text_sha256` and is not counted); a second approve of an approved item is refused and prints both again |
| Quality pipeline gate | impl exit checks (the slice's verification command from the leader's TASK and a mechanical self-check on the staged diff) → reviewer (runs the commands the leader's review TASK names, by default `run-static-verify.sh` and `run-test.sh`, then reviews the diff; a feature org's leader names `run-static-verify.sh` only, and that org's full test runs once, in the gate) → leader arbitration | Gate fail: the reviewer returns BLOCKED (`GATE: fail`) without reviewing and the leader routes it back to impl; a gate that cannot run (`GATE: unrunnable`) goes to the leader, not impl. This row is driven by the role prompt templates, not enforced mechanically (see docs/tech-debt). For a feature org (`ralph org start --plan`), the final gate is recorded mechanically: the reviewer seat runs `ralph org gate` at the leader's TASK (TASK_ID `gate-<n>`; a person may run it too), and gate runs `run-static-verify.sh` and `run-test.sh` on the rebased head and records `gate_passed` or `gate_failed` with the head and base SHAs, and it refuses before running, recording nothing, when the org is not a running feature org with a complete binding, the directory is outside the feature worktree or off its branch (a detached HEAD and a rebase in progress included), the tree is dirty, no default branch is found, the head does not contain the default branch's tip, or `scripts/run-static-verify.sh` or `scripts/run-test.sh` is missing or not executable. A ledger runs one gate's scripts at a time: gate and a local `ralph org regate` take `gate.lock` first and wait for it with no time limit, and with `[org.gate].max_load` above 0 (default 0, off) also wait, for at most 30 minutes, for the machine's 1-minute load average to fall to it; the record carries the load average around the scripts and the versions of node, the package manager, python3, and go that `/bin/sh` resolves with the scripts' environment right before the first one (`tool_dirs` and a `tool_<tool>` per tool; the log's `# tool` lines and the CLI's `TOOLS:` line show each place), where a probe that times out or fails leaves the verdict as it is. A human, or a director the human told to, may accept a failure whose reason is `static_failed`, `test_failed`, or `ci_failed` with `ralph org gate accept --branch <branch> --log <path> --reason <text>`, which records `gate_accepted`: `ralph org merge-order` then lists the branch as `accepted`, where a pass would be `ready`, and `ralph org merge` merges it with the same live checks of the PR, its checks, and the default branch's protection (accepting a `ci_failed` failure does not make merge pass while the PR's check still fails), so this is the one path by which a recorded failure is merged, on a human's decision; any gate record after the acceptance voids it. Asking the reviewer for it before the PR, and checking the gate's output file and HEAD before the push, are still the leader template's instructions. Once the org is disbanded, `ralph org regate --branch <branch>` takes its place after another PR is merged: it merges origin's default branch into the branch (a merge commit, no rebase, no force push), runs the same two scripts, records the same events with `via=regate`, and pushes a pass. With `[org.gate].regate_checks = "ci"` (default `local`) it runs no script: it pushes the merge commit first, then records `gate_ci_passed` or `gate_ci_failed` with `via=regate_ci` from the checks of the branch's PR, and records nothing while those checks are not done (exit 6) |

See `.claude/rules/ralph/agent-messaging.md` for the org runtime protocol and
`.harness/state/org/manifest.jsonl` for the append-only audit trail.

## Important

If a rule truly matters, it should eventually live in a deterministic gate.
