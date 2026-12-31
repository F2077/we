// Package language enforces the repository language policy: English text with
// explicit exceptions for the Chinese README, language-switcher labels, user
// trigger phrases, and test inputs.
package language

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

var skipFiles = map[string]bool{
	"README.zh-CN.md": true,
}

// allowedTokens lists the non-English tokens permitted in otherwise English
// files. Literals use escapes so this package itself contains no non-English text.
var allowedTokens = map[string][]string{
	"README.md": {"\u7b80\u4f53\u4e2d\u6587"},
	".claude/skills/pr-release/SKILL.md": {
		"\u5f00 PR",
		"\u76ef PR",
		"\u5408\u4e86\u53d1\u7248",
		"tag \u4e00\u4e0b",
	},
	"cli/internal/app/app_more_test.go":          {"\u4e2d\u6587\u6807\u9898"},
	"cli/internal/git/git_test.go":               {"\u65b0\u6587\u4ef6.txt"},
	"cli/internal/review/review_test.go":         {"\u4e2d"},
	"cli/internal/statusline/service_test.go":    {"\u4e00\u4e2a\u975e\u5e38\u957f\u7684\u4e2d\u6587\u5206\u652f\u540d\u79f0"},
	"cli/internal/statusline/statusline_test.go": {"\u4e2d\u6587", "\u4e2d"},
}

func nonEnglishRune(r rune) bool {
	if unicode.Is(unicode.Han, r) {
		return true
	}
	return (r >= 0x3000 && r <= 0x303f) || (r >= 0xff00 && r <= 0xffef)
}

func Verify(root string) error {
	var problems []error
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			switch rel {
			case ".git", ".remember", ".we", "plugins/we/bin":
				return filepath.SkipDir
			}
			return nil
		}
		if rel == ".claude/settings.local.json" || strings.HasSuffix(rel, ".test") || strings.HasSuffix(rel, ".out") {
			return nil
		}
		if skipFiles[rel] {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			return nil
		}
		allowed := allowedTokens[rel]
		for i, line := range strings.Split(string(data), "\n") {
			cleaned := line
			for _, token := range allowed {
				cleaned = strings.ReplaceAll(cleaned, token, "")
			}
			for _, r := range cleaned {
				if nonEnglishRune(r) {
					problems = append(problems, fmt.Errorf("%s:%d: non-English character %q", rel, i+1, r))
					break
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return errors.Join(problems...)
}
