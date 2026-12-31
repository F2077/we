package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/repo"
)

// smokePlugin builds a temporary plugin layout with the tracked launcher, the built
// CLI binary beside it, and the real dispatch shim, so hook tests exercise the
// launcher-to-binary resolution path.
func smokePlugin(t *testing.T) *harness.Runner {
	t.Helper()
	requireBash(t)
	if testing.Short() {
		t.Skip("smoke test skipped in short mode")
	}
	pluginDir := filepath.Join(t.TempDir(), "plugin")
	binDir := filepath.Join(pluginDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatal(err)
	}
	launcher, err := repo.Read(root, "plugins/we/bin/we")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "we"), launcher, 0755); err != nil {
		t.Fatal(err)
	}
	if err := harness.CopyFile(runner.CLI, filepath.Join(binDir, pluginBinaryName())); err != nil {
		t.Fatal(err)
	}
	script, err := repo.Read(root, "plugins/we/hooks/dispatch.sh")
	if err != nil {
		t.Fatal(err)
	}
	dispatch := filepath.Join(pluginDir, "hooks", "dispatch.sh")
	if err := os.MkdirAll(filepath.Dir(dispatch), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dispatch, script, 0755); err != nil {
		t.Fatal(err)
	}
	return runner.WithDispatch(dispatch)
}

func readState(t *testing.T, dir string) map[string]any {
	t.Helper()
	raw, err := repo.Read(dir, ".we/task.json")
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]any
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestSmokeCLIChain(t *testing.T) {
	requireBash(t)
	if testing.Short() {
		t.Skip("smoke test skipped in short mode")
	}
	dir := newRepo(t)
	config := t.TempDir()
	mustCLI(t, dir, config, nil, "init", "--here", "--title", "smoke task")
	mustCLI(t, dir, config, nil, "approve", "plan")
	mustCLI(t, dir, config, nil, "build", "start", "--branch", "feat/smoke", "--steps", "2", "--step-kinds", "build,user-review")
	mustCLI(t, dir, config, nil, "build", "advance")
	if res := runCLI(t, dir, config, nil, "done"); res.ExitCode == 0 {
		t.Fatal("done must refuse while a step is open")
	}
	mustCLI(t, dir, config, nil, "build", "advance")
	mustCLI(t, dir, config, nil, "done")
	if fileExists(filepath.Join(dir, ".we", "task.json")) {
		t.Fatal("done must clear live state")
	}
}

func TestSmokeApprovalHooks(t *testing.T) {
	hooks := smokePlugin(t)
	dir := newRepo(t)
	config := t.TempDir()
	mustCLI(t, dir, config, nil, "init", "--here", "--title", "hook task")
	planPayload := map[string]any{
		"tool_name":  "ExitPlanMode",
		"session_id": "smoke-session",
		"cwd":        dir,
		"tool_input": map[string]any{"plan": "the plan", "planFilePath": "/plans/s.md"},
	}
	res := runHook(t, hooks, dir, config, nil, planPayload, "plan-exit")
	if res.ExitCode != 0 || strings.TrimSpace(res.Stdout) != "" {
		t.Fatalf("unapproved plan-exit must stay silent: code=%d out=%q", res.ExitCode, res.Stdout)
	}
	approval := map[string]any{
		"hook_event_name": "PostToolUse",
		"tool_name":       "ExitPlanMode",
		"session_id":      "smoke-session",
		"cwd":             dir,
		"tool_response":   map[string]any{"plan": "the plan", "filePath": "/plans/s.md"},
	}
	res = runHook(t, hooks, dir, config, nil, approval, "record-plan-approval")
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, "recorded") {
		t.Fatalf("record-plan-approval: code=%d out=%q", res.ExitCode, res.Stdout)
	}
	res = runHook(t, hooks, dir, config, nil, planPayload, "plan-exit")
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, `"allow"`) {
		t.Fatalf("approved plan-exit must allow: code=%d out=%q", res.ExitCode, res.Stdout)
	}
}

func TestSmokePlanDropAllow(t *testing.T) {
	hooks := smokePlugin(t)
	dir := newRepo(t)
	config := t.TempDir()
	mustCLI(t, dir, config, nil, "init", "--here", "--title", "drop task")
	payload := map[string]any{
		"tool_name":  "ExitPlanMode",
		"session_id": "smoke-session",
		"cwd":        dir,
		"tool_input": map[string]any{"plan": "the plan", "planFilePath": "/plans/x.md"},
	}
	if res := runHook(t, hooks, dir, config, nil, payload, "plan-exit"); res.ExitCode != 0 || strings.TrimSpace(res.Stdout) != "" {
		t.Fatalf("unapproved plan-exit must stay silent: code=%d out=%q", res.ExitCode, res.Stdout)
	}
	mustCLI(t, dir, config, map[string]string{"CLAUDE_CODE_SESSION_ID": "smoke-session"}, "drop", "--reason", "changed direction")
	res := runHook(t, hooks, dir, config, nil, payload, "plan-exit")
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, `"allow"`) {
		t.Fatalf("plan drop allow: code=%d out=%q", res.ExitCode, res.Stdout)
	}
	res = runHook(t, hooks, dir, config, nil, payload, "plan-exit")
	if res.ExitCode != 0 || strings.TrimSpace(res.Stdout) != "" {
		t.Fatalf("drop allow must be one-shot: code=%d out=%q", res.ExitCode, res.Stdout)
	}
}

func TestSmokeNextPromptAndSessionStart(t *testing.T) {
	hooks := smokePlugin(t)
	dir := newRepo(t)
	config := t.TempDir()
	mustCLI(t, dir, config, map[string]string{"CLAUDE_CODE_SESSION_ID": "owner"}, "init", "--here", "--title", "next task")
	nextPayload := map[string]any{
		"hook_event_name": "UserPromptExpansion",
		"command_name":    "we:next",
		"cwd":             dir,
		"session_id":      "next-session",
		"prompt":          "/we:next",
	}
	res := runHook(t, hooks, dir, config, nil, nextPayload, "next-prompt")
	if res.ExitCode != 2 || !strings.Contains(res.Stderr, "native plan card") {
		t.Fatalf("unapproved next-prompt must fail closed: code=%d stderr=%q", res.ExitCode, res.Stderr)
	}
	if state := readState(t, dir); state["session_id"] != "owner" || state["plan_approved"] != false {
		t.Fatalf("refused next-prompt changed state: %v", state)
	}
	mustCLI(t, dir, config, nil, "approve", "plan")
	res = runHook(t, hooks, dir, config, nil, nextPayload, "next-prompt")
	if res.ExitCode != 0 {
		t.Fatalf("approved next-prompt failed: code=%d stderr=%q", res.ExitCode, res.Stderr)
	}
	if state := readState(t, dir); state["session_id"] != "next-session" {
		t.Fatalf("next-prompt did not rebind session: %v", state)
	}
	if !fileExists(filepath.Join(dir, ".we", "activity.json")) {
		t.Fatal("next-prompt did not start activity")
	}

	start := map[string]any{
		"hook_event_name": "SessionStart",
		"source":          "startup",
		"cwd":             dir,
		"session_id":      "next-session",
	}
	res = runHook(t, hooks, dir, config, nil, start, "session-start")
	if res.ExitCode != 0 || !strings.Contains(res.Stdout, "# we task live") || !strings.Contains(res.Stdout, "State:") {
		t.Fatalf("owner session-start: code=%d out=%q", res.ExitCode, res.Stdout)
	}
	other := map[string]any{
		"hook_event_name": "SessionStart",
		"source":          "startup",
		"cwd":             dir,
		"session_id":      "other-session",
	}
	res = runHook(t, hooks, dir, config, nil, other, "session-start")
	if res.ExitCode != 0 || strings.TrimSpace(res.Stdout) != "" {
		t.Fatalf("other session must stay silent: code=%d out=%q", res.ExitCode, res.Stdout)
	}
}
