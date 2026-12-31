package plugin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/F2077/we/conformance/internal/repo"
)

var (
	skillReferencePattern = regexp.MustCompile("`(references/[^`]+)`")
	wordPattern           = regexp.MustCompile(`[a-z0-9_/<>-]+`)
)

var sharedHardRules = []string{
	"- The user creates with you: you propose and execute, the user steers and decides.",
	"- The plan is approved by the user's own act on the native plan card; every phase advance waits for /we:next. Silence is not approval.",
	"- Until the plan is approved the session stays in plan mode; write no code. Call ExitPlanMode when the plan is ready: the native card presents it for the user's review.",
	"- The task state is written only by the we CLI; never edit .we/task.json with a file tool, and read the CLI for where the task is.",
	"- At a user review step, stop and wait for /we:next; stage new files so the user's diff shows them, and commit nothing until the user continues.",
	"- Never commit on main or master; pushing, merging and tagging need the user's explicit confirmation.",
}

func skillFiles(root string) ([]string, error) {
	matches, err := repo.Glob(root, "plugins/we/skills/*/SKILL.md")
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, errors.New("no skill files found")
	}
	sort.Strings(matches)
	return matches, nil
}

func VerifySkillFrontmatter(root string) error {
	files, err := skillFiles(root)
	if err != nil {
		return err
	}
	var problems []error
	for _, path := range files {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(raw)
		pairs, ok := parseFrontmatter(text)
		if !ok {
			problems = append(problems, fmt.Errorf("%s has no closed frontmatter", rel))
			continue
		}
		data := frontmatterMap(pairs)
		if data["name"] == "" || data["description"] == "" {
			problems = append(problems, fmt.Errorf("%s needs a name and a description", rel))
		}
		if want := filepath.Base(filepath.Dir(path)); data["name"] != want {
			problems = append(problems, fmt.Errorf("%s name %q does not match directory %q", rel, data["name"], want))
		}
		listing := strings.TrimSpace(unquotedScalar(data["description"]) + " " + unquotedScalar(data["when_to_use"]))
		if utf8.RuneCountInString(listing) > 1536 {
			problems = append(problems, fmt.Errorf("%s listing is %d characters", rel, utf8.RuneCountInString(listing)))
		}
		if strings.ContainsAny(listing, "<>") {
			problems = append(problems, fmt.Errorf("%s listing contains angle brackets", rel))
		}
		for _, pair := range pairs {
			if !allowedFrontmatterFields[pair.key] {
				problems = append(problems, fmt.Errorf("%s uses unknown frontmatter field %q", rel, pair.key))
				continue
			}
			if pair.value == "" {
				problems = append(problems, fmt.Errorf("%s frontmatter %q has no value", rel, pair.key))
				continue
			}
			if pair.value[0] == '"' || pair.value[0] == '\'' {
				if len(pair.value) < 2 || pair.value[len(pair.value)-1] != pair.value[0] {
					problems = append(problems, fmt.Errorf("%s frontmatter %q has an unclosed quote", rel, pair.key))
				}
				continue
			}
			if booleanFrontmatterFields[pair.key] {
				if pair.value != "true" && pair.value != "false" {
					problems = append(problems, fmt.Errorf("%s frontmatter %q must be a boolean", rel, pair.key))
				}
				continue
			}
			lower := strings.ToLower(pair.value)
			if yamlKeywords[lower] || strings.Contains(pair.value, ": ") ||
				strings.HasSuffix(pair.value, ":") || strings.Contains(pair.value, " #") ||
				strings.ContainsRune("[]{}&*!|>%@`#,?-", rune(pair.value[0])) {
				problems = append(problems, fmt.Errorf("%s frontmatter %q has an unsafe unquoted scalar: %q", rel, pair.key, pair.value))
			}
		}
	}
	return errors.Join(problems...)
}

func VerifySkillBudgets(root string) error {
	budgets := map[string]int{
		"cli/internal/hook/entry-rule.md":              3200,
		"plugins/we/skills/we/SKILL.md":                16000,
		"plugins/we/skills/review-dimensions/SKILL.md": 6000,
	}
	var problems []error
	for rel, ceiling := range budgets {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if info.Size() > int64(ceiling) {
			problems = append(problems, fmt.Errorf("%s is %d bytes, over its %d byte budget", rel, info.Size(), ceiling))
		}
	}
	return errors.Join(problems...)
}

func VerifySkillReferences(root string) error {
	files, err := skillFiles(root)
	if err != nil {
		return err
	}
	var problems []error
	for _, path := range files {
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		text, err := repo.ReadString(root, rel)
		if err != nil {
			return err
		}
		skillDir := filepath.Dir(path)
		named := map[string]bool{}
		for _, match := range skillReferencePattern.FindAllStringSubmatch(text, -1) {
			ref := match[1]
			named[ref] = true
			info, err := os.Stat(filepath.Join(skillDir, filepath.FromSlash(ref)))
			if err != nil || info.IsDir() {
				problems = append(problems, fmt.Errorf("%s names %s which does not exist beside it", rel, ref))
			}
		}
		refs, err := filepath.Glob(filepath.Join(skillDir, "references", "*"))
		if err != nil {
			return err
		}
		for _, refPath := range refs {
			ref := "references/" + filepath.Base(refPath)
			if !named[ref] {
				problems = append(problems, fmt.Errorf("%s is not named by %s", ref, rel))
			}
		}
	}
	return errors.Join(problems...)
}

func shingles(text string) map[string]bool {
	words := wordPattern.FindAllString(strings.ToLower(text), -1)
	out := map[string]bool{}
	for i := 0; i+8 <= len(words); i++ {
		out[strings.Join(words[i:i+8], " ")] = true
	}
	return out
}

func VerifySharedRules(root string) error {
	entry, err := repo.ReadString(root, "cli/internal/hook/entry-rule.md")
	if err != nil {
		return err
	}
	flow, err := repo.ReadString(root, "plugins/we/skills/we/SKILL.md")
	if err != nil {
		return err
	}
	var problems []error
	for _, rule := range sharedHardRules {
		if !strings.Contains(entry, rule) {
			problems = append(problems, fmt.Errorf("entry rule no longer carries: %s", rule))
		}
		if !strings.Contains(flow, rule) {
			problems = append(problems, fmt.Errorf("we skill no longer carries: %s", rule))
		}
		entry = strings.Replace(entry, rule, " . ", 1)
		flow = strings.Replace(flow, rule, " . ", 1)
	}
	entryShingles := shingles(entry)
	for s := range shingles(flow) {
		if entryShingles[s] {
			problems = append(problems, fmt.Errorf("entry rule and we skill repeat text beyond the shared hard rules: %q", s))
		}
	}
	return errors.Join(problems...)
}
