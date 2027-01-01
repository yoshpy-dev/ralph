#!/usr/bin/env sh
# tests/test-check-pipeline-sync.sh — the order of the post-implementation
# pipeline: scripts/run-checks.sh, /self-review, /sync-docs, /cross-review, /pr.
#
#   A. scripts/check-pipeline-sync.sh passes for that order and fails when the
#      rule, post-implementation-pipeline.md, or a file that refers to the order
#      goes back to the old one. It runs on throwaway copies of the files it
#      reads.
#   B. The skills /implement, /cross-review, and /pr follow the order on every
#      face: they start with the script, start again from it after a fix, and
#      ask its PR gate before the pull request is made.
#   C. The commands /pr gives for the docs that changed after the review, taken
#      out of its SKILL.md, find a doc that nobody reviewed.
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

CHECK="$PROJECT_ROOT/scripts/check-pipeline-sync.sh"
RULE=.claude/rules/ralph/post-implementation-pipeline.md
OLD_ORDER='/self-review → /verify → /test → /sync-docs → /cross-review → /pr'

_pass=0
_fail=0
_total=0
_tmp="$(mktemp -d "${TMPDIR:-/tmp}/check-pipeline-sync.XXXXXX")"
trap 'rm -rf "$_tmp"' EXIT HUP INT TERM

pass() {
  _total=$((_total + 1))
  _pass=$((_pass + 1))
  printf '  PASS: %s\n' "$1"
}

fail() {
  _total=$((_total + 1))
  _fail=$((_fail + 1))
  printf '  FAIL: %s\n' "$1"
}

# --- A. scripts/check-pipeline-sync.sh ------------------------------------------

# The files that refer to the order, as the check lists them.
REFS='.claude/skills/implement/SKILL.md
.claude/skills/cross-review/SKILL.md
.claude/rules/ralph/subagent-policy.md
.claude/rules/ralph/ralph-workflow.md
.codex/AGENTS.override.md
docs/quality/definition-of-done.md
README.md
AGENTS.md'

# The files the check reads, as they are in the repository.
for _file in "$RULE" $REFS; do
  mkdir -p "$_tmp/files/$(dirname "$_file")"
  cp "$_file" "$_tmp/files/$_file"
done

# new_copy NAME — a fresh directory with the files the check reads. Sets copy.
new_copy() {
  copy="$_tmp/$1"
  rm -rf "$copy"
  cp -R "$_tmp/files" "$copy"
}

# edit FILE SED_SCRIPT — change FILE of the copy. The edit has to change
# something: a case whose sed matches nothing would test the unchanged file.
edit() {
  sed "$2" "$copy/$1" > "$_tmp/edited"
  if cmp -s "$_tmp/edited" "$copy/$1"; then
    fail "the edit of $1 for the next case changed nothing: $2"
  fi
  cat "$_tmp/edited" > "$copy/$1"
}

# expect DESC EXIT TEXT — the check in the copy exits EXIT and prints TEXT.
expect() {
  _rc=0
  _output="$(cd "$copy" && sh "$CHECK" 2>&1)" || _rc=$?
  if [ "$_rc" -eq "$2" ] && printf '%s\n' "$_output" | grep -Fq -- "$3"; then
    pass "$1"
  else
    fail "$1 (exit $_rc, wanted $2 and: $3)"
    printf '%s\n' "$_output" | sed 's/^/    /'
  fi
}

printf '==> A. scripts/check-pipeline-sync.sh\n'

new_copy new-order
expect "the new order passes" 0 "[ok] Canonical source valid"

new_copy old-order
edit "$RULE" "s#^\./scripts/run-checks\.sh → /self-review → /sync-docs → /cross-review → /pr\$#$OLD_ORDER#"
expect "the old order under \"## Canonical order\" fails" 1 "FAIL: Canonical order not found in $RULE"

new_copy old-order-again
edit "$RULE" "s#^fix → \./scripts/run-checks\.sh → /self-review → /sync-docs → /cross-review\$#fix → $OLD_ORDER#"
expect "one line of the old order further down fails" 1 "FAIL: The old order, /self-review → /verify, is still in $RULE"

new_copy old-order-quoted
# shellcheck disable=SC2016 # the backticks are Markdown
printf '\nRun (`/self-review` → `/verify` → `/test`).\n' >> "$copy/$RULE"
expect "the old order in backticks fails" 1 "FAIL: The old order, /self-review → /verify, is still in $RULE"

new_copy no-script
edit "$RULE" '/^## Canonical order$/,/^## /s#^\./scripts/run-checks\.sh → ##'
expect "the order without the script fails" 1 "FAIL: Canonical order not found in $RULE"

new_copy swapped
edit "$RULE" '/^## Canonical order$/,/^## /s#/self-review → /sync-docs#/sync-docs → /self-review#'
expect "two steps in the other order fail" 1 "FAIL: Canonical order not found in $RULE"

new_copy elsewhere
edit "$RULE" 's/^## Canonical order$/## Another heading/'
expect "the order outside \"## Canonical order\" does not count" 1 "FAIL: Canonical order not found in $RULE"

new_copy no-rule
rm "$copy/$RULE"
expect "a missing rule fails" 1 "FAIL: Canonical source missing: $RULE"

for ref in $REFS; do
  new_copy no-reference
  rm "$copy/$ref"
  expect "$ref: a missing file that refers to the order fails" 1 "FAIL: Referenced file missing: $ref"

  new_copy no-script-named
  edit "$ref" 's/run-checks/another-script/g'
  expect "$ref: a file that does not name run-checks fails" 1 \
    "FAIL: $ref: missing pipeline step reference(s): run-checks"
done

# back DESC FILE TEXT — with TEXT, a form of the old order, in FILE, the check
# fails and names FILE.
back() {
  new_copy back
  printf '\n%s\n' "$3" >> "$copy/$2"
  expect "$2: $1" 1 "FAIL: $2: the old order, self-review → verify, is still there"
}

# The forms the old order had in these files, and the ASCII arrow.
# shellcheck disable=SC2016 # the backticks and the dollar signs are Markdown
{
  back "the old order with slashes" docs/quality/definition-of-done.md "$OLD_ORDER"
  back "the old order without slashes" README.md \
    '| Evidence-backed pipeline (self-review → verify → test → sync-docs → cross-review) | ad hoc |'
  back "the old order with dollar signs" README.md '→ $self-review → $verify → $test → $sync-docs'
  back "the old order in a flowchart" README.md '    C --> E["/self-review"]
    E --> F["/verify"]
    F --> G["/test"]'
  back "the old order in a list, in bold" README.md '4. **Self-review** (auto — `/self-review`) — diff quality artifact.
5. **Verify** (auto — `/verify`) — spec compliance + static analysis.'
  back "the old order in a list" AGENTS.md '4. Self-review (auto — via `reviewer` subagent, or pipeline-internal)
5. Verify (auto — via `verifier` subagent, or pipeline-internal)'
  back "the old order in backticks" .claude/rules/ralph/ralph-workflow.md \
    '  (`/self-review` → `/verify` → `/test` → `/sync-docs`), then `/cross-review`'
  back "the old order over a line break" .codex/AGENTS.override.md '  ralph post-implementation pipeline (`self-review` →
  `verify` → `test` → `sync-docs`).'
  back "the old order of the agents" .claude/rules/ralph/subagent-policy.md \
    'The pipeline (`reviewer` → `verifier` → `tester` → `doc-maintainer`) is unchanged.'
  back "the old order with an ASCII arrow" .claude/skills/implement/SKILL.md '/self-review -> /verify -> /test'
  back "the old order in capitals" .claude/skills/cross-review/SKILL.md 'Self-review → Verify → Test'
}

new_copy not-the-old-order
# shellcheck disable=SC2016 # the backticks are Markdown
printf '\n%s\n' '1. Verify the download.
2. After `/self-review` → `./scripts/run-static-verify.sh` runs the static checks only.
3. self-review, verify.' >> "$copy/README.md"
expect "other lines with verify in them pass" 0 "[ok] README.md: all pipeline steps referenced"

for step in self-review sync-docs cross-review; do
  new_copy "without-$step"
  edit .claude/skills/implement/SKILL.md "s/$step/another-step/g"
  expect "a file that does not name $step fails" 1 \
    "FAIL: .claude/skills/implement/SKILL.md: missing pipeline step reference(s): $step"
done

# The rule lists the same files for the person who changes the order.
# shellcheck disable=SC2016 # the backticks are Markdown
_listed="$(awk '/^## / { inside = ($0 == "## Where this order is referenced"); next } inside' "$RULE" |
  sed -n 's/^- `\([^`]*\)`.*/\1/p')"
if [ "$_listed" = "$REFS" ]; then
  pass "$RULE lists the files the check reads"
else
  fail "$RULE lists other files than the check reads: $(printf '%s' "$_listed" | tr '\n' ' ')"
fi

if cmp -s scripts/check-pipeline-sync.sh templates/base/scripts/check-pipeline-sync.sh; then
  pass "templates/base has the same check"
else
  fail "templates/base/scripts/check-pipeline-sync.sh differs"
fi

# --- B. the skills follow the order ----------------------------------------------

# join_lines — stdin on one line, line breaks and runs of spaces as one space.
join_lines() {
  tr '\n' ' ' | tr -s ' '
}

# block FILE START STOP — the lines from the first one that starts with START up
# to, not including, the next one that starts with STOP (fixed strings).
block() {
  awk -v start="$2" -v stop="$3" '
    !inside && index($0, start) == 1 { inside = 1; print; next }
    inside && index($0, stop) == 1 { exit }
    inside { print }
  ' "$1"
}

# has DESC FILE START STOP TEXT — TEXT is in that block of FILE, whatever its
# line breaks.
has() {
  if [ -f "$2" ] && block "$2" "$3" "$4" | join_lines | grep -Fq -- "$5"; then
    pass "$2: $1"
  else
    fail "$2: $1 (missing in the block from \"$3\": $5)"
  fi
}

# lacks DESC FILE TEXT — TEXT is nowhere in FILE.
lacks() {
  if [ -f "$2" ] && ! join_lines < "$2" | grep -Fq -- "$3"; then
    pass "$2: $1"
  else
    fail "$2: $1 (still there, or no such file: $3)"
  fi
}

printf '\n==> B. the skills follow the order\n'
# shellcheck disable=SC2016 # the backticks in the texts are Markdown
for face in .claude .agents templates/base/.claude templates/base/.agents; do
  implement="$face/skills/implement/SKILL.md"
  s13="13. After criteria met"
  has "step 13 starts with the script" "$implement" "$s13" "    b. " \
    'a. **`./scripts/run-checks.sh`**: run it yourself, not through a subagent'
  has "step 13 commits before the checks" "$implement" "$s13" "    b. " \
    'commit everything first'
  has "step 13 runs the checks in the background under Claude Code" "$implement" "$s13" "    b. " \
    'In Claude Code, run it in the background (Bash `run_in_background`) and wait for the notification that it ended'
  has "step 13 decides by --status, not by the exit code" "$implement" "$s13" "    b. " \
    'Then run `./scripts/run-checks.sh --status`, and go on only when it exits 0.'
  has "step 13 fixes, commits, and starts again" "$implement" "$s13" "    b. " \
    'fix what failed, commit the fix, and start again from a'
  has "step 13 stops for a finding or a criterion" "$implement" "    b. " "    c. " \
    'stop for a CRITICAL finding or a criterion that is `not met`'
  has "step 13 asks after a review fix whether the checks still hold" "$implement" "    b. " "    c. " \
    'When `./scripts/run-checks.sh --status` still exits 0, which it does after a fix in docs or records only, run b again with a new `/self-review`, else start again from a.'
  has "step 13 decides each row of stale code" "$implement" "    c. " "    d. " \
    'For each row under `## Stale, but not a doc` in its report, either fix it now, commit, and start again from a, or write it into `docs/tech-debt/` for later.'
  has "step 13 commits what is left before /cross-review, the plan included" "$implement" "    c. " "    d. " \
    'Before d, commit what is not committed yet as one commit: the edited docs, the reports, the insight events, and the plan, in which `/sync-docs` ticks boxes.'
  has "step 13 says what the review has committed already" "$implement" "    c. " "    d. " \
    'Step 2 of `/self-review` has already committed the report and the events of the checks.'
  has "step 13 asks after the docs are committed whether the checks still hold" "$implement" "    c. " "    d. " \
    'Then run `./scripts/run-checks.sh --status` once more, and start again from a unless it exits 0'
  has "step 13 goes on to /cross-review" "$implement" "    d. " "    e. " '**Invoke `/cross-review`'
  has "step 13 ends with /pr, which removes the result of the checks" "$implement" "    e. " "## " \
    '`active-plan.json`, `cycle-count.json`, and `checks-result`'

  review="$face/skills/cross-review/SKILL.md"
  has "the triage reads the report of the checks" "$review" "5. **Triage findings**" "6. " \
    'Read the checks report, `docs/reports/checks-<date>-<slug>.md`'
  has "the report gives a finding its kind" "$review" "6. **Write triage report**" "7. " \
    'A `Kind` for each ACTION_REQUIRED and WORTH_CONSIDERING finding, from the list "Finding kinds" in `docs/insights/README.md` first'
  has "a fix starts again from the script" "$review" "8. **User decision**" "9. " \
    'then re-run the full post-implementation pipeline: ./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review'
  has "a re-run goes back to the script" "$review" "   - **Non-cap re-run**" "   - **Cap-reached" \
    'guide the user back to `./scripts/run-checks.sh` (`/implement` step 13.a), also when the fix changed only docs'
  has "a re-run with a raised cap goes back to the script" "$review" "   - **Cap-reached" "   - **Fix records only**" \
    'Then guide the user back to `./scripts/run-checks.sh` (`/implement` step 13.a)'
  has "the event gets the kinds" "$review" "## Insight event" "## " '--kind <kind>=<N>'
  has "the event counts the kinds of what is not dismissed" "$review" "## Insight event" "## " \
    'one `--kind` for each kind in the ACTION_REQUIRED and WORTH_CONSIDERING tables'
  has "the event does not count what is dismissed" "$review" "## Insight event" "## " \
    'A DISMISSED finding is not counted.'
  lacks "no re-run starts at /self-review" "$review" 'guide the user back to `/self-review`'

  pr="$face/skills/pr/SKILL.md"
  has "the first pre-check is the PR gate" "$pr" "1. " "2. " '`./scripts/run-checks.sh --pr-gate` exits 0.'
  has "the gate runs before the plan is archived" "$pr" "1. " "2. " \
    'Run it while the plan is still in `docs/plans/active/`'
  has "the gate comes before the plan is archived, which edits the tech debt" "$pr" "8. " "9. " \
    'Archive the plan using the path resolved in Step 1: `./scripts/archive-plan.sh <absolute-plan-path>`'
  has "the gate has no exception" "$pr" "1. " "2. " 'do NOT create the PR; there is no exception'
  has "a doc that nobody reviewed starts the pipeline again" "$pr" "2. " "3. " \
    'start again from `./scripts/run-checks.sh`'
  has "the output decides, not the exit code" "$pr" "2. " "3. " \
    'The commands have to print nothing. Judge by the output, not by the exit code, which is 0 either way.'
  has "the list of /sync-docs hides nothing after its commit" "$pr" "2. " "3. " \
    'and each doc, listed or not, that changed after the commit `synced`'
  has "both reports are about the same commit" "$pr" "2. " "3. " \
    'its `- Reviewed commit:` is the one in the self-review report'
  has "the first two pre-checks say what to do when they fail" "$pr" "If pre-check 1 or 2 fails" "## " \
    'If pre-check 1 or 2 fails, do what it says. If any other pre-check fails, stop and explain what is missing.'
  has "a new commit or a changed history asks the gate again" "$pr" "3. **Scan the branch history" "4. " \
    'When you made or rewrote a commit in Step 2 or here, or brought in the base here, run `./scripts/run-checks.sh --pr-gate` again before the push.'
  has "a fix for the scan is a change of code" "$pr" "3. **Scan the branch history" "4. " \
    'A change of `.gitallowed` or `.gitattributes` counts as code, so the gate then exits 1: do what pre-check 1 says.'
  has "the push of the archived plan does not ask the gate, which needs the plan" "$pr" "8. " "9. " \
    'same rules as Step 3, but not the gate, which finds no plan after the move'
  has "the result of the checks is removed with the other state" "$pr" "9. **Clear" "10. " \
    '.harness/state/standard-pipeline/checks-result'
  has "the completion gate names the PR gate" "$pr" "## Completion gate" "## CLI" \
    '- [ ] `./scripts/run-checks.sh --pr-gate` exited 0 before the PR was created'

  body="$face/skills/pr/template.md"
  has "the body points at the one report of the checks" "$body" "## Verification" "## " \
    '- Checks: `docs/reports/checks-<date>-<slug>.md`'
  lacks "the body has no report of its own for the tests" "$body" '## Test results'
done

# shellcheck disable=SC2016 # the backticks in the texts are Markdown
for side in "" templates/base/; do
  rule="$side$RULE"
  has "a finding after the checks starts again from the script" "$rule" "## Re-run after cross-review" "## " \
    'fix → ./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review'
  exception="### Exception: fixes confined"
  has "the report of the checks is never edited by hand" "$rule" "$exception" "### CLI" \
    'nor `docs/reports/checks-<date>-<slug>.md`, which only `./scripts/run-checks.sh` writes'
  has "a records-only fix leaves what the PR gate reads" "$rule" "$exception" "### CLI" \
    'the severities, the verdicts of the acceptance criteria, and the lines `- Reviewed commit:`, `- Plan digest:`, and `Merge:` of the self-review report'
  has "a records-only fix leaves what /pr compares" "$rule" "$exception" "### CLI" \
    'the line `- Reviewed commit:` and the list under `## Changed docs` of the sync-docs report'

  has "the subagents start when --status exits 0" "${side}.claude/rules/ralph/subagent-policy.md" \
    "## Post-implementation pipeline for /implement" "### Execution" \
    'Then run `./scripts/run-checks.sh --status`, and only when it exits 0, run the rest of the post-implementation pipeline'

  triage="${side}docs/reports/templates/cross-review-triage-report.md"
  for category in ACTION_REQUIRED WORTH_CONSIDERING; do
    has "the $category table has the kind" "$triage" "## $category" "## " \
      '| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |'
  done
  has "the context names the report of the checks" "$triage" "## Triage context" "## " '- Checks report:'
  lacks "the context has no verify report" "$triage" 'Verify report'
done

# shellcheck disable=SC2016 # the backticks in the texts are Markdown
for plan in docs/plans/templates/feature-plan.md templates/base/docs/plans/templates/feature-plan.md \
  .claude/skills/plan/template.md .agents/skills/plan/template.md \
  templates/base/.claude/skills/plan/template.md templates/base/.agents/skills/plan/template.md; do
  has "the criteria can be confirmed before the pull request" "$plan" "## Acceptance criteria" "## " \
    'Write only what can be confirmed before the pull request exists.'
  has "what the pull request shows goes under Rollout" "$plan" "## Rollout or rollback notes" "## " \
    'What only the pull request can show'
  has "the checklist has the checks" "$plan" "## Progress checklist" "## " '- [ ] Checks passed'
  lacks "the checklist has no artifact of a removed step" "$plan" 'Verification artifact created'
  lacks "the full checks are not those of a removed skill" "$plan" 'in /verify and /test'
done

# --- C. the docs that changed after the review -------------------------------------

# The first code fence under pre-check 2 of /pr, with <reviewed commit> and
# <sync-docs report> to fill in.
commands="$(block .claude/skills/pr/SKILL.md "2. " "3. " |
  awk '/^ *```/ { if (inside) exit; inside = 1; next } inside { sub(/^   /, ""); print }')"

# put PATH TEXT — write a file in the repository of the next case.
put() {
  mkdir -p "$repo/$(dirname "$1")"
  printf '%s\n' "$2" > "$repo/$1"
}

in_repo() {
  git -C "$repo" -c user.name=test -c user.email=test@example.com \
    -c commit.gpgsign=false "$@"
}

# commit_all MESSAGE — commit everything. A hook of the machine may print, so
# its output shows only when the commit fails.
commit_all() {
  in_repo add -A
  in_repo commit -q -m "$1" > "$_tmp/commit.log" 2>&1 || {
    cat "$_tmp/commit.log"
    return 1
  }
}

sync_report=docs/reports/sync-docs-2027-01-01-demo.md

# reviewed_repo NAME — a repository with one commit, which was reviewed.
reviewed_repo() {
  repo="$_tmp/$1"
  mkdir -p "$repo"
  in_repo init -q
  put README.md "old"
  put docs/guide.md "old"
  put "docs/使い方.md" "old"
  put docs/tech-debt/README.md "$(printf '| first |\n| last |')"
  put docs/reports/README.md "about reports"
  put main.go "package main"
  commit_all 'feat: the reviewed commit'
  reviewed="$(in_repo rev-parse HEAD)"
}

# sync_docs TEXT — what a /sync-docs run leaves before its commit: TEXT in
# README.md and in a doc with a name in Japanese, and the report, which lists
# every doc that is not committed.
sync_docs() {
  put README.md "$1"
  put "docs/使い方.md" "$1"
  put docs/reports/self-review-2027-01-01-demo.md "report"
  put docs/insights/events/2027-01-01-demo.jsonl "{}"
  put docs/plans/active/2027-01-01-demo.md "plan"
  {
    # shellcheck disable=SC2016 # the code fence is Markdown
    printf '# Sync-docs report\n\n- Reviewed commit: `%s`\n\n## Changed docs\n\n```text\n' "$reviewed"
    in_repo diff --name-only
    printf '```\n\n## Left as they are\n\ndocs/guide.md is still right\n'
  } > "$repo/$sync_report"
}

# new_repo NAME — a repository with a reviewed commit and a committed
# /sync-docs run.
new_repo() {
  reviewed_repo "$1"
  sync_docs "new"
  commit_all 'docs: sync the docs'
}

# compare — run the commands of /pr in the repository. Sets unlisted and
# compare_rc.
compare() {
  compare_rc=0
  _script="$(printf '%s\n' "$commands" |
    sed "s#<reviewed commit>#$reviewed#g; s#<sync-docs report>#$sync_report#g")"
  unlisted="$(cd "$repo" && sh -c "$_script" 2>&1)" || compare_rc=$?
}

# found DESC WANTED — the commands print exactly WANTED.
found() {
  compare
  if [ "$unlisted" = "$2" ]; then
    pass "$1"
  else
    fail "$1"
    printf '    wanted: %s\n    got:    %s\n' "$2" "$unlisted"
  fi
}

printf '\n==> C. the commands of /pr find a doc that nobody reviewed\n'
if [ -z "$commands" ]; then
  fail "no code fence with the commands under pre-check 2 of .claude/skills/pr/SKILL.md"
else
  new_repo listed
  found "nothing is left when /sync-docs listed every doc it changed" ""
  _clean_rc="$compare_rc"

  new_repo unlisted
  put docs/guide.md "changed by someone else"
  commit_all 'docs: change the guide'
  found "a committed doc that the report does not list, though its text names it" "docs/guide.md"
  if [ "$_clean_rc" -eq 0 ] && [ "$compare_rc" -eq 0 ]; then
    pass "the commands exit 0 with and without a doc to print, as the skill says"
  else
    fail "the commands exit $_clean_rc with nothing to print and $compare_rc with a doc; the skill says 0"
  fi

  new_repo uncommitted
  put docs/guide.md "changed by someone else"
  put docs/new.md "nobody saw this"
  found "an uncommitted and an untracked doc" "$(printf 'docs/guide.md\ndocs/new.md')"

  new_repo reports-readme
  put docs/reports/README.md "changed"
  found "the README of the reports is a doc, not a report" "docs/reports/README.md"

  new_repo renamed
  in_repo mv docs/guide.md docs/manual.md
  commit_all 'docs: rename the guide'
  found "both names of a doc that was renamed" "$(printf 'docs/guide.md\ndocs/manual.md')"

  new_repo debt-added
  printf '| second |\n' >> "$repo/docs/tech-debt/README.md"
  put docs/tech-debt/new.md "another entry"
  found "lines added to the tech debt are allowed" ""

  new_repo debt-inserted
  put docs/tech-debt/README.md "$(printf '| first |\n| second |\n| last |')"
  commit_all 'docs: note a debt'
  found "a line added in the middle of the tech debt table is allowed" ""

  new_repo debt-rewritten
  put docs/tech-debt/README.md "$(printf '| rewritten |\n| last |')"
  commit_all 'docs: rewrite a debt'
  found "a tech debt line that was rewritten" "docs/tech-debt/README.md"

  new_repo debt-removed
  put docs/tech-debt/README.md "| first |"
  found "a tech debt line that was removed" "docs/tech-debt/README.md"

  new_repo many
  _n=0
  while [ "$_n" -lt 25 ]; do
    _n=$((_n + 1))
    put "docs/many/$_n.md" "nobody saw this"
  done
  commit_all 'docs: add many'
  compare
  if [ "$(printf '%s\n' "$unlisted" | grep -c '^docs/many/')" -eq 25 ]; then
    pass "all of 25 docs, more than the gate lists"
  else
    fail "all of 25 docs, more than the gate lists (got: $unlisted)"
  fi

  # After the commit of /sync-docs, its list hides nothing.
  new_repo edited-again
  put README.md "changed by someone else"
  found "an uncommitted second edit of a doc that the report lists" "README.md"
  commit_all 'docs: change the readme'
  found "a committed second edit of a doc that the report lists" "README.md"
  printf '\nThe wording of the report is clearer.\n' >> "$repo/$sync_report"
  commit_all 'docs: fix the wording of the report'
  found "a second edit before a fix of the report's wording" "README.md"

  new_repo records-only
  put docs/reports/cross-review-triage-demo.md "triage"
  commit_all 'docs: add the triage report'
  printf '\nThe wording of the report is clearer.\n' >> "$repo/$sync_report"
  commit_all 'docs: fix the wording of the report'
  found "commits with records only, after /sync-docs, are allowed" ""

  new_repo second-review
  put main.go "package fixed"
  commit_all 'fix: what the cross-review found'
  reviewed="$(in_repo rev-parse HEAD)"
  sync_docs "newer"
  commit_all 'docs: sync the docs again'
  found "a second review and /sync-docs run may change the same docs" ""
  put README.md "changed by someone else"
  commit_all 'docs: change the readme'
  found "a second edit after the second /sync-docs run" "README.md"

  reviewed_repo debt-synced
  put docs/tech-debt/README.md "$(printf '| corrected |\n| last |')"
  sync_docs "new"
  commit_all 'docs: sync the docs'
  printf '| second |\n' >> "$repo/docs/tech-debt/README.md"
  commit_all 'docs: note a debt'
  found "lines added to a tech debt file that the report lists are allowed" ""
  put docs/tech-debt/README.md "$(printf '| rewritten |\n| last |\n| second |')"
  commit_all 'docs: rewrite a debt'
  found "a rewritten line in a tech debt file that the report lists" "docs/tech-debt/README.md"

  # With no commit to compare with, the commands say so.
  no_commit="$sync_report: not committed, or about another review"
  reviewed_repo report-uncommitted
  sync_docs "new"
  found "a report that is not committed" "$no_commit"

  new_repo other-review
  put main.go "package fixed"
  commit_all 'fix: what the cross-review found'
  reviewed="$(in_repo rev-parse HEAD)"
  found "a report about an earlier review" "$no_commit"

  new_repo fixed-patterns
  in_repo config --local grep.patternType fixed
  found "a git that reads patterns as plain text stops nothing" ""

  # More than one name of a sync-docs report in the history.
  _own_report="$sync_report"
  _other_report=docs/reports/sync-docs-2026-12-30-other.md

  new_repo report-renamed
  sync_report=docs/reports/sync-docs-2027-01-02-demo.md
  in_repo mv "$_own_report" "$sync_report"
  found "a new name of the report that is not committed" \
    "$sync_report: not committed, or about another review"
  put README.md "changed by someone else"
  commit_all 'docs: rename the report'
  found "a second edit in the commit that renames the report" "README.md"

  sync_report="$_other_report"
  new_repo two-tasks
  put main.go "package second"
  commit_all 'feat: the second task'
  reviewed="$(in_repo rev-parse HEAD)"
  printf '\nThe wording of the report is clearer.\n' >> "$repo/$_other_report"
  commit_all 'docs: fix the wording of the report of the first task'
  sync_report="$_own_report"
  sync_docs "newer"
  commit_all 'docs: sync the docs of the second task'
  found "the report of another task on the branch stops nothing" ""
  sync_report="$_other_report"
  found "the report of another task, in place of the one of this review" \
    "$sync_report: not committed, or about another review"
  sync_report="$_own_report"
fi

printf '\ncheck-pipeline-sync tests: %s passed, %s failed, %s total\n' "$_pass" "$_fail" "$_total"
[ "$_fail" -eq 0 ]
