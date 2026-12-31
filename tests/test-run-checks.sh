#!/usr/bin/env bash
# tests/test-run-checks.sh -- scripts/run-checks.sh: one run of the static
# checks and the tests leaves a report, two insight events, and a result bound
# to the commit, --status says whether that result still holds, and --pr-gate
# whether the pull request may be made (plan 2026-12-31-scripted-checks, slices
# S1, S2, and S4).
#
# Every case works in its own copy of a small repository whose
# run-static-verify.sh and run-test.sh are stand-ins (write_stub), so no check
# of this repository runs. The stand-ins do what the STUB_* variables say.
# detect-changed-languages.sh, insights-append.sh, and plan-visual.sh are this
# repository's.
#
# The fixture: branch main holds a Go module, docs, a skill, and one plan; the
# branch feat/7/demo changes main.go, so the detector answers scope=changed,
# languages=golang, golang_roots=. on it.
set -u

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RUN_CHECKS="$REPO_ROOT/scripts/run-checks.sh"

if [ ! -x "$RUN_CHECKS" ]; then
  echo "FAIL: $RUN_CHECKS not found or not executable"
  exit 1
fi

# Nothing comes from the caller: run-test.sh exports the scope and the mode,
# and CI sets GITHUB_BASE_REF.
unset GITHUB_BASE_REF RALPH_VERIFY_SCOPE HARNESS_VERIFY_MODE RALPH_VERIFY_PROJECT_ROOTS

pass_count=0
fail_count=0

pass() {
  pass_count=$((pass_count + 1))
  printf '  PASS: %s\n' "$1"
}

fail() {
  fail_count=$((fail_count + 1))
  printf '  FAIL: %s\n' "$1"
}

assert_eq() { # <name> <want> <got>
  if [ "$2" = "$3" ]; then
    pass "$1"
  else
    fail "$1"
    printf '    want: %s\n     got: %s\n' "$2" "$3"
  fi
}

assert_has() { # <name> <needle> <text>
  case "$3" in
    *"$2"*) pass "$1" ;;
    *)
      fail "$1"
      printf '    missing: %s\n    in: %s\n' "$2" "$3"
      ;;
  esac
}

assert_lacks() { # <name> <needle> <text>
  case "$3" in
    *"$2"*)
      fail "$1"
      printf '    unexpected: %s\n    in: %s\n' "$2" "$3"
      ;;
    *) pass "$1" ;;
  esac
}

assert_file() { if [ -f "$2" ]; then pass "$1"; else fail "$1 (missing: $2)"; fi; }
assert_absent() { if [ -e "$2" ]; then fail "$1 (exists: $2)"; else pass "$1"; fi; }

# The rm on PATH can be a wrapper that runs the next rm on PATH: take the
# system's for the cleanup and for the PATH without jq.
system_rm="$(PATH=/usr/bin:/bin; command -v rm)"

workdir="$(mktemp -d "${TMPDIR:-/tmp}/test-run-checks.XXXXXX")"
workdir="$(cd "$workdir" && pwd -P)"
cleanup() {
  # A case that failed midway can leave its stand-in waiting.
  : > "$workdir/release-all"
  "$system_rm" -rf "$workdir"
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

# Pin git away from the developer's own configuration (global hooks included).
mkdir -p "$workdir/home"
export HOME="$workdir/home"
export GIT_CONFIG_GLOBAL="$workdir/home/.gitconfig" GIT_CONFIG_SYSTEM=/dev/null
export GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0
unset XDG_CONFIG_HOME
git config --global user.name "Ralph Test"
git config --global user.email "ralph-test@example.com"
git config --global init.defaultBranch main
git config --global advice.detachedHead false
git config --global commit.gpgsign false

# --- the fixture -------------------------------------------------------------

# write_stub <path> <STATIC|TEST> <static|test> -- a stand-in for a wrapper of
# run-verify.sh. It writes a log, prints the "Evidence saved to:" line, and
# exits with STUB_<KIND>_RC. STUB_<KIND>_DO is run first, in the repository.
write_stub() {
  cat > "$1" <<EOF
#!/usr/bin/env sh
printf '$3\n' >> "\${STUB_CALLS:-/dev/null}"
mkdir -p docs/evidence
log="\${STUB_$2_LOG-docs/evidence/verify-stub-$3.log}"
eval "\${STUB_$2_DO:-:}"
echo "$3 output line: /Users/someone/private"
if [ -n "\$log" ]; then
  {
    echo "$3 log first line"
    awk 'BEGIN { for (i = 1; i <= 80; i++) print "$3 log line " i }'
    printf '%s\n' "\${STUB_$2_SAYS:-}"
  } > "\$log"
  echo ""
  echo "Evidence saved to: \$log"
fi
exit "\${STUB_$2_RC:-0}"
EOF
  chmod +x "$1"
}

base="$workdir/base"
mkdir -p "$base/scripts" "$base/docs/plans/active" "$base/docs/reports/templates" \
  "$base/internal/org/prompts" "$base/packs/languages/golang" "$base/.claude/skills/demo"
cp "$RUN_CHECKS" "$REPO_ROOT/scripts/detect-changed-languages.sh" \
  "$REPO_ROOT/scripts/insights-append.sh" "$REPO_ROOT/scripts/plan-visual.sh" "$base/scripts/"
write_stub "$base/scripts/run-static-verify.sh" STATIC static
write_stub "$base/scripts/run-test.sh" TEST test
(
  cd "$base" || exit 1
  printf '.harness/state/\ndocs/evidence/*.log\nignored/\n' > .gitignore
  printf '# demo\n' > README.md
  printf 'module example.com/demo\n' > go.mod
  printf 'package main\n\nfunc main() {}\n' > main.go
  printf 'the prompt\n' > internal/org/prompts/leader.md
  printf 'the guide\n' > docs/guide.md
  printf 'reports\n' > docs/reports/README.md
  printf 'template\n' > docs/reports/templates/checks.md
  printf 'pack\n' > packs/languages/golang/README.md
  printf 'skill\n' > .claude/skills/demo/SKILL.md
  printf '# plan\n' > docs/plans/active/2026-12-31-demo-plan.md
  git init -q
  git add -A
  git commit -q -m 'initial'
  git checkout -q -b feat/7/demo
  printf 'package main\n\nfunc main() { println("demo") }\n' > main.go
  git commit -q -am 'change main.go'
) || exit 1

today() { date -u '+%Y-%m-%d'; }

# new_repo -- copies the fixture to a new directory; sets repo and its paths.
repo_count=0
new_repo() {
  repo_count=$((repo_count + 1))
  repo="$lane_dir/repo-$repo_count"
  cp -R "$base" "$repo"
  state="$repo/.harness/state/standard-pipeline"
  result="$state/checks-result"
  lock="$state/checks.lock"
  calls="$lane_dir/calls-$repo_count"
  : > "$calls"
}

# run [VAR=value ...] [-- arg ...] -- runs run-checks.sh in $repo; sets rc and
# out (stdout and stderr).
run() {
  local vars=()
  while [ $# -gt 0 ] && [ "$1" != "--" ]; do
    vars+=("$1")
    shift
  done
  [ $# -eq 0 ] || shift
  rc=0
  out="$(cd "$repo" && env STUB_CALLS="$calls" ${vars[@]+"${vars[@]}"} ./scripts/run-checks.sh "$@" 2>&1)" || rc=$?
}

commit_all() { (cd "$repo" && git add -A && git commit -q -m "$1"); }
value() { sed -n "s/^$1=//p" "$result"; }
report_path() { printf '%s/docs/reports/checks-%s-%s.md' "$repo" "$(today)" "$1"; }
events() { cat "$repo/docs/insights/events/"*.jsonl 2>/dev/null; }
event_field() { events | jq -r "$1" | tr '\n' ' ' | sed 's/ $//'; }

# wait_for <file> -- waits up to 20 s for a file to appear.
wait_for() {
  local i=0
  while [ ! -e "$1" ] && [ "$i" -lt 200 ]; do
    sleep 0.1
    i=$((i + 1))
  done
  [ -e "$1" ]
}

# refused <name> <path> -- the run is refused, names <path>, and runs nothing.
refused() {
  : > "$calls"
  run
  assert_eq "$1: exit 2" 2 "$rc"
  assert_has "$1: the path is listed" "$2" "$out"
  assert_eq "$1: no check ran" "" "$(cat "$calls")"
}

# holds / is_stale <name> [<text in the reason>]
holds() {
  run -- --status
  assert_eq "$1: --status 0" 0 "$rc"
  [ "$rc" -eq 0 ] || printf '    said: %s\n' "$out"
}
is_stale() {
  run -- --status
  assert_eq "$1: --status 1" 1 "$rc"
  assert_has "$1: the reason" "${2:-stale}" "$out"
}

# start <shell or ""> [VAR=value ...] -- starts a run in $repo in its own
# process group; sets job (its pid and process group id).
start() {
  local shell="$1"
  shift
  set -m
  if [ -n "$shell" ]; then
    (cd "$repo" && exec env STUB_CALLS="$calls" "$@" "$shell" ./scripts/run-checks.sh) > "$repo.out" 2>&1 &
  else
    (cd "$repo" && exec env STUB_CALLS="$calls" "$@" ./scripts/run-checks.sh) > "$repo.out" 2>&1 &
  fi
  job=$!
  set +m
}
# Holds the stand-in until $repo.release or release-all exists.
hold='touch "$STUB_HELD"; i=0; while [ ! -e "$STUB_HELD.release" ] && [ ! -e "'"$workdir"'/release-all" ] && [ "$i" -lt 300 ]; do sleep 0.1; i=$((i + 1)); done'

# What run-verify.sh says last when a docs-only change ran no verifier.
docs_only_line="No language verifier ran. The changes are docs or ralph scaffold files only."

# --- cases -------------------------------------------------------------------
# Each case makes its own repositories, so the lanes below can run at once.

case_usage() {
  echo "==> usage"
  new_repo
  run -- --pr-gates
  assert_eq "an unknown argument: exit 2" 2 "$rc"
  assert_has "an unknown argument is named" "unknown argument: --pr-gates" "$out"
  run -- --status extra
  assert_eq "a second argument: exit 2" 2 "$rc"
  run -- --pr-gate extra
  assert_eq "--pr-gate with a second argument: exit 2" 2 "$rc"
  assert_has "--pr-gate with a second argument: it is named" "unknown argument: extra" "$out"
  run -- --help
  assert_eq "--help exits 0" 0 "$rc"
  assert_has "--help shows --status" "--status" "$out"
  assert_has "--help shows --pr-gate" "--pr-gate" "$out"
  assert_eq "none of them ran a check" "" "$(cat "$calls")"

  echo "==> no result yet"
  run -- --status
  assert_eq "--status with no result: exit 1" 1 "$rc"
  assert_has "--status with no result says so" "no result" "$out"
}

case_pass() {
  echo "==> both checks pass"
  new_repo
  head_sha="$(git -C "$repo" rev-parse HEAD)"
  run
  assert_eq "both pass: exit 0" 0 "$rc"
  assert_eq "the static checks run first, then the tests" "static test" "$(tr '\n' ' ' < "$calls" | sed 's/ $//')"
  report="$(report_path demo-plan)"
  assert_file "the report is docs/reports/checks-<date>-<slug>.md" "$report"
  report_text="$(cat "$report")"
  assert_has "the report names the commit" "$head_sha" "$report_text"
  assert_has "the report says pass" "- Verdict: pass" "$report_text"
  assert_has "the report names the log of the static checks" "docs/evidence/verify-stub-static.log" "$report_text"
  assert_has "the report names the log of the tests" "docs/evidence/verify-stub-test.log" "$report_text"
  assert_has "the report names the scope" "golang_roots=." "$report_text"
  assert_lacks "the report holds no output of the checks" "output line" "$report_text"
  assert_lacks "the report holds no local path" "$workdir" "$report_text"
  assert_eq "two events, verify then test" "verify test" "$(event_field .phase)"
  assert_eq "both events say pass" "pass pass" "$(event_field .verdict)"
  assert_eq "both events have source pipeline" "pipeline pipeline" "$(event_field .source)"
  assert_eq "both events carry the plan's slug" "demo-plan demo-plan" "$(event_field .slug)"
  assert_eq "both events are of the standard flow" "standard standard" "$(event_field .flow)"
  assert_eq "with no state files the events are of cycle 1" "1 1" "$(event_field .cycle)"
  assert_eq "result: verdict" pass "$(value verdict)"
  assert_eq "result: commit" "$head_sha" "$(value commit)"
  assert_eq "result: static_exit" 0 "$(value static_exit)"
  assert_eq "result: test_exit" 0 "$(value test_exit)"
  assert_eq "result: static_log" docs/evidence/verify-stub-static.log "$(value static_log)"
  assert_eq "result: test_log" docs/evidence/verify-stub-test.log "$(value test_log)"
  assert_eq "result: requested_scope" changed "$(value requested_scope)"
  assert_eq "result: detected_golang_roots" . "$(value detected_golang_roots)"
  assert_eq "result: report" "docs/reports/checks-$(today)-demo-plan.md" "$(value report)"
  assert_absent "the lock is gone after the run" "$lock"
  assert_eq "no temporary file is left" "" "$(command ls -A "$TMPDIR")"
  assert_eq "nothing but the result is left in the state directory" checks-result "$(command ls -A "$state")"
  assert_lacks "the terminal does not show the checks' output" "output line" "$out"
  assert_lacks "the terminal does not show the log of a check that passed" "log line" "$out"
  assert_has "the terminal says where the slug came from" "Slug: demo-plan (from the only plan in docs/plans/active)" "$out"
  run -- --status
  assert_eq "--status right after a pass: exit 0" 0 "$rc"
  assert_eq "--status prints one line" 1 "$(printf '%s\n' "$out" | wc -l | tr -d ' ')"
  mkdir -p "$repo/sub"
  rc=0
  (cd "$repo/sub" && ../scripts/run-checks.sh --status) >/dev/null 2>&1 || rc=$?
  assert_eq "--status works from a subdirectory" 0 "$rc"

  echo "==> a second run on the same day, in cycle 2"
  printf '{"plan_path":"/x/p.md"}\n' > "$state/active-plan.json"
  printf '{"plan_path":"/x/p.md","cycle":2}\n' > "$state/cycle-count.json"
  run STUB_TEST_RC=1
  assert_eq "the second run fails: exit 1" 1 "$rc"
  assert_has "the same report is overwritten" "- Verdict: fail" "$(cat "$report")"
  assert_eq "one report file" 1 "$(find "$repo/docs/reports" -maxdepth 1 -name 'checks-*' | wc -l | tr -d ' ')"
  assert_eq "the events are added, of cycle 2" "1 1 2 2" "$(event_field .cycle)"
  assert_eq "the second run's events: verify pass, test fail" "pass pass pass fail" "$(event_field .verdict)"
}

case_fail() {
  echo "==> a check fails"
  new_repo
  run STUB_STATIC_RC=1
  assert_eq "static fails: exit 1" 1 "$rc"
  assert_eq "static fails: the tests still run" "static test" "$(tr '\n' ' ' < "$calls" | sed 's/ $//')"
  assert_eq "static fails: events" "fail pass" "$(event_field .verdict)"
  assert_eq "static fails: result" "fail 1 0" "$(value verdict) $(value static_exit) $(value test_exit)"
  assert_has "static fails: the end of its log is shown" "static log line 80" "$out"
  assert_eq "static fails: 60 lines of the log are shown" 60 "$(printf '%s\n' "$out" | sed -n '/^---- last 60 lines/,/^---- end/p' | sed '1d;$d' | wc -l | tr -d ' ')"
  assert_lacks "static fails: the start of its log is not shown" "static log first line" "$out"
  assert_lacks "static fails: the log of the tests is not shown" "test log line" "$out"
  run -- --status
  assert_eq "--status after a failed run: exit 1" 1 "$rc"
  assert_has "--status after a failed run says failed" "failed" "$out"
  new_repo
  run STUB_TEST_RC=1
  assert_eq "tests fail: exit 1" 1 "$rc"
  assert_eq "tests fail: events" "pass fail" "$(event_field .verdict)"
  new_repo
  run STUB_STATIC_RC=1 STUB_TEST_RC=3
  assert_eq "both fail: exit 1" 1 "$rc"
  assert_eq "both fail: events" "fail fail" "$(event_field .verdict)"
  assert_has "both fail: static log shown" "static log line 80" "$out"
  assert_has "both fail: test log shown" "test log line 80" "$out"
}

case_no_verifier() {
  echo "==> no verifier ran for a code change (exit code 2)"
  new_repo
  run STUB_TEST_RC=2
  report_text="$(cat "$(report_path demo-plan)")"
  assert_eq "no test ran: exit 2" 2 "$rc"
  assert_eq "no test ran: result" "fail 0 2" "$(value verdict) $(value static_exit) $(value test_exit)"
  assert_eq "no test ran: events" "pass fail" "$(event_field .verdict)"
  assert_has "no test ran: the terminal says where to add one" ".ralph/local/test.d/" "$out"
  assert_has "no test ran: the report says where to add one" ".ralph/local/test.d/" "$report_text"
  assert_lacks "no test ran: the terminal does not name verify.d" ".ralph/local/verify.d/" "$out"
  assert_lacks "no test ran: the report does not name verify.d" ".ralph/local/verify.d/" "$report_text"
  run -- --status
  assert_eq "no test ran: --status exits 1" 1 "$rc"
  new_repo
  run STUB_STATIC_RC=2
  assert_eq "no static check ran: exit 2" 2 "$rc"
  assert_has "no static check ran: the terminal names verify.d" ".ralph/local/verify.d/" "$out"
  assert_lacks "no static check ran: the terminal does not name test.d" ".ralph/local/test.d/" "$out"
  new_repo
  run STUB_STATIC_RC=2 STUB_TEST_RC=1
  assert_eq "no static check ran and the tests fail: 1 wins" 1 "$rc"
  assert_has "no static check ran and the tests fail: verify.d is named" ".ralph/local/verify.d/" "$out"
}

case_docs_only() {
  echo "==> a docs-only change with no check to run"
  new_repo
  run STUB_STATIC_SAYS="$docs_only_line" STUB_TEST_SAYS="$docs_only_line"
  assert_eq "docs only: exit 0" 0 "$rc"
  assert_eq "docs only: the report says for both that no check ran" 2 "$(grep -c 'pass (no check ran: docs-only change)' "$(report_path demo-plan)")"
  assert_has "docs only: the terminal says so" "no check ran: docs-only change" "$out"
  run -- --status
  assert_eq "docs only: --status exits 0" 0 "$rc"
  new_repo
  run STUB_TEST_DO="echo '$docs_only_line'" STUB_TEST_SAYS="$docs_only_line
==> All verifiers passed."
  assert_eq "the sentence inside a test's output: exit 0" 0 "$rc"
  assert_lacks "the sentence inside a test's output does not count" "no check ran" "$out"
  if grep -Fq "echo \"$docs_only_line\"" "$REPO_ROOT/scripts/run-verify.sh"; then
    pass "run-verify.sh still prints the sentence run-checks.sh reads"
  else
    fail "run-verify.sh still prints the sentence run-checks.sh reads"
  fi
}

case_uncommitted() {
  echo "==> uncommitted changes"
  new_repo
  run
  printf '// more\n' >> "$repo/main.go"
  refused "a modified file" main.go
  assert_file "a refused run keeps the earlier result" "$result"
  assert_absent "a refused run leaves no lock" "$lock"
  git -C "$repo" checkout -q main.go
  printf 'x\n' > "$repo/new file.go"
  refused "an untracked file with a space in its name" "new file.go"
  mv "$repo/new file.go" "$repo/新しい.go"
  refused "an untracked file with a Japanese name" "新しい.go"
  mv "$repo/新しい.go" "$repo/$(printf 'a\nb.go')"
  refused "an untracked file with a line break in its name" 'a\nb.go'
  "$system_rm" "$repo/$(printf 'a\nb.go')"
  printf '// staged\n' >> "$repo/main.go"
  git -C "$repo" add main.go
  git -C "$repo" show HEAD:main.go > "$repo/main.go"
  refused "a staged change undone in the working tree" main.go
  git -C "$repo" reset -q --hard
  git -C "$repo" rm -q main.go
  refused "a staged deletion" main.go
  git -C "$repo" reset -q --hard
  git -C "$repo" mv main.go docs/evidence-main.go
  refused "code moved to docs/, staged" main.go
  git -C "$repo" reset -q --hard
  printf 'more\n' >> "$repo/docs/guide.md"
  refused "a modified doc (a doc is no record)" docs/guide.md
  git -C "$repo" reset -q --hard
  printf 'more\n' >> "$repo/docs/reports/README.md"
  refused "docs/reports/README.md is no record" docs/reports/README.md
  git -C "$repo" reset -q --hard
  printf 'more\n' >> "$repo/docs/reports/templates/checks.md"
  refused "docs/reports/templates/ holds no record" docs/reports/templates/checks.md
  git -C "$repo" reset -q --hard
  new_repo
  mkdir -p "$repo/docs/evidence" "$repo/docs/insights/events" "$repo/docs/plans/archive"
  printf 'x\n' > "$repo/docs/reports/self-review-2026-12-31-demo-plan.md"
  printf 'x\n' > "$repo/docs/evidence/shot.png"
  printf '{}\n' > "$repo/docs/insights/events/2026-12-31-other.jsonl"
  printf 'x\n' > "$repo/docs/plans/archive/2026-01-01-old.md"
  printf 'more\n' >> "$repo/docs/plans/active/2026-12-31-demo-plan.md"
  run
  assert_eq "uncommitted records do not refuse the run" 0 "$rc"
}

case_after_a_change() {
  echo "==> the result after a change"
  new_repo
  run
  cp "$repo/main.go" "$lane_dir/main.go.passed"
  printf '// more\n' >> "$repo/main.go"
  is_stale "one line of code, uncommitted" main.go
  commit_all 'one more line'
  is_stale "one line of code, committed" main.go
  cp "$lane_dir/main.go.passed" "$repo/main.go"
  is_stale "the code is back in the working tree, HEAD still differs" main.go
  commit_all 'back'
  holds "the code is back in a new commit"
  printf 'x\n' > "$repo/extra file.go"
  is_stale "an untracked code file" "extra file.go"
  "$system_rm" "$repo/extra file.go"
  printf 'more\n' >> "$repo/internal/org/prompts/leader.md"
  commit_all 'prompt'
  is_stale "an embedded .md under internal/" internal/org/prompts/leader.md
  git -C "$repo" reset -q --hard HEAD~1
  printf 'more\n' >> "$repo/README.md"
  printf 'more\n' >> "$repo/docs/guide.md"
  printf 'more\n' >> "$repo/.claude/skills/demo/SKILL.md"
  holds "docs, README.md, and a skill, uncommitted"
  commit_all 'docs, and the records of the run'
  holds "docs, README.md, a skill, and the records, committed"
  git -C "$repo" commit -q --amend -m 'another message'
  holds "a new commit with the same content"
  git -C "$repo" mv main.go docs/main.go
  commit_all 'move'
  is_stale "code moved to docs/" main.go
  git -C "$repo" reset -q --hard HEAD~1
  printf 'more\n' >> "$repo/packs/languages/golang/README.md"
  is_stale "a doc that turns the scope to full" scope
  git -C "$repo" reset -q --hard
  holds "the scope is back"

  echo "==> the base branch moves, HEAD does not"
  git -C "$repo" branch -f main HEAD
  is_stale "the same HEAD with another scope" scope
}

case_full_scope() {
  echo "==> a full-scope result does not depend on the base"
  new_repo
  run RALPH_VERIFY_SCOPE=full
  assert_eq "full scope: exit 0" 0 "$rc"
  assert_eq "full scope: recorded" full "$(value requested_scope)"
  commit_all 'records'
  git -C "$repo" branch -f main HEAD
  holds "full scope: the base moved"

  echo "==> which files count as docs"
  # The same repository: with a full-scope result only the paths decide.
  while read -r kind path; do
    [ -n "$kind" ] || continue
    mkdir -p "$(dirname "$repo/$path")"
    printf 'x\n' >> "$repo/$path"
    run -- --status
    case "$kind" in
      doc) assert_eq "a doc: $path" 0 "$rc" ;;
      code) assert_eq "not a doc: $path" 1 "$rc" ;;
    esac
    git -C "$repo" reset -q --hard
    git -C "$repo" clean -fdq
  done <<'EOF'
doc docs/config.yaml
doc docs/reports/README.md
doc docs/日本語 の文書.md
doc templates/base/docs/recipes/setup.md
code templates/base/docs/recipes/setup.sh
doc NOTES.md
code internal/NOTES.md
doc internal/org/README.md
doc templates/base/AGENTS.md
doc web/CLAUDE.md
code web/MY-README.md
doc .claude/rules/a.md
code .claude/settings.json
doc .agents/skills/a/SKILL.md
doc .codex/AGENTS.override.md
doc .ralph/core/AGENTS.core.md
doc .github/ISSUE_TEMPLATE/bug.md
code .github/workflows/verify.yml
doc templates/base/.claude/skills/a/SKILL.md
code packs/languages/golang/rule.md
code my.claude/a.md
code docsite/a.md
code README
EOF
}

case_commit_gone() {
  echo "==> the checked commit is gone"
  new_repo
  run
  gone="$(git -C "$repo" rev-parse HEAD)"
  commit_all 'records'
  git -C "$repo" reset -q --soft main
  git -C "$repo" commit -q -m 'squashed'
  holds "a squash with the same content"
  git -C "$repo" reflog expire --expire=now --all
  git -C "$repo" gc -q --prune=now
  if git -C "$repo" cat-file -e "$gone^{commit}" 2>/dev/null; then
    fail "fixture: the checked commit was pruned"
  else
    pass "fixture: the checked commit was pruned"
  fi
  is_stale "the checked commit was pruned"

  echo "==> a damaged result"
  printf 'verdict=pass\n' > "$result"
  is_stale "a result with no commit" "no result"
}

case_changed_during() {
  echo "==> the files change during the checks"
  new_repo
  run STUB_STATIC_DO='printf "x\n" >> main.go'
  assert_eq "a check changes a tracked file: exit 1" 1 "$rc"
  assert_has "a check changes a tracked file: named on the terminal" main.go "$out"
  assert_has "a check changes a tracked file: named in the report" main.go "$(cat "$(report_path demo-plan)")"
  assert_eq "a check changes a tracked file: both events fail" "fail fail" "$(event_field .verdict)"
  assert_eq "a check changes a tracked file: result" "fail 0 0" "$(value verdict) $(value static_exit) $(value test_exit)"
  git -C "$repo" checkout -q main.go
  run -- --status
  assert_eq "a check changed a tracked file, undone since: --status 1" 1 "$rc"
  new_repo
  run STUB_TEST_DO='printf "x\n" > "left behind.txt"' STUB_TEST_RC=2
  assert_eq "a check leaves an untracked file: 1 wins over 2" 1 "$rc"
  assert_has "a check leaves an untracked file: named" "left behind.txt" "$out"
  new_repo
  run STUB_TEST_DO='printf "x\n" > ignored-not; printf "x\n" >> docs/guide.md; git add -A; git commit -q -m during'
  assert_eq "HEAD moves during the checks: exit 1" 1 "$rc"
  assert_has "HEAD moves during the checks: said" "HEAD moved" "$out"
  assert_has "HEAD moves during the checks: the changed path is named" ignored-not "$out"
  assert_eq "HEAD moves during the checks: both events fail" "fail fail" "$(event_field .verdict)"
  new_repo
  run STUB_TEST_DO='printf "x\n" > docs/reports/walkthrough-x.md; mkdir -p ignored; printf "x\n" > ignored/x'
  assert_eq "a record or an ignored file written during the checks: exit 0" 0 "$rc"
}

case_interrupted() {
  echo "==> interrupted runs"

  for shell in "" dash; do
    label="${shell:-the shebang shell}"
    if [ -n "$shell" ] && ! command -v "$shell" >/dev/null 2>&1; then
      printf '  SKIP: interrupted under %s (not installed)\n' "$shell"
      continue
    fi
    new_repo
    run
    "$system_rm" "$(report_path demo-plan)"
    start "$shell" STUB_HELD="$repo.held" STUB_TEST_DO="$hold"
    if wait_for "$repo.held"; then pass "$label: the tests are running"; else fail "$label: the tests are running"; fi
    assert_absent "$label: the earlier result is gone once the run started" "$result"
    kill -TERM -- "-$job"
    rc=0
    wait "$job" || rc=$?
    assert_eq "$label: TERM ends the run with 143" 143 "$rc"
    assert_absent "$label: an interrupted run leaves no result" "$result"
    assert_absent "$label: an interrupted run leaves no lock" "$lock"
    assert_absent "$label: an interrupted run writes no report" "$(report_path demo-plan)"
    assert_eq "$label: an interrupted run leaves no temporary file" "" "$(command ls -A "$TMPDIR")"
    run -- --status
    assert_eq "$label: --status after an interrupted run: exit 1" 1 "$rc"
    assert_has "$label: --status after an interrupted run" "no result" "$out"
  done
}

case_killed() {
  echo "==> a killed run leaves a lock with no owner"
  new_repo
  start "" STUB_HELD="$repo.held" STUB_STATIC_DO="$hold"
  wait_for "$repo.held" || fail "the static checks are running"
  kill -KILL -- "-$job"
  wait "$job" 2>/dev/null
  "$system_rm" -rf "$TMPDIR"
  mkdir -p "$TMPDIR"
  assert_file "the killed run's lock is there" "$lock/pid"
  run -- --status
  assert_eq "--status with an ownerless lock: exit 1" 1 "$rc"
  assert_has "--status with an ownerless lock says no result, not running" "no result" "$out"
  run
  assert_eq "the next run removes the lock and goes on" 0 "$rc"
  assert_absent "the lock is gone after it" "$lock"
}

case_two_runs() {
  echo "==> two runs at the same time"
  new_repo
  start "" STUB_HELD="$repo.held" STUB_STATIC_DO="$hold"
  first="$job"
  wait_for "$repo.held" || fail "the first run is running"
  : > "$calls"
  run
  assert_eq "the second run is refused: exit 2" 2 "$rc"
  assert_has "the second run names the first one's pid" "$first" "$out"
  assert_eq "the second run ran nothing" "" "$(cat "$calls")"
  assert_file "the second run leaves the first one's lock" "$lock/pid"
  run -- --status
  assert_eq "--status during a run: exit 1" 1 "$rc"
  assert_has "--status during a run says running" "running" "$out"
  touch "$repo.held.release"
  rc=0
  wait "$first" || rc=$?
  assert_eq "the first run ends with its own result" 0 "$rc"
  holds "after the first run"
}

case_takeover() {
  echo "==> several runs find the same ownerless lock"
  new_repo
  mkdir -p "$lock"
  (exit 0) &
  dead=$!
  wait "$dead"
  printf '%s\n' "$dead" > "$lock/pid"
  jobs_started=()
  for _ in 1 2 3 4 5; do
    start "" STUB_HELD="$repo.held" STUB_STATIC_DO="$hold"
    jobs_started+=("$job")
  done
  wait_for "$repo.held" || fail "one of the runs is running"
  sleep 1
  touch "$repo.held.release"
  codes=""
  for job in "${jobs_started[@]}"; do
    rc=0
    wait "$job" || rc=$?
    codes="$codes $rc"
  done
  assert_eq "exactly one of five runs takes the lock" "0 2 2 2 2" "$(printf '%s\n' $codes | sort -n | tr '\n' ' ' | sed 's/ $//')"
  assert_eq "the static checks ran once" 1 "$(grep -c static "$calls")"
}

case_other_locks() {
  echo "==> other locks"
  new_repo
  mkdir -p "$lock"
  run
  assert_eq "a lock with no pid (a run killed while taking it) is taken over" 0 "$rc"
  mkdir -p "$lock"
  : > "$lock/pid"
  run
  assert_eq "a pid file that another run has made but not filled: exit 2" 2 "$rc"
  assert_file "a pid file that another run has made is left alone" "$lock/pid"
  mkdir -p "$lock"
  printf '%s\n' "$$" > "$lock/pid"
  run
  assert_eq "a lock of a living process: exit 2" 2 "$rc"
  assert_has "a lock of a living process: the lock's path is named" "checks.lock" "$out"
}

case_no_jq_and_slug() {
  echo "==> no jq"
  # A PATH of stand-ins that run the real tools, without jq.
  no_jq="$lane_dir/no-jq"
  mkdir -p "$no_jq"
  for tool in sh bash env git date sed grep awk cat mkdir rmdir mv rm tail head sort mktemp find dirname basename wc tr sleep touch; do
    tool_path="$(command -v "$tool")"
    [ "$tool" != rm ] || tool_path="$system_rm"
    printf '#!/bin/sh\nexec "%s" "$@"\n' "$tool_path" > "$no_jq/$tool"
    chmod +x "$no_jq/$tool"
  done
  new_repo
  mkdir -p "$state"
  printf 'x\n' > "$repo/docs/plans/active/2026-12-30-other.md"
  commit_all 'a second plan'
  printf '{"plan_path": "%s", "branch": "feat/7/demo"}\n' "$repo/docs/plans/active/2026-12-30-other.md" > "$state/active-plan.json"
  run PATH="$no_jq"
  assert_eq "no jq: exit 0" 0 "$rc"
  assert_file "no jq: the report is written, its slug read from active-plan.json" "$(report_path other)"
  assert_eq "no jq: the result is written" pass "$(value verdict)"
  assert_eq "no jq: no event" "" "$(events)"
  assert_has "no jq: the terminal says so" "insight event not recorded" "$out"
  run PATH="$no_jq" -- --status
  assert_eq "no jq: --status exits 0" 0 "$rc"

  echo "==> the slug"
  report_text="$(cat "$(report_path other)")"
  assert_has "a pinned plan is named by its path in the repository" "docs/plans/active/2026-12-30-other.md" "$report_text"
  assert_lacks "a pinned plan's absolute path stays out of the report" "$workdir" "$report_text"
  run
  assert_has "a pinned plan wins over the plans on disk" "Slug: other (from active-plan.json)" "$out"
  "$system_rm" "$state/active-plan.json"
  run
  assert_has "two plans and none pinned: the branch" "Slug: demo (from the branch name)" "$out"
  assert_eq "two plans and none pinned: the run goes on" 0 "$rc"
  git -C "$repo" rm -q docs/plans/active/2026-12-30-other.md
  commit_all 'one plan'
  printf '{"plan_path": "/nowhere/docs/plans/active/2026-12-30-other.md"}\n' > "$state/active-plan.json"
  run
  assert_has "a pinned plan that is gone: the only plan" "Slug: demo-plan (from the only plan in docs/plans/active)" "$out"
  git -C "$repo" rm -q docs/plans/active/2026-12-31-demo-plan.md
  commit_all 'no plan'
  run
  assert_has "no plan: the branch" "Slug: demo (from the branch name)" "$out"
  assert_file "no plan: the report" "$(report_path demo)"
  git -C "$repo" checkout -q -b 'feat/7/日本 x@1' 2>/dev/null || git -C "$repo" checkout -q -b 'feat/7/日本x@1'
  run
  assert_has "no plan: characters a file name should not hold become -" "Slug: x-1 (from the branch name)" "$out"
  git -C "$repo" checkout -q --detach
  run
  assert_has "no plan and no branch: detached" "Slug: detached" "$out"
  assert_eq "no plan and no branch: the run goes on" 0 "$rc"
}

case_logs() {
  echo "==> logs"
  new_repo
  run STUB_STATIC_LOG=docs/evidence/verify-same.log STUB_TEST_LOG=docs/evidence/verify-same.log STUB_STATIC_RC=1
  static_log="$(value static_log)"
  assert_eq "both wrappers name one log: the tests keep it" docs/evidence/verify-same.log "$(value test_log)"
  if [ "$static_log" != docs/evidence/verify-same.log ] && grep -q 'static output line' "$repo/$static_log"; then
    pass "both wrappers name one log: the static output is kept beside it"
  else
    fail "both wrappers name one log: the static output is kept beside it ($static_log)"
  fi
  new_repo
  run STUB_TEST_LOG= STUB_TEST_RC=127
  assert_eq "a wrapper that names no log: exit 1" 1 "$rc"
  if grep -q 'test output line' "$repo/$(value test_log)"; then
    pass "a wrapper that names no log: its output is kept"
  else
    fail "a wrapper that names no log: its output is kept"
  fi
  assert_has "a wrapper that names no log: its output is shown" "test output line" "$out"

  echo "==> the report cannot be written"
  new_repo
  run
  mv "$(report_path demo-plan)" "$repo/docs/evidence/earlier-report.md"
  mkdir "$(report_path demo-plan)"
  run
  if [ "$rc" -ne 0 ]; then
    pass "no report: the run does not exit 0"
  else
    fail "no report: the run does not exit 0"
  fi
  assert_absent "no report: no result, although both checks passed" "$result"
  assert_absent "no report: the lock is gone" "$lock"
}

case_cannot_start() {
  echo "==> runs that cannot start"
  new_repo
  run RALPH_VERIFY_SCOPE=some
  assert_eq "an unknown scope: exit 2" 2 "$rc"
  assert_eq "an unknown scope: nothing ran" "" "$(cat "$calls")"
  "$system_rm" "$repo/scripts/run-test.sh"
  commit_all 'no run-test.sh'
  run
  assert_eq "no run-test.sh: exit 2" 2 "$rc"
  assert_has "no run-test.sh: named" scripts/run-test.sh "$out"
  assert_eq "no run-test.sh: nothing ran" "" "$(cat "$calls")"
  repo="$lane_dir/no-git"
  mkdir -p "$repo/scripts"
  cp "$RUN_CHECKS" "$repo/scripts/"
  run
  assert_eq "outside a git repository: exit 2" 2 "$rc"
  run -- --status
  assert_eq "outside a git repository: --status exits 1" 1 "$rc"
  run -- --pr-gate
  assert_eq "outside a git repository: --pr-gate exits 1" 1 "$rc"
  new_repo
  (cd "$repo" && git checkout -q --orphan empty && git rm -rqf --cached .)
  run
  assert_eq "a branch with no commit: exit 2" 2 "$rc"
}

# --- --pr-gate ---------------------------------------------------------------

# new_gate_repo [VAR=value ...] -- a repository in which --pr-gate passes: a
# plan with three acceptance criteria, a run that passed, with the variables,
# and a self-review of the same commit. Sets plan, review, and reviewed (the
# commit). After a run with RALPH_VERIFY_SCOPE=full the gate does not call the
# detector, which takes most of its time.
new_gate_repo() {
  new_repo
  plan="$repo/docs/plans/active/2026-12-31-demo-plan.md"
  cat > "$plan" <<'EOF'
# Demo plan

- Status: Approved

## Objective

```
## Acceptance criteria

- [ ] a box inside a code fence
```

## Acceptance criteria

<!-- - [ ] an example inside a comment -->
- [ ] the first
- [ ] the second, see [ ] in the text
- [the guide](docs/guide.md) is not a box

### More

  - [ ] the third, indented under a subheading

## Implementation outline

- [ ] not a criterion

## Progress checklist

- [ ] Review artifact created
EOF
  commit_all 'the plan'
  run "$@"
  reviewed="$(git -C "$repo" rev-parse HEAD)"
  review="$repo/docs/reports/self-review-2026-12-31-demo-plan.md"
  write_review
}

# write_review -- writes the good report, and a copy for review_with. It holds what must not count: rows in
# a comment and in a code fence, a table of counts, and the word CRITICAL in
# the text of a finding.
write_review() {
  cat > "$review" <<EOF
# Self-review report: demo-plan

- Date: 2026-12-31
- Reviewed commit: \`$reviewed\`
- Plan digest: \`$(cd "$repo" && ./scripts/plan-visual.sh digest "$plan")\`

## Findings

<!-- Severity is one of four words.
| CRITICAL | security | a row inside a comment | main.go:1 | none |
-->

| Severity | Kind | Finding | Evidence | Recommendation |
| --- | --- | --- | --- | --- |
| LOW | naming | the word CRITICAL in the text of a finding | main.go:3 | rename |
| MEDIUM | readability | a \\| b reads badly | main.go:3 | split |

## Acceptance criteria

<!-- | AC9 | not met | an example | -->

| AC | Verdict | Evidence |
| --- | --- | --- |
| AC1 | met | main.go:3 |
| AC2 | met | \`a \\| b\` in tests/demo.sh |
| AC3 | met | docs/evidence/verify-stub-test.log |

## Notes

\`\`\`inline code\`\`\` at the start of a line opens no fence.

\`\`\`
| Severity | Finding |
| --- | --- |
| CRITICAL | a row inside a code fence |
\`\`\`

| Severity | Count |
| --- | --- |
| CRITICAL | 0 |

## Recommendation

- Merge: yes
EOF
  cp "$review" "$lane_dir/good-review"
}

# gate_passes <name>; gate_fails <name> <text in the output> ...
gate_passes() {
  run -- --pr-gate
  assert_eq "$1: --pr-gate 0" 0 "$rc"
  [ "$rc" -eq 0 ] || printf '    said: %s\n' "$out"
}
gate_fails() {
  local name="$1" text
  shift
  run -- --pr-gate
  assert_eq "$name: --pr-gate 1" 1 "$rc"
  for text in "$@"; do assert_has "$name: says $text" "$text" "$out"; done
}

# review_with <sed script> -- the good report of the last write_review, changed.
review_with() {
  sed "$1" "$lane_dir/good-review" > "$review"
  if cmp -s "$lane_dir/good-review" "$review"; then fail "the sed script changed nothing: $1"; fi
}

# line_of <text> -- the first line of the report with <text>, as a reason names
# it: path and number.
line_of() {
  printf '%s:%s:' "${review#"$repo"/}" \
    "$(TEXT="$1" awk 'index($0, ENVIRON["TEXT"]) { print NR; exit }' "$review")"
}

case_gate_pass() {
  echo "==> --pr-gate: everything is in place"
  new_gate_repo
  git -C "$repo" status --porcelain > "$lane_dir/before"
  gate_passes "all in place"
  assert_has "all in place: says pass" "PR gate: pass" "$out"
  assert_has "all in place: names the report" "docs/reports/self-review-2026-12-31-demo-plan.md" "$out"
  assert_lacks "all in place: no doc is listed" "changed after" "$out"
  assert_eq "the gate writes nothing" "$(cat "$lane_dir/before")" "$(git -C "$repo" status --porcelain)"
  assert_eq "the gate leaves no temporary file" "" "$(command ls -A "$TMPDIR")"
  if command -v dash >/dev/null 2>&1; then
    rc=0
    (cd "$repo" && dash ./scripts/run-checks.sh --pr-gate) >/dev/null 2>&1 || rc=$?
    assert_eq "all in place, under dash: --pr-gate 0" 0 "$rc"
  fi
  rc=0
  (cd "$repo/docs" && ../scripts/run-checks.sh --pr-gate) >/dev/null 2>&1 || rc=$?
  assert_eq "all in place, from a subdirectory: --pr-gate 0" 0 "$rc"

  sed 's/^\( *- \)\[ \]/\1[x]/' "$plan" > "$lane_dir/plan"
  cat "$lane_dir/plan" > "$plan"
  printf -- '- [x] another step\n' >> "$plan"
  gate_passes "the boxes are ticked and the progress is written"
  commit_all 'records'
  gate_passes "the records are committed"
  assert_lacks "a record is not listed as a changed doc" "changed after" "$out"

  printf 'more\n' >> "$repo/docs/guide.md"
  commit_all 'the guide'
  printf 'more\n' >> "$repo/README.md"
  gate_passes "docs changed after the review"
  assert_has "docs changed after the review: a committed one is listed" "  - docs/guide.md" "$out"
  assert_has "docs changed after the review: an uncommitted one is listed" "  - README.md" "$out"
  assert_lacks "docs changed after the review: the records are not listed" "  - docs/plans" "$out"

  review_with 's/^\(- Reviewed commit: `.\{12\}\).*/\1`/'
  gate_passes "an abbreviated commit"
  review_with '/^- /s/`//g'
  gate_passes "no backticks"
  review_with '/^| LOW/d;/^| MEDIUM/d'
  gate_passes "no finding: a table with no rows"
  review_with $'s/$/\r/'
  gate_passes "CRLF line ends"
}

case_gate_checks() {
  echo "==> --pr-gate: the checks"
  new_gate_repo
  "$system_rm" "$result"
  gate_fails "no result" "no result"
  run STUB_TEST_RC=1
  gate_fails "the tests failed" "failed:"
  run STUB_STATIC_RC=1
  gate_fails "the static checks failed" "failed:"
  run STUB_STATIC_RC=2 STUB_TEST_RC=2
  gate_fails "no check ran for a code change" "failed:"
  run STUB_STATIC_RC=1 STUB_TEST_RC=1
  gate_fails "both checks failed" "failed:"
  run STUB_STATIC_SAYS="$docs_only_line" STUB_TEST_SAYS="$docs_only_line"
  gate_passes "a docs-only change for which no check ran"
  run
  gate_passes "the checks passed again"
  mkdir -p "$lock"
  printf '%s\n' "$$" > "$lock/pid"
  gate_fails "a run is going on" "running:"
  "$system_rm" -r "$lock"

  printf 'more\n' >> "$repo/internal/org/prompts/leader.md"
  gate_fails "an embedded .md changed" "stale:" "changed after the reviewed commit" "    - internal/org/prompts/leader.md"
  git -C "$repo" checkout -q -- internal
  printf '// more\n' >> "$repo/main.go"
  commit_all 'code after the review'
  gate_fails "code changed after the checks and the review" "stale:" "changed after the reviewed commit" "    - main.go"
  run
  gate_fails "the checks ran again, the review did not" "changed after the reviewed commit" "    - main.go"
  assert_lacks "the checks ran again: they are no reason any more" "stale:" "$out"
  reviewed="$(git -C "$repo" rev-parse HEAD)"
  write_review
  gate_passes "both ran again"
  git -C "$repo" branch -f main HEAD
  gate_fails "the base moved, HEAD did not" "stale:"
}

case_gate_plan() {
  echo "==> --pr-gate: the plan"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  printf '# other\n' > "$repo/docs/plans/active/2026-12-30-other.md"
  gate_fails "two plans" "no single plan"
  printf '{"plan_path":"%s"}\n' "$plan" > "$state/active-plan.json"
  gate_passes "two plans, one pinned"
  "$system_rm" "$state/active-plan.json" "$repo/docs/plans/active/2026-12-30-other.md"
  mv "$plan" "$lane_dir/plan"
  gate_fails "no plan" "no single plan"
  mv "$lane_dir/plan" "$plan"
  gate_passes "the plan is back"

  plan_text="$(cat "$plan")"
  plan_with() { printf '%s\n' "$plan_text" | sed "$1" > "$plan"; }
  plan_with 's/the second/another condition/'
  gate_fails "a criterion was replaced, the count is the same" "the plan changed after the review"
  plan_with 's/^  - \[ \] the third.*/&\
- [ ] the fourth/'
  write_review
  gate_fails "the plan has one more criterion" "AC4 is missing"
  plan_with '/the second/d'
  write_review
  gate_fails "the plan has one criterion less" "$(line_of '| AC3 |')" "AC3"
  plan_with '/^ *- \[ \] the/d'
  write_review
  gate_fails "a plan with no criterion" "no checkbox"
  plan_with 's/^## Acceptance criteria/## Criteria/'
  write_review
  gate_fails "a plan with no such heading" "no checkbox"
  plan_with 's/^<!-- - \[ \] an example.*/<!-- an open comment/'
  write_review
  gate_fails "a plan with a comment that does not end" "a comment starts here and does not end"
  plan_with 's/^## Implementation outline/~~~/'
  write_review
  gate_fails "a plan with a code fence that does not end" "a code fence starts here and does not end"
  plan_with ''
  write_review
  gate_passes "the plan as it was"
  "$system_rm" "$repo/scripts/plan-visual.sh"
  gate_fails "no plan-visual.sh" "scripts/plan-visual.sh"
}

case_gate_report() {
  echo "==> --pr-gate: which report"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  reports="$repo/docs/reports"
  mv "$review" "$lane_dir/good"
  gate_fails "no self-review report" "docs/reports/self-review-<date>-demo-plan.md"
  for name in self-review-2026-12-31-foo-demo-plan self-review-demo-plan self-review-2026-1-1-demo-plan \
    self-review-2026-12-31-demo-plan-2 self-review-draft-2026-12-31-demo-plan; do
    cp "$lane_dir/good" "$reports/$name.md"
    gate_fails "$name.md is not this plan's report" "docs/reports/self-review-<date>-demo-plan.md"
    "$system_rm" "$reports/$name.md"
  done
  sed 's/| AC1 | met/| AC1 | not met/' "$lane_dir/good" > "$reports/self-review-2026-12-30-demo-plan.md"
  cp "$lane_dir/good" "$reports/self-review-2026-12-31-demo-plan.md"
  gate_passes "two reports, the newer one is good"
  mv "$reports/self-review-2026-12-30-demo-plan.md" "$reports/self-review-2027-01-01-demo-plan.md"
  gate_fails "two reports, the newer one is not good" "docs/reports/self-review-2027-01-01-demo-plan.md:" "AC1 is not met"
}

case_gate_head() {
  echo "==> --pr-gate: the first lines of the report"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  review_with '/^- Reviewed commit/d'
  gate_fails "no reviewed commit" "no line \"- Reviewed commit:"
  review_with 's/^\(- Reviewed commit:\).*/\1/'
  gate_fails "an empty reviewed commit" "$(line_of '- Reviewed commit:')"
  review_with 's/^\(- Reviewed commit:\).*/\1 0123456789012345678901234567890123456789/'
  gate_fails "a commit that is not here" "0123456789012345678901234567890123456789 is not in this repository"
  for name in HEAD feat/7/demo; do
    review_with "s,^\\(- Reviewed commit:\\).*,\\1 $name,"
    gate_fails "$name as the commit" "$(line_of '- Reviewed commit:')" "\"$name\"; write its SHA"
  done
  git -C "$repo" branch deadbeef
  review_with 's/^\(- Reviewed commit:\).*/\1 deadbeef/'
  gate_fails "a branch whose name looks like a commit" "deadbeef is not in this repository"
  review_with 's/^\(- Reviewed commit: `.\{6\}\).*/\1`/'
  gate_fails "six digits of the commit" "$(line_of '- Reviewed commit:')" "write its SHA"
  review_with 's/^- Reviewed commit:.*/& (cycle 1)/'
  gate_fails "a word after the commit" "$(line_of '- Reviewed commit:')" "write its SHA"
  review_with 's/^- Reviewed commit:.*/&\
&/'
  gate_fails "two reviewed commits" "2 lines \"- Reviewed commit:"
  review_with "/^- Reviewed commit/d;s/^- Merge: yes/- Reviewed commit: $reviewed/"
  gate_fails "the reviewed commit at the end of the report" "no line \"- Reviewed commit:"
  review_with '/^- Plan digest/d'
  gate_fails "no plan digest" "no line \"- Plan digest:"
  review_with 's/^\(- Plan digest:\).*/\1 0123456789ab/'
  gate_fails "another plan digest" "0123456789ab" "the plan changed after the review"
  review_with 's/^- Plan digest:.*/&\
&/'
  gate_fails "two plan digests" "2 lines \"- Plan digest:"
}

case_gate_criteria() {
  echo "==> --pr-gate: the acceptance criteria"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  review_with 's/| AC2 | met/| AC2 | not met/'
  gate_fails "a criterion is not met" "$(line_of '| AC2 |') AC2 is not met"
  review_with '/^| AC2/d'
  gate_fails "a criterion is missing" "AC2 is missing"
  review_with 's/^| AC2/| AC1/'
  gate_fails "AC1 twice and no AC2" "AC1 is there 2 times" "AC2 is missing"
  review_with 's/^| AC3 .*/&\
| AC4 | met | main.go:1 |/'
  gate_fails "one criterion too many" "$(line_of '| AC4 |') AC4"
  for verdict in Met partial n/a '**met**' after-pr ''; do
    review_with "s,| AC2 | met,| AC2 | $verdict,"
    gate_fails "the verdict \"$verdict\"" "$(line_of '| AC2 |') AC2" "met or not met"
  done
  for evidence in '' '-' '—' '` `' '<!-- file and line -->'; do
    review_with "s,^| AC1 .*,| AC1 | met | $evidence |,"
    gate_fails "the evidence \"$evidence\"" "$(line_of '| AC1 |') AC1 has no evidence"
  done
  review_with 's/^| AC2 .*/| AC2 | met | a | b |/'
  gate_fails "a | that is not escaped" "$(line_of '| AC2 |')" '\|'
  review_with 's/^| AC2 .*/| AC2 | met |/'
  gate_fails "a row with two cells" "$(line_of '| AC2 |')"
  for first in AC02 2 'AC2:' ''; do
    review_with "s/^| AC2/| $first/"
    gate_fails "\"$first\" in the first cell" "$(line_of '| met | `a')" "AC2 is missing"
  done
  review_with 's/^| AC1 .*/&\
/'
  gate_fails "a blank line inside the table" "$(line_of '| AC2 |')"
  review_with '/^| AC | Verdict/,/^| ---/d'
  gate_fails "rows with no header" "$(line_of '| AC1 |')"
  for header in '| AC | Result | Evidence |' '| No | Verdict | Evidence |' '| AC | Verdict | Evidence | Note |'; do
    review_with "s/^| AC | Verdict.*/$header/"
    gate_fails "the header \"$header\"" "$(line_of "$header") the columns must be | AC | Verdict | Evidence |"
  done
  review_with 's/^## Acceptance criteria/## Criteria/'
  gate_fails "no such heading" "no heading \"## Acceptance criteria\""
  review_with 's/^## Notes/## Acceptance criteria/'
  gate_fails "the heading twice" "2 headings \"## Acceptance criteria\""
}

case_gate_findings() {
  echo "==> --pr-gate: the findings"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  review_with 's/^| LOW/| CRITICAL/'
  gate_fails "a CRITICAL finding" "$(line_of '| CRITICAL | naming') a CRITICAL finding"
  review_with 's/^| LOW/| HIGH/'
  gate_passes "a HIGH finding"
  for severity in 'LOW (L1)' 'F-1 LOW' INFO low '—' '**CRITICAL**' ''; do
    review_with "s/^| LOW/| $severity/"
    gate_fails "the severity \"$severity\"" "$(line_of 'the word CRITICAL')" "CRITICAL, HIGH, MEDIUM, or LOW"
  done
  for heading in '## Cycle-2 findings' '## Findings (Run 2)' '### Findings(run 1)'; do
    review_with "s/^- Merge: yes/$heading\\
\\
| # | Finding | Severity |\\
| --- | --- | --- |\\
| 1 | a hole | CRITICAL |/"
    gate_fails "a CRITICAL finding under \"$heading\"" "$(line_of '| 1 | a hole') a CRITICAL finding"
  done
  review_with '/^| Severity | Kind/,/^| MEDIUM/d'
  gate_fails "no findings table" "no table with the columns Severity and Finding"
  review_with 's/^| Severity | Kind/| severity | Kind/'
  gate_fails "another spelling of the column" "no table with the columns Severity and Finding"
  for severity in CRITICAL '**CRITICAL**' 'CRITICAL (C1)'; do
    review_with "s/^- Merge: yes/| ID | Severity of run 1 | State |\\
| --- | --- | --- |\\
| C1 | $severity | still open |/"
    gate_fails "\"$severity\" in a table of another form" "$(line_of 'still open') a CRITICAL row"
  done
  review_with 's/^- Merge: yes/| Severity | Findings | Fixed in cycle 1 |\
| --- | --- | --- |\
| CRITICAL | 0 | — |\
\
| Point | What was looked at |\
| --- | --- |\
| 1 | no CRITICAL finding is open |/'
  gate_passes "counts in more columns, and the word CRITICAL in a sentence of another table"
  review_with '/^| Severity | Kind/,/^| ---/d'
  gate_fails "findings with no header" "$(line_of 'the word CRITICAL')"
  review_with 's/^| MEDIUM.*/<!-- a note -->\
| CRITICAL | security | after a comment | main.go:1 | fix |/'
  gate_fails "a comment splits the table" "$(line_of 'after a comment')"
  review_with 's/^| MEDIUM.*/CRITICAL | security | no pipe at the start | main.go:1 | fix/'
  gate_fails "a row with no pipe at its start" "$(line_of 'no pipe at the start') a CRITICAL finding"
  review_with 's/^| MEDIUM.*/  | CRITICAL | security | indented | main.go:1 | fix |/'
  gate_fails "an indented row" "$(line_of 'indented') a CRITICAL finding"
  review_with 's/^| LOW.*/| LOW | naming | the text <!-- starts no comment | main.go:3 | none |/;s/^| MEDIUM/| CRITICAL/'
  gate_fails "a comment mark in the text of a finding hides nothing" "$(line_of '| CRITICAL | readability') a CRITICAL finding"
  review_with 's/^-->$//'
  gate_fails "a comment that ends too late" "no table with the columns Severity and Finding"
  review_with 's/^- Merge: yes/<!-- open/'
  gate_fails "a comment that does not end" "$(line_of '<!-- open') a comment starts here and does not end"
  review_with 's/^- Merge: yes/~~~/'
  gate_fails "a code fence that does not end" "$(line_of '~~~') a code fence starts here and does not end"
}

# fill_template <template> <findings> -- the report that the template gives once
# its two first lines, its findings table, and its criteria table are filled in.
# Every other line stays as the template has it.
fill_template() {
  COMMIT="$reviewed" DIGEST="$(cd "$repo" && ./scripts/plan-visual.sh digest "$plan")" FINDINGS="$2" awk '
    $0 == "- Reviewed commit:" { $0 = $0 " `" ENVIRON["COMMIT"] "`" }
    $0 == "- Plan digest:" { $0 = $0 " `" ENVIRON["DIGEST"] "`" }
    { print }
    /^[|] Severity [|] Kind [|] Finding [|]/ { rows = ENVIRON["FINDINGS"] }
    /^[|] AC [|] Verdict [|] Evidence [|]/ {
      rows = "| AC1 | met | main.go:3 |\n| AC2 | met | TestDemo |\n| AC3 | met | docs/evidence/demo.log |\n"
    }
    /^[|] --- [|]/ { printf "%s", rows; rows = "" }
  ' "$1" > "$review"
}

case_gate_templates() {
  echo "==> --pr-gate: the report templates of this repository"
  new_gate_repo RALPH_VERIFY_SCOPE=full
  for template in .claude/skills/self-review/template.md docs/reports/templates/review-report.md; do
    cp "$REPO_ROOT/$template" "$review"
    gate_fails "$template, not filled in" "$(line_of '- Reviewed commit:') the reviewed commit is \"\"" \
      "$(line_of '- Plan digest:') the plan changed after the review" "AC1 is missing" "AC2 is missing" "AC3 is missing"
    assert_eq "$template, not filled in: nothing else is wrong" 5 "$(printf '%s\n' "$out" | grep -c '^  - ')"

    fill_template "$REPO_ROOT/$template" ''
    gate_passes "$template, filled in, no finding"
    fill_template "$REPO_ROOT/$template" $'| LOW | naming | F-1: a name | main.go:3 | rename |\n'
    gate_passes "$template, filled in, one LOW finding"
    fill_template "$REPO_ROOT/$template" $'| CRITICAL | injection | a hole | main.go:3 | quote |\n'
    gate_fails "$template, filled in, one CRITICAL finding" "$(line_of '| CRITICAL | injection') a CRITICAL finding"
  done
}

case_gate_all_reasons() {
  echo "==> --pr-gate: every reason is listed"
  new_gate_repo
  review_with 's/^| LOW/| CRITICAL/;s/| AC1 | met/| AC1 | not met/;/^| AC3/d;s/^\(- Plan digest:\).*/\1 0123456789ab/'
  printf '// more\n' >> "$repo/main.go"
  gate_fails "six reasons" "PR gate: fail" "stale:" "a CRITICAL finding" "AC1 is not met" "AC3 is missing" \
    "the plan changed after the review" "changed after the reviewed commit"
  assert_eq "six reasons: six are listed" 6 "$(printf '%s\n' "$out" | grep -c '^  - ')"
}

# --- lanes -------------------------------------------------------------------

# lane <name> <case ...> -- runs the cases one after another in the
# background, with a directory and a TMPDIR of their own.
lanes=()
lane() {
  local name="$1"
  shift
  lanes+=("$name")
  (
    trap - EXIT
    lane_dir="$workdir/$name"
    export TMPDIR="$lane_dir/tmp"
    mkdir -p "$TMPDIR"
    for case_name in "$@"; do "$case_name"; done
    printf '%s %s\n' "$pass_count" "$fail_count" > "$lane_dir/counts"
  ) > "$workdir/$name.log" 2>&1 &
}

lane a case_usage case_pass case_no_verifier case_other_locks
lane b case_fail case_docs_only case_interrupted
lane c case_uncommitted case_logs
lane d case_after_a_change case_commit_gone
lane e case_full_scope case_two_runs case_takeover
lane f case_changed_during case_killed case_no_jq_and_slug case_cannot_start
lane g case_gate_pass case_gate_plan
lane h case_gate_checks case_gate_report case_gate_all_reasons
lane i case_gate_criteria case_gate_head
lane j case_gate_findings
lane k case_gate_templates
wait

for name in "${lanes[@]}"; do
  cat "$workdir/$name.log"
  if read -r passed failed < "$workdir/$name/counts"; then
    pass_count=$((pass_count + passed))
    fail_count=$((fail_count + failed))
  else
    fail "lane $name ended before its last case"
  fi
done

printf '\n-- Summary --\n  PASS: %d\n  FAIL: %d\n' "$pass_count" "$fail_count"
[ "$fail_count" -eq 0 ]
