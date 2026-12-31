package conformance

import (
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/plugin"
)

func TestPluginProseNamesExistingCommands(t *testing.T) {
	paths, err := harness.CommandPaths(runner.CLI)
	if err != nil {
		t.Fatal(err)
	}
	if err := plugin.VerifyProse(root, paths); err != nil {
		t.Fatal(err)
	}
}

func TestUserOnlyCommands(t *testing.T) {
	if err := plugin.VerifyUserOnlyCommands(root); err != nil {
		t.Fatal(err)
	}
}

func TestHookWiring(t *testing.T) {
	if err := plugin.VerifyHooks(root); err != nil {
		t.Fatal(err)
	}
}

func TestPluginRoutingAndSymbols(t *testing.T) {
	if err := plugin.VerifyRoutingAndSymbols(root); err != nil {
		t.Fatal(err)
	}
}
