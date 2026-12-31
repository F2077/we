package plugin

import (
	"strings"
	"testing"
)

func TestVerifyProse(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"plugins/we/skills/we/SKILL.md": "Run `we status` and `we build advance`.\n",
	})
	paths := map[string]bool{"status": true, "build": true, "build advance": true}
	if err := VerifyProse(root, paths); err != nil {
		t.Fatalf("valid prose rejected: %v", err)
	}

	writeTree(t, root, map[string]string{
		"plugins/we/commands/do.md": "Run `we nope` here.\n",
	})
	if err := VerifyProse(root, paths); err == nil || !strings.Contains(err.Error(), "which the CLI does not have") {
		t.Fatalf("unknown verb = %v", err)
	}
}
