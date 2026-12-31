#!/usr/bin/env bash
# Forward an active-time boundary for a live task to the CLI that owns the counter.
# Fail-open and silent: a missing binary, dormant checkout or CLI error never
# affects the prompt, stop or tool call that fired the hook.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
event=${1:-}
case "$event" in
  start|stop|pause|resume) ;;
  *) exit 0 ;;
esac
payload=$(cat)
task_holds "$payload" || exit 0
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=$(resolve_we "$root") || exit 0
printf '%s' "$payload" | "$we_bin" hook activity "$event" >/dev/null 2>&1 || true
exit 0
