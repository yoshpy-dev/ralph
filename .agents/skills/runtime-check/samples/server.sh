#!/usr/bin/env sh
set -eu

# runtime-check-<kind>.sh -- starts this repository's app and uses it the way a
# user does. scripts/run-verify.sh runs it with the tests.
#
# A sample for a web app or an API. Copy it to
# .ralph/local/test.d/runtime-check-web.sh, or runtime-check-api.sh, make it
# executable, and write the part "yours" at the end. Leave the frame as it is.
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
#     (its database, its HOME), and use a free port. HOME alone is not enough:
#     when the user has exported XDG_CONFIG_HOME and the like, they lead to the
#     user's files all the same.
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

# --- server: starts it on a free port, and waits for its first answer ---------

free_port() {
  python3 -c 'import socket; s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])' 2> /dev/null ||
    node -e 'const s = require("net").createServer(); s.listen(0, "127.0.0.1", () => { console.log(s.address().port); s.close(); })'
}

# app_said -- why the app ended: the last line of its log that names an error, as
# in "TypeError: ...", or else the last line. Node ends with its version.
app_said() {
  LC_ALL=C awk '
    NF { last = $0 }
    /(^|[ \t])[A-Za-z0-9_.]*(Error|Exception)( \[[A-Z0-9_]+\])?: / { error = $0 }
    END {
      sub(/^[ \t]+/, "", error)
      print (error == "" ? last : error)
    }
  ' "$tmp/evidence/app.log"
}

app_runs() {
  if ! kill -0 "$app" 2> /dev/null; then
    echo "it ended before it answered: $(app_said)"
    exit 1
  fi
}

# first_answer <path> -- waits until <path> answers with a status below 400.
first_answer() {
  until curl -fsS --max-time 5 -o /dev/null "$url$1" 2> "$tmp/answer"; do
    mv "$tmp/answer" "$tmp/evidence/answer.log"
    app_runs
    sleep 0.2
  done
  rm -f "$tmp/evidence/answer.log"
  # Another program may have taken the port in the meantime.
  app_runs
}

# serve <function> <path> -- starts the app with <function>, which reads $port.
# It is ready when <path> answers. Sets url.
serve() {
  need curl "install curl"
  port="$(free_port)" || cannot_run "python3 and node are missing; install one of them"
  url="http://127.0.0.1:$port"
  background "$tmp/evidence/app.log" "$1"
  app="$pid"
  start first_answer "$2"
}

# --- yours --------------------------------------------------------------------

need npm "install Node.js"

# Start what users get, a build when there is one. It listens on 127.0.0.1 and
# $port, and keeps its data below $tmp.
# npm runs with the user's own HOME and XDG_*: without them, an npm that is a
# shim, such as that of mise, may not find the program behind it. So use the
# settings of the app, such as DATA_DIR here, to put every place where it keeps
# files below $tmp.
start_app() { HOST=127.0.0.1 PORT="$port" DATA_DIR="$tmp/data" npm start; }
serve start_app /

# status_of <curl argument>... -- asks the app. Prints the status, and writes the
# answer to $work/answer.
status_of() { curl -sS --max-time 10 -o "$work/answer" -w '%{http_code}' "$@"; }

home() {
  want "the status of /" 200 "$(status_of "$url/")"
  want_text "<h1>Items</h1>" "the home page" "$work/answer"
}

# A feature that changes something: ask for it again, and look at the change.
add_item() {
  want "the status of POST /items" 201 "$(status_of -d name=tea "$url/items")"
  want "the status of /items" 200 "$(status_of "$url/items")"
  want_text "name=tea" "the list of items" "$work/answer"
}

# in_browser <tag> -- for a web app: runs the test tagged @<tag> in
# .ralph/local/runtime-check/*.check.mjs with Playwright. Its temporary files go
# below $work, because it leaves some behind.
in_browser() {
  playwright="$root/node_modules/.bin/playwright"
  if [ ! -x "$playwright" ]; then
    missing @playwright/test "run: npm install --save-dev @playwright/test"
  fi
  if TMPDIR="$work" RUNTIME_CHECK_URL="$url" RUNTIME_CHECK_EVIDENCE="$tmp/evidence/$1" \
    "$playwright" test --config "$helpers/playwright.config.mjs" --grep "@$1( |\$)"; then
    return 0
  fi
  if grep -qE "Executable doesn't exist|missing dependencies to run browsers" "$step_log"; then
    missing "the browser of Playwright" "run: npx playwright install chromium"
  fi
  # The reason on one line: the first error, and what was expected and received.
  awk '
    /^ *([A-Za-z]*Error:|Test timeout of|Expected[^:]*:|Received[^:]*:)/ && !seen[$1]++ {
      sub(/^ +/, "")
      reason = reason (reason == "" ? "" : "; ") $0
    }
    END { print reason }
  ' "$step_log"
  exit 1
}

check home home
check add-item add_item
# check search in_browser search

all_checked
