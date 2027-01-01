#!/usr/bin/env bash
# tests/test-runtime-check.sh -- scripts/runtime-check.sh: what it reads as the
# stack, where an answer is kept and who sees it, and when it says a check was
# built, proved, or planned; and the SessionStart hook that tells the model of a
# stack for which nothing was proposed (plan 2027-01-01-runtime-check, slices S1
# and S2).
#
# Every case works in a small repository of its own below one temporary
# directory, so nothing is written to this repository or its git directory.
# Each section is a function with a directory of its own, and the sections run
# in eight lanes at a time (the end of this file), because starting processes is
# what takes the time.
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
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_PREFIX XDG_CONFIG_HOME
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

ANSWERS=.ralph/local/runtime-check/answers
CHECK=.ralph/local/test.d/runtime-check-web.sh
TAB="$(printf '\t')"
today="$(date -u '+%Y-%m-%d')"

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
  hang)
    sleep 300 &
    echo "$!" > "$root/hang.pid"
    echo "$$" >> "$root/hang.pid"
    wait
    ;;
esac
EOF
  chmod +x "$repo/${1:-$CHECK}"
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
  "web:next${TAB}none${TAB}${today}${TAB}${TAB}" "$(cat "$repo/$ANSWERS")"
status_is "D. nothing is unsaved afterwards" unsaved ""
rc_run save
assert_eq "D. save again changes nothing" \
  "0|web:next${TAB}none${TAB}${today}${TAB}${TAB}" "$rc|$(cat "$repo/$ANSWERS")"

new_web_repo
put "$ANSWERS" "web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}"
rc_run answer web:next api:express cli:cobra none
rc_run save
assert_eq "D. save keeps a recorded line and sorts by name" \
  "api:express${TAB}none${TAB}${today}${TAB}${TAB}
cli:cobra${TAB}none${TAB}${today}${TAB}${TAB}
web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}" "$(cat "$repo/$ANSWERS")"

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

# running_of <file> -- the process ids of the file that are still running.
running_of() {
  local pid
  while IFS= read -r pid; do
    if kill -0 "$pid" 2> /dev/null; then echo "$pid"; fi
  done < "$1"
}

proofs_of() { cat "$(git -C "$1" rev-parse --absolute-git-dir)/ralph/runtime-check-proofs" 2> /dev/null; }

# refused_proof <name> <app> <text> -- prove search fails for this app, says
# why, and leaves no proof.
new_checked_repo
refused_proof() {
  put app "$2"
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

script_to_run="$area/scripts/runtime-check.sh"
mkdir "$area/scripts"
cp "$SCRIPT" "$REPO_ROOT/scripts/ralph-common.sh" "$area/scripts/"
sed 's/^PROVE_LIMIT=.*/PROVE_LIMIT=1/' "$SCRIPT" > "$script_to_run"
started="$(date +%s)"
refused_proof "the check does not end" hang "stopped"
ended="$(date +%s)"
if [ "$((ended - started))" -lt 20 ]; then
  pass "E. a check that does not end is stopped at the limit"
else
  fail "E. a check that does not end took $((ended - started))s"
fi
assert_eq "E. no process of the stopped check is left" "" "$(running_of "$repo/hang.pid")"
script_to_run="$SCRIPT"

rm "$repo/hang.pid"
(cd "$repo" && exec "$SCRIPT" prove "$CHECK" search > /dev/null 2>&1) &
prove_pid=$!
waited=0
while [ "$(wc -l 2> /dev/null < "$repo/hang.pid" | tr -d ' ')" != 2 ] && [ "$waited" -lt 100 ]; do
  sleep 0.1
  waited=$((waited + 1))
done
kill -TERM "$prove_pid"
wait "$prove_pid" 2> /dev/null
assert_eq "E. prove that gets TERM exits with 143" 143 "$?"
assert_eq "E. no process of its check is left" "" "$(running_of "$repo/hang.pid")"

put app broken-search
rc_run prove "$CHECK" search
assert_eq "E. only the feature is broken: proved" 0 "$rc"
assert_has "E. the proof names the script and the feature" "$CHECK${TAB}search${TAB}" "$(proofs_of "$repo")"
rc_run prove "$CHECK" search
assert_eq "E. proving twice keeps one line" 1 "$(proofs_of "$repo" | wc -l | tr -d ' ')"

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
printf '# changed\n' >> "$area/copy/$CHECK"
rc_run prove --in "$area/copy" "$CHECK" login
assert_eq "E. a copy with another check script: refused" 1 "$rc"
assert_has "E. it says that they differ" "differ" "$err"
git -C "$area/copy" checkout -q -- "$CHECK"
mkdir -p "$area/copy/.ralph/local/runtime-check"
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
  "web:next${TAB}built${TAB}${today}${TAB}${CHECK}${TAB}search" "$(cat "$repo/$ANSWERS")"
rc_run status
assert_eq "F. after built: answered, and no longer pending" "answered||$CHECK" \
  "$(value state)|$(value pending)|$(value checks)"

# The feature that is recorded needs no new proof; the added one does.
prove_features login
rc_run built web:next "$CHECK" login
assert_eq "F. a feature is added to the recorded ones" \
  "0|web:next${TAB}built${TAB}${today}${TAB}${CHECK}${TAB}search login" "$rc|$(cat "$repo/$ANSWERS")"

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
  "web:next${TAB}built${TAB}${today}${TAB}${other_check}${TAB}login" "$(cat "$repo/$ANSWERS")"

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
put .ralph/local/runtime-check/feature.spec.mjs 'one'
prove_features search
put .ralph/local/runtime-check/README.md 'how to run it'
put "$ANSWERS" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}"
put .ralph/local/runtime-check/feature.spec.mjs 'two'
rc_run built web:next "$CHECK" search
assert_eq "F. a helper file changed after the proof: refused" 1 "$rc"
put .ralph/local/runtime-check/feature.spec.mjs 'one'
rc_run built web:next "$CHECK" search
assert_eq "F. README.md and answers changed after the proof: recorded" 0 "$rc"
assert_eq "F. the other name keeps its line" "cli:cobra${TAB}none${TAB}2026-01-02${TAB}${TAB}" \
  "$(sed -n 1p "$repo/$ANSWERS")"

new_checked_repo
prove_features search
put "$ANSWERS" "web:next${TAB}none${TAB}2026-01-02${TAB}${TAB}"
rc_run built web:next "$CHECK" search
assert_eq "F. built replaces a recorded none" \
  "web:next${TAB}built${TAB}${today}${TAB}${CHECK}${TAB}search" "$(cat "$repo/$ANSWERS")"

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

# -----------------------------------------------------------------------------

# lane <section>... -- runs sections one after the other and keeps their output.
lane() {
  local letter
  for letter in "$@"; do
    area="$workdir/$letter"
    mkdir -p "$area"
    "section_$letter" > "$workdir/$letter.log" 2>&1
  done
}
lane A &
lane L I &
lane B C &
lane D F &
lane E K &
lane G H J &
lane M &
lane N &
wait

cat "$workdir"/[A-Z].log > "$workdir/all.log"
cat "$workdir/all.log"
count() { grep -c "^  $1: " "$workdir/all.log"; }
echo
echo "test-runtime-check.sh: $(count PASS) passed, $(count FAIL) failed, $(count SKIP) skipped"
[ "$(count FAIL)" -eq 0 ] && [ "$(count PASS)" -gt 0 ]
