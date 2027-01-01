#!/usr/bin/env bash
# test-outer-loop.sh — scripts/outer-loop.sh and its two hook drop-ins, run in
# scratch repositories. Nothing is written to the records of this repository.
#
# The scratch repositories have a space in their path, and hold copies of the
# script, the drop-ins, and the hook dispatcher.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
NOTICE_HOOK=.ralph/local/hooks/SessionStart.d/50-outer-loop-notice.sh
FAILURE_HOOK=.ralph/local/hooks/PostToolUseFailure.d/50-outer-loop-failure.sh

# The caller can be a seat of a feature org, where the notice is off, or a git
# hook, which points git at another repository.
unset RALPH_WIP_CHECKPOINT GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

workdir="$(mktemp -d "${TMPDIR:-/tmp}/outer-loop-test.XXXXXX")"
workdir="$(cd "$workdir" && pwd -P)"
cleanup() { rm -rf "$workdir"; }
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

pass=0
fail=0

ok() {
  pass=$((pass + 1))
  printf '  PASS  %s\n' "$1"
}
ng() {
  fail=$((fail + 1))
  printf '  FAIL  %s\n' "$1"
  printf '%s\n' "${2:-}" | sed 's/^/          /'
}
# is <label> <want> <got>
is() {
  if [ "$2" = "$3" ]; then ok "$1"; else ng "$1" "want: $2"$'\n'"got:  $3"; fi
}
# has <label> <text> <part> / lacks <label> <text> <part>
has() {
  case "$2" in *"$3"*) ok "$1" ;; *) ng "$1" "no '$3' in:"$'\n'"$2" ;; esac
}
lacks() {
  case "$2" in *"$3"*) ng "$1" "'$3' is in:"$'\n'"$2" ;; *) ok "$1" ;; esac
}

# new_repo <name> — make a scratch repository and go into it; sets STATE.
new_repo() {
  local repo="$workdir/$1 repo"
  mkdir -p "$repo/scripts" "$repo/docs/reports" "$repo/docs/insights/events" \
    "$repo/.claude/hooks/SessionStart.d" "$repo/$(dirname "$NOTICE_HOOK")" "$repo/$(dirname "$FAILURE_HOOK")"
  cp "$REPO_ROOT/scripts/outer-loop.sh" "$repo/scripts/"
  cp "$REPO_ROOT/.claude/hooks/ralph-dispatch.sh" "$REPO_ROOT/.claude/hooks/lib_json.sh" "$repo/.claude/hooks/"
  cp "$REPO_ROOT/$NOTICE_HOOK" "$repo/$NOTICE_HOOK"
  cp "$REPO_ROOT/$FAILURE_HOOK" "$repo/$FAILURE_HOOK"
  git init -q "$repo"
  cd "$repo"
  STATE="$repo/.harness/state/outer-loop"
}

# run <args> — run the script; sets OUT, ERR, RC.
run() {
  RC=0
  OUT="$(./scripts/outer-loop.sh "$@" 2>"$workdir/err")" || RC=$?
  ERR="$(cat "$workdir/err")"
}

# count_of <kind> — the count that list --all shows for a kind, or none.
count_of() {
  ./scripts/outer-loop.sh list --all 2>/dev/null |
    awk -v kind="$1" '$1 == kind { print $2; found = 1 } END { if (!found) print "none" }'
}

# self_review <slug> <kind>... — a self-review report with one finding of each
# kind.
self_review() {
  local file="docs/reports/self-review-2027-01-01-$1.md" kind
  shift
  {
    printf '# Self-review report\n\n## Findings\n\n'
    printf '| Severity | Kind | Finding | Evidence | Recommendation |\n| --- | --- | --- | --- | --- |\n'
    for kind in "$@"; do printf '| LOW | %s | a %s finding | x.go:1 | fix |\n' "$kind" "$kind"; done
    printf '\n## Fixed findings\n\n- one, in abc1234\n'
  } >"$file"
}

# event <slug> <finding_kinds JSON> — add an insight event.
event() {
  printf '{"schema":1,"slug":"%s","phase":"self_review","cycle":1,"finding_kinds":%s}\n' "$1" "$2" \
    >>"docs/insights/events/2027-01-01-$1.jsonl"
}

# failure <session> <error> [<tool>] — the JSON of a PostToolUseFailure hook.
failure() {
  jq -cn --arg session "$1" --arg error "$2" --arg tool "${3:-Bash}" \
    '{session_id: $session, hook_event_name: "PostToolUseFailure", tool_name: $tool,
      tool_input: {command: "the-whole-command --with args"}, error: $error, is_interrupt: false}'
}

# recorded_kind <error> [<tool>] — the kinds that record-failure keeps for an
# error, joined by commas.
recorded_kind() {
  rm -rf "$STATE"
  failure s1 "$@" | ./scripts/outer-loop.sh record-failure
  if [ -f "$STATE/failures.jsonl" ]; then jq -rs 'map(.kind) | join(",")' "$STATE/failures.jsonl"; else echo none; fi
}

echo "== No record =="
new_repo empty
run list
is "list exits 0" 0 "$RC"
is "list says that there is none" "種類の付いた記録はまだありません" "$OUT"
run notice
is "notice exits 0 and prints nothing" "0:" "$RC:$OUT$ERR"
run history x
is "history finds nothing" "0:0 の仕事で、0 件の指摘が当たりました(調べた指摘 0 件)" "$RC:$OUT"
[ ! -e .harness ] && ok "reading makes no directory" || ng "reading makes no directory"

echo "== Counting the reviews =="
new_repo reviews
self_review one stale-doc typo
event one '{"stale-doc":2}'
event one '{"stale-doc":1}'
cat >docs/reports/cross-review-triage-one.md <<'EOF'
# Cross-review triage report

## ACTION_REQUIRED

| # | Kind | Reviewer finding | Triage rationale | Affected file(s) |
|---|------|-------------------|------------------|-------------------|
| 1 | `stale-doc` | the README is old | real | README.md |

## DISMISSED

| # | Reviewer finding | Dismissal reason | Category |
|---|-------------------|------------------|----------|
| 2 | naming of x | style | style-preference |
EOF
is "two reports and two events of one task count once" 1 "$(count_of stale-doc)"
run notice
is "one occurrence gives no notice" "" "$OUT"
self_review two stale-doc
is "a second task counts" 2 "$(count_of stale-doc)"
event three '{"stale-doc":1}'
is "an event alone counts" 3 "$(count_of stale-doc)"
is "a dismissed finding does not count" none "$(count_of naming)"
run list
has "list shows the kind with its count" "$OUT" "stale-doc  3 回(レビュー 3)"
has "the evidence has the file, the line, and the finding" "$OUT" \
  "  レビュー  one  docs/reports/self-review-2027-01-01-one.md:7  a stale-doc finding"
has "the evidence of the cross-review too" "$OUT" "docs/reports/cross-review-triage-one.md:7  the README is old"
has "the evidence of an event alone is the event" "$OUT" \
  "  レビュー  three  docs/insights/events/2027-01-01-three.jsonl:1  指摘 1 件。今の表にはない"
lacks "an event is not shown next to the row it counted" "$OUT" "2027-01-01-one.jsonl"
lacks "list leaves out a kind that occurred once" "$OUT" "typo"
has "list says how many it left out" "$OUT" "1 回だけの種類が 1 つあります"
run list --all
has "list --all shows it" "$OUT" "typo  1 回(レビュー 1)"
self_review four typo
event four '{"error-handling":1}'
run list --all
has "a fixed finding points at the report's section" "$OUT" \
  "2027-01-01-four.jsonl:1  指摘 1 件。今の表にはない。直した指摘の記録は docs/reports/self-review-2027-01-01-four.md:9"

echo "== Reading the tables =="
new_repo tables
cat >docs/reports/self-review-2027-01-02-form.md <<'EOF'
# Report

<!--
| Severity | Kind | Finding |
| --- | --- | --- |
| LOW | in-comment | x |
-->

```
| Severity | Kind | Finding |
| --- | --- | --- |
| LOW | in-fence | x |
```

| Severity | Kind | Finding | Evidence |
| --- | :---: | --- | --- |
| LOW | naming | `a \| b` is run by sh \| awk | x |
| LOW | bad kind | y | x |
| LOW | - | z | x |

Text that ends the table.
| LOW | after-table | x | x |

| Kind | Count |
| no dashes | 1 |
EOF
run list --all
has "an escaped | stays in the cell, and the backticks too" "$OUT" '  `a | b` is run by sh | awk'
is "only the one row of the table counts" "naming" "$(printf '%s\n' "$OUT" | awk '/回\(/ { print $1 }')"
is "a row with a malformed kind is named on stderr" \
  "outer-loop.sh: skipped a line that cannot be read: docs/reports/self-review-2027-01-02-form.md:18" "$ERR"

echo "== The reports of a feature org =="
new_repo org
for name in review-2027-01-01-my-task-reviewer review-2027-01-03-my-task-reviewer-2 \
  review-xreview-2027-01-01-my-task-c1 review-xreview-2027-01-02-my-task-c12 self-review-my-task; do
  printf '| # | Severity | Kind | 所見 | Evidence |\n|---|---|---|---|---|\n| R1 | LOW | test-gap | 試験がない | x |\n' \
    >"docs/reports/$name.md"
done
is "the reports of one org and of its task are one task" 1 "$(count_of test-gap)"
run list --all
has "the finding is read from a 所見 column" "$OUT" \
  "  レビュー  my-task  docs/reports/review-2027-01-01-my-task-reviewer.md:3  試験がない"
cp docs/reports/review-2027-01-01-my-task-reviewer.md docs/reports/review-2027-01-01-reviewer-runs-gate-reviewer.md
run list
has "only the seat is taken off a task named after a reviewer" "$OUT" "  レビュー  reviewer-runs-gate  "

echo "== Notes and the notice =="
new_repo notes
run note stale-doc 'the README named a removed flag'
is "note exits 0" 0 "$RC"
is "note says where it wrote" "メモを残しました(stale-doc): $STATE/notes.jsonl" "$OUT"
is "a note has these fields" "id,kind,text,ts" "$(jq -r 'keys | join(",")' "$STATE/notes.jsonl")"
run notice
is "one note gives no notice" "" "$OUT"
run note stale-doc $'the rule said "a\tb"\nand more'
run notice
is "two notes give one line" \
  "2 回以上出た指摘の種類が 1 つあります(stale-doc 2)。内容を見るには /outer-loop" "$OUT"
run list
has "the text of a note is shown on one line" "$OUT" 'the rule said "a b" and more'
self_review one stale-doc naming
self_review two naming
for kind in command-not-found-python3.12 command-not-found-python3.12 typo typo typo typo; do
  ./scripts/outer-loop.sh note "$kind" x >/dev/null
done
run notice
is "a fourth kind is not named, and a review and a note add up" \
  "2 回以上出た指摘の種類が 4 つあります(typo 4、stale-doc 3、command-not-found-python3.12 2 など)。内容を見るには /outer-loop" "$OUT"
before="$(cat "$STATE/notes.jsonl")"
for kind in '' 'Stale-doc' 'stale doc' '-x' 'a--b' 'stale_doc' 'command-not-found-' 'command-not-found-a b' \
  'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'; do
  run note "$kind" x
  is "note refuses the kind '$kind'" 2 "$RC"
done
run note typo $' \n'
is "note refuses an empty text" 2 "$RC"
run note typo
is "note refuses a missing text" 2 "$RC"
is "a refused note writes nothing" "$before" "$(cat "$STATE/notes.jsonl")"

echo "== Broken lines =="
new_repo broken
./scripts/outer-loop.sh note typo 'the first' >/dev/null
printf '{"ts":"2027-01-01T00:00:00Z","id":"x","kind":"typo","te' >>"$STATE/notes.jsonl"
./scripts/outer-loop.sh note typo 'the second' >/dev/null
printf '[1]\n\n' >>"$STATE/notes.jsonl"
printf '{"finding_kinds":{"typo":1}\n{"slug":"a","finding_kinds":{"typo":"1"}}\n' >docs/insights/events/bad.jsonl
event good '{"typo":1}'
run list
is "list goes on" 0 "$RC"
has "the whole lines around a cut one count" "$OUT" "typo  3 回(レビュー 1、メモ 2)"
is "stderr names each line it skipped" \
  "docs/insights/events/bad.jsonl:1 docs/insights/events/bad.jsonl:2 notes.jsonl:2 notes.jsonl:4" \
  "$(printf '%s\n' "$ERR" | sed 's/.*: //' | tr '\n' ' ' | sed 's/ $//')"

echo "== Recording a failure =="
new_repo failures
while IFS='|' read -r want error; do
  is "$error" "$want" "$(recorded_kind "$(printf 'Exit code 1\n%b' "$error")")"
done <<'EOF'
command-not-found-timeout|zsh: command not found: timeout
command-not-found-gsed|(eval):12: command not found: gsed
command-not-found-gsed|bash: gsed: command not found
command-not-found-gsed|./scripts/x.sh: line 3: gsed: command not found
command-not-found-python3.12|some output\nbash: line 1: python3.12: command not found\nmore
bad-option-sed|sed: illegal option -- r\nusage: sed script
bad-option-sed|./x.sh: line 3: /usr/bin/sed: illegal option -- r
bad-option-ls|ls: unrecognized option `--nope'
bad-option-ugrep|ugrep: invalid option --nosuchopt, did you mean --not?
bad-option-read|bash: line 1: read: -x: invalid option
shell-no-match|(eval):1: no matches found: nope_*.zzz
shell-syntax-error|bash: -c: line 0: syntax error near unexpected token `)'\nbash: -c: line 0: `echo )'
shell-syntax-error|(eval):1: parse error near `)'
bad-option-sed,shell-no-match|sed: illegal option -- r\nsed: illegal option -- z\nzsh: no matches found: *.x
none|--- FAIL: TestX (0.01s)\n    x_test.go:3: want 1, got 2\nFAIL
none|docs/x.md:3:run gsed: command not found in a log
none|    want: zsh: command not found: gsed
none|zsh: command not found: #
none|zsh: command not found: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
none|error: invalid option --nope
none|cat: x: No such file or directory
EOF
is "a failed edit is not recorded" none "$(recorded_kind $'String to replace not found:\nzsh: command not found: gsed' Edit)"
long="(eval):1: no matches found: $(printf 'あ%.0s' $(seq 1 200))"
recorded_kind "$long" >/dev/null
is "the line is cut at 160 characters" 160 "$(jq -r '.line | length' "$STATE/failures.jsonl")"
is "a record has these fields" "kind,line,session,ts" "$(jq -r 'keys | join(",")' "$STATE/failures.jsonl")"
lacks "the command is not kept" "$(cat "$STATE/failures.jsonl")" "the-whole-command"
rm -rf "$STATE"
for session in s1 s1 s1; do failure "$session" 'zsh: command not found: gsed' | ./scripts/outer-loop.sh record-failure; done
is "one session counts once" 1 "$(count_of command-not-found-gsed)"
failure s2 'zsh: command not found: gsed' | ./scripts/outer-loop.sh record-failure
run list
has "a second session counts" "$OUT" "command-not-found-gsed  2 回(失敗 2)"
is "a repeated line is shown once for a session" 2 "$(printf '%s\n' "$OUT" | grep -c 'zsh: command not found: gsed')"
RC=0
printf 'not json' | ./scripts/outer-loop.sh record-failure >/dev/null 2>&1 || RC=$?
is "a payload that is no JSON exits 1" 1 "$RC"

echo "== history =="
new_repo history
cat >docs/reports/self-review-2026-08-01-old.md <<'EOF'
| ID | Severity | Area | Finding | Evidence |
| --- | --- | --- | --- | --- |
| M1 | LOW | docs | cites docs/plans/active/x.md | a |
| M2 | LOW | docs | cites Docs/Plans/active/y.md | b |
| M3 | LOW | docs | other | see docs/plans/active/z.md |
EOF
printf '| # | 所見 |\n|---|---|\n| 1 | docs/plans/active/w.md を指す |\n' >docs/reports/review-2027-01-01-new-reviewer.md
printf '| # | Reviewer finding |\n|---|---|\n| 1 | docs/plans/active/v.md |\n' >docs/reports/cross-review-triage-old.md
run history 'docs/plans/active'
is "history counts the tasks and the findings" \
  "2 の仕事で、2 件の指摘が当たりました(調べた指摘 4 件)
  old  docs/reports/self-review-2026-08-01-old.md:3  cites docs/plans/active/x.md
  new  docs/reports/review-2027-01-01-new-reviewer.md:3  docs/plans/active/w.md を指す" "$OUT"
run history '(?i)docs/PLANS/\w+/[xy]'
has "the regex is a jq regex" "$OUT" "1 の仕事で、2 件の指摘"
run history '('
is "a broken regex exits 2" 2 "$RC"

echo "== The hooks, through the dispatcher =="
new_repo hooks
git -c user.name=t -c user.email=t@example.com commit -q --allow-empty -m init
./scripts/outer-loop.sh note typo one >/dev/null
./scripts/outer-loop.sh note typo two >/dev/null
LINE="2 回以上出た指摘の種類が 1 つあります(typo 2)。内容を見るには /outer-loop"
CONTEXT="outer-loop の知らせ(最初の返事の先頭に、次の 1 行をそのまま書いて利用者に伝える): $LINE"
start() {
  printf '{\n  "hook_event_name": "SessionStart",\n  "source": "%s"\n}\n' "$1" | ./.claude/hooks/ralph-dispatch.sh SessionStart
}
for source in startup clear; do
  is "a session opened by $source gets the line" "SessionStart $CONTEXT" \
    "$(start "$source" | jq -r '.hookSpecificOutput | "\(.hookEventName) \(.additionalContext)"')"
done
for source in resume compact ''; do
  is "source '$source' gets nothing" "" "$(start "$source")"
done
is "a pane that ralph made gets nothing" "" "$(RALPH_WIP_CHECKPOINT=off start startup)"
is "another value of the variable does not stop it" "$CONTEXT" \
  "$(RALPH_WIP_CHECKPOINT=on start startup | jq -r .hookSpecificOutput.additionalContext)"
cat >.claude/hooks/SessionStart.d/10-core.sh <<'EOF'
#!/bin/sh
printf '{"hookSpecificOutput":{"hookEventName":"SessionStart","additionalContext":"the core text"}}\n'
EOF
chmod +x .claude/hooks/SessionStart.d/10-core.sh
is "it joins the output of the core hook" "the core text"$'\n\n'"$CONTEXT" \
  "$(start startup | jq -r .hookSpecificOutput.additionalContext)"
rm .claude/hooks/SessionStart.d/10-core.sh

RC=0
OUT="$(failure s1 'zsh: command not found: gsed' | ./.claude/hooks/ralph-dispatch.sh PostToolUseFailure)" || RC=$?
is "the failure hook prints nothing and exits 0" "0:" "$RC:$OUT"
is "the failure hook records" command-not-found-gsed "$(jq -r .kind "$STATE/failures.jsonl")"

echo "== A linked worktree =="
main_state="$STATE"
git worktree add -q "$workdir/linked tree" -b linked
cp -R scripts .claude .ralph "$workdir/linked tree/"
cd "$workdir/linked tree"
run note naming 'from the worktree'
is "note writes to the main worktree" "メモを残しました(naming): $main_state/notes.jsonl" "$OUT"
failure s2 'zsh: command not found: gsed' | ./.claude/hooks/ralph-dispatch.sh PostToolUseFailure
[ ! -e .harness ] && ok "nothing is written to the worktree" || ng "nothing is written to the worktree"
is "the worktree reads the same records" 2 "$(count_of command-not-found-gsed)"
mkdir -p docs/deep
cd docs/deep
is "the script works from another directory" 2 \
  "$(../../scripts/outer-loop.sh list | awk '$1 == "typo" { print $2 }')"

# With a separated git directory, git names that directory as the main worktree.
mkdir "$workdir/separate"
git init -q --separate-git-dir "$workdir/separate.git" "$workdir/separate"
git -C "$workdir/separate" -c user.name=t -c user.email=t@example.com commit -q --allow-empty -m init
git -C "$workdir/separate" worktree add -q "$workdir/separate-linked" -b linked
cp -R "$workdir/hooks repo/scripts" "$workdir/separate-linked/"
cd "$workdir/separate-linked"
run note naming x
is "with no main worktree to name, note writes to its own" \
  "メモを残しました(naming): $workdir/separate-linked/.harness/state/outer-loop/notes.jsonl" "$OUT"

echo "== A failure never stops the session =="
# A PATH with what the hooks and the script use, but no jq.
mkdir "$workdir/bin"
for tool in sh bash env git awk sed grep tr cat date od dirname mkdir mktemp rm cp chmod tail wc; do
  ln -s "$(command -v "$tool")" "$workdir/bin/$tool"
done
cd "$workdir/hooks repo"
without_jq() { PATH="$workdir/bin" "$@"; }
RC=0
ERR="$(without_jq ./scripts/outer-loop.sh note typo x 2>&1)" || RC=$?
is "without jq, note exits 1 and says why" "1:outer-loop.sh: jq is required" "$RC:$ERR"
for source in startup resume; do
  RC=0
  OUT="$(without_jq start "$source" 2>/dev/null)" || RC=$?
  is "without jq, the notice hook prints nothing and exits 0 ($source)" "0:" "$RC:$OUT"
done
RC=0
OUT="$(failure s3 'zsh: command not found: gsed' | without_jq ./.claude/hooks/ralph-dispatch.sh PostToolUseFailure 2>/dev/null)" || RC=$?
is "without jq, the failure hook prints nothing and exits 0" "0:" "$RC:$OUT"
rm scripts/outer-loop.sh
RC=0
OUT="$(start startup 2>/dev/null)" || RC=$?
is "without the script, the notice hook prints nothing and exits 0" "0:" "$RC:$OUT"
RC=0
OUT="$(failure s3 'x' | ./.claude/hooks/ralph-dispatch.sh PostToolUseFailure 2>/dev/null)" || RC=$?
is "without the script, the failure hook prints nothing and exits 0" "0:" "$RC:$OUT"

echo "== Wrong arguments =="
new_repo arguments
for args in '' 'nope' 'list --nope' 'notice x' 'record-failure x' 'history'; do
  # shellcheck disable=SC2086  # the words are separate arguments
  run $args </dev/null
  is "'$args' exits 2" "2:" "$RC:$OUT"
done
run --help
has "--help shows the usage" "$OUT" "Usage:"

echo "== The files in this repository =="
cd "$REPO_ROOT"
for file in scripts/outer-loop.sh "$NOTICE_HOOK" "$FAILURE_HOOK"; do
  # The dispatcher passes over a drop-in without the bit and says nothing.
  [ -x "$file" ] && ok "$file is executable" || ng "$file is executable"
done
if command -v shellcheck >/dev/null 2>&1; then
  # scripts/verify.local.sh does not read .ralph/local/.
  if OUT="$(shellcheck --severity=warning "$NOTICE_HOOK" "$FAILURE_HOOK" 2>&1)"; then
    ok "shellcheck passes for the drop-ins"
  else
    ng "shellcheck passes for the drop-ins" "$OUT"
  fi
else
  echo "  SKIP  shellcheck is not installed: the drop-ins are not linted"
fi

printf '\n  PASS: %d\n  FAIL: %d\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
