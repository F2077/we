# Contributing

## Requirements

- Go 1.23+ (`cli/go.mod`)
- `git` (`build prev` and its tests use real git)
- Optional: the `claude` CLI for `claude plugin validate`

## Workflow

1. Branch from `main` as `<type>/<slug>` (`feat/`, `fix/`, `docs/`, `refactor/`, etc.).
2. After editing, run:

   ```sh
   make build
   make test
   make vet
   make bench
   claude plugin validate plugins/we
   claude plugin validate .
   ```

3. Before committing, self-check against `.claude/rules/pr-preflight.md`: docs drift
   (`ARCHITECTURE.md`, `CLAUDE.md`, `CONTRIBUTING.md`, `README.md`, `README.zh-CN.md`),
   repository language policy, and version agreement (`cli/internal/version/VERSION` and
   `plugins/we/.claude-plugin/plugin.json`).
4. Open a PR and follow the GitHub flow in `.claude/skills/pr-release/SKILL.md`; commit
   messages use a Chinese imperative subject of at most 50 characters.

## Local development

- `make build` builds the host binary as `plugins/we/bin/we-<os>-<arch>` behind the tracked
  `plugins/we/bin/we` launcher, which selects it by `uname`. Never edit the launcher for a
  local build; `make clean` removes only `we-*` binaries.
- Load the checkout for one session with `claude --plugin-dir ./plugins/we` after
  `make build`.
- `make install` packages the host build into a `we-local` marketplace under `dist/local`
  and installs it for the current user (`SCOPE=project` or `SCOPE=local` to change the
  scope). Rerun `make install` after code changes, and run `claude plugin uninstall we`
  before `make clean` removes `dist/`.

## Packaging and releases

- `make dist` stages `dist/we-plugin/` with the plugin files, the `bin/we` launcher, and
  CLI binaries for linux, darwin and windows on amd64 and arm64 (`PLATFORMS` overrides the
  list). The release workflow runs the same target.
- Pushing a `vX.Y.Z` tag triggers `.github/workflows/release.yml`: it verifies the tag
  against `cli/internal/version/VERSION` and `plugin.json`, requires a matching CHANGELOG
  section, runs `make test`, `make vet` and `make dist`, pushes the package as the root of
  the generated `dist` branch, and creates the GitHub Release. The marketplace entry in
  `.claude-plugin/marketplace.json` installs the plugin from that branch.

## Conventions

- Always use `we` naming: state `.we/`, slash commands `/we:*`, error prefix `we:`,
  allow preset group `we`.
- `cli/` is the self-contained Go module with its own `cli/Makefile` (`make -C cli
  build|test|vet|bench|cover`); its tests never read files outside `cli/`.
- Repository-wide conformance tests live in the separate standard-library-only Go module
  `conformance/` (reusable checks in `conformance/internal/{repo,harness,plugin,review,docs,language}`
  with their own unit tests and benchmarks, black-box tests at the module root) with its own
  `conformance/Makefile`; the root `Makefile` only delegates to the module Makefiles and owns
  repository-level `validate`/`clean`.
- hooks call hidden `we hook <name>` commands through the single bootstrap shim
  `plugins/we/hooks/dispatch.sh`; logic and the entry rule live in the Go CLI, with no
  extra runtime.
- Shell snippets stay POSIX / bash 3.2 compatible; Go code uses `filepath` for
  cross-platform paths.
- Repository language is English, except `README.zh-CN.md` and the explicit exceptions
  enforced by the language conformance test (`conformance/internal/language`). Commit
  messages, issue titles/bodies/completion notes and PR descriptions are Chinese per
  `.claude/rules/github-issue.md` and `.claude/skills/pr-release/SKILL.md`.
- See `CLAUDE.md` and `ARCHITECTURE.md` for details.
