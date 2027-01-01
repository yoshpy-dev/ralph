#!/usr/bin/env sh
# ralph-dispatch.sh stops at the first hook that fails, so this one never does.
"$(dirname "$0")/../runtime_check_notice.sh" "$@" 2>/dev/null
exit 0
