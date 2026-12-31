---
description: Continue the we task; the user's signal to start build, close a build step or review step, or advance a phase.
disable-model-invocation: true
---

The user ran /we:next, the signal to continue creating. A UserPromptExpansion hook fired on this typed command: in the plan phase it refuses the command until the native plan card records approval, so this body never loads before approval; otherwise it binds the task to this session and starts activity, with no live task the CLI reports none. The plan approval is the user's own act on the card: you never run `we approve` yourself, and a tool gate denies it if you try.

Read `we status`, load the `we` skill, and route on the current phase per its transition table:

- plan, approved: if the session is still in plan mode, call ExitPlanMode (the hook now allows it); then enter build per the `we` skill's `references/build.md`.
- build, at a user review step: commit the reviewed uncommitted work with a pathspec (tracked edits included; if there is none, just advance), run `we build advance`, then continue per the returned `next` obligation. Do not edit inside the review step; a change request uses `we build advance --insert fix,user-review` per the `we` skill's `references/build.md`.
- build, at an agent review step: run the read-only review round over the agreed scope per the `we` skill's `references/review.md` (delta from `reviewed_head` when present), present the findings, disposition and (when fixes are accepted) the fix review choice, then `we build advance` with the matching `--insert` sequence and follow its `next`.
- build, at a fix step: continue per the fix rule in the `we` skill's `references/build.md`: commit and run `we build advance`, or leave the work uncommitted when the next step is a user review.
- build, all steps closed: follow the `we` skill's `references/closing.md` (lessons, archive choice, cleanup).
- build, build step in progress: continue per the `we` skill's `references/build.md`.

Never infer approval the user did not give, and never invoke this command yourself.
