#!/usr/bin/env bash
# tests/test-runtime-check.sh -- scripts/runtime-check.sh: what it reads as the
# stack, where an answer is kept and who sees it, and when it says a check was
# built, proved, or planned; the SessionStart hook that tells the model of a
# stack for which nothing was proposed; and the samples of the runtime-check
# skill, run with stand-in apps (plan 2027-01-01-runtime-check, slices S1 to S3).
#
# Every case works in a small repository of its own below one temporary
# directory, so nothing is written to this repository or its git directory.
# Each section is a function with a directory of its own, and the sections run
# in twelve lanes at a time (the end of this file), because starting processes
# is what takes the time. Arguments are letters of sections, to run only those.
# The checks that `prove` runs are stand-ins (write_check): they say what the
# file `app` in their repository tells them to.
set -u

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
SCRIPT="$REPO_ROOT/scripts/runtime-check.sh"

if [ ! -x "$SCRIPT" ]; then
  echo "FAIL: $SCRIPT not found or not executable"
  exit 1
fi

# Nothing comes from the caller's environment.
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_PREFIX
unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME
unset CLAUDE_CODE_SESSION_ATTENDED RALPH_WIP_CHECKPOINT RALPH_PRIMARY_CLI

# The end of this file counts these lines.
pass() { printf '  PASS: %s\n' "$1"; }
fail() { printf '  FAIL: %s\n' "$1"; }
skip() { printf '  SKIP: %s\n' "$1"; }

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

workdir="$(mktemp -d "${TMPDIR:-/tmp}/test-runtime-check.XXXXXX")"
workdir="$(cd "$workdir" && pwd -P)"
cleanup() {
  # shellcheck disable=SC2046 # a list of process ids
  kill $(jobs -p) 2>/dev/null
  chmod -R u+rwX "$workdir" 2>/dev/null
  rm -rf "$workdir"
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

mkdir -p "$workdir/home"
export HOME="$workdir/home"
export GIT_CONFIG_GLOBAL="$workdir/home/.gitconfig" GIT_CONFIG_NOSYSTEM=1 GIT_TERMINAL_PROMPT=0
git config --global user.name "Ralph Test"
git config --global user.email "ralph-test@example.com"
git config --global init.defaultBranch main
git config --global advice.detachedHead false
git config --global commit.gpgsign false

CHECK_DIR=.ralph/local/runtime-check
ANSWERS="$CHECK_DIR/answers"
CHECK=.ralph/local/test.d/runtime-check-web.sh
TAB="$(printf '\t')"
first_day="$(date -u '+%Y-%m-%d')"

# --- fixtures ----------------------------------------------------------------

base="$workdir/base"
mkdir -p "$base"
printf '# demo\n' > "$base/README.md"
(cd "$base" && git init -q && git add -A && git commit -qm init) || exit 1

repo_count=0
# new_repo [<branch>] -- sets repo to a fresh repository on <branch>
# (feat/demo unless named), with no app in it.
new_repo() {
  repo_count=$((repo_count + 1))
  repo="$area/repo$repo_count"
  cp -R "$base" "$repo"
  case "${1:-feat/demo}" in
    main) ;;
    *) git -C "$repo" checkout -q -b "${1:-feat/demo}" ;;
  esac
}

# new_web_repo [<branch>] -- new_repo with a Next.js app.
new_web_repo() {
  new_repo "$@"
  put package.json '{"dependencies": {"next": "15.0.0"}}'
}

# put <path> <content> -- writes a file of the current repository.
put() {
  mkdir -p "$repo/$(dirname "$1")"
  printf '%s\n' "$2" > "$repo/$1"
}

# with_day <file> -- the file with <day> for the date that the script has just
# written. That is the day on which this test began, or the next one, when it runs
# past midnight UTC. Any other date stays as it is.
with_day() {
  sed -e "s/$first_day/<day>/" -e "s/$(date -u '+%Y-%m-%d')/<day>/" "$1"
}

# rc_run <args>... -- runs the script at the root of the current repository.
# Sets out, err, and rc. It is this repository's script, not a copy: the first
# run of a new file is slow on macOS.
script_to_run="$SCRIPT"
rc_run() {
  out="$(cd "$repo" && "$script_to_run" "$@" 2> "$area/err")"
  rc=$?
  err="$(< "$area/err")"
}

# value <key> -- the value of <key> in out.
value() {
  local line
  while IFS= read -r line; do
    case "$line" in "$1="*) printf '%s\n' "${line#"$1="}" ;; esac
  done <<< "$out"
}

# status_is <name> <key> <want> -- one line of status in the current repository.
status_is() {
  rc_run status
  assert_eq "$1" "$3" "$(value "$2")"
}

# write_check [<path>] -- a stand-in for a runtime check. The file app next to
# it in the repository says how the app is: ok, or what goes wrong.
write_check() {
  mkdir -p "$repo/.ralph/local/test.d" "$repo/.ralph/local/runtime-check"
  cat > "$repo/${1:-$CHECK}" <<'EOF'
#!/usr/bin/env sh
root="$(cd "$(dirname "$0")/../../.." && pwd)"
case "$(cat "$root/app")" in
  ok)
    echo "runtime-check: ok: search"
    echo "runtime-check: ok: login"
    echo "runtime-check: passed in 1s"
    ;;
  broken-search)
    echo "runtime-check: broken: search: want 3 results, got 0"
    exit 1
    ;;
  broken-login)
    echo "runtime-check: broken: login: want the home page, got 500"
    exit 1
    ;;
  broken-both)
    echo "runtime-check: broken: search: want 3 results, got 0"
    echo "runtime-check: broken: login: want the home page, got 500"
    exit 1
    ;;
  broken-silent) exit 1 ;;
  broken-no-colon)
    echo "runtime-check: broken: search"
    exit 1
    ;;
  broken-other-no-colon)
    echo "runtime-check: broken: search: want 3 results, got 0"
    echo "runtime-check: broken: login"
    exit 1
    ;;
  broken-exit-0)
    echo "runtime-check: broken: search: want 3 results, got 0"
    ;;
  broken-prefix)
    echo "runtime-check: broken: search-box: want a box, got none"
    exit 1
    ;;
  down)
    echo "runtime-check: app did not start: no answer in 60s"
    exit 3
    ;;
  no-tool)
    echo "runtime-check: cannot run: python3 is missing"
    exit 4
    ;;
  broken-writes)
    echo "one more run" >> "$root/.ralph/local/runtime-check/results.txt"
    echo "runtime-check: broken: search: want 3 results, got 0"
    exit 1
    ;;
  hang)
    sleep 300 &
    echo "$!" > "$root/hang.pid"
    echo "$$" >> "$root/hang.pid"
    wait
    ;;
  hang-starts-more)
    trap 'sleep 300 & echo "$!" >> "$root/hang.pid"' TERM
    echo "$$" > "$root/hang.pid"
    while :; do sleep 0.2; done
    ;;
esac
EOF
  chmod +x "$repo/${1:-$CHECK}"
}

# running_of <file> -- the process ids of the file that are still running.
running_of() {
  local pid
  while IFS= read -r pid; do
    if kill -0 "$pid" 2> /dev/null; then echo "$pid"; fi
  done < "$1"
}

# left_of <file> -- those that still run after up to twenty seconds: a process that
# was killed needs a moment to go, and a longer one on a loaded computer.
left_of() {
  local tries=0
  while [ -n "$(running_of "$1")" ] && [ "$tries" -lt 200 ]; do
    sleep 0.1
    tries=$((tries + 1))
  done
  running_of "$1"
}

# from_mark <start of the clock> <file> -- a sed command that lets the clock of a
# script wait, at most a minute, until <file> is there. A shortened limit then
# counts from where the case needs it, however long the computer took to get there.
from_mark() {
  # shellcheck disable=SC2016 # for the script
  printf 's~^  %s$~  tries=0; until [ -e "%s" ] || [ "$tries" -ge 600 ]; do sleep 0.1; tries=$((tries + 1)); done; %s~' \
    "$1" "$2" "$1"
}

# counted_from <name> <script> <file> -- the clock of the script did wait for the
# file, and the app did make it. Without this, a case whose clock no longer waits
# would go back to depending on the speed of the computer, and nobody would see.
counted_from() {
  local made=no
  if [ -e "$3" ]; then made=yes; fi
  assert_eq "$1: the limit counted from the mark of the app" "1|yes" "$(grep -c 'until \[ -e' "$2")|$made"
}

# new_checked_repo -- a Next.js app with the stand-in check, all committed.
new_checked_repo() {
  new_web_repo
  put .gitignore 'hang.pid'
  put app ok
  write_check
  commit_all
}

# prove_features <feature>... -- breaks the app, proves, and mends it.
prove_features() {
  local feature
  for feature in "$@"; do
    put app "broken-$feature"
    rc_run prove "$CHECK" "$feature"
    [ "$rc" -eq 0 ] || fail "fixture: prove $feature failed: $err"
  done
  put app ok
}

commit_all() { (cd "$repo" && git add -A && git commit -qm "${1:-change}"); }

# stack_row <want> <path> <content> [<path> <content>]... -- the stack of a
# repository that holds these files, untracked. An empty <want> also asks for
# state=none, so that a script that prints nothing does not pass.
stack_row() {
  local want="$1" label="${2:-}"
  shift
  repo="$stack_repo"
  git -C "$repo" clean -fdxq
  while [ "$#" -ge 2 ]; do
    put "$1" "$2"
    shift 2
  done
  rc_run status
  local state=unanswered
  [ -n "$want" ] || state=none
  assert_eq "$section. ${stack_label:-$label} -> ${want:-none}" "$state|$want|0" \
    "$(value state)|$(value stack)|$rc"
  stack_label=""
}

# stack_rows <letter> -- gives the rows of this section their repository.
stack_rows() {
  section="$1"
  stack_label=""
  new_repo
  stack_repo="$repo"
}

# The sections. Their bodies are not indented, because they hold text of several
# lines.

# --- A. the stack: one row for each line of the table; Node and Go ------------

section_A() {
echo "A. what the stack is read from: Node and Go"

stack_rows A

node_row() { # <dependency> <want>
  stack_label="package.json with $1 in dependencies"
  stack_row "$2" package.json "{\"dependencies\": {\"$1\": \"1.0.0\"}}"
}
node_row next web:next
node_row nuxt web:nuxt
node_row astro web:astro
node_row gatsby web:gatsby
node_row @sveltejs/kit web:sveltekit
node_row @remix-run/dev web:remix
node_row @react-router/dev web:react-router
node_row @angular/core web:angular
node_row react-scripts web:react-scripts
node_row express api:express
node_row fastify api:fastify
node_row koa api:koa
node_row hono api:hono
node_row @nestjs/core api:nestjs

stack_label="package.json with next in devDependencies"
stack_row web:next package.json '{"devDependencies": {"next": "1"}}'
stack_label="vite next to an index.html"
stack_row web:vite package.json '{"devDependencies": {"vite": "1"}}' index.html '<html></html>'
stack_label="package.json with bin"
stack_row cli:node-bin package.json '{"name": "tool", "bin": {"tool": "./tool.js"}}'

go_row() { # <module> <want>
  stack_label="go.mod that requires $1"
  stack_row "$2" go.mod "module example.com/demo

go 1.27

require (
	$1 v1.0.0
	golang.org/x/text v0.1.0 // indirect
)"
}
go_row github.com/gin-gonic/gin api:gin
go_row github.com/labstack/echo/v4 api:echo
go_row github.com/gofiber/fiber/v2 api:fiber
go_row github.com/go-chi/chi/v5 api:chi
go_row github.com/gorilla/mux api:gorilla-mux
go_row github.com/spf13/cobra cli:cobra
go_row github.com/urfave/cli/v2 cli:urfave-cli
go_row github.com/alecthomas/kong cli:kong
go_row github.com/charmbracelet/bubbletea cli:bubbletea
go_row charm.land/bubbletea/v2 cli:bubbletea

stack_label="go.mod with a require on one line"
stack_row cli:cobra go.mod 'module example.com/demo
require github.com/spf13/cobra v1.0.0'
stack_label="go.mod with only main.go"
stack_row app:go-main go.mod 'module example.com/demo' main.go 'package main'
stack_label="go.mod with only cmd/demo/main.go"
stack_row app:go-main go.mod 'module example.com/demo' cmd/demo/main.go 'package main'
stack_label="go.mod with a known dependency and main.go"
stack_row cli:cobra go.mod 'module example.com/demo
require github.com/spf13/cobra v1.0.0' main.go 'package main'

stack_label="several manifests, each name once and in order"
stack_row "api:express cli:cobra web:next" \
  apps/web/package.json '{"dependencies": {"next": "1", "express": "1"}}' \
  apps/admin/package.json '{"dependencies": {"next": "1"}}' \
  go.mod 'require github.com/spf13/cobra v1'
}

# --- L. the stack: Python and Rust --------------------------------------------

section_L() {
echo "L. what the stack is read from: Python and Rust"

stack_rows L

python_row() { # <package> <want>
  stack_label="pyproject.toml with $1 in [project] dependencies"
  stack_row "$2" pyproject.toml "[project]
name = \"demo\"
dependencies = [
  \"uvicorn[standard]>=0.1\", # a comment ]
  \"$1>=1.0\",
]"
  stack_label="requirements.txt with $1"
  stack_row "$2" requirements.txt "# comment
-r other.txt
$1==1.0"
}
python_row django web:django
python_row Flask web:flask
python_row streamlit web:streamlit
python_row gradio web:gradio
python_row 'fastapi[standard]' api:fastapi

stack_label="pyproject.toml with dependencies on one line"
stack_row web:django pyproject.toml '[project]
dependencies = ["requests", "django>=4; python_version > \"3.9\""]'
stack_label="pyproject.toml with a Poetry dependency"
stack_row web:flask pyproject.toml '[tool.poetry.dependencies]
python = "^3.12"
Flask = { version = "^3", extras = ["async"] }'
stack_label="requirements-dev.txt"
stack_row web:django requirements-dev.txt 'Django ~= 5.0'
stack_label="pyproject.toml with [project.scripts]"
stack_row cli:python-scripts pyproject.toml '[project]
name = "demo"
[project.scripts]
demo = "demo:main"'
stack_label="pyproject.toml with [tool.poetry.scripts]"
stack_row cli:python-scripts pyproject.toml '[tool.poetry.scripts]
demo = "demo:main"'

rust_row() { # <crate> <want>
  stack_label="Cargo.toml with $1"
  stack_row "$2" Cargo.toml "[package]
name = \"demo\"

[dependencies]
serde = \"1\"
$1 = { version = \"1\" }" src/main.rs 'fn main() {}'
}
rust_row axum api:axum
rust_row actix-web api:actix-web
rust_row rocket api:rocket
rust_row warp api:warp
rust_row clap cli:clap

stack_label="Cargo.toml with [dependencies.axum]"
stack_row api:axum Cargo.toml '[dependencies.axum]
version = "0.7"'
stack_label="Cargo.toml with axum.workspace = true"
stack_row api:axum Cargo.toml '[dependencies]
axum.workspace = true'
stack_label="Cargo.toml with [dependencies] after a table for one target"
stack_row api:axum Cargo.toml "[target.'cfg(unix)'.dependencies]
clap = \"4\"
[dependencies] # for all targets
axum = \"0.7\""
stack_label="Cargo.toml with only src/main.rs"
stack_row app:rust-bin Cargo.toml '[package]' src/main.rs 'fn main() {}'
stack_label="Cargo.toml with only [[bin]]"
stack_row app:rust-bin Cargo.toml '[package]
[[bin]]
name = "demo"'
}

# --- B. what is not read -----------------------------------------------------

section_B() {
echo "B. what gives no stack"
stack_rows B

stack_label="an empty repository"
stack_row ""
stack_label="a React library (peerDependencies only)"
stack_row "" package.json '{"peerDependencies": {"react": "19", "next": "15"}, "devDependencies": {"typescript": "5"}}'
stack_label="vite without an index.html"
stack_row "" package.json '{"devDependencies": {"vite": "1"}}'
stack_label="vite with an index.html in another directory"
stack_row "" package.json '{"devDependencies": {"vite": "1"}}' demo/index.html '<html></html>'
stack_label="a Go module without main.go"
stack_row "" go.mod 'module example.com/demo' demo.go 'package demo'
stack_label="a Go module with an indirect dependency only"
stack_row "" go.mod 'require github.com/spf13/cobra v1.0.0 // indirect'
stack_label="a Go module that only replaces a known one"
stack_row "" go.mod 'replace github.com/spf13/cobra => ../cobra'
stack_label="a Rust library"
stack_row "" Cargo.toml '[dependencies]
serde = "1"
[dev-dependencies]
axum = "0.7"' src/lib.rs ''
stack_label="a Python library"
stack_row "" pyproject.toml '[project]
dependencies = ["requests"]
[project.optional-dependencies]
web = ["django"]'
stack_label="a dependency of one Rust target"
stack_row "" Cargo.toml "[dependencies]
serde = \"1\"
[target.'cfg(unix)'.dev-dependencies]
axum = \"0.7\"" src/lib.rs ''
stack_label="a dependency of a Hatch environment"
stack_row "" pyproject.toml '[project]
name = "demo"
[tool.hatch.envs."py{310,311}"]
dependencies = ["flask"]'
stack_label="names that only start like a known one"
stack_row "" requirements.txt 'flask-cors
django_extensions' package.json '{"dependencies": {"next-auth": "1", "express-session": "1"}}'
stack_label="known names elsewhere in package.json"
stack_row "" package.json '{"name": "next", "keywords": ["express"], "scripts": {"next": "x"}, "config": {"dependencies": {"next": "1"}, "bin": "x"}}'
stack_label="a package.json that is not valid JSON"
stack_row "" package.json '{"dependencies: {'

# Each directory holds another framework, so a failure shows which was read.
set -- .hidden next node_modules nuxt vendor astro test gatsby tests @sveltejs/kit \
  e2e @remix-run/dev testdata @react-router/dev fixtures @angular/core example react-scripts \
  examples express sample fastify samples koa templates hono docs @nestjs/core
top=()
below=()
while [ "$#" -gt 0 ]; do
  top+=("$1/app/package.json" "{\"dependencies\": {\"$2\": \"1\"}}")
  below+=("packages/$1/package.json" "{\"dependencies\": {\"$2\": \"1\"}}")
  shift 2
done
stack_label="manifests below each skipped directory"
stack_row "" "${top[@]}"
stack_label="manifests below each skipped directory of packages/"
stack_row "" "${below[@]}"

stack_label="an ignored manifest"
stack_row "" .gitignore 'out/' out/package.json '{"dependencies": {"next": "1"}}'

stack_label="package.json on one line"
stack_row "cli:node-bin web:next" package.json \
  '{"name":"a \"next\" {app}","bin":"x.js","scripts":{"dev":"vite"},"dependencies":{"react":"19","next":"15"},"files":["a","b"]}'
stack_label="package.json with Windows line ends"
stack_row web:next package.json "$(printf '{\r\n  "dependencies": {\r\n    "next": "1"\r\n  }\r\n}\r')"
stack_label="a directory with a space and Japanese letters"
stack_row web:next "my アプリ/package.json" '{"dependencies": {"next": "1"}}'

new_web_repo
put Cargo.toml '[package]'
put src/main.rs 'fn main() {}'
commit_all
status_is "B. a tracked manifest is read" stack "app:rust-bin web:next"
rm "$repo/package.json" "$repo/Cargo.toml"
status_is "B. a tracked manifest that was deleted is not read" stack ""

mkdir -p "$area/outside"
printf '{"dependencies": {"next": "1"}}\n' > "$area/outside/package.json"
out="$(cd "$area/outside" && "$SCRIPT" status 2>&1)"
rc=$?
assert_eq "B. outside a repository nothing is found" "none||0" "$(value state)|$(value stack)|$rc"
out="$(cd "$area/outside" && "$SCRIPT" pr-line 2>&1)"
assert_eq "B. outside a repository pr-line says nothing" "|0" "$out|$?"
out="$(cd "$area/outside" && "$SCRIPT" answer web:next none 2>&1)"
assert_eq "B. outside a repository an answer is refused" 1 "$?"
}

# --- C. the states -----------------------------------------------------------

section_C() {
echo "C. the states"

new_web_repo
rc_run status
assert_eq "C. status prints its seven lines in order" \
  "state stack unanswered proposed pending unsaved checks" \
  "$(printf '%s\n' "$out" | sed 's/=.*//' | tr '\n' ' ' | sed 's/ $//')"
assert_eq "C. before the proposal" "unanswered|web:next||0" \
  "$(value state)|$(value unanswered)|$(value proposed)|$rc"

rc_run proposed web:next
assert_eq "C. proposed exits 0" 0 "$rc"
rc_run status
assert_eq "C. after the proposal, still unanswered" "unanswered|web:next|web:next" \
  "$(value state)|$(value unanswered)|$(value proposed)"
assert_eq "C. a proposal changes nothing in the worktree" "?? package.json" \
  "$(git -C "$repo" status --porcelain)"

rc_run answer web:next none
assert_eq "C. answer none exits 0" 0 "$rc"
rc_run status
assert_eq "C. after the answer none" "answered||||web:next" \
  "$(value state)|$(value unanswered)|$(value proposed)|$(value pending)|$(value unsaved)"
assert_eq "C. an answer changes nothing in the worktree" "?? package.json" \
  "$(git -C "$repo" status --porcelain)"
rc_run proposed web:next
status_is "C. a later proposed keeps the answer" state answered

# The clone's file as two sessions can leave it: one notes its proposal after
# the other has noted the answer.
new_web_repo
put api/package.json '{"dependencies": {"express": "1"}}'
clone_answers="$repo/.git/ralph/runtime-check-answers"
mkdir -p "$repo/.git/ralph"
printf '%s\t%s\t2026-01-02\n' web:next none api:express chosen \
  web:next proposed api:express proposed > "$clone_answers"
rc_run status
assert_eq "C. a proposed line after an answer does not count" "answered|web:next|api:express" \
  "$(value state)|$(value unsaved)|$(value pending)"

# A file that was edited by hand may lack the last line end.
printf 'web:next\tnone\t2026-01-02' > "$clone_answers"
rc_run answer api:express cli:cobra none
status_is "C. an answer after a line without a line end" unsaved "api:express cli:cobra web:next"
rc_run answer cli:cobra chosen
assert_eq "C. an answer adds its line and changes no other" "web:next${TAB}none${TAB}2026-01-02
api:express${TAB}none${TAB}<day>
cli:cobra${TAB}none${TAB}<day>
cli:cobra${TAB}chosen${TAB}<day>" "$(with_day "$clone_answers")"

# Sessions that answer at the same time.
new_web_repo
pids=()
for name in web:next web:nuxt api:express api:hono cli:cobra cli:clap; do
  (cd "$repo" && exec "$SCRIPT" answer "$name" none) &
  pids+=("$!")
  (cd "$repo" && exec "$SCRIPT" proposed "$name") &
  pids+=("$!")
done
wait "${pids[@]}"
status_is "C. answers given at the same time are all kept" unsaved \
  "api:express api:hono cli:clap cli:cobra web:next web:nuxt"

new_web_repo
rc_run answer web:next none

put api/package.json '{"dependencies": {"express": "1"}}'
rc_run status
assert_eq "C. a stack that grew asks for the new name only" "unanswered|api:express|" \
  "$(value state)|$(value unanswered)|$(value proposed)"
rm -r "$repo/api"
status_is "C. a stack that shrank stays answered" state answered

new_web_repo
rc_run answer web:next chosen
rc_run status
assert_eq "C. after the answer chosen: answered, and pending" "answered||web:next|" \
  "$(value state)|$(value unanswered)|$(value pending)|$(value unsaved)"
rc_run answer web:next none
rc_run status
assert_eq "C. a later none replaces chosen" "answered||web:next" \
  "$(value state)|$(value pending)|$(value unsaved)"

new_repo
rc_run answer web:next api:express chosen
rc_run status
assert_eq "C. a name that is not in the stack yet can be answered" \
  "none|api:express web:next" "$(value state)|$(value pending)"

# Every name of the table is a name an answer accepts.
rc_run answer web:next web:nuxt web:astro web:gatsby web:sveltekit web:remix web:react-router \
  web:angular web:react-scripts web:vite api:express api:fastify api:koa api:hono api:nestjs \
  cli:node-bin api:gin api:echo api:fiber api:chi api:gorilla-mux cli:cobra cli:urfave-cli \
  cli:kong cli:bubbletea app:go-main web:django web:flask web:streamlit web:gradio api:fastapi \
  cli:python-scripts api:axum api:actix-web api:rocket api:warp cli:clap app:rust-bin none
assert_eq "C. every name of the table can be answered" 0 "$rc"

new_web_repo main
commit_all
rc_run answer web:next none
git -C "$repo" worktree add -q "$area/linked" -b feat/linked
main_repo="$repo"
repo="$area/linked"
rc_run status
assert_eq "C. a linked worktree sees the answer of its clone" "answered|web:next" \
  "$(value state)|$(value unsaved)"
rc_run save
commit_all "record the answer"
git clone -q --branch feat/linked "$main_repo" "$area/other-clone" 2> /dev/null
repo="$area/other-clone"
rc_run status
assert_eq "C. another clone sees the committed record" "answered||" \
  "$(value state)|$(value unanswered)|$(value unsaved)"
git -C "$repo" checkout -q main
status_is "C. another clone without the record is asked" state unanswered

mkdir -p "$main_repo/sub/dir"
out="$(cd "$main_repo/sub/dir" && "$SCRIPT" status)"
assert_eq "C. status works in a subdirectory" "answered|web:next" "$(value state)|$(value stack)"
}

# --- D. save -----------------------------------------------------------------

section_D() {
echo "D. save"

new_web_repo
rc_run answer web:next none
rc_run answer api:express chosen
rc_run save
assert_eq "D. save exits 0" 0 "$rc"
assert_eq "D. save writes none with empty script and feature fields, and no chosen" \
  "web:next${TAB}none${TAB}<day>${TAB}${TAB}" "$(with_day "$repo/$ANSWERS")"
status_is "D. nothing is unsaved afterwards" unsaved ""
rc_run save
assert_eq "D. save again changes nothing" \
  "0|web:next${TAB}none${TAB}<day>${TAB}${TAB}" "$rc|$(with_day "$repo/$ANSWERS")"

new_web_repo
put "$ANSWERS" "web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}"
rc_run answer web:next api:express cli:cobra none
rc_run save
assert_eq "D. save keeps a recorded line and sorts by name" \
  "api:express${TAB}none${TAB}<day>${TAB}${TAB}
cli:cobra${TAB}none${TAB}<day>${TAB}${TAB}
web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}" "$(with_day "$repo/$ANSWERS")"

# Two lines with one name, as a merge by hand can leave them. The last one
# counts, and it stays the last one when another name is written.
new_checked_repo
put "$ANSWERS" "web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}
web:next${TAB}built${TAB}2026-01-03${TAB}${CHECK}${TAB}search"
status_is "D. of two lines with one name the last one counts" checks "$CHECK"
rc_run answer cli:cobra none
rc_run save
status_is "D. it still counts after save" checks "$CHECK"
assert_eq "D. save keeps the order of the two lines" "cli:cobra none
web:next none
web:next built" "$(cut -f 1,2 "$repo/$ANSWERS" | tr '\t' ' ')"

if [ "$(id -u)" -eq 0 ]; then
  skip "D. root can read everything"
else
  new_web_repo
  put "$ANSWERS" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}"
  rc_run answer web:next none
  chmod u-r "$repo/$ANSWERS"
  rc_run save
  assert_eq "D. save with a record that cannot be read: refused" 1 "$rc"
  assert_has "D. it says so" "cannot read $ANSWERS" "$err"
  chmod u+r "$repo/$ANSWERS"
  assert_eq "D. that record stays as it is" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}" \
    "$(cat "$repo/$ANSWERS")"
fi

new_web_repo main
rc_run answer web:next none
rc_run save
assert_eq "D. save is refused on the default branch" 1 "$rc"
assert_has "D. the refusal names the branch" main "$err"
if [ -e "$repo/$ANSWERS" ]; then
  fail "D. the refused save wrote the record"
else
  pass "D. the refused save wrote nothing"
fi
}

# --- E. prove ----------------------------------------------------------------

section_E() {
echo "E. prove"

proofs_of() { cat "$(git -C "$1" rev-parse --absolute-git-dir)/ralph/runtime-check-proofs" 2> /dev/null; }

# refused_proof <name> <app> <text> -- prove search fails for this app, says
# why, and leaves no proof.
new_checked_repo
refused_proof() {
  put app "$2"
  rm -f "$repo/hang.pid"
  rc_run prove "$CHECK" search
  assert_eq "E. $1: refused" 1 "$rc"
  assert_has "E. $1: says why" "$3" "$err"
  assert_eq "E. $1: no proof" "" "$(proofs_of "$repo")"
}
refused_proof "the check passes although the app is broken" ok "passed"
refused_proof "the app did not start" down "did not start"
refused_proof "a tool is missing" no-tool "cannot run"
refused_proof "only another feature is broken" broken-login "login"
refused_proof "another feature is broken too" broken-both "login"
refused_proof "a feature with a longer name is broken" broken-prefix "search-box"
refused_proof "a line without a colon after the feature" broken-no-colon "search"
refused_proof "such a line for another feature too" broken-other-no-colon "login"
refused_proof "exit code 1 without a line" broken-silent "exit code 1"
refused_proof "a broken line with exit code 0" broken-exit-0 "exit code 0"
refused_proof "the check writes next to its own files" broken-writes "$CHECK_DIR/results.txt"
rm "$repo/$CHECK_DIR/results.txt"
put "$CHECK_DIR/a\"b.mjs" 'git writes the name of this file in quotes'
refused_proof "a helper file whose name git quotes" broken-search "b.mjs"
rm "$repo/$CHECK_DIR/a\"b.mjs"

script_to_run="$area/scripts/runtime-check.sh"
mkdir "$area/scripts"
cp "$SCRIPT" "$REPO_ROOT/scripts/ralph-common.sh" "$area/scripts/"
sed -e 's/^PROVE_LIMIT=.*/PROVE_LIMIT=1/' -e "$(from_mark ran=0 "$repo/hang.pid")" "$SCRIPT" > "$script_to_run"
started="$(date +%s)"
refused_proof "the check does not end" hang "stopped"
ended="$(date +%s)"
if [ "$((ended - started))" -lt 120 ]; then # the check would go on for 300s
  pass "E. a check that does not end is stopped at the limit"
else
  fail "E. a check that does not end took $((ended - started))s"
fi
counted_from "E. the check does not end" "$script_to_run" "$repo/hang.pid"
assert_eq "E. no process of the stopped check is left" "" "$(left_of "$repo/hang.pid")"
refused_proof "the check starts more when it is asked to end" hang-starts-more "stopped"
assert_eq "E. it did start one more" 2 "$(wc -l < "$repo/hang.pid" | tr -d ' ')"
assert_eq "E. what it started late is not left either" "" "$(left_of "$repo/hang.pid")"
script_to_run="$SCRIPT"

# check_hangs [<file>] -- the check and its child run, and <file> is written.
check_hangs() {
  [ "$(wc -l 2> /dev/null < "$repo/hang.pid" | tr -d ' ')" = 2 ] && { [ -z "${1:-}" ] || [ -s "$1" ]; }
}
# ended_prove <name> [<file>] -- prove gets TERM once check_hangs [<file>].
# Sets took, the seconds from then to its end.
ended_prove() {
  local prove_pid waited=0 began code
  rm -f "$repo/hang.pid" ${2:+"$2"}
  put app hang
  (cd "$repo" && exec "$script_to_run" prove "$CHECK" search > /dev/null 2>&1) &
  prove_pid=$!
  while ! check_hangs "${2:-}" && [ "$waited" -lt 600 ]; do
    sleep 0.1
    waited=$((waited + 1))
  done
  if check_hangs "${2:-}"; then pass "E. $1: its check runs"; else fail "E. $1: its check does not run"; fi
  began="$(date +%s)"
  kill -TERM "$prove_pid"
  wait "$prove_pid" 2> /dev/null
  code=$?
  took=$(($(date +%s) - began))
  assert_eq "E. $1 exits with 143" 143 "$code"
  assert_eq "E. $1: no process is left" "" "$(left_of "$repo/hang.pid")"
}
ended_prove "prove that gets TERM"

put app broken-search
rc_run prove "$CHECK" search
assert_eq "E. only the feature is broken: proved" 0 "$rc"
assert_eq "E. it says nothing else" "" "$err"
assert_has "E. the proof names the script and the feature" "$CHECK${TAB}search${TAB}" "$(proofs_of "$repo")"
rc_run prove "$CHECK" search
assert_eq "E. proving twice keeps one line" 1 "$(proofs_of "$repo" | wc -l | tr -d ' ')"

# dash loses a TERM that reaches a function right after its start in the
# background, so a check that ends at once could leave prove waiting for the
# watch of its limit. Here TERM never reaches the watch, in any shell: it starts
# while TERM is ignored. A prove that waited for it would go on to the limit.
# The copy writes watch.pid once it heeds TERM again itself.
script_to_run="$area/scripts/runtime-check.sh"
sed -e 's/^PROVE_LIMIT=.*/PROVE_LIMIT=120/' -e 's/^  watch_limit .*&$/  trap "" TERM;&/' \
  -e 's|^  watch_pid=$!$|&; trap "end_on_signal 143" TERM; echo "$watch_pid" > "'"$area"'/watch.pid"|' \
  "$SCRIPT" > "$script_to_run"
assert_eq "E. the watch of this copy ignores TERM" 2 \
  "$(grep -c -e '^  trap "" TERM;  watch_limit ' -e '^  watch_pid=$!; trap "end_on_signal 143" TERM; echo ' "$script_to_run")"
rm "$(git -C "$repo" rev-parse --absolute-git-dir)/ralph/runtime-check-proofs"
rc_run prove "$CHECK" search
assert_eq "E. the watch does not get TERM: proved" "0|1" "$rc|$(proofs_of "$repo" | wc -l | tr -d ' ')"
assert_eq "E. it says nothing about the watch" "" "$err"
ended_prove "prove that gets TERM when its watch does not" "$area/watch.pid"
assert_eq "E. its watch is not left either" "" "$(left_of "$area/watch.pid")"
if [ "$took" -le 60 ]; then
  pass "E. it does not wait for the limit"
else
  fail "E. it does not wait for the limit: took ${took}s"
fi
script_to_run="$SCRIPT"

rc_run prove .ralph/local/test.d/runtime-check-api.sh search
assert_eq "E. a check that does not exist: refused" 1 "$rc"
chmod -x "$repo/$CHECK"
rc_run prove "$CHECK" search
assert_eq "E. a check that is not executable: refused" 1 "$rc"
assert_has "E. it says so" "not executable" "$err"

new_checked_repo
git clone -q "$repo" "$area/copy" 2> /dev/null
printf 'broken-search\n' > "$area/copy/app"
rc_run prove "$CHECK" search
assert_eq "E. the app of this worktree is not broken: refused" 1 "$rc"
rc_run prove --in "$area/copy" "$CHECK" search
assert_eq "E. --in runs the check of the copy" 0 "$rc"
assert_has "E. --in leaves the proof in this clone" "$CHECK${TAB}search${TAB}" "$(proofs_of "$repo")"
assert_eq "E. --in leaves nothing in the copy" "" "$(proofs_of "$area/copy")"
rc_run prove --in ../copy "$CHECK" search
assert_eq "E. --in takes a relative path" 0 "$rc"
mkdir -p "$area/copy/$CHECK_DIR"
printf 'broken-writes\n' > "$area/copy/app"
rc_run prove --in "$area/copy" "$CHECK" search
assert_eq "E. --in with a check that writes next to its own files: refused" 1 "$rc"
assert_has "E. it names the file" "$CHECK_DIR/results.txt" "$err"
rm "$area/copy/$CHECK_DIR/results.txt"
printf '# changed\n' >> "$area/copy/$CHECK"
rc_run prove --in "$area/copy" "$CHECK" login
assert_eq "E. a copy with another check script: refused" 1 "$rc"
assert_has "E. it says that they differ" "differ" "$err"
git -C "$area/copy" checkout -q -- "$CHECK"
printf 'x\n' > "$area/copy/.ralph/local/runtime-check/extra.mjs"
rc_run prove --in "$area/copy" "$CHECK" search
assert_eq "E. a copy with another helper file: refused" 1 "$rc"
rc_run prove --in "$area/nowhere" "$CHECK" search
assert_eq "E. --in with no such directory: a usage error" 2 "$rc"
mkdir "$area/outside"
rc_run prove --in "$area/outside" "$CHECK" search
assert_eq "E. --in with a directory that is no clone: a usage error" 2 "$rc"
}

# --- F. built ----------------------------------------------------------------

section_F() {
echo "F. built"

new_checked_repo
rc_run answer web:next chosen
rc_run built web:next "$CHECK" search
assert_eq "F. built without a proof: refused" 1 "$rc"
assert_has "F. it names the feature" "search" "$err"
assert_has "F. it says to prove it" "prove" "$err"
rc_run status
assert_eq "F. stopped halfway: still pending" "answered|web:next|" \
  "$(value state)|$(value pending)|$(value checks)"

prove_features search
rc_run built web:next "$CHECK" search login
assert_eq "F. built with one feature not proved: refused" 1 "$rc"
assert_has "F. it names the one" "login" "$err"
rc_run built web:next "$CHECK" search
assert_eq "F. built with a proof: recorded" 0 "$rc"
assert_eq "F. the line: name, built, date, script, features" \
  "web:next${TAB}built${TAB}<day>${TAB}${CHECK}${TAB}search" "$(with_day "$repo/$ANSWERS")"
rc_run status
assert_eq "F. after built: answered, and no longer pending" "answered||$CHECK" \
  "$(value state)|$(value pending)|$(value checks)"

# The feature that is recorded needs no new proof; the added one does.
prove_features login
rc_run built web:next "$CHECK" login
assert_eq "F. a feature is added to the recorded ones" \
  "0|web:next${TAB}built${TAB}<day>${TAB}${CHECK}${TAB}search login" "$rc|$(with_day "$repo/$ANSWERS")"

commit_all
git -C "$repo" worktree add -q "$area/without" main
built_repo="$repo"
repo="$area/without"
put package.json '{"dependencies": {"next": "1"}}'
rc_run status
assert_eq "F. another worktree without the check does not count it as built" \
  "answered|web:next|" "$(value state)|$(value pending)|$(value checks)"
repo="$built_repo"
chmod -x "$repo/$CHECK"
rc_run status
assert_eq "F. a check that lost its x bit: unanswered again" "unanswered|web:next||" \
  "$(value state)|$(value unanswered)|$(value pending)|$(value checks)"
rm "$repo/$CHECK"
rc_run status
assert_eq "F. a check that was deleted: unanswered again" "unanswered|web:next||" \
  "$(value state)|$(value unanswered)|$(value pending)|$(value checks)"
assert_eq "F. its name counts as proposed in the clone that chose it" web:next "$(value proposed)"

# The same name with another script: nothing of the recorded line is carried over.
new_checked_repo
other_check=.ralph/local/test.d/runtime-check-pages.sh
prove_features search
rc_run built web:next "$CHECK" search
write_check "$other_check"
rc_run built web:next "$other_check" search
assert_eq "F. another script for the name without a proof: refused" 1 "$rc"
assert_has "F. the line of the first script stays" "$CHECK${TAB}search" "$(cat "$repo/$ANSWERS")"
put app broken-login
rc_run prove "$other_check" login
rc_run built web:next "$other_check" login
assert_eq "F. another script with a proof replaces the line" \
  "web:next${TAB}built${TAB}<day>${TAB}${other_check}${TAB}login" "$(with_day "$repo/$ANSWERS")"

new_checked_repo
prove_features search
chmod -x "$repo/$CHECK"
rc_run built web:next "$CHECK" search
assert_eq "F. built with a check that is not executable: refused" 1 "$rc"
rm "$repo/$CHECK"
rc_run built web:next "$CHECK" search
assert_eq "F. built with no check: refused" 1 "$rc"

new_checked_repo
prove_features search
grep -v 'want 3 results' "$repo/$CHECK" > "$area/edited"
cat "$area/edited" > "$repo/$CHECK"
rc_run built web:next "$CHECK" search
assert_eq "F. the check lost its line after the proof: refused" 1 "$rc"

new_checked_repo
put .ralph/local/runtime-check/search.check.mjs 'one'
prove_features search
put .ralph/local/runtime-check/README.md 'how to run it'
put "$ANSWERS" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}"
put .ralph/local/runtime-check/search.check.mjs 'two'
rc_run built web:next "$CHECK" search
assert_eq "F. a helper file changed after the proof: refused" 1 "$rc"
put .ralph/local/runtime-check/search.check.mjs 'one'
put "$CHECK_DIR/a\"b.mjs" 'git writes the name of this file in quotes'
rc_run built web:next "$CHECK" search
assert_eq "F. a helper file whose name git quotes came after the proof: refused" 1 "$rc"
rm "$repo/$CHECK_DIR/a\"b.mjs"
rc_run built web:next "$CHECK" search
assert_eq "F. README.md and answers changed after the proof: recorded" 0 "$rc"
assert_eq "F. the other name keeps its line" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}" \
  "$(sed -n 1p "$repo/$ANSWERS")"

new_checked_repo
prove_features search
put "$ANSWERS" "web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}"
rc_run built web:next "$CHECK" search
assert_eq "F. built replaces a recorded none" \
  "web:next${TAB}built${TAB}<day>${TAB}${CHECK}${TAB}search" "$(with_day "$repo/$ANSWERS")"

new_checked_repo
prove_features search
git -C "$repo" checkout -q -B main
rc_run built web:next "$CHECK" search
assert_eq "F. built on the default branch: refused" 1 "$rc"
assert_has "F. the refusal names the branch" main "$err"

# The clone and the record of the repository disagree: the record is right.
new_checked_repo
prove_features search
rc_run built web:next "$CHECK" search
rc_run answer web:next none
assert_has "F. an answer for a recorded name says that the record decides" "$ANSWERS" "$err"
rc_run status
assert_eq "F. the record wins over the answer in the clone" "answered||$CHECK" \
  "$(value state)|$(value unsaved)|$(value checks)"
rc_run save
assert_has "F. save leaves the recorded name as it is" "web:next${TAB}built" "$(cat "$repo/$ANSWERS")"
}

# --- G. pr-line --------------------------------------------------------------

section_G() {
echo "G. pr-line"

new_repo
rc_run pr-line
assert_eq "G. no stack: nothing" "0|" "$rc|$out"
put package.json '{"dependencies": {"next": "1", "express": "1"}}'
rc_run pr-line
assert_eq "G. unanswered: one line with the names" \
  "0|- 動作の確認: 未整備(提案に答えていない: api:express, web:next)" "$rc|$out"
rc_run proposed web:next api:express
rc_run pr-line
assert_eq "G. proposed but unanswered: the same line" \
  "- 動作の確認: 未整備(提案に答えていない: api:express, web:next)" "$out"
rc_run answer web:next none
rc_run pr-line
assert_eq "G. only the name without an answer" \
  "- 動作の確認: 未整備(提案に答えていない: api:express)" "$out"
rc_run answer api:express chosen
rc_run pr-line
assert_eq "G. all answered: nothing" "0|" "$rc|$out"
}

# --- H. check-plan -----------------------------------------------------------

section_H() {
echo "H. check-plan"

# plan <type line> <test plan> -- writes plan.md.
plan() {
  put plan.md "# demo

- Status: Draft
$1

## Objective

- Runtime check: not here

## Test plan

- Unit tests: some
$2

## Risks and mitigations

- Runtime check: not here either"
}

new_checked_repo
plan "- Type: feat" ""
rc_run check-plan plan.md
assert_eq "H. no check in the repository: nothing is asked for" 0 "$rc"
prove_features search
rc_run built web:next "$CHECK" search

plan_row() { # <name> <want> <type line> <test plan>
  plan "$3" "$4"
  rc_run check-plan plan.md
  assert_eq "H. $1" "$2" "$rc"
}
plan_row "feat without the line" 1 "- Type: feat" ""
assert_has "H. it says what to write" "- Runtime check:" "$err"
assert_has "H. it names the check" "$CHECK" "$err"
plan_row "feat with an empty line" 1 "- Type: feat" "- Runtime check:"
plan_row "feat with only blanks" 1 "- Type: feat" "- Runtime check:   "
plan_row "feat with only a comment" 1 "- Type: feat" "- Runtime check: <!-- what to check -->"
plan_row "feat with the line in a comment" 1 "- Type: feat" "<!--
- Runtime check: add search
-->"
plan_row "feat with the line in a code fence" 1 "- Type: feat" '```
- Runtime check: add search
```'
plan_row "feat with the line" 0 "- Type: feat" "- Runtime check: add search to the check"
plan_row "feat with a reason not to" 0 "- Type: feat" "- Runtime check: none, because only the log changes"
plan_row "no Type line" 1 "- Owner: someone" ""
plan_row "an empty Type" 1 "- Type:" ""
plan_row "fix without the line" 0 "- Type: fix" ""
plan_row "refactor without the line" 0 "- Type: refactor" ""
plan "- Type: feat" ""
mkdir -p "$repo/sub"
(cd "$repo/sub" && "$SCRIPT" check-plan ../plan.md > /dev/null 2>&1)
assert_eq "H. the plan's path is relative to the caller's directory" 1 "$?"
rc_run check-plan nowhere.md
assert_eq "H. a plan that does not exist: a usage error" 2 "$rc"
}

# --- I. lines of the record that cannot be read ------------------------------

section_I() {
echo "I. broken lines"

new_web_repo
put api/package.json '{"dependencies": {"express": "1"}}'
conflict_mark='<<<<<<<'
put "$ANSWERS" "web:next none 2026-01-02
web:next${TAB}maybe${TAB}2026-01-02${TAB}${TAB}
web:next${TAB}none${TAB}yesterday${TAB}${TAB}
web:next${TAB}built${TAB}2026-01-02${TAB}../evil.sh${TAB}search
web:next${TAB}built${TAB}2026-01-02${TAB}${CHECK}${TAB}
${conflict_mark} HEAD
web:unheard-of${TAB}none${TAB}2026-01-02${TAB}${TAB}

api:express${TAB}none${TAB}2026-01-02"
rc_run status
assert_eq "I. broken lines are passed over and the others read" "unanswered|web:next|0|" \
  "$(value state)|$(value unanswered)|$rc|$err"
rc_run answer web:next none
rc_run save
assert_has "I. save keeps a line it cannot read" \
  "web:unheard-of${TAB}none${TAB}2026-01-02" "$(cat "$repo/$ANSWERS")"
status_is "I. save adds the readable line next to them" unsaved ""

new_web_repo
mkdir -p "$repo/.git/ralph"
printf 'garbage\nweb:next\tchosen\nweb:next\tnone\t2026-01-02\n' > "$repo/.git/ralph/runtime-check-answers"
status_is "I. broken lines in the clone are passed over" state answered
}

# --- J. usage errors ---------------------------------------------------------

section_J() {
echo "J. usage"

new_web_repo
usage_row() { # <args>...
  rc_run "$@"
  assert_eq "J. usage error: ${*:-no argument}" 2 "$rc"
}
usage_row
usage_row frobnicate
usage_row status extra
usage_row save extra
usage_row pr-line extra
usage_row proposed
usage_row proposed web:unheard-of
usage_row answer
usage_row answer none
usage_row answer web:next
usage_row answer web:next maybe
usage_row answer web:unheard-of none
usage_row answer web:next web:unheard-of none
usage_row built web:next
usage_row built web:next "$CHECK"
usage_row built web:unheard-of "$CHECK" search
usage_row built web:next scripts/other.sh search
usage_row built web:next .ralph/local/test.d/../runtime-check-web.sh search
usage_row built web:next "$CHECK" Search
usage_row built web:next "$CHECK" 'a b'
usage_row built web:next "$CHECK" -x
usage_row check-plan
usage_row check-plan a b
usage_row prove
usage_row prove "$CHECK"
usage_row prove "$CHECK" search login
usage_row prove --in
usage_row prove --in "$repo" "$CHECK"
usage_row prove scripts/other.sh search
rc_run status
assert_eq "J. a usage error records nothing" "unanswered||" "$(value state)|$(value proposed)|$(value pending)"
rc_run --help
assert_eq "J. --help exits 0" 0 "$rc"
assert_has "J. --help lists the verbs" "check-plan" "$out"
assert_has "J. --help says that the note comes before the proposal" \
  "note that the proposal is about to be written" "$out"
}

# --- K. a git directory that cannot be written -------------------------------

section_K() {
echo "K. the git directory cannot be written"

if [ "$(id -u)" -eq 0 ]; then
  skip "K. root can write everywhere"
else
  new_checked_repo
  put app broken-search
  chmod a-w "$repo/.git"
  for args in "proposed web:next" "answer web:next none" "prove $CHECK search"; do
    # shellcheck disable=SC2086 # the words are the arguments
    rc_run $args
    assert_eq "K. $args: exit 1" 1 "$rc"
    assert_has "K. $args: the reason" "cannot write" "$err"
    assert_has "K. $args: what to do next" "run it again" "$err"
  done
  status_is "K. status still works" state unanswered
  chmod u+w "$repo/.git"
fi
}

# --- M. the SessionStart hook: when it speaks --------------------------------

NOTICE=.claude/hooks/runtime_check_notice.sh
ENTRY=.claude/hooks/SessionStart.d/20-runtime-check-notice.sh

# new_hooked_repo -- a Next.js app with the hooks of this repository that run at
# the start of a session, and the script.
new_hooked_repo() {
  new_web_repo
  mkdir -p "$repo/.claude/hooks/SessionStart.d" "$repo/.codex" "$repo/scripts"
  cp "$REPO_ROOT/.claude/settings.json" "$repo/.claude/"
  cp "$REPO_ROOT/.claude/hooks/ralph-dispatch.sh" \
    "$REPO_ROOT/.claude/hooks/session_start_context.sh" "$REPO_ROOT/$NOTICE" "$repo/.claude/hooks/"
  cp "$REPO_ROOT"/.claude/hooks/SessionStart.d/*.sh "$repo/.claude/hooks/SessionStart.d/"
  cp "$REPO_ROOT/.codex/hooks.json" "$repo/.codex/"
  cp "$SCRIPT" "$REPO_ROOT/scripts/ralph-common.sh" "$repo/scripts/"
}

# run_hook [<variable>=<value>]... -- runs the entry as the dispatcher does.
# Sets out, err, and rc.
run_hook() {
  out="$(cd "$repo" && env "$@" "./$ENTRY" < /dev/null 2> "$area/err")"
  rc=$?
  err="$(< "$area/err")"
}
silent() { # <name> -- the last run said nothing and exited 0
  assert_eq "$section. $1: silent, exit 0" "0||" "$rc|$out|$err"
}
speaks_of() { # <name> <names> -- the last run said one line about <names>
  assert_eq "$section. $1: one line, exit 0" "0|1|" "$rc|$(printf '%s\n' "$out" | grep -c .)|$err"
  assert_has "$section. $1: it names the stack" "($2)" "$out"
  assert_has "$section. $1: it names the command" "./scripts/runtime-check.sh proposed $2" "$out"
}

section_M() {
echo "M. the SessionStart hook: when it speaks"
section=M

new_hooked_repo
run_hook
speaks_of "a stack that was never proposed" web:next
assert_has "M. the line names the skill" "runtime-check skill" "$out"
assert_has "M. the line leaves the user's request first" "First finish what the user asks for" "$out"
assert_has "M. the line wants the note right before the proposal" \
  "As the last command before you write the proposal, run: ./scripts/runtime-check.sh proposed web:next." "$out"
assert_has "M. the line says what to do without a user" "do nothing and do not run proposed" "$out"
case "$out" in
  [A-Z]*) pass "M. the line is plain text" ;;
  *) fail "M. the line is plain text" ;;
esac
run_hook
speaks_of "the hook notes nothing itself, so it speaks again" web:next

# Without a user to talk to.
run_hook CLAUDE_CODE_SESSION_ATTENDED=0
silent "claude -p (CLAUDE_CODE_SESSION_ATTENDED=0)"
run_hook RALPH_WIP_CHECKPOINT=off RALPH_PRIMARY_CLI=claude
silent "a claude seat of an org"
run_hook RALPH_WIP_CHECKPOINT=off RALPH_PRIMARY_CLI=codex
silent "a codex seat of an org"
run_hook CLAUDE_CODE_SESSION_ATTENDED=1
speaks_of "CLAUDE_CODE_SESSION_ATTENDED=1" web:next
run_hook RALPH_WIP_CHECKPOINT=off
speaks_of "a director (no RALPH_PRIMARY_CLI)" web:next
run_hook RALPH_WIP_CHECKPOINT=off RALPH_PRIMARY_CLI=
speaks_of "an empty RALPH_PRIMARY_CLI" web:next
run_hook RALPH_PRIMARY_CLI=claude
speaks_of "only RALPH_PRIMARY_CLI" web:next
run_hook RALPH_WIP_CHECKPOINT=on RALPH_PRIMARY_CLI=claude
speaks_of "RALPH_WIP_CHECKPOINT=on" web:next

# After the proposal, and after the answer.
rc_run proposed web:next
run_hook
silent "after the proposal"
put api/package.json '{"dependencies": {"express": "1"}}'
run_hook
speaks_of "a stack that grew: only the new name" api:express
put cli/go.mod 'require github.com/spf13/cobra v1'
run_hook
speaks_of "two new names" "api:express cli:cobra"
rc_run answer api:express cli:cobra web:next none
run_hook
silent "after the answer"
rc_run save
commit_all "record the answer"
git clone -q "$repo" "$area/other-clone" 2> /dev/null
repo="$area/other-clone"
run_hook
silent "another clone with the committed record"

new_hooked_repo
put package.json '{}'
run_hook
silent "no stack"
put package.json '{"peerDependencies": {"react": "19"}}'
run_hook
silent "a library"
}

# --- N. the SessionStart hook: the ways it is run, and failures ---------------

section_N() {
echo "N. the SessionStart hook: the ways it is run, and failures"
section=N

new_hooked_repo
mkdir -p "$repo/.ralph/local/hooks/SessionStart.d" "$repo/sub"
printf '#!/bin/sh\necho LATER\n' > "$repo/.ralph/local/hooks/SessionStart.d/50-later.sh"
chmod +x "$repo/.ralph/local/hooks/SessionStart.d/50-later.sh"

# command_of <hooks file> -- the SessionStart command as it is written there.
command_of() { jq -r '.hooks.SessionStart[].hooks[].command' "$1"; }
# run_command <directory> <command>
run_command() {
  out="$(cd "$1" && printf '{}' | sh -c "$2" 2> "$area/err")"
  rc=$?
}
context() { printf '%s' "$out" | jq -r '.hookSpecificOutput.additionalContext' 2>&1; }

if command -v jq > /dev/null 2>&1; then
  run_command "$repo" "$(command_of "$repo/.claude/settings.json")"
  assert_eq "N. the command of .claude/settings.json exits 0" 0 "$rc"
  assert_has "N. its output is JSON with the line" "runtime-check.sh proposed web:next" "$(context)"
  assert_has "N. its output keeps the harness reminder" "Harness reminder" "$(context)"
  assert_has "N. a later hook runs" LATER "$(context)"
  run_command "$repo/sub" "$(command_of "$repo/.codex/hooks.json")"
  assert_eq "N. the command of .codex/hooks.json exits 0 in a subdirectory" 0 "$rc"
  assert_has "N. its output is JSON with the line, too" "runtime-check.sh proposed web:next" "$(context)"
else
  skip "N. jq is missing, so the commands of the two CLIs are not run"
fi

# Whatever goes wrong, the hook is silent, exits 0, and the later hook runs.
goes_wrong() { # <name>
  run_hook
  silent "$1"
  out="$(cd "$repo" && ./.claude/hooks/ralph-dispatch.sh SessionStart < /dev/null 2>&1)"
  rc=$?
  assert_eq "N. $1: the later hook runs" "LATER|0" "$(printf '%s' "$out" | grep -o LATER)|$rc"
}
with_script() { # <body> -- replaces the script
  printf '#!/bin/sh\n%s\n' "$1" > "$repo/scripts/runtime-check.sh"
  chmod +x "$repo/scripts/runtime-check.sh"
}
with_script 'echo unanswered=web:next; echo oops >&2; exit 1'
goes_wrong "the script fails"
with_script 'echo nonsense'
goes_wrong "the script prints something else"
with_script 'echo "unanswered=*"'
run_hook
assert_has "N. a name is not read as a file pattern" "(*)" "$out"
chmod -x "$repo/scripts/runtime-check.sh"
goes_wrong "the script is not executable"
cp "$SCRIPT" "$repo/scripts/runtime-check.sh"
chmod +x "$repo/scripts/runtime-check.sh"
mv "$repo/scripts/ralph-common.sh" "$area/"
goes_wrong "the script's library is missing"
mv "$repo/scripts/runtime-check.sh" "$area/"
goes_wrong "the script is missing"
mv "$repo/$NOTICE" "$area/"
goes_wrong "the hook's body is missing"

new_hooked_repo
mv "$repo/.git" "$area/moved-git"
run_hook
silent "outside a repository"
}

# The samples of the skill. Each runs as it is, with a stand-in app that the file
# app tells what to do, as above. The apps write their process ids into the file
# pids. Only a case that wants to see a time limit end the check shortens it, and
# then from_mark keeps the time that the app needs to get there out of it.

SAMPLES="$REPO_ROOT/.claude/skills/runtime-check/samples"
CLI_CHECK=.ralph/local/test.d/runtime-check-cli.sh

# use_sample <sample> <script> [<sed argument>...] -- puts a copy of the sample
# into the current repository, and its helpers next to it.
use_sample() {
  local sample="$1"
  used="$2"
  shift 2
  mkdir -p "$repo/.ralph/local/test.d" "$repo/.ralph/local/runtime-check" "$area/tmp"
  cp "$SAMPLES/drive-terminal" "$repo/.ralph/local/runtime-check/"
  if [ "$#" -eq 0 ]; then set -- -e ''; fi
  sed "$@" "$SAMPLES/$sample" > "$repo/$used"
  chmod +x "$repo/$used"
}

# run_sample -- runs the sample in use. Sets out, rc, lines (what it says about
# the run, without the seconds), and took.
run_sample() {
  local began
  : > "$repo/pids"
  rm -f "$repo/reached"
  began="$(date +%s)"
  out="$(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" "./$used" 2>&1)"
  rc=$?
  took="$(($(date +%s) - began))"
  # The log of an app may hold bytes that are not text.
  lines="$(printf '%s\n' "$out" | LC_ALL=C sed -n -e 's/^\(runtime-check: passed\) in [0-9]*s$/\1/' -e 's/^runtime-check: //p')"
}

# leaves_nothing <name> -- no process of the app and no temporary file is left.
leaves_nothing() {
  assert_eq "$section. $1: no process and no temporary file is left" "|" \
    "$(left_of "$repo/pids")|$(command ls -A "$area/tmp")"
}

# own_files -- the files of the check, with a sum of each. A check that changes
# them cannot be proved.
own_files() { (cd "$repo" && find .ralph -type f -exec cksum {} + | LC_ALL=C sort); }

# sample_ends <name> <app> <exit code> <lines> -- one run from start to end.
sample_ends() {
  local own
  put app "$2"
  own="$(own_files)"
  run_sample
  assert_eq "$section. $1" "$4|$3" "$lines|$rc"
  assert_eq "$section. $1: the files of the check are as before" "$own" "$(own_files)"
  leaves_nothing "$1"
}

# logs_shown -- the names of the logs that the run showed the end of.
logs_shown() { printf '%s\n' "$out" | LC_ALL=C sed -n 's/^  \([^ ]*\.log\) | .*/\1/p' | LC_ALL=C sort -u | tr '\n' ' '; }

# kept <file> -- what the check in use kept of its last failure.
kept() { cat "$repo/.harness/state/runtime-check/$(basename "$used" .sh)/$1" 2>&1; }

# in_time <name> [<seconds>] -- the check ended long before the app would have: the
# apps that hang do so for ten minutes, or for good. A loaded computer takes its
# time too.
in_time() {
  if [ "$took" -le "${2:-120}" ]; then pass "$section. $1"; else fail "$section. $1: took ${took}s"; fi
}

# --- P. the sample server.sh -------------------------------------------------

# new_server_repo [<sed argument>...] -- a server whose "npm start" starts the
# app as its child, as npm does.
new_server_repo() {
  new_repo
  use_sample server.sh "$CHECK" "$@"
  mkdir -p "$repo/bin"
  cat > "$repo/bin/npm" <<'EOF'
#!/usr/bin/env sh
root="$(cd "$(dirname "$0")/.." && pwd)"
echo "$$" >> "$root/pids"
python3 "$root/stand-in" "$root"
EOF
  chmod +x "$repo/bin/npm"
  cat > "$repo/stand-in" <<'EOF'
import http.server, os, signal, sys, time

root = sys.argv[1]
mode = open(root + "/app").read().strip()
with open(root + "/pids", "a") as pids:
    pids.write("%d\n" % os.getpid())
if mode == "ends":
    sys.stderr.buffer.write(b"\xff\xfe is not text\n")
    sys.exit("no database")
if mode == "crashes":
    sys.stderr.write(open(root + "/last-words").read())
    sys.exit(1)
if mode == "stubborn":
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
items = []
asked = 0


def reached():
    """The app is where the case needs it: a shortened limit counts from here."""
    open(root + "/reached", "w").close()


class App(http.server.BaseHTTPRequestHandler):
    def answer(self, status, text):
        self.send_response(status)
        self.end_headers()
        self.wfile.write(text.encode())

    def do_GET(self):
        global asked
        asked += 1
        if mode == "silent":
            reached()
            time.sleep(600)
        if mode == "error":
            if asked == 2:  # so the check has taken in the first answer
                reached()
            self.answer(500, "no database")
        elif self.path == "/items":
            self.answer(200, "".join(item + "\n" for item in items))
        elif mode == "renamed":
            self.answer(200, "<h1>Things</h1>\n")
        else:
            self.answer(200, "<h1>Items</h1>\n")

    def do_POST(self):
        item = self.rfile.read(int(self.headers["Content-Length"])).decode()
        if mode == "hangs":
            reached()
            time.sleep(600)
        if mode == "refuses":
            self.answer(500, "no database")
            return
        if mode != "forgets":
            items.append(item)
        self.answer(201, "")


address = (os.environ["HOST"], int(os.environ["PORT"]))
http.server.HTTPServer(address, App).serve_forever()
EOF
}

section_P() {
echo "P. the sample server.sh"
section=P

new_server_repo
sample_ends "the app works" ok 0 "ok: home
ok: add-item
passed"
assert_eq "P. a run that passes changes nothing in the repository" "$(printf '?? %s\n' .ralph/ app bin/ pids stand-in)" \
  "$(git -C "$repo" status --porcelain)"
sample_ends "a feature gives the wrong answer" forgets 1 "ok: home
broken: add-item: expected \"name=tea\" in the list of items, got \"\""
sample_ends "a feature gives an error" refuses 1 "ok: home
broken: add-item: expected the status of POST /items to be \"201\", got \"500\""
assert_has "P. the end of the app's log is shown" "app.log | " "$out"
assert_has "P. the app's log is kept" "POST /items" "$(kept app.log)"
# The features after the broken one still run, and must not cover its output.
sample_ends "only the first feature is broken" renamed 1 \
  "broken: home: expected \"<h1>Items</h1>\" in the home page, got \"<h1>Things</h1> \"
ok: add-item"
assert_eq "P. the logs of the broken feature and of the app are shown" "app.log step-home.log " "$(logs_shown)"
assert_has "P. the output of the broken feature is kept" "got \"<h1>Things</h1>" "$(kept step-home.log)"
sample_ends "the app ends at once" ends 3 "app did not start: it ended before it answered: no database"
in_time "an app that ends at once is not waited for" 50 # less than START_LIMIT

# The last line of what an app says when it crashes is often not the reason.
crash_gives() { # <name> <reason>; the last words come from standard input
  cat > "$repo/last-words"
  sample_ends "$1" crashes 3 "app did not start: it ended before it answered: $2"
}
crash_gives "the reason of a crash of Node is its error" "Error: no database" <<'EOF'
file:///app/server.mjs:1
throw new Error("no database");
      ^

Error: no database
    at file:///app/server.mjs:1:7
    at ModuleJob.run (node:internal/modules/esm/module_job:561:25)

Node.js v24.22.1
EOF
crash_gives "an error of Node with a code is found" \
  "Error [ERR_MODULE_NOT_FOUND]: Cannot find package 'pg' imported from /app/server.mjs" <<'EOF'
Error [ERR_MODULE_NOT_FOUND]: Cannot find package 'pg' imported from /app/server.mjs
    at packageResolve (node:internal/modules/esm/resolve:873:9) {
  code: 'ERR_MODULE_NOT_FOUND'
}

Node.js v24.22.1
EOF
crash_gives "the last error is the one that ended the app" "sqlite3.OperationalError: unable to open database file" <<'EOF'
ValueError: no cache, so the app starts without one
Traceback (most recent call last):
  File "/app/main.py", line 3, in <module>
    raise OperationalError("unable to open database file")
sqlite3.OperationalError: unable to open database file
ERROR:    Application startup failed. Exiting.
EOF
crash_gives "without an error the last line is the reason" "no database" <<'EOF'
starting
no database

EOF
rm "$repo/last-words"
rc_run prove "$CHECK" add-item
assert_eq "P. an app that does not start proves nothing" 1 "$rc"
put app forgets
out="$(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" "$SCRIPT" prove "$CHECK" add-item 2>&1)"
assert_eq "P. a broken feature is a proof" 0 "$?"
leaves_nothing "prove"

put app ok
: > "$repo/pids"
(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" "./$used" > "$area/first" 2>&1) &
first=$!
(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" "./$used" > "$area/second" 2>&1) &
second=$!
wait "$first"
rc=$?
wait "$second"
assert_eq "P. two runs at the same time both pass" "0|0" "$rc|$?"
leaves_nothing "two runs at the same time"

# The script's own mistakes do not look like a pass or like a broken feature.
new_server_repo -e 's/^serve .*/no-such-command/'
sample_ends "the script fails before the app starts" ok 3 \
  "app did not start: the check itself failed with exit code 127"

new_server_repo -e '/^check home /a\
no-such-command
'
sample_ends "the script fails between two features" ok 1 "ok: home
broken: home: the check itself failed with exit code 127"
}

# --- Q. the sample server.sh: limits, signals, and tools ----------------------

section_Q() {
echo "Q. the sample server.sh: limits, signals, and tools"
section=Q

new_server_repo -e 's/^START_LIMIT=.*/START_LIMIT=2/' -e "$(from_mark seconds=0 reached)"
over="still not done at the time limit (2s to start, 300s in all)"
sample_ends "the app starts and never answers" silent 3 "app did not start: $over"
counted_from "Q. the app starts and never answers" "$repo/$used" "$repo/reached"
in_time "the limit for the start ends the wait"
sample_ends "the app answers with errors only" error 3 "app did not start: $over"
counted_from "Q. the app answers with errors only" "$repo/$used" "$repo/reached"
assert_has "Q. the last answer is shown" "500" "$(printf '%s\n' "$out" | grep 'answer.log |')"

new_server_repo -e 's/^TOTAL_LIMIT=.*/TOTAL_LIMIT=2/' -e "$(from_mark seconds=0 reached)"
sample_ends "the app stops answering" hangs 1 "ok: home
broken: add-item: still not done at the time limit (60s to start, 2s in all)"
counted_from "Q. the app stops answering" "$repo/$used" "$repo/reached"
in_time "the limit for all ends the wait"

new_server_repo
sample_ends "the app ignores the request to end" stubborn 0 "ok: home
ok: add-item
passed"

put app silent
: > "$repo/pids"
(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" exec "./$used" > "$area/out" 2>&1) &
pid=$!
waited=0
while [ "$(wc -l < "$repo/pids" | tr -d ' ')" != 2 ] && [ "$waited" -lt 600 ]; do
  sleep 0.1
  waited=$((waited + 1))
done
kill -TERM "$pid"
wait "$pid" 2> /dev/null
assert_eq "Q. a check that gets TERM exits with 143" 143 "$?"
leaves_nothing "a check that gets TERM"

# Started in the background of a session that has a terminal, as with "&". There
# dash stops for good when it is told to make process groups.
put app ok
: > "$repo/pids"
(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" python3 - "./$used" "$area/out" << 'EOF'
import os, pty, signal, subprocess, sys

pid, terminal = pty.fork()
if pid == 0:
    with open(sys.argv[2], "w") as out:
        check = subprocess.Popen(sys.argv[1], stdin=subprocess.DEVNULL, stdout=out, preexec_fn=os.setpgrp)
        try:
            code = check.wait(timeout=120)
        except subprocess.TimeoutExpired:
            os.killpg(check.pid, signal.SIGKILL)
            code = 124
    os._exit(code)
try:
    while os.read(terminal, 1024):
        pass
except OSError:
    pass
sys.exit(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]))
EOF
)
assert_eq "Q. a check in the background of a terminal ends" "0|passed" \
  "$?|$(sed -n 's/^runtime-check: \(passed\) .*/\1/p' "$area/out")"
leaves_nothing "a check in the background of a terminal"

# A sandbox may refuse ps. Then the process groups are what is left to find the
# app's own children by, and only bash makes them. The check still ends.
printf '#!/bin/sh\nexit 1\n' > "$repo/bin/ps"
chmod +x "$repo/bin/ps"
put app ok
run_sample
assert_eq "Q. a check that cannot use ps still ends" 0 "$rc"
in_time "a check that cannot use ps does not wait for the app"
# shellcheck disable=SC2016 # for the other shell
if [ -n "$(sh -c 'echo "${BASH_VERSION:-}"')" ]; then
  leaves_nothing "a check that cannot use ps"
else
  skip "Q. sh is not bash here, so a child of npm may be left"
  while IFS= read -r pid; do kill -KILL "$pid" 2> /dev/null; done < "$repo/pids"
fi
mv "$repo/bin/ps" "$area/"

# Only the tools that the frame needs, so curl is missing.
mkdir -p "$area/tools"
for tool in sh env dirname basename date mktemp mkdir cat ps awk sed tail sleep rm mv; do
  ln -s "$(command -v "$tool")" "$area/tools/$tool"
done
put app ok
out="$(cd "$repo" && PATH="$repo/bin:$area/tools" TMPDIR="$area/tmp" "./$used" 2>&1)"
assert_eq "Q. a tool is missing" "runtime-check: cannot run: curl is missing; install curl|4" "$out|$?"
leaves_nothing "a tool is missing"
out="$(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/none" "./$used" 2> /dev/null)"
assert_eq "Q. no temporary directory can be made" \
  "runtime-check: cannot run: no directory can be made in $area/none; set TMPDIR to one that is writable|4" "$out|$?"

# A feature in a browser. The stand-in says what Playwright would.
new_server_repo -e '/^check /d' -e 's/^# \(check .* in_browser .*\)/\1/'
no_browser="npx playwright install chromium"
sample_ends "Playwright is missing" ok 4 \
  "cannot run: @playwright/test is missing; run: npm install --save-dev @playwright/test"
mkdir -p "$repo/node_modules/.bin"
cat > "$repo/node_modules/.bin/playwright" <<'EOF'
#!/usr/bin/env sh
root="$(cd "$(dirname "$0")/../.." && pwd)"
printf '%s\n' "$*" > "$root/arguments"
curl -fsS "$RUNTIME_CHECK_URL/" || exit 1
mkdir -p "$RUNTIME_CHECK_EVIDENCE" "${TMPDIR:-/tmp}/playwright-transform-cache"
case "$(cat "$root/browser")" in
  ok) echo "  1 passed (1.0s)" ;;
  broken)
    : > "$RUNTIME_CHECK_EVIDENCE/screenshot.png"
    cat <<'SAID'
  1) search.check.mjs:9:1 > finds an item

    Error: the search for tea lists one item

    expect(locator).toHaveCount(expected) failed

    Locator:  getByRole('listitem')
    Expected: 1
    Received: 0

  1 failed
SAID
    exit 1
    ;;
  missing)
    echo "    Error: browserType.launch: Executable doesn't exist at /cache/chrome"
    exit 1
    ;;
esac
EOF
chmod +x "$repo/node_modules/.bin/playwright"
put browser ok
sample_ends "a feature works in the browser" ok 0 "ok: search
passed"
assert_has "Q. only the test of the feature runs" "--grep @search( |\$)" "$(cat "$repo/arguments")"
put browser broken
sample_ends "a feature is broken in the browser" ok 1 \
  "broken: search: Error: the search for tea lists one item; Expected: 1; Received: 0"
assert_eq "Q. the screenshot is kept" screenshot.png \
  "$(command ls "$repo/.harness/state/runtime-check/runtime-check-web/search")"
put browser missing
sample_ends "the browser is missing" ok 4 "cannot run: the browser of Playwright is missing; run: $no_browser"
}

# --- R. the sample cli.sh ----------------------------------------------------

# new_cli_repo [<sed argument>...] -- a program that a stand-in for go "builds":
# a shell script, with what the file app says in it.
new_cli_repo() {
  new_repo
  use_sample cli.sh "$CLI_CHECK" "$@"
  mkdir -p "$repo/bin"
  cat > "$repo/bin/go" <<'EOF'
#!/usr/bin/env sh
root="$(cd "$(dirname "$0")/.." && pwd)"
if [ "$(cat "$root/app")" = no-build ]; then echo "main.go:3: syntax error" >&2; exit 1; fi
[ "$1 $2" = "build -o" ] || exit 2
sed -e "s|@MODE@|$(cat "$root/app")|" -e "s|@ROOT@|$root|g" "$root/stand-in" > "$3"
chmod +x "$3"
EOF
  chmod +x "$repo/bin/go"
  cat > "$repo/stand-in" <<'EOF'
#!/usr/bin/env sh
mode="@MODE@"
echo "$$" >> "@ROOT@/pids"
echo "$HOME" > "@ROOT@/home"
# It keeps a file in each place that is meant for the files of a program.
for place in "$HOME" "${XDG_CONFIG_HOME:-$HOME/.config}" "${XDG_DATA_HOME:-$HOME/.local/share}" \
  "${XDG_STATE_HOME:-$HOME/.local/state}" "${XDG_CACHE_HOME:-$HOME/.cache}"; do
  mkdir -p "$place"
  echo "$1" > "$place/demo$1"
  echo "$place/demo$1" >> "@ROOT@/kept"
done
case "$mode $1" in
  "no-version --version") echo "cannot read the settings" >&2; exit 1 ;;
  "fails convert") echo "cannot read items.csv" >&2; exit 7 ;;
  "fails4 convert") echo "cannot read items.csv" >&2; exit 4 ;;
  "hangs convert") : > "@ROOT@/reached"; sleep 600 ;;
  "leaves convert") sh -c 'sleep 600 & echo "$!" | tee -a "@ROOT@/pids" > "@ROOT@/left"' ;;
  "silent setup") : > "@ROOT@/reached"; sleep 600 ;;
esac
case "$1" in
  --version) echo "demo 1.0" ;;
  convert)
    if [ "$mode" = wrong ]; then echo '[]' > items.json; else echo '[{"name": "tea", "count": 3}]' > items.json; fi
    ;;
  setup)
    printf 'Project name: '
    read -r name
    printf 'License (1: MIT, 2: none): '
    read -r license
    if [ "$mode" = forgets ]; then license=1; fi
    printf 'name = "%s"\nlicense = "%s"\n' "$name" "$license" > demo.toml
    ;;
esac
EOF
}

section_R() {
echo "R. the sample cli.sh"
section=R

new_cli_repo
sample_ends "the program works" ok 0 "ok: convert
ok: setup
passed"
assert_eq "R. the program does not get the user's home" 1 "$(grep -c "^$area/tmp/" "$repo/home")"
sample_ends "a feature writes the wrong thing" wrong 1 "broken: convert: expected \"\"tea\"\" in items.json, got \"[] \"
ok: setup"
# The features after the broken one still run, and must not cover its output.
assert_eq "R. only the log of the broken feature is shown" "step-convert.log " "$(logs_shown)"
assert_has "R. the output of the broken feature is kept" "in items.json, got \"[] \"" "$(kept step-convert.log)"
sample_ends "a feature fails with the exit code 4" fails4 1 "broken: convert: cannot read items.csv
ok: setup"
sample_ends "a feature fails" fails 1 "broken: convert: cannot read items.csv
ok: setup"
sample_ends "the answers are not used" forgets 1 "ok: convert
broken: setup: expected \"license = \"2\"\" in demo.toml, got \"name = \"demo\" license = \"1\" \""
sample_ends "the build fails" no-build 3 "app did not start: main.go:3: syntax error"
assert_has "R. the output of the build is kept" "main.go:3: syntax error" "$(kept start-build.log)"
sample_ends "the program does not run" no-version 3 "app did not start: cannot read the settings"
assert_eq "R. only the log of the step that failed is shown" "start-runs.log " "$(logs_shown)"

# The user may have exported the variables that say where a program keeps its
# files. They win over HOME, so each run of the program needs its own.
new_cli_repo
export XDG_CONFIG_HOME="$area/user/config" XDG_DATA_HOME="$area/user/data"
export XDG_STATE_HOME="$area/user/state" XDG_CACHE_HOME="$area/user/cache"
mkdir -p "$area/user"
sample_ends "the user has set the XDG variables" ok 0 "ok: convert
ok: setup
passed"
unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME
assert_eq "R. the program writes nothing where the user's XDG variables lead" "" \
  "$(cd "$area/user" && find . -type f | LC_ALL=C sort | tr '\n' ' ')"
assert_eq "R. each of its three runs kept five files, all in the temporary directory" "15 15" \
  "$(wc -l < "$repo/kept" | tr -d ' ') $(grep -c "^$area/tmp/" "$repo/kept")"

# A shim, such as that of mise, finds the python3 behind it through HOME, and a
# step gives the program another one.
new_cli_repo
cat > "$repo/bin/python3" <<EOF
#!/bin/sh
if [ "\$HOME" != "$HOME" ]; then echo "no version is set for python3" >&2; exit 1; fi
exec "$(python3 -c 'import sys; print(sys.executable)')" "\$@"
EOF
chmod +x "$repo/bin/python3"
sample_ends "python3 is a shim that needs the user's home" ok 0 "ok: convert
ok: setup
passed"

# A step that has ended gets no signal at the end, because another process may
# have its number by then. The process group of a step counts as long as
# something runs in it.
new_cli_repo -e 's/^all_checked$/echo "to stop:$children"; all_checked/'
to_stop() { printf '%s\n' "$out" | sed -n 's/^to stop://p' | wc -w | tr -d ' '; }
sample_ends "nothing is left of the steps" ok 0 "ok: convert
ok: setup
passed"
assert_eq "R. only the clock is still to be stopped" 1 "$(to_stop)"
put app leaves
run_sample
assert_eq "R. a program that leaves a process behind passes" 0 "$rc"
assert_eq "R. the process it left is among those looked for" 1 "$(grep -cxF "$(cat "$repo/left")" "$repo/pids")"
# shellcheck disable=SC2016 # for the other shell
if [ -n "$(sh -c 'echo "${BASH_VERSION:-}"')" ]; then
  assert_eq "R. the group of its step is still to be stopped" 2 "$(to_stop)"
  leaves_nothing "a program that leaves a process behind"
else
  skip "R. sh is not bash here, so a process whose parent has ended is not found"
  kill -KILL "$(cat "$repo/left")"
fi

new_cli_repo -e 's/^TOTAL_LIMIT=.*/TOTAL_LIMIT=2/' -e "$(from_mark seconds=0 reached)"
over="still not done at the time limit (60s to start, 2s in all)"
sample_ends "a feature does not end" hangs 1 "broken: convert: $over"
counted_from "R. a feature does not end" "$repo/$used" "$repo/reached"
sample_ends "the program does not ask" silent 1 "ok: convert
broken: setup: $over"
counted_from "R. the program does not ask" "$repo/$used" "$repo/reached"
in_time "the limit for all ends the wait"

new_cli_repo
mv "$repo/bin/go" "$area/"
mkdir -p "$area/tools"
for tool in sh env dirname basename date mktemp mkdir cat ps awk sed tail sleep rm mv; do
  ln -s "$(command -v "$tool")" "$area/tools/$tool"
done
out="$(cd "$repo" && PATH="$area/tools" TMPDIR="$area/tmp" "./$used" 2>&1)"
assert_eq "R. a tool is missing" "runtime-check: cannot run: go is missing; install Go|4" "$out|$?"

# The two samples share their frame, so a fix of one is a fix of both.
frame_of() { sed -n '/^# --- frame/,/^# --- end of the frame/p' "$1"; }
same_frame() {
  if [ -n "$(frame_of "$2")" ] && [ "$(frame_of "$2")" = "$(frame_of "$SAMPLES/cli.sh")" ]; then
    pass "R. $1 has the frame of cli.sh"
  else
    fail "R. $1 does not have the frame of cli.sh"
  fi
}
same_frame server.sh "$SAMPLES/server.sh"
# This repository's own check is made from the sample, and gets its fixes too.
same_frame "$CLI_CHECK" "$REPO_ROOT/$CLI_CHECK"
if cmp -s "$SAMPLES/drive-terminal" "$REPO_ROOT/$CHECK_DIR/drive-terminal"; then
  pass "R. $CHECK_DIR/drive-terminal is the sample"
else
  fail "R. $CHECK_DIR/drive-terminal is not the sample"
fi
assert_eq "R. the samples start with the limits of the rules" "START_LIMIT=60
TOTAL_LIMIT=300
START_LIMIT=60
TOTAL_LIMIT=300" "$(grep -h '^[A-Z]*_LIMIT=' "$SAMPLES/cli.sh" "$SAMPLES/server.sh")"

# run-test.sh runs a check with the tests, and its failure is theirs.
new_cli_repo
mkdir -p "$repo/scripts"
cp "$REPO_ROOT/scripts/run-test.sh" "$REPO_ROOT/scripts/run-verify.sh" \
  "$REPO_ROOT/scripts/detect-languages.sh" "$REPO_ROOT/scripts/detect-changed-languages.sh" "$repo/scripts/"
run_tests() {
  out="$(cd "$repo" && PATH="$repo/bin:$PATH" TMPDIR="$area/tmp" ./scripts/run-test.sh 2>&1)"
  rc=$?
}
put app ok
run_tests
assert_has "R. run-test.sh runs the check" "runtime-check: ok: setup" "$out"
assert_eq "R. run-test.sh passes with it" 0 "$rc"
put app wrong
run_tests
assert_has "R. run-test.sh shows what is broken" "runtime-check: broken: convert: " "$out"
assert_eq "R. run-test.sh fails with it" 1 "$rc"
}

# --- S. the sample drive-terminal --------------------------------------------

section_S() {
echo "S. the sample drive-terminal"
section=S
new_repo
: > "$repo/pids"

# drive <steps> <argument>... -- runs drive-terminal. Sets out, last, and rc.
drive() {
  local steps="$1"
  shift
  out="$(cd "$repo" && printf '%s\n' "$steps" | python3 "$SAMPLES/drive-terminal" "$@" 2>&1)"
  rc=$?
  last="$(printf '%s\n' "$out" | tail -n 1)"
}
# drives <name> <exit code> <last line> <steps> <argument>...
drives() {
  local name="$1" want="$2|$3"
  shift 3
  drive "$@"
  assert_eq "S. $name" "$want" "$rc|$last"
}

# A menu as a full-screen program draws it: it reads single keys, and after a
# key it draws only the cells that changed.
cat > "$repo/menu" <<'EOF'
import os, sys, termios, tty

def draw(text):
    sys.stdout.write(text)
    sys.stdout.flush()

settings = termios.tcgetattr(0)
tty.setraw(0)
draw("\x1b[?1049h\x1b[2J\x1b[HWhich color\r\n> red\r\n  blue\x1b[3;1H")
while True:
    key = os.read(0, 16)
    if key == b"\x1b[B":
        draw("\x1b[2;1H \x1b[3;1H>")
    elif key == b"\r":
        break
# "Which " stays on the screen, and only the end of the line is written.
draw("\x1b[1;7Hsize\x1b[K\x1b[2;1H\x1b[J")
size = b""
while not size.endswith(b"\r"):
    size += os.read(0, 16)
draw("\x1b[?1049l")
termios.tcsetattr(0, termios.TCSADRAIN, settings)
print("color and size", size.decode().strip())
EOF
drives "a menu that redraws only what changed" 0 "color and size 12" "wait Which color
key down
wait > blue
key enter
wait Which size
type 12
key enter
wait size 12" python3 menu

shows() { # <name> <text> <what a program writes, for printf>
  drives "$1" 0 "$2" "wait $2" sh -c "printf '$3'"
}
shows "text written from the right to the left" "ab cd" '\033[1;4Hcd\033[1;1Hab'
shows "text over other text" "abXY" 'abcd\b\bXY'
shows "a line that was cleared and written again" "new" 'old text\r\033[Knew'
shows "text between colors and titles" "red text" '\033]0;title\007\033[1;31mred\033[0m \033(Btext'
shows "wide characters" "名前: 太郎" '名前: 次郎\b\b\b\b太'
shows "text after a tab" "a       b" 'a\tb'
shows "deleted and inserted characters" "abcd" 'aXXbd\033[1;2H\033[2P\033[C\033[@c'
shows "a repeated character" "====" '=\033[3b'
# Written at once, so that the first line is gone before anyone looks.
drives "text that scrolled off the screen" 0 "line 60" "wait first
wait line 60" awk 'BEGIN { text = "first"; for (i = 2; i <= 60; i++) text = text "\nline " i; print text }'
# They count until the next key.
drive "wait line 60
key enter
wait next" sh -c 'awk "BEGIN { for (i = 1; i <= 60; i++) print \"line \" i }"; read -r key; echo next'
assert_eq "S. a key ends the wait for what scrolled off before" "0|next|" \
  "$rc|$last|$(printf '%s\n' "$out" | grep -x 'line 1')"

# draws <name> <screen> <what a program writes, for printf> -- the whole screen,
# 20 columns wide and 5 lines high, with "|" between the lines. tmux 3.8 shows
# the same, unless a comment says what it does instead.
draws() {
  drive "" --size 20x5 sh -c "printf '$3'"
  assert_eq "S. $1" "0|$2" "$rc|$(printf '%s' "$out" | tr '\n' '|')"
}
draws "a line that is too long" "aaaaaaaaaaaaaaaaaaaa|b" 'aaaaaaaaaaaaaaaaaaaab'
draws "a line that is just full" "aaaaaaaaaaaaaaaaaaaa|b" 'aaaaaaaaaaaaaaaaaaaa\nb'
draws "a wide character without room" "aaaaaaaaaaaaaaaaaaa|名" 'aaaaaaaaaaaaaaaaaaa名'
draws "text over the left half of a wide character" "x b" '名b\rx'
draws "text over the right half of a wide character" " xb" '名b\033[2Gx'
# tmux shows the accent too.
draws "an accent takes no cell" "eY" 'e\314\201x\bY'
draws "a tab at the end of the line" "a                  b" 'a\t\t\t\tb'
draws "back to the tab stop before" "abcdefghXj" 'abcdefghij\033[ZX'
draws "back from a tab stop to the one before" "Xbcdefgh" 'abcdefgh\033[ZX'
draws "back by two tab stops" "abcdefghXjklmnopqr" 'abcdefghijklmnopqr\033[2ZX'
draws "back by more tab stops than there are" "Xb" 'ab\033[9ZX'
# On leaving the other screen, tmux shows the first one again.
draws "another screen starts empty" "new" 'old\033[?1049h\033[Hnew'
draws "another screen, the older way" "new" 'old\033[?47h\033[Hnew'
draws "another screen, without the cursor" "new" 'old\033[?1047h\033[Hnew'
draws "after another screen" "new" '\033[?1049h\033[Hmenu\033[?1049l\rnew'
draws "settings that do not change the screen" "abcde" 'a\033[?25lb\033[>4;1mc\033=d\033[2 qe'
draws "up from the first line" "new|a|b" 'a\nb\033[H\033Mnew'
draws "up from another line" "ac|b" 'a\nb\033Mc'
draws "down in the same column" "ab|  c" 'ab\033Dc'
draws "to the next line" "ab|c" 'ab\033Ec'
draws "a reset" "new" 'ab\ncd\033cnew'
draws "a saved place" "abc|xyz" 'ab\0337\nxyz\0338c'
draws "a saved place, the other way" "abc|xyz" 'ab\033[s\nxyz\033[uc'
draws "up by one" "ac|b" 'a\nb\033[Ac'
draws "up by two" "ad|b|c" 'a\nb\nc\033[2Ad'
draws "down by two" "a|| b" 'a\033[2Bb'
# xterm knows the next two, and tmux does not.
draws "down by two, the other way" "a|| b" 'a\033[2eb'
draws "to the right, the other way" "a  b" 'a\033[2ab'
draws "to the left" "aXc" 'abc\033[2DX'
draws "to the start of a line below" "ab||c" 'ab\033[2Ec'
draws "to the start of a line above" "X|b|c" 'a\nb\nc\033[2FX'
draws "to a column" "aXcd" 'abcd\033[2GX'
draws "to a column, the other way" "aXcd" 'abcd\033[2`X'
draws "to a line" "aX|b|c" 'a\nb\nc\033[1dX'
draws "to a place, the other way" "abc| X" 'abc\033[2;2fX'
draws "clear from the cursor on" "a" 'abc\ndef\033[1;2H\033[J'
draws "clear up to the cursor" "  f|ghi" 'abc\ndef\nghi\033[2;2H\033[1J'
draws "clear all" "   x" 'abc\ndef\033[2Jx'
draws "clear the line up to the cursor" "   def" 'abcdef\033[1;3H\033[1K'
draws "clear the whole line" "      x" 'abcdef\033[2Kx'
draws "clear three characters" "a   ef" 'abcdef\033[1;2H\033[3X'
draws "a new line between two" "a||b|c" 'a\nb\nc\033[2;1H\033[L'
draws "a line that was deleted" "b|c" 'a\nb\nc\033[H\033[M'
draws "the screen moves up" "a|b|c| X" 'a\nb\nc\033[SX'
draws "the screen moves down" "aX|b" 'a\nb\033[TX'
draws "a part of the screen moves up" "top|b|c|d|end" \
  'top\n\033[2;4r\033[2;1Ha\nb\nc\nd\033[r\033[5;1Hend'
draws "a new part starts at the first place" "Xb" 'ab\033[2;4rX'
# tmux puts one in. The manual of the VT510 says that nothing happens there.
draws "below the part, no line is put in" "a|b|c" 'a\nb\nc\033[1;2r\033[3;1H\033[L'

drive "" --size 20x5 sh -c "printf 'ab\\033['; sleep 0.3; printf '2DX'"
assert_eq "S. a sequence that comes in two parts" "0|Xb" "$rc|$out"

# The renderer of bubbletea v2 puts the cursor below a word with a step back to
# the tab stop. It writes to a terminal in which a line feed keeps the column.
drive "" --size 40x5 sh -c "stty -onlcr
printf 'Row number one: first\r\nRow number two: alpha\033[A\033[Zsecond\n\033[Zgamma'"
assert_eq "S. words that are replaced below each other" "0|Row number one: second
Row number two: gamma" "$rc|$out"

# A program that asks the terminal something waits for the answer.
cat > "$repo/asks" <<'EOF'
import os, sys, tty

question, end = sys.argv[1:]
tty.setraw(0)
sys.stdout.write("ab\x1b[" + question)
sys.stdout.flush()
answer = b""
while not answer.endswith(end.encode()):
    answer += os.read(0, 16)
print("\r\nanswer", answer[2:-1].decode())
EOF
drives "the cursor's place is answered" 0 "answer 1;3" "wait answer" python3 asks 6n R
drives "the terminal's state is answered" 0 "answer 0" "wait answer" python3 asks 5n n
drives "the kind of terminal is answered" 0 "answer ?1;2" "wait answer" python3 asks c c

drives "the program ends too early" 1 \
  'expected "Name" on the screen, but the program ended with exit code 5; it showed "no settings"' \
  "wait Name" sh -c 'echo no settings; exit 5'
drives "the exit code is not 0" 1 'expected the program to end with exit code 0, got 5; it showed "done"' \
  "wait done" sh -c 'echo done; exit 5'
drives "the exit code that was asked for" 0 "done" "wait done" --exit 5 sh -c 'echo done; exit 5'
drives "the program is not there" 1 \
  'expected "x" on the screen, but the program ended with exit code 127; it showed "cannot run no-such-program: No such file or directory"' \
  "wait x" no-such-program
drives "a step that does not exist" 2 'drive-terminal: step 2: unknown step "press"' "wait a
press enter" sh -c 'echo started > started'
drives "a key that does not exist" 2 'drive-terminal: step 1: unknown key "return"' "key return" \
  sh -c 'echo started > started'
drives "no program" 2 "drive-terminal: no program" "wait a"
assert_eq "S. a mistake in the steps starts nothing" "" "$(command ls "$repo" | grep started)"
drive "wait ready
key ctrl-c" --exit 9 sh -c 'trap "exit 9" INT; echo ready; while :; do sleep 0.1; done'
assert_eq "S. Ctrl-C reaches the program" 0 "$rc"

# Programs that do not end when they are asked to.
mkdir -p "$area/tmp"
stubborn() {
  drive "wait ready" --limit 15 sh -c 'trap "" HUP TERM; echo $$ >> pids; sleep 600 & echo $! >> pids; echo ready; wait; wait'
  assert_eq "S. a stubborn program is a failure" '1|expected the program to end within 15s; it showed "ready"' "$rc|$last"
  leaves_nothing "a stubborn program and its child"
}
# These reach their limit. It counts from the start, so it leaves the program time
# to get to its text, and they wait for it side by side.
stubborn > "$area/stubborn" &
drives "the program does not end" 1 'expected the program to end within 15s; it showed "ready"' \
  "wait ready" --limit 15 sh -c 'echo ready; read -r line' > "$area/does-not-end" &
drives "the text of the step before is gone" 1 \
  'expected "> red" on the screen within 15s, got "> blue"' "wait > red
key down
wait > blue
wait > red" --limit 15 python3 menu > "$area/gone" &
wait
cat "$area/stubborn" "$area/does-not-end" "$area/gone"
: > "$repo/pids"
drive "wait ready" sh -c 'sleep 600 & echo $! >> pids; echo ready'
assert_eq "S. a program that leaves a child ends" 0 "$rc"
leaves_nothing "a program that leaves a child"
}

# --- T. this file ------------------------------------------------------------

section_T() {
echo "T. this file"

copy="$area/copy.sh"
sed "s|^REPO_ROOT=.*|REPO_ROOT='$REPO_ROOT'|" "$REPO_ROOT/tests/test-runtime-check.sh" > "$copy"
out="$(bash "$copy" G 2>&1)"
assert_eq "T. a section that runs to its end passes" 0 "$?"
# An unset variable ends the section there, and no case of it fails.
sed '/^assert_eq "G. no stack: nothing"/a\
: "$no_such_variable"
' "$copy" > "$area/stops.sh"
out="$(bash "$area/stops.sh" G 2>&1)"
assert_eq "T. a section that stops halfway fails the run" 1 "$?"
assert_has "T. its cases before that passed" "PASS: G. no stack: nothing" "$out"
}

# -----------------------------------------------------------------------------

# lane <section>... -- runs sections one after the other and keeps their output.
# A section that stops halfway ends its lane, so neither it nor those after it
# get their mark.
lane() {
  local letter
  for letter in "$@"; do
    declare -F "section_$letter" > /dev/null || continue
    area="$workdir/$letter"
    mkdir -p "$area"
    "section_$letter" > "$workdir/$letter.log" 2>&1
    echo "$letter" > "$workdir/$letter.ended"
  done
}
# One lane per line.
lanes="A
L I
B C
D F
E K
G H J
M
N T
P
Q
R
S"
# The sections that have to run to their end: every function section_<letter>.
sections="$(declare -F | sed -n 's/^declare -f section_//p')"
if [ "$#" -gt 0 ]; then
  lanes="$*"
  sections="$(printf '%s\n' "$@" | sort)"
fi
while read -r letters; do
  # shellcheck disable=SC2086 # a list of letters
  lane $letters < /dev/null &
done <<< "$lanes"
wait

{
  cat "$workdir"/[A-Z].log
  echo "The sections"
  # shellcheck disable=SC2086 # a list of letters
  assert_eq "every section ran to its end" "$(echo $sections)" \
    "$(cat "$workdir"/[A-Z].ended 2> /dev/null | tr '\n' ' ' | sed 's/ $//')"
} > "$workdir/all.log"
cat "$workdir/all.log"
count() { grep -c "^  $1: " "$workdir/all.log"; }
echo
echo "test-runtime-check.sh: $(count PASS) passed, $(count FAIL) failed, $(count SKIP) skipped"
[ "$(count FAIL)" -eq 0 ] && [ "$(count PASS)" -gt 0 ]
