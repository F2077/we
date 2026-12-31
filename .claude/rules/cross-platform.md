# Keep every change compatible with Windows, macOS and Linux

`we` ships as a single Go binary and must work on all three operating systems. A
change that works only on the developer's machine is not done. Assume every line runs
on Linux, macOS (bash 3.2 and BSD userland) and Windows (Git Bash, not WSL).

## Paths and text

- Use the standard library (`path/filepath`, `os`, `strings`) with `filepath.ToSlash` for
  any path printed into JSON, shell commands or user-facing text; never hand-concatenate
  separators.
- Treat paths and output as UTF-8; never let behavior depend on the Windows code page.
  Encode JSON without HTML escaping (the existing single-writer path already does).
- Remember macOS temporary roots resolve through `/private/var`; compare resolved paths
  with `filepath.EvalSymlinks`/`Abs`, never raw strings.

## Shell

- Shell snippets (statusline wrapper, marker probes, hooks) stay POSIX and bash 3.2: no
  bash 4+ features (associative arrays, `mapfile`, `${var,,}`), no GNU-only flags. macOS
  `sed -i`, `readlink -f`, `mktemp` and `find` differ from Linux; Windows runs them under
  Git Bash.
- A command printed for the user's shell names POSIX paths (`/...`), not Windows
  backslashes that Git Bash mangles.

## Git and subprocesses

- Invoke external tools with explicit argument slices (`exec.Command("git", "-C", root, ...)`),
  never through a shell string; capture stdout and stderr separately and handle a missing
  binary as a failure, not a panic.
- Git output on Windows may use native separators; normalize with `filepath.ToSlash` before
  writing it into JSON or a shell command.

## Tests

- Tests use `t.TempDir()` and standard-library tooling only; skip or guard anything that
  depends on a Unix-only tool.
- `make test` and `make vet` must pass before a change is done; cross-compilation checks
  such as `GOOS=windows GOARCH=amd64 go build ./...` are cheap and worth running when
  platform-sensitive code changes.
