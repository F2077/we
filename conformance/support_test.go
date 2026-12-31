package conformance

import (
	"os"
	"runtime"
	"strings"
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/repo"
)

func requireBash(t *testing.T) {
	t.Helper()
	if runner.Bash == "" {
		t.Skip("bash is not available")
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := harness.InitRepo(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func runCLI(t *testing.T, dir, config string, extra map[string]string, args ...string) harness.Result {
	t.Helper()
	result, err := runner.RunCLI(dir, config, extra, args...)
	if err != nil {
		t.Fatalf("run we %v: %v", args, err)
	}
	return result
}

func mustCLI(t *testing.T, dir, config string, extra map[string]string, args ...string) harness.Result {
	t.Helper()
	result := runCLI(t, dir, config, extra, args...)
	if result.ExitCode != 0 {
		t.Fatalf("we %v: exit %d stdout=%q stderr=%q", args, result.ExitCode, result.Stdout, result.Stderr)
	}
	return result
}

func runHook(t *testing.T, r *harness.Runner, dir, config string, extra map[string]string, payload any, args ...string) harness.Result {
	t.Helper()
	result, err := r.RunHook(dir, config, extra, payload, args...)
	if err != nil {
		t.Fatalf("run hook %v: %v", args, err)
	}
	return result
}

func pluginBinaryName() string {
	name := "we-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func versionString(t *testing.T) string {
	t.Helper()
	raw, err := repo.ReadString(root, "cli/internal/version/VERSION")
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(raw)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
