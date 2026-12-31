---
name: pr-release
description: Open a pull request for the current task branch, watch its GitHub Actions checks, merge it after the user's confirmation, and, when the pull request releases a version, tag the merge commit so a workflow creates the GitHub Release. Use when the user says "开 PR", "盯 PR", "合了发版", "tag 一下", or asks to ship the current branch.
---

# pr-release: open, watch, merge, tag

The project's own shipping flow. The preflight is `.claude/rules/pr-preflight.md`. Never create a GitHub Release by hand, and never move or delete a tag.

## 1. Preflight

Read `.claude/rules/pr-preflight.md` and run its steps on the task branch. Stop on any failure. Then confirm:

- `gh auth status` succeeds and `gh repo view --json nameWithOwner` names the `origin` repository;
- the checked-out branch is not `main` and the working tree is clean;
- `cli/internal/version/VERSION` and `plugins/we/.claude-plugin/plugin.json` differ from `origin/main`, or the user explicitly approved a pull request that releases nothing.

## 2. Open the pull request

Pushing and opening the request need the user's explicit request; a bare "continue" is not one. Once it is given, say which branch and which remote, then push:

```sh
git push -u origin <branch>
```

Write the description in Chinese to a temporary file. It reports each preflight step in one line, what changed, and how it was verified. Never invent a test result. GitHub closing keywords such as `Closes #N` auto-close the issue on merge, so the task issue stays `Related to #N` until the completion note is posted.

```sh
gh pr create --base main --head <branch> \
  --title "<Chinese title>" --body-file <file>
```

`gh` resolves the repository from `origin`; pass `--repo F2077/we` when the remote is ambiguous. Report the pull request URL.

## 3. Watch the checks

GitHub Actions starts on the push and reports its checks on the pull request. Required checks configured in branch protection or rulesets must pass before merge.

```sh
gh pr checks --watch
gh pr view --json state,mergeStateStatus,statusCheckRollup
```

To read a failed job's log, list the workflow runs for the branch and view the failed step:

```sh
gh run list --branch <branch> --limit 5
gh run view <run-id> --log-failed
```

If the command returns while checks are still pending, check again; checks pending for more than 30 minutes are a hang: report it and stop. On a failed check, fix only what is true, push the fix, and watch again. Never merge with a red check. A transient infrastructure failure (runner unavailable, registry or cache outage) is rerun with `gh run rerun <run-id> --failed`; a second failure of the same infrastructure kind is not code, so rerun rather than "fixing" the tests.

A merge queue is configured in GitHub branch protection or repository rulesets; inspect it with `gh api repos/F2077/we/branches/main/protection` or `gh api repos/F2077/we/rules/branches/main` (a permission error means ask the user instead of guessing). When a merge queue is enabled, the queue owns the merge: use auto-merge in step 4, make sure CI also runs on the `merge_group` event (otherwise the queue cannot pass), and do not bypass the queue unless the user explicitly asks.

## 4. Merge

Ask once before merging, naming the pull request and the check result. Merge with a merge commit and delete the source branch, pinned to the commit that was reviewed:

```sh
gh pr merge <number> --merge --delete-branch \
  --match-head-commit "$(git rev-parse HEAD)"
```

When a merge queue is enabled, add the pull request to the queue instead:

```sh
gh pr merge <number> --auto --merge --delete-branch
```

Never use `--admin` to bypass branch protection unless the user explicitly asks. Confirm the pull request is merged before going on:

```sh
gh pr view <number> --json state,mergedAt,mergeCommit
```

`state` must be `MERGED`; the queue case also ends here once the queue merges it.

## 5. Tag the merge commit

If step 1 approved a pull request that releases nothing, skip to step 6: there is no version to tag.

```sh
git switch main
git pull --ff-only
```

Read `cli/internal/version/VERSION` and `plugins/we/.claude-plugin/plugin.json`; they must agree, and the version must differ from the last tag. `make build && ./plugins/we/bin/we --version` must print `we X.Y.Z`.

Ask once before tagging, showing the version, the merge commit and the remote. Confirm that `HEAD` is the merge commit, then tag and push it:

```sh
git tag -a vX.Y.Z -m "<one-line summary>" HEAD
git push origin vX.Y.Z
```

Pushing the tag triggers the GitHub Actions release workflow, which builds and pushes the
`dist` branch and creates the GitHub Release. Find and watch the run for that tag:

```sh
gh run list --ref vX.Y.Z
gh run watch <run-id>
```

Then verify that the tag resolves to the merge commit (`git rev-parse "vX.Y.Z^{commit}"` equals `git rev-parse HEAD`), that the version files at the tag carry the new number (`git show vX.Y.Z:cli/internal/version/VERSION` and `plugins/we/.claude-plugin/plugin.json`), and that the release exists, is not a draft or prerelease, and points at the tag:

```sh
gh release view vX.Y.Z --json tagName,isDraft,isPrerelease,url,body
```

A tag that exists is not evidence that the release works. Never create the release by hand if the workflow failed; fix the workflow and rerun it instead.

## 6. Clean up

After the merge, or after the tag workflow passes and the release is verified when there is a tag, leave the checkout on the default branch with the task branch gone:

```sh
git switch main
git pull --ff-only
git branch -d <branch>
```

`--delete-branch` usually deleted the remote branch at merge; check with `git ls-remote --heads origin <branch>` and run `git push origin --delete <branch>` only when it is still there. Use `git branch -D` only when the branch was squash-merged or the user asks. Report the tag, the release URL and the deleted branch.

Finally close the task's issue as `.claude/rules/github-issue.md` prescribes: post the completion note, then close it.

## Rules

- Ask before merging and before pushing a tag.
- Never move or delete a published tag. Ship a corrective version instead and say which version it replaces.
- Do not amend or force-push a branch whose pull request is open unless the user asks.
- Respect branch protection and the merge queue; `--admin` only when the user explicitly asks.
