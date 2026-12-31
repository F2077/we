package task

import (
	"archive/zip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
)

func TestStateRoundTripAndChildLabels(t *testing.T) {
	root := t.TempDir()
	st := DefaultState("demo", "intent", "sess")
	if err := SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, StateDir, ".gitignore")); err != nil {
		t.Fatalf("state dir .gitignore missing: %v", err)
	}
	loaded, err := LoadState(root)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != st.ID || loaded.Phase != "plan" || loaded.Title != "demo" {
		t.Fatalf("unexpected state: %+v", loaded)
	}
	loaded.Steps = []Step{StepRecord("2", "user-review"), StepRecord("2.1", "fix")}
	if got := loaded.NextChildLabel("2"); got != "2.2" {
		t.Fatalf("NextChildLabel = %q, want 2.2", got)
	}
}

func TestBadSchemaExit(t *testing.T) {
	root := t.TempDir()
	if _, err := EnsureStateDir(root); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(StatePath(root), []byte(`{"schema": 4}`), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadState(root)
	e, ok := err.(*errs.ExitError)
	if !ok || e.Code != errs.ExitSchema || e.Name != "BadSchema" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestActivitySettle(t *testing.T) {
	root := t.TempDir()
	base := time.Unix(100, 0)
	ActivityStart(root, "t1", base)
	if total := ActivityTotal(root, "t1", base.Add(12400*time.Millisecond)); total != 12 {
		t.Fatalf("total = %d, want 12", total)
	}
	ActivitySettle(root, "t1", base.Add(20*time.Second))
	if total := ActivityTotal(root, "t1", base.Add(500*time.Second)); total != 20 {
		t.Fatalf("settled total = %d, want 20", total)
	}
	ActivityResume(root, "t1", base.Add(600*time.Second))
	if total := ActivityTotal(root, "t1", base.Add(605*time.Second)); total != 25 {
		t.Fatalf("resumed total = %d, want 25", total)
	}
}

func TestNextBuild(t *testing.T) {
	st := &State{Phase: "build", Steps: []Step{
		StepRecord("1", "build"),
		StepRecord("2", "user-review"),
		StepRecord("3", "build"),
		StepRecord("4", "agent-review"),
	}}
	if got := NextBuild(st); !strings.Contains(got, "implement step 1, leave it uncommitted") {
		t.Fatalf("step1 next = %q", got)
	}
	st.Cursor = 1
	if got := NextBuild(st); !strings.Contains(got, "uncommitted changes") {
		t.Fatalf("user-review next = %q", got)
	}
	st.Cursor = 2
	if got := NextBuild(st); !strings.Contains(got, "implement step 3, commit it") {
		t.Fatalf("step3 next = %q", got)
	}
	st.Cursor = 3
	if got := NextBuild(st); !strings.Contains(got, "review round") {
		t.Fatalf("agent-review next = %q", got)
	}
	st.Cursor = 4
	if got := NextBuild(st); !strings.Contains(got, "wrap up") {
		t.Fatalf("done next = %q", got)
	}
}

func TestNextReviewResult(t *testing.T) {
	clean := map[string]any{"confirmed": []any{}, "unresolved": []any{}, "rejected": []any{}, "dropped": []any{}, "gaps": []any{}}
	if got := NextReviewResult(clean); !strings.Contains(got, "clean round") {
		t.Fatalf("clean next = %q", got)
	}
	gapped := map[string]any{"confirmed": []any{}, "unresolved": []any{}, "rejected": []any{}, "dropped": []any{}, "gaps": []any{"core"}}
	if got := NextReviewResult(gapped); !strings.Contains(got, "gap") {
		t.Fatalf("gap next = %q", got)
	}
	view := map[string]any{
		"confirmed": []any{}, "unresolved": []any{}, "rejected": []any{}, "dropped": []any{},
		"gaps": []any{}, "counts": map[string]int{"confirmed": 1},
	}
	if got := NextReviewResult(view); !strings.Contains(got, "disposition") {
		t.Fatalf("view next = %q", got)
	}
}

func TestArchiveBundleAndCollision(t *testing.T) {
	main := t.TempDir()
	planDir := t.TempDir()
	planPath := filepath.Join(planDir, "plan.md")
	if err := os.WriteFile(planPath, []byte("# Plan\n"), 0644); err != nil {
		t.Fatal(err)
	}
	st := DefaultState("Release 0.1! /demo", "the intent", "sess")
	st.PlanFile = planPath
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	target, err := WriteArchive(st, "finished", "", 42, now, main)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(target) != "20240102-030405-Release-0.1-demo.zip" {
		t.Fatalf("archive name = %q", filepath.Base(target))
	}
	zr, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	entries := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		if err != nil {
			rc.Close()
			t.Fatal(err)
		}
		rc.Close()
		entries[f.Name] = string(data)
	}
	if entries["plan.md"] != "# Plan\n" || entries["intent.txt"] != "the intent" {
		t.Fatalf("plan/intent entries wrong: %v", entries)
	}
	var summary map[string]any
	if err := json.Unmarshal([]byte(entries["summary.json"]), &summary); err != nil {
		t.Fatal(err)
	}
	closure := summary["closure"].(map[string]any)
	if closure["outcome"] != "finished" || closure["reason"] != "" || closure["plan_included"] != true ||
		closure["active_seconds"].(float64) != 42 || closure["at"] != "2024-01-02T03:04:05" {
		t.Fatalf("closure wrong: %v", closure)
	}
	if summary["next"] != nil {
		t.Fatalf("summary must not carry next: %v", summary["next"])
	}
	second, err := WriteArchive(st, "abandoned", "stopped", 3, now, main)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(second) != "20240102-030405-Release-0.1-demo-2.zip" {
		t.Fatalf("collision suffix wrong: %q", filepath.Base(second))
	}
	st.PlanFile = filepath.Join(planDir, "missing.md")
	target, err = WriteArchive(st, "finished", "", 0, now.Add(time.Hour), main)
	if err != nil {
		t.Fatal(err)
	}
	zr2, err := zip.OpenReader(target)
	if err != nil {
		t.Fatal(err)
	}
	defer zr2.Close()
	foundPlan := false
	for _, f := range zr2.File {
		if f.Name == "plan.md" {
			foundPlan = true
		}
	}
	if foundPlan {
		t.Fatal("missing plan must not be bundled")
	}
}

func TestArchiveTitleSanitize(t *testing.T) {
	if got := sanitizeTitle(""); got != "task" {
		t.Fatalf("empty title = %q", got)
	}
	if got := sanitizeTitle("  ---  "); got != "task" {
		t.Fatalf("dash title = %q", got)
	}
	if got := sanitizeTitle(strings.Repeat("a", 100)); len(got) != 60 {
		t.Fatalf("long title len = %d", len(got))
	}
	if got := sanitizeTitle("a--b__c.d"); got != "a-b__c.d" {
		t.Fatalf("sanitize = %q", got)
	}
}

func TestPlanExitAllowMarker(t *testing.T) {
	root := t.TempDir()
	AllowPlanExit(root, "", "t1", "")
	if _, err := os.Stat(filepath.Join(root, StateDir, PlanExit)); err == nil {
		t.Fatal("empty session must not write a marker")
	}
	AllowPlanExit(root, "sess-1", "task-1", "PLAN.md")
	data, err := os.ReadFile(filepath.Join(root, StateDir, PlanExit))
	if err != nil {
		t.Fatal(err)
	}
	var marker map[string]any
	if err := json.Unmarshal(data, &marker); err != nil {
		t.Fatal(err)
	}
	if marker["session_id"] != "sess-1" || marker["task_id"] != "task-1" || marker["plan_file"] != "PLAN.md" {
		t.Fatalf("marker = %v", marker)
	}
	ClearPlanExit(root)
	if _, err := os.Stat(filepath.Join(root, StateDir, PlanExit)); err == nil {
		t.Fatal("clear must remove marker")
	}
	ClearPlanExit(root)
}

type topFn func(string) string

func (f topFn) TopLevel(root string) string { return f(root) }

func TestFindRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, StateDir), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(StatePath(root), []byte(`{"schema":1}`), 0644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	top := topFn(func(string) string { return root })
	if got := FindRoot(nested, top); got != fsx.ResolvePath(root) {
		t.Fatalf("FindRoot = %q want %q", got, fsx.ResolvePath(root))
	}
	empty := t.TempDir()
	if got := FindRoot(empty, topFn(func(string) string { return empty })); got != "" {
		t.Fatalf("dormant checkout FindRoot = %q", got)
	}
	// A git boundary below the state directory hides it.
	boundaryTop := topFn(func(string) string { return filepath.Join(root, "a") })
	if got := FindRoot(nested, boundaryTop); got != "" {
		t.Fatalf("boundary crossing FindRoot = %q", got)
	}
}

func TestLoadStateErrors(t *testing.T) {
	root := t.TempDir()
	if _, err := LoadState(root); err == nil || err.(*errs.ExitError).Name != "NoTask" {
		t.Fatalf("missing state error = %v", err)
	}
	if _, err := EnsureStateDir(root); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		content string
		want    string
	}{
		{"{bad", "task state carries unknown schema '<unreadable>'"},
		{"[]", "task state carries unknown schema '<not an object>'"},
		{`{"schema":"5"}`, "task state carries unknown schema '5'"},
		{`{}`, "task state carries unknown schema None"},
	}
	for _, tc := range cases {
		if err := os.WriteFile(StatePath(root), []byte(tc.content), 0644); err != nil {
			t.Fatal(err)
		}
		_, err := LoadState(root)
		e, ok := err.(*errs.ExitError)
		if !ok || e.Code != errs.ExitSchema || e.Message != tc.want {
			t.Fatalf("content %q: err = %v want %q", tc.content, err, tc.want)
		}
	}
}

func TestActivityCorruptAndForeign(t *testing.T) {
	root := t.TempDir()
	if _, err := EnsureStateDir(root); err != nil {
		t.Fatal(err)
	}
	if got := LoadActivity(root, "t1"); got.ActiveSeconds != 0 || got.ActiveSince != 0 {
		t.Fatalf("missing activity = %+v", got)
	}
	for _, content := range []string{
		`{bad`,
		`[]`,
		`{"task_id":"other","active_seconds":10,"active_since":0}`,
		`{"task_id":"t1","active_seconds":-5,"active_since":true}`,
		`{"task_id":"t1","active_seconds":"9","active_since":-1}`,
	} {
		if err := os.WriteFile(ActivityPath(root), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		got := LoadActivity(root, "t1")
		if got.TaskID != "t1" || got.ActiveSeconds != 0 || got.ActiveSince != 0 {
			t.Fatalf("content %q: got %+v", content, got)
		}
	}
	if err := os.WriteFile(ActivityPath(root), []byte(`{"task_id":"t1","active_seconds":7.5,"active_since":0}`), 0644); err != nil {
		t.Fatal(err)
	}
	if got := LoadActivity(root, "t1"); got.ActiveSeconds != 7.5 {
		t.Fatalf("valid activity = %+v", got)
	}
	if total := ActivityTotal(root, "t1", time.Unix(1700000000, 0)); total != 8 {
		t.Fatalf("rounded total = %d", total)
	}
}

func TestStaticNextAndBuildFallbacks(t *testing.T) {
	for _, verb := range []string{"init", "done", "drop"} {
		if v, ok := StaticNext(verb); !ok || v == "" {
			t.Fatalf("StaticNext(%q) = %q, %v", verb, v, ok)
		}
	}
	if _, ok := StaticNext("status"); ok {
		t.Fatal("query verb must have no static next")
	}
	st := &State{Phase: "build", Cursor: 0, Steps: []Step{StepRecord("", "build"), StepRecord("x", "fix"), StepRecord("y", "user-review")}}
	if got := NextBuild(st); !strings.Contains(got, "implement step 1") {
		t.Fatalf("empty label fallback = %q", got)
	}
	st.Steps = []Step{StepRecord("1", "fix"), StepRecord("2", "user-review")}
	st.Cursor = 0
	if got := NextBuild(st); !strings.Contains(got, "implement step 1, leave it uncommitted") {
		t.Fatalf("fix before user-review = %q", got)
	}
	if got := NextReviewResult(map[string]any{"counts": map[string]any{"confirmed": float64(1)},
		"confirmed": []any{}, "unresolved": []any{}, "rejected": []any{}, "dropped": []any{}, "gaps": []any{}}); !strings.Contains(got, "disposition") {
		t.Fatalf("float counts view next = %q", got)
	}
}

func BenchmarkLoadState(b *testing.B) {
	root := b.TempDir()
	st := DefaultState("demo task", "intent", "sess")
	if err := SaveState(root, st); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := LoadState(root); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSaveState(b *testing.B) {
	root := b.TempDir()
	st := DefaultState("demo task", "intent", "sess")
	st.Steps = []Step{StepRecord("1", "build"), StepRecord("2", "user-review")}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := SaveState(root, st); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNextBuild(b *testing.B) {
	st := &State{Phase: "build", Steps: []Step{
		StepRecord("1", "build"), StepRecord("2", "user-review"), StepRecord("3", "build"), StepRecord("4", "agent-review"),
	}, Cursor: 2}
	for i := 0; i < b.N; i++ {
		NextBuild(st)
	}
}

func BenchmarkNextReviewResult(b *testing.B) {
	data := map[string]any{
		"counts":     map[string]int{"confirmed": 12, "unresolved": 3, "rejected": 2, "dropped": 1},
		"confirmed":  make([]any, 12),
		"unresolved": make([]any, 3),
		"rejected":   make([]any, 2),
		"dropped":    make([]any, 1),
		"gaps":       []any{},
	}
	for i := 0; i < b.N; i++ {
		NextReviewResult(data)
	}
}

func TestTakePlanExit(t *testing.T) {
	root := t.TempDir()
	top := topFn(func(string) string { return root })
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if got := TakePlanExit(nested, "s1", "PLAN.md", top); got != nil {
		t.Fatalf("absent marker = %v", got)
	}
	AllowPlanExit(root, "s1", "task-1", "PLAN.md")
	if got := TakePlanExit(nested, "s2", "PLAN.md", top); got != nil {
		t.Fatalf("wrong session must not consume: %v", got)
	}
	if got := TakePlanExit(nested, "s1", "OTHER.md", top); got != nil {
		t.Fatalf("wrong plan must not consume: %v", got)
	}
	if _, err := os.Stat(filepath.Join(root, StateDir, PlanExit)); err != nil {
		t.Fatalf("marker should remain: %v", err)
	}
	got := TakePlanExit(nested, "s1", "PLAN.md", top)
	if got == nil || got["task_id"] != "task-1" || got["session_id"] != "s1" {
		t.Fatalf("marker = %v", got)
	}
	if _, err := os.Stat(filepath.Join(root, StateDir, PlanExit)); err == nil {
		t.Fatal("marker should be consumed")
	}
	if err := os.WriteFile(filepath.Join(root, StateDir, PlanExit), []byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := TakePlanExit(nested, "s1", "PLAN.md", top); got != nil {
		t.Fatalf("malformed marker must be refused: %v", got)
	}
	if _, err := os.Stat(filepath.Join(root, StateDir, PlanExit)); err == nil {
		t.Fatal("malformed marker should be removed")
	}
}
