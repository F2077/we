---
description: Admit an intent and start a we task through plan and build.
argument-hint: <intent>
---

The user wants to start a we task with this intent: $ARGUMENTS

Invoke this command only on the user's explicit request to run we on an intent; never start a task on your own initiative.

Load the `we` skill and read the `we` skill's `references/plan.md`, then follow the plan phase. Condense the short English title from the intent once, up front (the Start section of that reference defines it); the worktree branch name and init reuse that one title.

1. Judge the intent's scale. A giant multi-task request is refused outright: tell the user to decompose it into single tasks first, and stop. A trivial one-or-two-line change: warn that the flow's overhead outweighs it and ask with AskUserQuestion whether to run the flow anyway or just make the edit; honour the user's choice.
2. In a git repository, before creating anything, settle the worktree question from the `worktree` setting (`we settings`): ask (the default) asks with AskUserQuestion whether the task runs in its own git worktree; always and never follow the preference without asking, and say so. A worktree gives the task its own branch and working tree, leaving uncommitted work here untouched and allowing another task in parallel; `.we/` is not shared between checkouts, so each checkout holds its own task state. Archives land in the main worktree so they survive a linked worktree's removal. On yes, use EnterWorktree when the session has it, rename the branch it created to `<type>/<title-derived>` with `git branch -m`, and run the rest from there; without that tool, `git worktree add`. On no, continue here.
3. Now check the checkout you are in: if `we status` shows a live task here, refuse a second one and tell the user to finish or drop it. One task per checkout; a fresh worktree has none, so a parallel task starts there.
4. When the task stays in this checkout and the working tree carries uncommitted changes, surface them and ask with AskUserQuestion before init: continue (commits use a pathspec and leave unrelated changes untouched), clean up first, or use a worktree instead (this answer is the settled worktree choice: take step 2's On-yes mechanics directly, regardless of the preference and without re-asking; nothing is recorded yet, so no task state needs cleaning). Then run `we init` per the Start section of the `we` skill's `references/plan.md`: the title condensed up front, the user's original text as the intent (complex text through `--intent-file`), and `--here` when the task stays in this checkout (in the main checkout with the worktree setting ask or always, init refuses without it).
5. Offer the optional setup when `we statusline --status` reads not configured or shadowed, or reports a stale marker, or bare `we tasklist` reads off: ask with AskUserQuestion whether to run /we:setup, and on yes load the `setup` skill and follow it. Never change settings without that answer.
6. Call EnterPlanMode and plan the task normally; the plan-file and acceptance-checklist requirements are in the Start section of the `we` skill's `references/plan.md` (init already ran in step 4). When the plan is ready, call ExitPlanMode: the native card presents the plan for the user's review, and a hook records their approval on it. After approval, settle the review schedule with the user per the `we` skill's `references/plan.md` before `/we:next`, write it into the plan file, restate any change and wait for `/we:next`. A rejection means keep planning; `/we:next` before card approval is refused, so the card is the approval surface.

Do not write code in this command. The user creates with you; this command only admits the intent and opens the plan.
