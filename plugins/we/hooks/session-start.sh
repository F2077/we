#!/usr/bin/env bash
# Inject the entry rule at session start, resume, clear, compaction and fork, but only
# when a live task exists. A dormant project stays silent. The rule routes to the flow
# skill; the summary line names the task and phase so a resumed session orientates fast.
set -u
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib.sh
. "$dir/lib.sh"
payload=$(cat)
root=$(CDPATH= cd -- "$dir/.." && pwd)
project=$(windows_path "$(payload_cwd "$payload")")
[ -n "$project" ] || project=${CLAUDE_PROJECT_DIR:-$PWD}

# The status line resolves its CLI through this marker, keyed by the checkout's
# physical path under the Claude config directory: a file inside the checkout cannot
# be trusted to name an executable, since a repository could ship it. Written on every
# session start, dormant or live, so a plugin upgrade or a mid-session task never
# leaves the status line pointing at a former plugin root. Silent: no stdout here.
config="${CLAUDE_CONFIG_DIR:-${HOME:-}/.claude}"
if command -v cksum >/dev/null 2>&1; then
  if key=$(marker_key "$project"); then
    mkdir -p "$config/we/plugin-root" 2>/dev/null || true
    printf '%s\n' "$root" > "$config/we/plugin-root/$key" 2>/dev/null || true
  fi
fi

task_holds "$payload" || exit 0
we_bin=$(resolve_we "$root") || exit 0
printf '%s' "$payload" | "$we_bin" hook session-gate 2>/dev/null || exit 0
cat "$dir/entry-rule.md"
summary=$(CLAUDE_PROJECT_DIR="$project" "$we_bin" status --summary 2>/dev/null) || summary=""
if [ -n "$summary" ]; then printf '\nState: %s\n' "$summary"; fi
exit 0
