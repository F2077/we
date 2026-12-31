package conformance

import (
	"testing"

	"github.com/F2077/we/conformance/internal/plugin"
)

func TestSkillFrontmatter(t *testing.T) {
	if err := plugin.VerifySkillFrontmatter(root); err != nil {
		t.Fatal(err)
	}
}

func TestSkillContextBudgets(t *testing.T) {
	if err := plugin.VerifySkillBudgets(root); err != nil {
		t.Fatal(err)
	}
}

func TestSkillReferencesResolve(t *testing.T) {
	if err := plugin.VerifySkillReferences(root); err != nil {
		t.Fatal(err)
	}
}

func TestEntryRuleAndFlowSkillShareOnlyTheHardRules(t *testing.T) {
	if err := plugin.VerifySharedRules(root); err != nil {
		t.Fatal(err)
	}
}
