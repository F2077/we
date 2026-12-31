package docs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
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

const validChangelog = `# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-01-02

### Added

- A thing.

## [0.9.0] - 2026-01-01

### Fixed

- A fix.
`

func TestParseChangelog(t *testing.T) {
	sections := parseChangelog(validChangelog)
	if len(sections) != 3 {
		t.Fatalf("sections = %v", sections)
	}
	if sections[0].name != "Unreleased" || sections[0].date != "" || sections[0].notes != "" {
		t.Fatalf("unreleased = %+v", sections[0])
	}
	if sections[1].name != "1.0.0" || sections[1].date != "2026-01-02" || !strings.Contains(sections[1].notes, "- A thing.") {
		t.Fatalf("1.0.0 = %+v", sections[1])
	}
}

func TestVersionPartsAndCompare(t *testing.T) {
	parts, err := versionParts("1.2.3")
	if err != nil || parts != [3]int{1, 2, 3} {
		t.Fatalf("versionParts = %v err=%v", parts, err)
	}
	if _, err := versionParts("1.2"); err == nil {
		t.Fatal("short version accepted")
	}
	if _, err := versionParts("1.x.3"); err == nil {
		t.Fatal("non-numeric version accepted")
	}
	if compareVersions([3]int{1, 2, 3}, [3]int{1, 10, 0}) >= 0 {
		t.Fatal("numeric compare failed")
	}
}

func TestVerifyChangelog(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"CHANGELOG.md": validChangelog, "cli/internal/version/VERSION": "1.0.0\n"})
	if err := VerifyChangelog(root); err != nil {
		t.Fatalf("valid changelog rejected: %v", err)
	}

	cases := []struct {
		name      string
		changelog string
		version   string
		want      string
	}{
		{"bad header", "## [Unreleased]\n", "1.0.0\n", "Keep a Changelog"},
		{"no unreleased", strings.Replace(validChangelog, "## [Unreleased]\n", "", 1), "1.0.0\n", "Unreleased"},
		{"out of order", strings.Replace(validChangelog, "## [1.0.0] - 2026-01-02", "## [1.0.0] - 2025-01-02", 1), "1.0.0\n", "dates are not newest first"},
		{"empty section", strings.Replace(validChangelog, "### Added\n\n- A thing.\n", "", 1), "1.0.0\n", "is empty"},
		{"unknown group", strings.Replace(validChangelog, "### Added", "### Misc", 1), "1.0.0\n", "unknown group"},
		{"future version", validChangelog, "0.5.0\n", "ahead of VERSION"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, map[string]string{"CHANGELOG.md": tc.changelog, "cli/internal/version/VERSION": tc.version})
			err := VerifyChangelog(root)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("VerifyChangelog = %v want %q", err, tc.want)
			}
		})
	}
}
