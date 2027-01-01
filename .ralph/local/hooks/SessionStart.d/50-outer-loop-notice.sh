#!/usr/bin/env sh
# 50-outer-loop-notice.sh — tell the user, in one line, that a kind of mistake
# came back (scripts/outer-loop.sh notice). Nothing is shown when none did.
#
# The output of a SessionStart hook goes to the model and not to the screen, so
# the text asks the model to write the line at the start of its first reply.
#
# It speaks only in a new session and after /clear (source startup or clear),
# not after a resume or a compaction. It is silent in a pane that ralph made
# (RALPH_WIP_CHECKPOINT=off): a seat must not take up work that is not its own.
#
# It always exits 0: ralph-dispatch.sh stops at the first script that fails, and
# a notice must not hold up the session.
set -u

[ "${RALPH_WIP_CHECKPOINT:-}" != "off" ] || exit 0

root="$(CDPATH='' cd -- "$(dirname -- "$0")/../../../.." 2>/dev/null && pwd)" || exit 0
[ -r "$root/.claude/hooks/lib_json.sh" ] || exit 0
# shellcheck source=../../../../.claude/hooks/lib_json.sh
. "$root/.claude/hooks/lib_json.sh"

payload="$(tr '\n' ' ')"
case "$(extract_json_field "$payload" source)" in
  startup | clear) ;;
  *) exit 0 ;;
esac

line="$("$root/scripts/outer-loop.sh" notice)" || exit 0
[ -n "$line" ] || exit 0

# shellcheck disable=SC2016  # $line is a jq variable
jq -cn --arg line "$line" '{hookSpecificOutput: {hookEventName: "SessionStart",
  additionalContext: ("outer-loop の知らせ(最初の返事の先頭に、次の 1 行をそのまま書いて利用者に伝える): " + $line)}}' || :
exit 0
