# The wrap-up after build

The wrap-up ends the task: lessons, then the archive choice, then cleanup. The order is fixed. Nothing here is a ledger; the archive is one zip bundle and the lessons live in the agent's memory.

Run this only on the user's `/we:next` when the build phase has every step closed; there is no review gate. `we done` enforces that condition and refuses with a remedy when it does not hold; never work around that refusal with file tools. If steps remain open, continue per `references/build.md`.

## Lessons

Before archiving, distill what this task taught in the main conversation. A lesson is durable when a next session would need it before it could recover it from the repository: an environment fact (a tool's real behaviour, a CI limitation), a project constraint, or a decision whose reason the code does not carry. Every lesson names the fact that produced it; a lesson with no fact behind it is an opinion, so leave it out. Mark each `durable` or `task-only`. Write nothing when the task ran clean.

Write durable lessons to the project's auto-memory directory (`~/.claude/projects/<project>/memory/`): one topic file per fact, with the frontmatter that directory uses (name, description, metadata.type), and one line in its MEMORY.md index naming the file and the fact. MEMORY.md loads at session start within a fixed budget, so a new line may mean trimming an old one. Write nothing for a fact the code or CLAUDE.md already carries, and never turn a fact into a standing instruction in CLAUDE.md. Task-only lessons need no file; they die with the task. The `lessons` setting (off) skips this step.

## Archive

Ask once with AskUserQuestion: archive the task now, or leave the state live. Only the first choice authorizes `we done`. Run it; the CLI writes one zip bundle (`summary.json`, the plan file when still readable, the original intent) to the main worktree's `.we/archives/` and clears the live state. An abandoned task uses `we drop --reason <reason>` instead, which archives with the reason. Never archive without the user's explicit choice.

## Worktree

If the task ran in a linked worktree, ask once whether to remove or keep it. State in the remove option what happens: the worktree directory is removed, the branch and its commits stay, and uncommitted changes are discarded. Check `git status` in the worktree first and surface any uncommitted work before asking.

The session owns a worktree only when it created it with EnterWorktree in this session; one it re-entered, or one created with `git worktree add`, is not its own.

When the session owns the worktree and the user chose remove, call ExitWorktree with `{"action": "remove", "discard_changes": true}`: the task branch is renamed with `git branch -m` and carries commits, so a bare remove is refused (another branch with commits), and the remove choice above is the confirmation the harness asks for. The flag removes only the checkout, keeping the branch and commits. If an earlier bare remove returned that guard error after the user chose remove, re-invoke with `discard_changes: true` instead of asking again.

When the user chose keep, leave the worktree and branch in place; call ExitWorktree with `{"action": "keep"}` when the session is in the worktree, whether it owns it or re-entered it. When the user chose remove but the worktree is not the session's own, leave the worktree untouched (ExitWorktree with `{"action": "keep"}` when the session is in it), then from the main checkout run `git worktree remove <path>`; add `--force` only when uncommitted work was surfaced and the user still chose remove.

The remove choice keeps the task branch; delete it only on a separate explicit user request, with `-d` when it is merged and `-D` when it is not.

## Cleanup

Print cleanup hints: the branch and worktree the user may tidy, the archive path. When the task was archived, report its active working time from the `active_seconds` field of the done or drop result, formatted compactly (for example `45m` or `1h 5m`); when the state was left live, omit the active time. The CLI never deletes a branch or a worktree; you remove them only on the user's explicit choice, and the user owns the irreversible.
