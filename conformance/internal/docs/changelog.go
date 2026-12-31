// Package docs verifies repository documentation contracts: CHANGELOG shape and
// exit-code documentation agreement with the CLI source.
package docs

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

type changelogSection struct {
	name  string
	date  string
	notes string
}

var changelogHeading = regexp.MustCompile(`^## \[([^\]]+)\](?: - (\d{4}-\d{2}-\d{2}))?$`)

func parseChangelog(text string) []changelogSection {
	lines := strings.Split(text, "\n")
	var sections []changelogSection
	var current *changelogSection
	var noteLines []string
	flush := func() {
		if current == nil {
			return
		}
		current.notes = strings.TrimSpace(strings.Join(noteLines, "\n"))
		sections = append(sections, *current)
		current = nil
		noteLines = nil
	}
	for _, line := range lines {
		if match := changelogHeading.FindStringSubmatch(line); match != nil {
			flush()
			current = &changelogSection{name: match[1], date: match[2]}
			continue
		}
		if current != nil {
			noteLines = append(noteLines, line)
		}
	}
	flush()
	return sections
}

func versionParts(v string) ([3]int, error) {
	var parts [3]int
	fields := strings.Split(v, ".")
	if len(fields) != 3 {
		return parts, fmt.Errorf("version %q is not three numeric parts", v)
	}
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return parts, fmt.Errorf("version %q: %w", v, err)
		}
		parts[i] = n
	}
	return parts, nil
}

func compareVersions(a, b [3]int) int {
	for i := range a {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

func VerifyChangelog(root string) error {
	text, err := repo.ReadString(root, "CHANGELOG.md")
	if err != nil {
		return err
	}
	var problems []error
	if !strings.HasPrefix(text, "# Changelog\n") || !strings.Contains(text, "keepachangelog.com") || !strings.Contains(text, "semver.org") {
		problems = append(problems, errors.New("CHANGELOG.md does not follow Keep a Changelog"))
	}
	sections := parseChangelog(text)
	if len(sections) == 0 || sections[0].name != "Unreleased" || sections[0].date != "" {
		problems = append(problems, errors.New("CHANGELOG.md must start with an Unreleased section"))
	}
	allowedGroups := map[string]bool{
		"Added": true, "Changed": true, "Deprecated": true, "Removed": true, "Fixed": true, "Security": true,
	}
	var versions [][3]int
	var dates []string
	for _, section := range sections[1:] {
		if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(section.date) {
			problems = append(problems, fmt.Errorf("section %q has no ISO date", section.name))
		}
		parts, err := versionParts(section.name)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		versions = append(versions, parts)
		dates = append(dates, section.date)
		if section.notes == "" {
			problems = append(problems, fmt.Errorf("released section %q is empty", section.name))
		}
	}
	for i := 1; i < len(versions); i++ {
		if compareVersions(versions[i-1], versions[i]) < 0 {
			problems = append(problems, errors.New("changelog versions are not newest first"))
		}
	}
	for i := 1; i < len(dates); i++ {
		if dates[i-1] < dates[i] {
			problems = append(problems, errors.New("changelog dates are not newest first"))
		}
	}
	for _, match := range regexp.MustCompile(`(?m)^### (.+)$`).FindAllStringSubmatch(text, -1) {
		if !allowedGroups[match[1]] {
			problems = append(problems, fmt.Errorf("CHANGELOG.md uses unknown group %q", match[1]))
		}
	}
	rawVersion, err := repo.ReadString(root, "cli/internal/version/VERSION")
	if err != nil {
		return err
	}
	current, err := versionParts(strings.TrimSpace(rawVersion))
	if err != nil {
		return err
	}
	if len(versions) > 0 && compareVersions(versions[0], current) > 0 {
		problems = append(problems, errors.New("newest changelog version is ahead of VERSION"))
	}
	return errors.Join(problems...)
}
