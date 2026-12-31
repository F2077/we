---
name: help
description: Explain how we works, this project's current task state when asked where it stands or what to do next, or route an install request to the setup skill. Use when the user asks how the flow works, what a phase or review step means, where their task stands, or to set up the status line, task list or allow rules.
argument-hint: "[<topic>]"
allowed-tools: "Bash(we status), Bash(we status *), Bash(we --help), Bash(we statusline --status), Bash(we tasklist), AskUserQuestion"
---

# help: explain we, or this project's place in it

A read-only command for the task: no state write, no commit, no phase move, no settings change; an install request routes to the setup skill. Answer in the language of the user's message; command names, phase names and state fields stay English in every language so they remain findable.

Three modes, decided by what the user asked:

| Invocation | What it answers |
| --- | --- |
| `/we:help` with no argument | The general manual: what we is, how a task flows, what each command is for. For a first-time reader. Read no state. |
| `/we:help <topic>`, or "where am I" / "what's next" | The named topic from the topic table below; for `build`, "what review step is this", a stand/location question or "what's next", also this project's current state from `we status` and the next action. |
| An install request ("install the status line and task list", in any language) | The setup skill (`/we:setup`): check, ask, install only on an explicit yes. |

A bare "how does this work" or "help" is the manual. Reference-only topics (`phases`, `commands`, `setup`) answer from the topic table without reading state. Questions about this project's state ("where am I", "what's next", "what review step is this") and the `build` topic, which names this task's steps and cursor, also run `we status` and add the next action. When genuinely ambiguous, answer the manual first and offer the state answer.

## No argument: the manual

Cover briefly, in the user's language:

1. **What we is for.** One task through plan and build, then closes it, lightly. You create with the agent, not as its approver: the agent proposes and executes, you steer and decide. A giant multi-task request is refused (decompose it first); a one-line fix warns that the flow's overhead outweighs it. Shipping, issues and releases stay with your other tools.
2. **How a task flows.** `/we:do <intent>` admits the intent and opens native plan mode; the plan is presented on the native plan card for your review. Approval there is recorded by a hook, and your next `/we:next` enters build; `/we:next` typed before card approval is refused, so the card is the only approval. Every plan step line carries a kind symbol before its name: `●` build does the work, `↺` fix is an inserted repair step, `◇` user-review pauses on the uncommitted changes so you review them and your `/we:next` commits and closes it, and `◆` agent-review runs a read-only review round over the code since the previous review, with accepted fixes becoming inserted `↺` steps. Every `◆` step names a dimension set (a fixed bundle of review dimensions) and an execution path (agent-chosen by default, shown in the plan and changeable). The plan has a `Cadence:` line (auto, continuous, stepped or checkpoint) for when user reviews pause. After you approve the card, before `/we:next`, the agent asks two questions in one call: the cadence, and the agent-review arrangement (keep the plan's, `core` after every production-code work step, `full` after every work step, or customize in natural language). The settled schedule is written into the plan and any change restated; rejecting the card lets you revise the plan until it fits. There is no mandatory final review: once every step is closed, lessons go to the agent's memory and the agent asks whether to archive the task. The state lives in `.we/task.json`, written only by the `we` CLI.
3. **Review steps.** A review step is an ordinary numbered step in the plan, carrying `◇` for `user-review` or `◆` for `agent-review` before its name: `user-review` steps are yours, paused on the uncommitted changes until `/we:next`, and a change request closes it with a `↺` fix step plus a new child `◇` step; `agent-review` steps pick a dimension set that bundles the review dimensions (core, docs, structure, tests or full), run them inline, with read-only subagents, or with the full review workflow, then present findings for your disposition—and when fixes are accepted, whether to pause you for a `◇` review after all fixes (recommended), after each fix under one-at-a-time, or not at all (continuing is recommended under continuous cadence or small docs/comments-only fixes)—and record a reviewed snapshot (`reviewed_head`) when the step closes; accepted fixes land in inserted `↺` fix steps, never an automatic re-review. The plan may have no review steps, or add them only where they matter; after approving the card and before `/we:next` you can keep the plan's schedule or adjust cadence and agent reviews with click presets or a natural-language description (multi-select picking is the alternative). Whenever the agent presents a plan with review steps or asks you to choose a cadence or dimension set, it lists every available choice with a short purpose; its default schedule is risk-based advice, not a rule.
4. **The commands a user drives.** `/we:do <intent>` to start, `/we:next` to start build once the plan is approved, close a build step or review step, or advance the task, `/we:prev` to undo a mistaken close of the previous user-review step, `/we:drop [reason]` to exit the flow midway and abandon the task, `/we:help` for this explanation. next, prev and drop are user-only: the agent never invokes them itself, and never infers the approval or signals they carry; do answers your explicit request to start a task, so the agent may invoke it for you. The CLI behind them is `we`; `we status` shows where the task stands and `we --help` lists its verbs.
5. **What to expect of the agent.** It proposes and executes, stops at each pause for your signal, and treats review as joint quality ownership. The status line shows the current phase or step and the current branch (`we | build 4/5 ● · branch`), appends the current step's symbol (`●` build, `↺` fix, `◇` user-review, `◆` agent-review, matching the plan), shows `build N/N ✓` once every step is closed, adds a `⧉` mark in a linked worktree, and shows a dim `we | idle` when dormant or in a session other than the task's owner.
6. **Where to read more.** The `we` skill holds the flow; its `references/` directory carries the plan, build, review, closing and CLI guides. The `review-dimensions` skill holds the dimension-set table, the scheduling and cadence guide, the presentation rules, the six review dimension briefs, the execution-path rules and the shared finding and critic discipline.

End by naming the user's next command: `/we:do` to start a task, `/we:next` to continue a live one. Offer `/we:help <topic>` for a shorter answer.

## With an argument: a topic or this project's state

For a reference-only topic (`phases`, `commands`, `setup`), answer from the topic table below and read no state. For `build`, `review` when asked about the current step, or a state question ("where am I", "what's next"), run `we status` (add `--json` if you need the fields), read it before writing, then answer short:

1. **Where it stands.** Name the phase and what ends it. No task: say so and point at `/we:do`. In `plan`: the agent is planning in native plan mode; you approve the plan on the native card; after approval the agent settles the review schedule with you, and then the next signal enters build. In `build`: name the step cursor, the current step's label and kind (build, fix, user review or agent review), and the reviewed snapshot (`reviewed_head`, where present). When every step is closed, the next signal opens the wrap-up (lessons, the archive choice, cleanup); when a step is open, the signal continues it (a user review and agent review have their own routes). There is no mandatory final review gate.
2. **The next action.** Usually `/we:next` to advance, or work the current phase. Do not fix or advance anything here; help only explains.
3. **Setup.** we ships as a POSIX `bin/we` launcher plus one self-contained Go binary per platform; no language runtime is required. The status line and task-list mirror are optional; `/we:do` offers them with your permission, and `/we:setup` installs them plus the permission allow-rule presets on request. In auto permission mode every command outside the allowlist pays a classifier round-trip of several seconds; setup adds `Bash(we *)` and the project's tool presets with your consent.

| Topic | Answer from |
| --- | --- |
| `phases` | plan → build, the four step kinds (`●`, `↺`, `◇`, `◆`), no mandatory final review, and the wrap-up after every step closes |
| `build` | the step kinds (`build`, `fix`, `user-review`, `agent-review`), stable labels, inserted `fix` steps, the uncommitted user-review pause, executing the settled review schedule, plus this task's steps and cursor |
| `review` | choosing review dimension sets, execution paths and cadences, the inline, subagent and full-workflow paths, the critic, disposition, one confirmation pass, delta rounds for later edits, plus this task's current review step and snapshot when asked about it |
| `commands` | the user commands and the CLI verbs (`we --help`) |
| `setup` | the Go CLI, the optional status line, task list and allow rules; `/we:setup` installs them |

For a topic deeper than a summary, point at the `we` skill's reference for that topic instead of paraphrasing it at length.

## Install request

When the user asks to install the status line, the task list or allow rules (in any language), load the `setup` skill (`/we:setup`) and follow it: check, ask, install only on an explicit yes. An install request is not a task: do not init, do not move a phase, do not touch `.we/task.json`.