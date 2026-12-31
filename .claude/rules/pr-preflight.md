# Preflight before opening a pull request

Run these in order on the task branch, before `gh pr create`.
Commit what each step changes with the rest of the change, and report each step in one
line in the pull request description, also when it found nothing to do.

## 1. Check the docs for drift

`ARCHITECTURE.md`, `CLAUDE.md`, `CONTRIBUTING.md`, `README.md` and `README.zh-CN.md` must
describe what the code now does.

- List what a user can see that the change added, renamed, removed or re-defaulted
  (subcommands and flags from `plugins/we/bin/we --help`, file paths, defaults) and search
  every old and new name in `ARCHITECTURE.md`, `CLAUDE.md`, `CONTRIBUTING.md`,
  `README.md`, `README.zh-CN.md` and `CHANGELOG.md`.
- Every command the docs mention must exist in `plugins/we/bin/we --help` (run `make build`
  first). A new subcommand a person runs or reads belongs in the docs; the ones only an
  agent writes with are covered by the pointer to `--help`.
- A term renamed in code is renamed everywhere in the same change.
- Repository text is English except `README.zh-CN.md` and the explicit fixtures allowed
  by `conformance/internal/language`; keep the two READMEs structurally in sync. `make
  test` enforces the policy and the plugin prose command mentions.

## 2. Bump the version

The version has one source of truth: `cli/internal/version/VERSION`, embedded into the
binary with `//go:embed`. A release pipeline may override it at build time with
`-ldflags "-X github.com/F2077/we/cli/internal/version.override=vX.Y.Z"`; an installed
module version (`go install ...@vX.Y.Z`) comes from build info. Never duplicate the
version in `Makefile`, Go constants or docs.

1. Read `cli/internal/version/VERSION` and `plugins/we/.claude-plugin/plugin.json` on
   `origin/main` and in the working tree. If they are equal the pull request is not ready
   for a user-visible change: bump on this branch. The two files must agree.
2. Choose the level from the change: an incompatible or removed behavior is major (minor
   before 1.0.0), added or changed behavior is minor, a fix is patch.
3. Update the single `VERSION` file with strict semver (no leading `v`, no loose forms
   such as `0.1`) and the matching `version` in `plugin.json`;
   `github.com/Masterminds/semver/v3` validates the CLI file.
4. `make build && ./plugins/we/bin/we --version` must print `we X.Y.Z`, and
   `cd cli && go test ./internal/version` must pass. `make test` also checks
   `plugin.json` against `VERSION` and the built binary's `--version`.

The bump rides in the same pull request as the change, never in a separate one. A pull
request that releases nothing (docs-only, CI-only) skips the bump only with the user's
explicit approval in the conversation, stated in the description. The tag is made after
the merge, on the merge commit, never before.

## 3. Check

Run these from the repository root:

- `make build`
- `make test` — runs `go test ./...` in `cli/` and `conformance/`; the conformance module
  checks language policy, manifests, skill frontmatter/budgets/references, CLI/plugin
  prose wiring, review skill/workflow sync, exit-code docs, CHANGELOG format, the hook
  shim and an end-to-end smoke flow
- `make vet`
- `make validate` — `claude plugin validate plugins/we` and `claude plugin validate .`

The root `Makefile` only delegates; use `make -C cli test` or `make -C conformance test`
to run one module alone while debugging. A green tree comes before the audit, so a
contract or layout failure is fixed here instead of costing a reviewer round. When a CI
workflow exists it repeats these checks on the pull request; required checks configured
by branch protection or rulesets must pass before merge. If no CI workflow is configured
yet, the local run above is the gate.

## 4. Check the workflow scripts

Applies when the diff touches `plugins/we/workflows/`.

Load the bundled `workflow-authoring` skill: it is the Workflow engine's authoring
reference, and the plugin-dev reviewers do not cover this contract surface. `make test`
already asserts the mechanical parts of the contract from the script: pure literal meta
with the right name, phase titles equal to `opts.phase` groups, no global `phase()`, no
`Date.now()`/`Math.random()`/argless `new Date()`, required args validation, required
schema keys declared as properties, threshold/budget constants, and dropped/gaps logging
and return shape. Read the changed script for the rest:

- Schemas are satisfiable, including no `additionalProperties` contradiction.
- No silent caps beyond the checked logs: dropped or truncated work is logged and
  returned for the main agent to validate.
- `pipeline()` by default; a barrier needs cross-item context, not just separate stages.
- Briefs are specific, labels are readable, and agent counts stay within the session's
  workflow size guideline unless the user asked for a different scale.

This step checks what a test cannot (brief quality, barrier justification, label
readability, the size guideline). Report the step in one line in the pull request
description, also when it found nothing to do.

## 5. Verify the plugin with plugin-dev, at most 5 rounds

Applies when the diff touches plugin components (`plugins/we/skills/`,
`plugins/we/commands/`, `plugins/we/hooks/`, `plugins/we/workflows/`,
`plugins/we/.claude-plugin/`). The conformance suite from step 3 already covers
manifest/version sync, skill frontmatter fields and reference resolution, context budgets,
CLI verb mentions in prose, hook wiring and review skill/workflow sync; the reviewers
focus on contradictions, ambiguous tables and quality the static checks do not cover.
Round 1 runs two read-only subagents in parallel over the whole plugin,
`plugin-dev:plugin-validator` (manifest, layout, frontmatter, hooks, references) and
`plugin-dev:skill-reviewer` (contradictions, commands that do not exist, ambiguous
tables). Fix what they found. Round 2 and later verify the fixes instead of re-auditing
the tree: give each reviewer the changed file list (`git diff --name-only
origin/main...HEAD`), the diff hunks that touch its area, the contract surface those
files reach, and the list of fixed and rejected findings, and ask whether each fixed item
is now clean and whether the fix introduced a contradiction. A reviewer whose area the
diff does not touch returns PASS without a full audit. Never run a whole-tree round after
round 1.

- Brief each reviewer with: read-only, a 10-minute limit after which it stops and reports
  what it has (stop it yourself if it does not; a reviewer left open-ended has run for
  most of an hour), only findings reproducible from the current text and code, the files
  the diff touched, and the list of decisions and fixes already made so they are not
  reported again.
- Require a terse list, one line per finding: major or minor, file:line, the claim, and how
  to reproduce it. A clean round says PASS on its own line.
- Judge every finding against the code before acting. Fix what is true; a finding that is
  an intended decision is rejected and added to the next round's list, not silently
  dropped. Never edit to satisfy a finding that is wrong.
- A fix that changes behavior gets a test first: a CLI unit test in `cli/` or a
  conformance test in `conformance/`, depending on the module boundary.
- Stop when both reviewers return PASS with nothing major or minor, or after round 5. After
  round 5 do not start a sixth: fix what is true, then say in the description which
  findings were not re-verified.
- Delete whatever a reviewer left behind (temporary files, build output that would ship
  with the plugin).
- Report the rounds, the findings fixed and the ones rejected.
- After the last fix, run step 3 again; a fix that changes code is not done until it is
  green.
