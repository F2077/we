package task

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/jsonx"
)

const (
	Schema    = 1
	StateDir  = ".we"
	StateFile = "task.json"
	PlanExit  = "plan-exit-allow"
)

var (
	StepKinds       = []string{"build", "fix", "user-review", "agent-review"}
	BuildKinds      = []string{"build", "fix"}
	ReviewKinds     = []string{"user-review", "agent-review"}
	InsertableKinds = []string{"fix", "user-review"}
)

type Step struct {
	Label            string `json:"label"`
	Kind             string `json:"kind"`
	BaseHead         string `json:"base_head"`
	BaseReviewedHead string `json:"base_reviewed_head"`
	ClosedHead       string `json:"closed_head"`
	ClosedAction     string `json:"closed_action"`
}

type State struct {
	Schema       int    `json:"schema"`
	ID           string `json:"id"`
	Title        string `json:"title"`
	Intent       string `json:"intent"`
	SessionID    string `json:"session_id"`
	Phase        string `json:"phase"`
	PlanFile     string `json:"plan_file"`
	PlanApproved bool   `json:"plan_approved"`
	Branch       string `json:"branch"`
	Steps        []Step `json:"steps"`
	Cursor       int    `json:"cursor"`
	ReviewedHead string `json:"reviewed_head"`
	Next         string `json:"next,omitempty"`
}

func StatePath(root string) string {
	return filepath.Join(root, StateDir, StateFile)
}

func planExitPath(root string) string {
	return filepath.Join(root, StateDir, PlanExit)
}

func randomHex(n int) string {
	b := make([]byte, (n+1)/2)
	if _, err := rand.Read(b); err != nil {
		return strings.Repeat("0", n)
	}
	return hex.EncodeToString(b)[:n]
}

func DefaultState(title, intent, sessionID string) *State {
	return &State{
		Schema:    Schema,
		ID:        randomHex(12),
		Title:     title,
		Intent:    intent,
		SessionID: sessionID,
		Phase:     "plan",
		Steps:     []Step{},
	}
}

func StepRecord(label, kind string) Step {
	return Step{Label: label, Kind: kind}
}

func (s *State) StepAt(index int) *Step {
	if index < 0 || index >= len(s.Steps) {
		return nil
	}
	return &s.Steps[index]
}

func (s *State) StepKind(index int) string {
	if r := s.StepAt(index); r != nil {
		return r.Kind
	}
	return ""
}

func (s *State) StepLabel(index int) string {
	if r := s.StepAt(index); r != nil {
		return r.Label
	}
	return ""
}

func (s *State) CurrentStepKind() string { return s.StepKind(s.Cursor) }

func (s *State) FollowingStepKind() string { return s.StepKind(s.Cursor + 1) }

func (s *State) SummaryLine() string {
	if s == nil {
		return "task=- phase=- status=none"
	}
	kind := ""
	if s.Phase == "build" {
		kind = s.CurrentStepKind()
	}
	if kind == "" {
		kind = "-"
	}
	approved := "no"
	if s.PlanApproved {
		approved = "yes"
	}
	phase := s.Phase
	if phase == "" {
		phase = "-"
	}
	title := s.Title
	if title == "" {
		title = "-"
	}
	return fmt.Sprintf("task=%s phase=%s cursor=%d steps=%d kind=%s approved=%s",
		title, phase, s.Cursor, len(s.Steps), kind, approved)
}

func (s *State) NextChildLabel(parent string) string {
	pattern := regexp.MustCompile(`^` + regexp.QuoteMeta(parent) + `\.(\d+)$`)
	highest := 0
	for _, record := range s.Steps {
		m := pattern.FindStringSubmatch(record.Label)
		if m == nil {
			continue
		}
		if n, err := strconv.Atoi(m[1]); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("%s.%d", parent, highest+1)
}

func (s *State) MarkEntered(index int, head string) {
	record := s.StepAt(index)
	if record == nil {
		return
	}
	record.BaseHead = head
	record.BaseReviewedHead = s.ReviewedHead
}

func EnsureStateDir(root string) (string, error) {
	dir := filepath.Join(root, StateDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	ignore := filepath.Join(dir, ".gitignore")
	if !fsx.Exists(ignore) {
		if err := os.WriteFile(ignore, []byte("*\n"), 0644); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func schemaIsCurrent(v any) bool {
	switch t := v.(type) {
	case json.Number:
		f, err := t.Float64()
		return err == nil && f == Schema
	case float64:
		return t == Schema
	default:
		return false
	}
}

func LoadState(root string) (*State, error) {
	text, err := os.ReadFile(StatePath(root))
	if err != nil {
		return nil, errs.NoTask()
	}
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, errs.BadSchema("<unreadable>")
	}
	if dec.More() {
		return nil, errs.BadSchema("<unreadable>")
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, errs.BadSchema("<not an object>")
	}
	sv, ok := m["schema"]
	if !ok || !schemaIsCurrent(sv) {
		return nil, errs.BadSchema(sv)
	}
	var st State
	if err := json.Unmarshal(text, &st); err != nil {
		return nil, errs.BadSchema("<unreadable>")
	}
	if st.Steps == nil {
		st.Steps = []Step{}
	}
	return &st, nil
}

func SaveState(root string, st *State) error {
	if _, err := EnsureStateDir(root); err != nil {
		return err
	}
	copyState := *st
	copyState.Next = ""
	return jsonx.WriteIndent(StatePath(root), &copyState)
}

func RemoveState(root string) {
	_ = os.Remove(StatePath(root))
}

func AllowPlanExit(root, sessionID, taskID, planFile string) {
	if sessionID == "" {
		return
	}
	dir, err := EnsureStateDir(root)
	if err != nil {
		return
	}
	marker := map[string]any{"session_id": sessionID, "task_id": taskID, "plan_file": planFile}
	_ = jsonx.WriteLine(filepath.Join(dir, PlanExit), marker)
}

func ClearPlanExit(root string) {
	_ = os.Remove(planExitPath(root))
}

type TopLeveler interface {
	TopLevel(root string) string
}

func checkoutDirs(start string, g TopLeveler) []string {
	current := fsx.ResolvePath(start)
	boundary := ""
	if top := g.TopLevel(current); top != "" {
		boundary = fsx.ResolvePath(top)
	}
	var dirs []string
	dir := current
	for {
		dirs = append(dirs, dir)
		if boundary != "" && dir == boundary {
			break
		}
		if boundary == "" && fsx.Exists(filepath.Join(dir, ".git")) {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return dirs
}

func FindRoot(start string, g TopLeveler) string {
	for _, dir := range checkoutDirs(start, g) {
		if fsx.IsFile(StatePath(dir)) {
			return dir
		}
	}
	return ""
}

func TakePlanExit(start, sessionID, planFile string, g TopLeveler) map[string]any {
	for _, dir := range checkoutDirs(start, g) {
		path := planExitPath(dir)
		if !fsx.IsFile(path) {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		decoded, err := jsonx.DecodeStrict(raw)
		if err != nil {
			_ = os.Remove(path)
			return nil
		}
		marker, ok := decoded.(map[string]any)
		if !ok {
			_ = os.Remove(path)
			return nil
		}
		if sessionID == "" {
			return nil
		}
		if sid, _ := marker["session_id"].(string); sid != sessionID {
			return nil
		}
		expected, _ := marker["plan_file"].(string)
		if expected != "" && expected != planFile {
			return nil
		}
		if err := os.Remove(path); err != nil {
			return nil
		}
		return marker
	}
	return nil
}
