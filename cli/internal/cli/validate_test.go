package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
)

func TestInvalidChoiceSuggestion(t *testing.T) {
	err := invalidChoice("phase", "pln", []string{"plan"})
	if err.Code != errs.ExitUsage {
		t.Fatalf("code = %d", err.Code)
	}
	if !strings.Contains(err.Message, "did you mean: plan?") {
		t.Fatalf("missing suggestion: %q", err.Message)
	}
}

func TestAppendFlagSuggestion(t *testing.T) {
	root := &cobra.Command{Use: "we"}
	root.Flags().String("branch", "", "")
	root.Flags().Int("steps", 0, "")
	msg := AppendFlagSuggestion(root, "unknown flag: --brnch")
	if !strings.Contains(msg, "did you mean: --branch?") {
		t.Fatalf("missing flag suggestion: %q", msg)
	}
	if same := AppendFlagSuggestion(root, "unknown flag: --branch"); same != "unknown flag: --branch" {
		t.Fatalf("known flag must not be suggested: %q", same)
	}
}

func TestExactArgs(t *testing.T) {
	check := exactArgs(1, "file")
	if err := check(nil, []string{"a"}); err != nil {
		t.Fatalf("valid args rejected: %v", err)
	}
	if err := check(nil, nil); err == nil {
		t.Fatal("missing arg must fail")
	}
	if err := check(nil, []string{"a", "b"}); err == nil {
		t.Fatal("extra arg must fail")
	}
}

func TestSimilarityClosestContains(t *testing.T) {
	if similarity("plan", "plan") != 1 {
		t.Fatal("identical strings must score 1")
	}
	if similarity("", "") != 1 {
		t.Fatal("empty strings must score 1")
	}
	if got := closest("pla", []string{"plan"}); got != "plan" {
		t.Fatalf("closest = %q", got)
	}
	if got := closest("zzzzzz", []string{"plan"}); got != "" {
		t.Fatalf("unrelated closest = %q", got)
	}
	if !contains([]string{"a", "b"}, "b") || contains([]string{"a"}, "c") {
		t.Fatal("contains wrong")
	}
}

func TestInvalidCommandSuggestion(t *testing.T) {
	err := invalidCommand("statu", rootCommands)
	if err.Code != errs.ExitUsage || err.Name != "UsageError" || err.Remedy == "" {
		t.Fatalf("metadata wrong: %+v", err)
	}
	if !strings.Contains(err.Message, "did you mean: status?") {
		t.Fatalf("message = %q", err.Message)
	}
	if noSuggest := invalidCommand("zzzzzz", rootCommands); strings.Contains(noSuggest.Message, "did you mean") {
		t.Fatalf("unexpected suggestion: %q", noSuggest.Message)
	}
}

func TestAppendFlagSuggestionNested(t *testing.T) {
	root := &cobra.Command{Use: "we"}
	build := &cobra.Command{Use: "build"}
	start := &cobra.Command{Use: "start"}
	start.Flags().String("step-kinds", "", "")
	build.AddCommand(start)
	root.AddCommand(build)
	msg := AppendFlagSuggestion(root, "unknown flag: --step-kind")
	if !strings.Contains(msg, "did you mean: --step-kinds?") {
		t.Fatalf("nested flag suggestion missing: %q", msg)
	}
	if plain := AppendFlagSuggestion(root, "some other error"); plain != "some other error" {
		t.Fatalf("non-flag message changed: %q", plain)
	}
	if far := AppendFlagSuggestion(root, "unknown flag: --zzzzzz"); far != "unknown flag: --zzzzzz" {
		t.Fatalf("far flag message changed: %q", far)
	}
}

func TestNewRootCommandSurface(t *testing.T) {
	root := NewRoot(&Context{Version: "0.1.0"})
	names := map[string]bool{}
	for _, sub := range root.Commands() {
		names[sub.Name()] = true
	}
	for _, want := range rootCommands {
		if !names[want] {
			t.Fatalf("command %q missing from root", want)
		}
	}
	if root.PersistentFlags().Lookup("json") == nil {
		t.Fatal("root --json persistent flag missing")
	}
	if root.Flags().Lookup("full") != nil {
		t.Fatal("root must not accept --full")
	}
	if root.Flags().Lookup("version") == nil {
		t.Fatal("root --version flag missing")
	}
	buildCmd, _, err := root.Find([]string{"build"})
	if err != nil || buildCmd.Name() != "build" || buildCmd.PersistentFlags().Lookup("full") == nil {
		t.Fatalf("build command wrong: %v %v", buildCmd, err)
	}
	startCmd, _, err := root.Find([]string{"build", "start"})
	if err != nil || startCmd.Name() != "start" {
		t.Fatalf("build start lookup: %v %v", startCmd, err)
	}
	for _, flag := range []string{"branch", "steps", "step-kinds"} {
		if startCmd.Flags().Lookup(flag) == nil {
			t.Fatalf("build start --%s missing", flag)
		}
	}
	advanceCmd, _, _ := root.Find([]string{"build", "advance"})
	if advanceCmd.Flags().Lookup("insert") == nil {
		t.Fatal("build advance --insert missing")
	}
	resultCmd, _, _ := root.Find([]string{"review", "result"})
	for _, flag := range []string{"compact", "bucket", "out"} {
		if resultCmd.Flags().Lookup(flag) == nil {
			t.Fatalf("review result --%s missing", flag)
		}
	}
	initCmd, _, _ := root.Find([]string{"init"})
	for _, flag := range []string{"title", "here", "intent", "intent-file"} {
		if initCmd.Flags().Lookup(flag) == nil {
			t.Fatalf("init --%s missing", flag)
		}
	}
}

func BenchmarkClosest(b *testing.B) {
	for i := 0; i < b.N; i++ {
		closest("statuz", rootCommands)
	}
}

func BenchmarkNewRoot(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewRoot(&Context{Version: "0.1.0"})
	}
}
