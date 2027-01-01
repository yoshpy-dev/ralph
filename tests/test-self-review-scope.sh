#!/usr/bin/env sh
# Regression guard for what /self-review covers: the quality of the diff and
# the plan's acceptance criteria, with no check run again, no broad audit, and
# the mechanical items left to the implementing side.

set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

_pass=0
_fail=0
_total=0

record_pass() {
  _pass=$((_pass + 1))
  _total=$((_total + 1))
  printf '  PASS: %s\n' "$1"
}

record_fail() {
  _fail=$((_fail + 1))
  _total=$((_total + 1))
  printf '  FAIL: %s\n' "$1"
}

# Case handling differs between the helpers below (and from the helpers of the
# same names in other tests), so each comment says which one it uses.

# assert_contains: ignores case, line by line.
assert_contains() {
  _desc="$1"
  _needle="$2"
  _file="$3"
  if grep -Fiq -- "$_needle" "$_file"; then
    record_pass "$_desc"
  else
    record_fail "$_desc (missing: $_needle in $_file)"
  fi
}

# assert_not_contains: case-sensitive, line by line (the script-name checks).
assert_not_contains() {
  _desc="$1"
  _needle="$2"
  _file="$3"
  if grep -Fq -- "$_needle" "$_file"; then
    record_fail "$_desc (unexpected: $_needle in $_file)"
  else
    record_pass "$_desc"
  fi
}

# assert_not_contains_any_case: ignores case, line by line, so a removed item
# stays out however it is capitalized.
assert_not_contains_any_case() {
  _desc="$1"
  _needle="$2"
  _file="$3"
  if grep -Fiq -- "$_needle" "$_file"; then
    record_fail "$_desc (unexpected in any case: $_needle in $_file)"
  else
    record_pass "$_desc"
  fi
}

# join_lines: stdin on one line, line breaks and runs of spaces as single
# spaces.
join_lines() {
  tr '\n' ' ' | tr -s ' '
}

# assert_joined_contains_exact: case-sensitive, on the file with its line
# breaks folded into spaces, so a re-wrapped sentence still matches.
assert_joined_contains_exact() {
  _desc="$1"
  _needle="$2"
  _file="$3"
  if [ ! -f "$_file" ]; then
    record_fail "$_desc (no such file: $_file)"
  elif join_lines < "$_file" | grep -Fq -- "$_needle"; then
    record_pass "$_desc"
  else
    record_fail "$_desc (missing: $_needle in $_file)"
  fi
}

# assert_line DESC LINE FILE: case-sensitive; LINE is a whole line of FILE.
assert_line() {
  _desc="$1"
  _line="$2"
  _file="$3"
  if grep -Fxq -- "$_line" "$_file"; then
    record_pass "$_desc"
  else
    record_fail "$_desc (missing line: $_line in $_file)"
  fi
}

# assert_no_removed_phase FILE: FILE names neither /verify, /test, nor their
# agents: scripts/run-checks.sh takes their place. A path such as
# docs/evidence/verify-x.log or tests/test-x.sh does not count.
assert_no_removed_phase() {
  _file="$1"
  if grep -Enw -- 'verifier|tester' "$_file" ||
    grep -En -- '(^|[^[:alnum:]_/-])/(verify|test)([^[:alnum:]_-]|$)' "$_file"; then
    record_fail "$_file hands work to /verify, /test, or their agents (the lines above)"
  else
    record_pass "$_file hands no work to /verify, /test, or their agents"
  fi
}

# review_areas FILE: the lines that list the review areas: the description
# line, and the "Check the quality of the diff:" or "Evaluate the diff for:"
# line with the "- " or "N. " items right below it.
review_areas() {
  awk '
    index($0, "description") == 1 { print; next }
    !inside && (index($0, "Check the quality of the diff:") == 1 || index($0, "Evaluate the diff for:") == 1) { inside = 1; print; next }
    inside && ($0 ~ /^- / || $0 ~ /^[0-9]+\. /) { print; next }
    inside { exit }
  ' "$1"
}

# assert_part_contains_exact DESC PART FILE NEEDLE: case-sensitive; NEEDLE is
# in what the function PART prints for FILE.
assert_part_contains_exact() {
  _desc="$1"
  _part="$2"
  _file="$3"
  _needle="$4"
  if "$_part" "$_file" | grep -Fq -- "$_needle"; then
    record_pass "$_desc"
  else
    record_fail "$_desc (missing: $_needle in the $_part of $_file)"
  fi
}

# assert_part_lacks_any_case DESC PART FILE NEEDLE: ignores case; NEEDLE is
# not in what the function PART prints for FILE. An empty part fails, so a
# renamed marker line cannot pass by matching nothing.
assert_part_lacks_any_case() {
  _desc="$1"
  _part="$2"
  _file="$3"
  _needle="$4"
  _text="$("$_part" "$_file")"
  if [ -z "$_text" ]; then
    record_fail "$_desc (no $_part found in $_file)"
  elif printf '%s\n' "$_text" | grep -Fiq -- "$_needle"; then
    record_fail "$_desc (unexpected in any case: $_needle in the $_part of $_file)"
  else
    record_pass "$_desc"
  fi
}

# The five mechanical items, worded as in the canonical list
# (.claude/rules/ralph/model-routing.md, the implementer's report contract).
mechanical_items="unnecessary changes, typos and copy-paste errors, debug leftovers, secrets, and files outside the slice"

# Words that mark one of the four items /self-review leaves to the
# implementing side, if they show up among its review areas.
removed_area_words="unnecessary typo debug secret"

self_review_files="
.agents/skills/self-review/SKILL.md
.claude/skills/self-review/SKILL.md
templates/base/.agents/skills/self-review/SKILL.md
templates/base/.claude/skills/self-review/SKILL.md
.claude/agents/reviewer.md
templates/base/.claude/agents/reviewer.md
.codex/agents/reviewer.toml
templates/base/.codex/agents/reviewer.toml
"

for file in $self_review_files; do
  assert_not_contains_any_case "$file is not limited to diff quality" "diff quality only" "$file"
  assert_joined_contains_exact "$file covers each acceptance criterion" \
    "each acceptance criterion of the plan" "$file"
  assert_joined_contains_exact "$file fails a criterion it cannot confirm" \
    "One you cannot confirm is \`not met\`." "$file"

  assert_contains "$file forbids running tests" "Do NOT run tests" "$file"
  assert_contains "$file forbids static analysis" "static analysis" "$file"
  assert_contains "$file forbids documentation drift checks" "documentation drift checks" "$file"
  assert_contains "$file forbids broad unrelated scope" "broad unrelated" "$file"
  assert_contains "$file forbids repo audits" "repo audits" "$file"
  assert_joined_contains_exact "$file reads the report of the checks instead of running them" \
    "read its report, and do not run them again" "$file"
  assert_joined_contains_exact "$file leaves stale docs to /sync-docs" \
    "Leave stale docs to \`/sync-docs\`" "$file"

  assert_not_contains "$file must not call run-test.sh" "run-test.sh" "$file"
  assert_not_contains "$file must not call run-static-verify.sh" "run-static-verify.sh" "$file"
  assert_not_contains "$file must not call run-verify.sh" "run-verify.sh" "$file"
  assert_no_removed_phase "$file"
done

# In the diff /self-review checks six areas; the four mechanical ones moved to
# the implementing side (the implementer's mechanical self-check before commit).
self_review_skill_files="
.agents/skills/self-review/SKILL.md
.claude/skills/self-review/SKILL.md
templates/base/.agents/skills/self-review/SKILL.md
templates/base/.claude/skills/self-review/SKILL.md
"

for file in $self_review_skill_files; do
  assert_not_contains_any_case "$file drops the unnecessary-changes area" "**Unnecessary changes**" "$file"
  assert_not_contains_any_case "$file drops the typos area" "**Typos and copy-paste errors**" "$file"
  assert_not_contains_any_case "$file drops the debug-code area" "**Debug code**" "$file"
  assert_not_contains_any_case "$file drops the secrets area" "**Secrets and credentials**" "$file"

  # The bold headings, not the bare words: assert_contains ignores case, and
  # the frontmatter description also says "null safety, exception handling".
  assert_contains "$file keeps the null safety area" "**Null safety and defensive checks**" "$file"
  assert_contains "$file keeps the exception handling area" "**Exception handling**" "$file"

  # The numbered list itself, so the review-area checks below read it.
  assert_part_contains_exact "$file review areas include null safety" \
    review_areas "$file" "3. **Null safety and defensive checks**"
  assert_part_contains_exact "$file review areas include exception handling" \
    review_areas "$file" "4. **Exception handling**"

  # Before the review: the checks passed for this content, and it is committed.
  assert_joined_contains_exact "$file asks first whether the checks still hold" \
    "Run \`./scripts/run-checks.sh --status\`, which runs no check. Unless it exits 0, stop before you look, and write neither a report nor an event." "$file"
  assert_joined_contains_exact "$file tells the caller why it stopped and what to run" \
    "Return to the caller the line it printed, and that \`./scripts/run-checks.sh\` has to run once before the review starts again." "$file"
  assert_joined_contains_exact "$file commits everything before the review" \
    "Commit everything before you look" "$file"
  assert_joined_contains_exact "$file takes the reviewed commit from git" \
    "\`- Reviewed commit:\` is what \`git rev-parse HEAD\` prints" "$file"
  assert_joined_contains_exact "$file takes the plan digest from the script" \
    "\`- Plan digest:\` is what \`./scripts/plan-visual.sh digest <plan>\` prints" "$file"

  # The acceptance criteria.
  assert_joined_contains_exact "$file looks for the evidence itself" \
    "Find the evidence yourself" "$file"
  assert_joined_contains_exact "$file has two verdicts" \
    "The verdict is \`met\` or \`not met\`, and nothing else." "$file"
  assert_joined_contains_exact "$file ties a finding to the criterion it fails" \
    "write it into the findings table too, with the number of the criterion (\`AC2\`) in \`Finding\`" "$file"
  assert_joined_contains_exact "$file fails a criterion only the pull request can show" \
    "A criterion that only the pull request can show (its body, its CI) is \`not met\`." "$file"
  assert_joined_contains_exact "$file has such a criterion moved to Rollout and the plan approved again" \
    "the caller moves it to the plan's \`## Rollout or rollback notes\`, has the plan approved again (\`/plan\` steps 10 and 12), and runs this review again" "$file"

  # The tests in the diff against the plan's test plan.
  assert_joined_contains_exact "$file compares the tests with the test plan" \
    "Compare the plan's \`## Test plan\` with the tests in the diff." "$file"
  assert_joined_contains_exact "$file reports a missing test as a test-gap" \
    "A test that the plan names and the change does not have, and a new behavior that no test checks, are findings with the kind \`test-gap\`." "$file"
  assert_joined_contains_exact "$file judges the tests by reading them" \
    "Read the tests, do not run them." "$file"

  # The form of the report that run-checks.sh --pr-gate reads.
  assert_joined_contains_exact "$file has four severities with nothing added" \
    "\`Severity\` is \`CRITICAL\`, \`HIGH\`, \`MEDIUM\`, or \`LOW\`, with nothing added. A number such as \`F-1\` goes into \`Finding\`." "$file"
  assert_joined_contains_exact "$file takes a kind from the list first" \
    "Take the \`Kind\` from the list \"Finding kinds\" in \`docs/insights/README.md\` first" "$file"
  assert_joined_contains_exact "$file takes a fixed finding out of the table" \
    "A finding that was fixed leaves the table and is told in words under \`## Fixed findings\`, with the SHA of the commit that fixed it." "$file"
  assert_joined_contains_exact "$file rewrites the report in a second review" \
    "Rewrite the same report to say what holds now" "$file"
  assert_joined_contains_exact "$file keeps the report's name on a later day" \
    "Keep its file name on a later day too" "$file"
  assert_joined_contains_exact "$file says who commits the report" \
    "Step 2 of the next review commits it with its event, or \`/implement\` step 13.c when no other review follows" "$file"

  # The insight event.
  assert_joined_contains_exact "$file gives the event the kinds" "--kind <kind>=<N>" "$file"
  assert_joined_contains_exact "$file fails the event for a CRITICAL finding or a criterion that is not met" \
    "Use \`--verdict fail\` when the report has a CRITICAL finding or a criterion that is \`not met\`, else \`--verdict pass\`." "$file"
done

# What the skill points at: the steps of /plan, the heading of the plan, and
# the list of kinds.
for file in .claude/skills/plan/SKILL.md templates/base/.claude/skills/plan/SKILL.md; do
  assert_contains "$file step 10 is the visual review page" "10. **Visual review page**" "$file"
  assert_contains "$file step 12 is the approval gate" "12. **Approval gate**" "$file"
done
for file in docs/plans/templates/feature-plan.md templates/base/docs/plans/templates/feature-plan.md; do
  assert_line "$file has the Rollout heading" "## Rollout or rollback notes" "$file"
done
for file in docs/insights/README.md templates/base/docs/insights/README.md; do
  assert_line "$file has the list of finding kinds" "### Finding kinds" "$file"
done

# The reviewer definitions' focus list. Pinned by phrase, not by bare word:
# the sentence about the implementing side names the mechanical items too.
reviewer_md_files="
.claude/agents/reviewer.md
templates/base/.claude/agents/reviewer.md
"

for file in $reviewer_md_files; do
  assert_part_contains_exact "$file focus line lists the six areas" review_areas "$file" \
    "Check the quality of the diff: naming, readability, null safety, exception handling, security, and maintainability."
done

reviewer_toml_files="
.codex/agents/reviewer.toml
templates/base/.codex/agents/reviewer.toml
"

for file in $reviewer_toml_files; do
  assert_part_contains_exact "$file focus list has the null safety item" review_areas "$file" \
    "- null safety: null/empty mistakes and missing defensive checks visible in the diff"
  assert_part_contains_exact "$file focus list has the exception handling item" review_areas "$file" \
    "- exception handling: swallowed errors and missing error paths visible in the diff"
done

# None of the four mechanical items is listed as a review area: not in the
# description, the focus list, or the numbered list.
for file in $self_review_skill_files $reviewer_md_files $reviewer_toml_files; do
  for word in $removed_area_words; do
    assert_part_lacks_any_case "$file review areas leave out \"$word\"" review_areas "$file" "$word"
  done
  # The sentence that hands the mechanical items to the implementing side
  # uses the canonical wording.
  assert_joined_contains_exact "$file names the mechanical items in the canonical words" \
    "$mechanical_items" "$file"
done

# The report templates: the skill's own and the general one, on every side.
# tests/test-run-checks.sh fills them in and has the PR gate read them.
report_template_files="
.claude/skills/self-review/template.md
.agents/skills/self-review/template.md
templates/base/.claude/skills/self-review/template.md
templates/base/.agents/skills/self-review/template.md
docs/reports/templates/review-report.md
templates/base/docs/reports/templates/review-report.md
"

for file in $report_template_files; do
  assert_line "$file has the reviewed commit" "- Reviewed commit:" "$file"
  assert_line "$file has the plan digest" "- Plan digest:" "$file"
  assert_line "$file has the findings table with the kind" \
    "| Severity | Kind | Finding | Evidence | Recommendation |" "$file"
  assert_line "$file has a place for fixed findings" "## Fixed findings" "$file"
  assert_line "$file has the criteria heading" "## Acceptance criteria" "$file"
  assert_line "$file has the criteria table" "| AC | Verdict | Evidence |" "$file"
  assert_joined_contains_exact "$file names the list of kinds" \
    "\"Finding kinds\" in docs/insights/README.md" "$file"
done

implementer_files="
.claude/agents/implementer.md
templates/base/.claude/agents/implementer.md
.codex/agents/implementer.toml
templates/base/.codex/agents/implementer.toml
"

for file in $implementer_files; do
  assert_contains "$file runs the mechanical self-check" "Mechanical self-check before commit" "$file"
  assert_joined_contains_exact "$file lists the five items in the canonical words" \
    "check five items: $mechanical_items (the handoff's files in scope)." "$file"
  assert_joined_contains_exact "$file reports an item it cannot fix" \
    "When an item cannot be fixed within scope, leave it and report it as found and not fixed, with the reason." "$file"
  assert_joined_contains_exact "$file stops before committing a secret it cannot remove" \
    "if a secret in the staged diff cannot be removed within scope, do not commit; unstage it and stop, and report its file and line, never its value." "$file"
  assert_joined_contains_exact "$file report contract gives a result per item" \
    "mechanical self-check result: for each of the five items, one of clean, fixed (what you fixed), or found and not fixed (what you found, and why it could not be fixed within scope)" "$file"
  assert_joined_contains_exact "$file report contract names a secret by file and line, not by value" \
    "why it could not be fixed within scope); name a secret by its file and line, never by its value" "$file"
  assert_joined_contains_exact "$file says why the checks matter without history" \
    "These are the checks \`/self-review\` leaves to the implementing side, so do not skip them." "$file"
  assert_joined_contains_exact "$file takes over a stopped slice's changes on a resume" \
    "If the handoff says it resumes a slice that stopped without a commit and names the uncommitted changes in your files in scope as that slice's own, those changes are yours: note them in your report and continue from them instead of stopping; they are staged and self-checked with the rest of the slice." "$file"
  assert_not_contains_any_case "$file has no change-history wording" "no longer" "$file"
  assert_not_contains_any_case "$file does not point at items by position" "first four" "$file"
done

printf '\n-- Summary --\n'
printf '  PASS: %d / %d\n' "$_pass" "$_total"
printf '  FAIL: %d\n' "$_fail"

if [ "$_fail" -gt 0 ]; then
  exit 1
fi
