package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/task"
)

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
	approvalDenyNote  = "we: approval is recorded only by the user's own approval on the native plan card; the agent never runs we approve itself."
	approvalVerbRegex = `\bwe(?:\.exe|\.cli)?(?:\s+--\S*)*\s+approve\b`
)

var approvalPattern = regexp.MustCompile(approvalVerbRegex)

type Service struct {
	Git    git.Runner
	Now    func() time.Time
	Getenv func(string) string
	Getwd  func() (string, error)
}

func New(g git.Runner, now func() time.Time, env func(string) string, getwd func() (string, error)) *Service {
	if now == nil {
		now = time.Now
	}
	if env == nil {
		env = os.Getenv
	}
	if getwd == nil {
		getwd = os.Getwd
	}
	return &Service{Git: g, Now: now, Getenv: env, Getwd: getwd}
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
	case "next-gate":
		return s.NextGate(data)
	case "approval-guard":
		return s.ApprovalGuard(data)
	case "session-gate":
		return s.SessionGate(data)
	case "bind-session":
		return s.BindSession(data)
	case "activity":
		return s.Activity(event, data)
	}
	return Outcome{}
}

func (s *Service) cwdOf(data map[string]any) string {
	if cwd, ok := data["cwd"].(string); ok && cwd != "" {
		return cwd
	}
	cwd, _ := s.Getwd()
	return cwd
}

func (s *Service) liveBook(data map[string]any) (string, *task.State) {
	root := task.FindRoot(s.cwdOf(data), s.Git)
	if root == "" {
		return "", nil
	}
	st, err := task.LoadState(root)
	if err != nil {
		return root, nil
	}
	return root, st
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
	stripped := strings.NewReplacer(`"`, "", `'`, "", `\`, "").Replace(command)
	if approvalPattern.MatchString(stripped) {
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
