#!/usr/bin/env sh
set -eu

# runtime-check-cli.sh -- builds ralph and uses it the way a user does.
# scripts/run-verify.sh runs it with the tests.
#
# .ralph/local/runtime-check/README.md says what it checks. The frame is that of
# .claude/skills/runtime-check/samples/cli.sh: leave it as it is, and change the
# part "yours" at the end.
#
# It ends with one of these, and prints the lines shown:
#   0  runtime-check: ok: <feature>       for each feature, then
#      runtime-check: passed in <n>s
#   1  runtime-check: broken: <feature>: <what was expected, and what came>
#   3  runtime-check: app did not start: <reason>
#   4  runtime-check: cannot run: <the missing tool, and how to get it>
#
# In "yours":
#   - Two runs at the same time must not meet. Let the app write below $tmp only
#     (its files, its HOME).
#   - Wait for an answer or for a text, never for a number of seconds.
#   - A step is a function. It fails when a command in it fails, and the last
#     line it printed is the reason. Without a tool it needs, it calls missing.
#   - What helps to understand a failure goes to $tmp/evidence. When a feature
#     is broken or the app does not start, it is kept in
#     .harness/state/runtime-check/, which git ignores.

# In seconds: the app has to be ready within START_LIMIT, and everything has to
# be done within TOTAL_LIMIT.
START_LIMIT=60
TOTAL_LIMIT=300

# --- frame: the same in server.sh and cli.sh ----------------------------------

say() { printf 'runtime-check: %s\n' "$*"; }

root="$(cd "$(dirname "$0")/../../.." && pwd)"
cd "$root"
# Used by "yours": the directory of the check's other files.
# shellcheck disable=SC2034
helpers="$root/.ralph/local/runtime-check"
name="$(basename "$0" .sh)"
began="$(date +%s)"
if ! tmp="$(mktemp -d "${TMPDIR:-/tmp}/runtime-check.XXXXXX")"; then
  say "cannot run: no directory can be made in ${TMPDIR:-/tmp}; set TMPDIR to one that is writable"
  exit 4
fi
mkdir "$tmp/evidence" "$tmp/home" "$tmp/work"
feature=""  # the one that is being checked; empty while the app starts
step_log="" # what the step that runs now, or ran last, prints
children="" # what background started and may still run
result=0

# background <log> <function> [<argument>...] -- starts it, and sets pid. In bash
# it gets a process group of its own. dash stops for good at "set -m" when this
# script runs in the background of a terminal.
background() {
  log="$1"
  shift
  if [ -n "${BASH_VERSION:-}" ]; then set -m; fi
  "$@" > "$log" 2>&1 < /dev/null &
  set +m
  pid=$!
  children="$children $pid"
}

# started_here -- what has to be stopped: the process groups of the children, and
# every process below this script. Each finds some that the other does not: a
# process whose parent has ended, and, in a sandbox that refuses ps, a child of a
# child. dash has no groups here, so there a process whose parent has ended is
# not found and stays. When a step starts one, end it in "yours".
started_here() {
  for child in $children; do echo "-$child $child"; done
  ps -A -o pid= -o ppid= | awk -v top="$$" '
    { parent[$1] = $2 }
    END {
      for (pid in parent) {
        up = parent[pid]
        while (up != top && up in parent && parent[up] != up) up = parent[up]
        if (up == top) print pid
      }
    }
  '
}

any_runs() {
  for one in "$@"; do
    if kill -s 0 -- "$one"; then return 0; fi
  done
  return 1
}

# stop_all -- asks all of them to end, and after five seconds kills the rest. A
# daemon, which left its parent and its group, is not found; end it in "yours".
stop_all() {
  left="$(started_here)"
  # shellcheck disable=SC2086 # a list of process ids
  kill -s TERM -- $left
  tries=0
  # shellcheck disable=SC2086
  while [ "$tries" -lt 50 ] && any_runs $left; do
    sleep 0.1
    tries=$((tries + 1))
  done
  # shellcheck disable=SC2046,SC2086
  kill -s KILL -- $left $(started_here)
  wait
}

# finish <exit code> -- the one way out: leaves no process and no temporary file.
finish() {
  set +e
  trap - EXIT
  trap '' HUP INT TERM ALRM
  stop_all 2> /dev/null
  case "$1" in
    1 | 3)
      kept=".harness/state/runtime-check/$name"
      if [ -n "$(ls -A "$tmp/evidence")" ] && mkdir -p "${kept%/*}" && rm -rf "$kept" && mv "$tmp/evidence" "$kept"; then
        echo "  evidence: $kept"
      fi
      ;;
  esac
  rm -rf "$tmp"
  exit "$1"
}

# last_said -- the last line the step printed: the reason, when it failed.
last_said() { tail -n 1 "$step_log" | LC_ALL=C grep . || echo "no reason was given"; }

# show_logs -- the end of what the step and the app said. The logs of the other
# steps are only kept.
show_logs() {
  for log in "$tmp/evidence"/*.log; do
    case "$log" in
      "$step_log") ;;
      */start-*.log | */step-*.log) continue ;;
    esac
    if [ -s "$log" ]; then tail -n 20 "$log" | LC_ALL=C sed "s/^/  ${log##*/} | /"; fi
  done
}

cannot_run() {
  say "cannot run: $1"
  finish 4
}
# need <command> <how to get it>
need() {
  command -v "$1" > /dev/null 2>&1 || cannot_run "$1 is missing; $2"
}
did_not_start() {
  show_logs
  say "app did not start: $1"
  finish 3
}
broken() {
  show_logs
  say "broken: $feature: $1"
  result=1
}

# stop_here <reason> -- ends the check at the point it has reached.
stop_here() {
  if [ -z "$feature" ]; then did_not_start "$1"; fi
  broken "$1"
  finish 1
}
trap 'rc=$?; set +e; stop_here "the check itself failed with exit code $rc"' EXIT
trap 'stop_here "still not done at the time limit (${START_LIMIT}s to start, ${TOTAL_LIMIT}s in all)"' ALRM
trap 'finish 129' HUP
trap 'finish 130' INT
trap 'finish 143' TERM

# watch_limits -- sends this script ALRM when it reaches a limit.
watch_limits() {
  seconds=0
  while [ "$seconds" -lt "$TOTAL_LIMIT" ]; do
    sleep 1
    kill -0 $$ || exit 0
    seconds=$((seconds + 1))
    if [ "$seconds" -eq "$START_LIMIT" ] && [ ! -e "$tmp/started" ]; then break; fi
  done
  kill -ALRM $$
}
need ps "install procps"
background /dev/null watch_limits

# missing <tool> <how to get it> -- ends the step: it cannot check anything.
missing() {
  echo "$1 is missing; $2" > "$tmp/missing"
  exit 1
}

# run <function> [<argument>...] -- runs a step, and waits. What it prints goes to
# $step_log, a file of its own, so no later step covers it. Sets rc. The step is
# in the background, because a shell heeds a signal such as the time limit while
# it waits, and not while it runs a command. Do not write "if run" or "run ||":
# bash then goes on in the step after a command that failed.
run() {
  rc=0
  background "$step_log" "$@"
  wait "$pid" || rc=$?
  # Another process may get its number, unless something still runs in its group.
  if ! kill -s 0 -- "-$pid" 2> /dev/null; then children="${children% "$pid"}"; fi
  if [ -e "$tmp/missing" ]; then cannot_run "$(cat "$tmp/missing")"; fi
}

# start <function> [<argument>...] -- a step without which there is no app.
start() {
  step_log="$tmp/evidence/start-$1.log"
  run "$@"
  if [ "$rc" -ne 0 ]; then did_not_start "$(last_said)"; fi
}

# check <feature> <function> [<argument>...] -- the step that uses one feature.
# $work is an empty directory of its own.
check() {
  : > "$tmp/started"
  feature="$1"
  shift
  work="$tmp/work/$feature"
  mkdir -p "$work"
  step_log="$tmp/evidence/step-$feature.log"
  run "$@"
  if [ "$rc" -eq 0 ]; then say "ok: $feature"; else broken "$(last_said)"; fi
}

# all_checked -- the end.
all_checked() {
  if [ "$result" -eq 0 ]; then say "passed in $(($(date +%s) - began))s"; fi
  finish "$result"
}

# want <what> <expected> <got> -- ends the step when they differ.
want() {
  if [ "$2" != "$3" ]; then
    echo "expected $1 to be \"$2\", got \"$3\""
    exit 1
  fi
}

# want_text <text> <what> <file> -- ends the step when <file> does not hold it.
want_text() {
  if ! grep -qF -- "$1" "$3"; then
    echo "expected \"$1\" in $2, got \"$(head -c 200 "$3" | LC_ALL=C tr '\r\n' '  ')\""
    exit 1
  fi
}

# --- end of the frame ---------------------------------------------------------

# --- yours --------------------------------------------------------------------

need go "install Go"
need git "install Git"
need python3 "install Python 3; drive-terminal needs it"
# The python3 on PATH may be a shim, such as that of mise, which looks for its
# settings in HOME. This is the program behind it.
python="$(python3 -c 'import sys; print(sys.executable)')"

# The three features use one project, one after the other.
project="$tmp/project"
mkdir "$project" "$tmp/bin"

# ralph init looks for claude and codex, and ralph doctor asks for their
# versions. These two answer that, so the check ends the same on a machine that
# has neither, such as the one of CI.
for cli in claude codex; do
  printf '#!/bin/sh\necho "1.0.0 (a stand-in)"\n' > "$tmp/bin/$cli"
  chmod +x "$tmp/bin/$cli"
done

# in_project <command> [<argument>...] -- runs it in the project. It gets these
# variables and no other: HOME is not the only one that leads to the user's
# settings (ZDOTDIR and CODEX_HOME do too).
in_project() {
  (cd "$project" && env -i PATH="$tmp/bin:$PATH" HOME="$tmp/home" TMPDIR="$tmp" GIT_CONFIG_NOSYSTEM=1 "$@")
}

# need_project -- ends a step that has no project to work on.
need_project() {
  if [ ! -f "$project/.ralph/manifest.toml" ]; then
    echo "ralph init left no project to work on"
    exit 1
  fi
}

build() { go build -o "$tmp/ralph" ./cmd/ralph; }
runs() { in_project "$tmp/ralph" version; }
start build
start runs

# setting <table> <key> -- its value in the project's ralph.toml.
setting() {
  awk -v table="$1" -v key="$2" '
    /^\[/ { here = ($0 == table) }
    here && $1 == key { print $3 }
  ' "$project/ralph.toml"
}

# The mark "┃" is at the question that reads the keys. No answer is the one the
# template's ralph.toml has, so an answer that gets lost shows.
init() {
  in_project git init -q
  in_project "$python" "$helpers/drive-terminal" "$tmp/ralph" init << 'STEPS'
wait > project
type -one
wait > project-one
key enter
wait ┃ Language packs
type /golang
wait > • golang
key enter
key space
wait > ✓ golang
key enter
wait > Both
key enter
wait ┃ Have the other AI check each plan
type y
wait ┃ Have the other AI review each change
type y
wait ┃ Does CI run your tests
type y
wait ┃ Merge pull requests
type n
wait Scaffolding "project-one"
STEPS
  while read -r table key answer; do
    want "$key of $table in ralph.toml" "$answer" "$(setting "$table" "$key")"
  done << 'ANSWERS'
[doctor] require_claude_cli true
[doctor] require_codex_cli true
[standard] plan_advisory true
[standard] cross_review true
[org.review] plan_advisory true
[org.review] cross_review true
[org.gate] regate_checks "ci"
[org.director] auto_merge false
ANSWERS
  for file in AGENTS.md .ralph/manifest.toml .claude/skills/plan/SKILL.md .agents/skills/plan/SKILL.md \
    packs/languages/golang/verify.sh; do
    if [ ! -s "$project/$file" ]; then
      echo "expected ralph init to write $file"
      exit 1
    fi
  done
}

# AGENTS.md holds a block that belongs to ralph. upgrade puts back a line that
# was changed in it, and keeps the lines around it.
upgrade() {
  need_project
  { echo "Our first line."; cat "$project/AGENTS.md"; echo "Our last line."; } > "$work/wanted"
  awk '
    after_begin { $0 = "Changed by hand."; after_begin = 0 }
    /^<!-- BEGIN RALPH MANAGED/ { after_begin = 1 }
    { print }
  ' "$work/wanted" > "$project/AGENTS.md"
  want_text "Changed by hand." "AGENTS.md before the upgrade" "$project/AGENTS.md"
  in_project "$tmp/ralph" upgrade
  if ! diff "$work/wanted" "$project/AGENTS.md" > "$work/differences"; then
    cat "$work/differences"
    echo "expected AGENTS.md with ralph's block put back and our lines kept, got other lines: $(grep '^[<>]' "$work/differences" | head -n 3 | tr '\n' ' ')"
    exit 1
  fi
}

doctor() {
  need_project
  code=0
  in_project "$tmp/ralph" doctor --strict > "$work/said" 2>&1 || code=$?
  cat "$work/said"
  want "the scaffold checks that did not pass" "" "$(grep 'Scaffold: ' "$work/said" | grep -v ': pass$' | tr '\n' ' ')"
  want_text "Scaffold: " "the answer of ralph doctor" "$work/said"
  want "the exit code of ralph doctor --strict" 0 "$code"
}

check init init
check upgrade upgrade
check doctor doctor

all_checked
