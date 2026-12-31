package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/cli"
)

var (
	transitionVerbs = map[string]bool{
		"init": true, "build start": true, "build advance": true, "build prev": true,
		"review result": true, "done": true, "drop": true,
	}
	queryVerbs = map[string]bool{
		"status": true, "settings": true, "statusline": true, "tasklist": true, "allow": true,
	}
	recordVerbs = map[string]bool{
		"approve": true, "plan-file": true, "activity": true,
	}
)

func leafCommandPaths() map[string]bool {
	root := cli.NewRoot(&cli.Context{})
	paths := map[string]bool{}
	var walk func(cmd *cobra.Command, prefix string)
	walk = func(cmd *cobra.Command, prefix string) {
		var children []*cobra.Command
		for _, sub := range cmd.Commands() {
			if !sub.Hidden {
				children = append(children, sub)
			}
		}
		if len(children) == 0 {
			if prefix != "" && cmd.RunE != nil {
				paths[prefix] = true
			}
			return
		}
		for _, sub := range children {
			path := strings.TrimSpace(prefix + " " + sub.Name())
			walk(sub, path)
		}
	}
	walk(root, "")
	return paths
}

func TestTransitionClassificationIsTotal(t *testing.T) {
	leaves := leafCommandPaths()
	union := map[string]bool{}
	for _, set := range []map[string]bool{transitionVerbs, queryVerbs, recordVerbs} {
		for verb := range set {
			if union[verb] {
				t.Fatalf("verb %q is classified twice", verb)
			}
			union[verb] = true
		}
	}
	if !reflect.DeepEqual(leaves, union) {
		t.Fatalf("visible leaf commands %v != classified verbs %v", leaves, union)
	}
	if !reflect.DeepEqual(transitions, transitionVerbs) {
		t.Fatalf("app.transitions %v != transition verbs %v", transitions, transitionVerbs)
	}

	covered := map[string]bool{}
	for _, fixture := range transitionFixtures() {
		covered[fixture.verb] = true
	}
	if !reflect.DeepEqual(covered, transitionVerbs) {
		t.Fatalf("transition verbs without a fixture: %v", transitionVerbs)
	}
}

type transitionFixture struct {
	name     string
	verb     string
	gitInit  bool
	setup    func(t *testing.T, h *harness, root string)
	argv     func(t *testing.T, root string) []string
	wantNext string
}

func fixedArgs(args ...string) func(*testing.T, string) []string {
	return func(*testing.T, string) []string { return args }
}

func setupApproved(t *testing.T, h *harness, _ string) {
	t.Helper()
	if code, _ := h.runJSON(t, "init", "--here", "--title", "demo task"); code != 0 {
		t.Fatalf("init setup failed: %d", code)
	}
	if code, _ := h.runJSON(t, "approve", "plan"); code != 0 {
		t.Fatalf("approve setup failed: %d", code)
	}
}

func buildSetup(steps int, kinds string) func(t *testing.T, h *harness, root string) {
	return func(t *testing.T, h *harness, root string) {
		t.Helper()
		setupApproved(t, h, root)
		argv := []string{"build", "start", "--branch", "feat/demo", "--steps", strconv.Itoa(steps)}
		if kinds != "" {
			argv = append(argv, "--step-kinds", kinds)
		}
		if code, _ := h.runJSON(t, argv...); code != 0 {
			t.Fatalf("build start setup failed: %d", code)
		}
	}
}

func writeEnvelope(t *testing.T, root string, findings bool, gaps []string) string {
	t.Helper()
	confirmed := []any{}
	if findings {
		confirmed = append(confirmed, map[string]any{
			"severity": "blocking", "dimension": "correctness", "file": "a.go", "line": 3,
			"claim": "a claim", "evidence": "evidence", "suggestedFix": "a fix",
		})
	}
	if gaps == nil {
		gaps = []string{}
	}
	payload := map[string]any{
		"confirmed": confirmed, "unresolved": []any{}, "rejected": []any{}, "dropped": []any{},
		"reviewers": []any{map[string]any{"label": "core", "verdict": "FINDINGS", "coverage": map[string]any{}}},
		"gaps":      gaps,
	}
	raw, err := json.Marshal(map[string]any{"summary": "ok", "result": payload})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "workflow-output.json")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func setupUndoable(t *testing.T, h *harness, root string) {
	t.Helper()
	initGit(t, root)
	h.env["CLAUDE_CONFIG_DIR"] = t.TempDir()
	writeFile(t, filepath.Join(root, "base.txt"), "base\n")
	writeFile(t, filepath.Join(root, ".gitignore"), ".we/\n")
	gitRun(t, root, "add", "base.txt", ".gitignore")
	gitRun(t, root, "commit", "-q", "-m", "init")
	gitRun(t, root, "checkout", "-qb", "feat/demo")
	setupApproved(t, h, root)
	if code, _ := h.runJSON(t, "build", "start", "--branch", "feat/demo", "--steps", "3", "--step-kinds", "build,user-review,build"); code != 0 {
		t.Fatalf("build start failed: %d", code)
	}
	if code, _ := h.runJSON(t, "build", "advance"); code != 0 {
		t.Fatalf("advance 1 failed: %d", code)
	}
	writeFile(t, filepath.Join(root, "work.txt"), "work\n")
	gitRun(t, root, "add", "work.txt")
	gitRun(t, root, "commit", "-q", "-m", "step 1 work")
	if code, _ := h.runJSON(t, "build", "advance"); code != 0 {
		t.Fatalf("advance 2 failed: %d", code)
	}
}

func setupAtUserReview(t *testing.T, h *harness, root string) {
	t.Helper()
	buildSetup(2, "build,user-review")(t, h, root)
	if code, _ := h.runJSON(t, "build", "advance"); code != 0 {
		t.Fatalf("advance setup failed: %d", code)
	}
}

func setupReadyToDone(t *testing.T, h *harness, root string) {
	t.Helper()
	buildSetup(1, "")(t, h, root)
	if code, _ := h.runJSON(t, "build", "advance"); code != 0 {
		t.Fatalf("advance setup failed: %d", code)
	}
}

func setupInit(t *testing.T, h *harness, _ string) {
	t.Helper()
	if code, _ := h.runJSON(t, "init", "--here", "--title", "demo task"); code != 0 {
		t.Fatalf("init setup failed: %d", code)
	}
}

func reviewResultArgs(findings bool, gaps []string, extra ...string) func(t *testing.T, root string) []string {
	return func(t *testing.T, root string) []string {
		args := []string{"review", "result", writeEnvelope(t, root, findings, gaps)}
		return append(args, extra...)
	}
}

func transitionFixtures() []transitionFixture {
	return []transitionFixture{
		{"init", "init", false, nil, fixedArgs("init", "--here", "--title", "demo task"), "settle the review schedule"},
		{"build start build", "build start", false, setupApproved, fixedArgs("build", "start", "--branch", "feat/demo", "--steps", "2"), "implement step 1, commit it"},
		{"build start into user review", "build start", false, setupApproved, fixedArgs("build", "start", "--branch", "feat/demo", "--steps", "2", "--step-kinds", "build,user-review"), "leave it uncommitted"},
		{"build start at user review", "build start", false, setupApproved, fixedArgs("build", "start", "--branch", "feat/demo", "--steps", "2", "--step-kinds", "user-review,build"), "tell the user what to review"},
		{"build start at agent review", "build start", false, setupApproved, fixedArgs("build", "start", "--branch", "feat/demo", "--steps", "2", "--step-kinds", "agent-review,build"), "run the review round"},
		{"build advance build to build", "build advance", false, buildSetup(2, ""), fixedArgs("build", "advance"), "implement step 2, commit it"},
		{"build advance build to user review", "build advance", false, buildSetup(2, "build,user-review"), fixedArgs("build", "advance"), "uncommitted changes"},
		{"build advance build to agent review", "build advance", false, buildSetup(2, "build,agent-review"), fixedArgs("build", "advance"), "run the review round"},
		{"build advance user review to build", "build advance", false, buildSetup(2, "user-review,build"), fixedArgs("build", "advance"), "implement step 2, commit it"},
		{"build advance closes agent review", "build advance", false, buildSetup(1, "agent-review"), fixedArgs("build", "advance"), "wrap up"},
		{"build advance closes build", "build advance", false, buildSetup(1, ""), fixedArgs("build", "advance"), "wrap up"},
		{"build advance inserts fix", "build advance", false, setupAtUserReview, fixedArgs("build", "advance", "--insert", "fix"), "implement step 2.1"},
		{"build prev", "build prev", true, setupUndoable, fixedArgs("build", "prev"), "uncommitted changes"},
		{"review result findings", "review result", false, nil, reviewResultArgs(true, nil), "disposition"},
		{"review result clean", "review result", false, nil, reviewResultArgs(false, nil), "clean round"},
		{"review result gaps", "review result", false, nil, reviewResultArgs(false, []string{"core"}), "a gap is never a clean round"},
		{"review result bucket", "review result", false, nil, reviewResultArgs(true, nil, "--bucket", "dropped"), "disposition"},
		{"done", "done", false, setupReadyToDone, fixedArgs("done"), "active time"},
		{"drop", "drop", false, setupInit, fixedArgs("drop", "--reason", "stopped"), "ExitPlanMode"},
	}
}

func TestEveryTransitionCarriesNextInBothModes(t *testing.T) {
	for _, fixture := range transitionFixtures() {
		for _, jsonMode := range []bool{true, false} {
			mode := "text"
			if jsonMode {
				mode = "json"
			}
			t.Run(fixture.name+"/"+mode, func(t *testing.T) {
				root := t.TempDir()
				if fixture.gitInit {
					// Setup initializes git itself so the branch state matches the fixture.
				}
				h := newHarness(t, root)
				if fixture.setup != nil {
					fixture.setup(t, h, root)
				}
				argv := fixture.argv(t, root)
				if jsonMode {
					code, payload := h.runJSON(t, argv...)
					if code != 0 {
						t.Fatalf("exit = %d", code)
					}
					next, _ := payload["next"].(string)
					if !strings.Contains(next, fixture.wantNext) {
						t.Fatalf("next = %q want substring %q", next, fixture.wantNext)
					}
					return
				}
				code, out, errOut := h.run(argv...)
				if code != 0 {
					t.Fatalf("exit = %d stderr=%q", code, errOut)
				}
				if !strings.HasPrefix(out, "next: ") || !strings.Contains(out, fixture.wantNext) {
					t.Fatalf("text output = %q want leading next with %q", out, fixture.wantNext)
				}
			})
		}
	}
}

func TestNextLineSurvivesTruncation(t *testing.T) {
	root := t.TempDir()
	path := writeEnvelope(t, root, true, nil)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]any
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	result := envelope["result"].(map[string]any)
	result["confirmed"].([]any)[0].(map[string]any)["claim"] = strings.Repeat("x", 20000)
	raw, err = json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, root)
	code, out, _ := h.run("review", "result", path)
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	if !strings.HasPrefix(out, "next: ") || !strings.Contains(out, "truncated") || !strings.Contains(out, "disposition") {
		t.Fatalf("bounded review output lost its next line: %q", out[:min(len(out), 200)])
	}
}

func TestUserReviewNextAfterFixAndAgentReview(t *testing.T) {
	root := t.TempDir()
	h := newHarness(t, root)
	buildSetup(1, "user-review")(t, h, root)
	if code, _ := h.runJSON(t, "build", "advance", "--insert", "fix,user-review"); code != 0 {
		t.Fatalf("insert failed: %d", code)
	}
	code, payload := h.runJSON(t, "build", "advance")
	if code != 0 {
		t.Fatalf("advance failed: %d", code)
	}
	next := payload["next"].(string)
	if !strings.Contains(next, "uncommitted changes") || strings.Contains(next, "commit any reviewed changes") {
		t.Fatalf("user review after fix next = %q", next)
	}

	root2 := t.TempDir()
	h2 := newHarness(t, root2)
	buildSetup(2, "agent-review,user-review")(t, h2, root2)
	code, payload = h2.runJSON(t, "build", "advance")
	if code != 0 {
		t.Fatalf("advance failed: %d", code)
	}
	next = payload["next"].(string)
	if !strings.Contains(next, "tell the user what to review") || strings.Contains(next, "uncommitted changes") {
		t.Fatalf("user review after agent review next = %q", next)
	}
}

func TestQueryAndRecordVerbsCarryNoNext(t *testing.T) {
	cases := []struct {
		name      string
		needsTask bool
		argv      []string
	}{
		{"status", true, []string{"status"}},
		{"settings", false, []string{"settings"}},
		{"statusline --status", false, []string{"statusline", "--status"}},
		{"tasklist", false, []string{"tasklist"}},
		{"allow --status", false, []string{"allow", "--status"}},
		{"approve", true, []string{"approve", "plan"}},
		{"plan-file", true, []string{"plan-file", "PLAN.md"}},
		{"activity", true, []string{"activity", "start"}},
	}
	for _, tc := range cases {
		for _, jsonMode := range []bool{true, false} {
			mode := "text"
			if jsonMode {
				mode = "json"
			}
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				root := t.TempDir()
				h := newHarness(t, root)
				if tc.needsTask {
					setupInit(t, h, root)
				}
				if jsonMode {
					code, payload := h.runJSON(t, tc.argv...)
					if code != 0 {
						t.Fatalf("exit = %d", code)
					}
					if _, ok := payload["next"]; ok {
						t.Fatalf("%v carries a next field: %v", tc.argv, payload)
					}
					return
				}
				code, out, errOut := h.run(tc.argv...)
				if code != 0 {
					t.Fatalf("exit = %d stderr=%q", code, errOut)
				}
				if strings.Contains(out, "next:") {
					t.Fatalf("%v text carries a next line: %q", tc.argv, out)
				}
			})
		}
	}
}
