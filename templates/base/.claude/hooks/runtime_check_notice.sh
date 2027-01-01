#!/usr/bin/env sh
# SessionStart hook: one line for the model when the app has a stack for which
# no runtime check was proposed in this clone (scripts/runtime-check.sh).
# It notes nothing itself: the model runs `proposed` right before it writes the
# proposal. Whatever goes wrong, it says nothing and exits 0.
set -f # a name is never a file pattern

# No user reads along: claude -p, and a seat of an org. ralph sets both of the
# last two variables in a seat's pane, and only the first of them for a director,
# who does talk with the user.
if [ "${CLAUDE_CODE_SESSION_ATTENDED:-}" = 0 ]; then exit 0; fi
if [ "${RALPH_WIP_CHECKPOINT:-}" = off ] && [ -n "${RALPH_PRIMARY_CLI:-}" ]; then exit 0; fi

status="$(./scripts/runtime-check.sh status 2>/dev/null)" || exit 0
proposed="$(printf '%s\n' "$status" | sed -n 's/^proposed=//p')"
names=""
for name in $(printf '%s\n' "$status" | sed -n 's/^unanswered=//p'); do
  case " $proposed " in
    *" $name "*) ;;
    *) names="${names:+$names }$name" ;;
  esac
done
if [ -z "$names" ]; then exit 0; fi

printf '%s\n' "Runtime check: no check that starts the app was proposed yet for this stack ($names). First finish what the user asks for. Then propose one, once, with the runtime-check skill. As the last command before you write the proposal, run: ./scripts/runtime-check.sh proposed $names. In a run that does not talk with a user, do nothing and do not run proposed."
exit 0
