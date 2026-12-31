package integrations

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/git"
)

type fakeGit struct {
	git.Runner
	inRepo bool
	main   string
}

func (f *fakeGit) InRepo(string) bool { return f.inRepo }
func (f *fakeGit) MainWorktree(root string) string {
	if f.main != "" {
		return f.main
	}
	return root
}

func newSvc(g git.Runner, env map[string]string) *Service {
	cfg := config.New(g, func(k string) string { return env[k] }, func() time.Time { return time.Unix(1700000000, 0) })
	return New(g, cfg, func(k string) string { return env[k] })
}

func writeJSONFile(t *testing.T, path string, v any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func readJSONFile(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestTasklistScopeAndLine(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}
	svc := newSvc(&fakeGit{inRepo: false}, env)
	if got := svc.TasklistLine(root); got != "off; we tasklist --install turns it on" {
		t.Fatalf("default line = %q", got)
	}
	env[TaskToolsEnv] = "1"
	if got := svc.TasklistLine(root); got != "on (environment)" {
		t.Fatalf("env line = %q", got)
	}
	delete(env, TaskToolsEnv)
	writeJSONFile(t, filepath.Join(root, "cfg", "settings.json"), map[string]any{
		"env": map[string]any{TaskToolsEnv: "1"},
	})
	if got := svc.TasklistLine(root); got != "on (user settings)" {
		t.Fatalf("user line = %q", got)
	}
	writeJSONFile(t, config.ProjectSettingsPath(root), map[string]any{
		"env": map[string]any{TaskToolsEnv: 1.0},
	})
	if got := svc.TasklistLine(root); got != "on (project settings)" {
		t.Fatalf("project line = %q", got)
	}
}

func TestSetTasklistProject(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{inRepo: true}, map[string]string{})
	target := config.ProjectSettingsPath(root)
	writeJSONFile(t, target, map[string]any{"keep": true, "env": map[string]any{"OTHER": "x"}})
	lines, code, err := svc.SetTasklist(root, false)
	if err != nil || code != 0 {
		t.Fatalf("set tasklist: code=%d err=%v", code, err)
	}
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "backup:") || !strings.Contains(text, "tasklist: on (") || !strings.Contains(text, "restart the session") {
		t.Fatalf("lines = %q", text)
	}
	data := readJSONFile(t, target)
	if data["keep"] != true {
		t.Fatalf("other settings lost: %v", data)
	}
	envMap := data["env"].(map[string]any)
	if envMap[TaskToolsEnv] != "1" || envMap["OTHER"] != "x" {
		t.Fatalf("env wrong: %v", envMap)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", ".gitignore")); err != nil {
		t.Fatalf(".claude/.gitignore missing: %v", err)
	}
	lines, code, err = svc.SetTasklist(root, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "already on") {
		t.Fatalf("second set: code=%d lines=%v err=%v", code, lines, err)
	}
}

func TestSetTasklistLinkedWorktreeRefused(t *testing.T) {
	root := t.TempDir()
	main := t.TempDir()
	svc := newSvc(&fakeGit{inRepo: true, main: main}, nil)
	_, _, err := svc.SetTasklist(root, false)
	e, ok := err.(*errs.ExitError)
	if !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "linked worktree") ||
		!strings.Contains(e.Remedy, filepath.ToSlash(main)) {
		t.Fatalf("linked worktree error = %v", err)
	}
}

func TestSetTasklistUser(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(t.TempDir(), "cfg")
	svc := newSvc(&fakeGit{inRepo: false}, map[string]string{"CLAUDE_CONFIG_DIR": cfgDir})
	lines, code, err := svc.SetTasklist("", true)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "tasklist: on (") {
		t.Fatalf("user set: code=%d lines=%v err=%v", code, lines, err)
	}
	data := readJSONFile(t, filepath.Join(cfgDir, "settings.json"))
	if data["env"].(map[string]any)[TaskToolsEnv] != "1" {
		t.Fatalf("user settings missing env: %v", data)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude")); err == nil {
		t.Fatal("user install must not touch project .claude")
	}
}

func TestGroupLinesDetectionAndPresence(t *testing.T) {
	root := t.TempDir()
	for _, marker := range []string{"go.mod", "Cargo.toml", "package.json", "pyproject.toml"} {
		if err := os.WriteFile(filepath.Join(root, marker), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}
	svc := newSvc(&fakeGit{inRepo: false}, env)
	lines, data := svc.GroupLines(root)
	if lines[0] != "detected: we, go, rust, node, python" {
		t.Fatalf("detected line = %q", lines[0])
	}
	if len(data) != 5 {
		t.Fatalf("data groups = %d", len(data))
	}
	we := data["we"].(map[string]any)
	rules := we["rules"].([]string)
	if len(rules) != 1 || rules[0] != "Bash(we *)" {
		t.Fatalf("we rules = %v", rules)
	}
	if len(we["missing"].([]string)) != 1 {
		t.Fatalf("all rules should be missing initially: %v", we)
	}
	writeJSONFile(t, filepath.Join(root, ".claude", "settings.json"), map[string]any{
		"permissions": map[string]any{"allow": []any{"Bash(go test *)"}},
	})
	writeJSONFile(t, filepath.Join(root, "cfg", "settings.json"), map[string]any{
		"permissions": map[string]any{"allow": []any{"Bash(we *)"}},
	})
	_, data = svc.GroupLines(root)
	goMissing := data["go"].(map[string]any)["missing"].([]string)
	for _, rule := range goMissing {
		if rule == "Bash(go test *)" {
			t.Fatalf("present go rule still listed missing: %v", goMissing)
		}
	}
	if len(goMissing) != 2 {
		t.Fatalf("go missing = %v", goMissing)
	}
	weMissing := data["we"].(map[string]any)["missing"].([]string)
	if len(weMissing) != 0 {
		t.Fatalf("we missing = %v", weMissing)
	}
}

func TestInstallAllowProjectAndAll(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{inRepo: true}, map[string]string{})
	target := config.ProjectSettingsPath(root)
	writeJSONFile(t, target, map[string]any{
		"permissions": map[string]any{"allow": []any{"Existing"}},
		"keep":        1.0,
	})
	lines, code, err := svc.InstallAllow(root, false, []string{"we"}, false)
	if err != nil || code != 0 {
		t.Fatalf("install allow: code=%d err=%v", code, err)
	}
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "backup:") || !strings.Contains(text, "added 1 rule(s)") {
		t.Fatalf("lines = %q", text)
	}
	data := readJSONFile(t, target)
	if data["keep"].(float64) != 1 {
		t.Fatalf("other settings lost: %v", data)
	}
	allow := data["permissions"].(map[string]any)["allow"].([]any)
	if len(allow) != 2 || allow[0] != "Existing" || allow[1] != "Bash(we *)" {
		t.Fatalf("allow list = %v", allow)
	}
	lines, code, err = svc.InstallAllow(root, false, []string{"we"}, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "already configured") {
		t.Fatalf("second install: code=%d lines=%v err=%v", code, lines, err)
	}
	// --all picks up detected marker files as well as the always-on we group.
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x"), 0644); err != nil {
		t.Fatal(err)
	}
	lines, code, err = svc.InstallAllow(root, false, nil, true)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "added 3 rule(s)") {
		t.Fatalf("install all: code=%d lines=%v err=%v", code, lines, err)
	}
	data = readJSONFile(t, target)
	allow = data["permissions"].(map[string]any)["allow"].([]any)
	if len(allow) != 5 {
		t.Fatalf("allow after --all = %v", allow)
	}
}

func TestInstallAllowErrors(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{inRepo: false}, map[string]string{})
	_, _, err := svc.InstallAllow(root, false, []string{"we"}, false)
	if e, ok := err.(*errs.ExitError); !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "needs a git repository") {
		t.Fatalf("non-repo error = %v", err)
	}
	svc = newSvc(&fakeGit{inRepo: true}, map[string]string{})
	_, _, err = svc.InstallAllow(root, false, []string{"nope", "bad"}, false)
	if e, ok := err.(*errs.ExitError); !ok || e.Code != errs.ExitUsage || !strings.Contains(e.Message, "unknown allow group: nope, bad") {
		t.Fatalf("unknown group error = %v", err)
	}
	_, _, err = svc.InstallAllow(root, false, nil, false)
	if e, ok := err.(*errs.ExitError); !ok || e.Code != errs.ExitUsage || !strings.Contains(e.Message, "needs --groups or --all") {
		t.Fatalf("empty groups error = %v", err)
	}
	writeJSONFile(t, config.ProjectSettingsPath(root), map[string]any{
		"permissions": map[string]any{"allow": "not-a-list"},
	})
	_, _, err = svc.InstallAllow(root, false, []string{"we"}, false)
	if e, ok := err.(*errs.ExitError); !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "is not a list") {
		t.Fatalf("bad allow list error = %v", err)
	}
}

func TestInstallAllowUser(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(t.TempDir(), "cfg")
	svc := newSvc(&fakeGit{inRepo: false}, map[string]string{"CLAUDE_CONFIG_DIR": cfgDir})
	lines, code, err := svc.InstallAllow(root, true, []string{"go"}, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "added 3 rule(s)") {
		t.Fatalf("user install: code=%d lines=%v err=%v", code, lines, err)
	}
	data := readJSONFile(t, filepath.Join(cfgDir, "settings.json"))
	if len(data["permissions"].(map[string]any)["allow"].([]any)) != 3 {
		t.Fatalf("user allow wrong: %v", data)
	}
	if _, err := os.Stat(config.ProjectSettingsPath(root)); err == nil {
		t.Fatal("user install must not create project settings")
	}
}
