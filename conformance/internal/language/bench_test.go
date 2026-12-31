package language

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkVerify(b *testing.B) {
	root := b.TempDir()
	files := map[string]string{
		"docs/guide.md":                strings.Repeat("English prose line with several words.\n", 20),
		"README.zh-CN.md":              "\u4e2d\u6587\u6587\u6863\n",
		"README.md":                    "**English** | [\u7b80\u4f53\u4e2d\u6587](./README.zh-CN.md)\n",
		"cli/internal/git/git_test.go": "name := \"\u65b0\u6587\u4ef6.txt\"\n",
	}
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Verify(root); err != nil {
			b.Fatal(err)
		}
	}
}
