#!/usr/bin/env sh
set -eu

# runtime-check.sh -- keeps track of this project's runtime checks: scripts that
# start the app and operate it. It reads what kind of app the repository holds,
# remembers what the user answered when a check was proposed, and says what is
# still open. It proposes nothing and builds nothing itself; the runtime-check
# skill does, and only what the user chose.
#
# Usage: ./scripts/runtime-check.sh <verb> [<argument>...]; --help lists the
# verbs. Nothing here uses a model, jq, or the network. Outside a git repository
# it finds nothing.
#
# The stack is a list of names <kind>:<framework>, such as web:next. KNOWN_STACK
# below has every name there is, and no other text of a manifest is ever
# printed. Read are the manifests git knows (tracked, or untracked and not
# ignored): package.json, go.mod, pyproject.toml, requirements*.txt, and
# Cargo.toml, but none below a directory of SKIPPED_DIRS or one whose name
# starts with a dot. A library gives an empty stack.
#
# An answer is kept in two places:
#   the clone       ralph/runtime-check-answers in the git directory all
#                   worktrees of the clone share. Lines are only ever added, so
#                   two sessions can write at the same time:
#                     <name> <tab> proposed|none|chosen <tab> <UTC date>
#                   Of the lines with one name the last one counts, but proposed
#                   never replaces none or chosen.
#   the repository  .ralph/local/runtime-check/answers, committed, so the team
#                   shares it. One line per name, sorted by name:
#                     <name> <tab> none|built <tab> <UTC date> <tab> <script>
#                     <tab> <features, separated by a blank>
#                   The last two fields are empty for none. Should a name have
#                   more than one line, the last one counts.
# When both have a name, the line of the repository counts. A built line counts
# only while its script exists in this worktree and is executable; without it
# the name has no answer. A line that does not have this form is passed over,
# and kept when the file is written. To change or remove an answer, edit the
# file.
#
# A check is a script .ralph/local/test.d/runtime-check-<kind>.sh, which
# run-verify.sh runs with the tests. It ends with one of these, and prints the
# lines shown:
#   0  runtime-check: ok: <feature>       for each feature, then
#      runtime-check: passed in <n>s
#   1  runtime-check: broken: <feature>: <what was expected, and what came>
#   3  runtime-check: app did not start: <reason>
#   4  runtime-check: cannot run: <the missing tool, and how to get it>
# Its helper files are in .ralph/local/runtime-check/. `prove` starts it in the
# background, where a shell ignores INT and QUIT, so a check ends its app with
# TERM.
#
# A proof says that a check has been seen to fail: `prove` runs it while the app
# is broken on purpose. Proofs are in ralph/runtime-check-proofs, next to the
# answers of the clone. Each holds a hash of the check's files: the script and
# what git knows below .ralph/local/runtime-check/, except answers and
# README.md. When one of them changes, the proof no longer counts. So a check
# writes its output somewhere else.
#
# Exit codes: 0 done; 1 refused, not found, or not written, with the reason on
# stderr; 2 a usage error.

# How long `prove` lets a check run, in seconds. A check has limits of its own
# (300 seconds unless it says otherwise); this one ends a check that ignores
# them.
PROVE_LIMIT=600
# How long that check may then take to end its app, in seconds.
END_LIMIT=10

CHECK_DIR=.ralph/local/runtime-check
ANSWERS_FILE="$CHECK_DIR/answers"

# <ecosystem> <dependency> <name>. To add a framework, add its line. A
# dependency in parentheses is not one: it is what read_stack found out.
KNOWN_STACK='
node next web:next
node nuxt web:nuxt
node astro web:astro
node gatsby web:gatsby
node @sveltejs/kit web:sveltekit
node @remix-run/dev web:remix
node @react-router/dev web:react-router
node @angular/core web:angular
node react-scripts web:react-scripts
node vite web:vite
node express api:express
node fastify api:fastify
node koa api:koa
node hono api:hono
node @nestjs/core api:nestjs
node (bin) cli:node-bin
go github.com/gin-gonic/gin api:gin
go github.com/labstack/echo api:echo
go github.com/gofiber/fiber api:fiber
go github.com/go-chi/chi api:chi
go github.com/gorilla/mux api:gorilla-mux
go github.com/spf13/cobra cli:cobra
go github.com/urfave/cli cli:urfave-cli
go github.com/alecthomas/kong cli:kong
go github.com/charmbracelet/bubbletea cli:bubbletea
go charm.land/bubbletea cli:bubbletea
go (main) app:go-main
python django web:django
python flask web:flask
python streamlit web:streamlit
python gradio web:gradio
python fastapi api:fastapi
python (scripts) cli:python-scripts
rust axum api:axum
rust actix-web api:actix-web
rust rocket api:rocket
rust warp api:warp
rust clap cli:clap
rust (bin) app:rust-bin
'
SKIPPED_DIRS="node_modules vendor test tests e2e testdata fixtures example examples sample samples templates docs"

usage() {
  cat <<'USAGE'
Usage: ./scripts/runtime-check.sh <verb> [<argument>...]
  status                         seven key=value lines; lists are separated by
                                 a blank:
                                   state       none (no app found), unanswered,
                                               or answered
                                   stack       what was found
                                   unanswered  the names without an answer
                                   proposed    those of them that were proposed
                                               in this clone
                                   pending     chosen, and not built yet
                                   unsaved     answered with none, and not yet
                                               in the repository's record
                                   checks      the scripts of the built checks
  proposed <name>...             note that the proposal is about to be written
  answer <name>... none|chosen   note the user's answer: build nothing, or
                                 build what was chosen
  built <name> <script> <feature>...
                                 record a check in this branch; a feature that
                                 is not recorded yet needs a proof
  save                           copy the answers none of this clone into the
                                 repository's record
  pr-line                        the line for the pull request's body, or
                                 nothing when every name has an answer
  check-plan <plan>              exit 1 when the plan adds a feature and has no
                                 "- Runtime check:" line under "## Test plan"
  prove [--in <copy>] <script> <feature>
                                 run the check while the app is broken on
                                 purpose, here or in another clone, and note
                                 that it found exactly this feature broken
<script> is .ralph/local/test.d/runtime-check-<kind>.sh, and <feature> has only
a-z, 0-9, and "-".
USAGE
}

warn() { printf 'runtime-check.sh: %s\n' "$*" >&2; }

# refuse <message> -- ends with exit code 1.
refuse() {
  warn "$1"
  exit 1
}

# usage_error [<message>] -- ends with exit code 2.
usage_error() {
  if [ "$#" -gt 0 ]; then warn "$1"; fi
  usage >&2
  exit 2
}

# --- names, scripts, and features ---------------------------------------------

known_names() { printf '%s\n' "$KNOWN_STACK" | awk 'NF == 3 { print $3 }' | LC_ALL=C sort -u; }

# need_names <name>... -- a usage error unless each is a name of KNOWN_STACK.
need_names() {
  names="$(known_names | tr '\n' ' ')"
  for name in "$@"; do
    case "$name" in
      *' '*) ;;
      ?*) case " $names" in *" $name "*) continue ;; esac ;;
    esac
    usage_error "not a name: \"$name\". The names are: $names"
  done
}

# is_word <text> -- only a-z, 0-9, and "-", and no "-" in front. The letters are
# spelled out because a range depends on the locale.
is_word() {
  case "$1" in
    '' | -* | *[!abcdefghijklmnopqrstuvwxyz0123456789-]*) return 1 ;;
  esac
}

# need_script <path> -- sets script to <path>, or a usage error.
need_script() {
  script="${1#./}"
  kind="${script#.ralph/local/test.d/runtime-check-}"
  if [ "$kind" != "$script" ] && [ "${kind%.sh}" != "$kind" ] && is_word "${kind%.sh}"; then
    return 0
  fi
  usage_error "not the path of a check: \"$1\". It is .ralph/local/test.d/runtime-check-<kind>.sh"
}

need_features() {
  for feature in "$@"; do
    is_word "$feature" || usage_error "not a feature: \"$feature\". Use only a-z, 0-9, and \"-\""
  done
}

today() { date -u '+%Y-%m-%d'; }

# --- the stack ----------------------------------------------------------------

# read_stack -- prints the names found, one per line, sorted.
read_stack() {
  [ -n "$root" ] || return 0
  # index.html and main.* are listed because a manifest next to them is read
  # differently; git lists them once, so nothing else has to walk the tree.
  files="$(git -c core.quotePath=false ls-files --cached --others --exclude-standard -- \
    ':(glob)**/package.json' ':(glob)**/index.html' \
    ':(glob)**/go.mod' ':(glob)**/main.go' \
    ':(glob)**/pyproject.toml' ':(glob)**/requirements*.txt' \
    ':(glob)**/Cargo.toml' ':(glob)**/src/main.rs' 2>/dev/null)" || return 0
  [ -n "$files" ] || return 0
  printf '%s\n--\n%s\n' "$KNOWN_STACK" "$files" | LC_ALL=C awk -v skipped="$SKIPPED_DIRS" '
    BEGIN {
      n = split(skipped, word, " ")
      for (i = 1; i <= n; i++) skip[word[i]] = 1
    }
    !in_files && $0 == "--" { in_files = 1; next }
    !in_files { if (NF == 3) name_of[$1, $2] = $3; next }
    { file[++files] = $0; listed[$0] = 1 }

    # found(ecosystem, dependency) -- counts a name of the table in hits.
    function found(ecosystem, dependency) {
      if (!((ecosystem, dependency) in name_of)) return
      stack[name_of[ecosystem, dependency]] = 1
      hits++
    }
    function exists(path,    line, there) {
      if (!(path in listed)) return 0
      there = ((getline line < path) >= 0)
      close(path)
      return there
    }
    function is_skipped(dir,    part, n, i) {
      n = split(dir, part, "/")
      for (i = 1; i < n; i++) if (part[i] in skip || part[i] ~ /^[.]/) return 1
      return 0
    }

    # package.json: the keys of the top object and of its two dependency
    # objects. depth counts open brackets, and the last string before a colon
    # is a key. A string that does not end on its line is not JSON: the rest of
    # the file is not read.
    function read_package_json(path, dir,    line, c, depth, last, section) {
      while ((getline line < path) > 0) {
        while (match(line, /["{}:]|\[|\]/)) {
          line = substr(line, RSTART)
          c = substr(line, 1, 1)
          if (c == "\"") {
            if (!match(line, /^"([^"\\]|\\.)*"/)) { close(path); return }
            last = substr(line, 2, RLENGTH - 2)
            line = substr(line, RLENGTH + 1)
            continue
          }
          line = substr(line, 2)
          if (c == "{" || c == "[") depth++
          else if (c == "}" || c == "]") depth--
          else if (depth == 1) {
            section = last
            if (section == "bin") found("node", "(bin)")
          } else if (depth == 2 && (section == "dependencies" || section == "devDependencies")) {
            # A library can use vite to build; an app has its page next to it.
            if (last != "vite" || exists(dir "index.html")) found("node", last)
          }
        }
      }
      close(path)
    }

    # go.mod: the required modules without "// indirect".
    function go_module(path) {
      gsub(/"/, "", path)
      sub(/\/v[0-9]+$/, "", path)
      found("go", path)
    }
    function read_go_mod(path,    line, part, n, block) {
      while ((getline line < path) > 0) {
        sub(/\r$/, "", line)
        if (line ~ /\/\/[ \t]*indirect/) continue
        sub(/\/\/.*/, "", line)
        sub(/^[ \t]*require[ \t]*\(/, "require ( ", line)
        n = split(line, part, " ")
        if (n == 0) continue
        if (block) {
          if (part[1] == ")") block = 0
          else go_module(part[1])
        } else if (part[1] == "require") {
          if (part[2] == "(") block = 1
          else go_module(part[2])
        }
      }
      close(path)
    }

    # toml_table(line) -- sets table when line is a header, and returns 1. Each
    # line that starts with "[" is one. A name with other characters in quotes,
    # as in [target."cfg(unix)".dependencies], gives the table "".
    function toml_table(line) {
      if (line !~ /^[ \t]*\[/) return 0
      sub(/\r$/, "", line)
      sub(/#.*/, "", line)
      gsub(/["\047 \t]/, "", line)
      table = ""
      if (line ~ /^\[\[?[A-Za-z0-9_.-]+\]\]?$/) {
        gsub(/[][]/, "", line)
        table = line
      }
      return 1
    }
    function toml_key(line) {
      gsub(/^[ \t]+/, "", line)
      gsub(/["\047]/, "", line)
      if (!match(line, /^[A-Za-z0-9_-]+/)) return ""
      return substr(line, 1, RLENGTH)
    }

    # requirement(text) -- "Flask[async]>=3; ..." is flask.
    function requirement(text) {
      if (!match(text, /^[ \t]*[A-Za-z0-9][A-Za-z0-9._-]*/)) return
      text = tolower(substr(text, 1, RLENGTH))
      gsub(/[ \t]/, "", text)
      gsub(/[-_.]+/, "-", text)
      found("python", text)
    }
    # requirement_list(text) -- the strings of a TOML array on this line.
    # Returns 1 while the array goes on.
    function requirement_list(text,    end) {
      while (1) {
        sub(/^[ \t,]+/, "", text)
        if (text == "" || text ~ /^[#\r]/) return 1
        if (!match(text, /^("([^"\\]|\\.)*"|\047[^\047]*\047)/)) return 0
        end = RLENGTH
        requirement(substr(text, 2, end - 2))
        text = substr(text, end + 1)
      }
    }
    function read_pyproject(path,    line, in_list) {
      table = ""
      while ((getline line < path) > 0) {
        if (in_list) {
          in_list = requirement_list(line)
        } else if (toml_table(line)) {
          if (table == "project.scripts" || table == "tool.poetry.scripts") found("python", "(scripts)")
        } else if (table == "project" && match(line, /^[ \t]*dependencies[ \t]*=[ \t]*\[/)) {
          in_list = requirement_list(substr(line, RLENGTH + 1))
        } else if (table == "tool.poetry.dependencies") {
          requirement(toml_key(line))
        }
      }
      close(path)
    }
    function read_requirements(path,    line) {
      while ((getline line < path) > 0) requirement(line)
      close(path)
    }

    # Cargo.toml: the keys of [dependencies], and [dependencies.<crate>].
    function read_cargo(path, dir,    line, has_bin) {
      table = ""
      while ((getline line < path) > 0) {
        if (toml_table(line)) {
          if (table == "bin") has_bin = 1
          if (sub(/^dependencies[.]/, "", table)) { found("rust", table); table = "" }
        } else if (table == "dependencies") {
          found("rust", toml_key(line))
        }
      }
      close(path)
      if (!hits && (has_bin || exists(dir "src/main.rs"))) found("rust", "(bin)")
    }

    END {
      for (i = 1; i <= files; i++)
        if (match(file[i], /(^|\/)cmd\/[^\/]+\/main[.]go$/) && exists(file[i])) {
          dir = substr(file[i], 1, RSTART - 1)
          has_command[dir (dir == "" ? "" : "/")] = 1
        }
      for (i = 1; i <= files; i++) {
        base = file[i]
        sub(/^.*\//, "", base)
        dir = substr(file[i], 1, length(file[i]) - length(base))
        # A manifest that git tracks and the worktree no longer has is listed.
        if (is_skipped(dir) || !exists(file[i])) continue
        hits = 0
        if (base == "package.json") read_package_json(file[i], dir)
        else if (base == "pyproject.toml") read_pyproject(file[i])
        else if (base ~ /^requirements.*[.]txt$/) read_requirements(file[i])
        else if (base == "Cargo.toml") read_cargo(file[i], dir)
        else if (base == "go.mod") {
          read_go_mod(file[i])
          if (!hits && (exists(dir "main.go") || dir in has_command)) found("go", "(main)")
        }
      }
      for (name in stack) print name
    }
  ' | LC_ALL=C sort
}

# --- the answers --------------------------------------------------------------

# awk for reading lines of the two answers files. The caller gives kind (repo or
# clone) and, on stdin, the known names, a line "--", and then the lines.
# is_answer() says whether the line has the form of its file.
# shellcheck disable=SC2016 # awk code, not shell
ANSWERS_AWK='
  BEGIN { FS = "\t" }
  !in_answers { if ($0 == "--") in_answers = 1; else known[$0] = 1; next }
  { sub(/\r$/, "") }
  function is_answer() {
    if (!($1 in known) || $3 !~ /^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]$/) return 0
    if (kind == "clone") return $2 == "proposed" || $2 == "none" || $2 == "chosen"
    if ($2 == "none") return 1
    return $2 == "built" && $4 ~ /^[.]ralph\/local\/test[.]d\/runtime-check-[a-z0-9][a-z0-9-]*[.]sh$/ &&
      $5 ~ /^[a-z0-9][a-z0-9-]*( [a-z0-9][a-z0-9-]*)*$/
  }
'

# read_answers <repo|clone> -- prints the readable lines of the file, the fields
# separated by a blank, and for each name only the line that counts.
read_answers() {
  [ -n "$root" ] || return 0
  case "$1" in
    repo) answers_path="$ANSWERS_FILE" ;;
    *) answers_path="$clone_dir/runtime-check-answers" ;;
  esac
  [ -f "$answers_path" ] && [ -r "$answers_path" ] || return 0
  { known_names; echo --; cat "$answers_path"; } | LC_ALL=C awk -v kind="$1" "$ANSWERS_AWK"'
    !is_answer() || ($2 == "proposed" && $1 in line) { next }
    { $1 = $1; line[$1] = $0 }
    BEGIN { OFS = " " }
    END { for (name in line) print line[name] }
  ' | LC_ALL=C sort
}

# write_record -- writes the repository's record again, with the lines on stdin
# in place of the earlier ones of the same names.
write_record() {
  new_lines="$(cat)"
  old_lines=""
  if [ -e "$ANSWERS_FILE" ]; then
    old_lines="$(cat "$ANSWERS_FILE" 2>/dev/null)" || refuse "cannot read $ANSWERS_FILE, so nothing was recorded"
  fi
  # Sorted by name. Lines with one name keep their order, because the last one
  # counts, and lines that cannot be read come first, in their order.
  merged="$({
    known_names
    printf -- '--\n%s\n--\n%s\n' "$new_lines" "$old_lines"
  } | LC_ALL=C awk -v kind=repo "$ANSWERS_AWK"'
    !in_old && $0 == "--" { in_old = 1; next }
    $0 == "" || (in_old && $1 in is_new && is_answer()) { next }
    !in_old { is_new[$1] = 1 }
    { printf "%s\t%06d\t%s\n", is_answer() ? "1" $1 : "0", NR, $0 }
  ')"
  new_file="$ANSWERS_FILE.$$"
  if [ -n "$merged" ] && mkdir -p "$CHECK_DIR" &&
    printf '%s\n' "$merged" | LC_ALL=C sort | cut -f 3- > "$new_file" && mv -f "$new_file" "$ANSWERS_FILE"; then
    return 0
  fi
  rm -f "$new_file"
  refuse "cannot write $ANSWERS_FILE"
}

# --- writing to the clone -----------------------------------------------------

# need_clone_dir <what was not done> -- makes clone_dir and checks that a file
# can be written there; otherwise says why and what to do next, and ends.
need_clone_dir() {
  [ -n "$root" ] || refuse "not in a git repository, so $1"
  new_file="$clone_dir/runtime-check.$$"
  if mkdir -p "$clone_dir" 2>/dev/null && (: > "$new_file") 2>/dev/null; then
    rm -f "$new_file"
    return 0
  fi
  warn "cannot write in $clone_dir, so $1"
  cat >&2 <<'NEXT'
  The git directory of this clone is outside of what this session may write to:
  a sandbox (Codex), or the permissions of the files. Allow this command to
  write there and run it again, or ask the user to run it in a terminal.
NEXT
  exit 1
}

# note_answers <proposed|none|chosen> <name>... -- adds a line for each name to
# the answers of the clone. It only adds, so that nothing is lost when another
# session does the same at this moment.
note_answers() {
  answer="$1"
  shift
  noted="$clone_dir/runtime-check-answers"
  lines="$(for name in "$@"; do printf '%s\t%s\t%s\n' "$name" "$answer" "$(today)"; done)"
  if [ -s "$noted" ]; then
    # A file that was edited by hand may lack the last line end.
    last="$(tail -c 1 "$noted" 2>/dev/null)" || refuse "cannot read $noted, so nothing was noted"
    if [ -n "$last" ]; then lines="
$lines"; fi
  fi
  printf '%s\n' "$lines" >> "$noted" || refuse "cannot write $noted"
}

# need_branch <what was not done> -- refuses on the default branch, where no
# repository file is changed. A default branch that cannot be told is not
# refused.
need_branch() {
  [ -n "$root" ] || refuse "not in a git repository, so $1"
  branch="$(git symbolic-ref --quiet --short HEAD 2>/dev/null || true)"
  if [ -n "$branch" ] && [ "$branch" = "$(default_branch 2>/dev/null || true)" ]; then
    refuse "on the default branch $branch, so $1. Run it in the worktree of a task"
  fi
}

# --- status -------------------------------------------------------------------

is_runnable() { [ -f "$1" ] && [ -x "$1" ]; }

# read_status -- sets status_lines to the seven lines of `status`.
read_status() {
  status_lines="$({
    read_stack | sed 's/^/stack /'
    read_answers repo | while read -r name answer _ script _; do
      if [ "$answer" = built ] && ! is_runnable "$script"; then answer=missing; fi
      printf 'repo %s %s %s\n' "$name" "$answer" "$script"
    done
    read_answers clone | sed 's/^/clone /'
  } | LC_ALL=C awk '
    # Every list keeps the order of the input, which is sorted by name.
    function add(list, word) { return list (list == "" ? "" : " ") word }
    $1 == "stack" { name[++names] = $2; stack = add(stack, $2) }
    $1 == "repo" {
      repo[$2] = $3
      if ($3 == "built" && !seen[$4]++) checks = add(checks, $4)
    }
    $1 == "clone" {
      clone[$2] = $3
      if ($2 in repo) next
      if ($3 == "chosen") pending = add(pending, $2)
      if ($3 == "none") unsaved = add(unsaved, $2)
    }
    END {
      for (i = 1; i <= names; i++) {
        n = name[i]
        if (n in repo ? repo[n] != "missing" : clone[n] == "none" || clone[n] == "chosen") continue
        unanswered = add(unanswered, n)
        if (clone[n] != "") proposed = add(proposed, n)
      }
      print "state=" (names == 0 ? "none" : unanswered == "" ? "answered" : "unanswered")
      print "stack=" stack
      print "unanswered=" unanswered
      print "proposed=" proposed
      print "pending=" pending
      print "unsaved=" unsaved
      print "checks=" checks
    }
  ')"
}

# status_value <key> -- the value of one of those lines.
status_value() { printf '%s\n' "$status_lines" | sed -n "s/^$1=//p"; }

cmd_status() {
  [ "$#" -eq 0 ] || usage_error
  read_status
  printf '%s\n' "$status_lines"
}

cmd_pr_line() {
  [ "$#" -eq 0 ] || usage_error
  read_status
  unanswered="$(status_value unanswered)"
  if [ -n "$unanswered" ]; then
    printf -- '- 動作の確認: 未整備(提案に答えていない: %s)\n' "$(printf '%s' "$unanswered" | sed 's/ /, /g')"
  fi
}

# --- proposed, answer, save, built --------------------------------------------

cmd_proposed() {
  [ "$#" -gt 0 ] || usage_error
  need_names "$@"
  need_clone_dir "nothing was noted"
  note_answers proposed "$@"
}

cmd_answer() {
  [ "$#" -ge 2 ] || usage_error
  # The last argument is the answer.
  given=$#
  for word in "$@"; do
    shift
    given=$((given - 1))
    if [ "$given" -gt 0 ]; then set -- "$@" "$word"; else answer="$word"; fi
  done
  case "$answer" in
    none | chosen) ;;
    *) usage_error "the last word is none or chosen, not \"$answer\"" ;;
  esac
  need_names "$@"
  need_clone_dir "the answer was not noted"
  note_answers "$answer" "$@"
  recorded=" $(read_answers repo | cut -d ' ' -f 1 | tr '\n' ' ')"
  for name in "$@"; do
    case "$recorded" in
      *" $name "*) warn "$ANSWERS_FILE has a line for $name, and that line counts. To change it, edit the file" ;;
    esac
  done
}

cmd_save() {
  [ "$#" -eq 0 ] || usage_error
  need_branch "nothing was saved"
  read_status
  unsaved="$(status_value unsaved)"
  if [ -z "$unsaved" ]; then
    echo "nothing to save"
    return 0
  fi
  read_answers clone | while read -r name answer date; do
    case " $unsaved " in *" $name "*) printf '%s\t%s\t%s\t\t\n' "$name" "$answer" "$date" ;; esac
  done | write_record
  printf 'saved in %s: %s\n' "$ANSWERS_FILE" "$unsaved"
}

cmd_built() {
  [ "$#" -ge 3 ] || usage_error
  built_name="$1"
  need_names "$built_name"
  need_script "$2"
  shift 2
  need_features "$@"
  need_branch "nothing was recorded"
  need_runnable "$script" "$script"

  # The features on record for this name and this script need no new proof.
  features="$(read_answers repo | while read -r name _ _ recorded_script recorded; do
    if [ "$name" = "$built_name" ] && [ "$recorded_script" = "$script" ]; then printf '%s' "$recorded"; fi
  done)"
  digest="$(check_files "$root" "$script" | git hash-object --stdin)"
  unproved=""
  for feature in "$@"; do
    case " $features " in *" $feature "*) continue ;; esac
    has_proof "$script" "$feature" "$digest" || unproved="$unproved $feature"
    features="${features:+$features }$feature"
  done
  if [ -n "$unproved" ]; then
    refuse "no proof for the files of the check as they are now:$unproved. Break the app on purpose, one feature at a time, and run: ./scripts/runtime-check.sh prove $script <feature>"
  fi
  printf '%s\tbuilt\t%s\t%s\t%s\n' "$built_name" "$(today)" "$script" "$features" | write_record
  printf 'recorded in %s: %s, %s, %s\n' "$ANSWERS_FILE" "$built_name" "$script" "$features"
}

# --- proofs -------------------------------------------------------------------

# need_runnable <path> <how to call it> -- refuses unless <path> can be run.
need_runnable() {
  [ -f "$1" ] || refuse "no such check: $2"
  [ -x "$1" ] || refuse "not executable: $2"
}

# check_files <tree> <script> -- the check's files in <tree>, one per line: a
# hash of the contents, and the name. A proof holds a hash of these lines. A
# name that git writes in quotes, because of a quote, a backslash, or a control
# character in it, has "?" for the hash: its file is not read.
check_files() {
  (
    cd "$1"
    {
      printf '%s\n' "$2"
      git -c core.quotePath=false ls-files --cached --others --exclude-standard -- "$CHECK_DIR"
    } | LC_ALL=C sort -u | while IFS= read -r path; do
      case "$path" in
        "$ANSWERS_FILE" | "$CHECK_DIR/README.md") ;;
        '"'*) printf '? %s\n' "$path" ;;
        *) if [ -f "$path" ]; then printf '%s %s\n' "$(git hash-object -- "$path")" "$path"; fi ;;
      esac
    done
  )
}

# has_proof <script> <feature> <digest>
has_proof() {
  [ -f "$clone_dir/runtime-check-proofs" ] || return 1
  awk -F '\t' -v script="$1" -v feature="$2" -v digest="$3" '
    $1 == script && $2 == feature && $3 == digest { found = 1 }
    END { exit !found }
  ' "$clone_dir/runtime-check-proofs"
}

# with_children <pid>... -- these processes and all that they started.
with_children() {
  ps -A -o pid= -o ppid= | awk -v given="$*" '
    BEGIN { n = split(given, pid, " "); for (i = 1; i <= n; i++) within[pid[i]] = 1 }
    { parent[$1] = $2 }
    END {
      do {
        more = 0
        for (p in parent) if (!(p in within) && parent[p] in within) { within[p] = 1; more = 1 }
      } while (more)
      for (p in within) print p
    }
  '
}

# stop_tree <pid> -- asks a check to end, so that it can clean up, and after
# END_LIMIT seconds kills it and what it started. What it started is looked up
# twice, because it can start more when it is asked to end. A process whose
# parent ended before the lookup is not found: nothing says any more who started
# it.
stop_tree() {
  tree_pids="$(with_children "$1")"
  kill -TERM "$1" 2>/dev/null || :
  waited=0
  while kill -0 "$1" 2>/dev/null && [ "$waited" -lt "$END_LIMIT" ]; do
    sleep 1
    waited=$((waited + 1))
  done
  # shellcheck disable=SC2046,SC2086 # lists of process ids
  kill -KILL $(with_children "$1" $tree_pids) 2>/dev/null || :
}

# watch_limit <pid> -- stops the check when it runs longer than PROVE_LIMIT.
watch_limit() {
  ran=0
  while [ "$ran" -lt "$PROVE_LIMIT" ]; do
    sleep 1
    ran=$((ran + 1))
  done
  : > "$tmp_dir/stopped"
  stop_tree "$1"
}

tmp_dir=""
check_pid=""
watch_pid=""
clean_up() {
  if [ -n "$tmp_dir" ]; then rm -rf "$tmp_dir"; fi
}
# The watch is ended with KILL, not TERM: dash loses a TERM that reaches a
# function right after its start in the background, and the wait for the watch
# then lasts until the limit. bash writes a line about a killed process, so
# stderr is closed to it.

# end_on_signal <exit code> -- leaves no check running behind.
end_on_signal() {
  trap '' HUP INT TERM
  {
    if [ -n "$watch_pid" ]; then kill -KILL "$watch_pid" || :; fi
    if [ -n "$check_pid" ]; then
      stop_tree "$check_pid" > /dev/null &
      wait || :
    fi
  } 2>/dev/null
  exit "$1"
}

# run_check <tree> <script> -- runs the check in <tree>. Sets check_rc, and
# writes its output to $tmp_dir/output.
run_check() {
  (cd "$1" && exec "./$2") < /dev/null > "$tmp_dir/output" 2>&1 &
  check_pid=$!
  watch_limit "$check_pid" > /dev/null 2>&1 &
  watch_pid=$!
  check_rc=0
  wait "$check_pid" 2>/dev/null || check_rc=$?
  check_pid=""
  # Once the limit is reached, the watch still has to end what the check left.
  {
    if [ ! -e "$tmp_dir/stopped" ]; then kill -KILL "$watch_pid" || :; fi
    wait "$watch_pid" || :
  } 2>/dev/null
  watch_pid=""
}

# not_proved <reason> -- shows the end of the check's output and refuses.
not_proved() {
  tail -n 20 "$tmp_dir/output" | sed 's/^/  | /' >&2
  refuse "not proved: $1"
}

cmd_prove() {
  tree="$root"
  if [ "${1:-}" = --in ]; then
    [ "$#" -ge 2 ] || usage_error
    copy="$2"
    case "$copy" in /*) ;; *) copy="$start_dir/$copy" ;; esac
    tree="$(cd "$copy" 2>/dev/null && pwd -P)" || usage_error "no such directory: $2"
    if [ "$(git -C "$tree" rev-parse --show-toplevel 2>/dev/null || true)" != "$tree" ]; then
      usage_error "not the top directory of a clone: $2"
    fi
    shift 2
  fi
  [ "$#" -eq 2 ] || usage_error
  need_script "$1"
  need_features "$2"
  feature="$2"
  need_clone_dir "the check was not run"
  need_runnable "$script" "$script"
  need_runnable "$tree/$script" "$script in $tree"
  files="$(check_files "$root" "$script")"
  quoted="$(printf '%s\n' "$files" | sed -n 's/^? //p' | sed 1q)"
  [ -z "$quoted" ] || refuse "cannot tell when this file of the check changes, because of the characters in its name: $quoted. Rename it"
  if [ "$tree" != "$root" ] && [ "$(check_files "$tree" "$script")" != "$files" ]; then
    refuse "the files of the check in $tree differ from those here. Make them the same ($script and $CHECK_DIR/), then run it again"
  fi

  trap clean_up EXIT
  trap 'end_on_signal 129' HUP
  trap 'end_on_signal 130' INT
  trap 'end_on_signal 143' TERM
  tmp_dir="$(mktemp -d "${TMPDIR:-/tmp}/runtime-check.XXXXXX")"
  run_check "$tree" "$script"

  [ ! -e "$tmp_dir/stopped" ] || not_proved "the check ran longer than ${PROVE_LIMIT}s and was stopped. Give it limits of its own"
  case "$check_rc" in
    1) ;;
    0) not_proved "the check passed (exit code 0) although the app should be broken. It does not check $feature, or the app is not broken" ;;
    3) not_proved "the app did not start (exit code 3). Break only $feature" ;;
    4) not_proved "the check cannot run here (exit code 4)" ;;
    *) not_proved "the check ended with exit code $check_rc, not 1" ;;
  esac
  # "<feature>:" of each broken line; a line without that colon stays whole.
  broken="$(sed -n 's/^runtime-check: broken: //p' "$tmp_dir/output" | sed 's/:.*/:/' | LC_ALL=C sort -u)"
  case "$broken" in
    "$feature:") ;;
    '') not_proved "exit code 1, but no line \"runtime-check: broken: $feature: ...\"" ;;
    *) not_proved "the broken lines are not all of the form \"runtime-check: broken: $feature: ...\". Break only $feature, in a smaller way" ;;
  esac
  # A line that is in only one of the two lists is a file that changed.
  changed="$(printf '%s\n%s\n' "$files" "$(check_files "$tree" "$script")" | LC_ALL=C sort | uniq -u |
    cut -d ' ' -f 2- | LC_ALL=C sort -u | tr '\n' ' ' | sed 's/ $//')"
  [ -z "$changed" ] || not_proved "files of the check changed while it ran: $changed. A check writes nothing into $CHECK_DIR/, because a proof counts only while the files there stay the same. Put its output below .harness/state/runtime-check/"
  digest="$(printf '%s\n' "$files" | git hash-object --stdin)"
  if ! has_proof "$script" "$feature" "$digest"; then
    printf '%s\t%s\t%s\t%s\n' "$script" "$feature" "$digest" "$(today)" >> "$clone_dir/runtime-check-proofs" ||
      refuse "cannot write $clone_dir/runtime-check-proofs"
  fi
  grep "^runtime-check: broken: $feature:" "$tmp_dir/output"
  printf 'proved: %s fails when %s is broken\n' "$script" "$feature"
}

# --- check-plan ---------------------------------------------------------------

# plan_lacks_line <plan> -- prints "missing" when the plan's type is feat, or
# not given, and "## Test plan" has no "- Runtime check:" line with text. Text in
# a comment or a code fence does not count.
plan_lacks_line() {
  LC_ALL=C awk '
    # visible(line) -- the line without its comments.
    function visible(line,    out, at) {
      while (1) {
        if (in_comment) {
          at = index(line, "-->")
          if (!at) return out
          line = substr(line, at + 3)
          in_comment = 0
        }
        at = index(line, "<!--")
        if (!at) return out line
        out = out substr(line, 1, at - 1)
        line = substr(line, at + 4)
        in_comment = 1
      }
    }
    { sub(/\r$/, "") }
    !in_comment && /^[ \t]*(```|~~~)/ { in_fence = !in_fence; next }
    in_fence { next }
    { line = visible($0) }
    line ~ /^##[ \t]/ { after_head = 1; in_tests = (line ~ /^##[ \t]+Test plan[ \t]*$/); next }
    !after_head && sub(/^- Type:[ \t]*/, "", line) { type = tolower(line) }
    in_tests && sub(/^[ \t]*[-*][ \t]+Runtime check:[ \t]*/, "", line) && line != "" { found = 1 }
    END { if (!found && (type == "" || type ~ /^feat/)) print "missing" }
  ' "$1"
}

cmd_check_plan() {
  [ "$#" -eq 1 ] || usage_error
  plan="$1"
  case "$plan" in /*) ;; *) plan="$start_dir/$plan" ;; esac
  [ -f "$plan" ] && [ -r "$plan" ] || usage_error "no such plan: $1"
  read_status
  checks="$(status_value checks)"
  [ -n "$checks" ] || return 0
  [ -n "$(plan_lacks_line "$plan")" ] || return 0
  refuse "$1 adds a feature, and this project has a runtime check ($checks). Under \"## Test plan\", write on one line \"- Runtime check: <what to add to the check>\", or \"- Runtime check: none, because <reason>\""
}

# ------------------------------------------------------------------------------

start_dir="$(pwd)"
root="$(git rev-parse --show-toplevel 2>/dev/null || true)"
clone_dir=""
# shellcheck source=ralph-common.sh
. "$(cd "$(dirname "$0")" && pwd)/ralph-common.sh"
if [ -n "$root" ]; then
  cd "$root"
  clone_dir="$(cd "$(git rev-parse --git-common-dir)" && pwd)/ralph"
fi

verb="${1:-}"
[ "$#" -eq 0 ] || shift
case "$verb" in
  status) cmd_status "$@" ;;
  proposed) cmd_proposed "$@" ;;
  answer) cmd_answer "$@" ;;
  built) cmd_built "$@" ;;
  save) cmd_save "$@" ;;
  pr-line) cmd_pr_line "$@" ;;
  check-plan) cmd_check_plan "$@" ;;
  prove) cmd_prove "$@" ;;
  -h | --help) usage ;;
  '') usage_error ;;
  *) usage_error "no such verb: $verb" ;;
esac
