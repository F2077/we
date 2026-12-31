# Track every task with a GitHub issue

Every task in this repository is tracked by an issue on the project's GitHub
repository (`origin`, `github.com/F2077/we`); `gh` run inside the checkout already
targets it (`gh auth status` confirms the active account). A task is the unit of work
that becomes one branch and one pull request.

## Open the issue when work starts

Create it once the user gives the go-ahead and the task's intent is clear, before the first
commit on the task branch. When an issue for this task already exists, adopt that one
instead of opening a second.

- Title: the user's title for the change, one line, Chinese.
- Description: Chinese. One or two sentences of intent, the acceptance criteria as a
  checklist, and the planned branch. Keep it short; accuracy matters more than length.
- No credentials, secrets, tokens or other data that must not leave the machine.

```sh
gh issue create --title "<title>" --body-file <file>
```

The printed URL ends in the issue number. Record it in the pull request description as
`Related to #<number>` (or `Refs #<number>`). Do not write `Closes`, `Fixes` or another
GitHub closing keyword: GitHub closes an issue automatically when a pull request using
one merges into the default branch, and the issue closes only after the completion note.

## Close it when the work ends

Work ends at the merge; when the pull request releases a version, it ends after the tag
workflow passed and the release is verified. Post the completion note first, then close:

```sh
gh issue comment <number> --body-file <note>
gh issue close <number>
```

The note, in Chinese, states:

- the outcome: the pull request and merge commit, and the version, tag and release URL,
  or that the pull request released nothing;
- what changed, in the user's terms;
- how it was verified: the workflow run jobs and the test counts actually seen;
- follow-ups left open, or none.

A merged pull request whose release workflow failed is not finished. A task the user
drops is closed with the reason instead, so no issue stays open without an owner.

## Rules

- One issue per task. A task that spans several pull requests gets a note at each merge
  and closes after the last.
- Never close an issue before the outcome is known, and never reopen a closed one; the
  next task gets a new issue.
- Never invent an outcome or a test result in the note; quote what the workflow run and
  the suite reported.
