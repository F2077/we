---
name: we
description: Lightweight plan and build workflow for one task. Use when a we task is live, when the user wants to start one, or when the user runs /we:do, /we:next, /we:prev or /we:drop.
user-invocable: false
---

# we flow

One task, one branch, from plan to wrap-up. The flow owns plan and build; review is a step kind inside build, not a phase. Everything else (shipping, issues, releases) belongs to other tools and is not forced into the flow.

## Standing rules

- The user creates with you: you propose and execute, the user steers and decides.
- The plan is approved by the user's own act on the native plan card; every phase advance waits for /we:next. Silence is not approval.
- Until the plan is approved the session stays in plan mode; write no code. Call ExitPlanMode when the plan is ready: the native card presents it for the user's review.
- The task state is written only by the we CLI; never edit .we/task.json with a file tool, and read the CLI for where the task is.
- At a user review step, stop and wait for /we:next; stage new files so the user's diff shows them, and commit nothing until the user continues.
- Never commit on main or master; pushing, merging and tagging need the user's explicit confirmation.
- Name user commands in replies as inline code (`/we:next`), never bold: only inline code renders highlighted in the terminal.

## Phases

Read the reference for the current phase before working in it, including on resume. `we status` names the phase; the state is the source of truth, not your memory of the conversation. With no live task, the plan reference routes admission to /we:do.

| Phase | Read first | Owns |
| --- | --- | --- |
| plan | `references/plan.md` | admission, delegating to native plan mode, the plan's numbered steps (build and review steps), the settled review schedule and acceptance checklist, waiting for the user's approval |
| build | `references/build.md` | the branch, executing the agreed step schedule, build/fix/user-review/agent-review steps, the review tool, the task-list mirror |

Step lines carry one symbol per kind: `●` build, `↺` fix, `◇` user-review, `◆` agent-review. A `build` step does the work, a `fix` step is a build-family step inserted by a review (it commits or leaves work uncommitted like `build`, never counts as a work step and never receives an automatic agent review), `user-review` pauses on the uncommitted changes for the user, and `agent-review` runs a read-only review round per `references/review.md`, records `reviewed_head` when `we build advance` closes it, and turns accepted fixes into inserted `↺` fix steps. There is no mandatory final review: `we done` only requires every step closed. Follow `references/closing.md` for the wrap-up after the user's `/we:next` only when every step is closed.

When a CLI command refuses, read `references/cli.md` for its exit code and remedy before retrying.

## /we:next transitions

The user's command is the signal; a UserPromptExpansion hook gates the command and, when it passes, binds (or rebinds) the task and starts activity. In the plan phase it refuses `/we:next` until the native plan card records approval, so a refused `/we:next` neither binds the session nor starts activity; `init` binds the creating session when present and starts the activity clock. Route on the current phase:

| Current phase | /we:next does |
| --- | --- |
| plan, not approved | refused by the hook; approve the plan on the native plan card first |
| plan, approved | leave plan mode if still in it (ExitPlanMode; the hook allows it), then `we build start` with the agreed step kinds and follow build |
| build, at a user review step | commit the reviewed uncommitted work with a pathspec, `we build advance`, continue |
| build, at an agent review step | run the read-only review round per `references/review.md` (delta from `reviewed_head` when present), present the findings, disposition and fix review choice, then `we build advance` with the matching `--insert` sequence |
| build, at a fix step | continue per the fix rule in `references/build.md`: commit and `we build advance`, or leave the work uncommitted when the next step is a user review |
| build, all steps closed | follow `references/closing.md` (lessons, archive choice, cleanup) |
| build, build step in progress | continue per `references/build.md` |

`/we:prev` is the user's correction signal when a `user-review` step was closed by mistake: run `we build prev`, which reopens that step and undoes its closing commit; relay any refusal instead of working around it. A change request at a user review step is not `/we:prev`: close the review with `we build advance --insert fix,user-review` and do the change in the inserted fix step.

## Commands

`/we:do` admits an intent and starts a task; invoke it only on the user's explicit request. `/we:next` is the user's signal to continue creating; `/we:prev` reopens the last closed user review step; `/we:drop` exits the flow midway and abandons the task. next, prev and drop are user-only: you never invoke them yourself, and you never infer the approval or signals they carry. The agent runs the CLI verbs they route to only on the user's signal.
