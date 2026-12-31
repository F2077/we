# Review scheduling

## Showing options to the user

When the user chooses or adjusts review steps, cadence, dimension sets or execution paths, show the relevant catalogs in the user-facing text itself, in the user's language, never only the plan's current choice:

- Choosing cadence: list every cadence name with its one-phrase meaning from the Cadence table below.
- Choosing a dimension set: list every dimension set name from `dimension-sets.md` with a short phrase from its "Use when" column. There are five sets and AskUserQuestion allows at most four options, so the question text must carry this catalog.
- The execution path names (`inline`, `subagents`, `full workflow`) are shown wherever a choice or summary is presented.

The AskUserQuestion question text must carry the relevant catalog: the user may not see earlier messages while the dialog is open. Keep option descriptions short. When a natural-language answer in Other or a plain reply cannot be applied directly, the follow-up reply repeats the numbered work steps, the cadence catalog, the full dimension-set catalog and the execution path names. When the plan has a review step, the reply presenting the plan names the available dimension sets and cadences in one short line and says the schedule can be adjusted.

## Cadence

Cadence sets when the user reviews (`◇`). It is a plan/conversation preset, not a CLI or state value:

| Cadence | Meaning | Use when |
| --- | --- | --- |
| `auto` | insert `◇` only at a decision or risk pause, per this guide | default (Recommended) |
| `continuous` | no `◇`; run every work step to completion | few steps, low risk, clear mental model |
| `stepped` | `◇` after every work step | several steps, or each step is worth the user's eyes |
| `checkpoint` | `◇` only after the work steps the user chose | many steps, but only a few matter to the user |

- Applying a cadence generates or replaces the plan's explicit `◇` steps and preserves every `◆` step with its `(dimension set; execution path)`. Every step line carries its kind symbol before the name (`●` build, `↺` fix, `◇` user-review, `◆` agent-review). `checkpoint` asks which work steps to pause after. Write the settled explicit steps into the plan; `we build start --step-kinds` still receives only step kinds. Cadence adds no CLI flag or state field.
- `auto` recomputes the risk-based `◇` set from this guide when selected; hand edits use a natural-language answer.
- Cadence never changes an agent review (`◆`) or its round.

## Default schedule

These defaults are a starting recommendation, not a gate. The agent may deviate when the task's context, risk or the user's words warrant it: state a one-line reason in the plan. The user can change cadence, dimension sets and execution paths right after the card is approved and before `/we:next` (the schedule questions), and while revising a rejected card. No CLI rule enforces it.

Thresholds match the workflow's own: small is at most 150 changed source lines and 5 files; large is over 400 changed lines or more than 20 files. Measure the effective source diff: exclude generated files, lockfiles and vendored code, and do not let pure test or pure documentation bulk drive the size decision.

Ask before choosing: if this work step is defective, which user-facing behavior breaks first? Which dimension set and execution path would catch it? Does a person need to see it before proceeding? When the answer is unclear, prefer `core; subagents` over `full`; do not escalate to `full` for a defect you cannot name.

| Work step | Default |
| --- | --- |
| pure docs, comments or README | no `◆`; for user-facing contract or instruction docs, optional `docs` (inline on a small diff) |
| pure test work step | no `◆`; when the tests are the deliverable or a complex harness, optional `tests` |
| small production code with tests | `◆ core; subagents` |
| API, schema, config, public contract or cross-module change | `◆ core; subagents`; `full workflow` when cross-cutting or large; `◇` for user-facing semantics |
| pure refactor, rename or move | `◆ structure; subagents` (tests in the same or an adjacent step) |
| security-sensitive, irreversible, auth, crypto, payments, migrations, CI or build | `◆ core; full workflow` (`full` when broad); `◇` before the risk boundary |
| large or cross-cutting, multi-module, concurrency or performance-sensitive | prefer splitting the work steps; otherwise one `◆ full; full workflow` after the batch |
| mixed | the highest-risk part decides; the docs part adds no separate review |

## Cadence and edge cases

- One `◆` per cohesive production-code batch; a typical task needs one or two agent reviews, not one per work step. Place the review after the work step that contains its proving tests: a review scheduled before the test step reports missing test evidence and has to defer it.
- `◇` is a decision or risk pause: after a design choice, user-facing semantics, a public contract, or before a high-risk or irreversible step. Do not stop after every step; the user can ask for more (for example with `stepped`).
- Execution paths follow the rules in `SKILL.md` (docs on a small diff may inline, the default is subagents, full workflow for full or large, cross-cutting or security-sensitive changes, or when sharding and automatic critics fit).
- Keep reviews quiet and converging: review only the delta since the previous snapshot, do not re-raise pre-existing or already-handled findings, leave lint, formatting and style to CI, and do not escalate depth for generated, lockfile, vendored or mostly-test diffs. Do not add another round unless the user asks or a fix needs confirmation.
- User instructions and the agent's own reading of the context override these defaults; the user always decides the final schedule.
