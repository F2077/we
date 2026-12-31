package plugin

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStatuslineMarks(t *testing.T) {
	root := t.TempDir()
	source := "package statusline\n\nconst (\n\tbuildMark = \"\\u25cf\"\n\tfixMark = \"\\u21ba\"\n\tuserReviewMark = \"\\u25c7\"\n\tagentReviewMark = \"\\u25c6\"\n)\n"
	writeTree(t, root, map[string]string{"cli/internal/statusline/statusline.go": source})
	marks, err := statuslineMarks(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"buildMark": "\u25cf", "fixMark": "\u21ba", "userReviewMark": "\u25c7", "agentReviewMark": "\u25c6",
	}
	for key, value := range want {
		if marks[key] != value {
			t.Fatalf("%s = %q want %q", key, marks[key], value)
		}
	}

	rootBad := t.TempDir()
	writeTree(t, rootBad, map[string]string{"cli/internal/statusline/statusline.go": "package statusline\n"})
	if _, err := statuslineMarks(rootBad); err == nil || !strings.Contains(err.Error(), "statusline.go has no") {
		t.Fatalf("missing marks = %v", err)
	}
}

func validHooks() map[string]any {
	command := func(arg string) []map[string]any {
		return []map[string]any{{"type": "command", "command": `bash "$CLAUDE_PLUGIN_ROOT/hooks/dispatch.sh" ` + arg}}
	}
	return map[string]any{
		"hooks": map[string]any{
			"PreToolUse": []map[string]any{
				{"matcher": "ExitPlanMode", "hooks": command("plan-exit")},
				{"matcher": "Bash|PowerShell", "hooks": command("approval-guard")},
				{"matcher": "AskUserQuestion|ExitPlanMode", "hooks": command("activity pause")},
			},
			"PostToolUse": []map[string]any{
				{"matcher": "ExitPlanMode", "hooks": command("record-plan-approval")},
				{"matcher": "AskUserQuestion|ExitPlanMode", "hooks": command("activity resume")},
			},
			"UserPromptSubmit":    []map[string]any{{"hooks": command("activity start")}},
			"Stop":                []map[string]any{{"hooks": command("activity stop")}},
			"UserPromptExpansion": []map[string]any{{"matcher": "we:next", "hooks": command("next-prompt")}},
			"SessionStart":        []map[string]any{{"matcher": "startup|resume|clear|compact|fork", "hooks": command("session-start")}},
		},
	}
}

func hooksJSON(t *testing.T, manifest map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestVerifyHooks(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"plugins/we/hooks/hooks.json": hooksJSON(t, validHooks())})
	if err := VerifyHooks(root); err != nil {
		t.Fatalf("valid hooks rejected: %v", err)
	}

	rootMissing := t.TempDir()
	writeTree(t, rootMissing, map[string]string{"plugins/we/hooks/hooks.json": hooksJSON(t, map[string]any{"hooks": map[string]any{}})})
	if err := VerifyHooks(rootMissing); err == nil || !strings.Contains(err.Error(), "has no PreToolUse hook") {
		t.Fatalf("missing hook = %v", err)
	}

	rootWrong := t.TempDir()
	manifest := validHooks()
	hooks := manifest["hooks"].(map[string]any)
	stop := hooks["Stop"].([]map[string]any)
	stop[0]["hooks"] = []map[string]any{{"type": "command", "command": "bash dispatch.sh wrong"}}
	writeTree(t, rootWrong, map[string]string{"plugins/we/hooks/hooks.json": hooksJSON(t, manifest)})
	if err := VerifyHooks(rootWrong); err == nil || !strings.Contains(err.Error(), "want dispatch.sh") {
		t.Fatalf("wrong command = %v", err)
	}
}

func validPluginDocs() map[string]string {
	return map[string]string{
		"plugins/we/commands/next.md":              "disable-model-invocation: true\nreviewed_head\n",
		"plugins/we/commands/prev.md":              "disable-model-invocation: true\n",
		"plugins/we/commands/drop.md":              "disable-model-invocation: true\n",
		"plugins/we/commands/do.md":                "shadowed\n",
		"plugins/we/skills/setup/SKILL.md":         "shadowed\n",
		"plugins/we/skills/we/SKILL.md":            "`\u25cf` build `\u21ba` fix `\u25c7` user-review `\u25c6` agent-review reviewed_head\n",
		"plugins/we/skills/we/references/build.md": "`\u25cf` build `\u21ba` fix `\u25c7` user-review `\u25c6` agent-review\n",
		"plugins/we/skills/we/references/plan.md":  "`\u25cf` build `\u25c7` user-review `\u25c6` agent-review\n",
		"cli/internal/statusline/statusline.go":    "package statusline\n\nconst (\n\tbuildMark = \"\\u25cf\"\n\tfixMark = \"\\u21ba\"\n\tuserReviewMark = \"\\u25c7\"\n\tagentReviewMark = \"\\u25c6\"\n)\n",
	}
}

func TestVerifyUserOnlyCommands(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validPluginDocs())
	if err := VerifyUserOnlyCommands(root); err != nil {
		t.Fatalf("valid docs rejected: %v", err)
	}
	writeTree(t, root, map[string]string{"plugins/we/skills/we/SKILL.md": "run we approve\n"})
	if err := VerifyUserOnlyCommands(root); err == nil || !strings.Contains(err.Error(), "must not instruct") {
		t.Fatalf("approve mention = %v", err)
	}
}

func TestVerifyRoutingAndSymbols(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validPluginDocs())
	if err := VerifyRoutingAndSymbols(root); err != nil {
		t.Fatalf("valid docs rejected: %v", err)
	}

	rootNoShadow := t.TempDir()
	files := validPluginDocs()
	files["plugins/we/commands/do.md"] = "no mention\n"
	writeTree(t, rootNoShadow, files)
	if err := VerifyRoutingAndSymbols(rootNoShadow); err == nil || !strings.Contains(err.Error(), "shadowed") {
		t.Fatalf("missing shadowed mention = %v", err)
	}

	rootOldMarker := t.TempDir()
	files = validPluginDocs()
	files["plugins/we/skills/we/references/plan.md"] += "[user review]\n"
	writeTree(t, rootOldMarker, files)
	if err := VerifyRoutingAndSymbols(rootOldMarker); err == nil || !strings.Contains(err.Error(), "old review markers") {
		t.Fatalf("old marker = %v", err)
	}
}
