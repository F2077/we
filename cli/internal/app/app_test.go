package app

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/git"
)

type harness struct {
	t     *testing.T
	app   *App
	env   map[string]string
	out   bytes.Buffer
	err   bytes.Buffer
	now   time.Time
	stdin io.Reader
}

func newHarness(t *testing.T, root string) *harness {
	t.Helper()
	env := map[string]string{
		"CLAUDE_PROJECT_DIR": root,
		"CLAUDE_CONFIG_DIR":  filepath.Join(root, ".claude-config"),
	}
	h := &harness{
		t:   t,
		env: env,
		now: time.Unix(1700000000, 0),
	}
	h.app = &App{
		Getenv:  func(k string) string { return env[k] },
		Now:     func() time.Time { return h.now },
		Getwd:   func() (string, error) { return root, nil },
		Git:     git.NewExec(),
		Version: "0.1.0",
	}
	return h
}

func (h *harness) advance(d time.Duration) { h.now = h.now.Add(d) }

func (h *harness) runWithInput(input string, args ...string) (int, string, string) {
	h.t.Helper()
	h.stdin = strings.NewReader(input)
	defer func() { h.stdin = nil }()
	return h.run(args...)
}

func (h *harness) run(args ...string) (int, string, string) {
	h.t.Helper()
	h.out.Reset()
	h.err.Reset()
	if h.stdin != nil {
		h.app.In = h.stdin
	} else {
		h.app.In = bytes.NewReader(nil)
	}
	h.app.Out = &h.out
	h.app.Err = &h.err
	h.app.Version = "0.1.0"
	code := h.app.Run(args)
	return code, h.out.String(), h.err.String()
}

func (h *harness) runJSON(t *testing.T, args ...string) (int, map[string]any) {
	t.Helper()
	h.t.Helper()
	code, stdout, stderr := h.run(append(args, "--json")...)
	var payload map[string]any
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("%v: invalid JSON (exit %d): %q stderr=%q", args, code, stdout, stderr)
	}
	return code, payload
}

func TestInitStatusLifecycle(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, out, errOut := h.run("init", "--here", "--title", "demo task")
	if code != 0 || errOut != "" {
		t.Fatalf("init failed: code=%d stderr=%q", code, errOut)
	}
	if !strings.HasPrefix(out, "next: ") || !strings.Contains(out, "task: demo task") {
		t.Fatalf("unexpected init text: %q", out)
	}
	code, out, _ = h.run("status", "--summary")
	if code != 0 || strings.TrimSpace(out) != "task=demo task phase=plan cursor=0 steps=0 kind=- approved=no" {
		t.Fatalf("summary wrong: %d %q", code, out)
	}
	code, payload := h.runJSON(t, "status")
	if code != 0 || payload["title"] != "demo task" {
		t.Fatalf("status json wrong: %d %v", code, payload)
	}
	if _, hasNext := payload["next"]; hasNext {
		t.Fatal("status must not carry next")
	}
	code, payload = h.runJSON(t, "approve", "plan")
	if code != 0 || payload["plan_approved"] != true {
		t.Fatalf("approve wrong: %d %v", code, payload)
	}
	if _, hasNext := payload["next"]; hasNext {
		t.Fatal("approve must not carry next")
	}
	code, payload = h.runJSON(t, "build", "start", "--branch", "feat/demo", "--steps", "2", "--step-kinds", "build,user-review")
	if code != 0 || len(payload["steps"].([]any)) != 2 {
		t.Fatalf("build start wrong: %d %v", code, payload)
	}
	if !strings.Contains(payload["next"].(string), "implement step 1, leave it uncommitted") {
		t.Fatalf("build start next wrong: %v", payload["next"])
	}
	code, payload = h.runJSON(t, "build", "advance")
	if code != 0 || payload["cursor"].(float64) != 1 {
		t.Fatalf("advance wrong: %d %v", code, payload)
	}
	if !strings.Contains(payload["next"].(string), "uncommitted changes") {
		t.Fatalf("advance next wrong: %v", payload["next"])
	}
	code, out, errOut = h.run("done")
	if code != 1 || out != "" || !strings.Contains(errOut, "open") {
		t.Fatalf("done with open steps should refuse; code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestJSONErrorEnvelopes(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, payload := h.runJSON(t, "no-such-verb")
	if code != 2 {
		t.Fatalf("unknown verb exit = %d", code)
	}
	errObj := payload["error"].(map[string]any)
	if errObj["name"] != "UsageError" || errObj["message"] != "invalid arguments" {
		t.Fatalf("parse envelope wrong: %v", errObj)
	}
	code, payload = h.runJSON(t, "build", "advance")
	if code != 3 || payload["error"].(map[string]any)["name"] != "NoTask" {
		t.Fatalf("no-task envelope wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "init", "--here", "--title", "demo")
	if code != 0 || payload["schema"].(float64) != 1 {
		t.Fatalf("init json wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "init", "--here", "--title", "again")
	if code != 1 {
		t.Fatalf("second init exit = %d", code)
	}
	if errObj := payload["error"].(map[string]any); errObj["exit_code"].(float64) != 1 || errObj["name"] != "WeError" {
		t.Fatalf("blocked envelope wrong: %v", errObj)
	}
	code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "abc")
	if code != 2 || payload["error"].(map[string]any)["exit_code"].(float64) != 2 {
		t.Fatalf("bad int envelope wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "1")
	if code != 1 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "approved") {
		t.Fatalf("unapproved start wrong: %d %v", code, payload)
	}
}

func TestTextUsageSuggestion(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, _, errOut := h.run("statsu")
	if code != 2 || !strings.Contains(strings.ToLower(errOut), "did you mean") || !strings.Contains(errOut, "status") {
		t.Fatalf("verb suggestion missing: code=%d stderr=%q", code, errOut)
	}
	code, _, errOut = h.run("build", "start", "--branch", "b", "--steps", "1", "--fences", "x")
	if code != 2 {
		t.Fatalf("unknown flag exit = %d", code)
	}
	if !strings.Contains(errOut, "unknown flag") {
		t.Fatalf("unknown flag message: %q", errOut)
	}
}

func TestReviewResultOutAndTruncation(t *testing.T) {
	root := t.TempDir()
	payload := map[string]any{
		"confirmed": []any{map[string]any{
			"severity": "blocking", "dimension": "correctness", "file": "a.py", "line": 3,
			"claim": strings.Repeat("x", 20000), "evidence": "e", "suggestedFix": "f",
		}},
		"unresolved": []any{},
		"rejected":   []any{},
		"dropped":    []any{},
		"reviewers":  []any{map[string]any{"label": "core", "verdict": "FINDINGS"}},
		"gaps":       []any{},
	}
	raw, _ := json.Marshal(map[string]any{"summary": "ok", "result": payload})
	envelopePath := filepath.Join(root, "workflow-output.json")
	if err := os.WriteFile(envelopePath, raw, 0644); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, root)
	code, out, errOut := h.run("review", "result", envelopePath)
	if code != 0 || errOut != "" {
		t.Fatalf("review failed: code=%d stderr=%q", code, errOut)
	}
	if !strings.HasPrefix(out, "next: ") || !strings.Contains(out, "truncated") {
		t.Fatalf("bounded output wrong: %q", out[:min(len(out), 120)])
	}
	code, full, _ := h.run("review", "result", envelopePath, "--full")
	if code != 0 || strings.Contains(full, "truncated") {
		t.Fatalf("full output wrong: code=%d", code)
	}
	outPath := filepath.Join(root, "result.json")
	code, out, _ = h.run("review", "result", envelopePath, "--out", outPath, "--full")
	if code != 0 || !strings.Contains(out, "result written:") {
		t.Fatalf("--out text wrong: %d %q", code, out)
	}
	written, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var writtenPayload map[string]any
	if err := json.Unmarshal(written, &writtenPayload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(writtenPayload["next"].(string), "disposition") {
		t.Fatalf("--out payload missing next: %v", writtenPayload["next"])
	}
	var stdinBuf bytes.Buffer
	_ = json.NewEncoder(&stdinBuf).Encode(map[string]any{"result": payload})
	h.app.In = io.Reader(&stdinBuf)
	h.out.Reset()
	h.err.Reset()
	code = h.app.Run([]string{"review", "result", "-", "--json"})
	if code != 0 {
		t.Fatalf("stdin review failed: %d %q", code, h.err.String())
	}
	var stdinPayload map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &stdinPayload); err != nil {
		t.Fatal(err)
	}
	if stdinPayload["confirmed"].([]any)[0].(map[string]any)["id"] != "F1" {
		t.Fatalf("stdin numbering wrong: %v", stdinPayload["confirmed"])
	}
}

func TestStatuslineLifecycleInRepo(t *testing.T) {
	root := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v %s", err, out)
	}
	h := newHarness(t, root)
	code, payload := h.runJSON(t, "statusline", "--status")
	if code != 0 || payload["status"] != "not configured" {
		t.Fatalf("initial status wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--install")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("install wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--status")
	if code != 0 || payload["status"] != "configured" || payload["marker"] != "present" {
		t.Fatalf("installed status wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("render json wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--uninstall")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("uninstall wrong: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--status")
	if code != 0 || payload["status"] != "not configured" {
		t.Fatalf("post-uninstall status wrong: %d %v", code, payload)
	}
}

func TestActivitySessionBound(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	h.env["CLAUDE_CODE_SESSION_ID"] = "sess-1"
	if code, payload := h.runJSON(t, "init", "--here", "--title", "demo"); code != 0 || payload["session_id"] != "sess-1" {
		t.Fatalf("init session binding wrong: %d %v", code, payload)
	}
	code, payload := h.runJSON(t, "activity", "start")
	if code != 0 || payload["task"] != nil {
		t.Fatalf("other session must be ignored: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "activity", "start", "--session", "sess-1")
	if code != 0 || payload["active_seconds"] == nil {
		t.Fatalf("own session should record: %d %v", code, payload)
	}
	if _, ok := payload["active_seconds"].(float64); !ok {
		t.Fatalf("active_seconds not a number: %v", payload)
	}
}
