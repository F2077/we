---
description: Go back over the last closed user review step when /we:next was clicked by mistake.
disable-model-invocation: true
---

The user ran /we:prev, the signal to undo a mistaken close of the previous `user-review` step. Read `we status`, load the `we` skill, and run `we build prev`. The CLI is the only writer of the task state and of the rollback: never edit `.we/task.json` or run `git reset` by hand.

- On success the CLI has reopened the review step: the closing commit is undone to its base commit, the reviewed work is uncommitted again (new files staged), the cursor and `reviewed_head` are restored, and the output names the previous head. Update the task-list mirror so the reopened review step is in_progress and later steps are pending, then tell the user the changes are back in the working tree to review and wait for their `/we:next`.
- On refusal relay the CLI message and remedy verbatim and stop; do not work around it.

`build prev` currently supports only a `user-review` step closed by `build advance`. Never invoke this command yourself, and never use it to apply a change request: changes at a user review step use `we build advance --insert fix,user-review` per the `we` skill's `references/build.md`.
