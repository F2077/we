package hook

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/task"
)

type fakeGit struct {
	git.Runner
	root string
}

func (f *fakeGit) TopLevel(string) string { return f.root }

func newHookSvc(root string, now *time.Time) *Service {
	return New(&fakeGit{root: root}, func() time.Time { return *now }, func(string) string { return "" }, func() (string, error) { return root, nil })
}

func saveState(t *testing.T, root string, st *task.State) {
	t.Helper()
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
}

func loadState(t *testing.T, root string) *task.State {
	t.Helper()
	st, err := task.LoadState(root)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestPlanExit(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	saveState(t, root, task.DefaultState("demo", "", ""))

	payload := map[string]any{
		"tool_name":  "ExitPlanMode",
		"tool_input": map[string]any{"planFilePath": "PLAN.md", "other": "kept"},
		"cwd":        root,
		"session_id": "s1",
	}
	// Unapproved: stay silent and record the plan path.
	if out := svc.PlanExit(payload); out.Stdout != nil {
		t.Fatalf("unapproved plan-exit must be silent: %v", out)
	}
	if st := loadState(t, root); st.PlanFile != "PLAN.md" {
		t.Fatalf("plan_file not recorded: %q", st.PlanFile)
	}

	// Approved: allow with the tool input echoed.
	st := loadState(t, root)
	st.PlanApproved = true
	st.SessionID = "s1"
	saveState(t, root, st)
	out := svc.PlanExit(payload)
	if out.Stdout == nil {
		t.Fatal("approved plan-exit must allow")
	}
	hso := out.Stdout.(map[string]any)["hookSpecificOutput"].(map[string]any)
	if hso["hookEventName"] != "PreToolUse" || hso["permissionDecision"] != "allow" {
		t.Fatalf("hook output wrong: %v", hso)
	}
	if hso["updatedInput"].(map[string]any)["other"] != "kept" {
		t.Fatalf("updatedInput not echoed: %v", hso["updatedInput"])
	}
	if !strings.Contains(hso["additionalContext"].(string), "approved the plan") {
		t.Fatalf("additionalContext wrong: %v", hso["additionalContext"])
	}

	// Another session on a bound task stays silent.
	other := map[string]any{
		"tool_name":  "ExitPlanMode",
		"tool_input": map[string]any{"planFilePath": "PLAN.md"},
		"cwd":        root,
		"session_id": "s2",
	}
	if out := svc.PlanExit(other); out.Stdout != nil {
		t.Fatalf("other session must be silent: %v", out)
	}
	// Wrong tool name is ignored.
	if out := svc.PlanExit(map[string]any{"tool_name": "Bash", "tool_input": map[string]any{}, "cwd": root}); out.Stdout != nil {
		t.Fatalf("non-ExitPlanMode must be silent")
	}
}

func TestPlanExitDropAllow(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	task.AllowPlanExit(root, "s1", "task-9", "PLAN.md")
	payload := map[string]any{
		"tool_name":  "ExitPlanMode",
		"tool_input": map[string]any{"planFilePath": "PLAN.md"},
		"cwd":        root,
		"session_id": "s1",
	}
	// A different plan path does not consume the marker.
	wrongPlan := map[string]any{
		"tool_name":  "ExitPlanMode",
		"tool_input": map[string]any{"planFilePath": "OTHER.md"},
		"cwd":        root,
		"session_id": "s1",
	}
	if out := svc.PlanExit(wrongPlan); out.Stdout != nil {
		t.Fatal("wrong plan path must not match drop allow")
	}
	out := svc.PlanExit(payload)
	if out.Stdout == nil {
		t.Fatal("drop allow must answer ExitPlanMode")
	}
	context := out.Stdout.(map[string]any)["hookSpecificOutput"].(map[string]any)["additionalContext"].(string)
	if !strings.Contains(context, "task task-9 was dropped") {
		t.Fatalf("drop context = %q", context)
	}
	// One-shot: the marker is consumed.
	if out := svc.PlanExit(payload); out.Stdout != nil {
		t.Fatal("drop allow must be one-shot")
	}
}

func TestRecordPlanApproval(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	saveState(t, root, task.DefaultState("demo", "", ""))

	payload := map[string]any{
		"tool_name":     "ExitPlanMode",
		"tool_response": map[string]any{"plan": map[string]any{"x": 1}, "filePath": "P.md"},
		"session_id":    "s1",
		"cwd":           root,
	}
	out := svc.RecordPlanApproval(payload)
	if out.Stdout == nil {
		t.Fatal("record-plan-approval must answer")
	}
	hso := out.Stdout.(map[string]any)["hookSpecificOutput"].(map[string]any)
	if hso["hookEventName"] != "PostToolUse" || !strings.Contains(hso["additionalContext"].(string), "recorded") {
		t.Fatalf("context wrong: %v", hso)
	}
	st := loadState(t, root)
	if !st.PlanApproved || st.PlanFile != "P.md" || st.SessionID != "s1" {
		t.Fatalf("state not updated: %+v", st)
	}
	// A second call after approval stays silent.
	if out := svc.RecordPlanApproval(payload); out.Stdout != nil {
		t.Fatal("already approved must stay silent")
	}

	root2 := t.TempDir()
	svc2 := newHookSvc(root2, &now)
	saveState(t, root2, task.DefaultState("demo", "", ""))
	for _, resp := range []any{
		map[string]any{"error": "rejected"},
		"plain text",
		nil,
	} {
		bad := map[string]any{"tool_name": "ExitPlanMode", "tool_response": resp, "cwd": root2}
		if out := svc2.RecordPlanApproval(bad); out.Stdout != nil {
			t.Fatalf("response %v must not approve", resp)
		}
	}
	if st := loadState(t, root2); st.PlanApproved {
		t.Fatal("bad response must not approve the plan")
	}
}

func TestNextGate(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	payload := map[string]any{"cwd": root, "session_id": "s1"}
	if out := svc.NextGate(payload); out.ExitCode != 0 {
		t.Fatalf("dormant checkout must pass: %v", out)
	}
	saveState(t, root, task.DefaultState("demo", "", ""))
	out := svc.NextGate(payload)
	if out.ExitCode != 2 || !strings.Contains(out.Stderr, "not approved") {
		t.Fatalf("unapproved next gate = %+v", out)
	}
	st := loadState(t, root)
	st.PlanApproved = true
	saveState(t, root, st)
	if out := svc.NextGate(payload); out.ExitCode != 0 || out.Stderr != "" {
		t.Fatalf("approved next gate = %+v", out)
	}
	st.Phase = "build"
	saveState(t, root, st)
	if out := svc.NextGate(payload); out.ExitCode != 0 {
		t.Fatalf("build next gate = %+v", out)
	}

	rootBad := t.TempDir()
	svcBad := newHookSvc(rootBad, &now)
	if _, err := task.EnsureStateDir(rootBad); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(task.StatePath(rootBad), []byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	out = svcBad.NextGate(map[string]any{"cwd": rootBad})
	if out.ExitCode != 2 || !strings.Contains(out.Stderr, "could not be read") {
		t.Fatalf("unreadable state must fail closed: %+v", out)
	}
}

func TestApprovalGuard(t *testing.T) {
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(t.TempDir(), &now)
	cases := []struct {
		tool    string
		command string
		deny    bool
	}{
		{"Bash", "we approve plan", true},
		{"Bash", "we --json approve plan", true},
		{"Bash", `we "approve" plan`, true},
		{"Bash", `w\e approve plan`, true},
		{"Bash", "echo hi", false},
		{"Bash", "we status", false},
		{"Bash", "we --version", false},
		{"PowerShell", "./plugins/we/bin/we approve plan", true},
		{"Read", "we approve plan", false},
	}
	for _, tc := range cases {
		out := svc.ApprovalGuard(map[string]any{
			"tool_name":  tc.tool,
			"tool_input": map[string]any{"command": tc.command},
		})
		got := out.Stdout != nil
		if got != tc.deny {
			t.Fatalf("%s %q: deny=%v want %v", tc.tool, tc.command, got, tc.deny)
		}
		if tc.deny {
			hso := out.Stdout.(map[string]any)["hookSpecificOutput"].(map[string]any)
			if hso["permissionDecision"] != "deny" || !strings.Contains(hso["permissionDecisionReason"].(string), "we approve") {
				t.Fatalf("deny output wrong: %v", hso)
			}
		}
	}
}

func TestSessionGateAndBindSession(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	saveState(t, root, task.DefaultState("demo", "", ""))
	if out := svc.SessionGate(map[string]any{"cwd": root, "session_id": "s1"}); out.ExitCode != 0 {
		t.Fatalf("unbound task accepts any session: %+v", out)
	}
	svc.BindSession(map[string]any{"cwd": root, "session_id": "s1"})
	if st := loadState(t, root); st.SessionID != "s1" {
		t.Fatalf("session not bound: %q", st.SessionID)
	}
	if out := svc.SessionGate(map[string]any{"cwd": root, "session_id": "s1"}); out.ExitCode != 0 {
		t.Fatalf("own session must pass: %+v", out)
	}
	if out := svc.SessionGate(map[string]any{"cwd": root, "session_id": "s2"}); out.ExitCode != 1 {
		t.Fatalf("other session must be gated: %+v", out)
	}
	svc.BindSession(map[string]any{"cwd": root, "session_id": "s2"})
	if st := loadState(t, root); st.SessionID != "s2" {
		t.Fatalf("rebind failed: %q", st.SessionID)
	}
}

func TestActivityHook(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	st := task.DefaultState("demo", "", "")
	saveState(t, root, st)
	payload := map[string]any{"cwd": root, "session_id": "s1"}
	svc.Activity("start", payload)
	now = now.Add(10 * time.Second)
	svc.Activity("stop", payload)
	if got := task.ActivityTotal(root, st.ID, now); got != 10 {
		t.Fatalf("activity total = %d want 10", got)
	}
	// Another session on a bound task is ignored.
	st.SessionID = "other"
	saveState(t, root, st)
	now = now.Add(10 * time.Second)
	svc.Activity("start", payload)
	if got := task.ActivityTotal(root, st.ID, now); got != 10 {
		t.Fatalf("other session changed activity: %d", got)
	}
	// Unknown event and invalid JSON are silent no-ops.
	svc.Activity("bogus", payload)
	if out := svc.Run("activity", "start", []byte("{bad")); out.Stdout != nil || out.Stderr != "" || out.ExitCode != 0 {
		t.Fatalf("invalid JSON must be silent: %+v", out)
	}
}

func TestRunDispatchAndInvalidPayload(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	saveState(t, root, task.DefaultState("demo", "", ""))
	raw, _ := json.Marshal(map[string]any{
		"tool_name":  "ExitPlanMode",
		"tool_input": map[string]any{"planFilePath": "P.md"},
		"cwd":        root,
	})
	out := svc.Run("plan-exit", "", raw)
	if out.Stdout != nil {
		t.Fatalf("unapproved via Run must be silent: %v", out)
	}
	if out := svc.Run("plan-exit", "", []byte("not json")); out.Stdout != nil || out.Stderr != "" || out.ExitCode != 0 {
		t.Fatalf("invalid JSON = %+v", out)
	}
	if out := svc.Run("unknown", "", raw); out.Stdout != nil || out.Stderr != "" || out.ExitCode != 0 {
		t.Fatalf("unknown hook = %+v", out)
	}
}
