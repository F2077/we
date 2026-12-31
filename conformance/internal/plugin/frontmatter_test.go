package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTree(t testing.TB, root string, files map[string]string) {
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

func TestParseFrontmatter(t *testing.T) {
	text := "---\nname: demo\ndescription: \"quoted: value\"\n# comment\n\nuser-invocable: false\n---\nbody\n"
	pairs, ok := parseFrontmatter(text)
	if !ok {
		t.Fatal("valid frontmatter was rejected")
	}
	if len(pairs) != 3 {
		t.Fatalf("pairs = %v", pairs)
	}
	data := frontmatterMap(pairs)
	if data["name"] != "demo" || data["description"] != `"quoted: value"` || data["user-invocable"] != "false" {
		t.Fatalf("data = %v", data)
	}
	if got := unquotedScalar(data["description"]); got != "quoted: value" {
		t.Fatalf("unquotedScalar = %q", got)
	}
	if _, ok := parseFrontmatter("no frontmatter"); ok {
		t.Fatal("missing frontmatter accepted")
	}
	if _, ok := parseFrontmatter("---\nname: demo\n"); ok {
		t.Fatal("unclosed frontmatter accepted")
	}
}
