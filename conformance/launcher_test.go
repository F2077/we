package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/repo"
)

type launcherCase struct {
	unameOS, unameArch string
	target             string
}

func writeExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0755); err != nil {
		t.Fatal(err)
	}
}

func launcherEnv(path string, extra map[string]string) []string {
	env := make([]string, 0, len(os.Environ())+len(extra)+1)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "PATH=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "PATH="+path)
	for key, value := range extra {
		env = append(env, key+"="+value)
	}
	return env
}

func TestLauncher(t *testing.T) {
	requireBash(t)
	launcher, err := repo.Read(root, "plugins/we/bin/we")
	if err != nil {
		t.Fatal(err)
	}
	cases := []launcherCase{
		{"Linux", "x86_64", "we-linux-amd64"},
		{"Linux", "aarch64", "we-linux-arm64"},
		{"Darwin", "x86_64", "we-darwin-amd64"},
		{"Darwin", "arm64", "we-darwin-arm64"},
		{"MINGW64_NT-10.0-22621", "x86_64", "we-windows-amd64.exe"},
		{"MINGW64_NT-10.0-22621", "arm64", "we-windows-arm64.exe"},
	}
	for _, tc := range cases {
		t.Run(tc.unameOS+"/"+tc.unameArch, func(t *testing.T) {
			root := t.TempDir()
			binDir := filepath.Join(root, "bin")
			fakeBin := filepath.Join(root, "fakebin")
			if err := os.MkdirAll(binDir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(fakeBin, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(binDir, "we"), launcher, 0755); err != nil {
				t.Fatal(err)
			}
			for _, binary := range []string{
				"we-linux-amd64", "we-linux-arm64",
				"we-darwin-amd64", "we-darwin-arm64",
				"we-windows-amd64.exe", "we-windows-arm64.exe",
			} {
				writeExecutable(t, filepath.Join(binDir, binary),
					"#!/bin/sh\nprintf 'target:%s\\n' \"${0##*/}\"\nprintf 'args:%s\\n' \"$*\"\n")
			}
			writeExecutable(t, filepath.Join(fakeBin, "uname"), `#!/bin/sh
if [ "${1:-}" = "-s" ]; then
  printf '%s\n' "$FAKE_UNAME_S"
else
  printf '%s\n' "$FAKE_UNAME_M"
fi
`)
			path := fakeBin + string(os.PathListSeparator) + os.Getenv("PATH")
			env := launcherEnv(path, map[string]string{
				"FAKE_UNAME_S": tc.unameOS,
				"FAKE_UNAME_M": tc.unameArch,
			})
			res, err := harness.Run(root, env, nil, runner.Bash, filepath.Join(binDir, "we"), "status", "--json")
			if err != nil {
				t.Fatal(err)
			}
			if res.ExitCode != 0 || res.Stderr != "" {
				t.Fatalf("code=%d stderr=%q", res.ExitCode, res.Stderr)
			}
			want := "target:" + tc.target + "\nargs:status --json\n"
			if res.Stdout != want {
				t.Fatalf("stdout = %q want %q", res.Stdout, want)
			}
		})
	}

	t.Run("unsupported or missing", func(t *testing.T) {
		root := t.TempDir()
		binDir := filepath.Join(root, "bin")
		fakeBin := filepath.Join(root, "fakebin")
		for _, dir := range []string{binDir, fakeBin} {
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(binDir, "we"), launcher, 0755); err != nil {
			t.Fatal(err)
		}
		writeExecutable(t, filepath.Join(fakeBin, "uname"), `#!/bin/sh
if [ "${1:-}" = "-s" ]; then
  printf '%s\n' "$FAKE_UNAME_S"
else
  printf '%s\n' "$FAKE_UNAME_M"
fi
`)
		path := fakeBin + string(os.PathListSeparator) + os.Getenv("PATH")
		cases := []struct {
			name, unameOS, unameArch, wantErr string
		}{
			{"unsupported os", "Plan9", "x86_64", "unsupported operating system"},
			{"unsupported arch", "Linux", "riscv64", "unsupported architecture"},
			{"missing binary", "Linux", "x86_64", "no CLI binary"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				env := launcherEnv(path, map[string]string{
					"FAKE_UNAME_S": tc.unameOS,
					"FAKE_UNAME_M": tc.unameArch,
				})
				res, err := harness.Run(root, env, nil, runner.Bash, filepath.Join(binDir, "we"), "status")
				if err != nil {
					t.Fatal(err)
				}
				if res.ExitCode != 2 || !strings.Contains(res.Stderr, tc.wantErr) {
					t.Fatalf("code=%d stdout=%q stderr=%q", res.ExitCode, res.Stdout, res.Stderr)
				}
			})
		}
	})
}
