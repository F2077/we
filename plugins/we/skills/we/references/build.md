# Build phase

Build turns the approved plan into commits on a task branch. The user chooses how closely to follow along; you recommend, the user decides.

## Enter

Enter build when the user runs /we:next after the plan is approved (its review schedule settled after the card, before this signal) and the session has left plan mode. The approval came earlier on the native plan card; the card alone never starts build. If the user approved the card with manual edit approval, the session sits in default permission mode and every edit prompts; mention they can switch back (shift+tab) before the steps start.

1. Ensure the session is on the task branch `<type>/<title-derived>`; create it from the current branch only if it is absent (the worktree path in /we:do may already have created and renamed it). Never build on main or master; if the checkout is on one, branch first. The type follows the repo convention or a Conventional Commits type (feat, fix, refactor, ...).
2. Parse the approved plan file into its ordered step list: read its settled `Cadence:` line and number the build steps among themselves `Work step 1..K` (only `●` build steps; `↺` fix steps do not count). Every numbered step line carries its kind symbol before the step name: `●` build, `↺` fix, `◇` user-review or `◆` agent-review; no unmarked step is accepted. A review step also carries the work-step reference and, for `◆`, `(dimension set; execution path)`. The plan is the home of the steps; the state records the agreed step records (stable labels and kinds) and the cursor.
3. Record the final step list: `we build start --branch <branch> --steps <n> --step-kinds <kinds>`, where `<n>` is the approved plan's final step count and `<kinds>` is the comma-separated kinds in plan order (`build`, `fix`, `user-review`, `agent-review`); omit `--step-kinds` when every step is `build`. Right after `build start` succeeds, create the task-list mirror before starting the first step's work (see Task-list mirror).

## Step kinds

Each step has one kind and a stable label (`1..N` in the initial plan; a step inserted by a review gets `<parent label>.<k>`, such as `4.1`, and existing labels never change):

- `build` (`●`): do the work and run its checks; commit the step and `we build advance`, except when the next step is a `user-review` step (below).
- `fix` (`↺`): a build-family step inserted by a review disposition. It behaves like `build` (commit, or leave uncommitted when the next step is `user-review`), does not count as a work step, is not subject to cadence, and never receives an automatic agent review; a later planned `agent-review` step's delta covers it.
- `user-review` (`◇`): the previous build-family step's work is left uncommitted (new files `git add`-ed so `/diff` shows them); the user reviews the uncommitted changes and `/we:next` commits them and closes this step. Changes the user asks for are not applied inside this step: close it with `we build advance --insert fix,user-review` and do the change in the inserted `↺` fix step, which returns to a new child `◇` step for the user's confirmation.
- `agent-review` (`◆`): run the review round per `references/review.md` over the agreed scope, using the dimension set and execution path the step name states; the step is read-only. After the user answers the disposition and (when fixes are accepted) the fix review question, close it with `we build advance --insert <sequence>` as mapped in `references/review.md`; a clean round or stop closes it with plain `build advance`. The advance records the reviewed snapshot (`reviewed_head`).

Insertion is one CLI transition: it closes the review step, gives the inserted steps their stable child labels and moves the cursor into the first one. The CLI result names the inserted labels and kinds; the agent then writes their lines (with `↺`/`◇` and the findings or change request, e.g. `4.1 ↺ Fix review findings — F2, F5`) into the plan file directly after the parent step and mirrors them into the task list. Existing plan lines and labels stay unchanged. Never insert an automatic `◆` after a fix step: re-review only happens through a later planned `◆` (its delta includes the fix commits) or when the user explicitly asks to add one.

## Running steps

Do the step's work. Run its checks: the narrowest ones that prove the step (a single test target or filter, one package), not the whole suite on every iteration; the full suite runs once at the build's finish, or earlier when a step touches concurrency, a wire format or a migration. Then:

- **Next step is a `user-review` step**: do not commit. `git add` the step's new files so the user's `/diff` shows them (/diff does not show untracked files; tracked edits are visible uncommitted without staging), run `we build advance` into the user review step, and tell the user what to review: the changed paths, the decision each embodies, and that this is the user review step; stop and wait for `/we:next`.
- **Otherwise**: commit the step (`git add -- <paths> && git commit -m <step name> -- <paths>`), `we build advance`, continue.

The user review pause is a collaboration point, not a gate: you stop because the user is shaping the work with you, not because a mechanism blocks you. Honour it even though nothing forces it.

At a `user-review` step, if the user asks for changes instead of `/we:next`, do not edit inside the review step: run `we build advance --insert fix,user-review` (the work stays uncommitted), then do the requested change in the inserted `↺` fix step. Because a new `◇` step follows it, leave the combined work uncommitted and stage new files as usual; the user confirms at the new review step. On `/we:next` at a `user-review` step, commit the reviewed work with a pathspec (`git commit -m <reviewed step name> -- <paths>` commits those paths' working-tree content, so tracked edits are included and unrelated staged files are not swept in), then run `we build advance`; when the step has no uncommitted work (for example right after an `agent-review` step), just advance. A `fix` step uses the same commit rule as `build`.

## Agent review steps

When the current step is `agent-review`, run the read-only review round per `references/review.md` over the agreed scope: the delta `<reviewed_head>..HEAD` when a snapshot exists, otherwise the task diff over the default branch unless the plan step names another scope. The step name's dimension set and execution path guide the round; only a hand-edited step that names none falls back to the review reference, and name every dimension not run and why. Present the findings and the user's disposition and, when fixes are accepted, the fix review choice; accepted fixes are not applied in the review step — close it with `we build advance --insert <sequence>` per `references/review.md` (for example `fix`, `fix,user-review`, `fix,fix,...,user-review`, or `fix,user-review,fix,user-review,...`) and do the fixes in the inserted `↺` steps. The CLI records `reviewed_head` at HEAD when it closes the review step and refuses a dirty tree; a later `agent-review` step reviews the delta from that snapshot, including the fix commits.

## Task-list mirror

When the harness task tools are present, mirror the step list right after `build start` succeeds, before starting the first step's work: create one task per step in plan order, subject `<n>. <glyph> <name>` for a top-level step and `<parent>.<k> <glyph> <name>` for an inserted child (for example `2. ● Add the parser`, `4. ◆ Agent review — work step 2`, `4.1 ↺ Fix review findings — F2`, `4.2 ◇ User review — fix step 4.1`), the cursor step `in_progress` and the rest `pending`. Before starting a step's work, mark its task `in_progress`; when `build advance` closes the step, mark its task `completed` and the next step's task `in_progress`. When a review inserts steps, add their tasks immediately after the parent review task and never renumber existing tasks. On resume create tasks only for the steps still open. A step is completed only when it is actually closed (committed or reviewed and advanced); a step whose checks failed stays in_progress and a new task names the blocker. Task state never decides anything; the CLI state is the source of truth. Skip the mirror silently when the tools are absent.

## Finish

When every step is closed, summarize what was built and the review outcome, then wait for the user's `/we:next` to run the wrap-up (`references/closing.md`). There is no mandatory final review: a plan without review steps finishes as soon as its last step closes.
