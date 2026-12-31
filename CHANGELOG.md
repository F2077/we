# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-31

### Added

- Initial `we` Go CLI (`cli/`): task state schema 1, plan/build lifecycle, build step
  kinds (`build`, `fix`, `user-review`, `agent-review`), `build prev` rollback, review
  result tooling, archive bundles, active-time tracking, statusline, tasklist and
  permission allow presets.
- Claude Code plugin under `plugins/we/`: commands, POSIX hook scripts backed by hidden
  `we hook` Go subcommands, flow/setup/help/review-dimensions skills and the
  `we:review` workflow.
- Single-source version `cli/internal/version/VERSION` embedded into the binary.
