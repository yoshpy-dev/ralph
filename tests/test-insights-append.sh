#!/usr/bin/env sh
# tests/test-insights-append.sh — AC1 coverage: insights-append.sh appends
# schema-v1-valid JSON lines; rejects invalid inputs with exit != 0 and
# produces no file; enum validation enforced; counts land in findings/triage
# objects; --events-dir override works; --cycle auto resolves the cycle from
# the standard-pipeline state dir and falls back to 1; --kind records the kinds
# of the findings and refuses a bad form or a duplicate.

set -eu

REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
APPEND_SH="${REPO_ROOT}/scripts/insights-append.sh"

PASS=0
FAIL=0

pass() {
  PASS=$((PASS + 1))
  printf '  PASS: %s\n' "$1"
}

fail() {
  FAIL=$((FAIL + 1))
  printf '  FAIL: %s\n' "$1"
}

assert_eq() {
  _name="$1"
  _want="$2"
  _got="$3"
  if [ "$_want" = "$_got" ]; then
    pass "$_name"
  else
    fail "$_name"
    printf '    want: %s\n' "$_want"
    printf '     got: %s\n' "$_got"
  fi
}

assert_file_exists() {
  _name="$1"
  _path="$2"
  if [ -s "$_path" ]; then
    pass "$_name"
  else
    fail "$_name"
    printf '    missing or empty: %s\n' "$_path"
  fi
}

assert_file_not_exists() {
  _name="$1"
  _path="$2"
  # Check the directory for any file matching the pattern (use glob)
  _dir="$(dirname "$_path")"
  _base="$(basename "$_path")"
  if [ -d "$_dir" ] && ls "${_dir}/${_base}" >/dev/null 2>&1; then
    fail "$_name"
    printf '    file should not exist but does: %s/%s\n' "$_dir" "$_base"
  else
    pass "$_name"
  fi
}

OLD_DIR="$(pwd)"

# ── Case 1: valid append → line parses with jq and has expected fields ────────
printf '\n==> Case 1: valid append — single line, all required fields\n'

TMP1="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP1"' EXIT INT TERM

DATE="$(date -u '+%Y-%m-%d')"
OUTFILE="${TMP1}/${DATE}-my-task.jsonl"

bash "$APPEND_SH" \
  --slug my-task \
  --flow loop \
  --phase self_review \
  --verdict pass \
  --source pipeline \
  --cycle 1 \
  --critical 0 --high 0 --medium 0 --low 0 \
  --driver claude \
  --requested-model opus \
  --effective-model opus \
  --honored true \
  --events-dir "$TMP1"

assert_file_exists "1a. output file created" "$OUTFILE"

_line="$(head -1 "$OUTFILE")"

# Validate JSON
if printf '%s\n' "$_line" | jq -e . >/dev/null 2>&1; then
  pass "1b. line parses as valid JSON"
else
  fail "1b. line parses as valid JSON"
fi

assert_eq "1c. schema=1"       "1"           "$(printf '%s\n' "$_line" | jq -r '.schema')"
assert_eq "1d. slug"           "my-task"     "$(printf '%s\n' "$_line" | jq -r '.slug')"
assert_eq "1e. flow"           "loop"        "$(printf '%s\n' "$_line" | jq -r '.flow')"
assert_eq "1f. phase"          "self_review" "$(printf '%s\n' "$_line" | jq -r '.phase')"
assert_eq "1g. verdict"        "pass"        "$(printf '%s\n' "$_line" | jq -r '.verdict')"
assert_eq "1h. source"         "pipeline"    "$(printf '%s\n' "$_line" | jq -r '.source')"
assert_eq "1i. cycle"          "1"           "$(printf '%s\n' "$_line" | jq -r '.cycle')"
assert_eq "1j. driver"         "claude"      "$(printf '%s\n' "$_line" | jq -r '.driver')"
assert_eq "1k. requested_model" "opus"       "$(printf '%s\n' "$_line" | jq -r '.requested_model')"
assert_eq "1l. effective_model" "opus"       "$(printf '%s\n' "$_line" | jq -r '.effective_model')"
assert_eq "1m. honored"        "true"        "$(printf '%s\n' "$_line" | jq -r '.honored | tostring')"
assert_eq "1n. findings.critical" "0"        "$(printf '%s\n' "$_line" | jq -r '.findings.critical')"
assert_eq "1o. triage.action_required" "0"   "$(printf '%s\n' "$_line" | jq -r '.triage.action_required')"

cd "$OLD_DIR"; rm -rf "$TMP1"; trap - EXIT INT TERM

# ── Case 2: second append to same slug appends (2 lines) ──────────────────────
printf '\n==> Case 2: second append to same slug → 2 lines in file\n'

TMP2="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP2"' EXIT INT TERM

DATE="$(date -u '+%Y-%m-%d')"
OUTFILE2="${TMP2}/${DATE}-proj.jsonl"

bash "$APPEND_SH" \
  --slug proj --flow loop --phase verify --verdict pass --source pipeline \
  --events-dir "$TMP2"

bash "$APPEND_SH" \
  --slug proj --flow loop --phase test --verdict pass --source pipeline \
  --events-dir "$TMP2"

_count="$(wc -l < "$OUTFILE2" | tr -d ' ')"
assert_eq "2a. two lines in file" "2" "$_count"

_phase1="$(sed -n '1p' "$OUTFILE2" | jq -r '.phase')"
_phase2="$(sed -n '2p' "$OUTFILE2" | jq -r '.phase')"
assert_eq "2b. first line phase=verify" "verify" "$_phase1"
assert_eq "2c. second line phase=test"  "test"   "$_phase2"

cd "$OLD_DIR"; rm -rf "$TMP2"; trap - EXIT INT TERM

# ── Case 3: missing required flag → exit 1 + no file created ─────────────────
printf '\n==> Case 3: missing required flag → exit 1, no file\n'

TMP3="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP3"' EXIT INT TERM

# Missing --verdict
_exit=0
bash "$APPEND_SH" \
  --slug test-slug --flow loop --phase verify --source pipeline \
  --events-dir "$TMP3" >/dev/null 2>&1 || _exit=$?

if [ "$_exit" -ne 0 ]; then
  pass "3a. exit non-zero when --verdict missing"
else
  fail "3a. exit non-zero when --verdict missing (got exit 0)"
fi

# Missing --slug
_exit2=0
bash "$APPEND_SH" \
  --flow loop --phase verify --verdict pass --source pipeline \
  --events-dir "$TMP3" >/dev/null 2>&1 || _exit2=$?

if [ "$_exit2" -ne 0 ]; then
  pass "3b. exit non-zero when --slug missing"
else
  fail "3b. exit non-zero when --slug missing (got exit 0)"
fi

# No files should have been created in TMP3
_any_files="$(find "$TMP3" -type f 2>/dev/null | wc -l | tr -d ' ')"
assert_eq "3c. no files created on validation failure" "0" "$_any_files"

cd "$OLD_DIR"; rm -rf "$TMP3"; trap - EXIT INT TERM

# ── Case 4: invalid enum → exit 1 ────────────────────────────────────────────
printf '\n==> Case 4: invalid enum values → exit 1\n'

TMP4="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP4"' EXIT INT TERM

# Invalid flow
_exit=0
bash "$APPEND_SH" \
  --slug s --flow invalid_flow --phase verify --verdict pass --source pipeline \
  --events-dir "$TMP4" >/dev/null 2>&1 || _exit=$?
if [ "$_exit" -ne 0 ]; then
  pass "4a. invalid flow → exit 1"
else
  fail "4a. invalid flow → exit 1 (got exit 0)"
fi

# Invalid phase
_exit=0
bash "$APPEND_SH" \
  --slug s --flow loop --phase bad_phase --verdict pass --source pipeline \
  --events-dir "$TMP4" >/dev/null 2>&1 || _exit=$?
if [ "$_exit" -ne 0 ]; then
  pass "4b. invalid phase → exit 1"
else
  fail "4b. invalid phase → exit 1 (got exit 0)"
fi

# Invalid verdict
_exit=0
bash "$APPEND_SH" \
  --slug s --flow loop --phase verify --verdict bad_verdict --source pipeline \
  --events-dir "$TMP4" >/dev/null 2>&1 || _exit=$?
if [ "$_exit" -ne 0 ]; then
  pass "4c. invalid verdict → exit 1"
else
  fail "4c. invalid verdict → exit 1 (got exit 0)"
fi

# Invalid source
_exit=0
bash "$APPEND_SH" \
  --slug s --flow loop --phase verify --verdict pass --source bad_source \
  --events-dir "$TMP4" >/dev/null 2>&1 || _exit=$?
if [ "$_exit" -ne 0 ]; then
  pass "4d. invalid source → exit 1"
else
  fail "4d. invalid source → exit 1 (got exit 0)"
fi

_any_files="$(find "$TMP4" -type f 2>/dev/null | wc -l | tr -d ' ')"
assert_eq "4e. no files created on enum failure" "0" "$_any_files"

cd "$OLD_DIR"; rm -rf "$TMP4"; trap - EXIT INT TERM

# ── Case 5: counts land in findings/triage objects ───────────────────────────
printf '\n==> Case 5: counts land in findings and triage objects\n'

TMP5="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP5"' EXIT INT TERM

bash "$APPEND_SH" \
  --slug counts-test --flow loop --phase cross_review --verdict action_required \
  --source pipeline \
  --critical 2 --high 3 --medium 1 --low 4 \
  --action-required 2 --worth-considering 1 --dismissed 5 \
  --events-dir "$TMP5"

DATE="$(date -u '+%Y-%m-%d')"
_line5="$(head -1 "${TMP5}/${DATE}-counts-test.jsonl")"

assert_eq "5a. findings.critical"          "2" "$(printf '%s\n' "$_line5" | jq -r '.findings.critical')"
assert_eq "5b. findings.high"              "3" "$(printf '%s\n' "$_line5" | jq -r '.findings.high')"
assert_eq "5c. findings.medium"            "1" "$(printf '%s\n' "$_line5" | jq -r '.findings.medium')"
assert_eq "5d. findings.low"               "4" "$(printf '%s\n' "$_line5" | jq -r '.findings.low')"
assert_eq "5e. triage.action_required"     "2" "$(printf '%s\n' "$_line5" | jq -r '.triage.action_required')"
assert_eq "5f. triage.worth_considering"   "1" "$(printf '%s\n' "$_line5" | jq -r '.triage.worth_considering')"
assert_eq "5g. triage.dismissed"           "5" "$(printf '%s\n' "$_line5" | jq -r '.triage.dismissed')"

cd "$OLD_DIR"; rm -rf "$TMP5"; trap - EXIT INT TERM

# ── Case 6: --events-dir override ────────────────────────────────────────────
printf '\n==> Case 6: --events-dir override\n'

TMP6="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP6"' EXIT INT TERM

_custom_dir="${TMP6}/custom/path"
bash "$APPEND_SH" \
  --slug override-test --flow standard --phase verify --verdict pass --source skill \
  --events-dir "$_custom_dir"

DATE="$(date -u '+%Y-%m-%d')"
assert_file_exists "6a. file created in custom dir" "${_custom_dir}/${DATE}-override-test.jsonl"

_line6="$(head -1 "${_custom_dir}/${DATE}-override-test.jsonl")"
assert_eq "6b. flow=standard in custom dir" "standard" "$(printf '%s\n' "$_line6" | jq -r '.flow')"
assert_eq "6c. source=skill in custom dir"  "skill"    "$(printf '%s\n' "$_line6" | jq -r '.source')"

cd "$OLD_DIR"; rm -rf "$TMP6"; trap - EXIT INT TERM

# ── Case 7: optional routing fields omitted when not provided ─────────────────
printf '\n==> Case 7: optional fields absent when not provided\n'

TMP7="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP7"' EXIT INT TERM

bash "$APPEND_SH" \
  --slug minimal --flow loop --phase verify --verdict pass --source pipeline \
  --events-dir "$TMP7"

DATE="$(date -u '+%Y-%m-%d')"
_line7="$(head -1 "${TMP7}/${DATE}-minimal.jsonl")"

# driver, requested_model, effective_model, honored should be absent (null/missing)
_driver7="$(printf '%s\n' "$_line7" | jq -r '.driver // "ABSENT"')"
_model7="$(printf '%s\n' "$_line7" | jq -r '.requested_model // "ABSENT"')"
assert_eq "7a. driver absent when not provided"          "ABSENT" "$_driver7"
assert_eq "7b. requested_model absent when not provided" "ABSENT" "$_model7"

# cycle defaults to 1 when --cycle is omitted (Fix 2: default cycle=1)
_cycle7="$(printf '%s\n' "$_line7" | jq -r '.cycle | tostring')"
assert_eq "7c. cycle=1 when --cycle omitted (default)" "1" "$_cycle7"

cd "$OLD_DIR"; rm -rf "$TMP7"; trap - EXIT INT TERM

# ── Case 8: --cycle auto reads the pipeline cycle from the state dir ─────────
printf '\n==> Case 8: --cycle auto reads the pipeline cycle from the state dir\n'

TMP8="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP8"' EXIT INT TERM

DATE="$(date -u '+%Y-%m-%d')"
PLAN_A='{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md"}'
COUNT_A2='{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md", "cycle": 2}'
COUNT_B2='{"plan_path": "/repo/docs/plans/active/2026-10-06-task-b.md", "cycle": 2}'

# write_state DIR ACTIVE_JSON COUNT_JSON — an empty JSON argument leaves that
# file out.
write_state() {
  mkdir -p "$1"
  if [ -n "$2" ]; then printf '%s\n' "$2" > "$1/active-plan.json"; fi
  if [ -n "$3" ]; then printf '%s\n' "$3" > "$1/cycle-count.json"; fi
}

# run_cycle NAME CYCLE — append with --cycle CYCLE, --state-dir
# $TMP8/NAME/state, and --events-dir $TMP8/NAME/events; sets _rc.
run_cycle() {
  _rc=0
  bash "$APPEND_SH" \
    --slug auto --flow standard --phase verify --verdict pass --source skill \
    --cycle "$2" --state-dir "${TMP8}/$1/state" --events-dir "${TMP8}/$1/events" \
    >/dev/null 2>&1 || _rc=$?
}

# cycle_of NAME — the cycle recorded by run_cycle NAME, or NO-EVENT.
cycle_of() {
  jq -r '.cycle | tostring' "${TMP8}/$1/events/${DATE}-auto.jsonl" 2>/dev/null \
    || printf 'NO-EVENT'
}

write_state "${TMP8}/match/state" "$PLAN_A" "$COUNT_A2"
run_cycle match auto
assert_eq "8a. matching plan_path → cycle-count.json cycle (2)" "2" "$(cycle_of match)"

# /cross-review's cap-reached Option 1 adds a cap to cycle-count.json and
# leaves cycle alone; --cycle auto still reads the cycle.
write_state "${TMP8}/with-cap/state" "$PLAN_A" '{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md", "cycle": 2, "cap": 3}'
run_cycle with-cap auto
assert_eq "8a2. cycle-count.json with cap 3 → its cycle (2), not the cap" "2" "$(cycle_of with-cap)"

write_state "${TMP8}/no-active/state" "" "$COUNT_A2"
run_cycle no-active auto
assert_eq "8b. active-plan.json missing → cycle 1" "1" "$(cycle_of no-active)"

write_state "${TMP8}/no-count/state" "$PLAN_A" ""
run_cycle no-count auto
assert_eq "8b2. cycle-count.json missing → cycle 1" "1" "$(cycle_of no-count)"

write_state "${TMP8}/no-plan-path/state" '{"worktree_path": "/repo"}' '{"cycle": 2}'
run_cycle no-plan-path auto
assert_eq "8b3. neither file has plan_path → cycle 1" "1" "$(cycle_of no-plan-path)"

write_state "${TMP8}/mismatch/state" "$PLAN_A" "$COUNT_B2"
run_cycle mismatch auto
assert_eq "8c. plan_path mismatch → cycle 1" "1" "$(cycle_of mismatch)"

write_state "${TMP8}/broken/state" "$PLAN_A" '{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md", "cycle": 2'
run_cycle broken auto
assert_eq "8d. broken cycle-count.json → exit 0" "0" "$_rc"
assert_eq "8e. broken cycle-count.json → cycle 1" "1" "$(cycle_of broken)"

write_state "${TMP8}/zero/state" "$PLAN_A" '{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md", "cycle": 0}'
run_cycle zero auto
assert_eq "8f. cycle 0 → cycle 1" "1" "$(cycle_of zero)"

write_state "${TMP8}/string/state" "$PLAN_A" '{"plan_path": "/repo/docs/plans/active/2026-10-06-task-a.md", "cycle": "x"}'
run_cycle string auto
assert_eq "8g. cycle \"x\" → cycle 1" "1" "$(cycle_of string)"

write_state "${TMP8}/numeric/state" "$PLAN_A" "$COUNT_A2"
run_cycle numeric 3
assert_eq "8h. numeric --cycle 3 ignores the state dir" "3" "$(cycle_of numeric)"

# Without --state-dir, the state dir is <repo root>/.harness/state/standard-pipeline,
# found from a subdirectory; outside a git repo it is the current directory's.
mkdir -p "${TMP8}/repo/sub" "${TMP8}/nogit"
write_state "${TMP8}/repo/.harness/state/standard-pipeline" "$PLAN_A" "$COUNT_A2"
write_state "${TMP8}/nogit/.harness/state/standard-pipeline" "$PLAN_A" "$COUNT_A2"
(
  unset GIT_DIR GIT_WORK_TREE
  git init -q "${TMP8}/repo"
  cd "${TMP8}/repo/sub"
  bash "$APPEND_SH" --slug auto --flow standard --phase verify --verdict pass \
    --source skill --cycle auto --events-dir "${TMP8}/default-repo/events"
  cd "${TMP8}/nogit"
  GIT_CEILING_DIRECTORIES="$TMP8" bash "$APPEND_SH" --slug auto --flow standard \
    --phase verify --verdict pass --source skill --cycle auto \
    --events-dir "${TMP8}/default-nogit/events"
) >/dev/null 2>&1 || true
assert_eq "8i. default state dir is the repo root's" "2" "$(cycle_of default-repo)"
assert_eq "8j. default state dir outside git is the current directory's" "2" "$(cycle_of default-nogit)"

cd "$OLD_DIR"; rm -rf "$TMP8"; trap - EXIT INT TERM

# ── Case 9: --kind records the kinds of the findings ─────────────────────────
printf '\n==> Case 9: --kind records the kinds of the findings\n'

TMP9="$(mktemp -d)"
trap 'cd "$OLD_DIR"; rm -rf "$TMP9"' EXIT INT TERM

# append_kinds DIR [ARG ...] — append one event with the arguments to
# $TMP9/DIR; sets _rc and _err9 (stderr).
append_kinds() {
  _dir9="${TMP9}/$1"
  shift
  _rc=0
  _err9="$(bash "$APPEND_SH" --slug kinds --flow standard --phase self_review \
    --verdict pass --source skill --events-dir "$_dir9" "$@" 2>&1 >/dev/null)" || _rc=$?
}

# kinds_event DIR FILTER — a jq filter over the events of append_kinds DIR.
kinds_event() {
  jq -cs "$2" "${TMP9}/$1/${DATE}-kinds.jsonl" 2>/dev/null || printf 'NO-EVENT'
}

# kind_refused NAME ERROR ARG ... — the arguments are refused with a message
# that has ERROR, and not even the events directory is made.
kind_refused() {
  _name9="$1"
  _want9="$2"
  shift 2
  append_kinds refused "$@"
  assert_eq "$_name9: exit 1" "1" "$_rc"
  case "$_err9" in
    *"$_want9"*) pass "$_name9: the error names it" ;;
    *) fail "$_name9: the error names it"; printf '    want: %s\n     got: %s\n' "$_want9" "$_err9" ;;
  esac
  assert_eq "$_name9: nothing written" "no" "$([ -e "${TMP9}/refused" ] && echo yes || echo no)"
}

DATE="$(date -u '+%Y-%m-%d')"
FORTY="abcdefghij-abcdefghij-abcdefghij-abcdefg"

append_kinds two --high 1 --low 2 --kind error-handling=2 --kind naming=1
assert_eq "9a. two kinds: exit 0" "0" "$_rc"
assert_eq "9b. finding_kinds holds each kind with its count" '{"error-handling":2,"naming":1}' "$(kinds_event two '.[0].finding_kinds')"
assert_eq "9c. schema stays 1" "1" "$(kinds_event two '.[0].schema')"
assert_eq "9d. the severity counts are as given" '{"critical":0,"high":1,"medium":0,"low":2}' "$(kinds_event two '.[0].findings')"

append_kinds none
assert_eq "9e. no --kind: no finding_kinds field" "false" "$(kinds_event none '.[0] | has("finding_kinds")')"

append_kinds long --kind "$FORTY=12"
assert_eq "9f. a kind of 40 characters" "{\"$FORTY\":12}" "$(kinds_event long '.[0].finding_kinds')"

append_kinds own --kind house-rule=1
assert_eq "9g. a kind that is not in the README's list" '{"house-rule":1}' "$(kinds_event own '.[0].finding_kinds')"

append_kinds part --kind stale-doc=1 --kind doc=2
assert_eq "9g2. a kind that is part of another is not a duplicate" '{"stale-doc":1,"doc":2}' "$(kinds_event part '.[0].finding_kinds')"

kind_refused "9h. a kind of 41 characters" "'${FORTY}h'" --kind "${FORTY}h=1"
for _bad in Naming error_handling 'error handling' -naming naming- error--handling n1 命名 ''; do
  kind_refused "9i. the kind \"$_bad\"" "Invalid kind for --kind: '$_bad'" --kind "$_bad=1"
done
for _bad in 0 -1 1.5 02 many '' '1=2'; do
  kind_refused "9j. the count \"$_bad\"" "Invalid count for --kind naming: '$_bad'" --kind "naming=$_bad"
done
kind_refused "9k. no count" "Invalid value for --kind: 'naming'" --kind naming
kind_refused "9l. an empty value" "Invalid value for --kind: ''" --kind ''
kind_refused "9m. two kinds in one value" "Invalid count for --kind naming" --kind 'naming=1
typo=1'
kind_refused "9n. a kind given twice" "'typo' is given more than once" --kind typo=1 --kind naming=1 --kind typo=2
kind_refused "9o. a good kind before a bad one" "Invalid kind for --kind: 'Typo'" --kind naming=1 --kind Typo=1

cd "$OLD_DIR"; rm -rf "$TMP9"; trap - EXIT INT TERM

# ── Summary ───────────────────────────────────────────────────────────────────
printf '\ninsights-append tests: %d passed, %d failed\n' "$PASS" "$FAIL"

if [ "$FAIL" -ne 0 ]; then
  exit 1
fi
exit 0
