# we task live

A we task is live in this checkout. Load the `we` skill before working on it, then read the reference its phase table names for the current phase. The procedure lives there; the rules below hold before the skill loads and after every compaction.

- The user creates with you: you propose and execute, the user steers and decides.
- The plan is approved by the user's own act on the native plan card; every phase advance waits for /we:next. Silence is not approval.
- Until the plan is approved the session stays in plan mode; write no code. Call ExitPlanMode when the plan is ready: the native card presents it for the user's review.
- The task state is written only by the we CLI; never edit .we/task.json with a file tool, and read the CLI for where the task is.
- At a user review step, stop and wait for /we:next; stage new files so the user's diff shows them, and commit nothing until the user continues.
- Never commit on main or master; pushing, merging and tagging need the user's explicit confirmation.