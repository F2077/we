package conformance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/F2077/we/conformance/internal/harness"
	"github.com/F2077/we/conformance/internal/repo"
)

func setupDispatch(t *testing.T, binary string) (string, string) {
	t.Helper()
	script, err := repo.Read(root, "plugins/we/hooks/dispatch.sh")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	hooks := filepath.Join(dir, "hooks")
	if err := os.MkdirAll(hooks, 0755); err != nil {
		t.Fatal(err)
	}
	dispatch := filepath.Join(hooks, "dispatch.sh")
	if err := os.WriteFile(dispatch, script, 0755); err != nil {
		t.Fatal(err)
	}
	if binary != "" {
		bin := filepath.Join(dir, "bin")
		if err := os.MkdirAll(bin, 0755); err != nil {
			t.Fatal(err)
		}
		fake := "#!/bin/sh\n" +
			"printf 'args:%s\\n' \"$*\"\n" +
			"payload=$(cat)\n" +
			"printf 'payload:%s\\n' \"$payload\"\n" +
			"printf 'warn\\n' >&2\n" +
			"exit \"${FAKE_EXIT:-0}\"\n"
		if err := os.WriteFile(filepath.Join(bin, binary), []byte(fake), 0755); err != nil {
			t.Fatal(err)
		}
	}
	return dir, dispatch
}

func runDispatch(t *testing.T, script, dir string, extra map[string]string, stdin string, args ...string) harness.Result {
	t.Helper()
	env := harness.IsolatedEnv("", extra)
	cmdArgs := append([]string{script}, args...)
	result, err := harness.Run(dir, env, []byte(stdin), runner.Bash, cmdArgs...)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestDispatchShim(t *testing.T) {
	requireBash(t)
	t.Run("missing binary fails open", func(t *testing.T) {
		dir, script := setupDispatch(t, "")
		res := runDispatch(t, script, dir, nil, `{"cwd":"/x"}`, "plan-exit")
		if res.ExitCode != 0 || res.Stdout != "" || res.Stderr != "" {
			t.Fatalf("code=%d out=%q err=%q", res.ExitCode, res.Stdout, res.Stderr)
		}
	})
	t.Run("missing binary fails closed for next-prompt", func(t *testing.T) {
		dir, script := setupDispatch(t, "")
		res := runDispatch(t, script, dir, nil, `{}`, "next-prompt")
		if res.ExitCode != 2 || res.Stdout != "" || !strings.Contains(res.Stderr, "cannot gate /we:next") {
			t.Fatalf("code=%d out=%q err=%q", res.ExitCode, res.Stdout, res.Stderr)
		}
	})
	t.Run("forwards payload, args and stdout", func(t *testing.T) {
		dir, script := setupDispatch(t, "we")
		payload := `{"session_id":"s1"}`
		res := runDispatch(t, script, dir, nil, payload, "activity", "pause")
		if res.ExitCode != 0 || res.Stderr != "" {
			t.Fatalf("code=%d err=%q", res.ExitCode, res.Stderr)
		}
		want := "args:hook activity pause\npayload:" + payload + "\n"
		if res.Stdout != want {
			t.Fatalf("stdout = %q want %q", res.Stdout, want)
		}
	})
	t.Run("open hooks ignore binary failure", func(t *testing.T) {
		dir, script := setupDispatch(t, "we")
		res := runDispatch(t, script, dir, map[string]string{"FAKE_EXIT": "3"}, `{}`, "plan-exit")
		if res.ExitCode != 0 || res.Stderr != "" || res.Stdout == "" {
			t.Fatalf("code=%d out=%q err=%q", res.ExitCode, res.Stdout, res.Stderr)
		}
	})
	t.Run("next-prompt fails closed on binary failure", func(t *testing.T) {
		dir, script := setupDispatch(t, "we")
		res := runDispatch(t, script, dir, map[string]string{"FAKE_EXIT": "3"}, `{}`, "next-prompt")
		if res.ExitCode != 2 || !strings.Contains(res.Stderr, "warn") {
			t.Fatalf("code=%d err=%q", res.ExitCode, res.Stderr)
		}
	})
	t.Run("next-prompt succeeds", func(t *testing.T) {
		dir, script := setupDispatch(t, "we")
		res := runDispatch(t, script, dir, nil, `{}`, "next-prompt")
		if res.ExitCode != 0 || !strings.HasPrefix(res.Stdout, "args:hook next-prompt\n") {
			t.Fatalf("code=%d out=%q", res.ExitCode, res.Stdout)
		}
	})
	t.Run("we.exe fallback", func(t *testing.T) {
		dir, script := setupDispatch(t, "we.exe")
		res := runDispatch(t, script, dir, nil, `{}`, "session-start")
		if res.ExitCode != 0 || !strings.HasPrefix(res.Stdout, "args:hook session-start\n") {
			t.Fatalf("code=%d out=%q", res.ExitCode, res.Stdout)
		}
	})
}
