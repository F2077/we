# we

**English** | [简体中文](./README.zh-CN.md)

`we` is a Claude Code plugin for taking one task from plan to build to wrap-up, backed by a single Go CLI. You steer and decide; Claude proposes and executes. Native plan-mode approval is the only approval surface, every phase advance waits for your `/we:next`, and the CLI is the single writer of task state.

## What it gives you

- **Plan → build workflow**: numbered steps with kinds `●` build, `↺` fix, `◇` user review and `◆` agent review; no mandatory final review.
- **Review on demand**: read-only review dimensions (correctness, boundaries, proof, structure, docs, conciseness), dimension sets, and an optional `we:review` workflow with independent critics.
- **Deterministic CLI**: stable exit codes, `--json` output, a `next:` obligation on transitions, and bounded text output.
- **Optional setup**: status line, task-list mirror, and permission allow-rule presets.

## Requirements

- Claude Code with plugin support
- Go 1.23+ and `make` (to build the CLI)
- git

## Install

```sh
git clone https://github.com/F2077/we.git
cd we
make build
claude plugin marketplace add .
claude plugin install we@we
```

Or load the plugin for the current session only:

```sh
claude --plugin-dir ./plugins/we
```

The plugin runs `plugins/we/bin/we`; the binary is not committed, so run `make build` after checkout and after pulling changes.

## Quick start

In any git repository with the plugin enabled:

```text
/we:do add CSV export to the report command
```

1. Approve or revise the plan on the native plan card.
2. Confirm the review cadence and schedule if asked, then run `/we:next` to enter build.
3. `/we:next` continues or closes steps; `/we:prev` reopens the last user-review close; `/we:drop` abandons the task; `/we:help` explains the flow.
4. Run `/we:setup` to install the optional status line, task list mirror, or allow rules.

The CLI is available as `we` inside a session: run `we status` to see the live task and `we --help` for all commands. Task state lives in `.we/task.json`, archives in `.we/archives/`, and project settings in `.claude/we.local.md`.

## Docs

- [ARCHITECTURE.md](./ARCHITECTURE.md) — components, state and invariants
- [CONTRIBUTING.md](./CONTRIBUTING.md) — development and release workflow
- [CHANGELOG.md](./CHANGELOG.md) — release history
- [CLAUDE.md](./CLAUDE.md) — repository conventions for agents
- `cli/` — Go source
- `conformance/` — conformance tests for the plugin

## Contributing

Issues and pull requests are welcome; see [CONTRIBUTING.md](./CONTRIBUTING.md). Changes must work on macOS, Linux and Windows (Git Bash).
