#!/usr/bin/env sh
set -eu

# test-plan-visual.sh — scripts/plan-visual.sh open / shot / lint / digest.
# The opener and the browser are always stubs: no real browser starts.
#
# The script reads the opener and the browser from [plan_visual] in
# ralph.local.toml with `ralph config get`. The stand-in ralph of
# tests/lib/fake-ralph.sh answers instead, first on PATH, so the ralph and
# the ralph.local.toml of the caller never steer them.

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PLAN_VISUAL="${PROJECT_ROOT}/scripts/plan-visual.sh"
FAKE_RALPH="${PROJECT_ROOT}/tests/lib/fake-ralph.sh"
SH="$(command -v sh)"

_pass=0
_fail=0
_total=0
_tmp=""

cleanup() {
  if [ -n "$_tmp" ]; then
    rm -rf "$_tmp"
  fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

pass() {
  _total=$((_total + 1))
  _pass=$((_pass + 1))
  printf '  PASS: %s\n' "$1"
}

fail() {
  _total=$((_total + 1))
  _fail=$((_fail + 1))
  printf '  FAIL: %s\n' "$1"
}

assert_eq() {
  _desc="$1"
  _expected="$2"
  _actual="$3"
  if [ "$_expected" = "$_actual" ]; then
    pass "$_desc"
  else
    fail "$_desc"
    printf '    expected: %s\n    actual:   %s\n' "$_expected" "$_actual"
  fi
}

assert_ne() {
  _desc="$1"
  _unexpected="$2"
  _actual="$3"
  if [ "$_unexpected" != "$_actual" ]; then
    pass "$_desc"
  else
    fail "$_desc"
    printf '    both values: %s\n' "$_actual"
  fi
}

# assert_has_line <desc> <exact line> <file>
assert_has_line() {
  if [ -f "$3" ] && grep -Fxq -- "$2" "$3"; then
    pass "$1"
  else
    fail "$1"
    printf '    missing line: %s\n' "$2"
    if [ -f "$3" ]; then
      sed 's/^/    | /' "$3"
    else
      printf '    (no file: %s)\n' "$3"
    fi
  fi
}

# assert_contains <desc> <substring> <file>
assert_contains() {
  if [ -f "$3" ] && grep -Fq -- "$2" "$3"; then
    pass "$1"
  else
    fail "$1"
    printf '    missing text: %s\n' "$2"
    if [ -f "$3" ]; then
      sed 's/^/    | /' "$3"
    fi
  fi
}

# assert_not_contains <desc> <substring> <file>
assert_not_contains() {
  if [ -f "$3" ] && ! grep -Fq -- "$2" "$3"; then
    pass "$1"
  else
    fail "$1"
    printf '    unexpected text: %s\n' "$2"
    if [ -f "$3" ]; then
      sed 's/^/    | /' "$3"
    fi
  fi
}

assert_empty_file() {
  if [ ! -s "$2" ]; then
    pass "$1"
  else
    fail "$1"
    sed 's/^/    | /' "$2"
  fi
}

# assert_only_rule <desc> <rule> <file> — the file has at least one line and
# every line reports <rule> (": L<n>: ").
assert_only_rule() {
  if [ -s "$3" ] && ! grep -Fvq -- ": $2: " "$3"; then
    pass "$1"
  else
    fail "$1"
    printf '    expected only %s lines, got:\n' "$2"
    sed 's/^/    | /' "$3"
  fi
}

# assert_same_bytes <desc> <expected file> <actual file>
assert_same_bytes() {
  if cmp -s "$2" "$3"; then
    pass "$1"
  else
    fail "$1"
    printf '    %s differs from %s\n' "$3" "$2"
  fi
}

# run_pv <command...> — run with stdout in $_out, stderr in $_err, exit code
# in $_rc.
run_pv() {
  set +e
  "$@" >"$_out" 2>"$_err"
  _rc=$?
  set -e
}

# run_with <opener|browser> <value> <command...> — run_pv with the stand-in
# ralph answering plan_visual.<key> with <value>, as ralph prints a value
# set in ralph.local.toml, and with its log emptied first.
run_with() {
  fake_ralph_value "$_fake" "plan_visual.$1" "$2"
  fake_ralph_clear_calls "$_fake"
  shift 2
  run_pv "$@"
}

_tmp="$(mktemp -d)"
_tmp_abs="$(cd "$_tmp" && pwd)"
_out="$_tmp/stdout"
_err="$_tmp/stderr"
_rc=0

# shellcheck source=tests/lib/fake-ralph.sh
. "$FAKE_RALPH"
_fake="$_tmp/fake"
fake_ralph_install "$_fake"
# A case that sets no answer gets none for both keys, never a real browser.
fake_ralph_value "$_fake" plan_visual.opener none
fake_ralph_value "$_fake" plan_visual.browser none
PATH="$_fake:$PATH"
export PATH
# An older ralph, without `config get`.
_fake_old="$_tmp/fake-old"
fake_ralph_install "$_fake_old"
fake_ralph_old "$_fake_old"
# The script runs `ralph config get` in the root of its repository.
_root_p="$(cd "$PROJECT_ROOT" && pwd -P)"
# What ralph-config.sh and the stand-in run, for the cases whose PATH is only
# stub directories: a real open or xdg-open in /usr/bin must not be found.
mkdir -p "$_tmp/tools"
for _tool in mktemp cat sed grep rm; do
  ln -s "$(command -v "$_tool")" "$_tmp/tools/$_tool"
done

PV_STUB_LOG="$_tmp/stub.log"
export PV_STUB_LOG

_space_dir="$_tmp/dir with space"
mkdir -p "$_space_dir" "$_tmp/bin" "$_tmp/out"
_html="$_space_dir/page.html"
printf '<html><body>page</body></html>\n' > "$_html"
_html_abs="$_tmp_abs/dir with space/page.html"
_html_url="file://$_tmp_abs/dir%20with%20space/page.html"
_odd_html="$_space_dir/100% #1?.html"
printf '<html><body>odd</body></html>\n' > "$_odd_html"
_odd_url="file://$_tmp_abs/dir%20with%20space/100%25%20%231%3F.html"
_png="$_tmp/out/shot.png"
_png_abs="$_tmp_abs/out/shot.png"

# Stub opener: records its argument count and arguments, prints noise.
cat > "$_tmp/bin/stub-opener" <<'STUB'
#!/bin/sh
printf '%s\n' "$#" > "$PV_STUB_LOG"
printf '%s\n' "$@" >> "$PV_STUB_LOG"
echo "opener noise on stdout"
STUB
cat > "$_tmp/bin/failing-opener" <<'STUB'
#!/bin/sh
exit 3
STUB
# Stub browser: records its arguments and writes the --screenshot target.
cat > "$_tmp/bin/stub-browser" <<'STUB'
#!/bin/sh
: > "$PV_STUB_LOG"
_target=""
for _arg in "$@"; do
  printf '%s\n' "$_arg" >> "$PV_STUB_LOG"
  case "$_arg" in
    --screenshot=*) _target="${_arg#--screenshot=}" ;;
  esac
done
echo "browser noise on stdout"
echo "browser noise on stderr" >&2
printf 'PNG' > "$_target"
STUB
# Stub browser that exits 0 without writing the PNG.
cat > "$_tmp/bin/silent-browser" <<'STUB'
#!/bin/sh
echo "stub browser failure detail" >&2
exit 0
STUB
chmod +x "$_tmp/bin/stub-opener" "$_tmp/bin/failing-opener" "$_tmp/bin/stub-browser" "$_tmp/bin/silent-browser"
printf '#!/bin/sh\n' > "$_tmp/bin/not-executable"

# PATH-only directories for the OS-default opener resolution.
mkdir -p "$_tmp/path-darwin" "$_tmp/path-linux" "$_tmp/path-bare"
printf '#!/bin/sh\necho Darwin\n' > "$_tmp/path-darwin/uname"
cp "$_tmp/bin/stub-opener" "$_tmp/path-darwin/open"
printf '#!/bin/sh\necho Linux\n' > "$_tmp/path-linux/uname"
cp "$_tmp/bin/stub-opener" "$_tmp/path-linux/xdg-open"
printf '#!/bin/sh\necho Linux\n' > "$_tmp/path-bare/uname"
chmod +x "$_tmp/path-darwin/uname" "$_tmp/path-darwin/open" "$_tmp/path-linux/uname" "$_tmp/path-linux/xdg-open" "$_tmp/path-bare/uname"

printf '==> usage\n'
run_pv "$PLAN_VISUAL"
assert_eq "no args exits 1" 1 "$_rc"
assert_contains "no args prints usage on stderr" "Usage:" "$_err"
assert_empty_file "no args prints nothing on stdout" "$_out"
run_pv "$PLAN_VISUAL" --help
assert_eq "--help exits 0" 0 "$_rc"
assert_contains "--help prints usage on stdout" "Usage:" "$_out"
assert_contains "--help documents [plan_visual].opener" "[plan_visual].opener" "$_out"
assert_contains "--help documents [plan_visual].browser" "[plan_visual].browser" "$_out"
assert_contains "--help documents that ticked boxes keep the digest" '"- [x]" or "- [X]" box' "$_out"
# /plan tells an old helper apart by this exact line.
assert_contains "--help lists the lint subcommand" "  scripts/plan-visual.sh lint <html>" "$_out"
run_pv "$PLAN_VISUAL" bogus
assert_eq "unknown subcommand exits 1" 1 "$_rc"
assert_contains "unknown subcommand prints usage on stderr" "Usage:" "$_err"
run_pv "$PLAN_VISUAL" open
assert_eq "open without a file exits 1" 1 "$_rc"
run_pv "$PLAN_VISUAL" shot "$_html"
assert_eq "shot without a png path exits 1" 1 "$_rc"
run_pv "$PLAN_VISUAL" digest
assert_eq "digest without a plan exits 1" 1 "$_rc"
assert_eq "usage errors and --help do not run ralph" "" "$(fake_ralph_calls "$_fake")"

printf '==> open\n'
rm -f "$PV_STUB_LOG"
run_with opener "$_tmp/bin/stub-opener" "$PLAN_VISUAL" open "$_tmp/missing.html"
assert_eq "missing file exits 1" 1 "$_rc"
assert_contains "missing file is named on stderr" "missing.html" "$_err"
if [ ! -e "$PV_STUB_LOG" ]; then
  pass "missing file does not run the opener"
else
  fail "missing file does not run the opener"
fi
assert_eq "missing file does not run ralph" "" "$(fake_ralph_calls "$_fake")"

rm -f "$PV_STUB_LOG"
run_with opener "$_tmp/bin/stub-opener" "$PLAN_VISUAL" open "$_html"
assert_eq "stub opener exits 0" 0 "$_rc"
assert_eq "stdout is only the absolute path (opener stdout kept off it)" "$_html_abs" "$(cat "$_out")"
assert_eq "opener gets exactly one argument" 1 "$(sed -n 1p "$PV_STUB_LOG")"
assert_eq "opener gets the absolute path" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG")"
assert_eq "open reads plan_visual.opener once, and nothing else, in the script's repository root" "$_root_p|config get plan_visual.opener" "$(fake_ralph_calls "$_fake")"

rm -f "$PV_STUB_LOG"
_saved_pwd="$(pwd)"
cd "$_space_dir"
run_with opener "$_tmp/bin/stub-opener" "$PLAN_VISUAL" open page.html
cd "$_saved_pwd"
assert_eq "relative path exits 0" 0 "$_rc"
assert_eq "relative path is printed as absolute" "$_html_abs" "$(cat "$_out")"
assert_eq "relative path reaches the opener as absolute" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG")"
assert_eq "open run from another directory reads the setting in the script's repository root" "$_root_p|config get plan_visual.opener" "$(fake_ralph_calls "$_fake")"

run_with opener none "$PLAN_VISUAL" open "$_html"
assert_eq "[plan_visual].opener none exits 0" 0 "$_rc"
assert_eq "[plan_visual].opener none prints the path" "$_html_abs" "$(cat "$_out")"
assert_contains "[plan_visual].opener none notes it on stderr" "could not open a browser ([plan_visual].opener is none); open the path above manually" "$_err"

run_with opener "$_tmp/bin/failing-opener" "$PLAN_VISUAL" open "$_html"
assert_eq "failing opener still exits 0" 0 "$_rc"
assert_eq "failing opener still prints the path" "$_html_abs" "$(cat "$_out")"
assert_contains "failing opener notes it on stderr" "open the path above manually" "$_err"

# The environment variables that earlier versions read change nothing.
rm -f "$PV_STUB_LOG"
run_with opener "$_tmp/bin/stub-opener" env RALPH_PLAN_VISUAL_OPENER=none "$PLAN_VISUAL" open "$_html"
assert_eq "RALPH_PLAN_VISUAL_OPENER=none does not stop the opener of [plan_visual].opener" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_not_contains "RALPH_PLAN_VISUAL_OPENER=none adds no note on stderr" "open the path above manually" "$_err"
rm -f "$PV_STUB_LOG"
run_with opener none env RALPH_PLAN_VISUAL_OPENER="$_tmp/bin/stub-opener" "$PLAN_VISUAL" open "$_html"
if [ ! -e "$PV_STUB_LOG" ]; then
  pass "RALPH_PLAN_VISUAL_OPENER does not override [plan_visual].opener none"
else
  fail "RALPH_PLAN_VISUAL_OPENER does not override [plan_visual].opener none"
fi
assert_contains "RALPH_PLAN_VISUAL_OPENER beside [plan_visual].opener none still notes none" "([plan_visual].opener is none)" "$_err"

# An empty [plan_visual].opener (not set) means the OS default, silently.
fake_ralph_value "$_fake" plan_visual.opener ""
rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-darwin:$_tmp/tools:$_fake" "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "Darwin default opener exits 0" 0 "$_rc"
assert_eq "Darwin default opener is open" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_not_contains "an empty [plan_visual].opener writes no note of ralph-config.sh" "ralph-config.sh" "$_err"

rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-linux:$_tmp/tools:$_fake" "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "non-Darwin default opener exits 0" 0 "$_rc"
assert_eq "non-Darwin default opener is xdg-open" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"

run_pv env PATH="$_tmp/path-bare:$_tmp/tools:$_fake" "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "no opener on PATH exits 0" 0 "$_rc"
assert_eq "no opener on PATH prints the path" "$_html_abs" "$(cat "$_out")"
assert_contains "no opener on PATH notes it on stderr" "open the path above manually" "$_err"

# No ralph on PATH (exit 127), as in CI: the OS default, silently, and the
# environment variable still changes nothing.
rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-darwin:$_tmp/tools" RALPH_PLAN_VISUAL_OPENER=none "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "no ralph on PATH exits 0" 0 "$_rc"
assert_eq "no ralph on PATH opens with the OS default" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_not_contains "no ralph on PATH writes no note of ralph-config.sh" "ralph-config.sh" "$_err"

# A ralph without `config get`: the OS default, silently.
fake_ralph_clear_calls "$_fake_old"
rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-darwin:$_tmp/tools:$_fake_old" "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "an older ralph exits 0" 0 "$_rc"
assert_eq "an older ralph opens with the OS default" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_not_contains "an older ralph writes no note of ralph-config.sh" "ralph-config.sh" "$_err"
assert_eq "the older ralph was asked for plan_visual.opener" "$_root_p|config get plan_visual.opener" "$(fake_ralph_calls "$_fake_old")"

# A ralph.local.toml that fails validation (exit 3): one line from
# ralph_setting, then the OS default.
_invalid='config get: ralph.toml: cannot be read or is invalid: [plan_visual].browser "a b" must be "", "none", or an absolute path'
fake_ralph_fail "$_fake" plan_visual.opener 3 "$_invalid"
rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-darwin:$_tmp/tools:$_fake" "$SH" "$PLAN_VISUAL" open "$_html"
assert_eq "an invalid ralph.local.toml exits 0" 0 "$_rc"
assert_eq "an invalid ralph.local.toml opens with the OS default" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_has_line "an invalid ralph.local.toml is noted on stderr" "ralph-config.sh: ralph config get plan_visual.opener exited 3 ($_invalid); using the empty default" "$_err"
assert_eq "an invalid ralph.local.toml is noted in one line" 1 "$(grep -c 'ralph-config.sh' "$_err" || true)"
fake_ralph_value "$_fake" plan_visual.opener none

# A copy of plan-visual.sh with no ralph-config.sh next to it (a partial
# copy of the scripts): there is no setting to read, so ralph is not asked
# (it would answer none) and the empty default, the OS opener, applies.
mkdir -p "$_tmp/lone/scripts"
cp "$PLAN_VISUAL" "$_tmp/lone/scripts/plan-visual.sh"
fake_ralph_clear_calls "$_fake"
rm -f "$PV_STUB_LOG"
run_pv env PATH="$_tmp/path-darwin:$_tmp/tools:$_fake" "$SH" "$_tmp/lone/scripts/plan-visual.sh" open "$_html"
assert_eq "no ralph-config.sh next to the script: open exits 0" 0 "$_rc"
assert_eq "no ralph-config.sh next to the script: open prints the path" "$_html_abs" "$(cat "$_out")"
assert_eq "no ralph-config.sh next to the script: open uses the OS default" "$_html_abs" "$(sed -n 2p "$PV_STUB_LOG" 2>/dev/null || true)"
assert_eq "no ralph-config.sh next to the script: stderr holds only the opener's output" "opener noise on stdout" "$(cat "$_err")"
assert_eq "no ralph-config.sh next to the script: ralph is not asked" "" "$(fake_ralph_calls "$_fake")"

printf '==> shot\n'
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_tmp/missing.html" "$_png"
assert_eq "missing html exits 1" 1 "$_rc"

run_with browser none "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "[plan_visual].browser none exits 2" 2 "$_rc"
assert_contains "[plan_visual].browser none says so on stderr" "no browser: [plan_visual].browser is none" "$_err"

run_with browser "$_tmp/bin/not-executable" "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "non-executable browser path exits 2" 2 "$_rc"
assert_contains "non-executable browser path is named on stderr" "[plan_visual].browser is not an executable file: $_tmp/bin/not-executable" "$_err"

run_with browser "$_tmp/bin" "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "directory as browser path exits 2" 2 "$_rc"

rm -f "$PV_STUB_LOG" "$_png"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --fragment overview --width 1150 --height 470 --scale 2
assert_eq "stub browser exits 0" 0 "$_rc"
assert_eq "shot reads plan_visual.browser once, and nothing else, in the script's repository root" "$_root_p|config get plan_visual.browser" "$(fake_ralph_calls "$_fake")"
assert_eq "stdout is only the absolute png path" "$_png_abs" "$(cat "$_out")"
if [ -s "$_png" ]; then
  pass "png is written"
else
  fail "png is written"
fi
assert_empty_file "browser noise is hidden on success" "$_err"
assert_has_line "browser gets --headless=new" "--headless=new" "$PV_STUB_LOG"
assert_has_line "browser gets --window-size=W,H" "--window-size=1150,470" "$PV_STUB_LOG"
assert_has_line "browser gets --force-device-scale-factor=N" "--force-device-scale-factor=2" "$PV_STUB_LOG"
assert_has_line "browser gets the absolute --screenshot target" "--screenshot=$_png_abs" "$PV_STUB_LOG"
assert_has_line "file URL encodes the space and carries #fragment" "$_html_url#overview" "$PV_STUB_LOG"

rm -f "$PV_STUB_LOG" "$_png"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "defaults exit 0" 0 "$_rc"
assert_has_line "default window size is 1200,3000" "--window-size=1200,3000" "$PV_STUB_LOG"
assert_has_line "default scale is 1" "--force-device-scale-factor=1" "$PV_STUB_LOG"
assert_has_line "no --fragment means no #" "$_html_url" "$PV_STUB_LOG"

rm -f "$PV_STUB_LOG" "$_png"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --fragment '#overview'
assert_has_line "--fragment with a leading # does not double it" "$_html_url#overview" "$PV_STUB_LOG"

rm -f "$PV_STUB_LOG" "$_png"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_odd_html" "$_png"
assert_eq "html name with % # ? exits 0" 0 "$_rc"
assert_has_line "file URL encodes % first, then space, # and ?" "$_odd_url" "$PV_STUB_LOG"

printf 'stale\n' > "$_png"
run_with browser "$_tmp/bin/silent-browser" "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "browser that writes nothing exits 1 (stale png ignored)" 1 "$_rc"
assert_empty_file "browser that writes nothing prints no path" "$_out"
assert_contains "browser output is shown on failure" "stub browser failure detail" "$_err"

run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_tmp/no-such-dir/shot.png"
assert_eq "missing output directory exits 1" 1 "$_rc"

# The environment variables that earlier versions read change nothing.
rm -f "$PV_STUB_LOG" "$_png"
run_with browser "$_tmp/bin/stub-browser" env RALPH_PLAN_VISUAL_BROWSER=none "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "RALPH_PLAN_VISUAL_BROWSER=none does not stop the browser of [plan_visual].browser (exit 0)" 0 "$_rc"
assert_has_line "RALPH_PLAN_VISUAL_BROWSER=none: the browser of [plan_visual].browser takes the shot" "--screenshot=$_png_abs" "$PV_STUB_LOG"
rm -f "$PV_STUB_LOG" "$_png"
run_with browser none env RALPH_PLAN_VISUAL_BROWSER="$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png"
assert_eq "RALPH_PLAN_VISUAL_BROWSER does not override [plan_visual].browser none (exit 2)" 2 "$_rc"
if [ ! -e "$PV_STUB_LOG" ]; then
  pass "RALPH_PLAN_VISUAL_BROWSER beside [plan_visual].browser none starts no browser"
else
  fail "RALPH_PLAN_VISUAL_BROWSER beside [plan_visual].browser none starts no browser"
fi

# An empty [plan_visual].browser (not set) and no ralph on PATH mean
# detection: a google-chrome stand-in on PATH. Detection looks in
# /Applications before PATH and would start a browser there for real, so
# these cases are skipped where one is installed.
if [ -x "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" ] || [ -x "/Applications/Chromium.app/Contents/MacOS/Chromium" ]; then
  printf '  SKIP: browser detection (a browser in /Applications would start)\n'
else
  mkdir -p "$_tmp/path-chrome"
  cp "$_tmp/bin/stub-browser" "$_tmp/path-chrome/google-chrome"
  fake_ralph_value "$_fake" plan_visual.browser ""
  rm -f "$PV_STUB_LOG" "$_png"
  run_pv env PATH="$_tmp/path-chrome:$_tmp/tools:$_fake" "$SH" "$PLAN_VISUAL" shot "$_html" "$_png"
  assert_eq "an empty [plan_visual].browser detects the browser (exit 0)" 0 "$_rc"
  assert_has_line "an empty [plan_visual].browser: the detected browser takes the shot" "--screenshot=$_png_abs" "$PV_STUB_LOG"
  assert_empty_file "an empty [plan_visual].browser writes nothing on stderr" "$_err"
  rm -f "$PV_STUB_LOG" "$_png"
  run_pv env PATH="$_tmp/path-chrome:$_tmp/tools" RALPH_PLAN_VISUAL_BROWSER=none "$SH" "$PLAN_VISUAL" shot "$_html" "$_png"
  assert_eq "no ralph on PATH detects the browser (exit 0)" 0 "$_rc"
  assert_has_line "no ralph on PATH: the detected browser takes the shot" "--screenshot=$_png_abs" "$PV_STUB_LOG"
  assert_empty_file "no ralph on PATH writes nothing on stderr" "$_err"
  fake_ralph_value "$_fake" plan_visual.browser none
fi

# A bad <png> must be rejected before the browser could write over <html>.
_html_orig="$_tmp/page.html.orig"
cp "$_html" "$_html_orig"
_html_as_png="$_space_dir/page-as.png"
cp "$_html" "$_html_as_png"
rm -f "$PV_STUB_LOG"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" ""
assert_eq "empty png path exits 1" 1 "$_rc"
assert_contains "empty png path prints usage on stderr" "Usage:" "$_err"
assert_same_bytes "empty png path leaves the html untouched" "$_html_orig" "$_html"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_html"
assert_eq "png path not ending in .png (the html itself) exits 1" 1 "$_rc"
assert_contains "png path not ending in .png is named on stderr" "must end in .png" "$_err"
assert_same_bytes "png path not ending in .png leaves the html untouched" "$_html_orig" "$_html"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html_as_png" "$_tmp/dir with space/../dir with space/page-as.png"
assert_eq "png path resolving to the html exits 1" 1 "$_rc"
assert_contains "png path resolving to the html says so on stderr" "same file as the input html" "$_err"
assert_same_bytes "png path resolving to the html leaves the html untouched" "$_html_orig" "$_html_as_png"
if [ ! -e "$PV_STUB_LOG" ]; then
  pass "rejected png paths do not start the browser"
else
  fail "rejected png paths do not start the browser"
fi
assert_eq "a rejected png path does not run ralph" "" "$(fake_ralph_calls "$_fake")"

rm -f "$PV_STUB_LOG"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_tmp/out/upper.PNG"
assert_eq "upper-case .PNG is accepted" 0 "$_rc"
assert_has_line "upper-case .PNG reaches the browser" "--screenshot=$_tmp_abs/out/upper.PNG" "$PV_STUB_LOG"

rm -f "$PV_STUB_LOG"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --width abc
assert_eq "non-numeric width exits 1" 1 "$_rc"
if [ ! -e "$PV_STUB_LOG" ]; then
  pass "invalid width does not start the browser"
else
  fail "invalid width does not start the browser"
fi
assert_eq "invalid width does not run ralph" "" "$(fake_ralph_calls "$_fake")"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --width 0
assert_eq "zero width exits 1" 1 "$_rc"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --height -5
assert_eq "negative height exits 1" 1 "$_rc"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --scale 1.5
assert_eq "fractional scale exits 1" 1 "$_rc"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --width
assert_eq "option without a value exits 1" 1 "$_rc"
run_with browser "$_tmp/bin/stub-browser" "$PLAN_VISUAL" shot "$_html" "$_png" --bogus 1
assert_eq "unknown option exits 1" 1 "$_rc"

printf '==> lint\n'
fake_ralph_clear_calls "$_fake"
# Parts of a page in the plain-figure layout that passes lint; each case below
# swaps, moves, or drops one part. Its figures in order: overview, easy-2,
# detail-overview, detail-2, and one without an id (figure#5).
_pg_head='<!doctype html>
<html lang="ja">
<head>
<meta charset="utf-8">
<title>Plan visual review: sample</title>
<style>
  body:has(figure:target) > figure:not(:target) { display: none; }
  .mono { font-family: ui-monospace, monospace; }
</style>
<!-- <figure id="overview"> inside a comment is not a tag -->
</head>
<body>
<main>
  <div class="chrome"><h1>見出し</h1><div class="meta"><code>docs/plans/active/sample.md</code></div></div>'
_pg_overview='  <figure class="easy" id="overview">
    <h2>承認する人は、上の図だけで決められる</h2>
    <svg viewBox="0 0 1080 330" role="img" aria-label="今は読み解いてから決める。これからは図を読んで決める。">
      <rect class="n-old"/><rect class="n-old"/><rect class="n-new"/><rect class="box n-new"/><rect class="n-fail"/>
      <text x="20" y="92" class="t-row now">今</text>
    </svg>
    <div class="foot"><p class="words">人が打つのは /director と ralph org stop --all。1/3 が終わったら見る。</p><span class="made nomono">S1・S2 で作る</span></div>
  </figure>'
_pg_easy2='  <figure class="easy" id="easy-2">
    <h2>決まりは機械で確かめる</h2>
    <svg viewBox="0 0 1080 180" role="img" aria-label="書く、確かめる、見せる">
      <style>.t { font: 13px/1.4 sans-serif; }</style>
      <rect class="n-old"/><rect class="n-new"/>
    </svg>
  </figure>'
_pg_before='  <section class="before chrome">
    <h2>承認の前に</h2>
    <ul><li>3 回に分けて作ります</li></ul>
  </section>'
_pg_fold_open='  <details class="deep">
    <summary>くわしい図</summary>
    <div class="chrome"><code>scripts/plan-visual.sh</code> と <span class="mono">workspace_created</span></div>'
_pg_details='    <figure id="detail-overview">
      <h3>詳細 1</h3>
      <svg viewBox="0 0 1080 420" role="img" aria-label="変わるファイル"><text class="mono">internal/org/x.go</text></svg>
    </figure>
    <figure id="detail-2"><h3>詳細 2</h3><details><summary>入れ子</summary>中身</details></figure>
    <figure><h3>詳細 3</h3></figure>
    <p class="out chrome">この図にないもの: なし</p>'
_pg_fold_close='  </details>'

# write_page <file> <part>... — the head, the parts, then the closing tags.
write_page() {
  _page="$1"
  shift
  {
    printf '%s\n' "$_pg_head"
    printf '%s\n' "$@"
    printf '%s\n' '</main>' '</body>' '</html>'
  } > "$_page"
}

# lint_case <name> <part>... — write $_tmp/lint-<name>.html with write_page
# and lint it.
lint_case() {
  _case_page="$_tmp/lint-$1.html"
  shift
  write_page "$_case_page" "$@"
  run_pv "$PLAN_VISUAL" lint "$_case_page"
}

lint_case good "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
_good="$_case_page"
assert_eq "good page exits 0 (/director, --all, 1/3, class nomono, and a style body in an easy figure; paths, <code> and mono in the fold)" 0 "$_rc"
assert_empty_file "good page prints no finding" "$_out"
assert_empty_file "good page prints nothing on stderr" "$_err"

_ov_id_first="$(printf '%s\n' "$_pg_overview" | sed 's/<figure class="easy" id="overview">/<figure id="overview" class="easy">/')"
lint_case id-first "$_ov_id_first" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_contains "id-first fixture really has id before class" '<figure id="overview" class="easy">' "$_case_page"
assert_eq "id before class in the overview tag exits 0" 0 "$_rc"
assert_empty_file "id before class prints no finding" "$_out"

sed "s/\"/'/g" "$_good" > "$_tmp/lint-single.html"
assert_contains "single-quote fixture really uses single quotes" "<figure class='easy' id='overview'>" "$_tmp/lint-single.html"
run_pv "$PLAN_VISUAL" lint "$_tmp/lint-single.html"
assert_eq "single-quoted attributes exit 0" 0 "$_rc"
assert_empty_file "single-quoted attributes print no finding" "$_out"

_ov_split='  <figure
      class="easy"
      id="overview">
    <h2>承認する人は、上の図だけで決められる</h2>
    <svg viewBox="0 0 1080 330"
         role="img"
         aria-label="今 -> これから">
      <rect class="n-new"/>
    </svg>
  </figure>'
lint_case split "$_ov_split" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "start tags split over lines exit 0" 0 "$_rc"
assert_empty_file "start tags split over lines print no finding" "$_out"

_ov_gt='  <figure data-note="a > b" class="easy" id="overview">
    <h2>見出し</h2>
    <svg viewBox="0 0 10 10" aria-label="図"><rect class="n-new"/></svg>
  </figure>'
lint_case quoted-gt "$_ov_gt" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "a > inside a quoted value does not end the tag" 0 "$_rc"
assert_empty_file "a > inside a quoted value prints no finding" "$_out"

# Reading the last id gives two overviews (L1), the last class a figure that
# is not easy (L6), and the last aria-label an empty one (L4).
_easy2_twice='  <figure id="easy-2" id="overview" class="easy" class="words">
    <h2>見出し</h2>
    <svg viewBox="0 0 10 10" aria-label="図" aria-label=""><rect class="n-new"/></svg>
  </figure>'
lint_case attr-twice "$_pg_overview" "$_easy2_twice" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "the first of a repeated id, class, and aria-label wins (exit 0)" 0 "$_rc"
assert_empty_file "a repeated id, class, and aria-label print no finding" "$_out"

# awk would take a bare a=b.html operand for an assignment and read stdin.
cp "$_good" "$_tmp/a=b.html"
_saved_pwd="$(pwd)"
cd "$_tmp"
run_pv "$PLAN_VISUAL" lint a=b.html </dev/null
cd "$_saved_pwd"
assert_eq "a relative file name with = is read as the file" 0 "$_rc"
assert_empty_file "a relative file name with = prints no finding" "$_out"

# L1
_ov_renamed="$(printf '%s\n' "$_pg_overview" | sed 's/id="overview"/id="easy-1"/')"
lint_case l1-missing "$_ov_renamed" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "no id=overview exits 1" 1 "$_rc"
assert_has_line "no id=overview is reported (the one in a comment does not count)" 'page: L1: no element has id="overview"' "$_out"
assert_only_rule "no id=overview breaks only L1" L1 "$_out"

_before_ov="$(printf '%s\n' "$_pg_before" | sed 's/<section class="before chrome">/<section class="before chrome" id="overview">/')"
lint_case l1-section "$_ov_renamed" "$_pg_easy2" "$_before_ov" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "id=overview on a section exits 1" 1 "$_rc"
assert_has_line "id=overview on a section is reported" 'overview: L1: id="overview" is on <section>, not on <figure class="easy">' "$_out"
assert_only_rule "id=overview on a section breaks only L1" L1 "$_out"

_easy2_ov="$(printf '%s\n' "$_pg_easy2" | sed 's/id="easy-2"/id="overview"/')"
lint_case l1-two "$_pg_overview" "$_easy2_ov" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "two id=overview exit 1" 1 "$_rc"
assert_has_line "two id=overview are reported" 'page: L1: 2 elements have id="overview", expected 1' "$_out"
assert_only_rule "two id=overview break only L1" L1 "$_out"

lint_case l1-comment '  <!-- a > b <figure class="easy" id="overview"> -->' "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "a > inside a comment does not end it (exit 0)" 0 "$_rc"
assert_empty_file "an id=overview after a > inside a comment prints no finding" "$_out"

# The page layout before this rule: overview is not easy, no fold.
_old_page='  <figure id="overview">
    <h2>全体図</h2>
    <svg viewBox="0 0 1080 420" aria-label="全体"><text class="mono">internal/org/x.go</text></svg>
  </figure>
  <figure id="detail-1"><h3>詳細 1</h3></figure>'
lint_case old "$_old_page"
assert_eq "old-format page exits 1" 1 "$_rc"
assert_has_line "old-format page is reported under L1" 'overview: L1: the id="overview" figure lacks class easy' "$_out"
assert_has_line "a page without an easy figure is reported under L2" 'page: L2: 0 easy figures (<figure class="easy">), expected 1 to 3' "$_out"

# L2
_easy3="$(printf '%s\n' "$_pg_easy2" | sed 's/id="easy-2"/id="easy-3"/')"
_easy4="$(printf '%s\n' "$_pg_easy2" | sed 's/id="easy-2"/id="easy-4"/')"
lint_case l2-four "$_pg_overview" "$_pg_easy2" "$_easy3" "$_easy4" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "four easy figures exit 1" 1 "$_rc"
assert_has_line "four easy figures are reported" 'page: L2: 4 easy figures (<figure class="easy">), expected 1 to 3' "$_out"
assert_only_rule "four easy figures break only L2" L2 "$_out"

lint_case l2-fold "$_pg_overview" "$_pg_before" "$_pg_fold_open" "$_easy3" "$_pg_details" "$_pg_fold_close"
assert_eq "an easy figure inside the fold exits 1" 1 "$_rc"
assert_has_line "an easy figure inside the fold is reported" 'easy-3: L2: easy figure inside the fold' "$_out"
assert_only_rule "an easy figure inside the fold breaks only L2" L2 "$_out"

# L3
_easy2_l3='  <figure class="easy" id="easy-2">
    <h2>決まりは機械で確かめる</h2>
    <svg viewBox="0 0 1080 180" role="img" aria-label="書く">
      <rect class="n-old"/><text class="label mono">x</text>
    </svg>
    <p>internal/org を直す。S1/S2 で作る。plan-visual/&lt;slug&gt;.html に書く。README.md も。workspace_created を出す。<code>x</code></p>
  </figure>'
lint_case l3 "$_pg_overview" "$_easy2_l3" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "code-like text in an easy figure exits 1" 1 "$_rc"
assert_has_line "class mono is reported" 'easy-2: L3: class mono on <text>' "$_out"
assert_has_line "<code> is reported" 'easy-2: L3: <code> element' "$_out"
assert_has_line "a path is reported with the word" 'easy-2: L3: path-like text: internal/org' "$_out"
assert_has_line "S1/S2 is reported as path-like" 'easy-2: L3: path-like text: S1/S2' "$_out"
assert_has_line "&lt;slug&gt;.html is reported by its extension" 'easy-2: L3: file extension: plan-visual/&lt;slug&gt;.html' "$_out"
assert_has_line "README.md is reported by its extension" 'easy-2: L3: file extension: README.md' "$_out"
assert_has_line "a snake_case word is reported" 'easy-2: L3: snake_case identifier: workspace_created' "$_out"
assert_eq "code-like text gives exactly these 7 findings" 7 "$(wc -l < "$_out" | tr -d ' ')"
assert_only_rule "code-like text breaks only L3" L3 "$_out"

# Words that inline tags split: easy-2 opened up to its svg, then the lines
# under test.
_easy2_open='  <figure class="easy" id="easy-2">
    <h2>決まりは機械で確かめる</h2>
    <svg viewBox="0 0 1080 180" role="img" aria-label="書く">
      <rect class="n-old"/>'
lint_case l3-inline "$_pg_overview" "$_easy2_open" \
  '      <text x="20" y="40">internal/<tspan>org</tspan> を直す</text>' \
  '      <text x="20" y="60">workspace<tspan class="x">_created</tspan> を出す</text>' \
  '      <text x="20" y="80">docs<tspan dy="2">/plans</tspan> と scripts<tspan font-weight="700" dx='"'4'"'>/foo</tspan></text>' \
  '      <text x="20" y="100"><tspan x="20" y="100">lib</tspan>/util</text>' \
  '    </svg>' '  </figure>' "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "words split by inline tspan tags exit 1" 1 "$_rc"
assert_has_line "a path split by a tspan is reported whole" 'easy-2: L3: path-like text: internal/org' "$_out"
assert_has_line "a snake_case word split by a tspan (class x is not an x attribute) is reported" 'easy-2: L3: snake_case identifier: workspace_created' "$_out"
assert_has_line "a tspan with dy continues the path" 'easy-2: L3: path-like text: docs/plans' "$_out"
assert_has_line "a tspan with a single-quoted dx after another attribute continues the path" 'easy-2: L3: path-like text: scripts/foo' "$_out"
assert_has_line "the end of a tspan with x and y does not split the word after it" 'easy-2: L3: path-like text: lib/util' "$_out"
assert_eq "split words give exactly these 5 findings" 5 "$(wc -l < "$_out" | tr -d ' ')"
assert_only_rule "split words break only L3" L3 "$_out"

# Each inline tag joins the words at its start and at its end.
_inline_ps=""
for _t in tspan a b i em strong span small sub sup; do
  _inline_ps="$_inline_ps
    <p>in<$_t>/$_t</$_t>/end と</p>"
done
lint_case l3-inline-each "$_pg_overview" "$_easy2_open" '    </svg>' "$_inline_ps" '  </figure>' "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "a path split by each inline tag exits 1" 1 "$_rc"
for _t in tspan a b i em strong span small sub sup; do
  assert_has_line "<$_t> and </$_t> do not split a word" "easy-2: L3: path-like text: in/$_t/end" "$_out"
done
assert_eq "each inline tag gives exactly one finding" 10 "$(wc -l < "$_out" | tr -d ' ')"

lint_case l3-split "$_pg_overview" "$_easy2_open" \
  '      <text x="20" y="40">run</text><text x="80" y="40">/director</text>' \
  '      <text x="20" y="60">foo<tspan x="40" dy="20">/bar</tspan></text>' \
  '      <text x="20" y="120">baz<tspan class="t" y='"'140'"'>/qux</tspan></text>' \
  '    </svg>' '    <p class="words">a<br>/director</p>' '  </figure>' "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "separate <text> elements, a tspan with x or y, and <br> split words (exit 0)" 0 "$_rc"
assert_empty_file "separate <text> elements, a tspan with x or y, and <br> print no finding" "$_out"

# lint_words <name> <line>... — lint_case with the lines under the svg of
# easy-2.
lint_words() {
  _words_name="$1"
  shift
  lint_case "$_words_name" "$_pg_overview" "$_easy2_open" '    </svg>' "$@" '  </figure>' "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
}

lint_words l3-inline-x '    <p>in<span x="1">/x</span> and</p>'
assert_eq "a path split by a span with x exits 1" 1 "$_rc"
assert_has_line "x on an inline tag other than tspan does not split a word" 'easy-2: L3: path-like text: in/x' "$_out"

lint_words l3-repeat \
  '    <p>internal/org を直す。internal/org を見る。</p>' \
  '    <p><b class="mono">x</b> と <b class="mono">y</b></p>'
assert_eq "a repeated path and a repeated class mono exit 1" 1 "$_rc"
assert_has_line "a repeated path is reported" 'easy-2: L3: path-like text: internal/org' "$_out"
assert_has_line "a repeated class mono is reported" 'easy-2: L3: class mono on <b>' "$_out"
assert_eq "each repeated finding is printed once" 2 "$(wc -l < "$_out" | tr -d ' ')"

# lint reads the page as it is written (diagrams.md, "What lint does not
# check"): each of these pages shows internal/org or a <code> element in the
# browser and passes.
lint_words l3-reference '    <p>internal&#47;org と internal&#x2F;org と internal&sol;org</p>'
assert_eq "a / written as a character reference is not decoded (exit 0)" 0 "$_rc"
assert_empty_file "a / written as a character reference prints no finding" "$_out"
lint_words l3-upper-case '    <p><CODE>x</CODE> と internal/<SPAN>org</SPAN></p>'
assert_eq "tag names in upper case are not read (exit 0)" 0 "$_rc"
assert_empty_file "tag names in upper case print no finding" "$_out"
lint_words l3-comment '    <p>internal/<!-- c -->org</p>'
assert_eq "a comment splits a word (exit 0)" 0 "$_rc"
assert_empty_file "a word split by a comment prints no finding" "$_out"

# L4
_easy2_l4='  <figure class="easy" id="easy-2">
    <h3>見出しが h3</h3>
    <svg viewBox="0 0 1080 180" role="img" aria-label="">
      <rect class="n-old"/><rect class="n-old"/><rect class="n-new"/><rect class="n-new"/><rect class="n-fail"/><g class="group n-new"></g>
    </svg>
  </figure>'
lint_case l4 "$_pg_overview" "$_easy2_l4" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "an easy figure with 6 boxes, no h2, and an empty aria-label exits 1" 1 "$_rc"
assert_has_line "6 boxes are reported" 'easy-2: L4: 6 boxes (class n-*), at most 5' "$_out"
assert_has_line "a missing h2 is reported" 'easy-2: L4: no <h2> heading' "$_out"
assert_has_line "an empty aria-label is reported" 'easy-2: L4: no <svg> with a non-empty aria-label' "$_out"
assert_only_rule "6 boxes, no h2, and an empty aria-label break only L4" L4 "$_out"

_easy2_noaria="$(printf '%s\n' "$_pg_easy2" | sed 's/ aria-label="[^"]*"//')"
lint_case l4-noaria "$_pg_overview" "$_easy2_noaria" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "an svg without aria-label exits 1" 1 "$_rc"
assert_has_line "an svg without aria-label is reported" 'easy-2: L4: no <svg> with a non-empty aria-label' "$_out"
assert_only_rule "an svg without aria-label breaks only L4" L4 "$_out"

_easy2_blank="$(printf '%s\n' "$_pg_easy2" | sed 's/ aria-label="[^"]*"/ aria-label="  "/')"
lint_case l4-blank "$_pg_overview" "$_easy2_blank" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "an aria-label of spaces only exits 1" 1 "$_rc"
assert_only_rule "an aria-label of spaces only breaks only L4" L4 "$_out"

_easy2_aria_elsewhere='  <figure class="easy" id="easy-2" aria-label="書く">
    <h2>決まりは機械で確かめる</h2>
    <svg viewBox="0 0 1080 180" role="img"><g aria-label="確かめる"><rect class="n-new"/></g></svg>
  </figure>'
lint_case l4-aria-elsewhere "$_pg_overview" "$_easy2_aria_elsewhere" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "an aria-label on the figure and on a group, not on the svg, exits 1" 1 "$_rc"
assert_has_line "an aria-label on a tag other than svg does not count" 'easy-2: L4: no <svg> with a non-empty aria-label' "$_out"
assert_only_rule "an aria-label on a tag other than svg breaks only L4" L4 "$_out"

# L4 in figures exported by draw.io, where a box is a cell whose id starts
# with n-.

# drawio_label <text> — the label of a cell as draw.io writes it: HTML, then
# the same words as SVG text.
drawio_label() {
  printf '%s' "<g><g><switch><foreignObject style=\"overflow: visible; text-align: left;\" pointer-events=\"none\" width=\"100%\" height=\"100%\"><div xmlns=\"http://www.w3.org/1999/xhtml\" style=\"display: flex; width: 1px;\"><div style=\"font-size: 0; color: #6b7280; \"><div style=\"display: inline-block; font-size: 17px; \">$1</div></div></div></foreignObject><text x=\"22\" y=\"93\" fill=\"#6b7280\">ラベル</text></switch></g></g>"
}

# drawio_cells <id>... — one group per cell, as draw.io writes them.
drawio_cells() {
  for _cell_id in "$@"; do
    printf '%s' "<g data-cell-id=\"$_cell_id\"><g><rect x=\"20\" y=\"72\" width=\"60\" height=\"32\" fill=\"none\" pointer-events=\"all\"/></g>$(drawio_label ラベル)</g>"
  done
}

# drawio_figure <figure start tag> <cells>... — a figure whose <svg> is a
# draw.io export: the cells sit in the groups of the cells 0 and 1, after the
# frame.
drawio_figure() {
  printf '%s\n' "  $1" '    <h2>決まりは機械で確かめる</h2>'
  shift
  printf '%s' '    <svg role="img" aria-label="書く、確かめる、見せる" xmlns="http://www.w3.org/2000/svg" style="background: transparent; color-scheme: light;" version="1.1" width="1081px" height="331px" viewBox="0 0 1081 331"><defs/><g><g data-cell-id="0"><g data-cell-id="1"><g data-cell-id="frame"><g><rect x="0" y="0" width="1080" height="330" fill="none" stroke="none"/></g></g>'
  printf '%s' "$@"
  printf '%s\n' '</g></g></g></svg>' '  </figure>'
}

# lint_drawio <name> <cells>... — lint_case with easy-2 drawn by draw.io.
lint_drawio() {
  _drawio_name="$1"
  shift
  lint_case "$_drawio_name" "$_pg_overview" "$(drawio_figure '<figure class="easy" id="easy-2">' "$@")" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
}

# assert_only_line <desc> <exact line> <file> — the file is that one line.
assert_only_line() {
  assert_eq "$1" "$2" "$(cat "$3")"
}

_no_box='no box: a draw.io figure names its boxes n-new-*, n-old-*, or n-fail-*'
_cells4="$(drawio_cells row-today n-old-a n-old-b line-today n-new-a n-new-b)"
_cells5="$_cells4$(drawio_cells n-fail-a)"

lint_drawio l4-drawio-5 "$_cells5"
assert_eq "a draw.io figure with 5 n-* cells exits 0" 0 "$_rc"
assert_empty_file "a draw.io figure with 5 n-* cells prints no finding" "$_out"
assert_empty_file "a draw.io figure prints nothing on stderr" "$_err"

lint_drawio l4-drawio-6 "$_cells5" "$(drawio_cells n-new-c)"
assert_eq "a draw.io figure with 6 n-* cells exits 1" 1 "$_rc"
assert_only_line "6 n-* cells are the one finding" 'easy-2: L4: 6 boxes (cell id n-*), at most 5' "$_out"

lint_drawio l4-drawio-single-quote "$_cells5" "<g data-cell-id='n-old-c'></g>"
assert_eq "a sixth n-* cell in single quotes exits 1" 1 "$_rc"
assert_only_line "a cell id in single quotes counts" 'easy-2: L4: 6 boxes (cell id n-*), at most 5' "$_out"

lint_drawio l4-drawio-0 "$(drawio_cells row-today call-save)"
assert_eq "a draw.io figure without an n-* cell exits 1" 1 "$_rc"
assert_only_line "a draw.io figure without an n-* cell is the one finding" "easy-2: L4: $_no_box" "$_out"

lint_drawio l4-drawio-not-boxes "$_cells5" "$(drawio_cells run-n-1 n new-a area-n-new)"
assert_eq "ids that do not start with n- are not boxes (exit 0)" 0 "$_rc"
assert_empty_file "ids that do not start with n- print no finding" "$_out"
lint_drawio l4-drawio-only-not-boxes "$(drawio_cells run-n-1 n)"
assert_only_line "ids that do not start with n- leave the figure without a box" "easy-2: L4: $_no_box" "$_out"

lint_drawio l4-drawio-repeat "$_cells5" "$(drawio_cells n-new-a n-old-a)"
assert_eq "a cell id drawn again is one box (exit 0)" 0 "$_rc"
assert_empty_file "a cell id drawn again prints no finding" "$_out"

lint_drawio l4-drawio-class "$_cells4" '<g class="n-new" data-cell-id="n-new-c"></g>'
assert_eq "a tag with an n-* class and an n-* cell id is one box (exit 0)" 0 "$_rc"
assert_empty_file "a tag with an n-* class and an n-* cell id prints no finding" "$_out"

lint_drawio l4-drawio-attr-twice "$_cells5" '<g data-cell-id="line-b" data-cell-id="n-new-c"></g>'
assert_eq "the first of a repeated data-cell-id wins (exit 0)" 0 "$_rc"
assert_empty_file "the first of a repeated data-cell-id prints no finding" "$_out"

# One figure's count does not reach the next one: inline SVG beside draw.io,
# and the same cell ids in two draw.io figures.
_easy2_6='  <figure class="easy" id="easy-2">
    <h2>決まりは機械で確かめる</h2>
    <svg viewBox="0 0 1080 180" role="img" aria-label="書く">
      <rect class="n-old"/><rect class="n-old"/><rect class="n-new"/><rect class="n-new"/><rect class="n-fail"/><rect class="n-fail"/>
    </svg>
  </figure>'
_ov_drawio="$(drawio_figure '<figure class="easy" id="overview">' "$_cells5")"
lint_case l4-drawio-then-inline "$_ov_drawio" "$_easy2_6" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_only_line "an inline figure after a draw.io one keeps its own count and wording" 'easy-2: L4: 6 boxes (class n-*), at most 5' "$_out"
lint_case l4-drawio-same-ids "$_ov_drawio" "$(drawio_figure '<figure class="easy" id="easy-2">' "$_cells5" "$(drawio_cells n-new-c)")" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_only_line "the same cell ids in two figures count in both" 'easy-2: L4: 6 boxes (cell id n-*), at most 5' "$_out"

_easy2_nobox="$(printf '%s\n' "$_pg_easy2" | sed '/<rect class="n-old"\/>/d')"
lint_case l4-inline-0 "$_ov_drawio" "$_easy2_nobox" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "the no-box fixture really has no n-* class" 0 "$(grep -c 'class="n-' "$_case_page" || true)"
assert_eq "an inline figure without a box exits 0, also after a draw.io one" 0 "$_rc"
assert_empty_file "an inline figure without a box prints no finding" "$_out"

lint_case l4-drawio-fold "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" \
  "$(drawio_figure '<figure id="detail-overview">' "$_cells5" "$(drawio_cells n-new-c)")" \
  "$(drawio_figure '<figure id="detail-2">' "$(drawio_cells scripts-a scripts-b)")" "$_pg_fold_close"
assert_eq "draw.io figures in the fold have no box rule (6 n-* cells in one, none in the other: exit 0)" 0 "$_rc"
assert_empty_file "draw.io figures in the fold print no finding" "$_out"

# L3 reads the label that draw.io writes as HTML.
lint_drawio l3-drawio "$_cells5" "<g data-cell-id=\"note\">$(drawio_label 'internal/org を直す')</g>"
assert_eq "a path in a draw.io label exits 1" 1 "$_rc"
assert_only_line "a path in the HTML of a draw.io label is reported" 'easy-2: L3: path-like text: internal/org' "$_out"

# L5
lint_case l5-missing "$_pg_overview" "$_pg_easy2" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "no before section exits 1" 1 "$_rc"
assert_has_line "no before section is reported" 'page: L5: no <section class="before">' "$_out"
assert_only_rule "no before section breaks only L5" L5 "$_out"

lint_case l5-two "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "two before sections exit 1" 1 "$_rc"
assert_has_line "two before sections are reported" 'page: L5: 2 <section class="before"> elements, expected 1' "$_out"
assert_only_rule "two before sections break only L5" L5 "$_out"

lint_case l5-fold "$_pg_overview" "$_pg_easy2" "$_pg_fold_open" "$_pg_before" "$_pg_details" "$_pg_fold_close"
assert_eq "a before section inside the fold exits 1" 1 "$_rc"
assert_has_line "a before section inside the fold is reported" 'page: L5: <section class="before"> is inside the fold' "$_out"
assert_only_rule "a before section inside the fold breaks only L5" L5 "$_out"

# L6
lint_case l6-nofold "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_details"
assert_eq "no fold exits 1" 1 "$_rc"
assert_has_line "no fold is reported" 'page: L6: no fold (<details class="deep">)' "$_out"
assert_has_line "no detail-overview inside the fold is reported" 'page: L6: no <figure id="detail-overview"> inside the fold' "$_out"
assert_has_line "a detail figure outside the fold is reported" 'detail-overview: L6: figure without class easy is outside the fold' "$_out"
assert_has_line "a figure without an id is labelled by its order" 'figure#5: L6: figure without class easy is outside the fold' "$_out"
assert_only_rule "no fold breaks only L6" L6 "$_out"

lint_case l6-detail-after "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_fold_close" "$_pg_details"
assert_eq "detail figures after the fold exit 1" 1 "$_rc"
assert_has_line "detail figures after the fold are reported" 'page: L6: no <figure id="detail-overview"> inside the fold' "$_out"
assert_only_rule "detail figures after the fold break only L6" L6 "$_out"

lint_case l6-two "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close" '  <details class="deep"><summary>もう 1 つ</summary></details>'
assert_eq "two folds exit 1" 1 "$_rc"
assert_has_line "two folds are reported" 'page: L6: 2 folds (<details class="deep">), expected 1' "$_out"
assert_only_rule "two folds break only L6" L6 "$_out"

lint_case l6-open-fold "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details"
assert_eq "a fold without </details> exits 1" 1 "$_rc"
assert_has_line "a fold without </details> is reported" 'page: L6: a fold has no matching </details>' "$_out"
assert_only_rule "a fold without </details> breaks only L6" L6 "$_out"

_details_open="$(printf '%s\n' "$_pg_details" | sed '/<figure><h3>/s|</figure>||')"
lint_case l6-open-figure "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_details_open" "$_pg_fold_close"
assert_eq "a figure without </figure> exits 1" 1 "$_rc"
assert_has_line "a figure without </figure> is reported" 'figure#5: L6: no </figure> after this figure' "$_out"
assert_only_rule "a figure without </figure> breaks only L6" L6 "$_out"

# A </figure> missing mid-page: the next figure starts inside the open one.
_details_nested="$(printf '%s\n' "$_pg_details" | sed '/^    <\/figure>$/d')"
lint_case l6-nested "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_details_nested" "$_pg_fold_close"
assert_eq "the nested fixture really drops one </figure>" 4 "$(grep -c '</figure>' "$_case_page")"
assert_eq "a figure starting inside detail-overview exits 1" 1 "$_rc"
assert_has_line "a figure starting inside detail-overview is reported" 'detail-2: L6: figure starts inside figure detail-overview (missing </figure>?)' "$_out"
assert_eq "a figure starting inside detail-overview gives exactly 1 finding" 1 "$(wc -l < "$_out" | tr -d ' ')"
assert_only_rule "a figure starting inside detail-overview breaks only L6" L6 "$_out"

_details_nested5="$(printf '%s\n' "$_pg_details" | sed 's|</details></figure>|</details>|')"
lint_case l6-nested-noid "$_pg_overview" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_details_nested5" "$_pg_fold_close"
assert_eq "a figure without an id starting inside detail-2 exits 1" 1 "$_rc"
assert_has_line "a figure without an id starting inside a figure is labelled by its order" 'figure#5: L6: figure starts inside figure detail-2 (missing </figure>?)' "$_out"
assert_only_rule "a figure without an id starting inside a figure breaks only L6" L6 "$_out"

_ov_nested="$(printf '%s\n' "$_pg_overview" | sed '/^  <\/figure>$/d')"
lint_case l6-nested-easy "$_ov_nested" "$_pg_easy2" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "an easy figure starting inside the overview exits 1" 1 "$_rc"
assert_has_line "an easy figure starting inside the overview is reported" 'easy-2: L6: figure starts inside figure overview (missing </figure>?)' "$_out"
assert_eq "an easy figure starting inside the overview gives exactly 1 finding (no box count over both)" 1 "$(wc -l < "$_out" | tr -d ' ')"
assert_only_rule "an easy figure starting inside the overview breaks only L6" L6 "$_out"

# The figure that a nested start closes is still checked: easy-2 carries a
# path and no </figure>, and easy-3 starts inside it.
_easy2_path_open="$(printf '%s\n' "$_pg_easy2" | sed 's|^  </figure>$|    <p>internal/org を直す</p>|')"
lint_case l6-nested-checked "$_pg_overview" "$_easy2_path_open" "$_easy3" "$_pg_before" "$_pg_fold_open" "$_pg_details" "$_pg_fold_close"
assert_eq "the nested-checked fixture really drops the easy-2 </figure>" 5 "$(grep -c '</figure>' "$_case_page")"
assert_eq "an easy figure closed by a nested start exits 1" 1 "$_rc"
assert_has_line "easy-3 starting inside easy-2 is reported" 'easy-3: L6: figure starts inside figure easy-2 (missing </figure>?)' "$_out"
assert_has_line "easy-2, closed by the nested start, is still checked for L3" 'easy-2: L3: path-like text: internal/org' "$_out"
assert_eq "an easy figure closed by a nested start gives exactly 2 findings" 2 "$(wc -l < "$_out" | tr -d ' ')"

# The /plan page skeleton without the </figure> of detail-overview: detail-1
# would sit inside it in the browser.
awk '/id="detail-overview"/ { d = 1 } d && /<\/figure>/ { d = 0; next } { print }' \
  "$PROJECT_ROOT/.claude/skills/plan/visual-template.html" > "$_tmp/lint-template-nested.html"
run_pv "$PLAN_VISUAL" lint "$_tmp/lint-template-nested.html"
assert_eq "the template without the detail-overview </figure> exits 1" 1 "$_rc"
assert_has_line "the template without the detail-overview </figure> reports detail-1" 'detail-1: L6: figure starts inside figure detail-overview (missing </figure>?)' "$_out"
assert_eq "the template without the detail-overview </figure> gives exactly 1 finding" 1 "$(wc -l < "$_out" | tr -d ' ')"

# The page skeleton of /plan, on each of its four faces, passes as shipped.
for _face in .claude .agents templates/base/.claude templates/base/.agents; do
  run_pv "$PLAN_VISUAL" lint "$PROJECT_ROOT/$_face/skills/plan/visual-template.html"
  assert_eq "$_face visual-template.html passes lint (exit 0)" 0 "$_rc"
  assert_empty_file "$_face visual-template.html prints no finding" "$_out"
done

: > "$_tmp/lint-empty.html"
run_pv "$PLAN_VISUAL" lint "$_tmp/lint-empty.html"
assert_eq "empty file exits 1" 1 "$_rc"
assert_has_line "empty file is reported under L1" 'page: L1: no element has id="overview"' "$_out"

# Cut off inside a quoted value: no closing quote, >, </figure>, or </html>.
printf '%s\n' "$_pg_head" '  <figure class="easy" id="overview"><h2>途中</h2><svg aria-label="終わらない' > "$_tmp/lint-cut.html"
run_pv "$PLAN_VISUAL" lint "$_tmp/lint-cut.html"
assert_eq "a page cut off inside a tag exits 1" 1 "$_rc"
assert_has_line "a page cut off inside a tag reports the open figure" 'overview: L6: no </figure> after this figure' "$_out"

run_pv "$PLAN_VISUAL" lint
assert_eq "lint without a file exits 1" 1 "$_rc"
assert_contains "lint without a file prints usage on stderr" "Usage:" "$_err"
assert_empty_file "lint without a file prints nothing on stdout" "$_out"
run_pv "$PLAN_VISUAL" lint "$_good" "$_good"
assert_eq "lint with two files exits 1" 1 "$_rc"
assert_contains "lint with two files prints usage on stderr" "Usage:" "$_err"
run_pv "$PLAN_VISUAL" lint "$_tmp/missing.html"
assert_eq "lint of a missing file exits 1" 1 "$_rc"
assert_contains "lint of a missing file names it on stderr" "missing.html" "$_err"
assert_empty_file "lint of a missing file prints no finding" "$_out"
run_pv "$PLAN_VISUAL" lint "$_tmp"
assert_eq "lint of a directory exits 1" 1 "$_rc"
assert_contains "lint of a directory is refused before it is read" "html file not found or not readable: $_tmp" "$_err"
assert_empty_file "lint of a directory prints no finding" "$_out"

mkdir -p "$_tmp/path-failing-awk"
printf '#!/bin/sh\nexit 2\n' > "$_tmp/path-failing-awk/awk"
chmod +x "$_tmp/path-failing-awk/awk"
run_pv env PATH="$_tmp/path-failing-awk:$PATH" "$PLAN_VISUAL" lint "$_good"
assert_eq "lint with a failing awk exits 1" 1 "$_rc"
assert_contains "lint with a failing awk says so on stderr" "lint failed: awk exited 2" "$_err"
assert_empty_file "lint with a failing awk prints no finding" "$_out"

# The copy that ralph init ships, on pages that pass and on pages that break
# each rule: <case>:<exit code>.
for _case in good:0 l4-drawio-5:0 l1-missing:1 l2-four:1 l3:1 l4:1 l4-drawio-6:1 l5-missing:1 l6-nofold:1; do
  _page="$_tmp/lint-${_case%:*}.html"
  run_pv "$PLAN_VISUAL" lint "$_page"
  cp "$_out" "$_tmp/root-findings"
  run_pv "$PROJECT_ROOT/templates/base/scripts/plan-visual.sh" lint "$_page"
  assert_eq "templates/base plan-visual.sh exits ${_case#*:} on the page ${_case%:*}" "${_case#*:}" "$_rc"
  assert_same_bytes "templates/base plan-visual.sh prints the same findings on the page ${_case%:*}" "$_tmp/root-findings" "$_out"
done
assert_eq "lint does not run ralph" "" "$(fake_ralph_calls "$_fake")"

printf '==> digest\n'
# write_plan <file> <status> <approved> <branch> <owner> <objective> <checklist item> <notes>
write_plan() {
  printf '%s\n' \
    '# sample-plan' \
    '' \
    "- Status: $2" \
    "- Approved: $3" \
    "- Owner: $5" \
    "- Branch: $4" \
    '' \
    '## Objective' \
    '' \
    "$6" \
    '' \
    '## Progress checklist' \
    '' \
    "$7" \
    '- [ ] PR created' \
    '' \
    '## Notes' \
    '' \
    "$8" > "$1"
}

_base="$_tmp/base.md"
write_plan "$_base" Draft N/A TBD someone 'Do the thing.' '- [ ] Plan reviewed' 'Kept after the checklist.'
_base_digest="$("$PLAN_VISUAL" digest "$_base")"
# Recorded with an independent Python implementation of the same rule.
assert_eq "known answer for the base fixture" "1174b9b1faae" "$_base_digest"
case "$_base_digest" in
  [0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]) pass "digest is 12 lowercase hex characters" ;;
  *) fail "digest is 12 lowercase hex characters (got: $_base_digest)" ;;
esac

_v="$_tmp/variant.md"
write_plan "$_v" Approved '2026-10-05 sha256:0123456789ab' feat/sample-plan someone 'Do the thing.' '- [x] Plan reviewed' 'Kept after the checklist.'
assert_eq "only Status/Approved/Branch and checklist body differ: same digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

grep -v -e '^- Status:' -e '^- Approved:' -e '^- Branch:' "$_base" > "$_v"
assert_eq "Status/Approved/Branch lines removed: same digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

printf '%s' "$(cat "$_base")" > "$_v"
assert_ne "fixture without a final newline really lacks it" "0a" "$(tail -c 1 "$_v" | od -An -tx1 | tr -d ' \n')"
assert_eq "no final newline: same digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_plan "$_v" Draft N/A TBD someone 'Do the thing!' '- [ ] Plan reviewed' 'Kept after the checklist.'
assert_ne "one character in the body differs: different digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_plan "$_v" Draft N/A TBD someone-else 'Do the thing.' '- [ ] Plan reviewed' 'Kept after the checklist.'
assert_ne "another header line differs: different digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_plan "$_v" Draft N/A TBD someone 'Do the thing.' '- [ ] Plan reviewed' 'Kept after the checklist!'
assert_ne "a line in a section after Progress checklist differs: different digest" "$_base_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_plan "$_v" Draft N/A TBD someone '  - Status: nested, not a header' '- [ ] Plan reviewed' 'Kept after the checklist.'
_nested_a="$("$PLAN_VISUAL" digest "$_v")"
write_plan "$_v" Draft N/A TBD someone '  - Status: nested, changed' '- [ ] Plan reviewed' 'Kept after the checklist.'
assert_ne "an indented - Status: line is not excluded" "$_nested_a" "$("$PLAN_VISUAL" digest "$_v")"

# write_ac_plan <file> <line>... — a plan whose acceptance criteria are the
# given lines.
write_ac_plan() {
  _file="$1"
  shift
  {
    printf '%s\n' '# sample-plan' '' '- Status: Draft' '' '## Acceptance criteria' ''
    printf '%s\n' "$@"
    printf '%s\n' '' '## Progress checklist' '' '- [ ] PR created'
  } > "$_file"
}

_tab="$(printf '\t')"
_ac_open="$_tmp/ac-open.md"
write_ac_plan "$_ac_open" '- [ ] AC1: first' '- [ ] AC2: second' '  - [ ] AC2a: nested' "${_tab}- [ ] AC2b: tab-nested"
_ac_open_digest="$("$PLAN_VISUAL" digest "$_ac_open")"
write_ac_plan "$_v" '- [x] AC1: first' '- [X] AC2: second' '  - [x] AC2a: nested' "${_tab}- [X] AC2b: tab-nested"
assert_eq "ticked - [x] / - [X] / indented boxes: same digest as unticked" "$_ac_open_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_ac_plan "$_v" '- [x] AC1: first' '- [ ] AC2: second' '  - [ ] AC2a: nested' "${_tab}- [ ] AC2b: tab-nested"
assert_eq "one ticked box: same digest as unticked" "$_ac_open_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_ac_plan "$_v" '- [x] AC1: first!' '- [ ] AC2: second' '  - [ ] AC2a: nested' "${_tab}- [ ] AC2b: tab-nested"
assert_ne "text after a ticked box still counts" "$_ac_open_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_ac_plan "$_v" '  - [x] AC1: first' '- [ ] AC2: second' '  - [ ] AC2a: nested' "${_tab}- [ ] AC2b: tab-nested"
assert_ne "indentation before a ticked box still counts" "$_ac_open_digest" "$("$PLAN_VISUAL" digest "$_v")"

write_ac_plan "$_v" '- [ ] AC1: first' 'Mid-line text [ ] stays as written.' '- item with [ ] inside'
_mid_open="$("$PLAN_VISUAL" digest "$_v")"
write_ac_plan "$_v" '- [ ] AC1: first' 'Mid-line text [x] stays as written.' '- item with [ ] inside'
assert_ne "an [x] in the middle of a line still counts" "$_mid_open" "$("$PLAN_VISUAL" digest "$_v")"
write_ac_plan "$_v" '- [ ] AC1: first' 'Mid-line text [ ] stays as written.' '- item with [x] inside'
assert_ne "an [x] later in a list item still counts" "$_mid_open" "$("$PLAN_VISUAL" digest "$_v")"

run_pv "$PLAN_VISUAL" digest "$_tmp/missing.md"
assert_eq "missing plan exits 1" 1 "$_rc"
assert_empty_file "missing plan prints no digest" "$_out"

# Each SHA-256 tool alone on PATH must give the same value.
_awk="$(command -v awk)"
for _tool in sha256sum shasum; do
  if ! _tool_path="$(command -v "$_tool" 2>/dev/null)"; then
    printf '  SKIP: %s is not installed here\n' "$_tool"
    continue
  fi
  mkdir -p "$_tmp/path-$_tool"
  ln -s "$_awk" "$_tmp/path-$_tool/awk"
  ln -s "$_tool_path" "$_tmp/path-$_tool/$_tool"
  run_pv env PATH="$_tmp/path-$_tool" "$SH" "$PLAN_VISUAL" digest "$_base"
  assert_eq "$_tool alone gives the known answer" "1174b9b1faae" "$(cat "$_out")"
done

mkdir -p "$_tmp/path-nohash"
ln -s "$_awk" "$_tmp/path-nohash/awk"
run_pv env PATH="$_tmp/path-nohash" "$SH" "$PLAN_VISUAL" digest "$_base"
assert_eq "no SHA-256 tool exits 1" 1 "$_rc"
assert_empty_file "no SHA-256 tool prints no digest" "$_out"
assert_eq "digest does not run ralph" "" "$(fake_ralph_calls "$_fake")"

printf '\nplan-visual tests: %s passed, %s failed, %s total\n' "$_pass" "$_fail" "$_total"
[ "$_fail" -eq 0 ]
