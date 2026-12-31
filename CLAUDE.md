# we

Claude Code plugin `we` (plan and build workflow) with a Go CLI in the `cli/`
subproject. The plugin lives in `plugins/we/`; `cli/` is a separate Go module
(`github.com/F2077/we/cli`).

## Commands

- `make build` - builds `plugins/we/bin/we` (the binary hooks and the plugin launcher use)
- `make test` - `go test ./...` in `cli/`
- `make vet` - `go vet ./...` in `cli/`
- `make bench` - all Go benchmarks
- `make cover` - cross-package coverage summary
- `claude plugin validate plugins/we` and `claude plugin validate .` - manifest checks

## Layout

- `cli/` - Go CLI subproject: `cmd/we`, `internal/{app,cli,hook,task,build,review,statusline,integrations,config,git,render,errs,fsx,jsonx,version}`
- `plugins/we/` - plugin components: `.claude-plugin/plugin.json`, `commands/`, `hooks/`, `skills/`, `workflows/review.js`
- `.claude-plugin/marketplace.json` - marketplace manifest pointing at `./plugins/we`
- `.claude/{rules,skills}` - repository development rules and the `pr-release` skill

## Invariants

- The Go CLI is the only writer of `.we/task.json` (`schema: 1`). State files and the
  archive bundle (`.we/archives/*.zip`) are JSON/zip under `.we/`; settings live in
  `.claude/we.local.md` with `WE_*` environment variables.
- Hooks are one shell bootstrap shim (`plugins/we/hooks/dispatch.sh`, invoked from
  `hooks.json`) forwarding the hook JSON payload to hidden Go CLI commands:
  `we hook plan-exit|record-plan-approval|next-prompt|approval-guard|session-start|activity`.
  `session-start` writes the status-line marker and injects the embedded entry rule plus
  the state summary; `next-prompt` gates `/we:next`, binds the session and starts activity.
  Every hook fails open except `next-prompt` (fail-closed, exit 2) when `bin/we(.exe)` is missing.
- Naming is `we` everywhere: slash commands `/we:*`, CLI `we`, plugin root
  `plugins/we/`, state `.we/`, statusline marker directory `we/plugin-root`, wrapper
  `we-statusline.sh`, error prefix `we:`.
- Version: `cli/internal/version/VERSION` is the single source (strict semver, embedded
  with `//go:embed`, validated with `github.com/Masterminds/semver/v3`); build-time
  override via `-X github.com/F2077/we/cli/internal/version.override`, installed-module
  version via build info. `plugins/we/.claude-plugin/plugin.json` `version` must match.
- Every transition verb (`init`, `build start/advance/prev`, `review result`, `done`,
  `drop`) carries a `next` obligation in JSON and a leading `next: ` line in text;
  query and record verbs carry none. Text output is bounded at 200 lines / 16 KiB;
  JSON is never truncated and refusals use the error envelope on stdout.
- Exit codes: 0 success, 1 blocker/refused mutation, 2 usage/environment, 3 no task,
  4 unknown state schema.
- Shell code in hooks/wrappers stays POSIX and bash 3.2 compatible; Windows runs under
  Git Bash. Go code uses the standard library path helpers and `filepath.ToSlash` for
  paths crossing into JSON or shell text.
- Plugin dev rules live in `.claude/rules/` (`pr-preflight.md`, `github-issue.md`,
  `cross-platform.md`, `plugin-isolation.md`, `stacked-branches.md`); shipping follows
  `.claude/skills/pr-release/SKILL.md`.
