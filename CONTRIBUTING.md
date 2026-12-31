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
   (`ARCHITECTURE.md`, `CLAUDE.md`, `CONTRIBUTING.md`) and version agreement
   (`cli/internal/version/VERSION` and `plugins/we/.claude-plugin/plugin.json`).
4. Open a PR and follow the GitHub flow in `.claude/skills/pr-release/SKILL.md`; commit
   messages use a Chinese imperative subject of at most 50 characters.

## Conventions

- Always use `we` naming: state `.we/`, slash commands `/we:*`, error prefix `we:`,
  allow preset group `we`.
- hooks call hidden `we hook <name>` commands through the single bootstrap shim
  `plugins/we/hooks/dispatch.sh`; logic and the entry rule live in the Go CLI, with no
  extra runtime.
- Shell snippets stay POSIX / bash 3.2 compatible; Go code uses `filepath` for
  cross-platform paths.
- Repository language is English, except `README.zh-CN.md` and the explicit exceptions
  enforced by the language fixture in `cli/cmd/we/language_test.go`. Commit messages,
  issue titles/bodies/completion notes and PR descriptions are Chinese per
  `.claude/rules/github-issue.md` and `.claude/skills/pr-release/SKILL.md`.
- See `CLAUDE.md` and `ARCHITECTURE.md` for details.
