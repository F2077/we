# Preflight before opening a pull request

Run these in order on the task branch, before `gh pr create`.
Commit what each step changes with the rest of the change, and report each step in one
line in the pull request description, also when it found nothing to do.

## 1. Check the docs for drift

`ARCHITECTURE.md`, `CLAUDE.md` and `CONTRIBUTING.md` must describe what the code now
does.

- List what a user can see that the change added, renamed, removed or re-defaulted
  (subcommands and flags from `plugins/we/bin/we --help`, file paths, defaults) and search
  every old and new name in `ARCHITECTURE.md`, `CLAUDE.md`, `CONTRIBUTING.md` and
  `CHANGELOG.md`.
- Every command the docs mention must exist in `plugins/we/bin/we --help` (run `make build`
  first). A new subcommand a person runs or reads belongs in the docs; the ones only an
  agent writes with are covered by the pointer to `--help`.
- A term renamed in code is renamed everywhere in the same change.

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
4. `go test ./internal/version` and `make build && ./plugins/we/bin/we --version` must pass
   and print `we X.Y.Z`.

The bump rides in the same pull request as the change, never in a separate one. A pull
request that releases nothing (docs-only, CI-only) skips the bump only with the user's
explicit approval in the conversation, stated in the description. The tag is made after
the merge, on the merge commit, never before.

## 3. Check

Run these from the repository root:

- `make build`
- `make test`
- `make vet`

A green tree comes before the audit, so a contract or layout failure is fixed here instead
of costing a reviewer round. GitHub Actions repeats these checks on the pull request;
required checks configured by branch protection or rulesets must pass before merge. Also
run `claude plugin validate plugins/we` and `claude plugin validate .`.

## 4. Check the workflow scripts

Applies when the diff touches `plugins/we/workflows/`.

Load the bundled `workflow-authoring` skill: it is the Workflow engine's authoring
reference, and the plugin-dev reviewers do not cover this contract surface. Check the
changed scripts against it:

- meta is a pure literal; phase titles match the progress groups the agents declare.
- Inside `pipeline()`/`parallel()`, progress groups come from `opts.phase` on each agent;
  a global `phase()` call races the overlapping stages and misreports the display.
- No `Date.now()`, `Math.random()` or argless `new Date()`: they break resume replay.
- Schemas are satisfiable: required keys are declared properties, no `additionalProperties`
  contradiction.
- No silent caps: dropped or truncated work is logged and returned for the main agent to
  validate.
- `pipeline()` by default; a barrier needs cross-item context, not just separate stages.
- Agent counts stay within the session's workflow size guideline unless the user asked for
  a different scale.

This step checks what a test cannot (schema satisfiability, no silent caps, barrier
justification, brief quality, label readability, the size guideline). Report the step in
one line in the pull request description, also when it found nothing to do.

## 5. Verify the plugin with plugin-dev, at most 5 rounds

Applies when the diff touches plugin components (`plugins/we/skills/`,
`plugins/we/commands/`, `plugins/we/hooks/`, `plugins/we/workflows/`,
`plugins/we/.claude-plugin/`). Round 1 runs two read-only subagents in parallel over
the whole plugin, `plugin-dev:plugin-validator` (manifest, layout, frontmatter, hooks,
references) and `plugin-dev:skill-reviewer` (contradictions, commands that do not exist,
ambiguous tables). Fix what they found. Round 2 and later verify the fixes instead of
re-auditing the tree: give each reviewer the changed file list (`git diff --name-only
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
- A fix that changes behavior gets a test first.
- Stop when both reviewers return PASS with nothing major or minor, or after round 5. After
  round 5 do not start a sixth: fix what is true, then say in the description which
  findings were not re-verified.
- Delete whatever a reviewer left behind (temporary files, build output that would ship
  with the plugin).
- Report the rounds, the findings fixed and the ones rejected.
- After the last fix, run step 3 again; a fix that changes code is not done until it is
  green.
