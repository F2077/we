---
name: setup
description: Install the optional status line, task-list mirror and permission allow rules for this project. Use when the user asks to install or configure the we setup, in any language.
allowed-tools: "Bash(we statusline --status), Bash(we tasklist), Bash(we allow --status), AskUserQuestion"
---

# setup: install the status line, task list and allow rules

Not a task: no init, no phase move, no write to `.we/task.json`. The only mutations are the installs below, each on the user's explicit yes. Answer in the user's language; command names and group names stay English.

1. Check what is already there: `we statusline --status`, bare `we tasklist`, `we allow --status`. Skip whatever is already configured or on; an allow group whose rules all read `[present]` is done. A status line that reads configured but reports a stale marker is not done: the wrapper would run a former plugin root, so offer its reinstall as an option (`--install` refreshes the marker). A status line that reads shadowed is not done either: a foreign command outranks the we wrapper; offer its install, which unshadows it and keeps the foreign line.
2. Ask once with AskUserQuestion (multiSelect) in one call: one question for the remaining installs (status line, task list) and separate question(s) for the detected allow groups, each group as an option. Ask only questions that have options; a question left with a single option is asked as install/skip (two options, the AskUserQuestion minimum), and when nothing remains to install or add, report the completed setup and ask nothing. A question holds at most 4 options and a call at most 4 questions: when the detected groups exceed 4, split them across enough group questions (at most 4 options each) in the same call. Name the exact rules in the option text (for example "add Bash(we *)"): a bare yes does not clear the permission classifier's self-modification check.
3. On yes run `we statusline --install`, `we tasklist --install` and `we allow --install --groups <chosen>`, verify with the same queries, and report. The installs are deliberately not in this skill's allowed-tools: each goes through the Bash permission gate, so the user's consent is the named-rules answer plus that approval. The task list takes effect next session; say so.
4. In a linked worktree do not ask about or install the task list: its setting lives in the main checkout, and when it is on there the mirror works here too. When it is off there, report it as left for the main checkout (`we tasklist --install` there, or `--user`) instead of asking, and name it in the final report. The status line and allow rules install into the main worktree, so one install serves every worktree.

Allow rules land in `.claude/settings.local.json` (personal, git-ignored), never the checked-in `settings.json`. The presets carry build, test, lint and scoped git verbs (add, commit); node's `npm run *` runs the package.json scripts. The presets carry no arbitrary runner (make, npx, go run); for usage-based tuning beyond them, point the user at the built-in `/fewer-permission-prompts` skill.
