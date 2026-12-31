#!/usr/bin/env bash
# Record the user's approval on the native plan card. PostToolUse fires only after
# ExitPlanMode succeeded, so the firing itself is the approval signal; a rejection is a
# permission denial and never reaches this hook. Fail-open: a hook that cannot resolve
# the binary or name a live task stays silent, and we build start still refuses an
# unapproved plan.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
payload=$(cat)
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=$(resolve_we "$root") || exit 0
printf '%s' "$payload" | "$we_bin" hook record-plan-approval 2>/dev/null || exit 0
exit 0
