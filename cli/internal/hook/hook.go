package hook

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/task"
)

//go:embed entry-rule.md
var entryRule string

// RawText is written to stdout verbatim; any other Stdout value is JSON.
type RawText string

type MarkerWriter interface {
	WritePluginMarker(project string)
}

const (
	allowNote = "we: the user approved the plan on the native plan card, recorded by the CLI. " +
		"This exit leaves plan mode; on the user's /we:next, enter build per references/build.md."

	droppedAllowNote = "we: %s was dropped; this exit leaves plan mode without a plan review card. " +
		"No plan was approved; do not start build. Report the archive path and follow the cleanup hints."

	approvalRecordedNote = "we: the user approved the plan on the native card; the CLI recorded it. " +
		"Right after approval, settle the review schedule with the user per references/plan.md before " +
		"waiting for /we:next; tell the user in one line that this pause is their second chance to " +
		"confirm the plan before build starts."

	approvalUnrecordedNote = "we: the user approved the plan on the native card, but approval could not " +
		"be recorded (%s). Tell the user to run the plugin's bin/we launcher by absolute path with " +
		"`approve plan`, or drop the task; we build start refuses an unapproved plan."

	nextRefusedNote   = "we: the plan is not approved yet; approve it on the native plan card, then run /we:next to start build"
	stateUnreadable   = "we: task state could not be read; fix or drop the task before /we:next"
	approvalDenyNote  = "we: approval is recorded only by the user's own approval on the native plan card; the agent never runs we approve or the hidden hook commands itself."
	binaryNamePattern = `we(?:\.exe|\.cli|-[a-z0-9]+-[a-z0-9]+(?:\.exe)?)?`
	approvalVerbRegex = `\b` + binaryNamePattern + `(?:\s+--\S*)*\s+(?:echo\s+)*approve\b`
	approvalHookRegex = `\b` + binaryNamePattern + `(?:\s+--\S*)*\s+(?:echo\s+)*hook\b`
	hookApprovalRegex = `\bhook(?:\s+--\S+)*\s+record-plan-approval\b`
)

var (
	approvalPattern     = regexp.MustCompile(approvalVerbRegex)
	approvalHookPattern = regexp.MustCompile(approvalHookRegex)
	hookApprovalPattern = regexp.MustCompile(hookApprovalRegex)
)

var inspectionCommands = map[string]bool{
	"grep": true, "egrep": true, "fgrep": true, "rg": true,
	"sed": true, "awk": true, "cat": true, "head": true, "tail": true,
}

var inspectionGit = map[string]bool{
	"diff": true, "show": true, "log": true, "grep": true, "blame": true,
}

var gitValueFlags = map[string]bool{
	"-C": true, "-c": true, "--git-dir": true, "--work-tree": true,
	"--namespace": true, "--super-prefix": true, "--config-env": true,
}

func shellSegments(command string) []string {
	var out []string
	start := 0
	var quote byte
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote != 0 {
			if c == '\\' && quote == '"' && i+1 < len(command) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '\\' && i+1 < len(command) {
			i++
			continue
		}
		if c == ';' || c == '|' || c == '&' || c == '\n' {
			out = append(out, command[start:i])
			start = i + 1
		}
	}
	return append(out, command[start:])
}

func inspectionSegment(segment string) bool {
	fields := strings.Fields(segment)
	if len(fields) == 0 {
		return false
	}
	first := fields[0]
	if i := strings.LastIndex(first, "/"); i >= 0 {
		first = first[i+1:]
	}
	if inspectionCommands[first] {
		return true
	}
	if first != "git" {
		return false
	}
	for i := 1; i < len(fields); i++ {
		field := fields[i]
		if strings.HasPrefix(field, "-") {
			if gitValueFlags[field] {
				i++
			}
			continue
		}
		return inspectionGit[field]
	}
	return false
}

func hasSubstitution(segment string) bool {
	return strings.Contains(segment, "$(") || strings.Contains(segment, "`") ||
		strings.Contains(segment, "<(") || strings.Contains(segment, ">(")
}

func approvalCommand(command string) bool {
	replacer := strings.NewReplacer(`"`, "", `'`, "", `\`, "", `$`, "", "`", "", "(", "", ")", "")
	for _, segment := range shellSegments(command) {
		if inspectionSegment(segment) && !hasSubstitution(segment) {
			continue
		}
		stripped := replacer.Replace(segment)
		if approvalPattern.MatchString(stripped) || approvalHookPattern.MatchString(stripped) || hookApprovalPattern.MatchString(stripped) {
			return true
		}
	}
	return false
}

type Service struct {
	Git    git.Runner
	Now    func() time.Time
	Getenv func(string) string
	Getwd  func() (string, error)
	Marker MarkerWriter
}

func New(g git.Runner, now func() time.Time, env func(string) string, getwd func() (string, error), marker MarkerWriter) *Service {
	if now == nil {
		now = time.Now
	}
	if env == nil {
		env = os.Getenv
	}
	if getwd == nil {
		getwd = os.Getwd
	}
	return &Service{Git: g, Now: now, Getenv: env, Getwd: getwd, Marker: marker}
}

type Outcome struct {
	Stdout   any
	Stderr   string
	ExitCode int
}

var validEvents = map[string]bool{"start": true, "stop": true, "pause": true, "resume": true}

func (s *Service) Run(name, event string, raw []byte) Outcome {
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return Outcome{}
	}
	data, ok := decoded.(map[string]any)
	if !ok {
		return Outcome{}
	}
	switch name {
	case "plan-exit":
		return s.PlanExit(data)
	case "record-plan-approval":
		return s.RecordPlanApproval(data)
	case "next-prompt":
		return s.NextPrompt(data)
	case "approval-guard":
		return s.ApprovalGuard(data)
	case "session-start":
		return s.SessionStart(data)
	case "activity":
		return s.Activity(event, data)
	}
	return Outcome{}
}

func (s *Service) cwdCandidates(data map[string]any) []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" {
			return
		}
		p = filepath.ToSlash(p)
		if seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	if cwd, ok := data["cwd"].(string); ok {
		add(cwd)
	}
	add(s.Getenv("CLAUDE_PROJECT_DIR"))
	if cwd, err := s.Getwd(); err == nil {
		add(cwd)
	}
	return out
}

func (s *Service) cwdOf(data map[string]any) string {
	candidates := s.cwdCandidates(data)
	if len(candidates) == 0 {
		return ""
	}
	return candidates[0]
}

func (s *Service) liveBook(data map[string]any) (string, *task.State) {
	for _, dir := range s.cwdCandidates(data) {
		root := task.FindRoot(dir, s.Git)
		if root == "" {
			continue
		}
		st, err := task.LoadState(root)
		if err != nil {
			return root, nil
		}
		return root, st
	}
	return "", nil
}

func (s *Service) livePlanBook(data map[string]any) (string, *task.State) {
	root, st := s.liveBook(data)
	if root == "" || st == nil || st.Phase != "plan" {
		return "", nil
	}
	return root, st
}

func sessionMatches(st *task.State, data map[string]any) bool {
	if st.SessionID == "" {
		return true
	}
	sid, ok := data["session_id"].(string)
	return ok && sid == st.SessionID
}

func preToolUseAllow(updatedInput map[string]any, context string) map[string]any {
	return map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName":      "PreToolUse",
		"permissionDecision": "allow",
		"updatedInput":       updatedInput,
		"additionalContext":  context,
	}}
}

func (s *Service) PlanExit(data map[string]any) Outcome {
	if toolName, _ := data["tool_name"].(string); toolName != "ExitPlanMode" {
		return Outcome{}
	}
	toolInput, ok := data["tool_input"].(map[string]any)
	if !ok {
		return Outcome{}
	}
	planPath, _ := toolInput["planFilePath"].(string)
	root, st := s.liveBook(data)
	if root == "" {
		sessionID, ok := data["session_id"].(string)
		if !ok {
			return Outcome{}
		}
		marker := task.TakePlanExit(s.cwdOf(data), sessionID, planPath, s.Git)
		if marker == nil {
			return Outcome{}
		}
		label := "the task"
		if id, ok := marker["task_id"].(string); ok && id != "" {
			label = "task " + id
		}
		return Outcome{Stdout: preToolUseAllow(toolInput, fmt.Sprintf(droppedAllowNote, label))}
	}
	if st == nil || st.Phase != "plan" {
		return Outcome{}
	}
	if !sessionMatches(st, data) {
		return Outcome{}
	}
	if !st.PlanApproved {
		if planPath != "" {
			st.PlanFile = planPath
			_ = task.SaveState(root, st)
		}
		return Outcome{}
	}
	return Outcome{Stdout: preToolUseAllow(toolInput, allowNote)}
}

func (s *Service) RecordPlanApproval(data map[string]any) Outcome {
	if toolName, _ := data["tool_name"].(string); toolName != "ExitPlanMode" {
		return Outcome{}
	}
	response, ok := data["tool_response"].(map[string]any)
	if !ok {
		return Outcome{}
	}
	_, hasPlan := response["plan"]
	_, hasFile := response["filePath"]
	if !hasPlan && !hasFile {
		return Outcome{}
	}
	root, st := s.livePlanBook(data)
	if root == "" || st == nil || st.PlanApproved {
		return Outcome{}
	}
	if !sessionMatches(st, data) {
		return Outcome{}
	}
	if planPath, _ := response["filePath"].(string); planPath != "" {
		st.PlanFile = planPath
	}
	if sessionID, _ := data["session_id"].(string); sessionID != "" && st.SessionID == "" {
		st.SessionID = sessionID
	}
	st.PlanApproved = true
	note := approvalRecordedNote
	if err := task.SaveState(root, st); err != nil {
		note = fmt.Sprintf(approvalUnrecordedNote, err.Error())
	}
	return Outcome{Stdout: map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName":     "PostToolUse",
		"additionalContext": note,
	}}}
}

func (s *Service) NextGate(data map[string]any) Outcome {
	root, st := s.liveBook(data)
	if root == "" {
		return Outcome{}
	}
	if st == nil {
		return Outcome{Stderr: stateUnreadable, ExitCode: 2}
	}
	if st.Phase != "plan" || st.PlanApproved {
		return Outcome{}
	}
	return Outcome{Stderr: nextRefusedNote, ExitCode: 2}
}

func (s *Service) NextPrompt(data map[string]any) Outcome {
	if out := s.NextGate(data); out.ExitCode != 0 {
		return out
	}
	s.BindSession(data)
	s.Activity("start", data)
	return Outcome{}
}

func (s *Service) SessionStart(data map[string]any) Outcome {
	project := s.cwdOf(data)
	if project != "" && s.Marker != nil {
		s.Marker.WritePluginMarker(project)
	}
	root, st := s.liveBook(data)
	if root == "" {
		return Outcome{}
	}
	if st != nil && !sessionMatches(st, data) {
		return Outcome{}
	}
	text := entryRule
	if st != nil {
		text += "\nState: " + st.SummaryLine() + "\n"
	}
	return Outcome{Stdout: RawText(text)}
}

func (s *Service) ApprovalGuard(data map[string]any) Outcome {
	toolName, _ := data["tool_name"].(string)
	if toolName != "Bash" && toolName != "PowerShell" {
		return Outcome{}
	}
	toolInput, ok := data["tool_input"].(map[string]any)
	if !ok {
		return Outcome{}
	}
	command, ok := toolInput["command"].(string)
	if !ok {
		return Outcome{}
	}
	if approvalCommand(command) {
		return Outcome{Stdout: map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName":            "PreToolUse",
			"permissionDecision":       "deny",
			"permissionDecisionReason": approvalDenyNote,
		}}}
	}
	return Outcome{}
}

func (s *Service) SessionGate(data map[string]any) Outcome {
	_, st := s.liveBook(data)
	if st == nil {
		return Outcome{}
	}
	if sessionMatches(st, data) {
		return Outcome{}
	}
	return Outcome{ExitCode: 1}
}

func (s *Service) BindSession(data map[string]any) Outcome {
	root, st := s.liveBook(data)
	if root == "" || st == nil {
		return Outcome{}
	}
	sessionID, ok := data["session_id"].(string)
	if !ok || sessionID == "" || st.SessionID == sessionID {
		return Outcome{}
	}
	st.SessionID = sessionID
	_ = task.SaveState(root, st)
	return Outcome{}
}

func (s *Service) Activity(event string, data map[string]any) Outcome {
	if !validEvents[event] {
		return Outcome{}
	}
	root, st := s.liveBook(data)
	if root == "" || st == nil {
		return Outcome{}
	}
	sessionID, _ := data["session_id"].(string)
	if st.SessionID != "" && sessionID != st.SessionID {
		return Outcome{}
	}
	now := s.Now()
	switch event {
	case "start":
		task.ActivityStart(root, st.ID, now)
	case "stop", "pause":
		task.ActivitySettle(root, st.ID, now)
	case "resume":
		task.ActivityResume(root, st.ID, now)
	}
	return Outcome{}
}
