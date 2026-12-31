package integrations

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/jsonx"
)

const TaskToolsEnv = "CLAUDE_CODE_ENABLE_TODO_TOOLS"

type Service struct {
	Git    git.Runner
	Config *config.Service
	Env    func(string) string
}

func New(g git.Runner, cfg *config.Service, env func(string) string) *Service {
	if env == nil {
		env = os.Getenv
	}
	return &Service{Git: g, Config: cfg, Env: env}
}

func settingsEnv(data map[string]any) map[string]any {
	if data == nil {
		return map[string]any{}
	}
	if env, ok := data["env"].(map[string]any); ok {
		return env
	}
	return map[string]any{}
}

func envValueOn(v any) bool {
	if v == nil {
		return false
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t) == "1"
	case json.Number:
		return strings.TrimSpace(t.String()) == "1"
	case float64:
		return fmt.Sprint(t) == "1"
	case bool:
		return false
	default:
		return strings.TrimSpace(fmt.Sprint(v)) == "1"
	}
}

func (s *Service) tasklistScope(root string) string {
	for _, place := range s.Config.SettingsPlaces(root) {
		data, _ := s.Config.ReadSettings(place.Path, true)
		env := settingsEnv(data)
		if envValueOn(env[TaskToolsEnv]) {
			return place.Scope
		}
	}
	if strings.TrimSpace(s.Env(TaskToolsEnv)) == "1" {
		return "environment"
	}
	return ""
}

func (s *Service) TasklistLine(root string) string {
	scope := s.tasklistScope(root)
	if scope == "" {
		return "off; we tasklist --install turns it on"
	}
	if scope == "environment" {
		return "on (environment)"
	}
	return fmt.Sprintf("on (%s settings)", scope)
}

func (s *Service) SetTasklist(root string, user bool) ([]string, int, error) {
	var lines []string
	var target string
	if user {
		target = s.Config.UserSettingsPath()
	} else {
		checkout := root
		main := s.Git.MainWorktree(checkout)
		if s.Git.InRepo(checkout) && fsx.ResolvePath(checkout) != fsx.ResolvePath(main) {
			return nil, 0, errs.Blocked(
				"tasklist install is per-checkout; this is a linked worktree",
				fmt.Sprintf("run we tasklist --install in the main worktree (%s), or pass --user", filepath.ToSlash(main)),
			)
		}
		target = config.ProjectSettingsPath(checkout)
	}
	data, err := s.Config.ReadSettings(target, false)
	if err != nil {
		return nil, 0, err
	}
	env := settingsEnv(data)
	if !user {
		if err := s.Config.EnsureClaudeGitignore(root); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
	}
	if envValueOn(env[TaskToolsEnv]) {
		lines = append(lines, fmt.Sprintf("tasklist: already on (%s)", filepath.ToSlash(target)))
		return lines, errs.ExitOK, nil
	}
	if fsx.IsFile(target) {
		backup := s.Config.BackupPath(target)
		if err := fsx.CopyFile(target, backup); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		lines = append(lines, "backup: "+filepath.ToSlash(backup))
	}
	env[TaskToolsEnv] = "1"
	data["env"] = env
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	if err := jsonx.WriteIndent(target, data); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	lines = append(lines, fmt.Sprintf("tasklist: on (%s)", filepath.ToSlash(target)))
	lines = append(lines, "restart the session so Claude Code offers the task list tools")
	return lines, errs.ExitOK, nil
}

type allowPreset struct {
	Name    string
	Markers []string
	Rules   []string
}

var allowPresets = []allowPreset{
	{"we", nil, []string{"Bash(we *)"}},
	{"go", []string{"go.mod"}, []string{"Bash(go build *)", "Bash(go test *)", "Bash(go vet *)"}},
	{"rust", []string{"Cargo.toml"}, []string{
		"Bash(cargo build *)", "Bash(cargo check *)", "Bash(cargo test *)",
		"Bash(cargo clippy *)", "Bash(cargo fmt *)",
	}},
	{"node", []string{"package.json"}, []string{"Bash(npm run *)", "Bash(npm test *)"}},
	{"python", []string{"pyproject.toml", "setup.py"}, []string{
		"Bash(pytest *)", "Bash(python3 -m pytest *)", "Bash(python3 -m unittest *)",
		"Bash(ruff check *)",
	}},
	{"git", []string{".git"}, []string{"Bash(git add *)", "Bash(git commit *)"}},
}

func presetByName(name string) *allowPreset {
	for i := range allowPresets {
		if allowPresets[i].Name == name {
			return &allowPresets[i]
		}
	}
	return nil
}

func detectedGroups(root string) []string {
	var groups []string
	for _, preset := range allowPresets {
		if len(preset.Markers) == 0 {
			groups = append(groups, preset.Name)
			continue
		}
		found := false
		for _, marker := range preset.Markers {
			if fsx.Exists(filepath.Join(root, marker)) {
				found = true
				break
			}
		}
		if found {
			groups = append(groups, preset.Name)
		}
	}
	return groups
}

func allowList(data map[string]any) []any {
	if data == nil {
		return nil
	}
	perms, ok := data["permissions"].(map[string]any)
	if !ok {
		return nil
	}
	allow, ok := perms["allow"].([]any)
	if !ok {
		return nil
	}
	return allow
}

func (s *Service) rulesInForce(root string) map[string]bool {
	rules := map[string]bool{}
	for _, place := range s.Config.SettingsPlaces(root) {
		data, _ := s.Config.ReadSettings(place.Path, true)
		for _, r := range allowList(data) {
			if str, ok := r.(string); ok {
				rules[str] = true
			}
		}
	}
	return rules
}

func (s *Service) GroupLines(root string) ([]string, map[string]any) {
	inForce := s.rulesInForce(root)
	detected := detectedGroups(root)
	lines := []string{"detected: none"}
	if len(detected) > 0 {
		lines[0] = "detected: " + strings.Join(detected, ", ")
	}
	data := map[string]any{}
	for _, name := range detected {
		preset := presetByName(name)
		rules := preset.Rules
		missing := []string{}
		for _, rule := range rules {
			if !inForce[rule] {
				missing = append(missing, rule)
			}
		}
		data[name] = map[string]any{"rules": rules, "missing": missing}
		lines = append(lines, name+":")
		missingSet := map[string]bool{}
		for _, rule := range missing {
			missingSet[rule] = true
		}
		for _, rule := range rules {
			status := "present"
			if missingSet[rule] {
				status = "missing"
			}
			lines = append(lines, fmt.Sprintf("  %s [%s]", rule, status))
		}
	}
	return lines, data
}

func (s *Service) InstallAllow(root string, user bool, groups []string, allGroups bool) ([]string, int, error) {
	var lines []string
	var target, projectRoot, detectRoot string
	if user {
		target = s.Config.UserSettingsPath()
		detectRoot = root
	} else {
		checkout := root
		if !s.Git.InRepo(checkout) {
			return nil, 0, errs.Blocked("allow install needs a git repository",
				"run we allow --install --user to configure it for every project")
		}
		projectRoot = s.Git.MainWorktree(checkout)
		target = config.ProjectSettingsPath(projectRoot)
		detectRoot = checkout
	}
	var chosen []string
	if allGroups {
		chosen = detectedGroups(detectRoot)
	} else {
		var unknown []string
		for _, g := range groups {
			if presetByName(g) == nil {
				unknown = append(unknown, g)
			}
		}
		if len(unknown) > 0 {
			return nil, 0, errs.New("WeError", errs.ExitUsage,
				"run we allow --status to list the detected groups",
				"unknown allow group: %s", strings.Join(unknown, ", "))
		}
		chosen = append(chosen, groups...)
	}
	if len(chosen) == 0 {
		return nil, 0, errs.New("WeError", errs.ExitUsage,
			"run we allow --status to list the detected groups, then pass --groups <names>",
			"allow --install needs --groups or --all")
	}
	var wanted []string
	seen := map[string]bool{}
	for _, name := range chosen {
		for _, rule := range presetByName(name).Rules {
			if !seen[rule] {
				seen[rule] = true
				wanted = append(wanted, rule)
			}
		}
	}
	inForce := s.rulesInForce(detectRoot)
	var missing []string
	for _, rule := range wanted {
		if !inForce[rule] {
			missing = append(missing, rule)
		}
	}
	if len(missing) == 0 {
		lines = append(lines, "allow: every chosen rule is already configured")
		return lines, errs.ExitOK, nil
	}
	data, err := s.Config.ReadSettings(target, false)
	if err != nil {
		return nil, 0, err
	}
	perms, ok := data["permissions"].(map[string]any)
	if !ok {
		perms = map[string]any{}
	}
	var allow []any
	if existing, ok := perms["allow"]; !ok || existing == nil {
		allow = []any{}
	} else if list, ok := existing.([]any); ok {
		allow = list
	} else {
		return nil, 0, errs.Blocked(fmt.Sprintf("permissions.allow in %s is not a list", filepath.ToSlash(target)), "")
	}
	if !user {
		if err := s.Config.EnsureClaudeGitignore(projectRoot); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
	}
	if fsx.IsFile(target) {
		backup := s.Config.BackupPath(target)
		if err := fsx.CopyFile(target, backup); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		lines = append(lines, "backup: "+filepath.ToSlash(backup))
	}
	for _, rule := range missing {
		allow = append(allow, rule)
	}
	perms["allow"] = allow
	data["permissions"] = perms
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	if err := jsonx.WriteIndent(target, data); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	lines = append(lines, fmt.Sprintf("allow: added %d rule(s) to %s", len(missing), filepath.ToSlash(target)))
	for _, rule := range missing {
		lines = append(lines, "  "+rule)
	}
	return lines, errs.ExitOK, nil
}
