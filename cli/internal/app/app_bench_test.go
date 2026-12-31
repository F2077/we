package app

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/F2077/we/cli/internal/git"
)

func benchApp(root string) *App {
	env := map[string]string{
		"CLAUDE_PROJECT_DIR": root,
		"CLAUDE_CONFIG_DIR":  filepath.Join(root, ".claude-config"),
	}
	return &App{
		In:      strings.NewReader(""),
		Out:     io.Discard,
		Err:     io.Discard,
		Getenv:  func(k string) string { return env[k] },
		Now:     func() time.Time { return time.Unix(1700000000, 0) },
		Getwd:   func() (string, error) { return root, nil },
		Git:     git.NewExec(),
		Version: "0.1.0",
	}
}

func BenchmarkRunStatusJSON(b *testing.B) {
	root := b.TempDir()
	a := benchApp(root)
	if code := a.Run([]string{"init", "--here", "--title", "demo task", "--json"}); code != 0 {
		b.Fatalf("init exit = %d", code)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := a.Run([]string{"status", "--json"}); code != 0 {
			b.Fatalf("status exit = %d", code)
		}
	}
}

func BenchmarkRunSettingsJSON(b *testing.B) {
	root := b.TempDir()
	a := benchApp(root)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := a.Run([]string{"settings", "--json"}); code != 0 {
			b.Fatalf("settings exit = %d", code)
		}
	}
}

func BenchmarkRunAllowStatusJSON(b *testing.B) {
	root := b.TempDir()
	a := benchApp(root)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := a.Run([]string{"allow", "--status", "--json"}); code != 0 {
			b.Fatalf("allow status exit = %d", code)
		}
	}
}

func BenchmarkRunReviewResultJSON(b *testing.B) {
	root := b.TempDir()
	a := benchApp(root)
	finding := map[string]any{"severity": "blocking", "dimension": "correctness", "file": "a.py", "line": 3,
		"claim": strings.Repeat("claim text ", 8), "evidence": "evidence", "suggestedFix": "a fix"}
	payload := map[string]any{"reviewers": []any{map[string]any{"label": "core", "verdict": "FINDINGS"}}, "gaps": []any{}}
	for _, bucket := range []string{"confirmed", "unresolved", "rejected", "dropped"} {
		list := make([]any, 0, 10)
		for i := 0; i < 10; i++ {
			f := map[string]any{}
			for k, v := range finding {
				f[k] = v
			}
			list = append(list, f)
		}
		payload[bucket] = list
	}
	raw, err := json.Marshal(map[string]any{"result": payload})
	if err != nil {
		b.Fatal(err)
	}
	path := filepath.Join(root, "workflow-output.json")
	if err := os.WriteFile(path, raw, 0644); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := a.Run([]string{"review", "result", path, "--json"}); code != 0 {
			b.Fatalf("review result exit = %d", code)
		}
	}
}
