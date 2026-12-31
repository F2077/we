package build

import (
	"fmt"
	"strings"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/task"
)

type Service struct {
	Git git.Runner
}

func New(g git.Runner) *Service { return &Service{Git: g} }

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func parseStepKinds(raw string, steps int) ([]string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		kinds := make([]string, steps)
		for i := range kinds {
			kinds[i] = "build"
		}
		return kinds, nil
	}
	parts := strings.Split(text, ",")
	kinds := make([]string, 0, len(parts))
	for _, token := range parts {
		kinds = append(kinds, strings.TrimSpace(token))
	}
	if len(kinds) != steps {
		return nil, errs.New("WeError", errs.ExitUsage,
			"pass one comma-separated kind per step in plan order, or omit --step-kinds for all build steps",
			"step kinds count %d does not match --steps %d", len(kinds), steps)
	}
	for _, kind := range kinds {
		if !contains(task.StepKinds, kind) {
			return nil, errs.New("WeError", errs.ExitUsage,
				"use build, fix, user-review or agent-review, e.g. --step-kinds build,user-review,build",
				"unknown step kind '%s'", kind)
		}
	}
	return kinds, nil
}

func (s *Service) Start(root, branch string, steps int, stepKinds string) (*task.State, []string, error) {
	st, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	if st.Phase != "plan" {
		return nil, nil, errs.Blocked(fmt.Sprintf("build start needs the plan phase, not %s", st.Phase), "")
	}
	if !st.PlanApproved {
		return nil, nil, errs.Blocked("the plan is not approved",
			"the user approves on the native plan card; the agent never infers it")
	}
	if steps < 1 {
		return nil, nil, errs.New("WeError", errs.ExitUsage,
			"pass --steps with the approved plan's step count", "steps must be at least 1")
	}
	kinds, err := parseStepKinds(stepKinds, steps)
	if err != nil {
		return nil, nil, err
	}
	records := make([]task.Step, len(kinds))
	for i, kind := range kinds {
		records[i] = task.StepRecord(fmt.Sprint(i+1), kind)
	}
	st.Phase = "build"
	st.Branch = branch
	st.Steps = records
	st.Cursor = 0
	st.ReviewedHead = ""
	st.MarkEntered(0, s.Git.Head(root))
	if err := task.SaveState(root, st); err != nil {
		return nil, nil, errs.Blocked(err.Error(), "")
	}
	lines := []string{
		"phase: build",
		fmt.Sprintf("steps: %d", steps),
		"step kinds: " + strings.Join(kinds, ", "),
		"branch: " + branch,
	}
	loaded, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	return loaded, lines, nil
}

func parseInsertKinds(raw, currentKind string) ([]string, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	parts := strings.Split(text, ",")
	kinds := make([]string, 0, len(parts))
	for _, token := range parts {
		kinds = append(kinds, strings.TrimSpace(token))
	}
	if !contains(task.ReviewKinds, currentKind) {
		kind := currentKind
		if kind == "" {
			kind = "none"
		}
		return nil, errs.New("WeError", errs.ExitUsage,
			"close a build step with plain build advance; --insert adds follow-up steps after a review",
			"--insert needs a review step, not %s", kind)
	}
	for _, kind := range kinds {
		if !contains(task.InsertableKinds, kind) {
			return nil, errs.New("WeError", errs.ExitUsage,
				"--insert accepts fix and user-review, e.g. --insert fix or --insert fix,user-review",
				"cannot insert step kind '%s'", kind)
		}
	}
	return kinds, nil
}

func (s *Service) Advance(root, insertRaw string) (*task.State, []string, error) {
	st, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	if st.Phase != "build" {
		return nil, nil, errs.Blocked(fmt.Sprintf("build advance needs the build phase, not %s", st.Phase), "")
	}
	cursor := st.Cursor
	total := len(st.Steps)
	if cursor >= total {
		return nil, nil, errs.Blocked(
			fmt.Sprintf("all %d steps are already closed", total),
			"summarize what was built and wait for the user's /we:next to wrap up",
		)
	}
	kind := st.StepKind(cursor)
	insert, err := parseInsertKinds(insertRaw, kind)
	if err != nil {
		return nil, nil, err
	}
	record := st.StepAt(cursor)
	if record == nil {
		return nil, nil, errs.Blocked(
			fmt.Sprintf("step %d is missing from the state", cursor+1),
			"the task state is damaged; inspect we status",
		)
	}
	anchor := ""
	if kind == "agent-review" {
		entries := s.Git.Uncommitted(root)
		if len(entries) > 0 {
			changes := "changes"
			if len(entries) == 1 {
				changes = "change"
			}
			return nil, nil, errs.Blocked(
				fmt.Sprintf("the agent review step has %d uncommitted %s", len(entries), changes),
				"commit or clean the uncommitted changes before closing the review step; an agent-review step is read-only",
			)
		}
		anchor = s.Git.Head(root)
	}
	head := s.Git.Head(root)
	record.ClosedHead = head
	if len(insert) > 0 {
		record.ClosedAction = "insert"
	} else {
		record.ClosedAction = "advance"
	}
	if kind == "agent-review" {
		st.ReviewedHead = anchor
	}
	if len(insert) > 0 {
		parentLabel := record.Label
		for offset, insertedKind := range insert {
			label := st.NextChildLabel(parentLabel)
			pos := cursor + 1 + offset
			st.Steps = append(st.Steps, task.Step{})
			copy(st.Steps[pos+1:], st.Steps[pos:])
			st.Steps[pos] = task.StepRecord(label, insertedKind)
		}
	}
	st.Cursor = cursor + 1
	if st.Cursor < len(st.Steps) {
		st.MarkEntered(st.Cursor, head)
	}
	if err := task.SaveState(root, st); err != nil {
		return nil, nil, errs.Blocked(err.Error(), "")
	}
	lines := []string{fmt.Sprintf("step %d closed; cursor %d", cursor+1, st.Cursor)}
	if len(insert) > 0 {
		inserted := st.Steps[cursor+1 : cursor+1+len(insert)]
		parts := make([]string, 0, len(inserted))
		for _, step := range inserted {
			parts = append(parts, fmt.Sprintf("%s %s", step.Label, step.Kind))
		}
		lines = append(lines, "inserted: "+strings.Join(parts, ", "))
	}
	if kind == "agent-review" {
		snapshot := "none"
		if anchor != "" {
			snapshot = shortSHA(anchor)
		}
		lines = append(lines, "review snapshot: "+snapshot)
	}
	loaded, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	return loaded, lines, nil
}

func shortSHA(head string) string {
	if len(head) > 12 {
		return head[:12]
	}
	return head
}

func (s *Service) rewindToBase(root string, st *task.State, index int, record *task.Step) (string, string, error) {
	closedHead := record.ClosedHead
	baseHead := record.BaseHead
	if closedHead == "" || baseHead == "" {
		label := record.Label
		if label == "" {
			label = fmt.Sprint(index + 1)
		}
		return "", "", errs.Blocked(
			fmt.Sprintf("step %s has no recorded head snapshot to go back to", label),
			"prev needs the step's base and closing commits; outside git or after a hand-edited state it cannot rewind",
		)
	}
	if !s.Git.InRepo(root) {
		return "", "", errs.Blocked("prev needs a git repository to undo the step's commit",
			"this checkout is not a git repository")
	}
	expectedBranch := st.Branch
	currentBranch := s.Git.Branch(root)
	if expectedBranch != "" && currentBranch != expectedBranch {
		shown := currentBranch
		if shown == "" {
			shown = "a detached HEAD"
		}
		return "", "", errs.Blocked(
			fmt.Sprintf("the checkout is on %s, not the task branch %s", shown, expectedBranch),
			"switch back to the task branch before running build prev",
		)
	}
	entries := s.Git.Uncommitted(root)
	if len(entries) > 0 {
		changes := "changes"
		if len(entries) == 1 {
			changes = "change"
		}
		return "", "", errs.Blocked(
			fmt.Sprintf("the working tree has %d uncommitted %s", len(entries), changes),
			"commit, stash or clean the working tree before running build prev; prev only undoes the closing commit",
		)
	}
	head := s.Git.Head(root)
	if head != closedHead {
		return "", "", errs.Blocked(
			fmt.Sprintf("HEAD moved past the step's closing commit: HEAD is %s, the step closed at %s", shortSHA(head), shortSHA(closedHead)),
			"prev only goes back over the most recently closed step when its closing commit is still HEAD",
		)
	}
	if !s.Git.IsAncestor(root, baseHead, closedHead) {
		return "", "", errs.Blocked(
			fmt.Sprintf("the step's base commit %s is not an ancestor of its closing commit %s", shortSHA(baseHead), shortSHA(closedHead)),
			"the commit history was rewritten; restore the branch manually if this rollback is still wanted",
		)
	}
	if closedHead != baseHead {
		pushed := s.Git.RemoteRefsContaining(root, closedHead)
		if len(pushed) > 0 {
			return "", "", errs.Blocked(
				fmt.Sprintf("the step's commit %s is already on a remote ref (%s)", shortSHA(closedHead), strings.Join(pushed, ", ")),
				"a pushed commit is not rolled back locally; leave it as is and push a follow-up commit instead",
			)
		}
	}
	ok, detail := s.Git.ResetMixed(root, baseHead)
	if !ok {
		return "", "", errs.Blocked("git reset failed: "+detail,
			"inspect the repository state before retrying build prev")
	}
	added := s.Git.AddedFiles(root, baseHead, closedHead)
	ok, detail = s.Git.StagePaths(root, added)
	if !ok {
		return "", "", errs.Blocked("could not re-stage the restored new files: "+detail,
			"git add the restored new files, then run we status")
	}
	st.Cursor = index
	st.ReviewedHead = record.BaseReviewedHead
	record.ClosedHead = ""
	record.ClosedAction = ""
	if err := task.SaveState(root, st); err != nil {
		return "", "", errs.Blocked(err.Error(), "")
	}
	return closedHead, baseHead, nil
}

func (s *Service) Prev(root string) (*task.State, []string, error) {
	st, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	if st.Phase != "build" {
		return nil, nil, errs.Blocked(
			fmt.Sprintf("build prev needs the build phase, not %s", st.Phase),
			"prev only reopens the last closed build step; no build step is open in this phase",
		)
	}
	cursor := st.Cursor
	if cursor <= 0 {
		return nil, nil, errs.Blocked("no closed step to go back over",
			"prev reopens the step before the cursor; the first step has nothing before it")
	}
	index := cursor - 1
	record := st.StepAt(index)
	if record == nil {
		return nil, nil, errs.Blocked(
			fmt.Sprintf("step %d is missing from the state", index+1),
			"the task state is damaged; inspect we status",
		)
	}
	kind := record.Kind
	action := record.ClosedAction
	if !(kind == "user-review" && action == "advance") {
		label := record.Label
		if label == "" {
			label = fmt.Sprint(index + 1)
		}
		shownKind := kind
		if shownKind == "" {
			shownKind = "unknown"
		}
		shownAction := action
		if shownAction == "" {
			shownAction = "unknown"
		}
		return nil, nil, errs.Blocked(
			fmt.Sprintf("prev cannot reopen step %s (%s closed by %s)", label, shownKind, shownAction),
			"prev currently supports only: user-review closed by advance",
		)
	}
	oldHead, baseHead, err := s.rewindToBase(root, st, index, record)
	if err != nil {
		return nil, nil, err
	}
	label := record.Label
	if label == "" {
		label = fmt.Sprint(index + 1)
	}
	prevHead := oldHead
	if prevHead == "" {
		prevHead = "-"
	}
	newHead := baseHead
	if newHead == "" {
		newHead = "-"
	}
	lines := []string{
		fmt.Sprintf("step %s reopened; cursor %d", label, index),
		"previous head: " + prevHead,
		"head: " + newHead,
	}
	loaded, err := task.LoadState(root)
	if err != nil {
		return nil, nil, err
	}
	return loaded, lines, nil
}
