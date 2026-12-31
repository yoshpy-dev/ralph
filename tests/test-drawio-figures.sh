#!/usr/bin/env sh
set -eu

# test-drawio-figures.sh — scripts/drawio-figures.sh check / embed / png, and
# the files of the drawio-figures skill (its copies, samples, and styles).
# draw.io is always a stand-in, first on PATH: the real one never starts. The
# cases without a draw.io, or with a short timeout, run a copy of the script
# whose DRAWIO_APP or DRAWIO_TIMEOUT line is changed.

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
FIGURES="${PROJECT_ROOT}/scripts/drawio-figures.sh"
SH="$(command -v sh)"

_pass=0
_fail=0
_total=0
_tmp=""

cleanup() {
  if [ -n "$_tmp" ]; then
    chmod -R u+w "$_tmp"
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
  if [ "$2" = "$3" ]; then
    pass "$1"
  else
    fail "$1"
    printf '    expected: %s\n    actual:   %s\n' "$2" "$3"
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

# assert_absent <desc> <path>
assert_absent() {
  if [ ! -e "$2" ]; then
    pass "$1"
  else
    fail "$1"
    printf '    exists: %s\n' "$2"
  fi
}

# assert_same_bytes <desc> <expected file> <actual file>
assert_same_bytes() {
  if cmp -s "$2" "$3"; then
    pass "$1"
  else
    fail "$1"
    diff "$2" "$3" | cut -c1-300 | sed 's/^/    | /' || true
  fi
}

# assert_clean <desc> — no temporary file is left in TMPDIR or beside the
# outputs.
assert_clean() {
  assert_eq "$1" "" "$(find "$TMPDIR" -mindepth 1; find "$_dir" -name '.drawio-figures*')"
}

# assert_before_hang_ends <desc> <start> — less than 20 of the 30 seconds of
# the stand-in's hang have passed since <start> (date +%s), so the script
# stopped it and did not wait for its end.
assert_before_hang_ends() {
  _elapsed=$(($(date +%s) - $2))
  if [ "$_elapsed" -lt 20 ]; then
    pass "$1"
  else
    fail "$1"
    printf '    took %s seconds\n' "$_elapsed"
  fi
}

# processes_of <script> — the command line of every process that runs it.
processes_of() {
  ps -A -ww -o args= | awk -v script="$1" 'index($0, script) && !index($0, "awk")'
}

# assert_dead <desc> <pid...> — none of the processes runs.
assert_dead() {
  _desc="$1"
  shift
  _alive=""
  for _pid in "$@"; do
    if kill -0 "$_pid" 2>/dev/null; then
      _alive="$_alive $_pid"
      kill -KILL "$_pid" 2>/dev/null || true
    fi
  done
  assert_eq "$_desc" "" "$_alive"
}

# run <command...> — run with stdout in $_out, stderr in $_err, exit code in
# $_rc, and the stand-in's records emptied first.
run() {
  rm -rf "$FAKE_STATE"
  mkdir "$FAKE_STATE"
  set +e
  "$@" >"$_out" 2>"$_err"
  _rc=$?
  set -e
}

# run_fake <VAR=value> <command...> — run with one setting of the stand-in.
run_fake() {
  run env "$@"
}

_tmp="$(mktemp -d)"
_tmp="$(cd "$_tmp" && pwd)"
_out="$_tmp/stdout"
_err="$_tmp/stderr"
_rc=0
# The figures, pages, and PNG files sit in a directory with a space.
_dir="$_tmp/dir with space"
TMPDIR="$_tmp/tmpdir"
FAKE_STATE="$_tmp/state"
mkdir "$_tmp/bin" "$_tmp/tools" "$_dir" "$TMPDIR" "$FAKE_STATE"
export TMPDIR FAKE_STATE

# The stand-in draw.io. It records its arguments in $FAKE_STATE/args.<format>
# and, for svg, writes an SVG in the shape of a real export (32.6.10 and
# 33.0.9): one <g data-cell-id> per id in the figure, and the "Text is not
# SVG" notice at the end. $FAKE_STATE/body holds what is between the <svg>
# tag and the notice. Settings:
#   FAKE_MODE   nothing (exit 0, no file), noids (no data-cell-id), nonotice
#               (no notice in the SVG, as for a figure without html=1 labels),
#               noend (an SVG without its </svg>), exit3 (30 lines of output,
#               exit 3), pngexit3 (exit 3 after the png is written), notpng (a
#               png that is none), slow (0.4 seconds), hang (30 seconds),
#               wrapper (30 seconds, but TERM ends the stand-in and not its
#               child)
#   FAKE_DROP   ids left out of the SVG
#   FAKE_EMPTY  ids whose group is empty
#   FAKE_EDITS  a file that gets one more line during the run
cat > "$_tmp/bin/drawio" <<'STUB'
#!/bin/sh
_format=""
_target=""
_source=""
_previous=""
for _arg in "$@"; do
  case "$_previous" in
    -f) _format="$_arg" ;;
    -o) _target="$_arg" ;;
  esac
  _previous="$_arg"
  _source="$_arg"
done
printf '%s\n' "$@" > "$FAKE_STATE/args.$_format"
echo "stand-in output"
[ -z "${FAKE_EDITS:-}" ] || printf '\nadded during the run\n' >> "$FAKE_EDITS"
case "${FAKE_MODE:-}" in
  nothing) exit 0 ;;
  exit3)
    _i=0
    while [ "$_i" -lt 30 ]; do
      _i=$((_i + 1))
      echo "failure line $_i." >&2
    done
    exit 3
    ;;
  hang)
    # Like a wrapper that starts the app as a child, both deaf to TERM.
    trap '' TERM
    sleep 30 &
    printf '%s\n' "$$" "$!" > "$FAKE_STATE/pids"
    wait
    ;;
  wrapper)
    (trap '' TERM; exec sleep 30) &
    printf '%s\n' "$$" "$!" > "$FAKE_STATE/pids"
    wait
    ;;
  slow) sleep 0.4 ;;
esac
if [ "$_format" = png ]; then
  if [ "${FAKE_MODE:-}" = notpng ]; then
    echo "not a png" > "$_target"
  else
    printf '\211PNG\r\n\032\nrest of the image' > "$_target"
  fi
  [ "${FAKE_MODE:-}" != pngexit3 ] || exit 3
  exit 0
fi
{ cat "$_source"; echo; } | tr '\n' ' ' | tr '<' '\n' \
  | awk -v drop=" ${FAKE_DROP:-} " -v empty=" ${FAKE_EMPTY:-} " -v mode="${FAKE_MODE:-}" '
    BEGIN { ORS = ""; print "<defs/><g>" }
    /^(mxCell|object|UserObject) / {
      if (!match($0, / id=("[^"]*"|\047[^\047]*\047)/)) next
      id = substr($0, RSTART + 5, RLENGTH - 6)
      gsub(/"/, "\\&quot;", id)
      if (index(drop, " " id " ")) next
      print (mode == "noids") ? "<g>" : "<g data-cell-id=\"" id "\""
      if (index(empty, " " id " ")) { print "/>"; next }
      if (mode != "noids") print ">"
      print "<g><rect width=\"10\" height=\"10\"/></g><switch><foreignObject><div>" id "</div></foreignObject><text>" id "</text></switch></g>"
    }
    END { print "</g>" }
  ' > "$FAKE_STATE/body"
{
  printf '<?xml version="1.0" encoding="UTF-8"?>\n<!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "svg11.dtd">\n'
  printf '<svg xmlns="http://www.w3.org/2000/svg" style="color-scheme: light;" viewBox="0 0 20 20">'
  cat "$FAKE_STATE/body"
  if [ "${FAKE_MODE:-}" != nonotice ]; then
    printf '<switch><g requiredFeatures="http://www.w3.org/TR/SVG11/feature#Extensibility"/>'
    printf '<a transform="translate(0,-5)" xlink:href="https://www.drawio.com/doc/faq/svg-export-text-problems" target="_blank">'
    printf '<text x="50%%" y="100%%">Text is not SVG - cannot display</text></a></switch>'
  fi
  [ "${FAKE_MODE:-}" = noend ] || printf '</svg>'
} > "$_target"
STUB
# A sleep that records its process id, to find one that is left running.
_sleep="$(command -v sleep)"
cat > "$_tmp/bin/sleep" <<STUB
#!/bin/sh
echo "\$\$" >> "\$FAKE_STATE/sleeps"
exec "$_sleep" "\$@"
STUB
chmod +x "$_tmp/bin/drawio" "$_tmp/bin/sleep"
PATH="$_tmp/bin:$PATH"
export PATH

# What the script runs, for the cases whose PATH holds no drawio.
for _tool in awk cat cmp cp env grep mktemp mv od ps rm sed sleep tail tr; do
  ln -s "$(command -v "$_tool")" "$_tmp/tools/$_tool"
done

# Tools for one case each, in a directory to put first on PATH: a grep and an
# awk that fail, an awk that fails only when it lists the cells of the figure,
# and an awk after which the page has one more line, as if somebody else wrote
# it while embed makes the new page.
mkdir "$_tmp/bad-grep" "$_tmp/bad-awk" "$_tmp/cells-awk" "$_tmp/race-awk"
printf '#!/bin/sh\nexit 2\n' > "$_tmp/bad-grep/grep"
cp "$_tmp/bad-grep/grep" "$_tmp/bad-awk/awk"
cat > "$_tmp/cells-awk/awk" <<STUB
#!/bin/sh
[ "\$2" != mode=cells ] || exit 2
exec "$(command -v awk)" "\$@"
STUB
cat > "$_tmp/race-awk/awk" <<STUB
#!/bin/sh
"$(command -v awk)" "\$@" || exit
[ "\$2" != mode=page ] || printf '\nwritten by somebody else\n' >> "\$RACE_PAGE"
STUB
chmod +x "$_tmp/bad-grep/grep" "$_tmp/bad-awk/awk" "$_tmp/cells-awk/awk" "$_tmp/race-awk/awk"

# write_fig <file> <xml...> — a figure with the root cells and <xml>.
write_fig() {
  _file="$1"
  shift
  {
    printf '%s\n' '<mxGraphModel>' '<root>' '<mxCell id="0"/>' '<mxCell id="1" parent="0"/>'
    printf '%s\n' "$@"
    printf '%s\n' '</root>' '</mxGraphModel>'
  } > "$_file"
}

_geo='<mxGeometry x="1" y="1" width="9" height="9" as="geometry"/>'
_edge_geo='<mxGeometry relative="1" as="geometry"/>'
_box_a="<mxCell id=\"n-a\" value=\"A\" style=\"rounded=1;html=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell>"
_box_b="<mxCell id=\"n-b\" value=\"B\" style=\"html=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell>"

# check_xml <desc> <expected output> <xml...> — check a figure of the box n-a
# and <xml>; an empty expected output means exit 0, else exit 1.
check_xml() {
  _desc="$1"
  _expected="$2"
  shift 2
  write_fig "$_dir/case.drawio" "$_box_a" "$@"
  run "$FIGURES" check "$_dir/case.drawio"
  assert_eq "$_desc" "$_expected" "$(cat "$_out")"
  if [ -n "$_expected" ]; then
    assert_eq "$_desc: exits 1" 1 "$_rc"
  else
    assert_eq "$_desc: exits 0" 0 "$_rc"
  fi
}

# label_cell <style> <value> — a box l with that raw label.
label_cell() {
  printf '<mxCell id="l" value="%s" style="%s" vertex="1" parent="1">%s</mxCell>\n' "$2" "$1" "$_geo"
}

printf '==> usage\n'
run "$FIGURES"
assert_eq "no args exits 1" 1 "$_rc"
assert_contains "no args prints usage on stderr" "Usage:" "$_err"
assert_empty_file "no args prints nothing on stdout" "$_out"
run "$FIGURES" --help
assert_eq "--help exits 0" 0 "$_rc"
assert_contains "--help lists check" "  scripts/drawio-figures.sh check <fig.drawio>" "$_out"
assert_contains "--help lists embed" "  scripts/drawio-figures.sh embed <page.html> <figure-id> <fig.drawio> [--label <text>]" "$_out"
assert_contains "--help lists png" "  scripts/drawio-figures.sh png <fig.drawio> <out.drawio.png> [--scale <n>]" "$_out"
run "$FIGURES" bogus
assert_eq "unknown subcommand exits 1" 1 "$_rc"
assert_contains "unknown subcommand prints usage on stderr" "Usage:" "$_err"
run "$FIGURES" check
assert_eq "check without a file exits 1" 1 "$_rc"
run "$FIGURES" check "$_dir/missing.drawio"
assert_eq "check on a missing file exits 1" 1 "$_rc"
assert_contains "check names the missing file on stderr" "missing.drawio" "$_err"
run "$FIGURES" embed "$_dir/page.html" fig-a
assert_eq "embed without a figure file exits 1" 1 "$_rc"
run "$FIGURES" png "$_dir/good.drawio"
assert_eq "png without an output exits 1" 1 "$_rc"
if grep -Fxq 'DRAWIO_TIMEOUT=60' "$FIGURES"; then
  pass "draw.io gets 60 seconds"
else
  fail "draw.io gets 60 seconds"
fi
if grep -Fxq 'DRAWIO_APP="/Applications/draw.io.app/Contents/MacOS/draw.io"' "$FIGURES"; then
  pass "the macOS app is the second place to look for draw.io"
else
  fail "the macOS app is the second place to look for draw.io"
fi

printf '==> check: a figure with nothing wrong\n'
# Each line holds something close to a finding that is right.
_good="$_dir/good.drawio"
write_fig "$_good" \
  "$_box_a" "$_box_b" \
  "<!-- <x> <mxCell id=\"n-a\" parent=\"nowhere\" value=\"a < b & c\" edge=\"1\"/> -->" \
  "<mxCell id=\"escaped\" value=\"&amp;lt;slug&amp;gt; &lt;br&gt; &lt;BR&gt; 1 &lt; 2 &amp;amp; a > b\" style=\"html=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell>" \
  "<mxCell id=\"plain\" value=\"&lt;slug&gt;\" style=\"rounded=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell>" \
  "<mxCell id='single' value='&lt;font style=\"color: red\"&gt;x&lt;/font&gt;' style='html=1;' vertex='1' parent='1'>$_geo</mxCell>" \
  "<object id=\"obj\" label=\"&lt;b&gt;o&lt;/b&gt;\"><mxCell style=\"html=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell></object>" \
  "<UserObject id=\"user&amp;obj\" label=\"u\"><mxCell style=\"html=1;\" vertex=\"1\" parent=\"obj\">$_geo</mxCell></UserObject>" \
  "<mxCell id=\"e-cells\" style=\"html=1;\" edge=\"1\" parent=\"1\" source=\"obj\" target=\"user&#38;obj\">$_edge_geo</mxCell>" \
  '<mxCell id="e-points" edge="1" parent="1"><mxGeometry relative="1" as="geometry"><mxPoint x="1" y="1" as="sourcePoint"/><mxPoint x="9" y="1" as="targetPoint"/></mxGeometry></mxCell>'
run "$FIGURES" check "$_good"
assert_eq "a right figure exits 0" 0 "$_rc"
assert_empty_file "a right figure prints nothing on stdout" "$_out"
assert_empty_file "a right figure prints nothing on stderr" "$_err"
assert_absent "check does not start draw.io" "$FAKE_STATE/args.svg"
{
  printf '<?xml version="1.0"?>\n<mxfile host="Electron"><diagram id="d" name="Page-1">\n'
  cat "$_good"
  printf '</diagram></mxfile>\n'
} > "$_dir/mxfile.drawio"
run "$FIGURES" check "$_dir/mxfile.drawio"
assert_eq "an uncompressed <mxfile> with one page exits 0" 0 "$_rc"
assert_empty_file "an uncompressed <mxfile> with one page prints nothing" "$_out"

# The forms that draw.io itself saves: a root and a layer inside an <object>, a
# layer with a name, a group, a swimlane, the label of a line and a port
# (relative geometry, the label without a size), a line with bends, and one
# with a size.
cat > "$_dir/case.drawio" <<'XML'
<mxfile host="Electron"><diagram id="d" name="Page-1"><mxGraphModel dx="1223" dy="871" grid="1"><root>
<object label="" author="me" id="0"><mxCell/></object>
<mxCell id="1" value="Base" parent="0"/>
<mxCell id="locked" value="Locked" style="locked=1;" parent="0"/>
<object id="named" label="Named" owner="x"><mxCell parent="0"/></object>
<mxCell id="group" value="" style="group" vertex="1" connectable="0" parent="1"><mxGeometry x="10" y="10" width="200" height="60" as="geometry"/></mxCell>
<mxCell id="in-group" value="IN" style="rounded=1;" vertex="1" parent="group"><mxGeometry width="80.5" height="40" as="geometry"/></mxCell>
<mxCell id="lane" value="Lane" style="swimlane;" vertex="1" parent="locked"><mxGeometry x="300" width="200" height="100" as="geometry"><mxRectangle x="300" width="90" height="26" as="alternateBounds"/></mxGeometry></mxCell>
<UserObject id="user" label="User" link="https://example.com"><mxCell style="html=1;" vertex="1" parent="named"><mxGeometry y="150" width="80" height="40" as="geometry"/></mxCell></UserObject>
<mxCell id="edge" style="html=1;" edge="1" parent="1" source="in-group" target="user"><mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="150" y="100"/><mxPoint y="120"/></Array></mxGeometry></mxCell>
<mxCell id="edge-label" value="go" style="edgeLabel;html=1;" vertex="1" connectable="0" parent="edge"><mxGeometry x="-0.2" relative="1" as="geometry"><mxPoint x="5" as="offset"/></mxGeometry></mxCell>
<mxCell id="port" value="" style="ellipse;" vertex="1" parent="in-group"><mxGeometry x="1" y="0.5" width="10" height="10" relative="1" as="geometry"><mxPoint x="-5" y="-5" as="offset"/></mxGeometry></mxCell>
<mxCell id="free" edge="1" parent="1"><mxGeometry width="50" height="50" relative="1" as="geometry"><mxPoint x="120" y="200" as="sourcePoint"/><mxPoint x="220" y="200" as="targetPoint"/></mxGeometry></mxCell>
</root></mxGraphModel></diagram></mxfile>
XML
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "the forms that draw.io saves exit 0" 0 "$_rc"
assert_empty_file "the forms that draw.io saves print nothing" "$_out"

# Every tag that draw.io keeps in a label.
_kept=""
for _tag in b i u s em strong strike br hr div p span font sub sup small big \
  code pre ul ol li table thead tbody tr td th h1 h2 h3 h4 h5 h6 a img; do
  _kept="$_kept&lt;$_tag&gt;"
done
check_xml "every label tag that draw.io keeps" "" "$(label_cell 'html=1;' "$_kept")"

# Two cells that are each the parent of the other. The limit on processor time
# ends an awk that goes round and round.
write_fig "$_dir/case.drawio" "$_box_a" \
  "<mxCell id=\"p\" vertex=\"1\" parent=\"q\">$_geo</mxCell>" \
  "<mxCell id=\"q\" vertex=\"1\" parent=\"p\">$_geo</mxCell>"
run "$SH" -c 'ulimit -t 5; exec "$@"' sh "$FIGURES" check "$_dir/case.drawio"
assert_eq "a loop of parents does not hang check" 0 "$_rc"

printf '==> check: findings\n'
check_xml "D1: an id on two cells" "n-a: D1: the id is on 2 cells" "$_box_a"
check_xml "D1: an object with the id of a cell" "n-a: D1: the id is on 2 cells" \
  "<object id=\"n-a\" label=\"x\"><mxCell vertex=\"1\" parent=\"1\">$_geo</mxCell></object>"
check_xml "D1: an object without a cell gives its id to no other cell" "n-a: D1: the id is on 2 cells" \
  '<object id="o" label="O"/>' "$_box_a"
check_xml "D2: an unknown parent" "c: D2: parent is no cell: nowhere" \
  "<mxCell id=\"c\" vertex=\"1\" parent=\"nowhere\">$_geo</mxCell>"
_no_geometry='e: D3: an edge without <mxGeometry relative="1" as="geometry"/>'
check_xml "D3: an edge without a geometry" "$_no_geometry" \
  '<mxCell id="e" edge="1" parent="1" source="n-a" target="n-a"/>'
check_xml "D3: a geometry without as=\"geometry\"" "$_no_geometry" \
  '<mxCell id="e" edge="1" parent="1" source="n-a" target="n-a"><mxGeometry relative="1"/></mxCell>'
check_xml "D4: an unknown target" "e: D4: target is no cell: gone" \
  "<mxCell id=\"e\" edge=\"1\" parent=\"1\" source=\"n-a\" target=\"gone\">$_edge_geo</mxCell>"
check_xml "D4: an unknown source, with a point beside it" "e: D4: source is no cell: gone" \
  '<mxCell id="e" edge="1" parent="1" source="gone" target="n-a"><mxGeometry relative="1" as="geometry"><mxPoint x="1" as="sourcePoint"/></mxGeometry></mxCell>'
check_xml "D4: no source and no point, a target point only" 'e: D4: no source, and no <mxPoint as="sourcePoint">' \
  '<mxCell id="e" edge="1" parent="1"><mxGeometry relative="1" as="geometry"><mxPoint x="1" as="targetPoint"/></mxGeometry></mxCell>'
check_xml "D4: no target and no point" 'e: D4: no target, and no <mxPoint as="targetPoint">' \
  "<mxCell id=\"e\" edge=\"1\" parent=\"1\" source=\"n-a\">$_edge_geo</mxCell>"
check_xml "D5: a bare < in a value" 'l: D5: value has a bare "<"; write &lt;' "$(label_cell 'html=1;' 'a <b> c')"
_bare_amp='l: D5: value has a bare "&", or an entity that XML does not define; write &amp;'
check_xml "D5: a bare & in a value" "$_bare_amp" "$(label_cell 'html=1;' 'R & D')"
check_xml "D5: an HTML entity that XML lacks" "$_bare_amp" "$(label_cell 'html=1;' 'a&nbsp;b')"
check_xml "D5: an unescaped quote in a value" \
  'l: D5: text in <mxCell> that is not name="value": font-size: (an unescaped quote in a value? write &quot;)' \
  "$(label_cell 'html=1;' '&lt;font style="font-size: 12px"&gt;x&lt;/font&gt;')"
# The two quotes hide the tags between them, and D8-D10 say nothing about that.
check_xml "D5: a double quote in two values is one finding" \
  'l: D5: text in <mxCell> that is not name="value": tall (an unescaped quote in a value? write &quot;)' \
  "<mxCell id=\"l\" value=\"5\" tall\" vertex=\"1\" parent=\"1\">$_geo</mxCell>" \
  "<object id=\"m\" label=\"5\" tall\"><mxCell vertex=\"1\" parent=\"1\">$_geo</mxCell></object>"
check_xml "D5: a quote that nothing closes" \
  'l: D5: text in <mxCell> that is not name="value": value (an unescaped quote in a value? write &quot;)' \
  "<mxCell id=\"l\" parent=\"1\" vertex=\"1\" value='x>$_geo</mxCell>"
_slug='l: D6: the label has <slug> as a tag, and draw.io drops it; write &amp;lt;slug&amp;gt; to show it'
check_xml "D6: a placeholder read as a tag" "$_slug" "$(label_cell 'rounded=1;html=1;' '/plan &lt;slug&gt; and &lt;slug&gt;')"
check_xml "D6: decimal and hexadecimal references" "$_slug" "$(label_cell 'html=1;' '&#60;slug&#x3E;')"
check_xml "D6: a tag with no end" 'l: D6: the label has <b as a tag, and draw.io drops it; write &amp;lt;b to show it' \
  "$(label_cell 'html=1;' 'if a&lt;b then')"
check_xml "D6: the label of an object" "$_slug" \
  "<object id=\"l\" label=\"&lt;slug&gt;\"><mxCell style=\"html=1;\" vertex=\"1\" parent=\"1\">$_geo</mxCell></object>"
check_xml "D6: html=1 turned off by a later html=0" "" "$(label_cell 'html=1;html=0;' '&lt;slug&gt;')"

write_fig "$_dir/case.drawio" \
  '<mxCell id="layer" parent="0" visible="0"/>' \
  "<mxCell id=\"in-layer\" vertex=\"1\" parent=\"layer\">$_geo</mxCell>"
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "D7: no shape but one in a hidden layer" 'file: D7: no shape to draw (no visible cell with vertex="1")' "$(cat "$_out")"
assert_eq "D7: no shape exits 1" 1 "$_rc"
printf '<mxfile><diagram id="d">7VhNc5swEP01HNsB+=</diagram></mxfile>\n' > "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "D7: a compressed <diagram>" 'file: D7: no <mxGraphModel> in <diagram>, which looks compressed; save the figure as uncompressed XML: drawio -x -f xml -u -o <out.drawio> <file>' "$(cat "$_out")"
assert_eq "D7: a compressed <diagram> exits 1" 1 "$_rc"
printf 'a PNG or so: <x y="a & b">\n' > "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "D7: a file that is no figure gets that finding only" 'file: D7: no <mxGraphModel>; save the figure as uncompressed XML: drawio -x -f xml -u -o <out.drawio> <file>' "$(cat "$_out")"
{
  printf '<mxfile><diagram id="d1">\n'
  cat "$_good"
  printf '</diagram><diagram id="d2">\n'
  cat "$_good"
  printf '</diagram></mxfile>\n'
} > "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "D7: two pages, whose equal ids are no finding" "file: D7: 2 <diagram> pages; only the first is exported, so keep one per file" "$(cat "$_out")"

_no_kind='c: D8: a cell with neither vertex="1" nor edge="1", so it is not drawn'
check_xml "D8: a box without vertex=\"1\"" "$_no_kind" "<mxCell id=\"c\" value=\"C\" style=\"html=1;\" parent=\"1\">$_geo</mxCell>"
check_xml "D8: a box in an object" "$_no_kind" "<object id=\"c\" label=\"C\"><mxCell vertex=\"0\" parent=\"1\">$_geo</mxCell></object>"
check_xml "D8: a box without a parent either" "$_no_kind" "<mxCell id=\"c\" value=\"C\">$_geo</mxCell>"
_no_size='c: D9: a shape without <mxGeometry width="..." height="..." as="geometry"/>, so its box is not drawn'
check_xml "D9: a box without a geometry" "$_no_size" '<mxCell id="c" value="C" vertex="1" parent="1"/>'
check_xml "D9: a box without a height" "$_no_size" '<mxCell id="c" vertex="1" parent="1"><mxGeometry x="1" width="9" as="geometry"/></mxCell>'
check_xml "D9: a box without a width" "$_no_size" '<mxCell id="c" vertex="1" parent="1"><mxGeometry x="1" height="9" as="geometry"/></mxCell>'
check_xml "D9: a box of width 0" "$_no_size" '<mxCell id="c" vertex="1" parent="1"><mxGeometry width="0" height="9" as="geometry"/></mxCell>'
check_xml "D9: a geometry without as=\"geometry\"" "$_no_size" '<mxCell id="c" vertex="1" parent="1"><mxGeometry width="9" height="9"/></mxCell>'

_not_closed='c: D10: <mxCell> has no </mxCell>'
_open_c="<mxCell id=\"c\" vertex=\"1\" parent=\"1\">$_geo"
check_xml "D10: a cell not closed before the next one" "$_not_closed" "$_open_c" "$_box_b"
check_xml "D10: a cell inside another one" \
  "$(printf '%s\n' "$_not_closed" 'file: D10: </mxCell> closes no open <mxCell>, after cell n-b')" \
  "$_open_c" "$_box_b" '</mxCell>'
check_xml "D10: the last cell not closed" "$_not_closed" "$_open_c"
check_xml "D10: two cells not closed, in an object and after it" "$(printf '%s\n' "$_not_closed" 'd: D10: <mxCell> has no </mxCell>')" \
  "<object id=\"c\" label=\"C\"><mxCell vertex=\"1\" parent=\"1\">$_geo</object>" \
  "<mxCell id=\"d\" vertex=\"1\" parent=\"1\">$_geo"
check_xml "D10: a geometry not closed" 'c: D10: <mxGeometry> has no </mxGeometry>' \
  '<mxCell id="c" vertex="1" parent="1"><mxGeometry width="9" height="9" as="geometry"></mxCell>'
check_xml "D10: an object not closed before the next cell" 'c: D10: <object> has no </object>' \
  "<object id=\"c\" label=\"C\">$_box_b" "<mxCell id=\"d\" vertex=\"1\" parent=\"1\">$_geo</mxCell>"
check_xml "D10: an object not closed before the next object" 'c: D10: <object> has no </object>' \
  "<object id=\"c\" label=\"C\">" "<object id=\"d\" label=\"D\"><mxCell vertex=\"1\" parent=\"1\">$_geo</mxCell></object>"
check_xml "D10: an end tag without its start" 'file: D10: </mxCell> closes no open <mxCell>, after cell n-b' \
  "$_box_b" '</mxCell>'
check_xml "D10: end tags in the wrong order" \
  "$(printf '%s\n' 'c: D10: <mxGeometry> has no </mxGeometry>' 'file: D10: </mxGeometry> closes no open <mxGeometry>, after cell c')" \
  '<mxCell id="c" vertex="1" parent="1"><mxGeometry width="9" height="9" as="geometry"></mxCell></mxGeometry>'
check_xml "D10: an attribute written twice" 'c: D10: <mxCell> has style more than once' \
  "<mxCell id=\"c\" style=\"html=1;\" vertex=\"1\" parent=\"1\" style=\"rounded=1;\">$_geo</mxCell>"
_bad_comment='file: D10: a comment with "--" in it, or without its "-->"; take it out'
check_xml "D10: a comment with -- in it" "$_bad_comment" '<!-- the boxes -- old -->'
check_xml "D10: a comment that ends with --->" "$_bad_comment" '<!-- the boxes --->'
printf '<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>%s</root>\n' "$_box_a" > "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_eq "D10: an end tag missing at the end of the file" 'file: D10: <mxGraphModel> has no </mxGraphModel>' "$(cat "$_out")"
printf '<!-- open\n' >> "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_contains "D10: a comment without its end" "$_bad_comment" "$_out"
printf '<mxfile><diagram id="d1">%s</diagram><diagram id="d2"><mxGraphModel><root></mxGraphModel></diagram></mxfile>\n' "$(cat "$_good")" > "$_dir/case.drawio"
run "$FIGURES" check "$_dir/case.drawio"
assert_contains "D10: a tag not closed on the second page" 'file: D10: <root> has no </root>' "$_out"

check_xml "findings come one per line, in rule order" \
  "$(printf '%s\n' 'c: D2: parent is no cell: nowhere' "$_no_geometry" 'cell#5: D5: value has a bare "<"; write &lt;' 'd: D9: '"${_no_size#*: D9: }" 'd: D10: <mxCell> has no </mxCell>')" \
  '<mxCell id="e" edge="1" parent="1" source="n-a" target="n-a"/>' \
  "<mxCell value=\"<\" vertex=\"1\" parent=\"1\">$_geo</mxCell>" \
  '<mxCell id="d" vertex="1" parent="1">' \
  "<mxCell id=\"c\" vertex=\"1\" parent=\"nowhere\">$_geo</mxCell>"

printf '==> embed\n'
# The page: parts before, the <svg> of fig-a, and parts after it. The parts
# hold everything that must not be taken for that <svg>, and the page ends
# without a newline.
_page="$_dir/page.html"
_old_svg='<svg class="old" aria-label="1 &gt; 0, a > b"><g><svg><rect/></svg></g><svg/></svg>'
_other='<figure id="fig-b"><svg aria-label="other"><path d="M 0 0"/></svg></figure>'
cat > "$_tmp/before" <<'HTML'
<!doctype html>
<style>/* <figure id="fig-a"> <svg> */ .a > .b { color: red }</style>
<!-- <p>old</p> <figure id="fig-a"><svg aria-label="in a comment"></svg></figure> -->
<script>/* <figure id="fig-a"> <svg> */</script>
<svg aria-label="before the figure"></svg>
<figure id="fig"><svg aria-label="a shorter id"><style/></svg></figure>
<figure class="easy" title="a > b" id='fig-a'>
  <h2>図 A <!-- <svg></svg> --></h2>
HTML
printf '\n  <svg aria-label="second in the figure"></svg>\n</figure>\n%s\r\n<p>終わり</p>' "$_other" > "$_tmp/after"

# write_page <svg> — the page with <svg> in fig-a.
write_page() {
  { cat "$_tmp/before"; printf '%s' "$1"; cat "$_tmp/after"; } > "$_page"
}

# expect_page <raw aria-label> — $_tmp/expected is the page with the
# stand-in's last SVG in fig-a.
expect_page() {
  {
    cat "$_tmp/before"
    printf '<svg role="img" aria-label="%s" xmlns="http://www.w3.org/2000/svg" style="color-scheme: light;" viewBox="0 0 20 20">' "$1"
    cat "$FAKE_STATE/body"
    printf '</svg>'
    cat "$_tmp/after"
  } > "$_tmp/expected"
}

write_page "$_old_svg"
chmod 640 "$_page"
run "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "embed exits 0" 0 "$_rc"
assert_eq "embed prints the absolute page path" "$_page" "$(cat "$_out")"
assert_empty_file "embed prints nothing on stderr" "$_err"
expect_page '1 &gt; 0, a > b'
assert_same_bytes "embed replaces the first svg of the figure, keeps its label, and nothing else" "$_tmp/expected" "$_page"
assert_not_contains "the embedded svg has no notice" "Text is not SVG" "$_page"
assert_eq "embed keeps the mode of the page" "$_page" "$(find "$_page" -perm 640)"
assert_clean "embed leaves no temporary file"
printf '%s\n' -x -f svg --svg-theme light --embed-svg-fonts false -o WORK/figure.svg "$_good" > "$_tmp/expected-args"
sed "s|^$TMPDIR/drawio-figures\.[^/]*/|WORK/|" "$FAKE_STATE/args.svg" > "$_tmp/args"
assert_same_bytes "embed runs draw.io for a light svg of the absolute figure path" "$_tmp/expected-args" "$_tmp/args"
assert_absent "embed exports no png" "$FAKE_STATE/args.png"

run "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "a second embed exits 0" 0 "$_rc"
assert_same_bytes "a second embed changes nothing" "$_tmp/expected" "$_page"

run "$FIGURES" embed "$_page" fig-a "$_good" --label 'R&D <"x"> 図'
assert_eq "--label exits 0" 0 "$_rc"
expect_page 'R&amp;D &lt;&quot;x&quot;&gt; 図'
assert_same_bytes "--label is escaped once and replaces the label" "$_tmp/expected" "$_page"

write_page "<svg aria-label='say \"hi\"'></svg>"
_saved_pwd="$(pwd)"
cd "$_dir"
run "$FIGURES" embed page.html fig-a good.drawio --label ' '
cd "$_saved_pwd"
assert_eq "relative paths and a blank --label exit 0" 0 "$_rc"
assert_eq "relative paths print the absolute page path" "$_page" "$(cat "$_out")"
expect_page 'say &quot;hi&quot;'
assert_same_bytes "a blank --label keeps the old one, in single quotes with a double one inside" "$_tmp/expected" "$_page"

write_page "$_old_svg"
run_fake FAKE_MODE=nonotice "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "an svg without the notice: exits 0" 0 "$_rc"
expect_page '1 &gt; 0, a > b'
assert_same_bytes "an svg without the notice goes in from <svg> to </svg>" "$_tmp/expected" "$_page"

run_fake "FAKE_EDITS=$_page" "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "a page edited while draw.io runs: exits 0" 0 "$_rc"
assert_contains "a page edited while draw.io runs keeps the edit" "added during the run" "$_page"

write_page "$_old_svg"
{ cat "$_page"; printf '\nwritten by somebody else\n'; } > "$_tmp/expected"
run env PATH="$_tmp/race-awk:$PATH" RACE_PAGE="$_page" "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "a page written while embed makes the new one: exits 1" 1 "$_rc"
assert_contains "a page written while embed makes the new one: says so" "$_page changed while embed was replacing the figure; run it again" "$_err"
assert_empty_file "a page written while embed makes the new one: stdout stays empty" "$_out"
assert_same_bytes "a page written while embed makes the new one keeps what was written" "$_tmp/expected" "$_page"
assert_clean "a page written while embed makes the new one: no temporary file is left"

# expect_embed_refused <desc> <text on stderr> <args after the page...> —
# embed exits 1 before draw.io starts and leaves the page alone.
expect_embed_refused() {
  _desc="$1"
  _text="$2"
  shift 2
  cp "$_page" "$_tmp/page-before"
  run "$FIGURES" embed "$_page" "$@"
  assert_eq "$_desc: exits 1" 1 "$_rc"
  assert_contains "$_desc: says so" "$_text" "$_err"
  assert_same_bytes "$_desc: the page stays" "$_tmp/page-before" "$_page"
  assert_absent "$_desc: draw.io does not start" "$FAKE_STATE/args.svg"
}

write_page '<svg aria-label=""></svg>'
expect_embed_refused "no label anywhere" "pass --label" fig-a "$_good"
expect_embed_refused "an unknown figure" 'no <figure id="fig-z">' fig-z "$_good" --label x
expect_embed_refused "an unknown option" "unknown option: --lable" fig-a "$_good" --lable x
expect_embed_refused "--label without a value" "--label needs a value" fig-a "$_good" --label
expect_embed_refused "a missing figure file" "figure not found or not readable: $_dir/missing.drawio" fig-a "$_dir/missing.drawio" --label x
# What draw.io leaves out of the picture, most of it with exit 0.
write_fig "$_dir/D8.drawio" "$_box_a" "<mxCell id=\"n-b\" value=\"B\" parent=\"1\">$_geo</mxCell>"
write_fig "$_dir/D9.drawio" "$_box_a" '<mxCell id="n-b" value="B" vertex="1" parent="1"/>'
write_fig "$_dir/D10.drawio" "${_box_b%</mxCell>}" "$_box_a"
for _rule in D8 D9 D10; do
  expect_embed_refused "a figure with $_rule" "n-b: $_rule: " fig-a "$_dir/$_rule.drawio" --label x
done
write_fig "$_dir/case.drawio" "$_box_a" "$_box_a"
expect_embed_refused "a figure with a finding" "n-a: D1: " fig-a "$_dir/case.drawio" --label x
assert_empty_file "a figure with a finding: stdout stays empty" "$_out"
printf '%s\n%s\n' "$_other" "$_other" > "$_page"
expect_embed_refused "a figure id used twice" '2 figures have id="fig-b"' fig-b "$_good"
printf '<figure id="fig-a"><p>x</p>\n%s\n' "$_other" > "$_page"
expect_embed_refused "a figure with no svg and no end, before another one" 'no <svg> in <figure id="fig-a">' fig-a "$_good" --label x
printf '<figure id="fig-a"><svg aria-label="x"><g></figure>\n%s\n' "$_other" > "$_page"
expect_embed_refused "an svg with no end" 'no </svg> for the <svg> in <figure id="fig-a">' fig-a "$_good"
if [ "$(id -u)" -ne 0 ]; then
  write_page "$_old_svg"
  chmod 444 "$_page"
  expect_embed_refused "a read-only page" "page is not writable" fig-a "$_good"
  chmod 644 "$_page"
fi

printf '==> png\n'
_png="$_dir/out.drawio.png"
run "$FIGURES" png "$_good" "$_png"
assert_eq "png exits 0" 0 "$_rc"
assert_eq "png prints the absolute png path" "$_png" "$(cat "$_out")"
printf '\211PNG\r\n\032\nrest of the image' > "$_tmp/expected"
assert_same_bytes "png writes what draw.io wrote" "$_tmp/expected" "$_png"
printf '%s\n' -x -f png -e -s 2 -b 20 -o WORK/figure.png "$_good" > "$_tmp/expected-args"
sed "s|^$TMPDIR/drawio-figures\.[^/]*/|WORK/|" "$FAKE_STATE/args.png" > "$_tmp/args"
assert_same_bytes "png runs draw.io with the diagram inside, scale 2, and a border" "$_tmp/expected-args" "$_tmp/args"
assert_clean "png leaves no temporary file"
run "$FIGURES" png "$_good" "$_dir/OUT.PNG" --scale 3
assert_eq "--scale and an upper-case extension exit 0" 0 "$_rc"
assert_eq "--scale reaches draw.io" 3 "$(sed -n 6p "$FAKE_STATE/args.png")"

# expect_png_refused <desc> <text on stderr> <args...>
expect_png_refused() {
  _desc="$1"
  _text="$2"
  shift 2
  run "$FIGURES" png "$@"
  assert_eq "$_desc: exits 1" 1 "$_rc"
  assert_contains "$_desc: says so" "$_text" "$_err"
  assert_absent "$_desc: draw.io does not start" "$FAKE_STATE/args.svg"
}
expect_png_refused "an output that is no .png" "must end in .png" "$_good" "$_dir/out.svg"
expect_png_refused "a missing output directory" "output directory not found" "$_good" "$_dir/none/out.png"
expect_png_refused "scale 0" "--scale must be a positive integer: 0" "$_good" "$_png" --scale 0
expect_png_refused "scale 1.5" "--scale must be a positive integer: 1.5" "$_good" "$_png" --scale 1.5
expect_png_refused "a missing figure" "figure not found" "$_dir/missing.drawio" "$_png"
cp "$_good" "$_dir/figure.png"
expect_png_refused "the figure itself as the output" "same file as the figure" "$_dir/figure.png" "$_dir/figure.png"
expect_png_refused "a figure with a finding" "n-a: D1: " "$_dir/case.drawio" "$_png"
for _rule in D8 D9 D10; do
  expect_png_refused "a figure with $_rule" "n-b: $_rule: " "$_dir/$_rule.drawio" "$_png"
done
expect_png_refused "an unknown option" "unknown option: --scal" "$_good" "$_png" --scal 3
mkdir "$_dir/directory.png"
expect_png_refused "a directory as the output" "output path is a directory" "$_good" "$_dir/directory.png"
if [ "$(id -u)" -ne 0 ]; then
  mkdir "$_dir/locked"
  echo "a read-only png" > "$_dir/read-only.png"
  write_page "$_old_svg"
  cp "$_page" "$_dir/locked/page.html"
  chmod 555 "$_dir/locked"
  chmod 444 "$_dir/read-only.png"
  expect_png_refused "a read-only output directory" "output directory is not writable" "$_good" "$_dir/locked/out.png"
  expect_png_refused "a read-only png" "output file is not writable" "$_good" "$_dir/read-only.png"
  # embed needs the directory only at the end, for the new page.
  run "$FIGURES" embed "$_dir/locked/page.html" fig-a "$_good"
  assert_eq "a page in a read-only directory: embed exits 1" 1 "$_rc"
  assert_contains "a page in a read-only directory: embed says so" "cannot write in $_dir/locked" "$_err"
  assert_empty_file "a page in a read-only directory: stdout stays empty" "$_out"
  assert_same_bytes "a page in a read-only directory stays" "$_page" "$_dir/locked/page.html"
  assert_clean "a page in a read-only directory: no temporary file is left"
fi

printf '==> failed and incomplete exports\n'
# expect_export_failure <setting of the stand-in> <text on stderr> — embed and
# png both exit 1 and leave the page and the PNG as they were.
expect_export_failure() {
  run_fake "$1" "$FIGURES" embed "$_page" fig-a "$_good"
  assert_eq "$1: embed exits 1" 1 "$_rc"
  assert_contains "$1: embed says so" "$2" "$_err"
  assert_same_bytes "$1: the page stays" "$_tmp/page-before" "$_page"
  run_fake "$1" "$FIGURES" png "$_good" "$_png"
  assert_eq "$1: png exits 1" 1 "$_rc"
  assert_contains "$1: png says so" "$2" "$_err"
  assert_same_bytes "$1: the png stays" "$_tmp/png-before" "$_png"
  assert_clean "$1: no temporary file is left"
}
write_page "$_old_svg"
cp "$_page" "$_tmp/page-before"
echo "the png from before" > "$_png"
cp "$_png" "$_tmp/png-before"
expect_export_failure FAKE_MODE=nothing "draw.io exited 0 but wrote no file"
assert_contains "the output of draw.io is shown on failure" "stand-in output" "$_err"
expect_export_failure FAKE_MODE=exit3 "draw.io failed (exit 3)"
assert_contains "the last line of draw.io is shown" "failure line 30." "$_err"
assert_contains "the last 20 lines of draw.io are shown" "failure line 11." "$_err"
assert_not_contains "earlier lines of draw.io are not shown" "failure line 10." "$_err"
expect_export_failure FAKE_MODE=noids "the exported SVG has no data-cell-id"
expect_export_failure 'FAKE_DROP=n-b user&amp;obj' "draw.io left out cells of $_good: n-b"
assert_contains "every cell that is left out is named" "user&obj" "$_err"
expect_export_failure FAKE_EMPTY=e-cells "draw.io left out cells of $_good: e-cells"
run_fake FAKE_EMPTY=n-b "$FIGURES" png "$_good" "$_dir/new.png"
assert_eq "an empty group of a cell that is no edge is no failure" 0 "$_rc"
run_fake FAKE_MODE=notpng "$FIGURES" png "$_good" "$_png"
assert_eq "a png without the PNG signature exits 1" 1 "$_rc"
assert_contains "a png without the PNG signature: says so" "did not write a PNG file" "$_err"
assert_same_bytes "a png without the PNG signature: the old one stays" "$_tmp/png-before" "$_png"
run_fake FAKE_MODE=notpng "$FIGURES" png "$_good" "$_dir/never.png"
assert_absent "a failed png creates no file" "$_dir/never.png"
run_fake FAKE_MODE=pngexit3 "$FIGURES" png "$_good" "$_png"
assert_eq "only the png export fails: exits 1" 1 "$_rc"
assert_contains "only the png export fails: says so" "draw.io failed (exit 3)" "$_err"
assert_same_bytes "only the png export fails: the old one stays" "$_tmp/png-before" "$_png"
assert_clean "a failed png leaves no temporary file"
run_fake FAKE_MODE=noend "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "an svg that is cut off: embed exits 1" 1 "$_rc"
assert_contains "an svg that is cut off: embed says so" "the exported SVG has no <svg> element" "$_err"
assert_same_bytes "an svg that is cut off: the page stays" "$_tmp/page-before" "$_page"
assert_clean "an svg that is cut off: no temporary file is left"

# A grep or an awk that fails is not taken for a clean result or a finding.
run env PATH="$_tmp/bad-grep:$PATH" "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "a grep that fails: embed exits 1" 1 "$_rc"
assert_contains "a grep that fails: embed says so" "cannot compare the cells of $_good with the exported SVG: grep exited 2" "$_err"
assert_same_bytes "a grep that fails: the page stays" "$_tmp/page-before" "$_page"
assert_clean "a grep that fails: no temporary file is left"
run env PATH="$_tmp/cells-awk:$PATH" "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "an awk that cannot list the cells: embed exits 1" 1 "$_rc"
assert_contains "an awk that cannot list the cells: embed says so" "cannot list the cells of $_good" "$_err"
assert_same_bytes "an awk that cannot list the cells: the page stays" "$_tmp/page-before" "$_page"
for _command in check png; do
  if [ "$_command" = png ]; then
    set -- "$_good" "$_png"
  else
    set -- "$_good"
  fi
  run env PATH="$_tmp/bad-awk:$PATH" "$FIGURES" "$_command" "$@"
  assert_eq "an awk that fails: $_command exits 1" 1 "$_rc"
  assert_eq "an awk that fails: $_command says that only" "drawio-figures: check failed: awk exited 2" "$(cat "$_err")"
  assert_empty_file "an awk that fails: $_command prints nothing on stdout" "$_out"
done
assert_absent "an awk that fails: draw.io does not start" "$FAKE_STATE/args.svg"
assert_same_bytes "an awk that fails: the png stays" "$_tmp/png-before" "$_png"

# Cells that the file hides are not expected in the SVG; an edge to one is.
# Nor is a cell without an id, which has no data-cell-id to look for.
write_fig "$_dir/hidden.drawio" "$_box_a" \
  "<mxCell value=\"no id\" vertex=\"1\" parent=\"1\">$_geo</mxCell>" \
  "<mxCell id=\"layer\" parent=\"0\" visible=\"0\"/>" \
  "<mxCell id=\"in-layer\" vertex=\"1\" parent=\"layer\">$_geo</mxCell>" \
  "<mxCell id=\"deep\" vertex=\"1\" parent=\"in-layer\">$_geo</mxCell>" \
  "<mxCell id=\"folded\" vertex=\"1\" collapsed=\"1\" parent=\"1\">$_geo</mxCell>" \
  "<mxCell id=\"in-folded\" vertex=\"1\" parent=\"folded\">$_geo</mxCell>"
run_fake "FAKE_DROP=layer in-layer deep in-folded" "$FIGURES" png "$_dir/hidden.drawio" "$_dir/new.png"
assert_eq "hidden cells, cells inside hidden or collapsed ones, and cells without an id may be missing" 0 "$_rc"
run_fake "FAKE_DROP=folded" "$FIGURES" png "$_dir/hidden.drawio" "$_dir/new.png"
assert_eq "a collapsed cell itself may not be missing" 1 "$_rc"

printf '==> no draw.io\n'
# copy_script <file> <DRAWIO_TIMEOUT> <DRAWIO_APP>
copy_script() {
  sed -e "s|^DRAWIO_TIMEOUT=.*|DRAWIO_TIMEOUT=$2|" -e "s|^DRAWIO_APP=.*|DRAWIO_APP=\"$3\"|" "$FIGURES" > "$1"
  chmod +x "$1"
}
_no_app="$_tmp/no-app.sh"
copy_script "$_no_app" 60 "$_tmp/no such app"
run env PATH="$_tmp/tools" "$SH" "$_no_app" embed "$_page" fig-a "$_good"
assert_eq "embed without draw.io exits 2" 2 "$_rc"
assert_eq "embed without draw.io says so in one line" 1 "$(grep -c 'no draw.io' "$_err")"
assert_same_bytes "embed without draw.io: the page stays" "$_tmp/page-before" "$_page"
run env PATH="$_tmp/tools" "$SH" "$_no_app" png "$_good" "$_png"
assert_eq "png without draw.io exits 2" 2 "$_rc"
assert_same_bytes "png without draw.io: the png stays" "$_tmp/png-before" "$_png"
assert_clean "no draw.io: no temporary file is left"
run env PATH="$_tmp/tools" "$SH" "$_no_app" check "$_good"
assert_eq "check needs no draw.io" 0 "$_rc"
run env PATH="$_tmp/tools" "$SH" "$_no_app" png "$_dir/case.drawio" "$_png"
assert_eq "a finding comes before a missing draw.io" 1 "$_rc"
run env PATH="$_tmp/tools" "$SH" "$_no_app" embed "$_page" fig-z "$_good"
assert_eq "an unknown figure comes before a missing draw.io" 1 "$_rc"
mkdir "$_tmp/the app"
cp "$_tmp/bin/drawio" "$_tmp/the app/draw.io"
copy_script "$_tmp/app.sh" 60 "$_tmp/the app/draw.io"
run env PATH="$_tmp/tools" "$SH" "$_tmp/app.sh" png "$_good" "$_dir/new.png"
assert_eq "the app is used when drawio is not on PATH" 0 "$_rc"

printf '==> time limit and processes\n'
run_fake FAKE_MODE=slow "$FIGURES" embed "$_page" fig-a "$_good"
assert_eq "a run within the limit exits 0" 0 "$_rc"
# shellcheck disable=SC2046 # one argument per pid
assert_dead "no sleep of the watch is left after a normal run" $(cat "$FAKE_STATE/sleeps")
if [ -s "$FAKE_STATE/sleeps" ]; then
  pass "the watch slept during that run"
else
  fail "the watch slept during that run"
fi

cp "$_tmp/page-before" "$_page"
_short="$_tmp/short-limit.sh"
copy_script "$_short" 1 "$_tmp/no such app"
_start="$(date +%s)"
run_fake FAKE_MODE=hang "$_short" embed "$_page" fig-a "$_good"
assert_eq "a run over the limit exits 1" 1 "$_rc"
assert_before_hang_ends "a run over the limit is stopped, TERM ignored" "$_start"
assert_contains "a run over the limit says so" "draw.io did not finish within 1 seconds" "$_err"
assert_same_bytes "a run over the limit: the page stays" "$_tmp/page-before" "$_page"
# shellcheck disable=SC2046 # one argument per pid
assert_dead "a run over the limit: draw.io and its child are gone" $(cat "$FAKE_STATE/pids" "$FAKE_STATE/sleeps")
assert_eq "a run over the limit: no process of the script is left" "" "$(processes_of "$_short")"
assert_clean "a run over the limit: no temporary file is left"

# start_embed <FAKE_MODE> <script> — run an embed in the background, with its
# process id in $_script_pid, and wait until the stand-in has started.
start_embed() {
  rm -rf "$FAKE_STATE"
  mkdir "$FAKE_STATE"
  FAKE_MODE="$1" "$2" embed "$_page" fig-a "$_good" >"$_out" 2>"$_err" &
  _script_pid=$!
  _tries=0
  while [ ! -s "$FAKE_STATE/pids" ] && [ "$_tries" -lt 100 ]; do
    "$_sleep" 0.1
    _tries=$((_tries + 1))
  done
}

# TERM in the second between the TERM and the KILL for a run over the limit.
# The wrapper is gone by then, so only the watch still knows its child. On a
# slow machine the signal may come after that second; the child is gone then
# too.
start_embed wrapper "$_short"
_wrapper="$(sed -n 1p "$FAKE_STATE/pids")"
_tries=0
while kill -0 "$_wrapper" 2>/dev/null && [ "$_tries" -lt 200 ]; do
  "$_sleep" 0.05
  _tries=$((_tries + 1))
done
_start="$(date +%s)"
kill -TERM "$_script_pid" 2>/dev/null || true
_rc=0
wait "$_script_pid" || _rc=$?
assert_eq "TERM while a run over the limit is stopped: exits 1" 1 "$_rc"
assert_before_hang_ends "TERM while a run over the limit is stopped: the script does not wait for draw.io" "$_start"
# shellcheck disable=SC2046 # one argument per pid
assert_dead "TERM while a run over the limit is stopped: the child of draw.io is gone" $(cat "$FAKE_STATE/pids" "$FAKE_STATE/sleeps")
assert_eq "TERM while a run over the limit is stopped: no process of the script is left" "" "$(processes_of "$_short")"
assert_clean "TERM while a run over the limit is stopped: no temporary file is left"

# A signal while draw.io runs (the 60-second limit is far away). HUP is left
# out where this test itself ignores it (nohup), since the script then does
# too. INT has no case: a background command of a shell ignores it.
_long="$_tmp/long-limit.sh"
copy_script "$_long" 60 "$_tmp/no such app"
_signals="TERM"
[ -n "$("$SH" -c 'kill -HUP $$; echo ignored' 2>/dev/null)" ] || _signals="TERM HUP"
for _signal in $_signals; do
  start_embed hang "$_long"
  if [ -n "$(processes_of "$_long")" ]; then
    pass "$_signal: the script runs before the signal"
  else
    fail "$_signal: the script runs before the signal"
  fi
  _start="$(date +%s)"
  kill -"$_signal" "$_script_pid"
  _rc=0
  wait "$_script_pid" || _rc=$?
  assert_eq "$_signal ends the script with 1" 1 "$_rc"
  assert_before_hang_ends "$_signal: the script does not wait for draw.io" "$_start"
  assert_same_bytes "$_signal: the page stays" "$_tmp/page-before" "$_page"
  # shellcheck disable=SC2046 # one argument per pid
  assert_dead "$_signal: draw.io, its child, and the watch are gone" $(cat "$FAKE_STATE/pids" "$FAKE_STATE/sleeps")
  assert_eq "$_signal: no process of the script is left" "" "$(processes_of "$_long")"
  assert_clean "$_signal: no temporary file is left"
done

printf '==> the drawio-figures skill\n'
# check-skill-sync.sh compares SKILL.md and prompts/ only, not style.md and
# samples/.
_skill="$PROJECT_ROOT/.claude/skills/drawio-figures"
for _copy in .agents/skills templates/base/.claude/skills templates/base/.agents/skills; do
  assert_eq "$_copy/drawio-figures is the same as the one in .claude/skills" "" \
    "$(diff -r "$_skill" "$PROJECT_ROOT/$_copy/drawio-figures" 2>&1)"
done

# The colors of the page template, one per line.
sed -n '/^  :root {$/,/}/s/.*: \(#[0-9a-f]*\);$/\1/p' "$PROJECT_ROOT/.claude/skills/plan/visual-template.html" > "$_tmp/palette"
assert_contains "the page template has the colors to compare with" "#1f5fbf" "$_tmp/palette"

# foreign_colors <file> — the colors in it that the page template lacks: every
# hexadecimal one, and every value of a color setting (fillColor=red).
foreign_colors() {
  {
    grep -Eo '#[0-9A-Fa-f]{3,8}' "$1"
    grep -Eo "[Cc]olor='?[^;'\`]+" "$1" | sed "s/^[^=]*='*//"
  } | LC_ALL=C sort -u | grep -Fxv -e none -f "$_tmp/palette" || true
}
assert_eq "style.md uses the colors of the page template only" "" "$(foreign_colors "$_skill/style.md")"

_samples=0
for _sample in "$_skill/samples/"*; do
  _name="${_sample##*/}"
  _samples=$((_samples + 1))
  run "$FIGURES" check "$_sample"
  assert_eq "$_name: check exits 0" 0 "$_rc"
  assert_empty_file "$_name: check prints nothing" "$_out"
  assert_eq "$_name: the frame is 1080 wide" 1080 \
    "$(tr '\n' ' ' < "$_sample" | sed -n 's/.*<mxCell id="frame"[^>]*> *<mxGeometry width="\([0-9]*\)".*/\1/p')"
  assert_eq "$_name: the colors of the page template only" "" "$(foreign_colors "$_sample")"
done
assert_eq "there are six samples" 6 "$_samples"
_boxes="$(grep -c '<mxCell id="n-' "$_skill/samples/easy-before-after.drawio")" || true
if [ "$_boxes" -ge 1 ] && [ "$_boxes" -le 5 ]; then
  pass "easy-before-after.drawio has 1 to 5 n-* boxes"
else
  fail "easy-before-after.drawio has 1 to 5 n-* boxes"
  printf '    boxes: %s\n' "$_boxes"
fi
find "$_skill/samples" -type f | sed 's|.*/||' | LC_ALL=C sort > "$_tmp/expected"
sed -n 's/^|.*(samples\/\([^)]*\)) |$/\1/p' "$_skill/SKILL.md" | LC_ALL=C sort > "$_tmp/listed"
assert_same_bytes "the table of SKILL.md lists every sample once" "$_tmp/expected" "$_tmp/listed"

printf '\ndrawio-figures tests: %s passed, %s failed, %s total\n' "$_pass" "$_fail" "$_total"
[ "$_fail" -eq 0 ]
