package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Files whose Chinese text is expected and never checked.
var languageSkipFiles = map[string]bool{
	"README.zh-CN.md": true,
}

// Chinese tokens allowed in otherwise English files, with the reason each exists.
// Literals use escapes so this fixture itself stays free of non-English text.
var languageAllowed = map[string][]string{
	// Language switcher label using the language's own name.
	"README.md": {"\u7b80\u4f53\u4e2d\u6587"},
	// Chinese trigger phrases that make the skill fire on the user's own words.
	".claude/skills/pr-release/SKILL.md": {
		"\u5f00 PR",
		"\u76ef PR",
		"\u5408\u4e86\u53d1\u7248",
		"tag \u4e00\u4e0b",
	},
	// Test inputs covering Chinese titles, paths and rune handling.
	"cli/internal/app/app_more_test.go":          {"\u4e2d\u6587\u6807\u9898"},
	"cli/internal/git/git_test.go":               {"\u65b0\u6587\u4ef6.txt"},
	"cli/internal/review/review_test.go":         {"\u4e2d"},
	"cli/internal/statusline/service_test.go":    {"\u4e00\u4e2a\u975e\u5e38\u957f\u7684\u4e2d\u6587\u5206\u652f\u540d\u79f0"},
	"cli/internal/statusline/statusline_test.go": {"\u4e2d\u6587", "\u4e2d"},
}

func languageRepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func nonEnglishRune(r rune) bool {
	if unicode.Is(unicode.Han, r) {
		return true
	}
	return (r >= 0x3000 && r <= 0x303f) || (r >= 0xff00 && r <= 0xffef)
}

func TestRepositoryLanguage(t *testing.T) {
	root := languageRepoRoot(t)
	var violations []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			switch rel {
			case ".git", ".remember", ".we", "plugins/we/bin":
				return filepath.SkipDir
			}
			return nil
		}
		if rel == ".claude/settings.local.json" || strings.HasSuffix(rel, ".test") || strings.HasSuffix(rel, ".out") {
			return nil
		}
		if languageSkipFiles[rel] {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		allowed := languageAllowed[rel]
		for i, line := range strings.Split(string(data), "\n") {
			cleaned := line
			for _, token := range allowed {
				cleaned = strings.ReplaceAll(cleaned, token, "")
			}
			for _, r := range cleaned {
				if nonEnglishRune(r) {
					violations = append(violations, fmt.Sprintf("%s:%d: non-English character %q", rel, i+1, r))
					break
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) > 0 {
		t.Fatalf("repository language check failed; keep English except allowed fixtures:\n%s", strings.Join(violations, "\n"))
	}
}
