#!/usr/bin/env sh
# Regression guard for /sync-docs: it searches for the docs a change left
# stale, edits docs only, and writes a report whose list of changed docs /pr
# can compare with what changed after the review.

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

# The rm on PATH can be a wrapper that waits for an answer: take the system's
# for the cleanup.
system_rm="$(PATH=/usr/bin:/bin; command -v rm)"
work_dir="$(mktemp -d "${TMPDIR:-/tmp}/ralph-sync-docs-scope.XXXXXX")"
trap '"$system_rm" -rf "$work_dir"' EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

# assert_says DESC TEXT FILE: case-sensitive, with line breaks and runs of
# spaces folded into one space, so a re-wrapped sentence still matches. The
# folded text is kept for the next call, which mostly asks for the same file.
folded_file=""
folded_text=""
assert_says() {
  if [ ! -f "$3" ]; then
    record_fail "$1 (no such file: $3)"
    return 0
  fi
  if [ "$3" != "$folded_file" ]; then
    folded_text="$(tr '\n' ' ' < "$3" | tr -s ' ')"
    folded_file="$3"
  fi
  case "$folded_text" in
    *"$2"*) record_pass "$1" ;;
    *) record_fail "$1 (missing: $2 in $3)" ;;
  esac
}

# assert_line DESC LINE FILE: case-sensitive; LINE is a whole line of FILE.
assert_line() {
  if [ -f "$3" ] && grep -Fxq -- "$2" "$3"; then
    record_pass "$1"
  else
    record_fail "$1 (missing line: $2 in $3)"
  fi
}

# assert_no_removed_phase FILE: FILE relies on neither /verify, /test, nor
# their agents: scripts/run-checks.sh and /self-review take their place. A path
# such as packs/languages/<lang>/verify.sh does not count, nor does the plain
# word: a language pack has a verifier too.
assert_no_removed_phase() {
  if [ ! -f "$1" ]; then
    record_fail "$1 relies on no removed phase (no such file)"
  elif grep -En -- '`(verifier|tester)`|(verifier|tester) (agent|subagent|seat|role)' "$1" ||
    grep -En -- '(^|[^[:alnum:]_/>-])/(verify|test)([^[:alnum:]_.-]|$)' "$1"; then
    record_fail "$1 relies on /verify, /test, or their agents (the lines above)"
  else
    record_pass "$1 relies on no removed phase"
  fi
}

# assert_same DESC EXPECTED ACTUAL
assert_same() {
  if [ "$2" = "$3" ]; then
    record_pass "$1"
  else
    record_fail "$1"
    printf '    expected:\n%s\n    actual:\n%s\n' "$2" "$3"
  fi
}

skill_files="
.claude/skills/sync-docs/SKILL.md
.agents/skills/sync-docs/SKILL.md
templates/base/.claude/skills/sync-docs/SKILL.md
templates/base/.agents/skills/sync-docs/SKILL.md
"

template_files="
.claude/skills/sync-docs/template.md
.agents/skills/sync-docs/template.md
templates/base/.claude/skills/sync-docs/template.md
templates/base/.agents/skills/sync-docs/template.md
"

agent_files="
.claude/agents/doc-maintainer.md
templates/base/.claude/agents/doc-maintainer.md
.codex/agents/doc-maintainer.toml
templates/base/.codex/agents/doc-maintainer.toml
"

printf '==> the skill\n'
for file in $skill_files; do
  assert_says "$file runs between the review and the cross-review" \
    "Invoked after /self-review and before /cross-review" "$file"
  assert_no_removed_phase "$file"
  assert_says "$file writes a report with nothing to fix too" \
    "Write the report even when no doc needed a fix." "$file"
  assert_says "$file yields to the caller's limits" \
    "Where they differ from this skill, the caller's limits win." "$file"
  assert_says "$file reports a stale doc it may not edit" \
    "A stale doc that a limit keeps you from editing goes into the report" "$file"

  # The search.
  assert_says "$file lists what the change touched" \
    "List every behavior, command, flag, settings key, default, path, and name that it added, altered, or removed." "$file"
  assert_says "$file lists the old names" \
    "For a name that is gone or was changed, list the old name too." "$file"
  assert_says "$file searches for each item" \
    "Search the docs for each item on the list, one at a time" "$file"
  assert_says "$file searches everywhere for a name that is gone" \
    "For a name that is gone, also search the whole repository" "$file"
  assert_says "$file decides on every hit" \
    "Read each place the search found, with the text around it. Fix it, or write down why it can stay." "$file"

  # Moved here from /verify.
  assert_says "$file checks for drift in docs, contracts, and rules" \
    "Check whether the behavior changes are reflected in docs, contracts, and rules." "$file"
  assert_says "$file counts a behavior no doc mentions as drift" \
    "A new behavior that no doc mentions is drift too" "$file"

  # Docs only.
  assert_says "$file reports stale code instead of fixing it" \
    "When you find one of them stale, do not fix it. Write it under \`## Stale, but not a doc\` in the report, and tell the caller." "$file"
  assert_says "$file says what a fix of code costs" \
    "the work would start again from \`./scripts/run-checks.sh\`" "$file"
  assert_says "$file writes what the code does" \
    "Write in a doc what the code does." "$file"
  assert_says "$file counts what it could not fix in its answer" \
    "End your answer to the caller with the number of things you did not fix, also when it is 0" "$file"
  assert_says "$file counts a .md a program can embed as code" \
    "a \`*.md\` in any other place, because a program can embed it" "$file"
  assert_says "$file keeps the plan's digest" \
    "In the plan, change only ticked boxes and \`## Progress checklist\`." "$file"
  assert_says "$file asks the script whether only docs changed" \
    "run \`./scripts/run-checks.sh --status\` again" "$file"
  assert_says "$file undoes every edit of code, not only the one named" \
    "It names only one of them, so repeat this until it exits 0 or gives another reason." "$file"
  # The docs of is_docs_path that are not a directory with a dot; those are
  # taken from the function below.
  assert_says "$file counts docs/ as docs" \
    "- everything in the root's \`docs/\`, and \`*.md\` in a \`docs/\` further down" "$file"
  assert_line "$file counts *.md in the root as docs" "- \`*.md\` in the root" "$file"
  assert_line "$file counts README.md, AGENTS.md, and CLAUDE.md as docs" \
    "- \`README.md\`, \`AGENTS.md\`, and \`CLAUDE.md\` in any directory" "$file"

  # The report.
  assert_says "$file names the report" "docs/reports/sync-docs-<date>-<slug>.md" "$file"
  assert_says "$file points at the template" "[template.md](template.md)" "$file"
  assert_says "$file lists paths as git prints them" \
    "one path per line from the root, as \`git diff --name-only\` prints it" "$file"
  assert_says "$file says who reads the list" \
    "\`/pr\` compares this list with the docs that changed after the review" "$file"
  assert_says "$file lists its own edits only" \
    "List only your own edits" "$file"
  assert_says "$file rewrites the report in a second run" \
    "rewrite the same report, with the day of this run on the \`- Date:\` line, and keep its file name on a later day too" "$file"
  assert_says "$file keeps the docs of an earlier run after the same review" \
    "keep the docs of the earlier run in \`## Changed docs\` when both runs have the same commit as \`Reviewed commit\`" "$file"
  assert_says "$file starts the list anew after a new review" \
    "After a new review, or with \`none\`, list only the docs of this run." "$file"
  assert_says "$file goes on without a self-review report" \
    "When there is no such report, do not stop: write \`none\` with the reason, and list the docs that this run changed." "$file"
  assert_says "$file leaves the commit to the caller" \
    "Do not commit. The caller commits the edited docs, the report, and the insight event before \`/cross-review\`" "$file"

  # The checks the skill had before.
  for heading in "## Product-level sync" "## Harness-internal sync"; do
    assert_line "$file keeps \"$heading\"" "$heading" "$file"
  done
  for item in "Skills added/removed/renamed" "Hooks added/removed" "Rules added/removed" \
    "Language packs added/removed" "Scripts added/removed" "Quality gates changed" "PR skill consistency"; do
    assert_says "$file keeps the check \"$item\"" "- **$item**: " "$file"
  done
done

# The skill's list of docs is is_docs_path of run-checks.sh. The directories
# come from the function, so one that is added there has to be added here.
docs_dirs="$(sed -n '/^is_docs_path() {/,/^}/p' scripts/run-checks.sh |
  grep -Eo '\*/\.[a-z]+/\*\.md' | sed 's|^\*/||; s|\*\.md$||' | sort -u)"
if [ -n "$docs_dirs" ]; then
  record_pass "run-checks.sh names the directories whose .md files are docs"
else
  record_fail "run-checks.sh names no directory whose .md files are docs (is_docs_path was not found)"
fi
for file in $skill_files; do
  for dir in $docs_dirs; do
    assert_says "$file counts *.md under $dir as docs" "\`$dir\`" "$file"
  done
done

printf '==> the search command\n'
# search_command FILE: the first fenced block that holds git grep.
search_command() {
  awk '
    /^[[:space:]]*```/ {
      if (inside && block ~ /git grep/) { printf "%s", block; exit }
      inside = !inside; block = ""; next
    }
    inside { block = block $0 "\n" }
  ' "$1"
}

# A small repository: every file holds the word, and the names say which ones
# the search has to find.
repo="$work_dir/repo"
mkdir -p "$repo"
git -C "$repo" init -q
expected_hits="$work_dir/expected"
: > "$expected_hits"
# put FOUND PATH
put() {
  mkdir -p "$repo/$(dirname "$2")"
  printf 'before\nrun it with --old-flag here\nafter\n' > "$repo/$2"
  if [ "$1" = found ]; then printf '%s\n' "$2" >> "$expected_hits"; fi
}
put found README.md
put found docs/guide/setup.txt
put found docs/insights/README.md
put found docs/plans/active/2026-01-01-now.md
put found docs/reports/README.md
put found docs/reports/templates/test-report.md
put found .claude/skills/demo/SKILL.md
put found service/docs/api.md
put found internal/prompts/embedded.md
put left-out docs/reports/verify-2026-01-01-old.md
put left-out docs/evidence/verify-2026-01-01.log
put left-out docs/insights/events/2026-01-01-old.jsonl
put left-out docs/plans/archive/2026-01-01-old.md
put left-out src/main.go
git -C "$repo" add -A

for file in $skill_files; do
  command_text="$(search_command "$file" 2>/dev/null | sed 's/<word>/--old-flag/')"
  if [ -z "$command_text" ]; then
    record_fail "$file gives the search as a command (no fenced block with git grep)"
    continue
  fi
  printf '%s\n' "$command_text" > "$work_dir/search.sh"
  hits="$(cd "$repo" && sh "$work_dir/search.sh" 2>&1 | sed 's/:[0-9]*:.*//' | LC_ALL=C sort)" || true
  assert_same "$file finds the docs and leaves out the records and the code" \
    "$(LC_ALL=C sort "$expected_hits")" "$hits"
done

printf '==> the report template\n'
for file in $template_files; do
  for line in "- Date:" "- Plan:" "- Reviewed commit:" \
    "## Searched words" "| Word | What changed | Result |" \
    "## Changed docs" \
    "## Left as they are" "| Place | Why it can stay |" \
    "## Stale, but not a doc" "| Place | What is stale |"; do
    assert_line "$file has \"$line\"" "$line" "$file"
  done
  assert_says "$file asks for the form of git diff --name-only" "git diff --name-only" "$file"
done

printf '==> the agent\n'
for file in $agent_files; do
  assert_says "$file searches for each thing the change touched" \
    "Search the docs for each one" "$file"
  assert_says "$file looks for the old names" "old names included" "$file"
  assert_says "$file edits docs only" "Edit docs only." "$file"
  assert_says "$file reports stale code" "do not fix it: report it" "$file"
  assert_says "$file writes a report with nothing to fix too" \
    "even when no doc needed a fix" "$file"
  assert_no_removed_phase "$file"
done
for file in .claude/agents/doc-maintainer.md templates/base/.claude/agents/doc-maintainer.md; do
  assert_line "$file keeps its name" "name: doc-maintainer" "$file"
done
for file in .codex/agents/doc-maintainer.toml templates/base/.codex/agents/doc-maintainer.toml; do
  assert_line "$file keeps its name" 'name = "doc-maintainer"' "$file"
done

printf '\n-- Summary --\n'
printf '  PASS: %s / %s\n' "$_pass" "$_total"
printf '  FAIL: %s\n' "$_fail"

if [ "$_fail" -ne 0 ]; then
  exit 1
fi
