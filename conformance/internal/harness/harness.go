// Package harness runs the built CLI and the plugin hook shim against temporary
// repositories for conformance tests.
package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
}

// Run executes one process and reports its exit code without treating a nonzero
// exit as a Go error. A failure to start the process is returned as an error.
func Run(dir string, env []string, stdin []byte, name string, args ...string) (Result, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	result := Result{Stdout: out.String(), Stderr: errOut.String()}
	if err == nil {
		return result, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.ExitCode = exitErr.ExitCode()
		return result, nil
	}
	return result, err
}

// BuildCLI builds the CLI module into a temporary directory and returns the
// binary path and a cleanup function.
func BuildCLI(root string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "we-conformance-cli-")
	if err != nil {
		return "", nil, err
	}
	name := "we"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/we")
	cmd.Dir = filepath.Join(root, "cli")
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.RemoveAll(dir)
		return "", nil, fmt.Errorf("build CLI: %w\n%s", err, out)
	}
	return bin, func() { _ = os.RemoveAll(dir) }, nil
}

// CommandPaths returns the visible command paths of the CLI by walking --help.
func CommandPaths(cli string) (map[string]bool, error) {
	paths := map[string]bool{}
	var walk func(prefix string) error
	walk = func(prefix string) error {
		args := []string{}
		if prefix != "" {
			args = append(args, strings.Fields(prefix)...)
		}
		args = append(args, "--help")
		cmd := exec.Command(cli, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("cli %q --help: %w\n%s", prefix, err, out)
		}
		inCommands := false
		for _, line := range strings.Split(string(out), "\n") {
			if strings.HasPrefix(line, "Available Commands:") {
				inCommands = true
				continue
			}
			if !inCommands {
				continue
			}
			if strings.TrimSpace(line) == "" {
				inCommands = false
				continue
			}
			fields := strings.Fields(line)
			if len(fields) == 0 {
				continue
			}
			path := strings.TrimSpace(prefix + " " + fields[0])
			if paths[path] {
				continue
			}
			paths[path] = true
			if err := walk(path); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(""); err != nil {
		return nil, err
	}
	return paths, nil
}

// Runner carries the paths and isolated environment shared by conformance tests.
type Runner struct {
	Root     string
	CLI      string
	Bash     string
	Dispatch string
}

func NewRunner(root, cli, bash string) *Runner {
	return &Runner{
		Root:     root,
		CLI:      cli,
		Bash:     bash,
		Dispatch: filepath.Join(root, "plugins", "we", "hooks", "dispatch.sh"),
	}
}

func (r *Runner) WithDispatch(dispatch string) *Runner {
	cp := *r
	cp.Dispatch = dispatch
	return &cp
}

// IsolatedEnv returns the process environment with host CLAUDE_* variables
// replaced by an isolated config directory and explicit extras.
func IsolatedEnv(configDir string, extra map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(extra)+1)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "CLAUDE_") {
			continue
		}
		env = append(env, entry)
	}
	if configDir != "" {
		env = append(env, "CLAUDE_CONFIG_DIR="+configDir)
	}
	for key, value := range extra {
		env = append(env, key+"="+value)
	}
	return env
}

func (r *Runner) RunCLI(dir, configDir string, extra map[string]string, args ...string) (Result, error) {
	return Run(dir, IsolatedEnv(configDir, extra), nil, r.CLI, args...)
}

func (r *Runner) RunHook(repoDir, configDir string, extra map[string]string, payload any, args ...string) (Result, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Result{}, err
	}
	return Run(repoDir, IsolatedEnv(configDir, extra), raw, r.Bash, append([]string{r.Dispatch}, args...)...)
}

// InitRepo initializes a git repository with a deterministic policy in dir.
func InitRepo(dir string) error {
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.email", "test@example.test"},
		{"config", "user.name", "tester"},
	} {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %v: %w\n%s", args, err, out)
		}
	}
	return nil
}

func CopyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0755)
}
