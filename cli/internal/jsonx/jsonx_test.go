package jsonx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMarshalLineAndIndent(t *testing.T) {
	value := map[string]any{"html": "<a>&</a>", "n": 1}
	line, err := MarshalLine(value)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(line), "\n") || strings.Count(string(line), "\n") != 1 {
		t.Fatalf("line must be a single line with trailing newline: %q", line)
	}
	if !strings.Contains(string(line), "<a>&</a>") {
		t.Fatalf("HTML characters must not be escaped: %q", line)
	}
	indent, err := MarshalIndent(value)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(indent), "\n  ") {
		t.Fatalf("indent output missing indentation: %q", indent)
	}
}

func TestWriteFiles(t *testing.T) {
	root := t.TempDir()
	linePath := filepath.Join(root, "line.json")
	indentPath := filepath.Join(root, "indent.json")
	if err := WriteLine(linePath, map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if err := WriteIndent(indentPath, map[string]any{"a": 1}); err != nil {
		t.Fatal(err)
	}
	line, _ := os.ReadFile(linePath)
	if strings.TrimSpace(string(line)) != `{"a":1}` {
		t.Fatalf("line file = %q", line)
	}
	indent, _ := os.ReadFile(indentPath)
	if !strings.Contains(string(indent), "\n  \"a\": 1\n") {
		t.Fatalf("indent file = %q", indent)
	}
}

func TestDecodeStrict(t *testing.T) {
	v, err := DecodeStrict([]byte(`{"schema": 1}`))
	if err != nil {
		t.Fatal(err)
	}
	m := v.(map[string]any)
	if _, ok := m["schema"].(json.Number); !ok {
		t.Fatalf("numbers must decode as json.Number, got %T", m["schema"])
	}
	if _, err := DecodeStrict([]byte(`{} {}`)); err == nil {
		t.Fatal("trailing data must error")
	}
	if _, err := DecodeStrict([]byte(`{`)); err == nil {
		t.Fatal("invalid JSON must error")
	}
}

func BenchmarkMarshalIndent(b *testing.B) {
	value := map[string]any{
		"schema": 1, "id": "abc123def456", "title": "demo task", "intent": strings.Repeat("x", 200),
		"phase": "build", "plan_approved": true, "branch": "feat/demo", "cursor": 3, "reviewed_head": "deadbeef",
		"steps": []map[string]any{
			{"label": "1", "kind": "build", "base_head": "aaa", "closed_head": "bbb", "closed_action": "advance"},
			{"label": "2", "kind": "user-review", "base_head": "bbb", "closed_head": "", "closed_action": ""},
		},
	}
	for i := 0; i < b.N; i++ {
		if _, err := MarshalIndent(value); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeStrict(b *testing.B) {
	raw := []byte(`{"schema":1,"id":"abc123def456","title":"demo task","intent":"","phase":"build","plan_file":"","plan_approved":true,"branch":"feat/demo","steps":[{"label":"1","kind":"build","base_head":"a","base_reviewed_head":"","closed_head":"b","closed_action":"advance"}],"cursor":1,"reviewed_head":""}`)
	for i := 0; i < b.N; i++ {
		if _, err := DecodeStrict(raw); err != nil {
			b.Fatal(err)
		}
	}
}
