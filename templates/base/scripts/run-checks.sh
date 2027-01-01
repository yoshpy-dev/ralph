#!/usr/bin/env sh
set -eu

# run-checks.sh -- run the static checks and the tests as one step, tell later
# whether their result still holds for the current content, and tell whether
# the pull request may be made.
#
# Usage:
#   ./scripts/run-checks.sh            run both and record the result
#   ./scripts/run-checks.sh --status   say whether the checks passed for the
#                                      current content (one line on stdout)
#   ./scripts/run-checks.sh --pr-gate  say whether the pull request may be made,
#                                      with every reason why not (on stdout)
#   ./scripts/run-checks.sh --help
#
# A run calls ./scripts/run-static-verify.sh, then ./scripts/run-test.sh, the
# second one even when the first failed. It leaves:
#   docs/reports/checks-<UTC date>-<slug>.md   the report: the commit, the
#       scope, and each check's exit code, time, and log. It holds none of the
#       checks' output, which can carry local paths or secrets. A later run on
#       the same day overwrites it.
#   docs/insights/events/                      two events, phases verify and
#       test, source pipeline (scripts/insights-append.sh; it needs jq, and
#       without it the run goes on with a warning)
#   .harness/state/standard-pipeline/checks-result   the result (below)
# The checks' output goes to the log each one names on its "Evidence saved
# to:" line. The terminal gets the progress, the verdict, and, for a check
# that did not pass, the last 60 lines of its log.
#
# Exit codes of a run:
#   0  both checks passed. A docs-only change for which no check ran counts as
#      passed, as it does in run-verify.sh; the report says that none ran
#   1  a check failed, or HEAD or a file that is not a record changed while
#      the checks ran, so that they did not check one commit
#   2  no check ran for a change that is not known to be docs only (exit code
#      2 of run-verify.sh; the terminal and the report say where to add one)
#      and none failed; or nothing was run: a wrong argument, an uncommitted
#      change, another run in progress, or no repository. A run that did not
#      start leaves the earlier result as it is
#   128 + n  signal n ended the run, which leaves no result
# Exit codes of --status: 0 when the checks passed for the current content,
# else 1 with the reason: no result, running, failed, or stale. A wrong
# argument exits 2.
# Exit codes of --pr-gate: 0 when nothing below is missing, else 1. A wrong
# argument exits 2.
#
# --pr-gate asks for:
#   - --status 0
#   - one plan (find_plan), and a self-review report of it, docs/reports/
#     self-review-<YYYY-MM-DD>-<slug>.md; of several, the newest date counts
#   - in the report: no CRITICAL finding, and every acceptance criterion of the
#     plan met, with evidence
#   - the plan as it was reviewed (its digest, scripts/plan-visual.sh digest,
#     which leaves ticked boxes and the progress checklist out)
#   - no change after the reviewed commit but to records and docs. It lists the
#     docs that changed, because it cannot tell an edit of /sync-docs from
#     another one
#
# The form of the self-review report. What does not have it is a reason to
# fail, with the line it is on, and never passed over:
#   - Before the first "## " heading, one line each:
#       - Reviewed commit: `<sha>`   7 or more hexadecimal digits; not HEAD or
#                                    a branch, which always name the current
#                                    commit
#       - Plan digest: `<digest>`    what plan-visual.sh digest printed
#     with nothing after the value
#   - Findings: a table with the columns Severity and Finding (and any others),
#     under any heading. Severity is one of CRITICAL, HIGH, MEDIUM, and LOW,
#     with nothing added. No finding: the table with no rows. Every such table
#     counts, so a finding that was fixed leaves the table and is told in the
#     text. In any other table a row with a cell CRITICAL fails too, unless its
#     other cells are numbers, as in a table of counts.
#   - One heading "## Acceptance criteria" with this table and no other:
#       | AC | Verdict | Evidence |
#       | --- | --- | --- |
#       | AC1 | met | <file and line, test, or log> |
#     One row for each checkbox under the plan's "## Acceptance criteria",
#     those under a "### " heading and indented ones included, numbered from the
#     top. The verdict is met or not met. Evidence that is only dashes or
#     backticks counts as none.
#   - A | inside a cell is written \|. A blank line or a comment ends a table.
#   - Text in an HTML comment or a code fence is not read, in the plan and in
#     the report. A comment that spans lines starts at the start of a line.
#   - Nor is any other text outside the tables and the two lines above: a
#     finding written as a list item, "- CRITICAL: ...", passes unseen. Write
#     every open finding as a row of the findings table.
#
# checks-result holds key=value lines:
#   verdict=pass|fail            pass exactly when the run exited 0
#   commit=<sha>                 the commit that was checked
#   static_exit=, test_exit=     the exit code of each check
#   static_log=, test_log=       the log of each check
#   requested_scope=changed|full RALPH_VERIFY_SCOPE of the run
#   detected_<key>=<value>       the scope, languages, and <language>_roots
#                                lines of detect-changed-languages.sh
#   report=<path>
#   finished_at=<UTC time>
# It is removed when a run starts and put in place, by rename, when it ends.
#
# A result holds while the content is the one that was checked. Records
# (is_record_path) and docs (is_docs_path) may change; any other path that
# differs between the checked commit and the working tree makes it stale. So
# does a different scope: with the same content, a base branch that moved can
# select other languages. A run with RALPH_VERIFY_SCOPE=full covers every
# language, so its scope is not compared.
#
# One run at a time per worktree: checks.lock in the state directory is a
# directory that holds the run's pid. A lock whose process is gone is taken
# over.

STATE_DIR=.harness/state/standard-pipeline
RESULT_FILE="$STATE_DIR/checks-result"
LOCK_DIR="$STATE_DIR/checks.lock"
ACTIVE_PLAN_FILE="$STATE_DIR/active-plan.json"
PLANS_DIR=docs/plans/active
LOG_LINES_SHOWN=60
# What run-verify.sh ends with when a docs-only change ran no verifier.
DOCS_ONLY_LINE="No language verifier ran. The changes are docs or ralph scaffold files only."
PATHS_SHOWN=20

usage() {
  cat <<'USAGE'
Usage:
  ./scripts/run-checks.sh            run the static checks and the tests
  ./scripts/run-checks.sh --status   exit 0 when they passed for the current
                                     content, else 1 with the reason
  ./scripts/run-checks.sh --pr-gate  exit 0 when the pull request may be made:
                                     --status is 0 and the self-review report
                                     has no CRITICAL finding and every
                                     acceptance criterion met; else 1 with
                                     every reason
  ./scripts/run-checks.sh --help
USAGE
}

say() { printf '==> %s\n' "$*"; }
warn() { printf 'run-checks.sh: %s\n' "$*" >&2; }

# refuse <message> -- nothing was run.
refuse() {
  warn "$1"
  exit 2
}

# --- records and docs ---------------------------------------------------------
# The one place that says which paths may change without a new run. Paths come
# from git with core.quotePath=false: git still quotes a path that holds a
# control character, a double quote, or a backslash, and the quoted form
# matches neither function, so such a path counts as code.

# is_record_path <path> -- what a run, a review, or the plan's upkeep writes: a
# report directly in docs/reports/ (not its README), evidence, insight events,
# and plans.
is_record_path() {
  case "$1" in
    docs/reports/README.md | docs/reports/*/*) return 1 ;;
    docs/reports/*.md) return 0 ;;
    docs/evidence/* | docs/insights/events/*) return 0 ;;
    docs/plans/active/* | docs/plans/archive/*) return 0 ;;
    *) return 1 ;;
  esac
}

# is_docs_path <path> -- everything in the root's docs/, *.md in a docs/
# further down, *.md in the root, README.md, AGENTS.md, and CLAUDE.md anywhere,
# and *.md anywhere under .claude/, .agents/, .codex/, .ralph/, or .github/.
# Another *.md counts as code, because a program can embed it.
is_docs_path() {
  case "$1" in
    docs/* | */docs/*.md) return 0 ;;
    README.md | */README.md | AGENTS.md | */AGENTS.md | CLAUDE.md | */CLAUDE.md) return 0 ;;
    .claude/*.md | */.claude/*.md | .agents/*.md | */.agents/*.md) return 0 ;;
    .codex/*.md | */.codex/*.md | .ralph/*.md | */.ralph/*.md) return 0 ;;
    .github/*.md | */.github/*.md) return 0 ;;
    */*) return 1 ;;
    *.md) return 0 ;;
    *) return 1 ;;
  esac
}

# without_records, code_only, docs_only -- filters: paths on stdin, one per
# line. Each path is a record, else a doc, else code.
without_records() {
  while IFS= read -r path; do
    is_record_path "$path" || printf '%s\n' "$path"
  done
}
docs_only() {
  while IFS= read -r path; do
    if ! is_record_path "$path" && is_docs_path "$path"; then
      printf '%s\n' "$path"
    fi
  done
}
code_only() {
  while IFS= read -r path; do
    is_record_path "$path" || is_docs_path "$path" || printf '%s\n' "$path"
  done
}

# --- what changed -------------------------------------------------------------

git_paths() { git -c core.quotePath=false "$@"; }

# worktree_changes -- every path that differs between HEAD, the index, and the
# working tree, and every untracked file that is not ignored. The index is read
# on its own, so a staged change undone in the working tree is listed too.
# --no-renames lists both ends of a move.
worktree_changes() {
  git_paths diff --name-only --no-renames &&
    git_paths diff --name-only --no-renames --cached &&
    git_paths ls-files --others --exclude-standard
}

# uncommitted_paths -- worktree_changes without the records, sorted.
uncommitted_paths() {
  worktree_changes > "$tmp_dir/worktree" || return 1
  without_records < "$tmp_dir/worktree" | sort -u
}

# code_changes_since <commit>, docs_changes_since <commit> -- the code paths,
# and the docs, that differ between <commit> and the working tree, sorted.
code_changes_since() {
  changes_since "$1" || return 1
  code_only < "$tmp_dir/since" | sort -u
}
docs_changes_since() {
  changes_since "$1" || return 1
  docs_only < "$tmp_dir/since" | sort -u
}
# changes_since <commit> -- writes every path that differs to $tmp_dir/since.
changes_since() {
  git_paths diff --name-only --no-renames "$1" HEAD -- > "$tmp_dir/since" || return 1
  worktree_changes >> "$tmp_dir/since"
}

# print_paths <file> -- the paths of <file> as a list, at most PATHS_SHOWN.
print_paths() {
  sed -n "1,${PATHS_SHOWN}s/^/  - /p" "$1"
  paths_total="$(wc -l < "$1" | tr -d ' ')"
  if [ "$paths_total" -gt "$PATHS_SHOWN" ]; then
    printf '  - ... and %s more\n' "$((paths_total - PATHS_SHOWN))"
  fi
}

# detected_scope -- the lines of detect-changed-languages.sh that decide what a
# changed-scope run covers. Its reason and docs_only are left out: a new doc
# can change them with the same checks.
detected_scope() {
  if [ -x ./scripts/detect-changed-languages.sh ] &&
    ./scripts/detect-changed-languages.sh > "$tmp_dir/scope"; then
    sed -n -E '/^(scope|languages|[a-z0-9_-]+_roots)=/s/^/detected_/p' "$tmp_dir/scope"
  else
    echo "detected_scope=unknown"
  fi
}

# --- the plan and the slug ----------------------------------------------------

# find_plan -- sets plan_file to the path of the active plan and plan_source to
# where it came from: the plan pinned in active-plan.json when its file exists,
# else the only plan directly in docs/plans/active. Returns 1, with both empty,
# when neither names one plan.
find_plan() {
  plan_file=""
  plan_source=""
  if [ -f "$ACTIVE_PLAN_FILE" ]; then
    if command -v jq >/dev/null 2>&1; then
      plan_file="$(jq -r '.plan_path | strings' "$ACTIVE_PLAN_FILE" 2>/dev/null || true)"
    else
      plan_file="$(sed -n 's/.*"plan_path"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$ACTIVE_PLAN_FILE" | sed -n 1p)"
    fi
    if [ -n "$plan_file" ] && [ -f "$plan_file" ]; then
      plan_source="active-plan.json"
      return 0
    fi
  fi
  plan_file="$(find "$PLANS_DIR" -maxdepth 1 -type f -name '*.md' 2>/dev/null || true)"
  if [ -n "$plan_file" ] && [ -f "$plan_file" ]; then
    plan_source="the only plan in $PLANS_DIR"
    return 0
  fi
  plan_file=""
  return 1
}

# plan_slug -- the file name of plan_file without its date and .md.
plan_slug() { basename "$plan_file" .md | sed -E 's/^[0-9]{4}-[0-9]{2}-[0-9]{2}-//'; }

# find_slug -- sets slug and slug_source: the plan's slug, else the last part
# of the branch name, else "detached".
find_slug() {
  slug=""
  if find_plan; then
    slug_source="$plan_source"
    slug="$(plan_slug)"
  fi
  if [ -z "$slug" ]; then
    slug_source="the branch name"
    slug="$(git symbolic-ref --quiet --short HEAD 2>/dev/null || true)"
    slug="$(printf '%s' "${slug##*/}" | LC_ALL=C sed -E 's/[^A-Za-z0-9._-]+/-/g;s/-+/-/g;s/^-//;s/-$//')"
  fi
  if [ -z "$slug" ]; then
    slug_source="no plan and no usable branch name"
    slug=detached
  fi
}

# --- the lock -----------------------------------------------------------------

lock_owner() { cat "$LOCK_DIR/pid" 2>/dev/null || true; }

# is_running <pid> -- <pid> is a process id of a living process.
is_running() {
  case "$1" in
    '' | 0* | *[!0-9]*) return 1 ;;
  esac
  kill -0 "$1" 2>/dev/null
}

# claim_lock -- writes this run's pid into the lock, unless one is there.
claim_lock() {
  (set -C && printf '%s\n' "$$" > "$LOCK_DIR/pid") 2>/dev/null && have_lock=1
}

# take_lock -- takes the lock or refuses the run.
take_lock() {
  mkdir -p "$STATE_DIR"
  if mkdir "$LOCK_DIR" 2>/dev/null; then
    claim_lock || refuse "another run took $LOCK_DIR; nothing was run"
    return 0
  fi
  owner="$(lock_owner)"
  if [ -z "$owner" ]; then
    # Another run made the directory and is about to write its pid, or was
    # killed in between.
    sleep 1
    owner="$(lock_owner)"
  fi
  if is_running "$owner"; then
    refuse "another run (pid $owner) holds $LOCK_DIR; nothing was run. Wait for it to end. If pid $owner is not a run of this script, remove $LOCK_DIR"
  fi
  # The owner is gone. Of several runs that see this, the one that makes the
  # takeover directory goes on. It reads the pid again: another run may have
  # taken the lock over since.
  if ! mkdir "$LOCK_DIR/takeover" 2>/dev/null; then
    refuse "another run is taking over $LOCK_DIR; nothing was run. Try again. If this stays, remove $LOCK_DIR"
  fi
  if [ "$(lock_owner)" != "$owner" ]; then
    rmdir "$LOCK_DIR/takeover"
    refuse "another run took $LOCK_DIR over; nothing was run"
  fi
  # With no pid read, leave the file alone: a run that was slow to write its
  # pid may have done so by now, and claim_lock then fails.
  [ -z "$owner" ] || rm -f "$LOCK_DIR/pid"
  claimed=1
  claim_lock || claimed=0
  rmdir "$LOCK_DIR/takeover"
  [ "$claimed" -eq 1 ] || refuse "another run took $LOCK_DIR; nothing was run. Try again. If this stays, remove $LOCK_DIR"
  say "Took over $LOCK_DIR: its run (pid ${owner:-unknown}) is gone"
}

# release_lock -- renames the lock away first, so that no other run ever sees
# it without a pid.
release_lock() {
  [ "$have_lock" -eq 1 ] || return 0
  have_lock=0
  mv "$LOCK_DIR" "$LOCK_DIR.$$" && rm -rf "$LOCK_DIR.$$"
}

# --- --status -----------------------------------------------------------------

result_value() { sed -n "/^$1=/{s///p;q;}" "$RESULT_FILE" 2>/dev/null; }

# check_status -- returns 0 when the checks passed for the current content.
# Sets status_reason, one line, in every case.
check_status() {
  owner="$(lock_owner)"
  if is_running "$owner"; then
    status_reason="running: the checks are running (pid $owner)"
    return 1
  fi
  checked_commit="$(result_value commit)"
  verdict="$(result_value verdict)"
  if [ -z "$checked_commit" ] || [ -z "$verdict" ]; then
    status_reason="no result: run ./scripts/run-checks.sh"
    return 1
  fi
  if ! git cat-file -e "$checked_commit^{commit}" 2>/dev/null; then
    status_reason="stale: the checked commit $checked_commit is not in this repository"
    return 1
  fi
  if ! code_changes_since "$checked_commit" > "$tmp_dir/code" 2>/dev/null; then
    status_reason="stale: git could not list the changes since $checked_commit"
    return 1
  fi
  if [ -s "$tmp_dir/code" ]; then
    status_reason="stale: $(wc -l < "$tmp_dir/code" | tr -d ' ') file(s) that are neither records nor docs changed since $checked_commit, for example $(sed -n 1p "$tmp_dir/code")"
    return 1
  fi
  if [ "$(result_value requested_scope)" != full ]; then
    if [ "$(detected_scope)" != "$(sed -n '/^detected_/p' "$RESULT_FILE")" ]; then
      status_reason="stale: the checks would now run for another scope (the base branch moved, or a changed doc selects every language)"
      return 1
    fi
  fi
  if [ "$verdict" != pass ]; then
    status_reason="failed: the checks did not pass for $checked_commit; see $(result_value report)"
    return 1
  fi
  status_reason="passed: the checks passed for $checked_commit, and only records or docs changed since"
}

# --- a run --------------------------------------------------------------------

duration() {
  if [ "$1" -lt 60 ]; then
    printf '%ss' "$1"
  else
    printf '%sm%02ds' "$(($1 / 60))" "$(($1 % 60))"
  fi
}

# run_check <static|test> <label> <script> -- runs <script> and sets
# check_exit, check_log, check_time, and check_result (what the terminal and
# the report say).
run_check() {
  check_output="$tmp_dir/$1.out"
  say "$2: $3"
  check_started="$(date +%s)"
  check_exit=0
  "$3" > "$check_output" 2>&1 || check_exit=$?
  check_time="$(duration "$(($(date +%s) - check_started))")"

  # The log is the one named last: a test's own output can hold such a line.
  check_log="$(sed -n 's/^Evidence saved to: //p' "$check_output" | sed -n '$p')"
  if [ -z "$check_log" ] || [ ! -f "$check_log" ]; then
    mkdir -p docs/evidence
    check_log="docs/evidence/verify-$(date -u '+%Y-%m-%d-%H%M%S')-$1.log"
    cp "$check_output" "$check_log"
  fi

  case "$check_exit" in
    0)
      check_result=pass
      # The last line of run-verify.sh's log; a test's own output, further up,
      # can hold the same sentence.
      if [ "$(tail -n 1 "$check_log")" = "$DOCS_ONLY_LINE" ]; then
        check_result="pass (no check ran: docs-only change)"
      fi
      ;;
    2) check_result="no check ran" ;;
    *) check_result=FAIL ;;
  esac
  printf '    %s, exit code %s, %s, log: %s\n' "$check_result" "$check_exit" "$check_time" "$check_log"
  if [ "$check_exit" -ne 0 ]; then
    printf -- '---- last %s lines of %s\n' "$LOG_LINES_SHOWN" "$check_log"
    tail -n "$LOG_LINES_SHOWN" "$check_log"
    printf -- '---- end of %s\n' "$check_log"
  fi
}

# note <text> -- a line for the terminal and for the report's Notes.
note() {
  say "$1"
  printf -- '- %s\n' "$1" >> "$tmp_dir/notes"
}

# no_verifier_note <label> <directory>
no_verifier_note() {
  note "$1: no check ran, and the change is not known to be docs only. Add a check: an executable $2<name>.sh, an executable scripts/verify.local.sh, or a language pack (ralph pack add <language>)."
}

write_report() {
  {
    printf '# Checks report: %s\n\n' "$slug"
    printf -- '- Verdict: %s\n' "$verdict"
    printf -- '- Commit: `%s`\n' "$checked_commit"
    printf -- '- Date: %s\n' "$finished_at"
    printf -- '- Plan: %s\n' "$plan_label"
    printf -- '- Requested scope: %s\n' "$requested_scope"
    printf -- '- Detected scope: `%s`\n' "$(sed 's/^detected_//' "$tmp_dir/scope-run" | tr '\n' ' ' | sed 's/ $//')"
    printf '\n| Check | Command | Result | Exit code | Time | Log |\n'
    printf '| --- | --- | --- | --- | --- | --- |\n'
    printf '| Static checks | `./scripts/run-static-verify.sh` | %s | %s | %s | `%s` |\n' \
      "$static_result" "$static_exit" "$static_time" "$static_log"
    printf '| Tests | `./scripts/run-test.sh` | %s | %s | %s | `%s` |\n' \
      "$test_result" "$test_exit" "$test_time" "$test_log"
    printf '\nThe logs are local files that git ignores. Their content is not copied here.\n'
    if [ -s "$tmp_dir/notes" ]; then
      printf '\n## Notes\n\n'
      cat "$tmp_dir/notes"
    fi
  } > "$report"
}

# append_event <verify|test> <pass|fail> -- best effort, as in the skills.
append_event() {
  if [ -x ./scripts/insights-append.sh ] && command -v jq >/dev/null 2>&1 &&
    ./scripts/insights-append.sh --slug "$slug" --flow standard --phase "$1" \
      --verdict "$2" --cycle auto --source pipeline; then
    return 0
  fi
  warn "insight event not recorded for phase $1 (scripts/insights-append.sh and jq are needed)"
}

# run_checks -- sets exit_code, or refuses.
run_checks() {
  requested_scope="${RALPH_VERIFY_SCOPE:-changed}"
  case "$requested_scope" in
    changed | full) ;;
    *) refuse "unknown RALPH_VERIFY_SCOPE=$requested_scope (expected changed or full); nothing was run" ;;
  esac
  for script in ./scripts/run-static-verify.sh ./scripts/run-test.sh; do
    [ -x "$script" ] || refuse "$script is missing or not executable; nothing was run"
  done
  checked_commit="$(git rev-parse --verify --quiet 'HEAD^{commit}')" ||
    refuse "HEAD has no commit; nothing was run"

  take_lock
  uncommitted_paths > "$tmp_dir/before" || refuse "git could not list the uncommitted changes; nothing was run"
  if [ -s "$tmp_dir/before" ]; then
    warn "these files have uncommitted changes, so a result could not be bound to a commit; nothing was run:"
    print_paths "$tmp_dir/before" >&2
    refuse "commit them, or remove them, and run again"
  fi

  find_slug
  say "Commit: $checked_commit"
  say "Slug: $slug (from $slug_source)"
  rm -f "$RESULT_FILE"
  : > "$tmp_dir/notes"
  detected_scope > "$tmp_dir/scope-run"

  run_check static "Static checks" ./scripts/run-static-verify.sh
  static_exit="$check_exit" static_log="$check_log" static_time="$check_time" static_result="$check_result"
  run_check test "Tests" ./scripts/run-test.sh
  test_exit="$check_exit" test_log="$check_log" test_time="$check_time" test_result="$check_result"
  if [ "$static_log" = "$test_log" ]; then
    # run-verify.sh names its log by the second: two quick checks share one,
    # and the second overwrites the first.
    static_log="${test_log%.log}-static.log"
    cp "$tmp_dir/static.out" "$static_log"
  fi

  static_verdict=pass
  test_verdict=pass
  exit_code=0
  if [ "$static_exit" -ne 0 ]; then static_verdict=fail; fi
  if [ "$test_exit" -ne 0 ]; then test_verdict=fail; fi
  if [ "$static_exit" -eq 2 ]; then
    exit_code=2
    no_verifier_note "Static checks" .ralph/local/verify.d/
  fi
  if [ "$test_exit" -eq 2 ]; then
    exit_code=2
    no_verifier_note "Tests" .ralph/local/test.d/
  fi
  case "$static_exit $test_exit" in
    "0 0" | "0 2" | "2 0" | "2 2") ;;
    *) exit_code=1 ;;
  esac

  # The checks must have read one commit from start to end.
  head_after="$(git rev-parse --verify --quiet 'HEAD^{commit}' || true)"
  : > "$tmp_dir/during"
  if [ "$head_after" != "$checked_commit" ]; then
    note "HEAD moved while the checks ran: from $checked_commit to ${head_after:-no commit}"
    git_paths diff --name-only --no-renames "$checked_commit" "$head_after" -- >> "$tmp_dir/during" 2>/dev/null || true
  fi
  if ! uncommitted_paths >> "$tmp_dir/during"; then
    note "git could not list the changes made while the checks ran"
    head_after=""
  fi
  if [ -s "$tmp_dir/during" ]; then
    note "These files changed while the checks ran:"
    sort -u "$tmp_dir/during" > "$tmp_dir/during-sorted"
    print_paths "$tmp_dir/during-sorted" | tee -a "$tmp_dir/notes"
  fi
  if [ "$head_after" != "$checked_commit" ] || [ -s "$tmp_dir/during" ]; then
    note "The result counts as failed: the checks did not check one commit. Commit or ignore what they write, and run again."
    static_verdict=fail
    test_verdict=fail
    exit_code=1
  fi

  verdict=fail
  [ "$exit_code" -ne 0 ] || verdict=pass
  finished_at="$(date -u '+%Y-%m-%dT%H:%M:%SZ')"
  report="docs/reports/checks-$(date -u '+%Y-%m-%d')-$slug.md"
  plan_label="none (the slug is from $slug_source)"
  if [ -n "$plan_file" ]; then
    # active-plan.json holds an absolute path; the report must not.
    case "$plan_file" in
      "$repo_root"/*) plan_label="\`${plan_file#"$repo_root"/}\`" ;;
      /*) plan_label="\`${plan_file##*/}\`" ;;
      *) plan_label="\`$plan_file\`" ;;
    esac
  fi
  mkdir -p docs/reports
  write_report
  append_event verify "$static_verdict"
  append_event test "$test_verdict"

  {
    echo "verdict=$verdict"
    echo "commit=$checked_commit"
    echo "static_exit=$static_exit"
    echo "test_exit=$test_exit"
    echo "static_log=$static_log"
    echo "test_log=$test_log"
    echo "requested_scope=$requested_scope"
    cat "$tmp_dir/scope-run"
    echo "report=$report"
    echo "finished_at=$finished_at"
  } > "$RESULT_FILE.$$"
  mv -f "$RESULT_FILE.$$" "$RESULT_FILE"

  say "Report: $report"
  say "Verdict: $verdict"
}

# --- --pr-gate ----------------------------------------------------------------

# awk functions for reading the Markdown of a plan or a report; the caller sets
# the variable name to the file's path. visible(s) returns the line s (each line
# once, in order) without its comments, or "" inside a code fence. reason()
# prints a line "reason <text>" for --pr-gate to list.
MARKDOWN_AWK='
  function reason(line_number, text) { print "reason " name ":" line_number ": " text }
  function visible(s,    out, start, end, run) {
    sub(/\r$/, "", s)
    if (!in_comment) {
      run = s
      sub(/^[ \t>]+/, "", run)
      if (match(run, /^(```+|~~~+)/)) {
        if (!in_fence) {
          # Backticks further on in the line make it inline code, not a fence.
          if (substr(run, 1, 1) == "~" || index(substr(run, RLENGTH + 1), "`") == 0) {
            in_fence = NR
            fence_mark = substr(run, 1, 1)
            fence_length = RLENGTH
            return ""
          }
        } else if (substr(run, 1, 1) == fence_mark && RLENGTH >= fence_length &&
                   substr(run, RLENGTH + 1) ~ /^[ \t]*$/) {
          in_fence = 0
          return ""
        }
      }
      if (in_fence) return ""
    }
    out = ""
    while (1) {
      if (in_comment) {
        end = index(s, "-->")
        if (!end) return out
        s = substr(s, end + 3)
        in_comment = 0
      }
      start = index(s, "<!--")
      if (!start) return out s
      out = out substr(s, 1, start - 1)
      s = substr(s, start)
      # Not closed on its line, it is a comment only at the start of the line:
      # the mark in the text of a table row must not hide the rows below it.
      if (index(substr(s, 5), "-->") == 0 && out !~ /^[ \t>]*$/) return out s
      in_comment = NR
      s = substr(s, 5)
    }
  }
  function check_closed() {
    if (in_comment) reason(in_comment, "a comment starts here and does not end")
    if (in_fence) reason(in_fence, "a code fence starts here and does not end")
  }
'

# read_plan <file> -- prints "criteria <count>", the checkboxes under the plan's
# "## Acceptance criteria", and the reasons.
read_plan() {
  LC_ALL=C awk -v name="$1" "$MARKDOWN_AWK"'
    { line = visible($0) }
    line ~ /^##?[ \t]/ { inside = (line ~ /^##[ \t]+Acceptance criteria[ \t]*$/); next }
    inside && line ~ /^[ \t>]*([-*+]|[0-9]+[.)])[ \t]+\[[ xX]\]([ \t]|$)/ { criteria++ }
    END {
      check_closed()
      print "criteria " criteria + 0
    }
  ' "$1"
}

# read_review <file> <number of criteria> -- prints "commit <line>:<value>" and
# "digest <line>:<value>" from the report's first lines, and the reasons. With
# 0 criteria it does not compare the numbers.
read_review() {
  LC_ALL=C awk -v name="$1" -v criteria="$2" "$MARKDOWN_AWK"'
    function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }

    # split_row(row) -- fills cell[1..n] and returns n.
    function split_row(row,    n, i) {
      gsub(/\\[|]/, "\001", row)
      sub(/^[|]/, "", row)
      sub(/[|]$/, "", row)
      n = split(row, cell, "|")
      for (i = 1; i <= n; i++) {
        gsub(/\001/, "|", cell[i])
        cell[i] = trim(cell[i])
      }
      return n
    }

    # start_table(row, at) -- sets table to findings, criteria, or other.
    function start_table(row, at,    n, i) {
      n = split_row(row)
      table = "other"
      if (in_criteria) {
        table = "criteria"
        if (n != 3 || cell[1] != "AC" || cell[2] != "Verdict" || cell[3] != "Evidence")
          reason(at, "the columns must be | AC | Verdict | Evidence |")
        return
      }
      severity_column = finding_column = 0
      for (i = 1; i <= n; i++) {
        if (cell[i] == "Severity") severity_column = i
        if (cell[i] == "Finding") finding_column = i
      }
      if (severity_column && finding_column) {
        table = "findings"
        findings_tables++
      }
    }

    function findings_row(row, at,    severity) {
      split_row(row)
      severity = cell[severity_column]
      if (severity == "CRITICAL")
        reason(at, "a CRITICAL finding")
      else if (severity != "HIGH" && severity != "MEDIUM" && severity != "LOW")
        reason(at, "the severity is \"" severity "\"; write CRITICAL, HIGH, MEDIUM, or LOW, with nothing added")
    }

    function criteria_row(row, at,    n, id, evidence) {
      n = split_row(row)
      id = cell[1]
      if (n != 3 || id !~ /^AC[1-9][0-9]*$/) {
        reason(at, "not a row of the form | AC1 | met | <evidence> | (a | inside a cell is written \\|)")
        return
      }
      rows[id]++
      if (criteria && substr(id, 3) + 0 > criteria)
        reason(at, id " is not in the plan, which has " criteria " acceptance criteria")
      if (cell[2] == "not met")
        reason(at, id " is not met")
      else if (cell[2] != "met")
        reason(at, id " has the verdict \"" cell[2] "\"; write met or not met")
      evidence = cell[3]
      gsub(/—|–|[-` \t]/, "", evidence)
      if (evidence == "") reason(at, id " has no evidence")
    }

    # other_row(row, at) -- a table of another form, such as the state of
    # earlier findings, must not hold a CRITICAL one unseen: a row with a cell
    # CRITICAL counts, unless its other cells are numbers (a table of counts).
    function other_row(row, at,    n, i, critical, text) {
      n = split_row(row)
      for (i = 1; i <= n; i++) {
        gsub(/[*`]/, "", cell[i])
        if (cell[i] ~ /^CRITICAL([ \t]*[(].*)?$/) critical = 1
        else text = text cell[i]
      }
      gsub(/—|–|[-0-9 \t]/, "", text)
      if (critical && text != "")
        reason(at, "a CRITICAL row in a table without the columns Severity and Finding; an open finding belongs in the table of findings, a fixed one in the text")
    }

    function table_row(row, at) {
      if (table == "findings") findings_row(row, at)
      else if (table == "criteria") criteria_row(row, at)
      else other_row(row, at)
    }

    # end_held() -- the line held as a possible header was none.
    function end_held() {
      if (held ~ /^[|]/) {
        reason(held_at, "a table row outside a table: a table starts with its header and ends at a blank line or a comment")
        if (in_criteria) criteria_row(held, held_at)
      }
      held = ""
    }

    # head_line(what, s) -- the value of a line "- <what>: <value>".
    function head_line(what, s) {
      s = substr(s, length("- " what ":") + 1)
      gsub(/`/, "", s)
      head_count[what]++
      head_value[what] = NR ":" trim(s)
    }
    function check_head(what, key) {
      if (head_count[what] == 1)
        print key " " head_value[what]
      else
        print "reason " name ": " (head_count[what] ? head_count[what] " lines" : "no line") \
          " \"- " what ": ...\" before the first \"## \" heading; write one"
    }

    {
      line = visible($0)
      sub(/^[ \t>]+/, "", line)
      sub(/[ \t]+$/, "", line)
    }
    line ~ /^#+[ \t]/ {
      end_held()
      table = ""
      if (line ~ /^##?[ \t]/) in_criteria = 0
      if (line ~ /^##[ \t]/) after_head = 1
      if (line ~ /^##[ \t]+Acceptance criteria$/) {
        in_criteria = 1
        criteria_headings++
      }
      next
    }
    !after_head && index(line, "- Reviewed commit:") == 1 { head_line("Reviewed commit", line) }
    !after_head && index(line, "- Plan digest:") == 1 { head_line("Plan digest", line) }
    line == "" { end_held(); table = ""; next }
    table != "" { table_row(line, NR); next }
    line ~ /^[-|: \t]+$/ && line ~ /-/ && line ~ /[|]/ && held != "" {
      start_table(held, held_at)
      held = ""
      next
    }
    {
      end_held()
      if (index(line, "|")) {
        held = line
        held_at = NR
      }
    }
    END {
      end_held()
      check_closed()
      check_head("Reviewed commit", "commit")
      check_head("Plan digest", "digest")
      if (!findings_tables)
        print "reason " name ": no table with the columns Severity and Finding; with no finding, write the table with no rows"
      if (criteria_headings != 1) {
        print "reason " name ": " (criteria_headings ? criteria_headings " headings" : "no heading") \
          " \"## Acceptance criteria\"; write one"
      }
      for (i = 1; criteria_headings && i <= criteria; i++) {
        if (!rows["AC" i]) print "reason " name ": AC" i " is missing"
        if (rows["AC" i] > 1) print "reason " name ": AC" i " is there " rows["AC" i] " times"
      }
    }
  ' "$1"
}

# not_ready <text> -- one reason why the pull request may not be made.
not_ready() { printf '  - %s\n' "$1" >> "$tmp_dir/reasons"; }

# copy_reasons <file> -- not_ready for each "reason" line of read_plan or
# read_review.
copy_reasons() { sed -n 's/^reason /  - /p' "$1" >> "$tmp_dir/reasons"; }

# find_review -- sets review_file to the newest self-review report of slug, or
# to "". The date is matched digit by digit: *-<slug>.md would also find the
# report of the plan foo-<slug>.
find_review() {
  review_file=""
  for candidate in docs/reports/self-review-[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]-"$slug".md; do
    if [ -f "$candidate" ]; then review_file="$candidate"; fi
  done
}

# check_reviewed_commit <line>:<value> -- nothing but records and docs changed
# after the commit; lists the docs that did.
check_reviewed_commit() {
  reviewed="${1#*:}"
  case "$reviewed" in
    *[!0123456789abcdef]* | '' | ? | ?? | ??? | ???? | ????? | ??????)
      not_ready "$review_file:${1%%:*}: the reviewed commit is \"$reviewed\"; write its SHA, 7 or more hexadecimal digits"
      return 0
      ;;
  esac
  # A branch can have such a name too: the commit must start with it.
  reviewed_commit="$(git rev-parse --verify --quiet "$reviewed^{commit}" || true)"
  case "$reviewed_commit" in
    "$reviewed"*) ;;
    *)
      not_ready "$review_file:${1%%:*}: the reviewed commit $reviewed is not in this repository"
      return 0
      ;;
  esac
  if ! code_changes_since "$reviewed_commit" > "$tmp_dir/code" ||
    ! docs_changes_since "$reviewed_commit" > "$tmp_dir/docs"; then
    not_ready "git could not list the changes since the reviewed commit $reviewed"
    return 0
  fi
  if [ -s "$tmp_dir/code" ]; then
    not_ready "these files, neither records nor docs, changed after the reviewed commit $reviewed:"
    print_paths "$tmp_dir/code" | sed 's/^/  /' >> "$tmp_dir/reasons"
  fi
  if [ -s "$tmp_dir/docs" ]; then
    say "These docs changed after the reviewed commit $reviewed. The gate lets them pass, but a change that /sync-docs did not make needs a new review:"
    print_paths "$tmp_dir/docs"
  fi
}

# check_plan_digest <line>:<value> -- the plan is the one that was reviewed.
check_plan_digest() {
  if ! digest="$(./scripts/plan-visual.sh digest "$plan_file" 2>/dev/null)" || [ -z "$digest" ]; then
    not_ready "./scripts/plan-visual.sh digest did not give the digest of $plan_file"
  elif [ "${1#*:}" != "$digest" ]; then
    not_ready "$review_file:${1%%:*}: the plan changed after the review: the report has the digest \"${1#*:}\", the plan now has $digest"
  fi
}

# check_review -- the plan and its self-review report.
check_review() {
  slug=""
  if find_plan; then slug="$(plan_slug)"; fi
  if [ -z "$slug" ]; then
    not_ready "no single plan: $ACTIVE_PLAN_FILE names none that exists, and $PLANS_DIR does not hold exactly one"
    return 0
  fi
  say "Plan: $plan_file (from $plan_source)"
  if ! read_plan "$plan_file" > "$tmp_dir/plan"; then
    not_ready "$plan_file could not be read"
    return 0
  fi
  copy_reasons "$tmp_dir/plan"
  criteria="$(sed -n 's/^criteria //p' "$tmp_dir/plan")"
  case "$criteria" in
    '' | 0)
      criteria=0
      not_ready "$plan_file: no checkbox under \"## Acceptance criteria\""
      ;;
  esac

  find_review
  if [ -z "$review_file" ]; then
    not_ready "no self-review report docs/reports/self-review-<date>-$slug.md"
    return 0
  fi
  say "Self-review report: $review_file"
  if ! read_review "$review_file" "$criteria" > "$tmp_dir/review"; then
    not_ready "$review_file could not be read"
    return 0
  fi
  copy_reasons "$tmp_dir/review"
  digest_line="$(sed -n 's/^digest //p' "$tmp_dir/review")"
  [ -z "$digest_line" ] || check_plan_digest "$digest_line"
  commit_line="$(sed -n 's/^commit //p' "$tmp_dir/review")"
  [ -z "$commit_line" ] || check_reviewed_commit "$commit_line"
}

# pr_gate -- sets gate_exit and prints what it found.
pr_gate() {
  : > "$tmp_dir/reasons"
  check_status || not_ready "$status_reason"
  check_review
  if [ -s "$tmp_dir/reasons" ]; then
    gate_exit=1
    say "PR gate: fail"
    cat "$tmp_dir/reasons"
  else
    gate_exit=0
    say "PR gate: pass"
  fi
}

# --- main ---------------------------------------------------------------------

mode=run
case "${1:-}" in
  '') ;;
  --status) mode=status ;;
  --pr-gate) mode=pr-gate ;;
  -h | --help)
    usage
    exit 0
    ;;
  *)
    usage >&2
    refuse "unknown argument: $1"
    ;;
esac
if [ "$#" -gt 1 ]; then
  usage >&2
  refuse "unknown argument: $2"
fi

repo_root="$(git rev-parse --show-toplevel 2>/dev/null || true)"
if [ -z "$repo_root" ]; then
  warn "not inside a git repository"
  [ "$mode" = run ] || exit 1
  exit 2
fi
cd "$repo_root"

# The EXIT trap keeps the exit status. A signal sent to this script alone is
# handled once the check it waits for has ended; Ctrl-C and a signal to the
# process group end that check too. Either way no result is written.
have_lock=0
tmp_dir=""
cleanup() {
  [ -z "$tmp_dir" ] || rm -rf "$tmp_dir" || true
  if [ "$have_lock" -eq 1 ]; then
    rm -f "$RESULT_FILE.$$" || true
  fi
  release_lock || true
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/run-checks.XXXXXX")"

case "$mode" in
  run)
    # Called plainly: in a || list, set -e would be off inside it, and a report
    # that could not be written would not stop the run.
    run_checks
    exit "$exit_code"
    ;;
  status)
    status_exit=0
    check_status || status_exit=1
    printf '%s\n' "$status_reason"
    exit "$status_exit"
    ;;
  pr-gate)
    # Called plainly, as run_checks is: a step that fails in a way it does not
    # look for ends the script before it says pass.
    pr_gate
    exit "$gate_exit"
    ;;
esac
