---
description: Abandon the we task midway from any phase; archive it as abandoned and clear the live state.
argument-hint: "[reason]"
disable-model-invocation: true
---

The user ran /we:drop, the signal to exit the flow midway. It works from any phase (plan or build) and abandons the task: the CLI archives it as abandoned and clears the live state. This is not a pause; a task left live resumes with /we:next, while dropping ends it. The reason, when given: $ARGUMENTS

Read `we status` and load the `we` skill. With no live task, report none and stop.

1. Confirm once with AskUserQuestion: drop the task (archive as abandoned, clear the live state; the drop itself keeps the branch and worktree) or keep it. The typed command is the intent; the confirmation guards an accidental drop.
2. Use the reason above when given, else ask for one. Run `we drop --reason <reason>`.
3. If the session is still in plan mode (a plan-phase drop), call ExitPlanMode; when the CLI has the session id, the drop leaves a one-shot plan-exit allow and the hook lets the session leave plan mode without showing the plan card.
4. Follow the Worktree and Cleanup sections of the `we` skill's `references/closing.md`: ask once whether to remove or keep a linked worktree, and print the branch, worktree and archive path the user may tidy. The CLI never deletes a branch or worktree; the user owns the irreversible.

Never invoke this command yourself, and never drop a task the user did not ask to drop.
