# docs/insights — Post-Implementation Insight Events

This directory stores structured insight event data. The post-implementation
skills (such as `/self-review` and `/cross-review`) and `scripts/run-checks.sh`
write it via `scripts/insights-append.sh`, and `ralph insights backfill` derives it
from existing Markdown reports. The events are the primary source for `ralph insights`.

Historical events also include those written by the now-retired Ralph Loop
autonomous pipeline (`flow: loop`, with `source: pipeline`). `ralph insights`
continues to read these for backward compatibility, but no live writer emits
`flow: loop` anymore — every currently-written event uses `flow: standard`.

## Schema v1

Each event is one JSON line appended to a per-task file under `events/`.

### Fields

| Field | Type | Required | Values / Notes |
|-------|------|----------|----------------|
| `schema` | integer | yes | Always `1` for schema v1. Bumps on breaking change. |
| `ts` | string | yes | ISO8601 UTC timestamp (e.g. `2026-07-13T01:23:45Z`). |
| `run_id` | string | historical for `ralph-pipeline.sh`; optional otherwise | Per-pipeline-invocation identifier (`<ts>-<pid>`). Historically constant across all events in one `ralph-pipeline.sh` run (that writer is retired). Omitted when written by `run-checks.sh`, by a skill agent, or by `ralph insights backfill` (no single run context). |
| `slug` | string | yes | Task slug (matches plan file basename, e.g. `ralph-insights`). |
| `flow` | string | yes | `standard` or `loop`. `loop` is historical only (written by the retired Ralph Loop pipeline). All current skill-emitted events use `standard`. |
| `phase` | string | yes | Phase name: `implement`, `self_review`, `verify`, `test`, `sync_docs`, `cross_review`, `pr`. |
| `cycle` | integer | yes | 1-based outer cycle number. Default: `1` when `--cycle` is omitted from `insights-append.sh`. The post-implementation skills pass `--cycle auto`, which stamps the standard-pipeline cycle (see "Appending events"). |
| `verdict` | string | yes | `pass`, `fail`, `complete`, `action_required`, or `n/a`. |
| `findings` | object | yes | `{"critical": N, "high": N, "medium": N, "low": N}`. Use `0` for phases where findings are not applicable. |
| `triage` | object | yes | `{"action_required": N, "worth_considering": N, "dismissed": N}`. Use `0` for non-cross-review phases. |
| `finding_kinds` | object | optional | Number of findings of each kind, such as `{"error-handling": 2}`. For the findings of `self_review` and `cross_review`; see "Finding kinds". |
| `driver` | string | historical for `ralph-pipeline.sh`; optional otherwise | `claude` or `codex`. Only ever emitted by the retired pipeline writer; current events omit it. |
| `requested_model` | string | historical for `ralph-pipeline.sh`; optional otherwise | Model requested for this phase (e.g. `sonnet`, `opus`). Historical field, see `driver`. |
| `effective_model` | string | historical for `ralph-pipeline.sh`; optional otherwise | Model actually used. Equals `requested_model` for the Claude driver; `codex-default` for the Codex driver. Historical field, see `driver`. |
| `honored` | boolean | historical for `ralph-pipeline.sh`; optional otherwise | `true` if `effective_model == requested_model`. `false` for Codex driver (known gap). Historical field, see `driver`. |
| `source` | string | yes | `pipeline` (written by a script: `run-checks.sh` for `verify` and `test`, and, in `flow: loop` events, the now-retired `ralph-pipeline.sh`), `skill` (written by a post-implementation skill agent), or `backfill` (written by `ralph insights backfill`). |

### Optional fields

Optional fields that are absent are omitted entirely (not emitted as `null`).
Go readers must tolerate absent optional fields and unknown extra fields
(forward-compatible with future schema versions).

### Finding kinds

`finding_kinds` says what kinds of mistakes a review found, so that one that
comes back can be moved into a type, a linter rule, or a test. Take a kind from
this list first, so that the same mistake always gets the same word:

| Kind | The finding is about |
|------|----------------------|
| `spec-gap` | Behavior that differs from the plan or an acceptance criterion, or a part of them that is not done |
| `naming` | A name that is unclear, misleading, or unlike the names around it |
| `complexity` | A function, file, or passage that is too long, nested, or hard to follow |
| `duplication` | The same logic or text, in use in more than one place |
| `dead-code` | Code, a flag, or a file that nothing uses anymore |
| `magic-value` | A number or string with no name or reason |
| `coupling` | Parts that depend on each other's details, or a hidden side effect |
| `error-handling` | An error that is swallowed, too generic, or has no path |
| `null-safety` | A missing guard for a nil, empty, or unset value inside the program |
| `input-validation` | A value from a user, a file, or another program that is not checked where it comes in |
| `injection` | Untrusted text that a shell, SQL, or HTML takes as code |
| `access-control` | A missing or wrong check of who the caller is or what they may do |
| `secret-leak` | A credential or personal data in code, a log, or a message |
| `path-handling` | Path traversal, a symlink, a relative path, or a space in a path |
| `concurrency` | A race, a lock, an order of events, or a cancellation |
| `resource-leak` | A file, process, or temporary directory that is not released |
| `performance` | Work that is slow, or that uses more memory, disk, or calls than it needs, with nothing left behind |
| `compatibility` | A break for existing users or old data, or from a different OS, shell, or tool version |
| `edge-case` | A wrong result at a boundary or for a rare input |
| `logic-error` | A wrong result in an ordinary case |
| `misleading-message` | Text the program prints (output, an error, help) that is wrong or unclear |
| `stale-comment` | A comment inside the code that does not match the code |
| `stale-doc` | A document, rule, or skill outside the code that does not match the behavior |
| `test-gap` | A missing test, or a test that does not check what it says |
| `typo` | A spelling or copy-paste mistake that changes only the text |
| `unneeded-change` | A change that works but that the task does not need |

When none fits, use a word of your own: lowercase words joined by single
hyphens, at most 40 characters. `scripts/insights-append.sh` checks only this
form, not the list.

Each finding has one kind. When two fit, take the one that names the cause:
`edge-case` and `logic-error` are for a wrong result that no other kind
explains. Events written before the field existed have no `finding_kinds`, and
neither does an event with nothing to count. Nothing compares the total of the
kinds with the counts in `findings`. An event whose `finding_kinds` has another
form, such as `{"naming": "1"}`, is skipped as a whole, its counts in `findings`
included.

A count is the sum of what the events say, so one finding can be counted more
than once: again in a second self-review, or in the cross-review. To see
whether a kind came back in separate tasks, look at the `slug` of the events
that carry it.

### Backfill-only fields

Events written by `ralph insights backfill` carry one additional field:

| Field | Type | Notes |
|-------|------|-------|
| `source_report_path` | string | Absolute path to the source report file used for deduplication. Present only when `source == "backfill"`. Used as part of the dedup key (`source_report_path + ":" + phase + ":" + cycle`). |

The `source_report_path` field is not emitted by pipeline or skill writers.
Readers that do not use backfill can safely ignore it (unknown extra fields are tolerated).

Cross-review triage reports may contain multiple pipeline cycles (each introduced by a `## Cycle N` section heading); `ralph insights backfill` emits one event per cycle found, so a single report file can produce multiple events with different `cycle` values.

### Example line

Current live event (written by the `/self-review` skill):

```json
{"schema":1,"ts":"2026-08-03T01:23:45Z","slug":"ralph-insights","flow":"standard","phase":"self_review","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":1,"low":2},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"source":"skill","finding_kinds":{"error-handling":2,"naming":1}}
```

Historical event (written by the now-retired `ralph-pipeline.sh`; still readable):

```json
{"schema":1,"ts":"2026-07-13T01:23:45Z","run_id":"20260713T012345Z-12345","slug":"ralph-insights","flow":"loop","phase":"self_review","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"opus","effective_model":"opus","honored":true,"source":"pipeline"}
```

## File layout

Events for each task are stored in a single file:

```
docs/insights/events/<UTC-date>-<slug>.jsonl
```

Example: `docs/insights/events/2026-07-13-ralph-insights.jsonl`

### Why per-task files?

Each task (standard `/implement` flow or an org-runtime seat) typically runs from
its own worktree and branch. If all events were appended to a single global
JSONL file, concurrent tasks would produce conflicting appends on merge.
Per-task files make merges trivially clean: each task owns exactly one file,
and no two branches touch the same file.

## Retention

Event files follow the same retention policy family as `docs/reports/`.
The 30-day GC window that applies to reports is a candidate for extension
to cover `docs/insights/events/` as well. Extension of `scripts/gc-artifacts.sh`
to cover this directory is a documented follow-up (not in scope for v1).

## Consuming events

Use the CLI:

```
ralph insights
ralph insights --json
ralph insights backfill [--apply]
```

### Finding kinds in the output

`ralph insights` shows a "Finding kinds" table, and `ralph insights --json` has
the same numbers in `finding_kinds`, a list in the same order:

```json
"finding_kinds": [
  {"kind": "error-handling", "count": 3},
  {"kind": "naming", "count": 1}
]
```

The counts are summed over every event and phase. The most frequent kind comes
first, and kinds with the same count are in name order. The list is `[]` when
no event has a kind.

### JSON output sentinel: `honored_rate: -1`

When `ralph insights --json` is used, the aggregate object includes
`honored_rate` in the routing section. A value of `-1` means no routing
data is available (no events with `honored` field present, or zero events
total). Machine consumers must treat `-1` as "no data" and not as a real
honor rate. Example: a fresh repo with only backfill events derived from
Markdown reports will see `"honored_rate": -1` because backfill events
do not carry routing fields.

## Appending events

Events are written by `scripts/insights-append.sh`, called directly by the
post-implementation skills after each writes its report, and by
`scripts/run-checks.sh` for `verify` and `test`. `ralph insights backfill`
derives events from existing Markdown reports when live events are missing.

Backfill cannot restore every live event. It reads the `self-review-*`,
`verify-*`, `test-*`, and `cross-review-triage-*` reports, not the `checks-*`
report of `scripts/run-checks.sh`, so it cannot supply the `verify` and `test`
events of a run of that script (`verify-*` and `test-*` reports are from before
it). For a self-review report it looks only at severities, in the table rows
that start with one, and records `fail` when there is a `CRITICAL` or `HIGH`
finding. `/self-review` records `fail` for a `CRITICAL` finding or a criterion
that is `not met`, so the two can differ: a report with a `not met` criterion
and no `CRITICAL` or `HIGH` finding is backfilled as `pass`.

```sh
scripts/insights-append.sh \
  --slug my-task \
  --flow standard \
  --phase self_review \
  --verdict pass \
  --source skill \
  --cycle auto \
  --critical 0 --high 0 --medium 1 --low 2 \
  --kind error-handling=2 --kind naming=1
```

Required flags: `--slug`, `--flow`, `--phase`, `--verdict`, `--source`.
All others are optional (defaults to 0 for counts, omitted for `finding_kinds`
and routing fields).

`--kind <kind>=<count>` is given once for each kind. The count is 1 or more. A
kind of another form, a bad count, or a kind given twice is refused with exit
code 1, and nothing is written.

`--cycle` takes a number or `auto`. `auto` follows the same rule as
`/cross-review` step 1: when `active-plan.json` and `cycle-count.json` under
`.harness/state/standard-pipeline/` both exist and carry the same `plan_path`,
the event gets `cycle-count.json`'s `cycle`; in every other case (a file
missing, a different `plan_path`, unreadable JSON) it gets `1`, and the append
never fails because of the state files. `--state-dir DIR` points `auto` at
another state directory (used by the tests). A cap-raised extra `/cross-review`
pass does not raise `cycle-count.json`, so it records the same `cycle` as the
pass before it; the per-cycle verdicts in `ralph insights` keep the later event.

See `scripts/insights-append.sh --help` for the full interface.

## Org runtime receipts(参照)

`ralph insights` はイベント集計に加えて、org runtime のモデル受領証
(`<state-dir>/model-receipts.jsonl`)を既定で読み、`org_id` × `seat_id` で
tri-state `honored`(true/false/unknown)を集計する Receipts セクションを表示
する。受領証のスキーマと集計契約の正本は `ralph insights --help` と
`.claude/rules/ralph/model-routing.md` の「Org runtime model receipts」節を参照。
このファイルが定義するのはイベント(`events/*.jsonl`)スキーマのみで、受領証
はコミットされないローカル診断データである点に注意。
