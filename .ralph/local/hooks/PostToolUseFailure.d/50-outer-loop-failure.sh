#!/usr/bin/env sh
# 50-outer-loop-failure.sh — keep a failed Bash command that a check or the
# environment could have prevented (scripts/outer-loop.sh record-failure, which
# says what it keeps). Claude Code only: Codex has no PostToolUseFailure event.
#
# It prints nothing on stdout and always exits 0: ralph-dispatch.sh stops at the
# first script that fails.
set -u

root="$(CDPATH='' cd -- "$(dirname -- "$0")/../../../.." 2>/dev/null && pwd)" || exit 0
"$root/scripts/outer-loop.sh" record-failure >/dev/null || :
exit 0
