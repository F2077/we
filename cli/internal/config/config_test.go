package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	return New(g, func(k string) string { return env[k] }, func() time.Time { return time.Unix(1700000000, 0) })
}

func TestSettingsResolution(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{}
	svc := newSvc(&fakeGit{}, env)
	if !svc.LessonsEnabled(root) || svc.SimplifyAgent(root) != "auto" || svc.WorktreePreference(root) != "ask" {
		t.Fatalf("defaults wrong: lessons=%v simplify=%q worktree=%q",
			svc.LessonsEnabled(root), svc.SimplifyAgent(root), svc.WorktreePreference(root))
	}
	settingsDir := filepath.Join(root, ".claude")
	if err := os.MkdirAll(settingsDir, 0755); err != nil {
		t.Fatal(err)
	}
	content := "lessons: off\nsimplify_agent: on\nworktree: always\n"
	if err := os.WriteFile(filepath.Join(settingsDir, "we.local.md"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if svc.LessonsEnabled(root) || svc.SimplifyAgent(root) != "on" || svc.WorktreePreference(root) != "always" {
		t.Fatalf("file settings not applied")
	}
	env["WE_LESSONS"] = " ON "
	env["WE_SIMPLIFY_AGENT"] = "off"
	env["WE_WORKTREE"] = "bogus"
	if !svc.LessonsEnabled(root) || svc.SimplifyAgent(root) != "off" || svc.WorktreePreference(root) != "ask" {
		t.Fatalf("env precedence/invalid fallback wrong: lessons=%v simplify=%q worktree=%q",
			svc.LessonsEnabled(root), svc.SimplifyAgent(root), svc.WorktreePreference(root))
	}
	if got := ReadSettingsValue(root, "missing"); got != "" {
		t.Fatalf("missing key = %q", got)
	}
}

func TestReadSettingsVariants(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{}, nil)
	path := filepath.Join(root, "settings.json")
	if data, err := svc.ReadSettings(path, false); err != nil || len(data) != 0 {
		t.Fatalf("absent settings: %v %v", data, err)
	}
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if data, err := svc.ReadSettings(path, false); err != nil || len(data) != 0 {
		t.Fatalf("empty settings: %v %v", data, err)
	}
	if err := os.WriteFile(path, []byte("{bad"), 0644); err != nil {
		t.Fatal(err)
	}
	if data, err := svc.ReadSettings(path, true); err != nil || data != nil {
		t.Fatalf("quiet invalid should be nil,nil: %v %v", data, err)
	}
	_, err := svc.ReadSettings(path, false)
	if e, ok := err.(*errs.ExitError); !ok || e.Code != errs.ExitBlocked || !strings.Contains(e.Message, "cannot read") {
		t.Fatalf("invalid settings error wrong: %v", err)
	}
	if err := os.WriteFile(path, []byte("[1,2]"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err = svc.ReadSettings(path, false)
	if e, ok := err.(*errs.ExitError); !ok || !strings.Contains(e.Message, "does not hold a JSON object") {
		t.Fatalf("non-object settings error wrong: %v", err)
	}
	if data, err := svc.ReadSettings(path, true); err != nil || data != nil {
		t.Fatalf("quiet non-object should be nil,nil: %v %v", data, err)
	}
	if err := os.WriteFile(path, []byte(`{"a": 1}`), 0644); err != nil {
		t.Fatal(err)
	}
	if data, err := svc.ReadSettings(path, false); err != nil || data["a"] == nil {
		t.Fatalf("valid settings: %v %v", data, err)
	}
}

func TestSettingsPlacesAndPaths(t *testing.T) {
	root := t.TempDir()
	main := t.TempDir()
	cfgDir := filepath.Join(t.TempDir(), "cfg")
	env := map[string]string{"CLAUDE_CONFIG_DIR": cfgDir}
	svc := newSvc(&fakeGit{main: root}, env)
	places := svc.SettingsPlaces(root)
	if len(places) != 3 || places[0].Path != filepath.Join(root, ".claude", "settings.local.json") ||
		places[1].Path != filepath.Join(root, ".claude", "settings.json") ||
		places[2].Path != filepath.Join(cfgDir, "settings.json") || places[2].Scope != "user" {
		t.Fatalf("places wrong: %+v", places)
	}
	svc = newSvc(&fakeGit{main: main}, env)
	places = svc.SettingsPlaces(root)
	if len(places) != 5 {
		t.Fatalf("linked worktree places = %d: %+v", len(places), places)
	}
	if svc.ConfigDir() != cfgDir || svc.UserSettingsPath() != filepath.Join(cfgDir, "settings.json") {
		t.Fatalf("config dir wrong: %q %q", svc.ConfigDir(), svc.UserSettingsPath())
	}
	settings := filepath.Join(t.TempDir(), "x", ".claude", "settings.local.json")
	wrapper, meta := StatuslineFiles(settings)
	if wrapper != filepath.Join(filepath.Dir(settings), "we-statusline.sh") ||
		meta != filepath.Join(filepath.Dir(settings), "we-statusline.meta.json") {
		t.Fatalf("statusline files wrong: %q %q", wrapper, meta)
	}
}

func TestBackupPathCollision(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{}, nil)
	target := filepath.Join(root, "settings.local.json")
	first := svc.BackupPath(target)
	if first != filepath.Join(root, "settings.local.json.bak-1700000000") {
		t.Fatalf("first backup = %q", first)
	}
	if err := os.WriteFile(first, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	second := svc.BackupPath(target)
	if second != filepath.Join(root, "settings.local.json.bak-1700000000-2") {
		t.Fatalf("second backup = %q", second)
	}
}

func TestEnsureClaudeGitignore(t *testing.T) {
	root := t.TempDir()
	svc := newSvc(&fakeGit{inRepo: false}, nil)
	if err := svc.EnsureClaudeGitignore(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude", ".gitignore")); err == nil {
		t.Fatal("outside git no file should be written")
	}
	svc = newSvc(&fakeGit{inRepo: true}, nil)
	claudeDir := filepath.Join(root, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(claudeDir, ".gitignore")
	if err := os.WriteFile(target, []byte("/custom-entry\n/settings.local.json"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := svc.EnsureClaudeGitignore(root); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(target)
	text := string(data)
	if !strings.HasPrefix(text, "/custom-entry\n/settings.local.json\n") {
		t.Fatalf("existing rules rewritten: %q", text)
	}
	if strings.Count(text, "/settings.local.json\n") != 1 {
		t.Fatalf("missing entries duplicated: %q", text)
	}
	for _, entry := range claudeIgnoreEntries {
		if entry != "/settings.local.json" && !strings.Contains(text, entry+"\n") {
			t.Fatalf("missing ignore entry %q in %q", entry, text)
		}
	}
	before := text
	if err := svc.EnsureClaudeGitignore(root); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(target)
	if string(after) != before {
		t.Fatalf("second call changed the file: %q", after)
	}
}

func TestReadMeta(t *testing.T) {
	root := t.TempDir()
	if ReadMeta(filepath.Join(root, "missing")) != nil {
		t.Fatal("missing meta must be nil")
	}
	path := filepath.Join(root, "meta.json")
	_ = os.WriteFile(path, []byte("{bad"), 0644)
	if ReadMeta(path) != nil {
		t.Fatal("invalid meta must be nil")
	}
	_ = os.WriteFile(path, []byte(`[1]`), 0644)
	if ReadMeta(path) != nil {
		t.Fatal("non-object meta must be nil")
	}
	_ = os.WriteFile(path, []byte(`{"shadowed":"x"}`), 0644)
	if m := ReadMeta(path); m == nil || m["shadowed"] != "x" {
		t.Fatalf("valid meta = %v", m)
	}
}
