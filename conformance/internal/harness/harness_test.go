package harness

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER") != "1" {
		return
	}
	fmt.Fprint(os.Stdout, os.Getenv("HELPER_STDOUT"))
	fmt.Fprint(os.Stderr, os.Getenv("HELPER_STDERR"))
	code, _ := strconv.Atoi(os.Getenv("HELPER_EXIT"))
	os.Exit(code)
}

func helperInvocation(t *testing.T, extra map[string]string) (string, []string, []string) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append([]string(nil), os.Environ()...)
	env = append(env, "GO_WANT_HELPER=1")
	for key, value := range extra {
		env = append(env, key+"="+value)
	}
	return exe, []string{"-test.run=TestHelperProcess", "--"}, env
}

func TestRun(t *testing.T) {
	exe, args, env := helperInvocation(t, map[string]string{
		"HELPER_STDOUT": "out",
		"HELPER_STDERR": "err",
		"HELPER_EXIT":   "3",
	})
	result, err := Run(t.TempDir(), env, []byte("stdin"), exe, args...)
	if err != nil {
		t.Fatal(err)
	}
	if result.ExitCode != 3 || result.Stdout != "out" || result.Stderr != "err" {
		t.Fatalf("result = %+v", result)
	}

	exe, args, env = helperInvocation(t, map[string]string{"HELPER_EXIT": "0"})
	result, err = Run(t.TempDir(), env, nil, exe, args...)
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("success result = %+v err=%v", result, err)
	}

	if _, err := Run(t.TempDir(), os.Environ(), nil, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("missing binary did not return an error")
	}
}

func TestIsolatedEnv(t *testing.T) {
	t.Setenv("CLAUDE_PROJECT_DIR", "/secret")
	t.Setenv("CLAUDE_CONFIG_DIR", "/secret-config")
	env := IsolatedEnv("/isolated", map[string]string{"CLAUDE_CODE_SESSION_ID": "s1", "WE_FLAG": "on"})
	joined := strings.Join(env, "\n")
	if strings.Contains(joined, "/secret") {
		t.Fatalf("host CLAUDE_* leaked into env: %s", joined)
	}
	if !strings.Contains(joined, "CLAUDE_CONFIG_DIR=/isolated") ||
		!strings.Contains(joined, "CLAUDE_CODE_SESSION_ID=s1") ||
		!strings.Contains(joined, "WE_FLAG=on") {
		t.Fatalf("env missing expected entries: %s", joined)
	}
}

func TestCopyFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "nested", "dst")
	if err := os.WriteFile(src, []byte("payload"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := CopyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil || string(data) != "payload" {
		t.Fatalf("copied = %q err=%v", data, err)
	}
}

func TestInitRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	dir := t.TempDir()
	if err := InitRepo(dir); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-C", dir, "symbolic-ref", "--short", "HEAD")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("symbolic-ref: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "main" {
		t.Fatalf("branch = %q", out)
	}
}

func TestCommandPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is POSIX only")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not available")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "we")
	body := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"  --help) printf 'Available Commands:\\n  alpha  alpha command\\n  group  group command\\n\\n' ;;\n" +
		"  group) if [ \"$2\" = \"--help\" ]; then printf 'Available Commands:\\n  beta  beta command\\n\\n'; fi ;;\n" +
		"  *) : ;;\n" +
		"esac\n"
	if err := os.WriteFile(script, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
	// Run through bash so the fixture works on platforms without a POSIX shebang path.
	wrapper := filepath.Join(dir, "cli-wrapper")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nexec \""+bash+"\" \""+script+"\" \"$@\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	paths, err := CommandPaths(wrapper)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"alpha", "group", "group beta"} {
		if !paths[want] {
			t.Fatalf("missing path %q in %v", want, paths)
		}
	}
}
