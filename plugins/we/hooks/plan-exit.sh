#!/usr/bin/env bash
# Answer the ExitPlanMode card for a live we task: stay silent while the plan is
# unapproved so the native card renders for the user's review, then allow the exit with
# the tool's own input echoed once approval is recorded. A plan-phase drop's one-shot
# allow lets its own session and plan leave plan mode without a card. Fail-open: a guard
# that cannot resolve the binary, name a live task, or match a drop allow stays silent
# and native plan mode is untouched, so it never takes over plan mode it does not own.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
payload=$(cat)
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=$(resolve_we "$root") || exit 0
printf '%s' "$payload" | "$we_bin" hook plan-exit 2>/dev/null || exit 0
exit 0
