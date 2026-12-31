---
name: review-dimensions
description: Choose review dimension sets and cadences, then run read-only review dimensions over a diff (correctness, boundaries, proof, structure, docs, conciseness) during we plan (including schedule choice), an agent-review step, or when asked to review a diff.
user-invocable: false
---

# we review

Review is joint quality ownership: read-only reviewers report, you verify, the user decides disposition and fix review, accepted fixes follow. This file states the shared discipline.

## Dimension sets and dimensions

Read `references/dimension-sets.md` when choosing or applying a dimension set: it is the only review scope a plan or the user names, bundles dimensions and never sets the execution path. Read `references/scheduling.md` for cadences, default review scheduling, the risk question and how to show the catalogs to the user. Resolve it to its dimensions from the table, then read only the references for those dimensions:

- `references/correctness.md`
- `references/boundaries.md`
- `references/proof.md`
- `references/structure.md`
- `references/docs.md`
- `references/conciseness.md`

Never read or apply a dimension that was not assigned. Name every unrun dimension and why in the round report; an unrun dimension is not clean. A plan agent-review step (`◆`) names the work step it follows and carries `(dimension set; execution path)`, e.g. `4. ◆ Agent review — work step 1 (core; subagents)`. A hand-edited step without them falls back to the matching "Use when" row in `references/dimension-sets.md` and the default path below.

## Execution paths

Execution path is one of `inline`, `subagents` or `full workflow`. Choose the default from the dimension set, diff size and risk; the plan shows it and the user may change it. Precedence: `inline` wins only for a small diff (at most 150 changed lines and 5 files) whose dimension set is `docs`; `full workflow` wins for `full`, large or cross-cutting diffs, security-sensitive changes, or sharding and automatic per-finding critics; otherwise use `subagents`.

- `inline`: read the resolved references, report findings in the shared shape, and self-check each one.
- `subagents`: the default for one to three resolved dimensions. Spawn one read-only subagent per dimension in one message; each reads this file and its reference and returns the finding JSON. The main agent verifies every finding against the code and may spawn an independent critic for blocking or thinly evidenced findings.
- `full workflow`: call the `we:review` Workflow with `diffRange` and `baseBranch` (required), `dimensionSet`, and `skillDir` (this skill's base directory); the we flow skill's review reference defines the remaining args (`criteria`, `changedPaths`, `changedLines`, `diffText`, `simplifyAgent`). The workflow resolves the dimension set itself, enforces the finding schema and critic budget and returns the reconciliation envelope.

## Shared discipline

- Read-only for reviewers: no edits, no mutating commands, no git writes, no package installs. Read the diff and its direct callers, not the whole repository. Ten-minute cap: stop and report what you have when it expires.
- Critics are read-only on the working tree with one bounded exception: a mutation check that proves whether a test can fail runs only inside a disposable copy of the committed tree, never in the shared working tree, which other reviewers and critics read concurrently. Build the copy with plain separate commands, never a pipeline or a compound chain around git (a worktree-isolated session refuses those): `mktemp -d`, then `git archive -o <copy>/tree.tar HEAD`, then `tar -xf <copy>/tree.tar -C <copy>`. Isolate the copy's build artifacts from any shared cache (for cargo, `CARGO_TARGET_DIR=$(mktemp -d)`; the equivalent for other ecosystems). No edits to the working tree, no git writes, no package installs.
- Finding shape: return one JSON object with `verdict` (`PASS` or `FINDINGS`), `findings` and `coverage`. Each finding has `severity`, `dimension`, `file`, `line` (integer), `claim`, `evidence` and `suggestedFix`; `coverage` has integer `filesRead` and `linesRead` and the `unreadable` path array. With nothing to report, verdict PASS. Tag every finding with its dimension. One line per finding when reporting in prose: severity, dimension, file:line, claim, evidence, suggested fix.
- Core dimensions (correctness, boundaries, proof) do not report: docs, comments or docstrings and their drift with the code; formatting, lint, naming or file layout; refactoring or speculative improvement; generated files, lockfiles or vendored third-party code; generic test-coverage requests. A finding needs a named criterion left unproven or a concrete defect a test would catch.
- Severity: blocking for a wrong result, crash, hang, data loss, an exploitable path or a contract break; non-blocking for a nameable robustness or performance cost, with the condition that triggers it. Each reference states its dimension's default.

## Critic

An independent critic tries to REFUTE one finding, not its author and not the reviewer:

- Read the named line, its direct callers and the relevant tests yourself; where a read-only command can falsify or confirm the claim (running a test, a grep, a small reproduction), run it and judge from its output, not from how the code reads.
- Return exactly one verdict: `AGREE` when the claim holds (cite the code or output that confirms it), `DISAGREE_EVIDENCE` when it does not (cite the code or output that refutes it), `DISAGREE_CONCERN` when the evidence settles it neither way (cite what is missing).
- Every verdict carries a citation: a file:line with the relevant code, or the command and its output. Do not agree because the wording is confident, and do not disagree because it is hedged.
- For conciseness, try to refute by naming a load-bearing fact the proposed cut loses: what decision, action or risk judgment changes if the text is deleted.
