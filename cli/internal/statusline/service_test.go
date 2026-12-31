package statusline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	shellescape "al.essio.dev/pkg/shellescape"

	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/task"
)

type fakeGit struct {
	git.Runner
	inRepo bool
	main   string
	branch string
	linked bool
}

func (f *fakeGit) InRepo(string) bool { return f.inRepo }
func (f *fakeGit) MainWorktree(root string) string {
	if f.main != "" {
		return f.main
	}
	return root
}
func (f *fakeGit) TopLevel(root string) string  { return root }
func (f *fakeGit) Branch(string) string         { return f.branch }
func (f *fakeGit) IsLinkedWorktree(string) bool { return f.linked }

func fakeSh(snippet string, args ...string) (string, bool) {
	switch snippet {
	case markerKeySh:
		return "key1", true
	case pwdPSh:
		if len(args) > 0 {
			return args[0], true
		}
	}
	return "", false
}

func newTestService(root string, env map[string]string, g git.Runner) *Service {
	envFn := func(k string) string { return env[k] }
	nowFn := func() time.Time { return time.Unix(1700000000, 0) }
	cfg := config.New(g, envFn, nowFn)
	svc := New(g, cfg, envFn, nowFn, "/plugin/root")
	svc.RunSh = fakeSh
	svc.Getwd = func() (string, error) { return root, nil }
	return svc
}

func writeJSON(t *testing.T, path string, v any) {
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

func readJSON(t *testing.T, path string) map[string]any {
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

func TestStateTransitions(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}
	svc := newTestService(root, env, &fakeGit{})
	if got := svc.State(root); got != "not configured" {
		t.Fatalf("fresh state = %q", got)
	}
	wrapper := filepath.Join(root, ".claude", "we-statusline.sh")
	writeJSON(t, config.ProjectSettingsPath(root), map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "sh " + shellescape.Quote(filepath.ToSlash(wrapper))},
	})
	// Wrapper file missing: an installed command that runs nothing is not configured.
	if got := svc.State(root); got != "not configured" {
		t.Fatalf("missing wrapper state = %q", got)
	}
	if err := os.MkdirAll(filepath.Dir(wrapper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if got := svc.State(root); got != "configured" {
		t.Fatalf("configured state = %q", got)
	}
	// A relative wrapper path resolves against the project root.
	writeJSON(t, config.ProjectSettingsPath(root), map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "sh .claude/we-statusline.sh"},
	})
	if got := svc.State(root); got != "configured" {
		t.Fatalf("relative wrapper state = %q", got)
	}
	// Foreign command at project precedence shadows a we install lower down.
	writeJSON(t, config.ProjectSettingsPath(root), map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "echo foreign"},
	})
	if got := svc.State(root); got != "not configured" {
		t.Fatalf("foreign only state = %q", got)
	}
	writeJSON(t, filepath.Join(root, ".claude", "settings.json"), map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "sh " + shellescape.Quote(filepath.ToSlash(wrapper))},
	})
	lines, data := svc.Status(root)
	if lines[0] != "shadowed" || data["status"] != "shadowed" {
		t.Fatalf("shadowed state = %q %v", lines[0], data)
	}
}

func TestMarkerState(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(root, "cfg")
	env := map[string]string{"CLAUDE_CONFIG_DIR": cfgDir}
	svc := newTestService(root, env, &fakeGit{})

	marker := filepath.Join(cfgDir, "we", "plugin-root", "key1")
	absent := svc.MarkerState(root)
	if absent["marker"] != "absent" || absent["active_root"] != "/plugin/root" {
		t.Fatalf("absent marker = %v", absent)
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marker, []byte("/plugin/root\n"), 0644); err != nil {
		t.Fatal(err)
	}
	present := svc.MarkerState(root)
	if present["marker"] != "present" || present["stale"] != false || present["resolved_root"] != "/plugin/root" {
		t.Fatalf("present marker = %v", present)
	}
	if err := os.WriteFile(marker, []byte("/old/root\n"), 0644); err != nil {
		t.Fatal(err)
	}
	stale := svc.MarkerState(root)
	if stale["marker"] != "present" || stale["stale"] != true || stale["resolved_root"] != "/old/root" {
		t.Fatalf("stale marker = %v", stale)
	}
	if err := os.WriteFile(marker, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if unknown := svc.MarkerState(root); unknown["marker"] != "unknown" {
		t.Fatalf("empty marker = %v", unknown)
	}
	svc.RunSh = func(string, ...string) (string, bool) { return "", false }
	if unknown := svc.MarkerState(root); unknown["marker"] != "unknown" {
		t.Fatalf("sh failure marker = %v", unknown)
	}
}

func TestStatusStaleLines(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(root, "cfg")
	svc := newTestService(root, map[string]string{"CLAUDE_CONFIG_DIR": cfgDir}, &fakeGit{})
	lines, data := svc.Status(root)
	if lines[0] != "not configured" || data["marker"] != "absent" {
		t.Fatalf("fresh status = %v %v", lines, data)
	}
	marker := filepath.Join(cfgDir, "we", "plugin-root", "key1")
	if err := os.MkdirAll(filepath.Dir(marker), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(marker, []byte("/old/root\n"), 0644); err != nil {
		t.Fatal(err)
	}
	lines, data = svc.Status(root)
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "stale: the status line marker points at /old/root, the active plugin is /plugin/root") ||
		!strings.Contains(text, "hint: we statusline --install refreshes the marker") {
		t.Fatalf("stale lines = %q", text)
	}
	if data["stale"] != true {
		t.Fatalf("stale data = %v", data)
	}
}

func TestInstallPreservesUninstallRestores(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, ".claude-config")}
	svc := newTestService(root, env, &fakeGit{inRepo: true})
	shared := filepath.Join(root, ".claude", "settings.json")
	writeJSON(t, shared, map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "shared cmd"},
	})
	target := config.ProjectSettingsPath(root)
	writeJSON(t, target, map[string]any{
		"keep":       true,
		"statusLine": map[string]any{"type": "command", "command": "echo hi", "padding": 1.0},
	})
	lines, code, err := svc.Install(root, false)
	if err != nil || code != 0 {
		t.Fatalf("install: code=%d err=%v", code, err)
	}
	text := strings.Join(lines, "\n")
	for _, want := range []string{"backup:", "configured statusLine: sh ", "scope: project", "preserved existing statusLine through wrapper", "kept an existing statusLine through the same wrapper"} {
		if !strings.Contains(text, want) {
			t.Fatalf("install lines missing %q:\n%s", want, text)
		}
	}
	data := readJSON(t, target)
	if data["keep"] != true {
		t.Fatalf("other setting lost: %v", data)
	}
	status := data["statusLine"].(map[string]any)
	if status["type"] != "command" || !strings.HasPrefix(status["command"].(string), "sh ") ||
		!strings.Contains(status["command"].(string), "we-statusline.sh") || status["padding"].(float64) != 1 {
		t.Fatalf("statusLine wrong: %v", status)
	}
	wrapper, meta := config.StatuslineFiles(target)
	body, err := os.ReadFile(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	wrapperText := string(body)
	if !strings.Contains(wrapperText, "sh -c 'shared cmd'") || !strings.Contains(wrapperText, "sh -c 'echo hi'") ||
		strings.Index(wrapperText, "sh -c 'shared cmd'") > strings.Index(wrapperText, "sh -c 'echo hi'") {
		t.Fatalf("wrapper body wrong:\n%s", wrapperText)
	}
	metaData := readJSON(t, meta)
	if metaData["shadowed"] != "shared cmd" {
		t.Fatalf("meta shadowed wrong: %v", metaData)
	}
	if metaData["statusLine"].(map[string]any)["command"] != "echo hi" {
		t.Fatalf("meta original wrong: %v", metaData)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", ".gitignore")); err != nil {
		t.Fatalf("gitignore missing: %v", err)
	}
	backups, _ := filepath.Glob(target + ".bak-*")
	if len(backups) != 1 {
		t.Fatalf("backups = %v", backups)
	}

	lines, code, err = svc.Install(root, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "already configured") {
		t.Fatalf("reinstall: code=%d lines=%v err=%v", code, lines, err)
	}
	backups2, _ := filepath.Glob(target + ".bak-*")
	if len(backups2) != len(backups) {
		t.Fatalf("reinstall should not add a backup: %v", backups2)
	}

	lines, code, err = svc.Uninstall(root, false)
	if err != nil || code != 0 {
		t.Fatalf("uninstall: code=%d err=%v", code, err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "restored statusLine and removed wrapper") {
		t.Fatalf("uninstall lines = %v", lines)
	}
	data = readJSON(t, target)
	restored := data["statusLine"].(map[string]any)
	if restored["command"] != "echo hi" || restored["type"] != "command" || restored["padding"].(float64) != 1 {
		t.Fatalf("restored statusLine wrong: %v", restored)
	}
	if _, err := os.Stat(wrapper); err == nil {
		t.Fatal("wrapper not removed")
	}
	if _, err := os.Stat(meta); err == nil {
		t.Fatal("meta not removed")
	}
	if svc.State(root) != "not configured" {
		t.Fatalf("post-uninstall state = %q", svc.State(root))
	}
}

func TestInstallWithoutExistingAndUserScope(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(t.TempDir(), "cfg")
	env := map[string]string{"CLAUDE_CONFIG_DIR": cfgDir}
	svc := newTestService(root, env, &fakeGit{inRepo: true})
	lines, code, err := svc.Install(root, false)
	if err != nil || code != 0 || strings.Contains(strings.Join(lines, "\n"), "preserved") {
		t.Fatalf("plain install: code=%d lines=%v err=%v", code, lines, err)
	}
	target := config.ProjectSettingsPath(root)
	_, meta := config.StatuslineFiles(target)
	metaData := readJSON(t, meta)
	if v, exists := metaData["statusLine"]; !exists || v != nil {
		t.Fatalf("meta statusLine should be null: %v", metaData)
	}
	if svc.State(root) != "configured" {
		t.Fatalf("state after install = %q", svc.State(root))
	}
	if _, code, err := svc.Uninstall(root, false); err != nil || code != 0 {
		t.Fatalf("uninstall: %v", err)
	}
	data := readJSON(t, target)
	if _, exists := data["statusLine"]; exists {
		t.Fatalf("statusLine should be removed: %v", data)
	}

	// User scope needs no git repository and writes the user settings file.
	svc = newTestService(root, env, &fakeGit{inRepo: false})
	lines, code, err = svc.Install("", true)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "scope: user") {
		t.Fatalf("user install: code=%d lines=%v err=%v", code, lines, err)
	}
	userTarget := filepath.Join(cfgDir, "settings.json")
	if data := readJSON(t, userTarget); data["statusLine"] == nil {
		t.Fatalf("user settings not written: %v", data)
	}
	lines, code, err = svc.Uninstall("", true)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "restored statusLine") {
		t.Fatalf("user uninstall: code=%d lines=%v err=%v", code, lines, err)
	}
	if data := readJSON(t, userTarget); data["statusLine"] != nil {
		t.Fatalf("user statusLine not restored: %v", data)
	}
}

func TestInstallRefusesOutsideRepo(t *testing.T) {
	root := t.TempDir()
	svc := newTestService(root, map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}, &fakeGit{inRepo: false})
	_, _, err := svc.Install(root, false)
	e, ok := err.(*errs.ExitError)
	if !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "needs a git repository") ||
		!strings.Contains(e.Remedy, "--user") {
		t.Fatalf("non-repo install error = %v", err)
	}
}

func TestUninstallWithoutMeta(t *testing.T) {
	root := t.TempDir()
	svc := newTestService(root, map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}, &fakeGit{inRepo: true})
	target := config.ProjectSettingsPath(root)
	wrapper, _ := config.StatuslineFiles(target)

	writeJSON(t, target, map[string]any{"keep": true})
	lines, code, err := svc.Uninstall(root, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "no we statusLine installation recorded") {
		t.Fatalf("unrecorded uninstall: code=%d lines=%v err=%v", code, lines, err)
	}

	writeJSON(t, target, map[string]any{
		"keep":       true,
		"statusLine": map[string]any{"type": "command", "command": "we statusline"},
	})
	if err := os.MkdirAll(filepath.Dir(wrapper), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	lines, code, err = svc.Uninstall(root, false)
	if err != nil || code != 0 || !strings.Contains(strings.Join(lines, "\n"), "no original was recorded") {
		t.Fatalf("unrecorded we uninstall: code=%d lines=%v err=%v", code, lines, err)
	}
	data := readJSON(t, target)
	if _, exists := data["statusLine"]; exists || data["keep"] != true {
		t.Fatalf("settings after unrecorded uninstall: %v", data)
	}
	if _, err := os.Stat(wrapper); err == nil {
		t.Fatal("wrapper should be removed")
	}
}

func TestUninstallMetaInvalid(t *testing.T) {
	root := t.TempDir()
	svc := newTestService(root, map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}, &fakeGit{inRepo: true})
	target := config.ProjectSettingsPath(root)
	writeJSON(t, target, map[string]any{
		"statusLine": map[string]any{"type": "command", "command": "sh " + filepath.Join(root, ".claude", "we-statusline.sh")},
	})
	_, meta := config.StatuslineFiles(target)
	if err := os.WriteFile(meta, []byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	_, _, err := svc.Uninstall(root, false)
	e, ok := err.(*errs.ExitError)
	if !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "cannot read the statusLine meta") {
		t.Fatalf("invalid meta error = %v", err)
	}
}

func TestRenderStatusline(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg"), "NO_COLOR": "1"}
	g := &fakeGit{branch: "main"}
	svc := newTestService(root, env, g)
	if got := svc.Render(nil); got != "we | idle" {
		t.Fatalf("dormant render = %q", got)
	}
	st := task.DefaultState("demo", "", "s1")
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	if got := svc.Render(nil); got != "we | plan · main" {
		t.Fatalf("plan render = %q", got)
	}
	session := "s1"
	if got := svc.Render(&session); got != "we | plan · main" {
		t.Fatalf("own session render = %q", got)
	}
	other := "other"
	if got := svc.Render(&other); got != "we | idle" {
		t.Fatalf("other session render = %q", got)
	}
	empty := ""
	if got := svc.Render(&empty); got != "we | idle" {
		t.Fatalf("unbound payload session render = %q", got)
	}

	st.Phase = "build"
	st.Steps = []task.Step{task.StepRecord("1", "build"), task.StepRecord("2", "user-review")}
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	if got := svc.Render(nil); got != "we | build 1/2 ● · main" {
		t.Fatalf("build step1 render = %q", got)
	}
	st.Cursor = 1
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	if got := svc.Render(nil); got != "we | build 2/2 ◇ · main" {
		t.Fatalf("user-review render = %q", got)
	}
	st.Cursor = 2
	if err := task.SaveState(root, st); err != nil {
		t.Fatal(err)
	}
	if got := svc.Render(nil); got != "we | build 2/2 ✓ · main" {
		t.Fatalf("done render = %q", got)
	}
	g.linked = true
	if got := svc.Render(nil); !strings.Contains(got, "⧉") {
		t.Fatalf("linked worktree mark missing: %q", got)
	}
	delete(env, "NO_COLOR")
	if got := svc.Render(nil); !strings.Contains(got, "\x1b[") {
		t.Fatalf("colour escapes missing: %q", got)
	}
}

func TestWritePluginMarker(t *testing.T) {
	root := t.TempDir()
	cfgDir := filepath.Join(root, "cfg")
	env := map[string]string{"CLAUDE_CONFIG_DIR": cfgDir}
	svc := newTestService(root, env, &fakeGit{})
	svc.WritePluginMarker(root)
	marker := filepath.Join(cfgDir, "we", "plugin-root", "key1")
	data, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "/plugin/root\n" {
		t.Fatalf("marker content = %q", data)
	}
}

func BenchmarkRenderPlan(b *testing.B) {
	root := b.TempDir()
	if err := task.SaveState(root, task.DefaultState("demo", "", "")); err != nil {
		b.Fatal(err)
	}
	svc := newTestService(root, map[string]string{"NO_COLOR": "1"}, &fakeGit{branch: "main"})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		svc.Render(nil)
	}
}

func BenchmarkWrapperBody(b *testing.B) {
	for i := 0; i < b.N; i++ {
		wrapperBody("echo hi", "other cmd")
	}
}

func BenchmarkTruncateCols(b *testing.B) {
	text := "feature/一个非常长的中文分支名称-with-english-suffix"
	for i := 0; i < b.N; i++ {
		truncateCols(text, branchColumns)
	}
}

func BenchmarkStateConfigured(b *testing.B) {
	root := b.TempDir()
	env := map[string]string{"CLAUDE_CONFIG_DIR": filepath.Join(root, "cfg")}
	svc := newTestService(root, env, &fakeGit{inRepo: true})
	if _, _, err := svc.Install(root, false); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := svc.State(root); got != "configured" {
			b.Fatal(got)
		}
	}
}
