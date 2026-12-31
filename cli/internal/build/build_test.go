package build

import (
	"reflect"
	"strings"
	"testing"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/task"
)

type fakeGit struct {
	uncommitted []string
	head        string
	branch      string
	ancestor    bool
	pushed      []string
	added       []string
	resetOK     bool
	resetDetail string
	resetTarget string
	staged      []string
	notInRepo   bool
	stageFail   bool
	stageDetail string
}

func (f *fakeGit) InRepo(string) bool          { return !f.notInRepo }
func (f *fakeGit) Uncommitted(string) []string { return f.uncommitted }
func (f *fakeGit) Head(string) string          { return f.head }
func (f *fakeGit) IsAncestor(string, string, string) bool {
	return f.ancestor
}
func (f *fakeGit) TopLevel(root string) string        { return root }
func (f *fakeGit) WorktreePaths(root string) []string { return []string{root} }
func (f *fakeGit) MainWorktree(root string) string    { return root }
func (f *fakeGit) Branch(string) string               { return f.branch }
func (f *fakeGit) IsLinkedWorktree(string) bool       { return false }
func (f *fakeGit) RemoteRefsContaining(string, string) []string {
	return f.pushed
}
func (f *fakeGit) AddedFiles(string, string, string) []string { return f.added }
func (f *fakeGit) ResetMixed(_, target string) (bool, string) {
	f.resetTarget = target
	return f.resetOK, f.resetDetail
}
func (f *fakeGit) StagePaths(_ string, paths []string) (bool, string) {
	f.staged = append([]string(nil), paths...)
	if f.stageFail {
		return false, f.stageDetail
	}
	return true, ""
}

func newApprovedState(t *testing.T, root string) {
	t.Helper()
	st := task.DefaultState("demo task", "", "")
	st.PlanApproved = true
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
}

func TestStartAdvanceInsert(t *testing.T) {
	root := t.TempDir()
	newApprovedState(t, root)
	g := &fakeGit{head: "abc123"}
	svc := New(g)
	st, lines, err := svc.Start(root, "main", 2, "build,user-review")
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Steps) != 2 || st.Steps[0].Label != "1" || st.Steps[1].Kind != "user-review" {
		t.Fatalf("unexpected steps: %+v", st.Steps)
	}
	if st.Steps[0].BaseHead != "abc123" {
		t.Fatalf("base_head = %q", st.Steps[0].BaseHead)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "step kinds: build, user-review") {
		t.Fatalf("unexpected lines: %v", lines)
	}
	g.head = "def456"
	st, _, err = svc.Advance(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if st.Cursor != 1 || st.Steps[0].ClosedHead != "def456" || st.Steps[0].ClosedAction != "advance" {
		t.Fatalf("advance state wrong: %+v", st)
	}
	if st.Steps[1].BaseHead != "def456" {
		t.Fatalf("next step base_head = %q", st.Steps[1].BaseHead)
	}
	st, lines, err = svc.Advance(root, "fix")
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Steps) != 3 || st.Steps[2].Label != "2.1" || st.Steps[2].Kind != "fix" {
		t.Fatalf("inserted step wrong: %+v", st.Steps)
	}
	if st.Cursor != 2 || st.Steps[1].ClosedAction != "insert" {
		t.Fatalf("cursor/action wrong: %+v", st)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "inserted: 2.1 fix") {
		t.Fatalf("unexpected lines: %v", lines)
	}
}

func TestAgentReviewRecordsSnapshotAndRefusesDirty(t *testing.T) {
	root := t.TempDir()
	newApprovedState(t, root)
	g := &fakeGit{head: "head0"}
	svc := New(g)
	if _, _, err := svc.Start(root, "main", 2, "build,agent-review"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Advance(root, ""); err != nil {
		t.Fatal(err)
	}
	g.uncommitted = []string{" M dirty.go"}
	if _, _, err := svc.Advance(root, ""); err == nil {
		t.Fatal("dirty tree must refuse closing agent-review")
	}
	g.uncommitted = nil
	g.head = "snap1"
	st, lines, err := svc.Advance(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if st.ReviewedHead != "snap1" {
		t.Fatalf("reviewed_head = %q", st.ReviewedHead)
	}
	if st.Cursor != 2 {
		t.Fatalf("cursor = %d", st.Cursor)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "review snapshot: snap1") {
		t.Fatalf("lines: %v", lines)
	}
}

func TestPrevRewind(t *testing.T) {
	root := t.TempDir()
	st := task.DefaultState("demo", "", "")
	st.Phase = "build"
	st.Branch = "main"
	st.Cursor = 2
	step := task.StepRecord("2", "user-review")
	step.BaseHead = "aaa"
	step.BaseReviewedHead = "rr"
	step.ClosedHead = "bbb"
	step.ClosedAction = "advance"
	st.ReviewedHead = "later"
	st.Steps = []task.Step{task.StepRecord("1", "build"), step}
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	g := &fakeGit{head: "bbb", branch: "main", ancestor: true, resetOK: true, added: []string{"new.txt"}}
	svc := New(g)
	got, _, err := svc.Prev(root)
	if err != nil {
		t.Fatal(err)
	}
	if got.Cursor != 1 || got.ReviewedHead != "rr" {
		t.Fatalf("rewind state wrong: %+v", got)
	}
	if got.Steps[1].ClosedHead != "" || got.Steps[1].ClosedAction != "" {
		t.Fatalf("closing record not cleared: %+v", got.Steps[1])
	}
	if g.resetTarget != "aaa" || !reflect.DeepEqual(g.staged, []string{"new.txt"}) {
		t.Fatalf("git calls wrong: reset=%q staged=%v", g.resetTarget, g.staged)
	}
}

func saveState(t *testing.T, root string, st *task.State) {
	t.Helper()
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err error, code int, substr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q", substr)
	}
	e, ok := err.(*errs.ExitError)
	if !ok {
		t.Fatalf("error type %T: %v", err, err)
	}
	if e.Code != code {
		t.Fatalf("code = %d, want %d (%s)", e.Code, code, e.Message)
	}
	if substr != "" && !strings.Contains(e.Message, substr) {
		t.Fatalf("message %q does not contain %q", e.Message, substr)
	}
}

func TestStartValidation(t *testing.T) {
	svc := New(&fakeGit{})
	root := t.TempDir()
	_, _, err := svc.Start(root, "main", 1, "")
	wantErr(t, err, errs.ExitNoTask, "no task")

	st := task.DefaultState("demo", "", "")
	st.Phase = "build"
	saveState(t, root, st)
	_, _, err = svc.Start(root, "main", 1, "")
	wantErr(t, err, errs.ExitBlocked, "needs the plan phase")

	st = task.DefaultState("demo", "", "")
	saveState(t, root, st)
	_, _, err = svc.Start(root, "main", 1, "")
	wantErr(t, err, errs.ExitBlocked, "not approved")

	st.PlanApproved = true
	saveState(t, root, st)
	_, _, err = svc.Start(root, "main", 0, "")
	wantErr(t, err, errs.ExitUsage, "steps must be at least 1")

	_, _, err = svc.Start(root, "main", 2, "build")
	wantErr(t, err, errs.ExitUsage, "does not match --steps 2")

	_, _, err = svc.Start(root, "main", 1, "unknown")
	wantErr(t, err, errs.ExitUsage, "unknown step kind 'unknown'")
}

func TestAdvanceValidation(t *testing.T) {
	svc := New(&fakeGit{})
	root := t.TempDir()
	_, _, err := svc.Advance(root, "")
	wantErr(t, err, errs.ExitNoTask, "no task")

	st := task.DefaultState("demo", "", "")
	saveState(t, root, st)
	_, _, err = svc.Advance(root, "")
	wantErr(t, err, errs.ExitBlocked, "needs the build phase")

	st.Phase = "build"
	st.Steps = []task.Step{task.StepRecord("1", "build")}
	st.Cursor = 1
	saveState(t, root, st)
	_, _, err = svc.Advance(root, "")
	wantErr(t, err, errs.ExitBlocked, "all 1 steps are already closed")

	st.Cursor = 0
	saveState(t, root, st)
	_, _, err = svc.Advance(root, "fix")
	wantErr(t, err, errs.ExitUsage, "--insert needs a review step, not build")

	st.Steps = []task.Step{task.StepRecord("1", "user-review")}
	saveState(t, root, st)
	_, _, err = svc.Advance(root, "agent-review")
	wantErr(t, err, errs.ExitUsage, "cannot insert step kind 'agent-review'")

	_, _, err = svc.Advance(root, "fix,")
	wantErr(t, err, errs.ExitUsage, "cannot insert step kind ''")

	// Multiple inserts get child labels in order and record both.
	got, _, err := svc.Advance(root, "fix,user-review")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Steps) != 3 || got.Steps[1].Label != "1.1" || got.Steps[2].Label != "1.2" || got.Cursor != 1 {
		t.Fatalf("multi insert wrong: %+v", got)
	}
}

func prevState() *task.State {
	st := task.DefaultState("demo", "", "")
	st.Phase = "build"
	st.Branch = "main"
	st.Cursor = 1
	step := task.StepRecord("1", "user-review")
	step.BaseHead = "aaa"
	step.BaseReviewedHead = "rr"
	step.ClosedHead = "bbb"
	step.ClosedAction = "advance"
	st.Steps = []task.Step{step}
	return st
}

func TestPrevValidation(t *testing.T) {
	svc := New(&fakeGit{})
	root := t.TempDir()
	_, _, err := svc.Prev(root)
	wantErr(t, err, errs.ExitNoTask, "no task")

	st := task.DefaultState("demo", "", "")
	saveState(t, root, st)
	_, _, err = svc.Prev(root)
	wantErr(t, err, errs.ExitBlocked, "needs the build phase")

	st = prevState()
	st.Cursor = 0
	saveState(t, root, st)
	_, _, err = svc.Prev(root)
	wantErr(t, err, errs.ExitBlocked, "no closed step")

	st = prevState()
	st.Steps[0].Kind = "build"
	saveState(t, root, st)
	_, _, err = svc.Prev(root)
	wantErr(t, err, errs.ExitBlocked, "prev cannot reopen step 1 (build closed by advance)")

	st = prevState()
	st.Steps[0].ClosedAction = "insert"
	saveState(t, root, st)
	_, _, err = svc.Prev(root)
	wantErr(t, err, errs.ExitBlocked, "user-review closed by insert")

	st = prevState()
	st.Steps[0].BaseHead = ""
	saveState(t, root, st)
	_, _, err = svc.Prev(root)
	wantErr(t, err, errs.ExitBlocked, "no recorded head snapshot")

	st = prevState()
	saveState(t, root, st)
	_, _, err = New(&fakeGit{notInRepo: true, head: "bbb", branch: "main"}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "needs a git repository")

	_, _, err = New(&fakeGit{head: "bbb", branch: ""}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "a detached HEAD")

	_, _, err = New(&fakeGit{head: "bbb", branch: "other"}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "not the task branch main")

	_, _, err = New(&fakeGit{head: "bbb", branch: "main", uncommitted: []string{" M x"}}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "1 uncommitted change")

	_, _, err = New(&fakeGit{head: "zzz", branch: "main"}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "HEAD moved")

	_, _, err = New(&fakeGit{head: "bbb", branch: "main", ancestor: false}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "not an ancestor")

	_, _, err = New(&fakeGit{head: "bbb", branch: "main", ancestor: true, pushed: []string{"origin/main"}}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "already on a remote ref (origin/main)")

	_, _, err = New(&fakeGit{head: "bbb", branch: "main", ancestor: true, resetOK: false, resetDetail: "boom"}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "git reset failed: boom")

	_, _, err = New(&fakeGit{head: "bbb", branch: "main", ancestor: true, resetOK: true, stageFail: true, stageDetail: "denied"}).Prev(root)
	wantErr(t, err, errs.ExitBlocked, "could not re-stage the restored new files: denied")
}

func BenchmarkParseStepKinds(b *testing.B) {
	for i := 0; i < b.N; i++ {
		if _, err := parseStepKinds("build,user-review,agent-review,build,fix", 5); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStart(b *testing.B) {
	root := b.TempDir()
	svc := New(&fakeGit{head: "abc"})
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		st := task.DefaultState("demo", "", "")
		st.PlanApproved = true
		if err := task.SaveState(root, st); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		if _, _, err := svc.Start(root, "main", 4, "build,user-review,build,agent-review"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAdvance(b *testing.B) {
	root := b.TempDir()
	svc := New(&fakeGit{head: "abc"})
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		st := task.DefaultState("demo", "", "")
		st.Phase = "build"
		st.Steps = []task.Step{task.StepRecord("1", "build"), task.StepRecord("2", "user-review")}
		if err := task.SaveState(root, st); err != nil {
			b.Fatal(err)
		}
		b.StartTimer()
		if _, _, err := svc.Advance(root, ""); err != nil {
			b.Fatal(err)
		}
	}
}
