// Package review verifies the review-dimensions skill and the review workflow
// stay in sync and keep their structural contract.
package review

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

var dimensionNames = []string{"correctness", "boundaries", "proof", "structure", "docs", "conciseness"}

func backtickTokens(text string) []string {
	matches := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(text, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		out = append(out, match[1])
	}
	return out
}

func quotedTokens(text string) []string {
	matches := regexp.MustCompile(`'([A-Za-z][A-Za-z0-9]*)'`).FindAllStringSubmatch(text, -1)
	out := make([]string, 0, len(matches))
	for _, match := range matches {
		out = append(out, match[1])
	}
	return out
}

func parseDimensionSetsMarkdown(text string) (map[string][]string, error) {
	sets := map[string][]string{}
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) < 3 {
			continue
		}
		names := backtickTokens(cols[1])
		dims := backtickTokens(cols[2])
		if len(names) != 1 {
			return nil, fmt.Errorf("bad dimension set row: %q", line)
		}
		sets[names[0]] = dims
	}
	if len(sets) == 0 {
		return nil, errors.New("no dimension sets parsed from dimension-sets.md")
	}
	return sets, nil
}

func balancedBlock(text, marker string) (string, error) {
	start := strings.Index(text, marker)
	if start < 0 {
		return "", fmt.Errorf("marker %q not found", marker)
	}
	open := strings.Index(text[start:], "{")
	if open < 0 {
		return "", fmt.Errorf("no opening brace after %q", marker)
	}
	open += start
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[open : i+1], nil
			}
		}
	}
	return "", fmt.Errorf("unbalanced block after %q", marker)
}

func balancedArray(text, marker string) (string, error) {
	start := strings.Index(text, marker)
	if start < 0 {
		return "", fmt.Errorf("marker %q not found", marker)
	}
	start += len(marker) - 1
	depth := 0
	for i := start; i < len(text); i++ {
		switch text[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return text[start : i+1], nil
			}
		}
	}
	return "", fmt.Errorf("unbalanced array after %q", marker)
}

func parseDimensionSetsJS(block string) map[string][]string {
	sets := map[string][]string{}
	rowPattern := regexp.MustCompile(`'([a-z-]+)':\s*\[([^\]]*)\]`)
	for _, match := range rowPattern.FindAllStringSubmatch(block, -1) {
		sets[match[1]] = quotedTokens(match[2])
	}
	return sets
}

func VerifyDimensionSets(root string) error {
	mdText, err := repo.ReadString(root, "plugins/we/skills/review-dimensions/references/dimension-sets.md")
	if err != nil {
		return err
	}
	jsText, err := repo.ReadString(root, "plugins/we/workflows/review.js")
	if err != nil {
		return err
	}
	mdSets, err := parseDimensionSetsMarkdown(mdText)
	if err != nil {
		return err
	}
	block, err := balancedBlock(jsText, "const DIMENSION_SETS = {")
	if err != nil {
		return err
	}
	jsSets := parseDimensionSetsJS(block)
	if !reflect.DeepEqual(mdSets, jsSets) {
		return fmt.Errorf("dimension sets drifted:\nmd=%v\njs=%v", mdSets, jsSets)
	}
	coreBlock, err := balancedArray(jsText, "const CORE_DIMENSIONS = [")
	if err != nil {
		return err
	}
	nonCoreBlock, err := balancedArray(jsText, "const NON_CORE_DIMENSIONS = [")
	if err != nil {
		return err
	}
	combined := append(quotedTokens(coreBlock), quotedTokens(nonCoreBlock)...)
	sort.Strings(combined)
	want := append([]string(nil), dimensionNames...)
	sort.Strings(want)
	if !reflect.DeepEqual(combined, want) {
		return fmt.Errorf("workflow dimensions = %v want %v", combined, want)
	}

	refDir := filepath.Join(root, "plugins", "we", "skills", "review-dimensions", "references")
	entries, err := os.ReadDir(refDir)
	if err != nil {
		return err
	}
	var disk []string
	for _, entry := range entries {
		disk = append(disk, strings.TrimSuffix(entry.Name(), ".md"))
	}
	sort.Strings(disk)
	expectedFiles := append(append([]string(nil), dimensionNames...), "dimension-sets", "scheduling")
	sort.Strings(expectedFiles)
	if !reflect.DeepEqual(disk, expectedFiles) {
		return fmt.Errorf("review-dimensions references = %v want %v", disk, expectedFiles)
	}
	for _, name := range dimensionNames {
		brief, err := repo.ReadString(root, "plugins/we/skills/review-dimensions/references/"+name+".md")
		if err != nil {
			return err
		}
		if !strings.Contains(brief, "Your dimension: "+name) {
			return fmt.Errorf("%s.md does not declare its dimension", name)
		}
	}
	return nil
}

func VerifyWorkflow(root string) error {
	text, err := repo.ReadString(root, "plugins/we/workflows/review.js")
	if err != nil {
		return err
	}
	var problems []error
	fail := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	metaBlock, err := balancedBlock(text, "export const meta = {")
	if err != nil {
		return err
	}
	if !strings.Contains(metaBlock, "name: 'review'") {
		fail("meta name must be the unprefixed workflow name")
	}
	if strings.Contains(metaBlock, "${") {
		fail("meta must be a pure literal without interpolation")
	}
	if beforePhases, _, ok := strings.Cut(metaBlock, "phases:"); !ok || strings.Contains(beforePhases, "(") {
		fail("meta calls a function before phases")
	}
	titles := map[string]bool{}
	for _, match := range regexp.MustCompile(`title: '([^']+)'`).FindAllStringSubmatch(metaBlock, -1) {
		titles[match[1]] = true
	}
	groups := map[string]bool{}
	for _, match := range regexp.MustCompile(`phase: '([^']+)'`).FindAllStringSubmatch(text, -1) {
		groups[match[1]] = true
	}
	if len(titles) == 0 || !reflect.DeepEqual(titles, groups) {
		fail("meta phases %v != opts.phase groups %v", titles, groups)
	}
	if regexp.MustCompile(`(?m)^\s*phase\(`).MatchString(text) {
		fail("global phase() call races pipeline progress")
	}
	if regexp.MustCompile(`Date\.now\(|Math\.random\(|new Date\(\s*\)`).MatchString(text) {
		fail("time or randomness breaks workflow resume replay")
	}
	for _, name := range []string{"diffRange", "baseBranch", "criteria", "changedPaths", "changedLines", "diffText", "simplifyAgent", "dimensionSet", "skillDir"} {
		if !strings.Contains(text, "input."+name) {
			fail("args.%s is not read", name)
		}
	}
	for _, marker := range []string{
		"needs args.diffRange and args.baseBranch",
		"needs args.skillDir",
		"needs args.dimensionSet",
		"unknown dimension set",
	} {
		if !strings.Contains(text, marker) {
			fail("workflow does not validate required args: missing %q", marker)
		}
	}
	requiredPattern := regexp.MustCompile(`required: \[([^\]]+)\]`)
	for _, schema := range []string{"FINDINGS_SCHEMA", "VERDICT_SCHEMA", "SIZE_SCHEMA"} {
		block, err := balancedBlock(text, "const "+schema+" = {")
		if err != nil {
			return err
		}
		matches := requiredPattern.FindAllStringSubmatch(block, -1)
		if len(matches) == 0 {
			fail("%s has no required fields", schema)
		}
		for _, match := range matches {
			for _, key := range quotedTokens(match[1]) {
				if !strings.Contains(block, key+": {") {
					fail("%s requires %q which is not a declared property", schema, key)
				}
			}
		}
	}
	for _, needle := range []string{
		"SMALL_LINE_THRESHOLD = 150",
		"SMALL_FILE_THRESHOLD = 5",
		"MAX_AGENTS = 10",
		"MAX_SHARDS = 5",
		"if (gaps.length) log(",
		"if (dropped.length) log(",
		"return { confirmed, rejected, unresolved, reviewers, gaps, dropped }",
	} {
		if !strings.Contains(text, needle) {
			fail("workflow missing %q", needle)
		}
	}
	return errors.Join(problems...)
}
