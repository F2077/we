package plugin

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

var commandMentionPattern = regexp.MustCompile("`we ([a-z][a-z-]*(?: [a-z][a-z-]*)?)")

func proseFiles(root string) ([]string, error) {
	var files []string
	patterns := []string{
		"plugins/we/skills/*/SKILL.md",
		"plugins/we/skills/*/references/*.md",
		"plugins/we/commands/*.md",
	}
	for _, pattern := range patterns {
		matches, err := repo.Glob(root, pattern)
		if err != nil {
			return nil, err
		}
		files = append(files, matches...)
	}
	return files, nil
}

// VerifyProse checks that every command mentioned in the plugin prose exists in
// the CLI command tree.
func VerifyProse(root string, commandPaths map[string]bool) error {
	files, err := proseFiles(root)
	if err != nil {
		return err
	}
	var problems []error
	for _, path := range files {
		rel, _ := filepath.Rel(root, path)
		text, err := repo.Read(root, filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		for _, match := range commandMentionPattern.FindAllStringSubmatch(string(text), -1) {
			mention := match[1]
			found := false
			for candidate := range commandPaths {
				if mention == candidate || strings.HasPrefix(mention, candidate+" ") {
					found = true
					break
				}
			}
			if !found {
				problems = append(problems, fmt.Errorf("%s names 'we %s', which the CLI does not have", filepath.ToSlash(rel), mention))
			}
		}
	}
	return errors.Join(problems...)
}
