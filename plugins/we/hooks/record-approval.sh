#!/usr/bin/env bash
# Gate /we:next and bind the session. UserPromptExpansion fires only on the
# user-typed command path and runs as harness code outside the auto-mode classifier.
# In the plan phase the next-gate hook refuses the command until the native plan card
# records approval, so typed next records neither approval nor session binding there.
# Otherwise the script binds the task to this session and starts activity; approval
# itself is the native plan card's job. Fail closed: if the gate cannot run, block the
# expansion so the command never proceeds outside the flow.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
payload=$(cat)
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=$(resolve_we "$root") || {
  printf 'we: the plugin CLI binary is missing; cannot gate /we:next\n' >&2
  exit 2
}
printf '%s' "$payload" | "$we_bin" hook next-gate || exit 2
printf '%s' "$payload" | "$we_bin" hook bind-session >/dev/null 2>&1 || true
printf '%s' "$payload" | "$we_bin" hook activity start >/dev/null 2>&1 || true
exit 0
