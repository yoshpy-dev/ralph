#!/usr/bin/env bash
# outer-loop.sh — count the mistakes that come back while ralph itself is
# developed, so that one can be moved into a check. No model takes part: bash,
# awk, and jq only.
#
# This script is for the ralph repository and is not shipped to scaffolded
# projects (scripts/check-sync.sh, scripts/check-template-purity.sh).
#
# What is counted, and what one occurrence of a kind is:
#   review   one task (slug), however often its reviews found the kind. Read
#            from the tables with a `Kind` column in docs/reports/ and from
#            finding_kinds in docs/insights/events/ of the working tree this
#            script is in. A fixed finding leaves the table of a self-review
#            report, so a kind that only an event has is shown with the event
#            and the report's "## Fixed findings"
#   failure  one session, however often the command failed in it
#            (record-failure, run by
#            .ralph/local/hooks/PostToolUseFailure.d/50-outer-loop-failure.sh)
#   note     one note (note)
# The counts are made anew from the files every time; no total is saved.
#
# Notes and failures can hold what a person said, so they are written only to
# .harness/state/outer-loop/ (ignored by git) in the root of the main worktree,
# whichever worktree this script is in: a task worktree is removed after its PR.
#   notes.jsonl     {"ts","id","kind","text"}
#   failures.jsonl  {"ts","session","kind","line"}
# A line of these files, an event with finding_kinds, or a row with a Kind that
# cannot be read is skipped, and stderr names it.
#
# Exit codes: 0 done (also when there is nothing to show), 1 it could not be
# done, 2 wrong arguments.
set -euo pipefail

ROOT="$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd -P)"
cd "$ROOT"

# A kind that occurred this many times is one that came back.
REPEAT_MIN=2

usage() {
  cat <<'USAGE'
Usage:
  ./scripts/outer-loop.sh note <kind> '<text>'
      Keep one note: a correction by the user, or a command a hook stopped.
      <kind> is a word of "Finding kinds" in docs/insights/README.md, or one of
      your own in the same form (lowercase words joined by single hyphens, at
      most 40 characters), or a kind of record-failure, such as
      command-not-found-gsed.
  ./scripts/outer-loop.sh record-failure < <payload>
      Keep a failed Bash command when its error has one of four forms. stdin is
      the JSON of a PostToolUseFailure hook. The command itself is not kept.
  ./scripts/outer-loop.sh list [--all]
      Show the kinds that occurred twice or more, with what they rest on.
      --all also shows the kinds that occurred once.
  ./scripts/outer-loop.sh history '<regex>'
      Search the findings of past review reports, whose tables mostly have no
      kind, and count the tasks. <regex> is a jq regex; (?i) ignores case.
  ./scripts/outer-loop.sh notice
      Print one line when a kind occurred twice or more, else nothing.
USAGE
}

die() {
  printf 'outer-loop.sh: %s\n' "$1" >&2
  exit "${2:-1}"
}

require_jq() {
  command -v jq >/dev/null 2>&1 || die "jq is required"
}

utc_now() {
  date -u '+%Y-%m-%dT%H:%M:%SZ'
}

# new_id — the time and four random bytes, so that two sessions that write in
# the same second get different ids.
new_id() {
  printf '%s-%s\n' "$(date -u '+%Y%m%dT%H%M%SZ')" \
    "$(od -An -N4 -tx1 /dev/urandom | tr -d ' \n')"
}

# ─── Where the records are ───────────────────────────────────────────────────

# main_worktree — print the root of the main worktree, by the rule of
# internal/gitroot (MainWorktree). Fails when there is none to name.
main_worktree() {
  local dirs common root
  dirs="$(git rev-parse --path-format=absolute --git-dir --git-common-dir 2>/dev/null)" || return 1
  common="${dirs#*$'\n'}"
  if [ "${dirs%%$'\n'*}" = "$common" ]; then
    git rev-parse --show-toplevel
    return
  fi
  # The first record, up to the first blank line, is the main worktree's.
  root="$(git worktree list --porcelain | awk '
    $0 == "" { done = 1 }
    done { next }
    /^worktree / { path = substr($0, 10) }
    $0 == "bare" { bare = 1 }
    END { if (!bare) print path }')"
  # With a separated git directory git names that directory, not a worktree.
  [ -d "$root" ] && [ "$root" != "$common" ] || return 1
  printf '%s\n' "$root"
}

# state_dir — print the directory of the records. Outside git, and with a bare
# main repository, it is under the directory above this script.
state_dir() {
  local main
  main="$(main_worktree)" || main="$ROOT"
  printf '%s\n' "$main/.harness/state/outer-loop"
}

# append_lines <file> <lines> — append whole lines. When an earlier write ended
# in the middle of a line, close that line first, so that only it is lost.
append_lines() {
  local file="$1" lines="$2"
  mkdir -p "$(dirname -- "$file")"
  if [ -s "$file" ] && [ -n "$(tail -c 1 "$file")" ]; then
    lines=$'\n'"$lines"
  fi
  printf '%s\n' "$lines" >>"$file"
}

# ─── note ────────────────────────────────────────────────────────────────────

# is_kind <word> — the form that scripts/insights-append.sh --kind takes, or a
# kind of record-failure, which ends with the name of a command.
is_kind() {
  local LC_ALL=C
  if [[ "$1" =~ ^[a-z]+(-[a-z]+)*$ ]]; then
    [ "${#1}" -le 40 ]
    return
  fi
  [[ "$1" =~ ^(command-not-found|bad-option)-[A-Za-z0-9][A-Za-z0-9._+-]{0,31}$ ]]
}

cmd_note() {
  local kind text file record
  [ "$#" -eq 2 ] || die "note takes a kind and a text (see --help)" 2
  kind="$1"
  text="$2"
  is_kind "$kind" || die "not a kind: '$kind' (see --help)" 2
  [[ "$text" =~ [^[:space:]] ]] || die "the text of the note is empty" 2
  require_jq
  file="$(state_dir)/notes.jsonl"
  # shellcheck disable=SC2016  # $ts and the others are jq variables
  record="$(jq -cn --arg ts "$(utc_now)" --arg id "$(new_id)" \
    --arg kind "$kind" --arg text "$text" '{ts: $ts, id: $id, kind: $kind, text: $text}')"
  append_lines "$file" "$record"
  printf 'メモを残しました(%s): %s\n' "$kind" "$file"
}

# ─── record-failure ──────────────────────────────────────────────────────────

# Only failures that a check or the environment can prevent are kept, one
# record for each kind in the error. Each form is anchored to the start of the
# line, as a shell or a command prints it, so that the same words in the output
# of a test or a search do not count. A name that is not a plain command name
# of at most 32 characters is left out.
#
# The record has the line that matched, cut at 160 characters, and not the
# command: a command can hold a secret.
# shellcheck disable=SC2016  # $ts and $line are jq variables
FAILURE_FILTER='
  def name: sub("^.*/"; "") | select(test("^[A-Za-z0-9][A-Za-z0-9._+-]{0,31}$"));
  # The command of "<command>: illegal option -- x". The parts between the name
  # and the message, as in "bash: line 1: read: -x: invalid option", are not it.
  def option_command:
    split(": ") | map(select(test("^(-.*|line [0-9]+|error)$") | not)) | last // "";
  def failure_kind:
    ( capture("^[^ ]+: command not found: (?<name>[^ ]+)$")
      // capture("^([^ ]+: (line [0-9]+: )?)?(?<name>[^ :]+): command not found$")
      | .name | name | "command-not-found-" + . )
    // ( capture("^(?<who>[^ ]+(: (line [0-9]+|[^ ]+))*): (illegal|invalid|unrecognized) option\\b")
      | .who | option_command | name | "bad-option-" + . )
    // ( select(test("^[^ ]+: no matches found: ")) | "shell-no-match" )
    // ( select(test("^[^ ]+: (-c: )?(line [0-9]+: )?(syntax error near unexpected token|parse error near) "))
      | "shell-syntax-error" )
    // empty;
  select(type == "object" and .tool_name == "Bash" and (.error | type) == "string")
  | (.session_id | if type == "string" and . != "" then . else "unknown" end) as $session
  | [ .error | split("\n")[] | rtrimstr("\r") | . as $line
      | failure_kind | {ts: $ts, session: $session, kind: ., line: $line[0:160]} ]
  | unique_by(.kind)[]'

cmd_record_failure() {
  local records
  [ "$#" -eq 0 ] || die "record-failure takes no argument" 2
  require_jq
  records="$(jq -c --arg ts "$(utc_now)" "$FAILURE_FILTER")" ||
    die "stdin is not the JSON of a PostToolUseFailure hook"
  [ -n "$records" ] || return 0
  append_lines "$(state_dir)/failures.jsonl" "$records"
}

# ─── Reading the review reports ──────────────────────────────────────────────

# Reads the tables of the reports named as arguments and prints one line for
# each row, with tabs between the fields (where is <file>:<line>):
#   mode=kinds     row <where> <slug> <kind> <finding>   tables with a Kind
#                  fixed <where> <slug>                  "## Fixed findings"
#   mode=findings  row <where> <slug> - <finding>        tables with a finding
# A table starts with a header and a line of dashes and ends at the first line
# that is no row. Text in a code fence or an HTML comment is not read. \| is a |
# inside a cell.
# shellcheck disable=SC2016  # an awk program
REPORT_AWK='
  function trim(s) { gsub(/^ +| +$/, "", s); return s }
  function kind_of(s) { gsub(/`/, "", s); return tolower(trim(s)) }
  # The slug of a report, by the names that /self-review, /cross-review, and
  # the reviewer seat of a feature org give it.
  function slug_of(path,    name, org) {
    name = path
    sub(/^.*\//, "", name)
    sub(/\.md$/, "", name)
    org = ""
    if (sub(/^review-xreview-/, "", name)) org = "xreview"
    else if (sub(/^review-/, "", name)) org = "review"
    else if (!sub(/^self-review-/, "", name)) sub(/^cross-review-triage-/, "", name)
    sub(/^[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]-/, "", name)
    if (org == "xreview") sub(/-c[0-9]+$/, "", name)
    if (org == "review") sub(/-reviewer(-?[0-9]+)?$/, "", name)
    return name
  }
  # Splits a row into cell[1..n]; returns n.
  function cells(line,    n, i) {
    gsub(/\\\|/, "\001", line)
    gsub(/\t/, " ", line)
    sub(/^ *\|/, "", line)
    sub(/\| *$/, "", line)
    n = split(line, cell, "|")
    for (i = 1; i <= n; i++) gsub(/\001/, "|", cell[i])
    return n
  }
  # Finds the columns of the table whose header is the line before.
  function read_header(line,    n, i, name) {
    kind_col = text_col = 0
    n = cells(line)
    for (i = 1; i <= n; i++) {
      name = tolower(trim(cell[i]))
      if (name == "kind") kind_col = i
      if (!text_col && name ~ /finding|所見|指摘/) text_col = i
    }
    if (!text_col && kind_col) text_col = kind_col + 1
  }
  FNR == 1 { slug = slug_of(FILENAME); header = ""; in_table = fence = comment = 0 }
  /^ *(```|~~~)/ { fence = !fence; header = ""; in_table = 0; next }
  fence { next }
  comment { if (/-->/) comment = 0; next }
  /^ *<!--/ { if (!/-->/) comment = 1; header = ""; in_table = 0; next }
  /^ *\|/ {
    if (in_table) {
      n = cells($0)
      text = trim(cell[text_col])
      if (mode == "findings") { if (text_col && text != "") print "row\t" FILENAME ":" FNR "\t" slug "\t-\t" text }
      else if (kind_col) print "row\t" FILENAME ":" FNR "\t" slug "\t" kind_of(cell[kind_col]) "\t" text
    } else if (header != "" && /^[ |:-]+$/) {
      read_header(header)
      in_table = 1
    } else header = $0
    next
  }
  { header = ""; in_table = 0 }
  mode == "kinds" && /^## Fixed findings *$/ { print "fixed\t" FILENAME ":" FNR "\t" slug }'

# tagged_reviews — the rows with a kind, and the events with finding_kinds as
# "event <where> <json>". awk reads only the reports that have the word Kind:
# there are hundreds without one, and a session start waits for this.
tagged_reviews() {
  local file
  local reports=() events=() with_kind=()
  shopt -s nullglob
  reports=(docs/reports/self-review-*.md docs/reports/cross-review-triage-*.md docs/reports/review-*.md)
  events=(docs/insights/events/*.jsonl)
  shopt -u nullglob
  if [ "${#reports[@]}" -gt 0 ]; then
    while IFS= read -r file; do
      with_kind+=("$file")
    done < <(LC_ALL=C grep -lF Kind "${reports[@]}")
  fi
  if [ "${#with_kind[@]}" -gt 0 ]; then
    LC_ALL=C awk -v mode=kinds "$REPORT_AWK" "${with_kind[@]}" || return 1
  fi
  if [ "${#events[@]}" -gt 0 ]; then
    { LC_ALL=C grep -Hn '"finding_kinds"' "${events[@]}" || [ "$?" -eq 1 ]; } |
      LC_ALL=C sed -E $'s/^([^:]*:[0-9]+):/event\t\\1\t/'
  fi
}

# tagged_records — the notes and the failures as "note|failure <where> <json>".
tagged_records() {
  local dir name
  dir="$(state_dir)"
  for name in note failure; do
    [ -f "$dir/${name}s.jsonl" ] || continue
    LC_ALL=C awk -v tag="$name" 'NF { print tag "\t" tag "s.jsonl:" FNR "\t" $0 }' "$dir/${name}s.jsonl" || return 1
  done
}

# ─── Counting ────────────────────────────────────────────────────────────────

# shellcheck disable=SC2016  # jq definitions
JQ_DEFS='
  def one_line: gsub("[[:cntrl:][:space:]]+"; " ") | sub("^ "; "") | sub(" $"; "");
  def clip: one_line | if length > 300 then .[0:300] + "…" else . end;'

# From the tagged lines, one JSON object:
#   kinds    [{kind, count, by: {review, failure, note}, evidence: [{source,
#            unit, where, text}]}], the most frequent first
#   skipped  [<where>] of the lines that could not be read
# shellcheck disable=SC2016  # a jq program
COUNT_FILTER='
  def word: type == "string" and test("^[A-Za-z0-9][A-Za-z0-9._+-]*$");
  def filled: type == "string" and . != "";
  def readable($tag):
    type == "object"
    and if $tag == "event" then
          (.slug | filled) and (.finding_kinds | type == "object"
            and all(to_entries[]; (.key | word) and (.value | type == "number" and . >= 1)))
        elif $tag == "note" then (.ts | filled) and (.id | filled) and (.kind | word) and (.text | filled)
        else (.ts | filled) and (.session | filled) and (.kind | word) and (.line | filled) end;
  [inputs | split("\t")] as $lines
  | [$lines[] | select(.[0] == "row" and (.[3] | word))
      | {kind: .[3], source: "review", unit: .[2], where: .[1], text: .[4]}] as $rows
  | [$lines[] | select(.[0] == "fixed") | {slug: .[2], where: .[1]}] as $fixed
  | [$lines[] | select(.[0] == "event" or .[0] == "note" or .[0] == "failure") | .[0] as $tag
      | {tag: $tag, where: .[1], value: (.[2:] | join("\t") | fromjson? // null)}
      | .ok = (.value | readable($tag))] as $records
  | [$records[] | select(.ok and .tag == "event") | .where as $where | .value.slug as $slug
      | .value.finding_kinds | to_entries[] | .key as $kind
      | select(any($rows[]; .unit == $slug and .kind == $kind) | not)
      | {kind: $kind, source: "review", unit: $slug, where: $where,
         text: (["指摘 \(.value) 件。今の表にはない"]
           + [$fixed[] | select(.slug == $slug) | "直した指摘の記録は \(.where)"] | join("。"))}] as $events
  | [$records[] | select(.ok and .tag == "note") | .value
      | {kind, source: "note", unit: .id, where: .ts, text}] as $notes
  | ([$records[] | select(.ok and .tag == "failure") | .value
      | {kind, source: "failure", unit: .session, where: .ts, text: .line}]
      | group_by([.kind, .unit, .text]) | map(.[0])) as $failures
  | {kinds: ($rows + $events + $failures + $notes | group_by(.kind)
      | map(. as $all | {kind: .[0].kind,
          by: (["review", "failure", "note"] | map(. as $source
            | {key: ., value: ([$all[] | select(.source == $source) | .unit] | unique | length)}) | from_entries),
          evidence: map(.text |= clip)}
        | .count = (.by | add))
      | sort_by(-.count, .kind)),
     skipped: ([$lines[] | select(.[0] == "row" and (.[3] | (word or test("^-*$")) | not)) | .[1]]
       + [$records[] | select(.ok | not) | .where])}'

# count_kinds — print the object of COUNT_FILTER, and name on stderr the lines
# it skipped.
count_kinds() {
  local counts
  counts="$({ tagged_reviews && tagged_records; } | jq -cRn "$JQ_DEFS $COUNT_FILTER")" || return 1
  jq -r '.skipped[] | "outer-loop.sh: skipped a line that cannot be read: \(.)"' <<<"$counts" >&2
  printf '%s\n' "$counts"
}

cmd_list() {
  local counts min="$REPEAT_MIN"
  case "$*" in
    '') ;;
    --all) min=1 ;;
    *) die "list takes only --all" 2 ;;
  esac
  require_jq
  counts="$(count_kinds)"
  # shellcheck disable=SC2016  # $min and the others are jq variables
  jq -r --argjson min "$min" '
    {review: "レビュー", failure: "失敗", note: "メモ"} as $titles
    | [.kinds[] | select(.count >= $min)] as $shown
    | ((.kinds | length) - ($shown | length)) as $hidden
    | ($shown[]
        | "\(.kind)  \(.count) 回(\(.by | to_entries | map(select(.value > 0) | "\($titles[.key]) \(.value)") | join("、")))",
          (.evidence[] | "  \($titles[.source])  \(if .source == "note" then "" else .unit + "  " end)\(.where)  \(.text)"),
          ""),
      if $hidden > 0 then "1 回だけの種類が \($hidden) つあります(--all で出ます)"
      elif ($shown | length) == 0 then "種類の付いた記録はまだありません"
      else empty end' <<<"$counts"
}

cmd_notice() {
  local counts
  [ "$#" -eq 0 ] || die "notice takes no argument" 2
  require_jq
  counts="$(count_kinds)"
  # shellcheck disable=SC2016  # $min and $kinds are jq variables
  jq -r --argjson min "$REPEAT_MIN" '
    [.kinds[] | select(.count >= $min)] as $kinds
    | ($kinds | length) as $n
    | select($n > 0)
    | ($kinds[0:3] | map("\(.kind) \(.count)") | join("、")) as $names
    | "\($min) 回以上出た指摘の種類が \($n) つあります(\($names)\(if $n > 3 then " など" else "" end))。内容を見るには /outer-loop"' <<<"$counts"
}

# ─── history ─────────────────────────────────────────────────────────────────

cmd_history() {
  local rows=""
  local reports=()
  [ "$#" -eq 1 ] && [ -n "$1" ] || die "history takes one regex" 2
  require_jq
  jq -n --arg re "$1" '"" | test($re)' >/dev/null 2>&1 || die "not a regex: '$1'" 2
  shopt -s nullglob
  # A cross-review report is left out: it also lists the findings that were
  # dismissed as no mistake.
  reports=(docs/reports/self-review-*.md docs/reports/review-[0-9]*.md)
  shopt -u nullglob
  if [ "${#reports[@]}" -gt 0 ]; then
    rows="$(LC_ALL=C awk -v mode=findings "$REPORT_AWK" "${reports[@]}")"
  fi
  # shellcheck disable=SC2016  # $re and the others are jq variables
  jq -rRn --arg re "$1" "$JQ_DEFS"'
    [inputs | split("\t") | select(length == 5) | {where: .[1], slug: .[2], text: .[4]}] as $all
    | [$all[] | select(.text | test($re))] as $hits
    | "\($hits | map(.slug) | unique | length) の仕事で、\($hits | length) 件の指摘が当たりました(調べた指摘 \($all | length) 件)",
      ($hits[] | "  \(.slug)  \(.where)  \(.text | clip)")' <<<"$rows"
}

# ─── Dispatch ────────────────────────────────────────────────────────────────

if [ "$#" -eq 0 ]; then
  usage >&2
  exit 2
fi
command="$1"
shift
case "$command" in
  note) cmd_note "$@" ;;
  record-failure) cmd_record_failure "$@" ;;
  list) cmd_list "$@" ;;
  history) cmd_history "$@" ;;
  notice) cmd_notice "$@" ;;
  -h | --help | help) usage ;;
  *) die "unknown command: '$command' (see --help)" 2 ;;
esac
