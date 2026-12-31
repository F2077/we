#!/usr/bin/env bash
# The agent never stamps its own approval. `we approve` is reachable only through
# the PostToolUse recorder on the native plan card, which fires only on the user's own
# approval, harness code outside this tool gate. Deny the approve verb as an agent
# Bash/PowerShell tool call so the approval signal stays the user's alone, in every
# permission mode.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
payload=$(cat)
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=$(resolve_we "$root") || exit 0
printf '%s' "$payload" | "$we_bin" hook approval-guard 2>/dev/null || exit 0
exit 0
