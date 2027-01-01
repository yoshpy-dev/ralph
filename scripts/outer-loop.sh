#!/usr/bin/env bash
# outer-loop.sh — count the mistakes that come back while ralph itself is
# developed, and keep the proposals to move one into a check. No model takes
# part (bash, awk, and jq only), except in compare, whose code is in
# evals/compare.sh.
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
# An occurrence is handled once a proposal for its kind is accepted or declined,
# or its kind is put off (later), and then no longer counts. The record of that
# names the occurrences (the slugs, sessions, and note ids) and not their
# number, because worktrees differ in the reports they have.
#
# Notes, failures, and proposals can hold what a person said, so they are
# written only to .harness/state/outer-loop/ (ignored by git) in the root of the
# main worktree, whichever worktree this script is in: a task worktree is
# removed after its PR. The results of compare go there too.
#   comparisons/<id>/  result.json, and the files of `claude plugin eval`
#   notes.jsonl      {"ts","id","kind","text"}
#   failures.jsonl   {"ts","session","kind","line"}
#   proposals.jsonl  what happened, in order; the state of a proposal follows
#                    from it, and only its first decision counts:
#     {"ts","event":"proposed","id","kind","stage","target","change","reason",
#      "comparison"}                 comparison only for the stage remove
#     {"ts","event":"accepted"|"declined","id","kind","reason","handled"}
#     {"ts","event":"later","kind","handled"}
#                    handled is [{"source","unit"}]
# proposals.jsonl is written under a lock (proposals.lock). A line of these
# files, an event with finding_kinds, or a row with a Kind that cannot be read
# is skipped, and stderr names it: a proposal whose acceptance was cut off in
# the middle is not accepted.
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
      the JSON of a PostToolUseFailure hook. The command itself is not kept, and
      neither are what follows a =, the user part of a URL, and the word at a
      syntax error. A failure whose command name has 16 or more characters, with
      both letters and digits, is not kept at all: the name can be a secret.
  ./scripts/outer-loop.sh list [--all]
      Show the kinds that occurred twice or more and are not handled yet, with
      what they rest on. --all shows every kind, the handled ones too.
  ./scripts/outer-loop.sh history '<regex>'
      Search the findings of past review reports, whose tables mostly have no
      kind, and count the tasks. <regex> is a jq regex; (?i) ignores case.
  ./scripts/outer-loop.sh notice
      Print one line when list has a kind to show, else nothing.

  ./scripts/outer-loop.sh propose --kind <kind> --stage <stage> \
      --target <target> --change <what to do> --reason <why this stage> \
      [--comparison <file>]
      Keep a proposal, and print its number. <stage> is one of type, lint, test,
      script, hook, text, and remove. <target> is the file to change; for the
      stage remove it is the passage to remove, word for word. Refused when a
      proposal with the same kind, stage, and target was declined or is still
      open.
      remove needs the --comparison of that passage, with the verdict
      no-difference, and is refused for a passage that matches
      docs/outer-loop/protected-rules.tsv. The file is the result.json of
      compare, one JSON object, of which these fields are read:
        {"ts": "<UTC time>", "file": "<the file that has the passage>",
         "text": "<the passage>",
         "verdict": "difference|no-difference|worse|undecided",
         "with": [<score of each run with the passage, 0 to 1>],
         "without": [<score of each run without it>]}
  ./scripts/outer-loop.sh proposals
      Show every proposal with its state and its reasons.
  ./scripts/outer-loop.sh accept <number> '<on what ground>'
  ./scripts/outer-loop.sh decline <number> '<why>'
      Record what the user decided about an open proposal. Run it only after the
      user's answer: this script cannot tell who decided.
  ./scripts/outer-loop.sh later <kind>
      Put a kind off: what occurred so far no longer counts.
  ./scripts/outer-loop.sh status <number>
      Exit 0 when the proposal is accepted, else 1. Run it before the change.

  ./scripts/outer-loop.sh compare <material> [--approved-runs <n>] \
      [--runs <n>] [--max-runs <n>] [--model <model>] [--judge-model <model>] \
      [--max-cost-usd <usd>]
      Have a model do the tasks of a material, such as evals/edge-case-rule,
      with and without its passage, and compare the scores. This uses tokens of
      your account: it starts only when --approved-runs is the number of runs
      (cases x --runs x 2), and else prints that number. Ask the user first.
      Defaults: --runs 3, --max-runs 18, --model opus, --judge-model sonnet,
      --max-cost-usd 5. evals/compare.sh says what a material is.
      The verdict goes by the mean scores: difference (the passage adds 0.3 or
      more), worse (it takes 0.3 or more), no-difference, or undecided (a run
      failed, or both are at 0.2 or less).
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
# record for each kind in the error. A line counts only when it starts as a
# shell starts its messages (zsh:, /bin/bash:, (eval):3:, or ./x.sh: line 3:)
# or, for a wrong option, with the name of the command. So the same words in the
# output of a test, in what a search found, or in these records do not count.
#
# A name that is not a plain command name of at most 32 characters is left out.
# So is one of 16 or more with both letters and digits: a space too many in
# "KEY= value command" puts a secret in the place of the command.
#
# The record has the line that matched and not the command: a command can hold a
# secret. The line can too (zsh prints a whole URL as "no matches found"), so
# the rest of it after the first = is left out, and so are the user part of a
# URL and the word at a syntax error. Then it is cut at 160 characters.
# shellcheck disable=SC2016  # $ts and $line are jq variables
FAILURE_FILTER='
  def hide_values: sub("://.*@"; "://…@") | sub("=.+"; "=…")
    | sub("(?<what>(syntax|parse) error near) .+"; "\(.what) …");
  def name: sub("^.*/"; "") | select(test("^[A-Za-z0-9][A-Za-z0-9._+-]{0,31}$"))
    | select(length < 16 or (test("[A-Za-z]") and test("[0-9]") | not));
  # What a shell says after the start of the line.
  def said:
    capture("^(((/[^ :]*/)?-?(ba|z|k|da)?sh|\\(eval\\))(:[0-9]+)?(: line [0-9]+)?|[^ :]+: line [0-9]+): (?<said>.+)$")
    | .said;
  def failure_kind:
    ( said
      | ( capture("^command not found: (?<name>[^ ]+)$") // capture("^(?<name>[^ :]+): command not found$")
          | .name | name | "command-not-found-" + . )
        // ( select(startswith("no matches found: ")) | "shell-no-match" )
        // ( select(test("^((-c|eval): line [0-9]+: )?(syntax error near unexpected token|parse error near) "))
          | "shell-syntax-error" ) )
    // ( capture("^(?<name>[^ :]+): (illegal|invalid|unrecognized) option\\b")
      | .name | name | select(. != "error") | "bad-option-" + . )
    // empty;
  select(type == "object" and .tool_name == "Bash" and (.error | type) == "string")
  | (.session_id | if type == "string" and . != "" then . else "unknown" end) as $session
  | [ .error | split("\n")[] | rtrimstr("\r") | . as $line
      | failure_kind | {ts: $ts, session: $session, kind: ., line: ($line | hide_values)[0:160]} ]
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
  # the reviewer seat of a feature org give it. The seat puts the number of a
  # later review before the date or after its own name.
  function slug_of(path,    name, org) {
    name = path
    sub(/^.*\//, "", name)
    sub(/\.md$/, "", name)
    org = ""
    if (sub(/^review-xreview-/, "", name)) org = "xreview"
    else if (sub(/^review-/, "", name)) org = "review"
    else if (!sub(/^self-review-/, "", name)) sub(/^cross-review-triage-/, "", name)
    sub(/^([0-9]+-)?[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]-/, "", name)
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
# "event <where> <json>". awk reads only the reports that have the word kind:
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
    done < <(LC_ALL=C grep -liF kind "${reports[@]}")
  fi
  if [ "${#with_kind[@]}" -gt 0 ]; then
    LC_ALL=C awk -v mode=kinds "$REPORT_AWK" "${with_kind[@]}" || return 1
  fi
  if [ "${#events[@]}" -gt 0 ]; then
    { LC_ALL=C grep -Hn '"finding_kinds"' "${events[@]}" || [ "$?" -eq 1 ]; } |
      LC_ALL=C sed -E $'s/^([^:]*:[0-9]+):/event\t\\1\t/'
  fi
}

# tagged_records <name>... — the lines of <name>s.jsonl, for the names note,
# failure, and proposal, as "<name> <where> <json>".
tagged_records() {
  local dir name
  dir="$(state_dir)"
  for name in "$@"; do
    [ -f "$dir/${name}s.jsonl" ] || continue
    LC_ALL=C awk -v tag="$name" 'NF { print tag "\t" tag "s.jsonl:" FNR "\t" $0 }' "$dir/${name}s.jsonl" || return 1
  done
}

# ─── Counting ────────────────────────────────────────────────────────────────

# record turns the fields of a tagged line that ends with JSON into {tag, where,
# value, ok}; ok is false when the value cannot be read.
# shellcheck disable=SC2016  # jq definitions
JQ_DEFS='
  def one_line: gsub("[[:cntrl:][:space:]]+"; " ") | sub("^ "; "") | sub(" $"; "");
  def clip: one_line | if length > 300 then .[0:300] + "…" else . end;
  def word: type == "string" and test("^[A-Za-z0-9][A-Za-z0-9._+-]*$");
  def filled: type == "string" and . != "";
  def units: type == "array" and all(.[]; type == "object" and (.source | filled) and (.unit | filled));
  def readable($tag):
    type == "object"
    and if $tag == "event" then
          (.slug | filled) and (.finding_kinds | type == "object"
            and all(to_entries[]; (.key | word) and (.value | type == "number" and . >= 1)))
        elif $tag == "note" then (.ts | filled) and (.id | filled) and (.kind | word) and (.text | filled)
        elif $tag == "failure" then
          (.ts | filled) and (.session | filled) and (.kind | word) and (.line | filled)
        else
          (.ts | filled) and (.kind | word)
          and if .event == "proposed" then all(.id, .stage, .target, .change, .reason; filled)
              elif .event == "accepted" or .event == "declined" then
                (.id | filled) and (.reason | filled) and (.handled | units)
              else .event == "later" and (.handled | units) end
        end;
  def record:
    .[0] as $tag
    | {tag: $tag, where: .[1], value: (.[2:] | join("\t") | fromjson? // null)}
    | .ok = (.value | readable($tag));'

# From the tagged lines, one JSON object:
#   kinds    [{kind, count, by: {review, failure, note}, done, evidence:
#            [{source, unit, where, text, handled}]}], the most frequent first.
#            count and by are of what is not handled, and done is the number of
#            the handled occurrences
#   skipped  [<where>] of the lines that could not be read
# shellcheck disable=SC2016  # a jq program
COUNT_FILTER='
  def occurrences: map({source, unit}) | unique | length;
  [inputs | split("\t")] as $lines
  | [$lines[] | select(.[0] == "row" and (.[3] | word))
      | {kind: .[3], source: "review", unit: .[2], where: .[1], text: .[4]}] as $rows
  | [$lines[] | select(.[0] == "fixed") | {slug: .[2], where: .[1]}] as $fixed
  | [$lines[] | select(.[0] != "row" and .[0] != "fixed") | record] as $records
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
  | (reduce ($records[] | select(.ok and .tag == "proposal") | .value | select(.handled)) as $one
      ({}; .[$one.kind] += $one.handled)) as $handled
  | {kinds: ($rows + $events + $failures + $notes
      | map(. as $one | .text |= clip
          | .handled = any($handled[$one.kind] // [] | .[]; .source == $one.source and .unit == $one.unit))
      | group_by(.kind)
      | map(map(select(.handled | not)) as $new | {kind: .[0].kind,
          by: (["review", "failure", "note"] | map(. as $source
            | {key: ., value: ($new | map(select(.source == $source)) | occurrences)}) | from_entries),
          done: (map(select(.handled)) | occurrences),
          evidence: .}
        | .count = (.by | add))
      | sort_by(-.count, .kind)),
     skipped: ([$lines[] | select(.[0] == "row" and (.[3] | (word or test("^-*$")) | not)) | .[1]]
       + [$records[] | select(.ok | not) | .where])}'

# print_skipped — name on stderr the lines that an object of COUNT_FILTER or
# PROPOSALS_FILTER, on stdin, says were skipped.
print_skipped() {
  jq -r '.skipped[] | "outer-loop.sh: skipped a line that cannot be read: \(.)"' >&2
}

# count_kinds — print the object of COUNT_FILTER, and name the skipped lines.
count_kinds() {
  local counts
  counts="$({ tagged_reviews && tagged_records note failure proposal; } |
    jq -cRn "$JQ_DEFS $COUNT_FILTER")" || return 1
  print_skipped <<<"$counts"
  printf '%s\n' "$counts"
}

cmd_list() {
  local counts min="$REPEAT_MIN"
  case "$*" in
    '') ;;
    --all) min=0 ;;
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
        | (.by | to_entries | map(select(.value > 0) | "\($titles[.key]) \(.value)") | join("、")) as $by
        | "\(.kind)  \(.count) 回\(if .count > 0 then "(\($by))" else "" end)\(if .done > 0 then "、対応済み \(.done) 回" else "" end)",
          (.evidence[] | select($min == 0 or (.handled | not))
            | "  \($titles[.source])\(if .handled then "(対応済み)" else "" end)  \(if .source == "note" then "" else .unit + "  " end)\(.where)  \(.text)"),
          ""),
      if $hidden > 0 then "1 回だけか、対応済みの種類が \($hidden) つあります(--all で出ます)"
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

# ─── The lock of the proposals ───────────────────────────────────────────────

# proposals.lock is a directory that holds the pid of its owner. The pid file is
# made only when there is none, so whoever makes it has the lock.
LOCK_DIR=""
HAVE_LOCK=0

lock_owner() {
  cat "$LOCK_DIR/pid" 2>/dev/null || :
}

claim_lock() {
  (set -C && printf '%s\n' "$$" >"$LOCK_DIR/pid") 2>/dev/null && HAVE_LOCK=1
}

# is_running <pid> — kill -0 also fails for a process that it may not signal, as
# one outside the sandbox that this script runs in. Only the message tells.
is_running() {
  local error
  error="$(LC_ALL=C kill -0 "$1" 2>&1)" || [[ "$error" != *"No such process"* ]]
}

# take_over_lock <owner> — take the lock of an owner that is gone. Of several
# waiting processes, only the one that makes the takeover directory goes on, and
# it reads the pid again: another may have taken the lock over since.
take_over_lock() {
  mkdir "$LOCK_DIR/takeover" 2>/dev/null || return 1
  if [ "$(lock_owner)" = "$1" ]; then
    [ -z "$1" ] || rm -f "${LOCK_DIR:?}/pid"
    claim_lock || :
  fi
  rmdir "$LOCK_DIR/takeover" 2>/dev/null || :
  [ "$HAVE_LOCK" -eq 1 ]
}

# take_lock — take the lock, or wait for it. An owner counts as gone only when
# the same pid is read twice: one that ends in between has released the lock. A
# lock with no pid is about to get one, unless it stays like that. A lock that
# could not be made and is not there either was just released, unless that goes
# on: then this process may not write there.
take_lock() {
  local owner seen="" same=0 tries=0 missing=0
  LOCK_DIR="$(state_dir)/proposals.lock"
  mkdir -p "$(dirname -- "$LOCK_DIR")"
  trap release_lock EXIT
  trap 'exit 1' HUP INT TERM
  while ! { mkdir "$LOCK_DIR" 2>/dev/null && claim_lock; }; do
    if [ -d "$LOCK_DIR" ]; then missing=0; else missing=$((missing + 1)); fi
    [ "$missing" -lt 10 ] ||
      die "$LOCK_DIR cannot be made, so nothing was kept. Can this process write to its directory?"
    owner="$(lock_owner)"
    if [[ "$owner" =~ ^[1-9][0-9]*$ ]] && is_running "$owner"; then
      same=0
    elif [ "$owner" = "$seen" ]; then
      same=$((same + 1))
    else
      seen="$owner"
      same=1
    fi
    if [ "$same" -ge 20 ] || { [ -n "$owner" ] && [ "$same" -ge 2 ]; }; then
      if take_over_lock "$owner"; then return 0; fi
    fi
    tries=$((tries + 1))
    [ "$tries" -lt 300 ] ||
      die "waited too long for $LOCK_DIR (pid ${owner:-unknown}). If that process is not this script, remove the directory"
    sleep 0.1
  done
}

# release_lock — rename the lock away first, so that no other process sees it
# without a pid.
release_lock() {
  [ "$HAVE_LOCK" -eq 1 ] || return 0
  HAVE_LOCK=0
  mv "$LOCK_DIR" "$LOCK_DIR.$$" && rm -rf "${LOCK_DIR:?}.$$"
}

# ─── Proposals ───────────────────────────────────────────────────────────────

PROTECTED_RULES=docs/outer-loop/protected-rules.tsv

# From the tagged lines of proposals.jsonl, one JSON object:
#   proposals  [the proposed line + {state: open|accepted|declined, decision}]
#   skipped    [<where>] of the lines that could not be read
# shellcheck disable=SC2016  # a jq program
PROPOSALS_FILTER='
  [inputs | split("\t") | record] as $records
  | [$records[] | select(.ok) | .value] as $lines
  | {proposals: [$lines[] | select(.event == "proposed") | . as $one
       | ([$lines[] | select((.event == "accepted" or .event == "declined") and .id == $one.id)][0]
           // {event: "open"}) as $decision
       | . + {state: $decision.event, decision: $decision}],
     skipped: [$records[] | select(.ok | not) | .where]}'

# shellcheck disable=SC2016  # jq definitions
SHOW_DEFS='
  def average: add / length * 100 | round / 100;
  def show:
    "\(.id)  \({open: "未決定", accepted: "承認済み", declined: "却下"}[.state])  \(.kind)  \(.stage)  \(.target)",
    "  内容: \(.change | one_line)",
    "  理由: \(.reason | one_line)",
    (.comparison | select(. != null)
      | "  比較: \(.file)、有り \(.with | average)、無し \(.without | average)(\(.ts))"),
    (.decision | select(.event != "open") | "  決定: \(.reason | one_line)(\(.ts))");'

read_proposals() {
  tagged_records proposal | jq -cRn "$JQ_DEFS $PROPOSALS_FILTER"
}

# one_line <text> — the text with its line breaks and runs of spaces made one
# space, which is how targets and passages are kept and compared.
one_line() {
  jq -rn --arg text "$1" "$JQ_DEFS"'$text | one_line'
}

append_proposal_line() {
  append_lines "$(state_dir)/proposals.jsonl" "$1"
}

# protected_by <passage> — print why the passage must not be removed, when it
# matches a line of PROTECTED_RULES, else nothing. Stops when that file cannot be
# read. A line break inside a Japanese sentence becomes a space in the middle of a
# word, so the passage is also read without the spaces between Japanese characters.
protected_by() {
  local hits
  [ -r "$PROTECTED_RULES" ] || die "$PROTECTED_RULES cannot be read, so no removal can be proposed"
  # shellcheck disable=SC2016  # $passage and the others are jq variables
  hits="$(jq -rRn --arg passage "$1" "$JQ_DEFS"'
    ($passage | one_line) as $text
    | [$text, ($text | gsub("(?<=[ぁ-んァ-ヶー一-龠、。)」]) (?=[ぁ-んァ-ヶー一-龠「(])"; ""))] as $forms
    | [inputs | rtrimstr("\r") | select(. != "") | split("\t")
      | if length == 3 and all(.[]; test("[^ ]")) then . else error("a line does not have three fields") end]
    | .[1:]
    | if length > 0 then . else error("there is no rule") end
    | map(.[0] as $re | select(any($forms[]; test($re; "i")))
        | "  防ぐ事故: \(.[1])。今ある仕組み: \(.[2])")
    | unique[]' <"$PROTECTED_RULES")" ||
    die "$PROTECTED_RULES cannot be read, so no removal can be proposed"
  [ -z "$hits" ] || printf '%s\n' \
    "重大な事故を防ぐ文章なので、削除の案にはできません。hook などの仕組みへ移す案(--stage hook)にしてください" "$hits"
}

# comparison_of <file> <passage> — print the result of a comparison that allows
# the removal of the passage, or stop.
comparison_of() {
  local result verdict
  # shellcheck disable=SC2016  # a jq program
  result="$(jq -cs "$JQ_DEFS"'
    def scores: type == "array" and length > 0 and all(.[]; type == "number" and . >= 0 and . <= 1);
    select(length == 1) | .[0]
    | select(type == "object" and all(.ts, .file, .text; filled) and (.with | scores) and (.without | scores)
        and (.verdict as $verdict | any("difference", "no-difference", "worse", "undecided"; . == $verdict)))
    | {ts, file, text: (.text | one_line), verdict, with, without}' "$1")" || result=""
  [ -n "$result" ] || die "$1 is not the result of a comparison (see --help)"
  verdict="$(jq -r .verdict <<<"$result")"
  [ "$verdict" = no-difference ] ||
    die "比較の判定が「差なし」(no-difference)ではないので、削除の案にはできません: $verdict"
  [ "$(jq -r .text <<<"$result")" = "$2" ] ||
    die "比較した文章が、削除する文章(--target)と違います: $1"
  printf '%s\n' "$result"
}

cmd_propose() {
  local kind="" stage="" target="" change="" reason="" comparison="" compared=null
  local name protected id earlier record
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --kind | --stage | --target | --change | --reason | --comparison) ;;
      *) die "propose does not take '$1' (see --help)" 2 ;;
    esac
    [ "$#" -ge 2 ] || die "$1 takes a value" 2
    printf -v "${1#--}" '%s' "$2"
    shift 2
  done
  for name in kind stage target change reason; do
    [[ "${!name}" =~ [^[:space:]] ]] || die "propose needs --$name (see --help)" 2
  done
  is_kind "$kind" || die "not a kind: '$kind' (see --help)" 2
  case "$stage" in
    type | lint | test | script | hook | text)
      [ -z "$comparison" ] || die "--comparison is only for the stage remove" 2
      ;;
    remove) ;;
    *) die "not a stage: '$stage' (see --help)" 2 ;;
  esac
  require_jq
  target="$(one_line "$target")"
  if [ "$stage" = remove ]; then
    protected="$(protected_by "$target")"
    [ -z "$protected" ] || die "$protected"
    [ -n "$comparison" ] || die "remove needs --comparison (see --help)" 2
    compared="$(comparison_of "$comparison" "$target")"
  else
    target="${target#./}"
  fi

  take_lock
  # A declined proposal is not made again, and a second open one would stay open
  # after the first is declined.
  earlier="$(read_proposals)"
  print_skipped <<<"$earlier"
  # shellcheck disable=SC2016  # $kind and the others are jq variables
  earlier="$(jq -r --arg kind "$kind" --arg stage "$stage" --arg target "$target" "$JQ_DEFS $SHOW_DEFS"'
    [.proposals[] | select(.kind == $kind and .stage == $stage and .target == $target and .state != "accepted")]
    | sort_by(.state)[0] // empty | show' <<<"$earlier")"
  [ -z "$earlier" ] || die "種類、段階、対象が同じ案がもうあります
$earlier"
  id="$(new_id)"
  # shellcheck disable=SC2016  # $ts and the others are jq variables
  record="$(jq -cn --arg ts "$(utc_now)" --arg id "$id" --arg kind "$kind" --arg stage "$stage" \
    --arg target "$target" --arg change "$change" --arg reason "$reason" --argjson comparison "$compared" '
    {ts: $ts, event: "proposed", id: $id, kind: $kind, stage: $stage, target: $target,
      change: $change, reason: $reason}
    + if $comparison then {comparison: $comparison} else {} end')"
  append_proposal_line "$record"
  printf '案を残しました: %s\n' "$id"
}

cmd_proposals() {
  local found
  [ "$#" -eq 0 ] || die "proposals takes no argument" 2
  require_jq
  found="$(read_proposals)"
  print_skipped <<<"$found"
  jq -r "$JQ_DEFS $SHOW_DEFS"'
    if .proposals == [] then "案はまだありません" else .proposals[] | show, "" end' <<<"$found"
}

# new_units <kind> — from an object of COUNT_FILTER on stdin, the occurrences of
# the kind that are not handled.
new_units() {
  # shellcheck disable=SC2016  # $kind is a jq variable
  jq -c --arg kind "$1" '
    [.kinds[] | select(.kind == $kind) | .evidence[] | select(.handled | not) | {source, unit}] | unique'
}

# decide <accepted|declined> <number> <reason> — record the decision about an
# open proposal. What its kind has until now is handled with it.
decide() {
  local event="$1" id reason counts kind state units record
  shift
  [ "$#" -eq 2 ] || die "a decision takes the number of a proposal and a reason (see --help)" 2
  id="$1"
  reason="$2"
  [[ "$reason" =~ [^[:space:]] ]] || die "the reason is empty" 2
  require_jq
  counts="$(count_kinds)"
  take_lock
  # shellcheck disable=SC2016  # $id is a jq variable
  read -r state kind < <(read_proposals |
    jq -r --arg id "$id" '[.proposals[] | select(.id == $id) | "\(.state) \(.kind)"][0] // "none none"') ||
    die "the proposals cannot be read"
  case "$state" in
    open) ;;
    none) die "案 $id はありません" ;;
    *) die "案 $id はもう決まっています($state)" ;;
  esac
  units="$(new_units "$kind" <<<"$counts")"
  # shellcheck disable=SC2016  # $ts and the others are jq variables
  record="$(jq -c --arg ts "$(utc_now)" --arg event "$event" --arg id "$id" --arg kind "$kind" \
    --arg reason "$reason" '{ts: $ts, event: $event, id: $id, kind: $kind, reason: $reason, handled: .}' <<<"$units")"
  append_proposal_line "$record"
  case "$event" in
    accepted) printf '案 %s を承認済みにしました\n' "$id" ;;
    declined) printf '案 %s を却下にしました。同じ案はもう出しません\n' "$id" ;;
  esac
}

cmd_later() {
  local counts units record
  [ "$#" -eq 1 ] && [ -n "$1" ] || die "later takes one kind (see --help)" 2
  require_jq
  counts="$(count_kinds)"
  units="$(new_units "$1" <<<"$counts")"
  [ "$units" != "[]" ] || die "種類 $1 に、まだ対応していない記録はありません"
  # shellcheck disable=SC2016  # $ts and $kind are jq variables
  record="$(jq -c --arg ts "$(utc_now)" --arg kind "$1" \
    '{ts: $ts, event: "later", kind: $kind, handled: .}' <<<"$units")"
  take_lock
  append_proposal_line "$record"
  printf '種類 %s をあとに回しました。新しく %s 回出たら、また知らせます\n' "$1" "$REPEAT_MIN"
}

cmd_status() {
  local found shown
  [ "$#" -eq 1 ] && [ -n "$1" ] || die "status takes the number of a proposal" 2
  require_jq
  found="$(read_proposals)"
  print_skipped <<<"$found"
  # shellcheck disable=SC2016  # $id is a jq variable
  shown="$(jq -r --arg id "$1" "$JQ_DEFS $SHOW_DEFS"'.proposals[] | select(.id == $id) | show' <<<"$found")"
  [ -n "$shown" ] || die "案 $1 はありません"
  printf '%s\n' "$shown"
  # shellcheck disable=SC2016  # $id is a jq variable
  jq -e --arg id "$1" '[.proposals[] | select(.id == $id) | .state] == ["accepted"]' <<<"$found" >/dev/null || exit 1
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
  propose) cmd_propose "$@" ;;
  proposals) cmd_proposals "$@" ;;
  accept) decide accepted "$@" ;;
  decline) decide declined "$@" ;;
  later) cmd_later "$@" ;;
  status) cmd_status "$@" ;;
  compare)
    # shellcheck source=../evals/compare.sh
    . ./evals/compare.sh
    cmd_compare "$@"
    ;;
  -h | --help | help) usage ;;
  *) die "unknown command: '$command' (see --help)" 2 ;;
esac
