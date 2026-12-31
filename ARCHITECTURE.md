# Architecture

`we` is a Claude Code plugin for a lightweight plan-and-build workflow, backed by a
Go CLI. Review runs inside build as step kinds rather than a separate phase.

## Components

| Component | Path | Owns |
| --- | --- | --- |
| Marketplace manifest | `.claude-plugin/marketplace.json` | Marketplace entry pointing at the plugin released on the `dist` branch (HTTPS git URL source `https://github.com/F2077/we.git`, ref `dist`) |
| Plugin manifest | `plugins/we/.claude-plugin/plugin.json` | Plugin identity, version (matches `cli/internal/version/VERSION`), repository |
| Plugin launcher | `plugins/we/bin/we` | Tracked POSIX launcher resolving `bin/we-<os>-<arch>[.exe]` from `uname` for linux, darwin and windows on amd64 and arm64 |
| Slash commands | `plugins/we/commands/*.md` | User signals `/we:do`, `/we:next`, `/we:prev`, `/we:drop` |
| Hooks | `plugins/we/hooks/{hooks.json,dispatch.sh}` | Single POSIX/bash 3.2 bootstrap shim that resolves the `bin/we` launcher (with `bin/we.exe` fallback) and forwards payloads to hidden `we hook` commands; hook logic and the embedded entry rule live in the CLI |
| Flow skill | `plugins/we/skills/we/SKILL.md`, `references/*.md` | Plan/build/review/closing procedures and CLI reference |
| Setup/help skills | `plugins/we/skills/setup`, `plugins/we/skills/help` | Optional installs (statusline, tasklist, allow rules) and explanations |
| Review dimensions skill | `plugins/we/skills/review-dimensions` | Dimension-set table, cadence/scheduling, six read-only dimension briefs, finding discipline |
| Review workflow | `plugins/we/workflows/review.js` | `we:review` orchestration: dimension resolution, reviewer shards, critic round, envelope |
| CLI entry | `cli/cmd/we/main.go` | `app.New().Run(os.Args[1:])` |
| CLI composition | `cli/internal/app` | Dependency injection (`In/Out/Err`, env, clock, cwd, git), root resolution, rendering, exit codes, JSON error envelope, next attachment, `--out` |
| Command tree | `cli/internal/cli` | cobra commands, validation, did-you-mean suggestions, hidden `hook` command family |
| Hook logic | `cli/internal/hook` | plan-exit, record-plan-approval, next-prompt (gate + bind + activity start), approval-guard, session-start (marker, gate, entry rule, state summary), activity |
| Task domain | `cli/internal/task` | State schema 1, step records/cursor/child labels, next obligations, activity clock, zip archive, plan-exit markers |
| Build orchestration | `cli/internal/build` | `build start/advance/prev`, including rollback validation and mixed reset |
| Review tool | `cli/internal/review` | Envelope validation, F-numbering, compact/bucket views |
| Statusline | `cli/internal/statusline` | Wrapper generation, marker identity, render, install/uninstall |
| Integrations | `cli/internal/integrations` | Task-list env toggle and permission allow presets (`we`, go, rust, node, python, git) |
| Infrastructure | `cli/internal/{config,git,render,errs,fsx,jsonx,version}` | Settings/Claude settings helpers, git runner interface, output bounds/JSON, exit errors, filesystem/JSON utils, embedded version |
| Conformance tests | `conformance/` | Standard-library Go module for plugin conformance: `internal/{repo,harness,plugin,review,docs,language}` plus black-box tests covering language policy, manifests, skill frontmatter/budgets, CLI/plugin prose wiring, review skill/workflow sync, exit-code docs, changelog format, hook shim, launcher and end-to-end smoke |
| Release workflow | `.github/workflows/release.yml` | Tag `v*`: verifies tag/VERSION/plugin.json/CHANGELOG, runs tests, `make dist`, force-pushes the generated `dist` branch (plugin root), creates the GitHub Release |
| Build tooling | `Makefile`, `cli/Makefile`, `conformance/Makefile` | Module Makefiles own build/test/vet/bench/cover; the root Makefile delegates, builds the host binary as `plugins/we/bin/we-<os>-<arch>`, and owns `validate`, `dist` (release package shared with the workflow), `install` (local `we-local` marketplace under `dist/local`) and `clean` |

## State and files

- `.we/task.json` — live task state (`schema: 1`): id, title, intent, session_id, phase
  (`plan`/`build`), plan_file, plan_approved, branch, steps, cursor, reviewed_head.
- `.we/activity.json` — active-time sidecar counter bound to the task id.
- `.we/plan-exit-allow` — one-shot plan-phase drop marker bound to session and plan file.
- `.we/archives/<timestamp>-<title>.zip` — archive bundle (`summary.json`, optional
  `plan.md`, `intent.txt`) written into the main worktree before the live state clears.
- `.claude/we.local.md` — project settings (`lessons`, `simplify_agent`, `worktree`).
- Statusline wrapper/meta live beside the settings file that names them
  (`we-statusline.sh`, `we-statusline.meta.json`); marker files live under
  `<config>/we/plugin-root/<key>`.

## Flows

- **Task**: `/we:do` admits intent and runs `we init` -> native plan mode -> the plan
  card records approval through the PostToolUse hook (`we hook record-plan-approval`,
  the same state change as `we approve plan`) -> `/we:next` triggers `we build start` ->
  build/fix/user-review/agent-review steps advance through `we build advance [--insert]`
  -> wrap-up runs `we done` or `we drop`.
- **Hooks**: `dispatch.sh` forwards to the hidden `we hook` commands: `plan-exit` answers
  `ExitPlanMode` (silent until approved/dropped allow); `next-prompt` refuses `/we:next`
  before approval (fail-closed on unreadable state), then binds the session and starts
  activity; `approval-guard` denies agent-run `we approve`; `activity` records active-time
  boundaries; `session-start` writes the status-line marker on every start and injects the
  embedded entry rule plus the state summary only for a session bound to or unbound on a
  live task.
- **Shipping**: `.claude/skills/pr-release` opens/watches/merges GitHub pull requests and
  tags releases; a tag push runs the release workflow, which publishes the Release and
  refreshes the `dist` branch the marketplace entry installs from; preflight is
  `.claude/rules/pr-preflight.md`; task issues follow `.claude/rules/github-issue.md`.

## Invariants

- Exit code belongs to the error, not the entry path; JSON refusals use
  `{"error": {exit_code, name, message, remedy}}` on stdout.
- Every transition verb attaches its `next` obligation; query/record verbs do not.
- Hidden `we hook ...` commands are raw: they write hook JSON, plain text or stderr
  directly and set their exit code without the normal error envelope.
- The version is single-sourced from `cli/internal/version/VERSION`; `plugin.json` must
  agree.
- Every plugin CLI invocation resolves through the tracked `plugins/we/bin/we` launcher;
  platform binaries are `plugins/we/bin/we-<os>-<arch>[.exe]` (linux/darwin/windows ×
  amd64/arm64), built by `make build` for the host and by `make dist` for all six.
- `cli/` is a self-contained Go module whose tests read only files inside `cli/`;
  cross-module repository contracts live in the separate `conformance/` module, and module
  Makefiles are self-contained with the root Makefile delegating to them.
