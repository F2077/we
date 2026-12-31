package repo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	out, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestRootAndFiles(t *testing.T) {
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		".claude-plugin/marketplace.json": "{}",
		"cli/go.mod":                      "module example.test/cli\n",
		"docs/one.md":                     "one\n",
		"docs/two.md":                     "two\n",
	})
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	got, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	if resolved(t, got) != resolved(t, root) {
		t.Fatalf("Root = %q want %q", got, root)
	}
	text, err := ReadString(root, "docs/one.md")
	if err != nil || text != "one\n" {
		t.Fatalf("ReadString = %q err=%v", text, err)
	}
	matches, err := Glob(root, "docs/*.md")
	if err != nil || len(matches) != 2 {
		t.Fatalf("Glob = %v err=%v", matches, err)
	}
}

func TestRootNotFound(t *testing.T) {
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	if _, err := Root(); err == nil || !strings.Contains(err.Error(), "repository root not found") {
		t.Fatalf("Root error = %v", err)
	}
}
