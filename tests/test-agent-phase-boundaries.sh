#!/usr/bin/env sh
# tests/test-agent-phase-boundaries.sh — scripts/run-checks.sh runs the static
# checks and the tests of the standard flow, and no agent or skill does. So the
# agents verifier and tester, the skills /verify and /test, and the templates of
# their reports are gone from every face (.claude, .codex or .agents, and their
# templates/base copies), the agents that remain are still there, and neither
# they, the rules on delegation and on the order, nor the skills and templates
# that follow the order, nor the docs that describe it hand work to the removed
# ones. The rule on the order and README.md say which two scripts run only the
# static checks or only the tests.
#
# What the reviewer and the doc-maintainer may do is in
# tests/test-self-review-scope.sh and tests/test-sync-docs-scope.sh.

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

# assert_contains DESC NEEDLE FILE: case-sensitive, on the file with its line
# breaks folded into spaces, so a re-wrapped sentence still matches.
assert_contains() {
  if [ -f "$3" ] && tr '\n' ' ' < "$3" | tr -s ' ' | grep -Fq -- "$2"; then
    record_pass "$1"
  else
    record_fail "$1 (missing: $2 in $3)"
  fi
}

# assert_no_files DESC PATH: PATH is no file and holds none. An empty directory
# is fine: `ralph upgrade` and git can leave one.
assert_no_files() {
  if [ ! -e "$2" ] && [ ! -L "$2" ]; then
    record_pass "$1"
  elif _found="$(find "$2" ! -type d)" && [ -z "$_found" ]; then
    record_pass "$1"
  else
    record_fail "$1 (found: $(printf '%s' "$_found" | tr '\n' ' '))"
  fi
}

# assert_no_name DESC NAMES DIR: no file under DIR has a `name` of NAMES (an
# extended regular expression) in its frontmatter or TOML, whatever the file is
# called.
assert_no_name() {
  if [ ! -d "$3" ]; then
    record_fail "$1 (no such directory: $3)"
  elif grep -rnE -- "^name *[:=] *\"?($2)\"? *\$" "$3"; then
    record_fail "$1 (the lines above)"
  else
    record_pass "$1"
  fi
}

# assert_hands_no_work FILE: FILE names neither removed agent nor removed skill.
# A path such as tests/test-x.sh or run-test.sh does not count.
assert_hands_no_work() {
  if [ ! -f "$1" ]; then
    record_fail "$1 is missing"
  elif grep -Enw -- 'verifier|tester' "$1" ||
    grep -En -- '(^|[^[:alnum:]_/.-])[/$](verify|test)([^[:alnum:]_/-]|$)' "$1"; then
    record_fail "$1 hands work to a removed agent or skill (the lines above)"
  else
    record_pass "$1 is there and hands no work to a removed agent or skill"
  fi
}

printf '== The removed agents, skills, and report templates ==\n'
for side in "" templates/base/; do
  for agent in verifier tester; do
    assert_no_files "${side}.claude/agents has no $agent" "${side}.claude/agents/$agent.md"
    assert_no_files "${side}.codex/agents has no $agent" "${side}.codex/agents/$agent.toml"
  done
  for face in .claude .codex; do
    assert_no_name "${side}$face/agents has no agent named verifier or tester" 'verifier|tester' "${side}$face/agents"
  done
  for face in .claude .agents; do
    for skill in verify test; do
      assert_no_files "${side}$face/skills has no $skill" "${side}$face/skills/$skill"
    done
    assert_no_name "${side}$face/skills has no skill named verify or test" 'verify|test' "${side}$face/skills"
  done
  for report in verify test; do
    assert_no_files "${side}docs/reports/templates has no $report-report.md" "${side}docs/reports/templates/$report-report.md"
  done
done

printf '\n== The agents that remain ==\n'
for side in "" templates/base/; do
  for agent in implementer reviewer doc-maintainer; do
    assert_hands_no_work "${side}.claude/agents/$agent.md"
    assert_hands_no_work "${side}.codex/agents/$agent.toml"
  done
done

printf '\n== The rules on delegation ==\n'
for side in "" templates/base/; do
  policy="${side}.claude/rules/ralph/subagent-policy.md"
  routing="${side}.claude/rules/ralph/model-routing.md"
  assert_hands_no_work "$policy"
  assert_hands_no_work "$routing"
  # shellcheck disable=SC2016 # the backticks are Markdown
  assert_contains "$policy says that a script runs the checks" \
    'runs the static checks (`./scripts/run-static-verify.sh`) and the tests (`./scripts/run-test.sh`), and no subagent does' "$policy"
  # shellcheck disable=SC2016 # the backticks are Markdown
  assert_contains "$routing says that a script runs the checks" \
    'No model runs the static checks or the tests: `./scripts/run-checks.sh` does.' "$routing"
done

printf '\n== The order, and the skills that follow it ==\n'
for side in "" templates/base/; do
  pipeline="${side}.claude/rules/ralph/post-implementation-pipeline.md"
  assert_hands_no_work "$pipeline"
  # shellcheck disable=SC2016 # the backticks are Markdown
  assert_contains "$pipeline says how to run only the static checks" \
    'To run only the static checks, run `./scripts/run-static-verify.sh`' "$pipeline"
  # shellcheck disable=SC2016 # the backticks are Markdown
  assert_contains "$pipeline says how to run only the tests" \
    'to run only the tests, run `./scripts/run-test.sh`' "$pipeline"
  for face in .claude .agents; do
    for file in implement/SKILL.md cross-review/SKILL.md pr/SKILL.md pr/template.md plan/template.md; do
      assert_hands_no_work "${side}$face/skills/$file"
    done
  done
  assert_hands_no_work "${side}docs/plans/templates/feature-plan.md"
  assert_hands_no_work "${side}docs/reports/templates/cross-review-triage-report.md"
done

printf '\n== The docs that describe the order ==\n'
# shellcheck disable=SC2016 # the backticks are Markdown
assert_contains "README.md says how to run only the static checks" \
  'To run only the static checks, run `./scripts/run-static-verify.sh`' README.md
# shellcheck disable=SC2016 # the backticks are Markdown
assert_contains "README.md says how to run only the tests" \
  'to run only the tests, run `./scripts/run-test.sh`' README.md
# README.md and docs/quality/quality-gates.md also call the scripts of the
# language packs verifiers, so they are not in this list.
for side in "" templates/base/; do
  for file in AGENTS.md .ralph/core/AGENTS.core.md .claude/rules/ralph/ralph-workflow.md \
    .claude/rules/ralph/git-commit-strategy.md .claude/hooks/post_tool_failure_feedback.sh \
    .claude/skills/audit-harness/SKILL.md .agents/skills/audit-harness/SKILL.md \
    .codex/AGENTS.override.md .codex/README.md docs/quality/definition-of-done.md \
    docs/recipes/codex-setup.md docs/reports/README.md; do
    assert_hands_no_work "$side$file"
  done
  # shellcheck disable=SC2016 # the backticks are Markdown
  for script in HARNESS_VERIFY_MODE=static HARNESS_VERIFY_MODE=test; do
    assert_contains "${side}docs/quality/quality-gates.md: run-checks.sh runs the wrapper for $script" \
      "wrapper for \`$script ./scripts/run-verify.sh\`, changed-language scope by default, used by \`./scripts/run-checks.sh\`" \
      "${side}docs/quality/quality-gates.md"
  done
  # shellcheck disable=SC2016 # the backticks are Markdown
  assert_contains "${side}docs/reports/README.md names the report of the checks" \
    '- `checks-YYYY-MM-DD-short-slug.md`' "${side}docs/reports/README.md"
done
assert_hands_no_work docs/architecture/repo-map.md
# shellcheck disable=SC2016 # the backticks are Markdown
assert_contains "docs/architecture/repo-map.md says what run-checks.sh does" \
  '`run-checks.sh` runs the static checks and the tests' docs/architecture/repo-map.md

printf '\n-- Summary --\n'
printf '  PASS: %d / %d\n' "$_pass" "$_total"
printf '  FAIL: %d\n' "$_fail"

if [ "$_fail" -gt 0 ]; then
  exit 1
fi
