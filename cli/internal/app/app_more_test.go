package app

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func initGit(t *testing.T, root string) {
	t.Helper()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.email", "t@example.test"},
		{"config", "user.name", "tester"},
	} {
		cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

func gitRun(t *testing.T, root string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestHelpVersionBare(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, out, _ := h.run("--version")
	if code != 0 || out != "we 0.1.0\n" {
		t.Fatalf("--version: code=%d out=%q", code, out)
	}
	code, out, _ = h.run("--help")
	if code != 0 || !strings.Contains(out, "Available Commands:") || !strings.Contains(out, "init") {
		t.Fatalf("--help: code=%d out=%q", code, out)
	}
	code, _, errOut := h.run()
	if code != 2 || !strings.Contains(errOut, "required: command") {
		t.Fatalf("bare: code=%d stderr=%q", code, errOut)
	}
	code, _, errOut = h.run("build")
	if code != 2 || !strings.Contains(errOut, "build_command") {
		t.Fatalf("build bare: code=%d stderr=%q", code, errOut)
	}
	code, _, errOut = h.run("review")
	if code != 2 || !strings.Contains(errOut, "review_command") {
		t.Fatalf("review bare: code=%d stderr=%q", code, errOut)
	}
	code, _, _ = h.run("help")
	if code != 2 {
		t.Fatalf("help subcommand: code=%d", code)
	}
	code, _, errOut = h.run("--full", "status")
	if code != 2 || !strings.Contains(errOut, "unknown flag: --full") {
		t.Fatalf("root --full: code=%d stderr=%q", code, errOut)
	}
}

func TestGlobalJSONBeforeVerb(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, out, _ := h.run("--json", "status")
	if code != 0 {
		t.Fatalf("status exit = %d", code)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatal(err)
	}
	if v, exists := payload["task"]; !exists || v != nil {
		t.Fatalf("status payload = %v", payload)
	}
	code, payload2 := h.runJSON(t, "--json", "no-such-verb")
	if code != 2 || payload2["error"].(map[string]any)["name"] != "UsageError" {
		t.Fatalf("json-before-verb error envelope wrong: %d %v", code, payload2)
	}
}

func TestInitValidation(t *testing.T) {
	t.Run("title checks", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{"init", "--here", "--title", ""}, "needs a task title"},
			{[]string{"init", "--here", "--title", "中文标题"}, "must be English"},
			{[]string{"init", "--here", "--title", strings.Repeat("a", 101)}, "exceeds 100 characters"},
			{[]string{"init", "--here", "--title", "x", "--intent", "a", "--intent-file", "b"}, "not allowed with"},
		} {
			code, _, errOut := h.run(tc.args...)
			if code != 2 || !strings.Contains(errOut, tc.want) {
				t.Fatalf("%v: code=%d stderr=%q want %q", tc.args, code, errOut, tc.want)
			}
		}
		code, payload := h.runJSON(t, "init", "--here", "hello", "world")
		if code != 0 || payload["title"] != "hello world" {
			t.Fatalf("words title: %d %v", code, payload)
		}
	})
	t.Run("intent files", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		code, _, errOut := h.run("init", "--here", "--title", "demo", "--intent-file", filepath.Join(root, "missing.txt"))
		if code != 2 || !strings.Contains(errOut, "cannot read the intent file") {
			t.Fatalf("missing intent file: code=%d stderr=%q", code, errOut)
		}
		big := filepath.Join(root, "big.txt")
		if err := os.WriteFile(big, []byte(strings.Repeat("x", 64*1024+1)), 0644); err != nil {
			t.Fatal(err)
		}
		code, _, errOut = h.run("init", "--here", "--title", "demo", "--intent-file", big)
		if code != 2 || !strings.Contains(errOut, "exceeds 64 KiB") {
			t.Fatalf("big intent file: code=%d stderr=%q", code, errOut)
		}
		badUTF := filepath.Join(root, "bad.txt")
		if err := os.WriteFile(badUTF, []byte{0xff, 0xfe}, 0644); err != nil {
			t.Fatal(err)
		}
		code, _, errOut = h.run("init", "--here", "--title", "demo", "--intent-file", badUTF)
		if code != 2 || !strings.Contains(errOut, "not UTF-8") {
			t.Fatalf("non-utf8 intent file: code=%d stderr=%q", code, errOut)
		}
		good := filepath.Join(root, "intent.txt")
		if err := os.WriteFile(good, []byte("original intent\n"), 0644); err != nil {
			t.Fatal(err)
		}
		code, payload := h.runJSON(t, "init", "--here", "--title", "demo", "--intent-file", good)
		if code != 0 || payload["intent"] != "original intent\n" {
			t.Fatalf("good intent file: code=%d intent=%q", code, payload["intent"])
		}
	})
}

func TestWorktreePreferenceInGitRepo(t *testing.T) {
	root := t.TempDir()
	initGit(t, root)
	h := newHarness(t, root)
	code, _, errOut := h.run("init", "--title", "demo")
	if code != 1 || !strings.Contains(errOut, "worktree question is not settled") {
		t.Fatalf("default ask: code=%d stderr=%q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, ".we", "task.json")); err == nil {
		t.Fatal("refused init must not write state")
	}
	settingsPath := filepath.Join(root, ".claude", "we.local.md")
	writeFile(t, settingsPath, "worktree: always\n")
	code, _, errOut = h.run("init", "--title", "demo")
	if code != 1 || !strings.Contains(errOut, "worktree setting is always") {
		t.Fatalf("always: code=%d stderr=%q", code, errOut)
	}
	writeFile(t, settingsPath, "worktree: never\n")
	if code, _ := h.runJSON(t, "init", "--title", "demo"); code != 0 {
		t.Fatalf("never: exit=%d", code)
	}
	if code, _ := h.runJSON(t, "drop"); code != 0 {
		t.Fatalf("drop failed: %d", code)
	}
	writeFile(t, settingsPath, "worktree: ask\n")
	h.env["WE_WORKTREE"] = "never"
	if code, _ := h.runJSON(t, "init", "--title", "demo"); code != 0 {
		t.Fatalf("env never: exit=%d", code)
	}
	h.runJSON(t, "drop")
	delete(h.env, "WE_WORKTREE")
	if code, _ := h.runJSON(t, "init", "--here", "--title", "demo"); code != 0 {
		t.Fatalf("--here: exit=%d", code)
	}

	main := t.TempDir()
	initGit(t, main)
	writeFile(t, filepath.Join(main, "a.txt"), "x\n")
	gitRun(t, main, "add", "-A")
	gitRun(t, main, "commit", "-q", "-m", "init")
	linked := filepath.Join(t.TempDir(), "wt")
	gitRun(t, main, "worktree", "add", "-q", linked, "-b", "feat")
	hl := newHarness(t, linked)
	if code, payload := hl.runJSON(t, "init", "--title", "demo"); code != 0 || payload["phase"] != "plan" {
		t.Fatalf("linked worktree init: code=%d payload=%v", code, payload)
	}
}

func TestSettingsCommandResolution(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	writeFile(t, filepath.Join(root, ".claude", "we.local.md"),
		"lessons: off\nsimplify_agent: off\nworktree: always\n")
	code, payload := h.runJSON(t, "settings")
	if code != 0 || payload["lessons"] != "off" || payload["simplify_agent"] != "off" || payload["worktree"] != "always" {
		t.Fatalf("settings file not applied: %d %v", code, payload)
	}
	code, out, _ := h.run("settings")
	if code != 0 || out != "lessons: off\nsimplify_agent: off\nworktree: always\n" {
		t.Fatalf("settings text = %q", out)
	}
	h.env["WE_WORKTREE"] = "never"
	h.env["WE_LESSONS"] = "on"
	h.env["WE_SIMPLIFY_AGENT"] = "on"
	code, payload = h.runJSON(t, "settings")
	if code != 0 || payload["lessons"] != "on" || payload["simplify_agent"] != "on" || payload["worktree"] != "never" {
		t.Fatalf("env settings not applied: %d %v", code, payload)
	}
}

func TestPlanFileActivityDropAndDone(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, initPayload := h.runJSON(t, "init", "--here", "--title", "demo")
	if code != 0 {
		t.Fatal("init failed")
	}
	taskID := initPayload["id"].(string)
	code, payload := h.runJSON(t, "plan-file", "PLAN.md")
	if code != 0 || payload["plan_file"] != "PLAN.md" {
		t.Fatalf("plan-file: %d %v", code, payload)
	}
	if _, hasNext := payload["next"]; hasNext {
		t.Fatal("plan-file must not carry next")
	}
	h.advance(10 * time.Second)
	code, payload = h.runJSON(t, "activity", "start")
	if code != 0 || payload["active_seconds"].(float64) != 0 {
		t.Fatalf("activity start: %d %v", code, payload)
	}
	h.advance(10 * time.Second)
	code, payload = h.runJSON(t, "activity", "stop")
	if code != 0 || payload["active_seconds"].(float64) != 10 {
		t.Fatalf("activity stop: %d %v", code, payload)
	}
	h.advance(5 * time.Second)
	code, payload = h.runJSON(t, "activity", "pause")
	if code != 0 || payload["active_seconds"].(float64) != 10 {
		t.Fatalf("activity pause: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "activity", "resume")
	if code != 0 || payload["active_seconds"].(float64) != 10 {
		t.Fatalf("activity resume: %d %v", code, payload)
	}
	h.advance(4 * time.Second)
	h.env["CLAUDE_CODE_SESSION_ID"] = "sess-x"
	code, payload = h.runJSON(t, "drop", "--reason", "stopped")
	if code != 0 || payload["reason"] != "stopped" || payload["task"] != nil {
		t.Fatalf("drop: %d %v", code, payload)
	}
	if payload["active_seconds"].(float64) != 14 {
		t.Fatalf("drop active_seconds = %v", payload["active_seconds"])
	}
	archived := payload["archived"].(string)
	if _, err := os.Stat(archived); err != nil {
		t.Fatalf("archive missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".we", "task.json")); err == nil {
		t.Fatal("task.json should be removed after drop")
	}
	if _, err := os.Stat(filepath.Join(root, ".we", "activity.json")); err == nil {
		t.Fatal("activity.json should be removed after drop")
	}
	markerData, err := os.ReadFile(filepath.Join(root, ".we", "plan-exit-allow"))
	if err != nil {
		t.Fatalf("plan-exit marker missing: %v", err)
	}
	var marker map[string]any
	if err := json.Unmarshal(markerData, &marker); err != nil {
		t.Fatal(err)
	}
	if marker["session_id"] != "sess-x" || marker["task_id"] != taskID || marker["plan_file"] != "PLAN.md" {
		t.Fatalf("plan-exit marker = %v", marker)
	}

	t.Run("drop default reason", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		h.runJSON(t, "init", "--here", "--title", "demo")
		code, payload := h.runJSON(t, "drop")
		if code != 0 || payload["reason"] != "no reason given" {
			t.Fatalf("default drop reason: %d %v", code, payload)
		}
	})

	t.Run("plan-file without task or with bad schema", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		code, payload := h.runJSON(t, "plan-file", "PLAN.md")
		if code != 0 || payload["exit_code"].(float64) != 0 || len(payload) != 1 {
			t.Fatalf("plan-file no task: %d %v", code, payload)
		}
		writeFile(t, filepath.Join(root, ".we", "task.json"), "{bad")
		code, payload = h.runJSON(t, "plan-file", "PLAN.md")
		if code != 0 || payload["exit_code"].(float64) != 0 {
			t.Fatalf("plan-file bad schema: %d %v", code, payload)
		}
	})

	t.Run("done after closed build", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		h.runJSON(t, "init", "--here", "--title", "done task")
		h.runJSON(t, "approve", "plan")
		h.runJSON(t, "build", "start", "--branch", "main", "--steps", "1")
		h.runJSON(t, "build", "advance")
		h.advance(7 * time.Second)
		code, out, errOut := h.run("done")
		if code != 0 || errOut != "" {
			t.Fatalf("done text: code=%d stderr=%q", code, errOut)
		}
		if !strings.HasPrefix(out, "next: report the archive path") || !strings.Contains(out, "task finished; archived:") ||
			!strings.Contains(out, "active_seconds: 7") {
			t.Fatalf("done text = %q", out)
		}
		if _, err := os.Stat(filepath.Join(root, ".we", "task.json")); err == nil {
			t.Fatal("task.json should be removed after done")
		}
	})
}

func TestAllowAndTasklistCommands(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, payload := h.runJSON(t, "tasklist")
	if code != 0 || !strings.HasPrefix(payload["tasklist"].(string), "off;") {
		t.Fatalf("tasklist default: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "allow", "--status")
	if code != 0 || payload["we"] == nil {
		t.Fatalf("allow status: %d %v", code, payload)
	}
	rules := payload["we"].(map[string]any)["rules"].([]any)
	if len(rules) != 1 || rules[0] != "Bash(we *)" {
		t.Fatalf("allow rules = %v", rules)
	}
	code, bare := h.runJSON(t, "allow")
	if code != 0 || bare["we"] == nil {
		t.Fatalf("bare allow: %d %v", code, bare)
	}

	initGit(t, root)
	code, payload = h.runJSON(t, "tasklist", "--install")
	if code != 0 || payload["exit_code"].(float64) != 0 || len(payload) != 1 {
		t.Fatalf("tasklist install: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "tasklist")
	if code != 0 || payload["tasklist"] != "on (project settings)" {
		t.Fatalf("tasklist after install: %d %v", code, payload)
	}
	code, out, _ := h.run("tasklist", "--install")
	if code != 0 || !strings.Contains(out, "already on") {
		t.Fatalf("tasklist reinstate: code=%d out=%q", code, out)
	}
	code, payload = h.runJSON(t, "allow", "--install", "--groups", "we")
	if code != 0 || payload["exit_code"].(float64) != 0 || len(payload) != 1 {
		t.Fatalf("allow install: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "allow", "--status")
	missing := payload["we"].(map[string]any)["missing"].([]any)
	if len(missing) != 0 {
		t.Fatalf("allow rules still missing: %v", missing)
	}
	code, payload = h.runJSON(t, "allow", "--install", "--groups", "nope")
	if code != 2 || payload["error"].(map[string]any)["exit_code"].(float64) != 2 {
		t.Fatalf("allow unknown group: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "allow", "--install")
	if code != 2 {
		t.Fatalf("allow install without groups: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "allow", "--install", "--all")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("allow install all: %d %v", code, payload)
	}

	t.Run("user tasklist", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		code, payload := h.runJSON(t, "tasklist", "--install", "--user")
		if code != 0 || payload["exit_code"].(float64) != 0 {
			t.Fatalf("user tasklist install: %d %v", code, payload)
		}
		code, payload = h.runJSON(t, "tasklist")
		if code != 0 || payload["tasklist"] != "on (user settings)" {
			t.Fatalf("user tasklist query: %d %v", code, payload)
		}
	})
}

func TestStatuslineRenderAndUserScope(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	h.env["NO_COLOR"] = "1"
	h.runJSON(t, "init", "--here", "--title", "demo")
	code, out, _ := h.run("statusline")
	if code != 0 || out != "we | plan · -\n" {
		t.Fatalf("statusline render: code=%d out=%q", code, out)
	}
	code, payload := h.runJSON(t, "statusline")
	if code != 0 || payload["exit_code"].(float64) != 0 || len(payload) != 1 {
		t.Fatalf("statusline json render: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--install", "--user")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("statusline user install: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--status")
	if code != 0 || payload["status"] != "configured" {
		t.Fatalf("statusline after user install: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--uninstall", "--user")
	if code != 0 || payload["exit_code"].(float64) != 0 {
		t.Fatalf("statusline user uninstall: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "statusline", "--status")
	if code != 0 || payload["status"] != "not configured" {
		t.Fatalf("statusline after uninstall: %d %v", code, payload)
	}

	t.Run("payload session filtering", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		h.env["NO_COLOR"] = "1"
		h.env["CLAUDE_CODE_SESSION_ID"] = "s1"
		h.runJSON(t, "init", "--here", "--title", "demo")
		code, out, _ := h.runWithInput(`{"session_id":"s1"}`, "statusline")
		if code != 0 || out != "we | plan · -\n" {
			t.Fatalf("own session: code=%d out=%q", code, out)
		}
		code, out, _ = h.runWithInput(`{"session_id":"other"}`, "statusline")
		if code != 0 || out != "we | idle\n" {
			t.Fatalf("other session: code=%d out=%q", code, out)
		}
		code, out, _ = h.runWithInput("not json", "statusline")
		if code != 0 || out != "we | plan · -\n" {
			t.Fatalf("bad payload: code=%d out=%q", code, out)
		}
	})
}

func TestReviewResultErrors(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	bad := filepath.Join(root, "bad.json")
	writeFile(t, bad, "not json")
	code, payload := h.runJSON(t, "review", "result", bad)
	if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "is not JSON") {
		t.Fatalf("bad JSON file: %d %v", code, payload)
	}
	missing := filepath.Join(root, "missing-result.json")
	writeFile(t, missing, `{"result": {}}`)
	code, payload = h.runJSON(t, "review", "result", missing)
	if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "carries no we review result") {
		t.Fatalf("missing result: %d %v", code, payload)
	}
	code, _, errOut := h.run("review", "result", missing, "--compact")
	if code != 2 || !strings.Contains(errOut, "--compact needs --json") {
		t.Fatalf("compact without json: code=%d stderr=%q", code, errOut)
	}
	code, payload = h.runJSON(t, "review", "result", missing, "--bucket", "nope")
	if code != 2 || payload["error"].(map[string]any)["exit_code"].(float64) != 2 {
		t.Fatalf("invalid bucket: %d %v", code, payload)
	}

	good := filepath.Join(root, "good.json")
	result := map[string]any{
		"confirmed": []any{map[string]any{"severity": "minor", "dimension": "docs", "file": "a.go",
			"line": 1, "claim": "c", "evidence": "e", "suggestedFix": "s"}},
		"unresolved": []any{}, "rejected": []any{}, "dropped": []any{},
		"reviewers": []any{map[string]any{"label": "core", "verdict": "FINDINGS"}},
		"gaps":      []any{},
	}
	raw, _ := json.Marshal(map[string]any{"result": result})
	writeFile(t, good, string(raw))
	code, payload = h.runJSON(t, "review", "result", good, "--out", filepath.Join(root, "no-such-dir", "out.json"))
	if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "cannot write the result file") {
		t.Fatalf("bad out path: %d %v", code, payload)
	}
	code, out, _ := h.run("review", "result", good, "--out", "")
	if code != 0 || strings.Contains(out, "result written") || !strings.Contains(out, "confirmed: 1") {
		t.Fatalf("empty out path: code=%d out=%q", code, out)
	}
	code, payload = h.runWithInputJSON(t, "nope", "review", "result", "-")
	if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "stdin is not JSON") {
		t.Fatalf("bad stdin: %d %v", code, payload)
	}
}

func (h *harness) runWithInputJSON(t *testing.T, input string, args ...string) (int, map[string]any) {
	t.Helper()
	code, stdout, stderr := h.runWithInput(input, append(args, "--json")...)
	var payload map[string]any
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("%v: invalid JSON (exit %d): %q stderr=%q", args, code, stdout, stderr)
	}
	return code, payload
}

func TestFlagSuggestionAndUnknownFlags(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	code, _, errOut := h.run("build", "start", "--branch", "b", "--steps", "1", "--step-kind", "build")
	if code != 2 || !strings.Contains(errOut, "did you mean: --step-kinds?") {
		t.Fatalf("flag suggestion missing: code=%d stderr=%q", code, errOut)
	}
	code, payload := h.runJSON(t, "build", "start", "--branch", "b", "--steps", "1", "--fences", "u@1")
	if code != 2 || payload["error"].(map[string]any)["name"] != "UsageError" {
		t.Fatalf("unknown flag JSON: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "--json", "no-such-verb")
	if code != 2 || payload["error"].(map[string]any)["message"] != "invalid arguments" {
		t.Fatalf("unknown verb JSON before flag: %d %v", code, payload)
	}
	code, _, errOut = h.run("statsu")
	if code != 2 || !strings.Contains(errOut, "status") {
		t.Fatalf("unknown verb suggestion: code=%d stderr=%q", code, errOut)
	}
}

func TestSchemaErrorsApproveAndBuildStart(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	writeFile(t, filepath.Join(root, ".we", "task.json"), "{bad")
	code, payload := h.runJSON(t, "status")
	if code != 4 || payload["error"].(map[string]any)["name"] != "BadSchema" ||
		payload["error"].(map[string]any)["exit_code"].(float64) != 4 {
		t.Fatalf("bad schema status: %d %v", code, payload)
	}
	code, payload = h.runJSON(t, "activity", "start")
	if code != 0 || payload["task"] != nil {
		t.Fatalf("bad schema activity: %d %v", code, payload)
	}

	t.Run("approve and plan-file in build", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		h.runJSON(t, "init", "--here", "--title", "demo")
		code, payload := h.runJSON(t, "approve", "plan")
		if code != 0 || payload["plan_approved"] != true {
			t.Fatalf("approve: %d %v", code, payload)
		}
		code, out, _ := h.run("approve", "plan")
		if code != 0 || !strings.Contains(out, "plan already approved") {
			t.Fatalf("second approve: %d %q", code, out)
		}
		code, payload = h.runJSON(t, "build", "start", "--branch", "main", "--steps", "1")
		if code != 0 {
			t.Fatalf("build start: %d %v", code, payload)
		}
		code, out, _ = h.run("approve", "plan")
		if code != 0 || !strings.Contains(out, "no plan phase to approve") {
			t.Fatalf("approve in build: %d %q", code, out)
		}
		code, payload = h.runJSON(t, "plan-file", "PLAN2.md")
		if code != 0 || payload["plan_file"] != "PLAN2.md" {
			t.Fatalf("plan-file in build: %d %v", code, payload)
		}
	})

	t.Run("build start flags", func(t *testing.T) {
		root := t.TempDir()
		h := newHarness(t, root)
		code, payload := h.runJSON(t, "build", "start", "--steps", "2")
		if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "--branch") {
			t.Fatalf("missing branch: %d %v", code, payload)
		}
		h.runJSON(t, "init", "--here", "--title", "demo")
		h.runJSON(t, "approve", "plan")
		code, payload = h.runJSON(t, "build", "start", "--branch", "b")
		if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "--steps") {
			t.Fatalf("missing steps: %d %v", code, payload)
		}
		code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "-1")
		if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "at least 1") {
			t.Fatalf("negative steps: %d %v", code, payload)
		}
		code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "2", "--step-kinds", "build")
		if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "does not match") {
			t.Fatalf("kinds mismatch: %d %v", code, payload)
		}
		code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "1", "--step-kinds", "unknown")
		if code != 2 || !strings.Contains(payload["error"].(map[string]any)["message"].(string), "unknown step kind") {
			t.Fatalf("unknown kind: %d %v", code, payload)
		}
		code, payload = h.runJSON(t, "build", "start", "--branch", "b", "--steps", "2", "--step-kinds", "build,user-review")
		if code != 0 || len(payload["steps"].([]any)) != 2 {
			t.Fatalf("valid build start: %d %v", code, payload)
		}
	})
}
