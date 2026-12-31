package plugin

import (
	"strings"
	"testing"
)

const validSkill = "---\nname: demo\ndescription: Demo skill.\n---\n\nRead `references/guide.md`.\n"

func validSkillFiles() map[string]string {
	weSkill := "---\nname: we\ndescription: Flow skill.\n---\n\n" +
		strings.Join(sharedHardRules, "\n") + "\n- Extra rule.\n"
	return map[string]string{
		"plugins/we/skills/demo/SKILL.md":            validSkill,
		"plugins/we/skills/demo/references/guide.md": "guide\n",
		"cli/internal/hook/entry-rule.md":            strings.Join(sharedHardRules, "\n"),
		"plugins/we/skills/we/SKILL.md":              weSkill,
	}
}

func TestVerifySkillFrontmatter(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validSkillFiles())
	if err := VerifySkillFrontmatter(root); err != nil {
		t.Fatalf("valid skill rejected: %v", err)
	}

	cases := []struct {
		name  string
		skill string
		want  string
	}{
		{"missing frontmatter", "# no frontmatter\n", "no closed frontmatter"},
		{"name mismatch", "---\nname: other\ndescription: Demo.\n---\n", "does not match directory"},
		{"unknown field", "---\nname: demo\ndescription: Demo.\nunknown: x\n---\n", "unknown frontmatter"},
		{"unclosed quote", "---\nname: demo\ndescription: \"Demo.\n---\n", "unclosed quote"},
		{"bad boolean", "---\nname: demo\ndescription: Demo.\nuser-invocable: yes\n---\n", "must be a boolean"},
		{"yaml keyword scalar", "---\nname: demo\ndescription: on\n---\n", "unsafe unquoted scalar"},
		{"angle bracket in listing", "---\nname: demo\ndescription: Uses <tags>.\n---\n", "angle brackets"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			files := validSkillFiles()
			files["plugins/we/skills/demo/SKILL.md"] = tc.skill
			writeTree(t, root, files)
			err := VerifySkillFrontmatter(root)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("VerifySkillFrontmatter = %v want %q", err, tc.want)
			}
		})
	}
}

func TestVerifySkillBudgets(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"cli/internal/hook/entry-rule.md":              "small\n",
		"plugins/we/skills/we/SKILL.md":                "small\n",
		"plugins/we/skills/review-dimensions/SKILL.md": "small\n",
	})
	if err := VerifySkillBudgets(root); err != nil {
		t.Fatalf("within budget rejected: %v", err)
	}
	writeTree(t, root, map[string]string{"cli/internal/hook/entry-rule.md": strings.Repeat("x", 3201)})
	if err := VerifySkillBudgets(root); err == nil || !strings.Contains(err.Error(), "over its 3200 byte budget") {
		t.Fatalf("over budget = %v", err)
	}
}

func TestVerifySkillReferences(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validSkillFiles())
	if err := VerifySkillReferences(root); err != nil {
		t.Fatalf("valid references rejected: %v", err)
	}

	rootMissing := t.TempDir()
	files := validSkillFiles()
	delete(files, "plugins/we/skills/demo/references/guide.md")
	writeTree(t, rootMissing, files)
	if err := VerifySkillReferences(rootMissing); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("missing referenced file = %v", err)
	}

	rootUnlisted := t.TempDir()
	files = validSkillFiles()
	files["plugins/we/skills/demo/references/extra.md"] = "extra\n"
	writeTree(t, rootUnlisted, files)
	if err := VerifySkillReferences(rootUnlisted); err == nil || !strings.Contains(err.Error(), "is not named") {
		t.Fatalf("unlisted reference = %v", err)
	}
}

func TestVerifySharedRules(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validSkillFiles())
	if err := VerifySharedRules(root); err != nil {
		t.Fatalf("valid shared rules rejected: %v", err)
	}

	rootMissing := t.TempDir()
	files := validSkillFiles()
	files["plugins/we/skills/we/SKILL.md"] = "---\nname: we\ndescription: Flow skill.\n---\n\n- Only another rule.\n"
	writeTree(t, rootMissing, files)
	if err := VerifySharedRules(rootMissing); err == nil || !strings.Contains(err.Error(), "no longer carries") {
		t.Fatalf("missing rule = %v", err)
	}

	rootRepeat := t.TempDir()
	files = validSkillFiles()
	extra := "\nShared extra words here for duplication detection in both files now.\n"
	files["plugins/we/skills/we/SKILL.md"] += extra
	files["cli/internal/hook/entry-rule.md"] += extra
	writeTree(t, rootRepeat, files)
	if err := VerifySharedRules(rootRepeat); err == nil || !strings.Contains(err.Error(), "repeat text") {
		t.Fatalf("repeated text = %v", err)
	}
}
