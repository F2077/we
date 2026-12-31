#!/usr/bin/env bash
# Shared by the hook scripts: payload decoding, the CLI binary resolver and the
# dormancy probe. A checkout with no live task state is we's dormant state, and a
# hook stays silent there, except the plan-exit hook's one-shot allow left by a
# plan-phase drop. Resolution is per checkout, never across a sibling worktree.

# The payload's cwd is a JSON string. A spaced `"cwd": "..."` is legal JSON, so the
# scrape tolerates whitespace around the colon. The two path escapes are decoded:
# \/ becomes / and \\ becomes \. A Windows cwd arrives as `G:\\...`, and left raw
# the doubled backslashes name no directory, so the scan below would miss it.
payload_cwd() {
  printf '%s' "$1" \
    | sed -n 's/.*"cwd"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' \
    | head -n 1 \
    | sed -e 's/\\\//\//g' -e 's/\\\\/\\/g'
}

# A Windows-form path (drive letter or UNC) keeps backslashes that bash would treat
# as glob escapes; the file tests want forward slashes. A POSIX path is returned
# unchanged: on Linux a backslash is a legal filename character.
windows_path() {
  case "$1" in
    [A-Za-z]:*|\\\\*) printf '%s' "$1" | tr '\\' '/' ;;
    *) printf '%s' "$1" ;;
  esac
}

# Resolve the Go CLI binary that ships beside the plugin hooks.
resolve_we() {
  local root=$1 bin
  for bin in "$root/bin/we" "$root/bin/we.exe"; do
    if [ -x "$bin" ]; then
      printf '%s' "$bin"
      return 0
    fi
  done
  return 1
}

# The status line marker's key: cksum of the checkout's physical path. The walk-up
# matches the wrapper's marker_key (Go CLI statusline), so a session starting in a
# subdirectory keys the checkout root the wrapper will resolve.
marker_key() {
  local project parent
  # Normalize first: cd resolves a Windows-form path under Git Bash and refuses a
  # path that does not exist, so the walk-up never climbs out of a relative form
  # into the hook's own working directory.
  project=$(CDPATH= cd -- "$1" 2>/dev/null && pwd -P) || return 1
  [ -n "$project" ] || return 1
  while [ -n "$project" ] && [ "$project" != "/" ] && [ "$project" != "//" ]; do
    if [ -e "$project/.git" ] || [ -f "$project/.we/task.json" ]; then
      break
    fi
    parent=$(dirname "$project")
    [ "$parent" = "$project" ] && break
    project=$parent
  done
  printf '%s' "$project" | cksum | cut -d' ' -f1
}

# True when a live task state sits in the checkout the candidates name, walking up to
# its root. Resolution is per checkout: a linked worktree never inherits a sibling's
# task, so each checkout can hold its own. The state is one file, .we/task.json,
# not a ledger directory.
task_holds() {
  local payload=$1 cwd project tree
  cwd=$(payload_cwd "$payload")
  for project in "$cwd" "${CLAUDE_PROJECT_DIR:-}" "$PWD"; do
    [ -n "$project" ] || continue
    project=$(windows_path "$project")
    tree=$project
    while [ -n "$tree" ] && [ "$tree" != "/" ] && [ "$tree" != "//" ] && [ "$tree" != "." ]; do
      [ -f "$tree/.we/task.json" ] && return 0
      # The checkout root carries .git (a directory in the main worktree, a file in a
      # linked one). Stop there: comparing against git's toplevel string would miss the
      # boundary when the shell path and git's output differ in form (macOS /var vs
      # /private/var, Git Bash /c/ vs C:/, a symlink), and the walk would climb into a
      # parent checkout. Testing .git directly is path-form independent.
      [ -e "$tree/.git" ] && break
      # A drive root or a UNC root is its own parent under dirname, so the walk ends
      # here explicitly.
      case "$tree" in
        [A-Za-z]:/|[A-Za-z]:|//) break ;;
      esac
      tree=$(dirname "$tree")
    done
  done
  return 1
}
