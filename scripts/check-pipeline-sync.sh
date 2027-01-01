#!/usr/bin/env sh
set -eu

# Pipeline order sync checker
# Canonical: ./scripts/run-checks.sh -> /self-review -> /sync-docs -> /cross-review -> /pr
# Source of truth: .claude/rules/ralph/post-implementation-pipeline.md

CANONICAL=".claude/rules/ralph/post-implementation-pipeline.md"
ORDER="./scripts/run-checks.sh → /self-review → /sync-docs → /cross-review → /pr"
# The forms the old order, self-review → verify → test, had in these files: an
# arrow between the two steps or their agents (with or without slashes, dollar
# signs, and backticks), a node of a flowchart, and an item of a numbered list.
OLD_ORDER_PATTERN='(self-review|reviewer)[^[:alnum:]]*(→|->)[^[:alnum:]]*verif(y|ier)|\["/verify"\]|[0-9]\. [*]*verify[*]* \(auto'
status=0

fail() { echo "FAIL: $1"; status=1; }
ok()   { echo "[ok] $1"; }

# old_order FILE: prints each place where FILE has the old order, and succeeds
# when there is one. The lines are joined first, so that an order broken over
# two lines counts.
old_order() {
  tr '\n' ' ' < "$1" | grep -Eio -- "$OLD_ORDER_PATTERN"
}

# canonical_section: what is under "## Canonical order".
canonical_section() {
  awk '/^## / { inside = ($0 == "## Canonical order"); next } inside' "$CANONICAL"
}

# 1. Verify canonical source exists, has the expected order under its heading
# (other sections have lines like it), and has the old order nowhere
if [ ! -f "$CANONICAL" ]; then
  fail "Canonical source missing: $CANONICAL"
  exit 1
fi

if ! canonical_section | grep -Fxq -- "$ORDER"; then
  fail "Canonical order not found in $CANONICAL: under \"## Canonical order\", want the line $ORDER"
  exit 1
fi
if old_order "$CANONICAL"; then
  fail "The old order, /self-review → /verify, is still in $CANONICAL (the lines above)"
  exit 1
fi
ok "Canonical source valid"

# 2. Check each referenced file (mirrors the "Where this order is
# referenced" list in $CANONICAL itself; CLAUDE.md carries no pipeline
# detail of its own — see .claude/rules/ralph/ralph-workflow.md)
REFS="
.claude/skills/implement/SKILL.md
.claude/skills/cross-review/SKILL.md
.claude/rules/ralph/subagent-policy.md
.claude/rules/ralph/ralph-workflow.md
.codex/AGENTS.override.md
docs/quality/definition-of-done.md
README.md
AGENTS.md
"

for ref in $REFS; do
  [ -f "$ref" ] || { fail "Referenced file missing: $ref"; continue; }

  # Check that the file mentions these pipeline steps
  missing=""
  for step in run-checks self-review sync-docs cross-review; do
    if ! grep -qi "$step" "$ref" 2>/dev/null; then
      missing="${missing:+${missing}, }${step}"
    fi
  done

  if [ -n "$missing" ]; then
    fail "${ref}: missing pipeline step reference(s): ${missing}"
  fi
  if old_order "$ref"; then
    fail "${ref}: the old order, self-review → verify, is still there (the lines above)"
  elif [ -z "$missing" ]; then
    ok "${ref}: all pipeline steps referenced"
  fi
done

exit "$status"
