package conformance

import (
	"fmt"
	"os"
	"os/exec"
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/repo"
)

var (
	root   string
	runner *harness.Runner
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	repoRoot, err := repo.Root()
	if err != nil {
		fmt.Fprintf(os.Stderr, "locate repository root: %v\n", err)
		return 1
	}
	cli, cleanup, err := harness.BuildCLI(repoRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	defer cleanup()
	bash, _ := exec.LookPath("bash")
	root = repoRoot
	runner = harness.NewRunner(repoRoot, cli, bash)
	return m.Run()
}
