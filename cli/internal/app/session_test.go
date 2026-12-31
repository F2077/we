package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/F2077/we/cli/internal/task"
)

func TestInitSessionBinding(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	h.env["CLAUDE_CODE_SESSION_ID"] = "session-a"
	if code, _ := h.runJSON(t, "init", "--here", "--title", "demo task"); code != 0 {
		t.Fatalf("init failed: %d", code)
	}
	st, err := task.LoadState(root)
	if err != nil {
		t.Fatal(err)
	}
	if st.SessionID != "session-a" {
		t.Fatalf("session_id = %q", st.SessionID)
	}

	root2 := t.TempDir()
	h2 := newHarness(t, root2)
	if code, _ := h2.runJSON(t, "init", "--here", "--title", "demo task"); code != 0 {
		t.Fatalf("unbound init failed: %d", code)
	}
	st2, err := task.LoadState(root2)
	if err != nil {
		t.Fatal(err)
	}
	if st2.SessionID != "" {
		t.Fatalf("init without session bound %q", st2.SessionID)
	}
}

func TestInitClearsStalePlanExitAllow(t *testing.T) {
	root := t.TempDir()
	task.AllowPlanExit(root, "old-session", "old-task", "OLD.md")
	h := newHarness(t, root)
	if code, _ := h.runJSON(t, "init", "--here", "--title", "demo task"); code != 0 {
		t.Fatalf("init failed: %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, ".we", "plan-exit-allow")); !os.IsNotExist(err) {
		t.Fatalf("stale plan-exit allow survived init: %v", err)
	}
}

func TestDropOutsidePlanWritesNoAllow(t *testing.T) {
	root := t.TempDir()
	initGit(t, root)
	h := newHarness(t, root)
	h.env["CLAUDE_CODE_SESSION_ID"] = "session-a"
	setupApproved(t, h, root)
	if code, _ := h.runJSON(t, "build", "start", "--branch", "main", "--steps", "1"); code != 0 {
		t.Fatalf("build start failed: %d", code)
	}
	if code, _ := h.runJSON(t, "drop", "--reason", "stopped"); code != 0 {
		t.Fatalf("drop failed: %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, ".we", "plan-exit-allow")); !os.IsNotExist(err) {
		t.Fatalf("build-phase drop wrote a plan-exit allow: %v", err)
	}
}
