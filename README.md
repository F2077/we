# we

**English** | [简体中文](./README.zh-CN.md)

`we` runs one task from plan to build to wrap-up inside Claude Code. You and your agent are partners: the agent plans and does the work, you set the direction and make the decisions, and review is shared quality work, not a final gate.

## Why we

- **Native first** — built on Claude Code's plan mode, native plan card, task list, questions, skills and workflows instead of replacing them.
- **Partners, not gatekeepers** — the agent keeps moving and asks when a decision belongs to you; human review pauses are collaboration points, not approval checkpoints.
- **One source of truth** — the `we` CLI owns task state, and every phase advance follows your `/we:next`.
- **Light by default** — weight means bulky specs and long ceremony; we keeps the flow to plan, build and review, with details loaded on demand instead of bloating context.

## Install

Requires Claude Code (plugins enabled), Go 1.23+, `make`, and git.

```sh
git clone https://github.com/F2077/we.git
cd we
make build
claude plugin marketplace add .
claude plugin install we@we
```

Or load it for one session: `claude --plugin-dir ./plugins/we`. The plugin runs `plugins/we/bin/we`; rebuild with `make build` after pulling changes.

## Quick start

In any git repository with the plugin enabled:

```text
/we:do add CSV export to the report command
```

Approve or revise the plan on the native plan card, settle the review schedule if asked, then use `/we:next` to build and advance. `/we:prev` undoes a mistaken review close, `/we:drop` abandons the task, `/we:help` explains the flow, and `/we:setup` installs optional extras.

## Docs

- [ARCHITECTURE.md](./ARCHITECTURE.md) — components, state, invariants
- [CONTRIBUTING.md](./CONTRIBUTING.md) — development and release workflow
- [CHANGELOG.md](./CHANGELOG.md) — release history
- [SECURITY.md](./SECURITY.md) · [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md)
- `cli/` — Go CLI source · `conformance/` — conformance tests for the plugin

## License

MIT — see [LICENSE](./LICENSE).
