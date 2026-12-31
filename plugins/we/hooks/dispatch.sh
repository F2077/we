#!/usr/bin/env bash
# Bootstrap shim for the plugin hooks: resolve the CLI binary shipped beside the
# plugin and forward the hook payload to the hidden Go hook command. Every hook fails
# open except next-prompt, which fails closed so a missing binary never lets
# /we:next bypass the plan approval gate.
set -u
name=${1:-}
if [ -n "$name" ] && [ $# -gt 0 ]; then
  shift
fi
dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH= cd -- "$dir/.." && pwd)
we_bin=""
for bin in "$root/bin/we" "$root/bin/we.exe"; do
  if [ -x "$bin" ]; then
    we_bin=$bin
    break
  fi
done
if [ -z "$we_bin" ]; then
  if [ "$name" = "next-prompt" ]; then
    printf 'we: the plugin CLI binary is missing; cannot gate /we:next\n' >&2
    exit 2
  fi
  exit 0
fi
if [ -z "$name" ]; then
  exit 0
fi
payload=$(cat)
if [ "$name" = "next-prompt" ]; then
  printf '%s' "$payload" | "$we_bin" hook "$name" "$@" || exit 2
  exit 0
fi
printf '%s' "$payload" | "$we_bin" hook "$name" "$@" 2>/dev/null || true
exit 0
