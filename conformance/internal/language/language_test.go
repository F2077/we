package language

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string][]byte) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestVerify(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string][]byte{
		"docs/guide.md":                []byte("English prose only.\n"),
		"README.zh-CN.md":              []byte("\u4e2d\u6587\u6587\u6863\n"),
		"README.md":                    []byte("**English** | [\u7b80\u4f53\u4e2d\u6587](./README.zh-CN.md)\n"),
		"plugins/we/bin/we":            {0x7f, 'E', 'L', 'F', 0x00, 0xff},
		"coverage.out":                 []byte("\u4e2d\u6587\u8986\u76d6\u7387\n"),
		".remember/note.md":            []byte("\u4e2d\u6587\n"),
		"notes.test":                   []byte("\u4e2d\u6587\n"),
		"cli/internal/git/git_test.go": []byte("name := \"\u65b0\u6587\u4ef6.txt\"\n"),
	})
	if err := Verify(root); err != nil {
		t.Fatalf("allowed fixture rejected: %v", err)
	}

	bad := t.TempDir()
	writeTree(t, bad, map[string][]byte{
		"docs/guide.md": []byte("line one\ncontains \u4e2d\u6587 prose\n"),
	})
	err := Verify(bad)
	if err == nil || !strings.Contains(err.Error(), "docs/guide.md:2") || !strings.Contains(err.Error(), "non-English character") {
		t.Fatalf("violation = %v", err)
	}

	punctuation := t.TempDir()
	writeTree(t, punctuation, map[string][]byte{
		"docs/guide.md": []byte("ends with \u3002\n"),
	})
	if err := Verify(punctuation); err == nil {
		t.Fatal("CJK punctuation accepted")
	}
}
