package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/jsonx"
)

const settingsRel = ".claude/we.local.md"

var claudeIgnoreEntries = []string{
	"/we.local.md",
	"/settings.local.json",
	"/settings.local.json.bak-*",
	"/we-statusline.sh",
	"/we-statusline.meta.json",
	"/.gitignore",
}

type Service struct {
	git git.Runner
	env func(string) string
	now func() time.Time
}

func New(g git.Runner, env func(string) string, now func() time.Time) *Service {
	if env == nil {
		env = os.Getenv
	}
	if now == nil {
		now = time.Now
	}
	return &Service{git: g, env: env, now: now}
}

func (s *Service) ConfigDir() string {
	if base := s.env("CLAUDE_CONFIG_DIR"); base != "" {
		return base
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude")
}

func (s *Service) UserSettingsPath() string {
	return filepath.Join(s.ConfigDir(), "settings.json")
}

func ProjectSettingsPath(root string) string {
	return filepath.Join(root, ".claude", "settings.local.json")
}

func StatuslineFiles(settingsPath string) (string, string) {
	location := filepath.Dir(settingsPath)
	return filepath.Join(location, "we-statusline.sh"), filepath.Join(location, "we-statusline.meta.json")
}

type Place struct {
	Scope string
	Path  string
}

func (s *Service) SettingsPlaces(root string) []Place {
	places := []Place{
		{"project", ProjectSettingsPath(root)},
		{"project", filepath.Join(root, ".claude", "settings.json")},
	}
	main := s.git.MainWorktree(root)
	if fsx.ResolvePath(main) != fsx.ResolvePath(root) {
		places = append(places,
			Place{"project", ProjectSettingsPath(main)},
			Place{"project", filepath.Join(main, ".claude", "settings.json")},
		)
	}
	places = append(places, Place{"user", s.UserSettingsPath()})
	return places
}

func (s *Service) ReadSettings(path string, quiet bool) (map[string]any, error) {
	if !fsx.IsFile(path) {
		return map[string]any{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if quiet {
			return nil, nil
		}
		return nil, errs.Blocked(err.Error(), "")
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	decoded, err := jsonx.DecodeStrict(raw)
	if err != nil {
		if quiet {
			return nil, nil
		}
		return nil, errs.Blocked(fmt.Sprintf("cannot read %s: %s", path, err), "")
	}
	obj, ok := decoded.(map[string]any)
	if !ok {
		if quiet {
			return nil, nil
		}
		return nil, errs.Blocked(fmt.Sprintf("%s does not hold a JSON object", path), "")
	}
	return obj, nil
}

func (s *Service) BackupPath(target string) string {
	stamp := s.now().Unix()
	dir := filepath.Dir(target)
	name := filepath.Base(target)
	candidate := filepath.Join(dir, fmt.Sprintf("%s.bak-%d", name, stamp))
	counter := 2
	for fsx.Exists(candidate) {
		candidate = filepath.Join(dir, fmt.Sprintf("%s.bak-%d-%d", name, stamp, counter))
		counter++
	}
	return candidate
}

func (s *Service) EnsureClaudeGitignore(root string) error {
	if !s.git.InRepo(root) {
		return nil
	}
	dir := filepath.Join(root, ".claude")
	target := filepath.Join(dir, ".gitignore")
	existing := ""
	if data, err := os.ReadFile(target); err == nil {
		existing = string(data)
	}
	present := map[string]bool{}
	if existing != "" {
		for _, line := range strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n") {
			if line != "" {
				present[line] = true
			}
		}
	}
	var missing []string
	for _, entry := range claudeIgnoreEntries {
		if !present[entry] {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	body := existing
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return os.WriteFile(target, []byte(body+strings.Join(missing, "\n")+"\n"), 0644)
}

func ReadMeta(meta string) map[string]any {
	raw, err := os.ReadFile(meta)
	if err != nil {
		return nil
	}
	decoded, err := jsonx.DecodeStrict(raw)
	if err != nil {
		return nil
	}
	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil
	}
	return obj
}

func ReadSettingsValue(root, key string) string {
	text, err := os.ReadFile(filepath.Join(root, settingsRel))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, key+":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func (s *Service) ReadSetting(root, key string) string {
	return strings.ToLower(ReadSettingsValue(root, key))
}

func (s *Service) Resolve(root, key, def, env string) string {
	value := ""
	if envValue := s.env(env); strings.TrimSpace(envValue) != "" {
		value = strings.ToLower(strings.TrimSpace(envValue))
	}
	if value == "" {
		value = s.ReadSetting(root, key)
	}
	if value == "" {
		return def
	}
	return value
}

func (s *Service) LessonsEnabled(root string) bool {
	return s.Resolve(root, "lessons", "on", "WE_LESSONS") != "off"
}

func (s *Service) SimplifyAgent(root string) string {
	v := s.Resolve(root, "simplify_agent", "auto", "WE_SIMPLIFY_AGENT")
	switch v {
	case "auto", "on", "off":
		return v
	}
	return "auto"
}

func (s *Service) WorktreePreference(root string) string {
	v := s.Resolve(root, "worktree", "ask", "WE_WORKTREE")
	switch v {
	case "ask", "always", "never":
		return v
	}
	return "ask"
}
