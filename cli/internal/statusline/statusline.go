package statusline

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	shellescape "al.essio.dev/pkg/shellescape"
	"github.com/google/shlex"
	"github.com/mattn/go-runewidth"

	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/jsonx"
	"github.com/F2077/we/cli/internal/task"
)

var weStatuslineMarkers = []string{"we-statusline", "we statusline"}

var statuslineShells = []string{"sh", "/bin/sh", "bash", "dash"}

const (
	Dim  = "2"
	Cyan = "36"

	branchColumns   = 30
	worktreeMark    = "\u29c9"
	buildMark       = "\u25cf"
	fixMark         = "\u21ba"
	userReviewMark  = "\u25c7"
	agentReviewMark = "\u25c6"
	buildDoneMark   = "\u2713"
)

var stepMarks = map[string]string{
	"build":        buildMark,
	"fix":          fixMark,
	"user-review":  userReviewMark,
	"agent-review": agentReviewMark,
}

const markerKeySh = `project=$(CDPATH= cd -- "$1" 2>/dev/null && pwd -P) || exit 1
[ -n "$project" ] || exit 1
while [ -n "$project" ] && [ "$project" != "/" ] && [ "$project" != "//" ]; do
  if [ -e "$project/.git" ] || [ -f "$project/.we/task.json" ]; then
    break
  fi
  parent=$(dirname "$project")
  [ "$parent" = "$project" ] && break
  project=$parent
done
printf '%s' "$project" | cksum | cut -d' ' -f1
`

const pwdPSh = `CDPATH= cd -- "$1" 2>/dev/null && pwd -P`

type Service struct {
	Git        git.Runner
	Config     *config.Service
	Env        func(string) string
	Now        func() time.Time
	PluginRoot string
	Getwd      func() (string, error)
	RunSh      func(snippet string, args ...string) (string, bool)
}

func New(g git.Runner, cfg *config.Service, env func(string) string, now func() time.Time, pluginRoot string) *Service {
	if env == nil {
		env = os.Getenv
	}
	if now == nil {
		now = time.Now
	}
	if pluginRoot == "" {
		pluginRoot = defaultPluginRoot()
	}
	return &Service{
		Git:        g,
		Config:     cfg,
		Env:        env,
		Now:        now,
		PluginRoot: pluginRoot,
		Getwd:      os.Getwd,
		RunSh:      runSh,
	}
}

func runSh(snippet string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmdArgs := append([]string{"-c", snippet, "we"}, args...)
	cmd := exec.CommandContext(ctx, "sh", cmdArgs...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", false
	}
	return strings.TrimSpace(out.String()), true
}

func defaultPluginRoot() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	} else if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "bin" {
		return filepath.Dir(dir)
	}
	return dir
}

func (s *Service) markerPath(project string) string {
	key, ok := s.RunSh(markerKeySh, project)
	if !ok {
		return ""
	}
	return filepath.Join(s.Config.ConfigDir(), "we", "plugin-root", key)
}

func (s *Service) WritePluginMarker(project string) {
	marker := s.markerPath(project)
	root, ok := s.RunSh(pwdPSh, s.PluginRoot)
	if marker == "" || !ok {
		return
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0755); err != nil {
		return
	}
	_ = os.WriteFile(marker, []byte(root+"\n"), 0644)
}

func splitLinesKeepEnds(text string) []string {
	if text == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lines = append(lines, text[start:i+1])
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

func (s *Service) MarkerState(root string) map[string]any {
	active, activeOK := s.RunSh(pwdPSh, s.PluginRoot)
	marker := s.markerPath(root)
	if !activeOK || marker == "" {
		return map[string]any{"marker": "unknown"}
	}
	if !fsx.IsFile(marker) {
		return map[string]any{"marker": "absent", "active_root": active}
	}
	raw, err := os.ReadFile(marker)
	if err != nil {
		return map[string]any{"marker": "unknown", "active_root": active}
	}
	lines := splitLinesKeepEnds(string(raw))
	if len(lines) == 0 {
		return map[string]any{"marker": "unknown", "active_root": active}
	}
	resolved := strings.TrimSpace(lines[0])
	resolvedPosix := ""
	resolvedOK := false
	if resolved != "" {
		resolvedPosix, resolvedOK = s.RunSh(pwdPSh, resolved)
	}
	return map[string]any{
		"marker":        "present",
		"resolved_root": resolved,
		"active_root":   active,
		"stale":         !resolvedOK || resolvedPosix != active,
	}
}

func statuslineCommandFromData(data map[string]any) string {
	if data == nil {
		return ""
	}
	entry, ok := data["statusLine"].(map[string]any)
	if !ok {
		return ""
	}
	cmd, _ := entry["command"].(string)
	return strings.TrimSpace(cmd)
}

func runsWeStatusline(command string) bool {
	for _, marker := range weStatuslineMarkers {
		if strings.Contains(command, marker) {
			return true
		}
	}
	return false
}

func expandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		if p == "~" {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

func statuslineWrapper(command, root string) (string, bool) {
	parts, err := shlex.Split(command)
	if err != nil || len(parts) != 2 || !contains(statuslineShells, parts[0]) {
		return "", false
	}
	path := expandUser(parts[1])
	if !filepath.IsAbs(path) && root != "" {
		path = filepath.Join(root, path)
	}
	return path, true
}

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func (s *Service) State(root string) string {
	effective := ""
	weSeen := false
	for _, place := range s.Config.SettingsPlaces(root) {
		data, _ := s.Config.ReadSettings(place.Path, true)
		command := statuslineCommandFromData(data)
		if command == "" {
			continue
		}
		if effective == "" {
			effective = command
		}
		if runsWeStatusline(command) {
			weSeen = true
		}
	}
	if effective == "" {
		return "not configured"
	}
	if runsWeStatusline(effective) {
		wrapper, ok := statuslineWrapper(effective, root)
		if !ok || fsx.IsFile(wrapper) {
			return "configured"
		}
		return "not configured"
	}
	if weSeen {
		return "shadowed"
	}
	return "not configured"
}

func wrapperBody(existingCommand, shadowedCommand string) string {
	lines := []string{
		"#!/bin/sh",
		"payload=$(cat)",
		`we_bin=""`,
		"marker_key() {",
		strings.TrimSuffix(markerKeySh, "\n"),
		"}",
		`config=${CLAUDE_CONFIG_DIR:-${HOME:-}/.claude}`,
		"if command -v cksum >/dev/null 2>&1; then",
		`  key=$(marker_key "${PWD:-.}")`,
		`  marker=$config/we/plugin-root/$key`,
		`  if [ -f "$marker" ]; then`,
		`    root=$(sed -n "1p" "$marker" 2>/dev/null)`,
		`    [ -n "$root" ] && [ -x "$root/bin/we" ] && we_bin="$root/bin/we"`,
		"  fi",
		"fi",
		`if [ -z "$we_bin" ] && command -v we >/dev/null 2>&1; then`,
		`  we_bin=$(command -v we)`,
		"fi",
		`if [ -z "$we_bin" ]; then`,
		`  we_bin=$(ls -1dt "$config"/plugins/cache/*/we/*/bin/we 2>/dev/null | head -n 1)`,
		"fi",
		`we=""`,
		`if [ -n "$we_bin" ]; then`,
		`  we=$(printf '%s' "$payload" | "$we_bin" statusline 2>/dev/null) || we=""`,
		"fi",
	}
	for _, command := range []string{shadowedCommand, existingCommand} {
		if command != "" {
			lines = append(lines,
				`other=$(printf '%s' "$payload" | sh -c `+shellescape.Quote(command)+`)`,
				`[ -n "$other" ] && printf '%s\n' "$other"`,
			)
		}
	}
	lines = append(lines,
		`[ -n "$we" ] && printf '%s\n' "$we"`,
		"exit 0",
	)
	return strings.Join(lines, "\n") + "\n"
}

func writeWrapper(path, body string) error {
	if err := os.WriteFile(path, []byte(body), 0755); err != nil {
		return err
	}
	return os.Chmod(path, 0755)
}

func writeWrapperMeta(path string, statusLine any, shadowed string) error {
	payload := map[string]any{"statusLine": statusLine}
	if shadowed != "" {
		payload["shadowed"] = shadowed
	}
	data, err := jsonx.MarshalLine(payload)
	if err != nil {
		return err
	}
	data = bytes.TrimRight(data, "\n")
	return os.WriteFile(path, data, 0644)
}

func originalCommand(meta string) string {
	data := config.ReadMeta(meta)
	if data == nil {
		return ""
	}
	original, ok := data["statusLine"].(map[string]any)
	if !ok {
		return ""
	}
	command, _ := original["command"].(string)
	return strings.TrimSpace(command)
}

func shadowedFrom(meta string) string {
	data := config.ReadMeta(meta)
	if data == nil {
		return ""
	}
	value, ok := data["shadowed"].(string)
	if !ok {
		return ""
	}
	return value
}

func (s *Service) shadowedCommand(user bool, targetCommand, root string) string {
	if user {
		return ""
	}
	var places []string
	if root != "" {
		places = append(places, filepath.Join(root, ".claude", "settings.json"))
	}
	places = append(places, s.Config.UserSettingsPath())
	for _, path := range places {
		data, _ := s.Config.ReadSettings(path, true)
		command := statuslineCommandFromData(data)
		if command == "" || command == targetCommand || runsWeStatusline(command) {
			continue
		}
		return command
	}
	return ""
}

func (s *Service) Install(root string, user bool) ([]string, int, error) {
	var lines []string
	var projectRoot, target, mainNote string
	if user {
		target = s.Config.UserSettingsPath()
	} else {
		checkout := root
		if !s.Git.InRepo(checkout) {
			return nil, 0, errs.Blocked("statusline install needs a git repository",
				"run we statusline --install --user to configure it for every project")
		}
		projectRoot = s.Git.MainWorktree(checkout)
		target = config.ProjectSettingsPath(projectRoot)
		if fsx.ResolvePath(projectRoot) != fsx.ResolvePath(checkout) {
			mainNote = "target: main worktree (" + filepath.ToSlash(projectRoot) + ")"
		}
		s.WritePluginMarker(projectRoot)
		if fsx.ResolvePath(projectRoot) != fsx.ResolvePath(checkout) {
			s.WritePluginMarker(checkout)
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	wrapper, meta := config.StatuslineFiles(target)
	wrappedCommand := "sh " + shellescape.Quote(filepath.ToSlash(wrapper))
	data, err := s.Config.ReadSettings(target, false)
	if err != nil {
		return nil, 0, err
	}
	if !user {
		if err := s.Config.EnsureClaudeGitignore(projectRoot); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
	}
	current := map[string]any{}
	if v, ok := data["statusLine"].(map[string]any); ok {
		current = v
	}
	currentCommand := statuslineCommandFromData(data)
	var original map[string]any
	originalExists := false
	if !runsWeStatusline(currentCommand) && len(current) > 0 {
		original = current
		originalExists = true
	}
	shadowed := s.shadowedCommand(user, wrappedCommand, projectRoot)
	already := currentCommand == wrappedCommand && fsx.IsFile(wrapper) && fsx.IsFile(meta)
	if already {
		existing := originalCommand(meta)
		if fromMeta := shadowedFrom(meta); fromMeta != "" {
			shadowed = fromMeta
		}
		cleanedOriginal := existing
		if runsWeStatusline(cleanedOriginal) {
			cleanedOriginal = ""
		}
		cleanedShadowed := shadowed
		if runsWeStatusline(cleanedShadowed) {
			cleanedShadowed = ""
		}
		if cleanedOriginal != existing || cleanedShadowed != shadowed {
			var sl any
			if cleanedOriginal != "" {
				sl = map[string]any{"type": "command", "command": cleanedOriginal}
			} else {
				sl = nil
			}
			if err := writeWrapperMeta(meta, sl, cleanedShadowed); err != nil {
				return nil, 0, errs.Blocked(err.Error(), "")
			}
			existing, shadowed = cleanedOriginal, cleanedShadowed
		}
		body := wrapperBody(existing, shadowed)
		if raw, err := os.ReadFile(wrapper); err == nil && string(raw) == body {
			lines = append(lines, "statusLine already configured: "+currentCommand)
			lines = append(lines, "settings: "+filepath.ToSlash(target))
			if mainNote != "" {
				lines = append(lines, mainNote)
			}
			return lines, errs.ExitOK, nil
		}
		if err := writeWrapper(wrapper, body); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		lines = append(lines, "statusLine wrapper updated: "+filepath.ToSlash(wrapper))
		return lines, errs.ExitOK, nil
	}
	if fsx.IsFile(target) {
		backup := s.Config.BackupPath(target)
		if err := fsx.CopyFile(target, backup); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		lines = append(lines, "backup: "+filepath.ToSlash(backup))
	}
	existing := ""
	if originalExists {
		existing = currentCommand
	}
	var originalAny any
	if originalExists {
		originalAny = original
	}
	if err := writeWrapper(wrapper, wrapperBody(existing, shadowed)); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	if err := writeWrapperMeta(meta, originalAny, shadowed); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	status := map[string]any{}
	for k, v := range current {
		status[k] = v
	}
	status["type"] = "command"
	status["command"] = wrappedCommand
	data["statusLine"] = status
	if err := jsonx.WriteIndent(target, data); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	lines = append(lines, "configured statusLine: "+wrappedCommand)
	lines = append(lines, "settings: "+filepath.ToSlash(target))
	scope := "project"
	if user {
		scope = "user"
	}
	lines = append(lines, "scope: "+scope)
	if mainNote != "" {
		lines = append(lines, mainNote)
	}
	if existing != "" {
		lines = append(lines, "preserved existing statusLine through wrapper")
	}
	if shadowed != "" {
		lines = append(lines, "kept an existing statusLine through the same wrapper")
	}
	return lines, errs.ExitOK, nil
}

func (s *Service) uninstallAt(target, gitignoreRoot string) ([]string, int, error) {
	var lines []string
	if gitignoreRoot != "" {
		if err := s.Config.EnsureClaudeGitignore(gitignoreRoot); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
	}
	wrapper, meta := config.StatuslineFiles(target)
	data, err := s.Config.ReadSettings(target, false)
	if err != nil {
		return nil, 0, err
	}
	if !fsx.IsFile(meta) {
		if !runsWeStatusline(statuslineCommandFromData(data)) {
			lines = append(lines, "no we statusLine installation recorded at "+filepath.ToSlash(target))
			return lines, errs.ExitOK, nil
		}
		if fsx.IsFile(target) {
			backup := s.Config.BackupPath(target)
			if err := fsx.CopyFile(target, backup); err != nil {
				return nil, 0, errs.Blocked(err.Error(), "")
			}
			lines = append(lines, "backup: "+filepath.ToSlash(backup))
		}
		delete(data, "statusLine")
		if err := jsonx.WriteIndent(target, data); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		if fsx.Exists(wrapper) {
			_ = os.Remove(wrapper)
		}
		lines = append(lines, "removed the we statusLine; no original was recorded")
		return lines, errs.ExitOK, nil
	}
	recorded := config.ReadMeta(meta)
	if recorded == nil {
		return nil, 0, errs.Blocked("cannot read the statusLine meta beside "+filepath.ToSlash(target), "")
	}
	if fsx.IsFile(target) {
		backup := s.Config.BackupPath(target)
		if err := fsx.CopyFile(target, backup); err != nil {
			return nil, 0, errs.Blocked(err.Error(), "")
		}
		lines = append(lines, "backup: "+filepath.ToSlash(backup))
	}
	original, exists := recorded["statusLine"]
	if !exists || original == nil {
		delete(data, "statusLine")
	} else {
		data["statusLine"] = original
	}
	if err := jsonx.WriteIndent(target, data); err != nil {
		return nil, 0, errs.Blocked(err.Error(), "")
	}
	for _, path := range []string{wrapper, meta} {
		if fsx.Exists(path) {
			_ = os.Remove(path)
		}
	}
	lines = append(lines, "restored statusLine and removed wrapper")
	lines = append(lines, "settings: "+filepath.ToSlash(target))
	return lines, errs.ExitOK, nil
}

func (s *Service) Uninstall(root string, user bool) ([]string, int, error) {
	if user {
		return s.uninstallAt(s.Config.UserSettingsPath(), "")
	}
	main := root
	if s.Git.InRepo(root) {
		main = s.Git.MainWorktree(root)
	}
	lines, code, err := s.uninstallAt(config.ProjectSettingsPath(main), main)
	if err != nil {
		return nil, 0, err
	}
	if fsx.ResolvePath(main) != fsx.ResolvePath(root) {
		target := config.ProjectSettingsPath(root)
		_, meta := config.StatuslineFiles(target)
		data, _ := s.Config.ReadSettings(target, true)
		if fsx.IsFile(meta) || runsWeStatusline(statuslineCommandFromData(data)) {
			moreLines, c2, err := s.uninstallAt(target, root)
			if err != nil {
				return nil, 0, err
			}
			lines = append(lines, moreLines...)
			if c2 != 0 {
				code = c2
			}
		}
	}
	return lines, code, nil
}

func (s *Service) Status(root string) ([]string, map[string]any) {
	stateText := s.State(root)
	lines := []string{stateText}
	data := map[string]any{"status": stateText}
	marker := s.MarkerState(root)
	for k, v := range marker {
		data[k] = v
	}
	if stale, ok := marker["stale"].(bool); ok && stale {
		resolved, _ := data["resolved_root"].(string)
		active, _ := data["active_root"].(string)
		lines = append(lines, fmt.Sprintf("stale: the status line marker points at %s, the active plugin is %s", resolved, active))
		lines = append(lines, "hint: we statusline --install refreshes the marker")
	}
	return lines, data
}

func (s *Service) paint(text, code string) string {
	if s.Env("NO_COLOR") != "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}

func truncateCols(text string, columns int) string {
	if runewidth.StringWidth(text) <= columns {
		return text
	}
	var kept strings.Builder
	used := 0
	for _, r := range text {
		width := runewidth.RuneWidth(r)
		if used+width > columns-1 {
			break
		}
		kept.WriteRune(r)
		used += width
	}
	return kept.String() + "\u2026"
}

func (s *Service) renderLine(root string, st *task.State) (line string, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	phase := strings.ToLower(strings.TrimSpace(st.Phase))
	if phase == "" {
		phase = "plan"
	}
	cursor := st.Cursor
	total := len(st.Steps)
	stage := ""
	if phase == "build" {
		if total > 0 && cursor >= total {
			stage = fmt.Sprintf("build %d/%d %s", total, total, buildDoneMark)
		} else {
			current := cursor + 1
			if total > 0 && current > total {
				current = total
			}
			mark := stepMarks[st.StepKind(cursor)]
			base := fmt.Sprintf("build %d", current)
			if total > 0 {
				base = fmt.Sprintf("build %d/%d", current, total)
			}
			if mark != "" {
				stage = base + " " + mark
			} else {
				stage = base
			}
		}
	} else {
		stage = phase
	}
	branch := s.Git.Branch(root)
	if branch == "" {
		branch = "-"
	}
	parts := []string{s.paint(stage, Cyan), truncateCols(branch, branchColumns)}
	if s.Git.IsLinkedWorktree(root) {
		parts = append(parts, worktreeMark)
	}
	return s.paint("we", Dim) + s.paint(" | ", Dim) + strings.Join(parts, s.paint(" \u00b7 ", Dim)), true
}

func (s *Service) Render(sessionID *string) string {
	cwd, _ := s.Getwd()
	root := task.FindRoot(cwd, s.Git)
	if root == "" {
		return s.paint("we | idle", Dim)
	}
	st, err := task.LoadState(root)
	if err != nil {
		return s.paint("we | idle", Dim)
	}
	if sessionID != nil && st.SessionID != "" && *sessionID != st.SessionID {
		return s.paint("we | idle", Dim)
	}
	line, ok := s.renderLine(root, st)
	if !ok {
		return s.paint("we | idle", Dim)
	}
	return line
}
