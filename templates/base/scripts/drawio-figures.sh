#!/usr/bin/env sh
set -eu

# drawio-figures.sh — check a draw.io figure written as XML, embed it in a
# plan's visual review page as inline SVG, or export it as a PNG, with the
# draw.io desktop CLI.
#
# Usage:
#   scripts/drawio-figures.sh check <fig.drawio>
#   scripts/drawio-figures.sh embed <page.html> <figure-id> <fig.drawio> [--label <text>]
#   scripts/drawio-figures.sh png <fig.drawio> <out.drawio.png> [--scale <n>]
#   scripts/drawio-figures.sh --help
#
# Subcommands:
#   check   Read the XML of <fig.drawio> (draw.io does not start) and print
#           one finding per line on stdout as
#           "<cell id or file>: <rule>: <detail>"; print nothing when there
#           is none. draw.io writes a figure with parts missing and exits 0
#           for most of these, so they are looked for here:
#           D1 an id used twice; D2 a parent that is no cell; D3 an edge
#           without <mxGeometry as="geometry">; D4 an edge end tied to
#           nothing: a source or target that is no cell, or neither a source
#           (target) nor an <mxPoint as="sourcePoint"> ("targetPoint"); D5 an
#           attribute value with a bare "<" or "&", or text in a tag that is
#           not name="value" (an unescaped quote in a value); D6 a label of
#           an html=1 cell with a tag draw.io drops, such as &lt;slug&gt;;
#           D7 no shape to draw, no <mxGraphModel> (a compressed
#           <diagram>), or more than one <diagram> (only the first page is
#           exported, and only its cells are checked); D8 a cell with neither
#           vertex="1" nor edge="1" that is not the root or a layer; D9 a
#           shape without <mxGeometry as="geometry">, or without a width and a
#           height in it (relative="1", as on the label of a line, needs
#           none); D10 a tag not closed, an end tag without its start, an
#           attribute written twice, or a comment with "--" in it. The text of
#           a comment is skipped. A figure with a stray quote (D5) gets no
#           D8-D10, since the quote can hide the tags after it. Other mistakes
#           in the XML are not found.
#   embed   Export <fig.drawio> as SVG and put it in the place of the first
#           <svg> of <figure id="<figure-id>"> in <page.html>; every other
#           byte of the page stays. The SVG is fixed to the light theme,
#           gets role="img" and an aria-label (--label, else the one of the
#           <svg> it replaces), and loses draw.io's "Text is not SVG"
#           notice. Prints the absolute page path on stdout.
#   png     Export <fig.drawio> as a PNG that keeps a copy of the diagram,
#           so that draw.io opens it again, and print its absolute path on
#           stdout. <out.drawio.png> must end in .png. Default: --scale 2 (a
#           positive integer).
#
# embed and png export nothing when check has a finding (printed on stderr).
# Both export the SVG first and compare it with the figure, since draw.io
# exits 0 when it drops a cell: a cell whose id is on no data-cell-id, and
# an edge whose group is empty, fail the command. Cells that the file hides
# (visible="0", or inside a hidden or collapsed cell) are not expected. The
# page or PNG is replaced only at the end, so it stays as it was when
# anything fails. embed also fails when somebody else, such as a second
# embed, writes the page while it makes the new one. draw.io is stopped after
# 60 seconds.
#
# Exit codes:
#   0  success, or check found nothing
#   1  usage error, missing or invalid input, check findings, or a failed,
#      timed-out, or incomplete export
#   2  embed and png only: no draw.io (`drawio` on PATH, or draw.io.app in
#      /Applications)

# Seconds one draw.io run may take.
DRAWIO_TIMEOUT=60
# Where the macOS app keeps the CLI when `drawio` is not on PATH.
DRAWIO_APP="/Applications/draw.io.app/Contents/MacOS/draw.io"

usage() {
  cat <<'USAGE'
Usage:
  scripts/drawio-figures.sh check <fig.drawio>
  scripts/drawio-figures.sh embed <page.html> <figure-id> <fig.drawio> [--label <text>]
  scripts/drawio-figures.sh png <fig.drawio> <out.drawio.png> [--scale <n>]
  scripts/drawio-figures.sh --help
Check:
  Reads the XML only (no draw.io) and prints one finding per line on stdout ("<cell id or file>: <rule>: <detail>").
  D1 repeated id, D2 unknown parent, D3 edge without geometry, D4 edge end tied to nothing,
  D5 bare "<" or "&" or an unescaped quote, D6 label tag that draw.io drops, D7 nothing to draw,
  D8 cell without vertex="1" or edge="1", D9 shape without geometry or size,
  D10 unclosed tag, end tag without a start, repeated attribute, or "--" in a comment.
Embed:
  Replaces the first <svg> of <figure id="<figure-id>"> with the exported SVG and leaves the rest of the page as it is.
  --label is the aria-label; without it the label of the replaced <svg> stays.
Png:
  Writes a PNG that draw.io can open again. --scale is a positive integer (default 2).
Exit codes:
  0 success, 1 any error or finding, 2 no draw.io (embed and png only).
USAGE
}

warn() {
  printf 'drawio-figures: %s\n' "$*" >&2
}

die() {
  _code="$1"
  shift
  warn "$@"
  exit "$_code"
}

usage_error() {
  usage >&2
  exit 1
}

_work=""
_stage=""
_drawio_pid=""
_watch_pid=""
cleanup() {
  trap '' HUP INT TERM
  if [ -n "$_watch_pid" ]; then
    kill "$_watch_pid" 2>/dev/null || true
    wait "$_watch_pid" 2>/dev/null || true
  fi
  if [ -n "$_drawio_pid" ]; then
    stop_tree "$_drawio_pid"
    wait "$_drawio_pid" 2>/dev/null || true
  fi
  if [ -n "$_stage" ]; then
    rm -rf "$_stage"
  fi
  if [ -n "$_work" ]; then
    rm -rf "$_work"
  fi
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# parent_dir <path> — the directory part of <path> ("." when there is none).
parent_dir() {
  case "$1" in
    */*)
      _parent="${1%/*}"
      printf '%s\n' "${_parent:-/}"
      ;;
    *)
      printf '.\n'
      ;;
  esac
}

# abs_path <path> — absolute form of <path>; its parent directory must exist.
abs_path() {
  _dir="$(parent_dir "$1")"
  _base="${1##*/}"
  _dir="$(CDPATH='' cd -- "$_dir" && pwd)" || return 1
  case "$_dir" in
    /) printf '/%s\n' "$_base" ;;
    *) printf '%s/%s\n' "$_dir" "$_base" ;;
  esac
}

# require_positive_int <option> <value>
require_positive_int() {
  case "$2" in
    ''|0*|*[!0-9]*) die 1 "$1 must be a positive integer: $2" ;;
  esac
}

# require_figure <fig.drawio>
require_figure() {
  if [ ! -f "$1" ] || [ ! -r "$1" ]; then
    die 1 "figure not found or not readable: $1"
  fi
}

# TAG_AWK — awk functions that cut a document into tags, put in front of each
# awk program below. The program sets REST to the text and POS to 0. Quotes
# are written as escapes because the text sits in a single-quoted shell
# string.
TAG_AWK='
  function skip(n) {
    REST = substr(REST, n + 1)
    POS += n
  }

  # tag_end(s) — position of the ">" that ends the tag at the head of s,
  # skipping any ">" inside a quoted value; 0 when there is none. An unclosed
  # quote falls back to the first ">".
  function tag_end(s,    e, k, j, q, n) {
    e = index(s, ">")
    if (e == 0) return 0
    k = 1
    while (match(substr(s, k + 1, e - k), "[\"\047]")) {
      k += RSTART
      q = substr(s, k, 1)
      j = index(substr(s, k + 1, e - k), q)
      if (j == 0) j = index(substr(s, k + 1), q)
      if (j == 0) return index(s, ">")
      k += j
      if (k > e) {
        n = index(substr(s, k + 1), ">")
        if (n == 0) return 0
        e = k + n
      }
    }
    return e
  }

  # next_tag() — go to the next tag of REST and return 1, or 0 at the end of
  # the text. Sets NAME ("/name" for an end tag), ATTRS (the text after the
  # name), and START, the offset of its "<" from 0; POS is then the offset
  # after its ">". Comments and declarations are skipped; BAD_COMMENT is
  # whether one of the comments is not allowed in XML.
  function next_tag(    c, e, body) {
    while ((e = index(REST, "<")) > 0) {
      skip(e - 1)
      START = POS
      c = substr(REST, 2, 1)
      if (substr(REST, 1, 4) == "<!--") {
        e = index(substr(REST, 5), "-->")
        # The "-" added at the end finds a comment that ends with "--->".
        if (e == 0 || index(substr(REST, 5, e - 1) "-", "--")) BAD_COMMENT = 1
        if (e == 0) return 0
        skip(e + 6)
      } else if (c == "!" || c == "?") {
        e = index(REST, ">")
        if (e == 0) return 0
        skip(e)
      } else if (c ~ /[A-Za-z\/]/ && (e = tag_end(REST)) > 0) {
        body = substr(REST, 2, e - 2)
        skip(e)
        if (match(body, /^\/?[A-Za-z][A-Za-z0-9:_.-]*/)) {
          NAME = substr(body, 1, RLENGTH)
          ATTRS = substr(body, RLENGTH + 1)
          return 1
        }
      } else skip(1)
    }
    return 0
  }

  # parse_attrs() — read ATTRS into ATTR[name] (raw values; the first of a
  # repeated attribute wins) and ATTR_NAME[1..NATTR]. CLOSED is whether the
  # tag closes itself ("/>"). STRAY is the first text that is not
  # name="value", and REPEATED the first attribute that is there twice; XML
  # allows neither.
  function parse_attrs(    t, name, v, q, k, bad) {
    split("", ATTR)
    NATTR = 0
    STRAY = ""
    REPEATED = ""
    t = ATTRS
    CLOSED = (substr(t, length(t)) == "/")
    if (CLOSED) t = substr(t, 1, length(t) - 1)
    while (match(t, /[^ \t\r\n]/)) {
      t = substr(t, RSTART)
      if (!match(t, "^[^ \t\r\n/>=\"\047]+")) {
        if (STRAY == "") STRAY = substr(t, 1, 1)
        t = substr(t, 2)
        continue
      }
      name = substr(t, 1, RLENGTH)
      t = substr(t, RLENGTH + 1)
      v = ""
      bad = 1
      if (match(t, /^[ \t\r\n]*=[ \t\r\n]*/)) {
        t = substr(t, RLENGTH + 1)
        q = substr(t, 1, 1)
        if (q == "\"" || q == "\047") {
          k = index(substr(t, 2), q)
          if (k == 0) { v = substr(t, 2); t = "" }
          else { v = substr(t, 2, k - 1); t = substr(t, k + 2); bad = 0 }
        } else {
          match(t, /^[^ \t\r\n>]*/)
          v = substr(t, 1, RLENGTH)
          t = substr(t, RLENGTH + 1)
        }
      }
      if (bad && STRAY == "") STRAY = name
      if (!(name in ATTR)) {
        ATTR[name] = v
        ATTR_NAME[++NATTR] = name
      } else if (REPEATED == "") REPEATED = name
    }
  }

  function attr(name) {
    return (name in ATTR) ? ATTR[name] : ""
  }

  # char_ref(e) — the character of a reference such as #60 or #x3c when it is
  # printable ASCII; any other reference stays as it is written.
  function char_ref(e,    n, i) {
    n = 0
    if (e ~ /^#x/) {
      e = tolower(e)
      for (i = 3; i <= length(e); i++) n = n * 16 + index("0123456789abcdef", substr(e, i, 1)) - 1
    } else n = substr(e, 2) + 0
    return (n >= 32 && n < 127) ? sprintf("%c", n) : "&" e ";"
  }

  # decode(v) — v with its entities replaced once, from left to right, so
  # that &amp;lt; gives &lt; and not "<".
  function decode(v,    out, e, k) {
    out = ""
    while (match(v, /&(amp|lt|gt|quot|apos|#[0-9]+|#x[0-9A-Fa-f]+);/)) {
      e = substr(v, RSTART + 1, RLENGTH - 2)
      k = RSTART + RLENGTH
      out = out substr(v, 1, RSTART - 1)
      if (e == "amp") out = out "&"
      else if (e == "lt") out = out "<"
      else if (e == "gt") out = out ">"
      else if (e == "quot") out = out "\""
      else if (e == "apos") out = out "\047"
      else out = out char_ref(e)
      v = substr(v, k)
    }
    return out v
  }
'

# scan_figure <findings|cells> <fig.drawio> — "findings" prints the findings
# of the rules D1-D10, one per line in rule order, and exits 1 when there is
# any. "cells" prints "edge <id>" or "cell <id>" for each cell that draw.io
# must draw. The figure is read on stdin so that a name like a=b.drawio is
# not taken for an awk assignment.
scan_figure() {
  LC_ALL=C awk -v mode="$1" "$TAG_AWK"'
    BEGIN {
      DOC = ""
      NCELL = 0; NDIAGRAM = 0; HAS_MODEL = 0; CELL = 0; IN_OBJECT = 0
      ROOT = 0; DEPTH = 0; MISREAD = 0
      # The elements that draw.io keeps in an html=1 label.
      n = split("b i u s em strong strike br hr div p span font sub sup small big code pre ul ol li table thead tbody tr td th h1 h2 h3 h4 h5 h6 a img", NAMES, " ")
      for (i = 1; i <= n; i++) HTML_NAME[NAMES[i]] = 1
    }

    { DOC = DOC $0 "\n" }

    function add(rule, label, detail) {
      FINDING[rule, ++NFINDING[rule]] = label ": D" rule ": " detail
    }

    # id_attr(name) — an id as draw.io reads it: decoded, and on one line.
    function id_attr(name,    v) {
      v = attr(name)
      gsub(/[\t\r\n]/, " ", v)
      return decode(v)
    }

    # open_tag(label) — put the start tag just parsed on the stack of open
    # tags, OPEN[1..DEPTH], unless it closes itself. label is what a finding
    # about it starts with.
    function open_tag(label) {
      if (CLOSED) return
      OPEN[++DEPTH] = NAME
      OPEN_LABEL[DEPTH] = label
    }

    # close_to(level, name) — take the open tags off the stack down to level.
    # The end tag of all but <name> is missing (D10).
    function close_to(level, name) {
      for (; DEPTH >= level; DEPTH--) {
        if (OPEN[DEPTH] != name) add(10, OPEN_LABEL[DEPTH], "<" OPEN[DEPTH] "> has no </" OPEN[DEPTH] ">")
        if (DEPTH == CELL_LEVEL) { CELL = 0; CELL_LEVEL = 0; LABEL = "file" }
        if (DEPTH == IN_OBJECT) IN_OBJECT = 0
      }
    }

    # check_values(label) — D5, and D10 for a repeated attribute, on the tag
    # just parsed.
    function check_values(label,    i, name, v) {
      for (i = 1; i <= NATTR; i++) {
        name = ATTR_NAME[i]
        v = ATTR[name]
        if (index(v, "<")) add(5, label, name " has a bare \"<\"; write &lt;")
        gsub(/&(amp|lt|gt|quot|apos|#[0-9]+|#x[0-9A-Fa-f]+);/, "", v)
        if (index(v, "&")) add(5, label, name " has a bare \"&\", or an entity that XML does not define; write &amp;")
      }
      if (STRAY != "") add(5, label, "text in <" NAME "> that is not name=\"value\": " STRAY " (an unescaped quote in a value? write &quot;)")
      if (REPEATED != "") add(10, label, "<" NAME "> has " REPEATED " more than once")
    }

    # html_style(style) — whether the last html= of a style turns HTML
    # labels on.
    function html_style(style,    part, n, i, on) {
      on = 0
      n = split(style, part, ";")
      for (i = 1; i <= n; i++) if (index(part[i], "html=") == 1) on = (part[i] == "html=1")
      return on
    }

    # check_label(label, v) — D6 on the raw label v of an html=1 cell. A tag
    # with no ">" after it is dropped too, with the rest of the label.
    function check_label(label, v,    tag, name, open, seen) {
      v = decode(v)
      while (match(v, /<\/?[A-Za-z][^ \t\r\n\/<>]*/)) {
        tag = substr(v, RSTART + 1, RLENGTH - 1)
        v = substr(v, RSTART + RLENGTH)
        open = (index(v, ">") == 0)
        name = tolower(tag)
        sub(/^\//, "", name)
        if (((name in HTML_NAME) && !open) || (name in seen)) continue
        seen[name] = 1
        add(6, label, "the label has <" tag (open ? "" : ">") " as a tag, and draw.io drops it; write &amp;lt;" tag (open ? "" : "&amp;gt;") " to show it")
      }
    }

    function start_cell(    id, label) {
      CELL = ++NCELL
      id = IN_OBJECT ? OBJECT_ID : id_attr("id")
      LABEL = (id != "") ? id : ("cell#" CELL)
      ID[CELL] = id
      NAME_OF[CELL] = LABEL
      if (id != "" && ++USES[id] == 1) CELL_OF[id] = CELL
      HAS_PARENT[CELL] = ("parent" in ATTR)
      if (!HAS_PARENT[CELL] && !ROOT) ROOT = CELL
      PARENT[CELL] = id_attr("parent")
      EDGE[CELL] = (attr("edge") == "1")
      VERTEX[CELL] = (attr("vertex") == "1")
      HIDDEN[CELL] = (attr("visible") == "0")
      COLLAPSED[CELL] = (attr("collapsed") == "1")
      SOURCE[CELL] = id_attr("source")
      TARGET[CELL] = id_attr("target")
      check_values(LABEL)
      label = IN_OBJECT ? OBJECT_LABEL : attr("value")
      # D5 already covers a label with a bare "<" or a stray quote.
      if (html_style(attr("style")) && !index(label, "<") && STRAY == "") check_label(LABEL, label)
      open_tag(LABEL)
      OBJECT_USED = 1
      if (CLOSED) { CELL = 0; LABEL = "file" } else CELL_LEVEL = DEPTH
    }

    function start_object(    label) {
      OBJECT_ID = id_attr("id")
      OBJECT_LABEL = attr("label")
      label = (OBJECT_ID != "") ? OBJECT_ID : "file"
      check_values(label)
      open_tag(label)
      IN_OBJECT = CLOSED ? 0 : DEPTH
      OBJECT_USED = 0
    }

    function start_tag(    object) {
      parse_attrs()
      if (STRAY != "") MISREAD = 1
      if (NAME == "diagram") NDIAGRAM++
      # draw.io exports the first page only, and every page has its own ids.
      if (NDIAGRAM > 1) { open_tag("file"); return }
      if (NAME == "mxGraphModel") HAS_MODEL = 1
      object = (NAME == "object" || NAME == "UserObject")
      if (object || NAME == "mxCell") {
        # A cell holds no other cell, and an object holds one, so the one
        # that is still open here was not closed. draw.io loses a cell that
        # sits inside another.
        if (CELL) close_to(CELL_LEVEL, "")
        if (IN_OBJECT && OBJECT_USED) close_to(IN_OBJECT, "")
        if (object) start_object()
        else start_cell()
        return
      }
      check_values(LABEL)
      open_tag(LABEL)
      if (!CELL) return
      if (NAME == "mxGeometry" && attr("as") == "geometry") {
        GEOMETRY[CELL] = 1
        if (attr("relative") == "1" || (attr("width") + 0 > 0 && attr("height") + 0 > 0)) SIZED[CELL] = 1
      }
      if (NAME == "mxPoint" && attr("as") == "sourcePoint") SOURCE_POINT[CELL] = 1
      if (NAME == "mxPoint" && attr("as") == "targetPoint") TARGET_POINT[CELL] = 1
    }

    function end_tag(    name, level) {
      name = substr(NAME, 2)
      level = DEPTH
      while (level > 0 && OPEN[level] != name) level--
      if (level) close_to(level, name)
      else add(10, LABEL, "</" name "> closes no open <" name ">" ((!CELL && NCELL) ? ", after cell " NAME_OF[NCELL] : ""))
    }

    # undrawn(i) — whether the file itself keeps cell i out of the picture:
    # it is hidden, or inside a hidden or collapsed cell.
    function undrawn(i,    n) {
      if (HIDDEN[i]) return 1
      for (n = 0; n < NCELL && (PARENT[i] in CELL_OF); n++) {
        i = CELL_OF[PARENT[i]]
        if (HIDDEN[i] || COLLAPSED[i]) return 1
      }
      return 0
    }

    # is_layer(i) — whether cell i sits right under the root cell.
    function is_layer(i) {
      return (PARENT[i] in CELL_OF) && CELL_OF[PARENT[i]] == ROOT
    }

    # check_end(i, side, end, point) — D4 for one end of edge i.
    function check_end(i, side, end, point) {
      if (end != "") {
        if (!(end in CELL_OF)) add(4, NAME_OF[i], side " is no cell: " end)
      } else if (!point) {
        add(4, NAME_OF[i], "no " side ", and no <mxPoint as=\"" side "Point\">")
      }
    }

    function check_cells(    i, id, shapes) {
      shapes = 0
      for (i = 1; i <= NCELL; i++) {
        id = ID[i]
        if (id != "" && USES[id] > 1 && CELL_OF[id] == i) add(1, id, "the id is on " USES[id] " cells")
        if (HAS_PARENT[i] && !(PARENT[i] in CELL_OF)) add(2, NAME_OF[i], "parent is no cell: " PARENT[i])
        if (EDGE[i]) {
          if (!GEOMETRY[i]) add(3, NAME_OF[i], "an edge without <mxGeometry relative=\"1\" as=\"geometry\"/>")
          check_end(i, "source", SOURCE[i], SOURCE_POINT[i])
          check_end(i, "target", TARGET[i], TARGET_POINT[i])
        }
        if (!VERTEX[i] && !EDGE[i] && i != ROOT && !is_layer(i)) add(8, NAME_OF[i], "a cell with neither vertex=\"1\" nor edge=\"1\", so it is not drawn")
        if (VERTEX[i] && !SIZED[i]) add(9, NAME_OF[i], "a shape without <mxGeometry width=\"...\" height=\"...\" as=\"geometry\"/>, so its box is not drawn")
        if (VERTEX[i] && !undrawn(i)) shapes++
      }
      if (!HAS_MODEL) {
        # Not a figure as text, such as a PNG: what the other rules read in
        # it means nothing.
        split("", NFINDING)
        add(7, "file", "no <mxGraphModel>" (NDIAGRAM ? " in <diagram>, which looks compressed" : "") "; save the figure as uncompressed XML: drawio -x -f xml -u -o <out.drawio> <file>")
      } else if (!shapes) add(7, "file", "no shape to draw (no visible cell with vertex=\"1\")")
      if (NDIAGRAM > 1) add(7, "file", NDIAGRAM " <diagram> pages; only the first is exported, so keep one per file")
    }

    END {
      REST = DOC
      POS = 0
      LABEL = "file"
      while (next_tag()) {
        if (substr(NAME, 1, 1) == "/") end_tag()
        else start_tag()
      }
      close_to(1, "")
      if (BAD_COMMENT) add(10, "file", "a comment with \"--\" in it, or without its \"-->\"; take it out")
      if (mode == "cells") {
        for (i = 1; i <= NCELL; i++) if (ID[i] != "" && !undrawn(i)) print (EDGE[i] ? "edge " : "cell ") ID[i]
        exit 0
      }
      check_cells()
      n = 0
      # After a stray quote, D8-D10 would blame tags that it hides.
      for (rule = 1; rule <= (MISREAD ? 7 : 10); rule++) {
        for (i = 1; i <= NFINDING[rule] + 0; i++) { print FINDING[rule, i]; n++ }
      }
      exit (n > 0)
    }
  ' < "$2"
}

# drawn_cells <svg> — "cell <id>" for each data-cell-id of the SVG, and
# "edge <id>" too when its group holds something: draw.io writes an empty
# group for an edge that it could not draw.
drawn_cells() {
  LC_ALL=C awk "$TAG_AWK"'
    { DOC = DOC $0 "\n" }
    END {
      REST = DOC
      POS = 0
      while (next_tag()) {
        if (NAME != "g") continue
        parse_attrs()
        if (!("data-cell-id" in ATTR)) continue
        id = decode(ATTR["data-cell-id"])
        print "cell " id
        if (!CLOSED) print "edge " id
      }
    }
  ' < "$1"
}

# page_figure <label|page> <page> <figure-id> [<svg>] — "label" prints the raw
# aria-label of the first <svg> of the figure; "page" prints the page with
# that <svg> replaced by the file <svg>. Both print the reason and exit 1 when
# there is not exactly one such figure with a whole <svg>. The page gets one
# more newline on its way to awk, and the program drops the last one, so a
# page without a final newline comes out without one.
page_figure() {
  { cat "$2" && printf '\n'; } | FIGURE_ID="$3" SVG_FILE="${4:-}" LC_ALL=C awk -v mode="$1" "$TAG_AWK"'
    { DOC = DOC $0 "\n" }

    function fail(reason) {
      print reason
      exit 1
    }

    END {
      DOC = substr(DOC, 1, length(DOC) - 1)
      id = ENVIRON["FIGURE_ID"]
      figures = 0; inside = 0; depth = 0; from = 0; to = 0
      REST = DOC
      POS = 0
      while (next_tag()) {
        if ((NAME == "style" || NAME == "script") && ATTRS !~ /\/$/) {
          # The body of a style or script element holds no tags.
          e = index(REST, "</" NAME)
          skip(e ? e - 1 : length(REST))
        } else if (NAME == "figure" || NAME == "/figure") {
          # A figure also ends where the next one starts, so that a missing
          # </figure> never reaches the <svg> of another figure.
          inside = 0
          if (NAME == "/figure") continue
          parse_attrs()
          if (("id" in ATTR) && ATTR["id"] == id) inside = (++figures == 1)
        } else if (inside && !to && NAME == "svg") {
          parse_attrs()
          if (depth == 0) { from = START; label = attr("aria-label") }
          if (!CLOSED) depth++
          if (depth == 0) to = POS
        } else if (inside && depth > 0 && NAME == "/svg") {
          if (--depth == 0) to = POS
        }
      }
      if (figures == 0) fail("no <figure id=\"" id "\">")
      if (figures > 1) fail(figures " figures have id=\"" id "\"")
      if (!from) fail("no <svg> in <figure id=\"" id "\">")
      if (!to) fail("no </svg> for the <svg> in <figure id=\"" id "\">")
      ORS = ""
      if (mode == "label") {
        print label
        exit 0
      }
      print substr(DOC, 1, from)
      while ((getline line < ENVIRON["SVG_FILE"]) > 0) {
        print sep line
        sep = "\n"
      }
      print substr(DOC, to + 1)
    }
  '
}

# inline_svg <svg> <escaped label> — print the <svg> element of a draw.io
# export for an HTML page: no XML declaration or DOCTYPE, role and aria-label
# on it, and without the notice that draw.io adds at its end for viewers
# that show no HTML labels:
#   <switch><g requiredFeatures="..."/><a ...svg-export-text-problems...>
#   ...</a></switch>
inline_svg() {
  SVG_LABEL="$2" LC_ALL=C awk "$TAG_AWK"'
    { DOC = DOC $0 "\n" }
    END {
      from = -1; to = 0; cut = 0; cut_end = 0; notice = 0; last = ""
      REST = DOC
      POS = 0
      while (next_tag()) {
        if (NAME == "svg" && from < 0) from = START
        if (NAME == "/svg") to = POS
        # The <switch> of a label holds a foreignObject first, not a <g>.
        if (last == "switch") notice = (NAME == "g")
        if (NAME == "switch") opened = START
        if (notice && NAME == "a" && index(ATTRS, "svg-export-text-problems")) cut = opened
        if (cut && !cut_end && NAME == "/switch") cut_end = POS
        last = NAME
      }
      if (from < 0 || !to) exit 1
      if (!cut_end) { cut = to; cut_end = to }
      print "<svg role=\"img\" aria-label=\"" ENVIRON["SVG_LABEL"] "\"" substr(DOC, from + 5, cut - from - 4) substr(DOC, cut_end + 1, to - cut_end)
    }
  ' < "$1"
}

# escape_html <text> — <text> for a double-quoted attribute value.
escape_html() {
  printf '%s\n' "$1" | LC_ALL=C sed -e 's/&/\&amp;/g' -e 's/</\&lt;/g' -e 's/>/\&gt;/g' -e 's/"/\&quot;/g'
}

# find_drawio — print the draw.io CLI, or return 1 when there is none.
find_drawio() {
  if command -v drawio 2>/dev/null; then
    return 0
  fi
  if [ -x "$DRAWIO_APP" ]; then
    printf '%s\n' "$DRAWIO_APP"
    return 0
  fi
  return 1
}

# stop_tree <pid> — TERM, and one second later KILL, for <pid> and its
# descendants: a `drawio` on PATH may be a wrapper that runs the app as a
# child. Without a ps that lists every process, only <pid> itself.
stop_tree() {
  _tree="$(ps -A -o pid= -o ppid= 2>/dev/null | awk -v root="$1" '
    { PARENT[$1] = $2 }
    END {
      for (pid in PARENT) {
        p = pid
        for (n = 0; n < 64 && p != root && (p in PARENT); n++) p = PARENT[p]
        if (p == root && pid != root) print pid
      }
    }
  ')" || _tree=""
  # shellcheck disable=SC2086 # one argument per pid
  kill -TERM "$1" $_tree 2>/dev/null || true
  sleep 1
  # shellcheck disable=SC2086 # one argument per pid
  kill -KILL "$1" $_tree 2>/dev/null || true
}

# watch_drawio <pid> — run in the background beside draw.io: look once a
# second whether <pid> still runs, and after DRAWIO_TIMEOUT seconds leave
# $_work/timeout and stop it. TERM ends the watch and its sleep, but not once
# it stops draw.io: a wrapper may be gone after the TERM of stop_tree, and
# then nobody else knows the child that still needs the KILL.
watch_drawio() {
  _nap=""
  trap '[ -z "$_nap" ] || kill "$_nap" 2>/dev/null; exit 0' TERM
  _left="$DRAWIO_TIMEOUT"
  while [ "$_left" -gt 0 ]; do
    sleep 1 &
    _nap=$!
    wait "$_nap" || true
    kill -0 "$1" 2>/dev/null || exit 0
    _left=$((_left - 1))
  done
  _nap=""
  : > "$_work/timeout"
  trap '' HUP INT TERM
  stop_tree "$1"
}

# run_drawio <output file> <args...> — export $_fig_abs to <output file> with
# the draw.io CLI $_drawio. Its own output is shown only on failure. macOS has
# no timeout command, so a watch in the background stops a run that hangs.
run_drawio() {
  _output="$1"
  shift
  "$_drawio" -x "$@" -o "$_output" "$_fig_abs" </dev/null >"$_work/log" 2>&1 &
  _drawio_pid=$!
  watch_drawio "$_drawio_pid" </dev/null >/dev/null 2>&1 &
  _watch_pid=$!
  _status=0
  wait "$_drawio_pid" 2>/dev/null || _status=$?
  _drawio_pid=""
  # After a timeout the watch is still stopping draw.io: let it finish.
  [ -f "$_work/timeout" ] || kill "$_watch_pid" 2>/dev/null || true
  wait "$_watch_pid" 2>/dev/null || true
  _watch_pid=""
  if [ -f "$_work/timeout" ]; then
    _failure="draw.io did not finish within $DRAWIO_TIMEOUT seconds"
  elif [ "$_status" -ne 0 ]; then
    _failure="draw.io failed (exit $_status)"
  elif [ ! -s "$_output" ]; then
    _failure="draw.io exited 0 but wrote no file"
  else
    return 0
  fi
  warn "$_failure; its output (last 20 lines):"
  tail -n 20 "$_work/log" >&2
  exit 1
}

# check_figure <fig.drawio> — print the findings on stdout and return 1 when
# there is any; end the script when awk itself fails.
check_figure() {
  _rc=0
  scan_figure findings "$1" || _rc=$?
  case "$_rc" in
    0|1) return "$_rc" ;;
    *) die 1 "check failed: awk exited $_rc" ;;
  esac
}

# export_svg <fig.drawio> — what embed and png share after their own input
# checks: check the figure, find draw.io ($_drawio), and export the figure to
# $_work/figure.svg with every cell in it.
export_svg() {
  _fig_abs="$(abs_path "$1")" || die 1 "cannot read the directory of $1"
  check_figure "$1" >&2 || die 1 "nothing was exported: fix the findings above in $1"
  _drawio="$(find_drawio)" || die 2 "no draw.io: neither drawio on PATH nor $DRAWIO_APP"
  _work="$(mktemp -d "${TMPDIR:-/tmp}/drawio-figures.XXXXXX")" || die 1 "cannot make a temporary directory"
  # --svg-theme is deprecated in newer versions, but the older ones do not
  # know --theme and take its value for an input file.
  run_drawio "$_work/figure.svg" -f svg --svg-theme light --embed-svg-fonts false
  scan_figure cells "$1" > "$_work/wanted" || die 1 "cannot list the cells of $1"
  drawn_cells "$_work/figure.svg" > "$_work/drawn" || die 1 "cannot read the exported SVG"
  [ -s "$_work/drawn" ] || die 1 "the exported SVG has no data-cell-id, so its parts cannot be checked (an old draw.io?); update draw.io"
  _rc=0
  LC_ALL=C grep -Fxv -f "$_work/drawn" "$_work/wanted" > "$_work/missing" || _rc=$?
  case "$_rc" in
    0) die 1 "draw.io left out cells of $1:" "$(sed 's/^[a-z]* //' "$_work/missing")" ;;
    1) ;;
    *) die 1 "cannot compare the cells of $1 with the exported SVG: grep exited $_rc" ;;
  esac
}

# stage_dir <dir> — make $_stage, a directory next to the output, so that the
# last step is a rename on one file system.
stage_dir() {
  _stage="$(mktemp -d "$1/.drawio-figures.XXXXXX")" || die 1 "cannot write in $1"
}

cmd_check() {
  [ "$#" -eq 1 ] || usage_error
  require_figure "$1"
  check_figure "$1" || exit 1
}

cmd_embed() {
  [ "$#" -ge 3 ] || usage_error
  _page="$1"
  _figure_id="$2"
  _fig="$3"
  shift 3
  _label=""
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --label)
        [ "$#" -ge 2 ] || die 1 "$1 needs a value"
        _label="$2"
        shift 2
        ;;
      *)
        warn "unknown option: $1"
        usage_error
        ;;
    esac
  done
  [ -n "$_figure_id" ] || usage_error
  if [ ! -f "$_page" ] || [ ! -r "$_page" ]; then
    die 1 "page not found or not readable: $_page"
  fi
  [ -w "$_page" ] || die 1 "page is not writable: $_page"
  require_figure "$_fig"
  _page_abs="$(abs_path "$_page")" || die 1 "cannot read the directory of $_page"
  _old_label="$(page_figure label "$_page" "$_figure_id")" || die 1 "$_page: $_old_label"
  case "$_label" in
    *[![:space:]]*) _label="$(escape_html "$_label")" ;;
    # The old value may have been in single quotes, with a " in it.
    *) _label="$(printf '%s\n' "$_old_label" | LC_ALL=C sed 's/"/\&quot;/g')" ;;
  esac
  case "$_label" in
    *[![:space:]]*) ;;
    *) die 1 "$_page: the <svg> in <figure id=\"$_figure_id\"> has no aria-label; pass --label <text>" ;;
  esac

  export_svg "$_fig"
  inline_svg "$_work/figure.svg" "$_label" > "$_work/inline.svg" || die 1 "the exported SVG has no <svg> element"
  # Take a copy of the page only now, so that what was written while draw.io
  # ran is kept, and replace the page only when it is still equal to that
  # copy. There is no lock: a write between cmp and mv is still lost. cp -p
  # gives the new page the mode of the old one.
  stage_dir "$(parent_dir "$_page_abs")"
  cp -p "$_page_abs" "$_stage/old" || die 1 "cannot copy $_page"
  cp -p "$_stage/old" "$_stage/new" || die 1 "cannot copy $_page"
  page_figure page "$_stage/old" "$_figure_id" "$_work/inline.svg" > "$_stage/new" || die 1 "$_page changed while draw.io ran: $(cat "$_stage/new")"
  cmp -s "$_stage/old" "$_page_abs" || die 1 "$_page changed while embed was replacing the figure; run it again"
  mv -f "$_stage/new" "$_page_abs" || die 1 "cannot replace $_page"
  printf '%s\n' "$_page_abs"
}

cmd_png() {
  [ "$#" -ge 2 ] || usage_error
  _fig="$1"
  _png="$2"
  shift 2
  [ -n "$_png" ] || usage_error
  _scale=2
  while [ "$#" -gt 0 ]; do
    case "$1" in
      --scale)
        [ "$#" -ge 2 ] || die 1 "$1 needs a value"
        _scale="$2"
        shift 2
        ;;
      *)
        warn "unknown option: $1"
        usage_error
        ;;
    esac
  done
  require_positive_int --scale "$_scale"
  require_figure "$_fig"
  case "$_png" in
    *.[Pp][Nn][Gg]) ;;
    *) die 1 "output path must end in .png: $_png" ;;
  esac
  _png_dir="$(parent_dir "$_png")"
  [ -d "$_png_dir" ] || die 1 "output directory not found: $_png_dir"
  [ ! -d "$_png" ] || die 1 "output path is a directory: $_png"
  _png_abs="$(abs_path "$_png")" || die 1 "cannot read the directory of $_png"
  _fig_path="$(abs_path "$_fig")" || die 1 "cannot read the directory of $_fig"
  # Writing the PNG over the input would destroy the figure.
  [ "$_png_abs" != "$_fig_path" ] || die 1 "output path is the same file as the figure: $_png"
  if [ -e "$_png" ] && [ ! -w "$_png" ]; then
    die 1 "output file is not writable: $_png"
  fi
  [ -w "$_png_dir" ] || die 1 "output directory is not writable: $_png_dir"

  export_svg "$_fig"
  run_drawio "$_work/figure.png" -f png -e -s "$_scale" -b 20
  _magic="$(od -A n -t x1 -N 8 "$_work/figure.png" | tr -d ' \n')" || _magic=""
  [ "$_magic" = 89504e470d0a1a0a ] || die 1 "draw.io did not write a PNG file"
  stage_dir "$(parent_dir "$_png_abs")"
  cp "$_work/figure.png" "$_stage/figure.png" || die 1 "cannot write in $_png_dir"
  mv -f "$_stage/figure.png" "$_png_abs" || die 1 "cannot replace $_png"
  printf '%s\n' "$_png_abs"
}

case "${1:-}" in
  check)
    shift
    cmd_check "$@"
    ;;
  embed)
    shift
    cmd_embed "$@"
    ;;
  png)
    shift
    cmd_png "$@"
    ;;
  -h|--help|help)
    usage
    ;;
  *)
    usage_error
    ;;
esac
