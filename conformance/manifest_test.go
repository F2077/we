package conformance

import (
	"strings"
	"testing"

	"github.com/F2077/we/conformance/internal/plugin"
)

func TestPluginManifest(t *testing.T) {
	if err := plugin.VerifyManifest(root); err != nil {
		t.Fatal(err)
	}
}

func TestVersionOutput(t *testing.T) {
	result := runCLI(t, t.TempDir(), t.TempDir(), nil, "--version")
	if result.ExitCode != 0 {
		t.Fatalf("we --version: exit %d stderr=%q", result.ExitCode, result.Stderr)
	}
	if got, want := strings.TrimSpace(result.Stdout), "we "+versionString(t); got != want {
		t.Fatalf("we --version = %q want %q", got, want)
	}
}
