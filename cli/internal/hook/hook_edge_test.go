package hook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/task"
)

func TestSessionStartWindowsEscapedCwd(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	marker := &fakeMarker{}
	svc := New(&fakeGit{root: root}, func() time.Time { return now }, func(string) string { return "" }, func() (string, error) { return root, nil }, marker)
	raw := []byte(`{"cwd":"G:\\work\\repo","session_id":"s1"}`)
	out := svc.Run("session-start", "", raw)
	if out.Stdout != nil || out.Stderr != "" || out.ExitCode != 0 {
		t.Fatalf("dormant windows cwd session-start = %+v", out)
	}
	want := filepath.ToSlash(`G:\work\repo`)
	if len(marker.projects) != 1 || marker.projects[0] != want {
		t.Fatalf("marker projects = %v want [%s]", marker.projects, want)
	}
}

func TestSessionStartThroughSymlink(t *testing.T) {
	root := t.TempDir()
	saveState(t, root, task.DefaultState("demo", "", ""))
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	now := time.Unix(1700000000, 0)
	marker := &fakeMarker{}
	svc := New(&fakeGit{root: root}, func() time.Time { return now }, func(string) string { return "" }, func() (string, error) { return link, nil }, marker)
	out := svc.SessionStart(map[string]any{"cwd": link, "session_id": "s1"})
	text, ok := out.Stdout.(RawText)
	if !ok || !strings.Contains(string(text), "State: task=demo") {
		t.Fatalf("symlinked session-start = %#v", out.Stdout)
	}
	if len(marker.projects) != 1 || marker.projects[0] != filepath.ToSlash(link) {
		t.Fatalf("marker projects = %v want [%s]", marker.projects, filepath.ToSlash(link))
	}
}

func TestNextPromptKeepsOwnerWhenRefusedAndRebindsInBuild(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1700000000, 0)
	svc := newHookSvc(root, &now)
	st := task.DefaultState("demo", "", "owner")
	saveState(t, root, st)
	payload := map[string]any{"cwd": root, "session_id": "other"}

	out := svc.NextPrompt(payload)
	if out.ExitCode != 2 || !strings.Contains(out.Stderr, "not approved") {
		t.Fatalf("refused next-prompt = %+v", out)
	}
	got := loadState(t, root)
	if got.SessionID != "owner" || got.PlanApproved {
		t.Fatalf("refused next-prompt changed state: %+v", got)
	}

	got.PlanApproved = true
	saveState(t, root, got)
	if out := svc.NextPrompt(payload); out.ExitCode != 0 {
		t.Fatalf("approved next-prompt = %+v", out)
	}
	if got := loadState(t, root); got.SessionID != "other" || got.ID != st.ID {
		t.Fatalf("rebound state wrong: %+v", got)
	}

	got = loadState(t, root)
	got.Phase = "build"
	saveState(t, root, got)
	if out := svc.NextPrompt(map[string]any{"cwd": root, "session_id": "third"}); out.ExitCode != 0 {
		t.Fatalf("build next-prompt = %+v", out)
	}
	if got := loadState(t, root); got.SessionID != "third" {
		t.Fatalf("build next-prompt did not rebind: %q", got.SessionID)
	}
}
