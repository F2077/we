package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

type hookEntry struct {
	Matcher string `json:"matcher"`
	Hooks   []struct {
		Type    string `json:"type"`
		Command string `json:"command"`
	} `json:"hooks"`
}

func VerifyHooks(root string) error {
	raw, err := repo.Read(root, "plugins/we/hooks/hooks.json")
	if err != nil {
		return err
	}
	var manifest struct {
		Hooks map[string][]hookEntry `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return fmt.Errorf("hooks.json: %w", err)
	}
	commands := map[string]string{}
	for event, entries := range manifest.Hooks {
		for _, entry := range entries {
			for _, hook := range entry.Hooks {
				commands[event+"|"+entry.Matcher] = hook.Command
			}
		}
	}
	expected := []struct {
		event, matcher, arg string
	}{
		{"PreToolUse", "ExitPlanMode", "plan-exit"},
		{"PreToolUse", "Bash|PowerShell", "approval-guard"},
		{"PreToolUse", "AskUserQuestion|ExitPlanMode", "activity pause"},
		{"PostToolUse", "ExitPlanMode", "record-plan-approval"},
		{"PostToolUse", "AskUserQuestion|ExitPlanMode", "activity resume"},
		{"UserPromptSubmit", "", "activity start"},
		{"Stop", "", "activity stop"},
		{"UserPromptExpansion", "we:next", "next-prompt"},
		{"SessionStart", "startup|resume|clear|compact|fork", "session-start"},
	}
	var problems []error
	for _, want := range expected {
		command, ok := commands[want.event+"|"+want.matcher]
		if !ok {
			problems = append(problems, fmt.Errorf("hooks.json has no %s hook for %q", want.event, want.matcher))
			continue
		}
		if !strings.Contains(command, `"$CLAUDE_PLUGIN_ROOT/hooks/dispatch.sh" `+want.arg) {
			problems = append(problems, fmt.Errorf("%s %q command = %q, want dispatch.sh %q", want.event, want.matcher, command, want.arg))
		}
	}
	return errors.Join(problems...)
}

func VerifyUserOnlyCommands(root string) error {
	var problems []error
	for _, name := range []string{"next", "prev", "drop"} {
		text, err := repo.ReadString(root, "plugins/we/commands/"+name+".md")
		if err != nil {
			return err
		}
		if !strings.Contains(text, "disable-model-invocation: true") {
			problems = append(problems, fmt.Errorf("commands/%s.md must disable model invocation", name))
		}
	}
	flow, err := repo.ReadString(root, "plugins/we/skills/we/SKILL.md")
	if err != nil {
		return err
	}
	if strings.Contains(flow, "we approve") {
		problems = append(problems, errors.New("the flow skill must not instruct the agent to run we approve"))
	}
	if strings.Contains(flow, "we drop") {
		problems = append(problems, errors.New("the flow skill must not instruct the agent to run we drop"))
	}
	return errors.Join(problems...)
}

func statuslineMarks(root string) (map[string]string, error) {
	path := filepath.Join(root, "cli", "internal", "statusline", "statusline.go")
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, err
	}
	want := map[string]bool{"buildMark": true, "fixMark": true, "userReviewMark": true, "agentReviewMark": true}
	marks := map[string]string{}
	ast.Inspect(file, func(node ast.Node) bool {
		decl, ok := node.(*ast.GenDecl)
		if !ok || decl.Tok != token.CONST {
			return true
		}
		for _, spec := range decl.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range valueSpec.Names {
				if !want[name.Name] || i >= len(valueSpec.Values) {
					continue
				}
				lit, ok := valueSpec.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				if err == nil {
					marks[name.Name] = value
				}
			}
		}
		return true
	})
	for key := range want {
		if marks[key] == "" {
			return nil, fmt.Errorf("statusline.go has no string constant %s", key)
		}
	}
	return marks, nil
}

func VerifyRoutingAndSymbols(root string) error {
	var problems []error
	for _, rel := range []string{"plugins/we/commands/next.md", "plugins/we/skills/we/SKILL.md"} {
		text, err := repo.ReadString(root, rel)
		if err != nil {
			return err
		}
		if !strings.Contains(text, "reviewed_head") {
			problems = append(problems, fmt.Errorf("%s routes agent review without the reviewed_head condition", rel))
		}
	}
	for _, rel := range []string{"plugins/we/skills/setup/SKILL.md", "plugins/we/commands/do.md"} {
		text, err := repo.ReadString(root, rel)
		if err != nil {
			return err
		}
		if !strings.Contains(text, "shadowed") {
			problems = append(problems, fmt.Errorf("%s does not mention the shadowed status line state", rel))
		}
	}
	marks, err := statuslineMarks(root)
	if err != nil {
		return err
	}
	kinds := map[string]string{
		"build":        marks["buildMark"],
		"fix":          marks["fixMark"],
		"user-review":  marks["userReviewMark"],
		"agent-review": marks["agentReviewMark"],
	}
	flow, err := repo.ReadString(root, "plugins/we/skills/we/SKILL.md")
	if err != nil {
		return err
	}
	build, err := repo.ReadString(root, "plugins/we/skills/we/references/build.md")
	if err != nil {
		return err
	}
	plan, err := repo.ReadString(root, "plugins/we/skills/we/references/plan.md")
	if err != nil {
		return err
	}
	for kind, mark := range kinds {
		if !strings.Contains(flow, "`"+mark+"` "+kind) {
			problems = append(problems, fmt.Errorf("we skill does not use the statusline symbol %q for %s", mark, kind))
		}
		if !strings.Contains(build, "`"+mark+"` "+kind) {
			problems = append(problems, fmt.Errorf("build.md does not use the statusline symbol %q for %s", mark, kind))
		}
	}
	for _, kind := range []string{"build", "user-review", "agent-review"} {
		if !strings.Contains(plan, "`"+kinds[kind]+"` "+kind) {
			problems = append(problems, fmt.Errorf("plan.md does not use the statusline symbol for %s", kind))
		}
	}
	for _, text := range []string{plan, build} {
		if strings.Contains(text, "[user review]") || strings.Contains(text, "[agent review]") {
			problems = append(problems, errors.New("plan.md or build.md uses the old review markers"))
		}
	}
	return errors.Join(problems...)
}
