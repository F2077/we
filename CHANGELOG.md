# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-12-31

### Fixed

- `.claude-plugin/marketplace.json` uses an explicit HTTPS git URL source
  (`https://github.com/F2077/we.git`, ref `dist`) instead of the `github` source, which
  prefers SSH and fails plugin installation when github.com has no trusted host key.

## [0.2.0] - 2026-12-31

### Added

- Tag-triggered release workflow (`.github/workflows/release.yml`): verifies the tag
  against `cli/internal/version/VERSION` and `plugin.json`, runs the tests, cross-compiles
  the CLI for linux, darwin and windows on amd64 and arm64, pushes the plugin package with
  the `bin/we` launcher to the `dist` branch, and creates the GitHub Release from the
  matching CHANGELOG section.
- `make dist` packages the plugin with the tracked `bin/we` launcher and the six platform
  binaries; `make install` stages a local `we-local` marketplace and installs the host
  build for trial use.

### Changed

- `.claude-plugin/marketplace.json` points the plugin at the `dist` branch through the
  GitHub plugin source, and the README install section uses the standard marketplace
  commands.
- `make build` writes the host binary as `plugins/we/bin/we-<os>-<arch>` behind the tracked
  launcher instead of overwriting `plugins/we/bin/we`.

## [0.1.0] - 2026-12-31

### Added

- Initial `we` Go CLI (`cli/`): a single binary with a cobra command tree, JSON output
  (`--json`), bounded text output (200 lines / 16 KiB, `--full` to bypass), a structured
  JSON error envelope, did-you-mean usage suggestions, exit codes 0/1/2/3/4, and a
  leading `next:` obligation plus JSON `next` field on every transition verb.
- Task state schema 1 under `.we/task.json`: title, intent, session binding, plan phase
  and plan file, plan approval, branch, numbered and child-labelled steps with kinds
  (`build`, `fix`, `user-review`, `agent-review`), cursor and reviewed snapshot.
- Active-time tracking (`.we/activity.json`) with `start`, `stop`, `pause` and `resume`
  boundaries, reported on wrap-up, and one-shot plan-exit allows for plan-phase drops.
- Zip archive bundles (`.we/archives/<timestamp>-<title>.zip` with `summary.json`,
  optional `plan.md` and `intent.txt`) written on `we done` and `we drop`.
- CLI commands: `we init` (title, intent or intent file, worktree handling and session
  binding), `we status` (`--json`, `--summary`), `we approve plan`, `we plan-file`,
  `we activity`, `we build start` (`--branch`, `--steps`, `--step-kinds`),
  `we build advance` (`--insert`), `we build prev` (rollback of a closed `user-review`
  step, with dirty-tree and history checks), `we review result` (stdin or file,
  `--compact`, `--bucket`, `--out`, F-numbering and bucket counts), `we done`,
  `we drop --reason`, and `we settings`.
- Status line support via `we statusline [--install|--uninstall|--status] [--user]`:
  generated `we-statusline.sh` wrapper and metadata, plugin-root marker identity with
  stale-marker detection, preservation of an existing status line through the wrapper,
  and session-aware rendering (`we | idle` for dormant or foreign sessions).
- Integration helpers: `we tasklist [--install] [--user]` for the task-list mirror
  environment, and `we allow [--status|--install --groups|--all] [--user]` permission
  allow-rule presets for `we`, Go, Rust, Node, Python and Git.
- Claude Code plugin under `plugins/we/` with marketplace entry `.claude-plugin/`:
  slash commands `/we:do`, `/we:next`, `/we:prev` and `/we:drop`.
- Hook layer reduced to one bootstrap shim (`plugins/we/hooks/dispatch.sh` plus
  `hooks.json`) that resolves `bin/we(.exe)` and forwards payloads to hidden
  `we hook` commands: `plan-exit`, `record-plan-approval`, `next-prompt` (approval gate,
  session binding and activity start), `approval-guard`, `session-start` (status-line
  marker, session gate, embedded entry rule and state summary) and `activity`.
  Hooks fail open except `next-prompt`, which fails closed when the binary is missing;
  `approval-guard` denies agent-run `we approve` and hidden hook invocations.
- Plugin skills: `we` (plan/build/review/closing workflow references and CLI guide),
  `setup` (optional status line, task list and allow-rule installs), `help` (manual,
  state and topic answers) and `review-dimensions` (dimension sets, scheduling and
  cadence guidance, six read-only dimension briefs, finding and critic discipline).
- `we:review` workflow (`plugins/we/workflows/review.js`): dimension-set resolution,
  reviewer sharding, critic round, duplicate/budget handling with explicit `dropped` and
  `gaps` reporting, and bounded agent count.
- Developer tooling and documentation: module Makefiles (`cli/Makefile`,
  `conformance/Makefile`) with a thin root `Makefile` delegating `build`, `test`, `vet`,
  `bench`, `cover`, `validate` and `clean`; `.editorconfig` and `.gitattributes`;
  bilingual README (`README.md` English, `README.zh-CN.md` Chinese); repository
  language fixture and conformance tests in the separate `conformance/` Go module
  (`internal/{repo,harness,plugin,review,docs,language}`: manifests, skills, plugin/CLI
  prose, review workflow sync, exit codes, changelog, hook shim and end-to-end smoke,
  with unit tests and benchmarks for the module itself); MIT license, code of conduct,
  security policy, issue/PR templates, CODEOWNERS, Dependabot and a GitHub Actions CI
  workflow; repository rules (`.claude/rules/`) and `pr-release` skill;
  `ARCHITECTURE.md`, `CLAUDE.md` and `CONTRIBUTING.md`.
- Single-source version `cli/internal/version/VERSION` embedded with `//go:embed`,
  validated with `github.com/Masterminds/semver/v3`, overridable at build time and
  matched by `plugins/we/.claude-plugin/plugin.json`.
