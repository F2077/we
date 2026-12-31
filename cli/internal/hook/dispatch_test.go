package hook

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func dispatchScriptPath(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "plugins", "we", "hooks", "dispatch.sh")
}

func setupDispatch(t *testing.T, binary string) (string, string) {
	t.Helper()
	data, err := os.ReadFile(dispatchScriptPath(t))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	hooks := filepath.Join(root, "hooks")
	if err := os.MkdirAll(hooks, 0755); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(hooks, "dispatch.sh")
	if err := os.WriteFile(script, data, 0755); err != nil {
		t.Fatal(err)
	}
	if binary != "" {
		bin := filepath.Join(root, "bin")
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
	return root, script
}

func runDispatch(t *testing.T, script, dir string, env []string, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = strings.NewReader(stdin)
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			code = exitErr.ExitCode()
		} else {
			t.Fatalf("run dispatch: %v", err)
		}
	}
	return out.String(), errOut.String(), code
}

func TestDispatchShim(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}

	t.Run("missing binary fails open", func(t *testing.T) {
		root, script := setupDispatch(t, "")
		out, errOut, code := runDispatch(t, script, root, nil, `{"cwd":"/x"}`, "plan-exit")
		if code != 0 || out != "" || errOut != "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("missing binary fails closed for next-prompt", func(t *testing.T) {
		root, script := setupDispatch(t, "")
		out, errOut, code := runDispatch(t, script, root, nil, `{}`, "next-prompt")
		if code != 2 || out != "" || !strings.Contains(errOut, "cannot gate /we:next") {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("forwards payload, args and stdout", func(t *testing.T) {
		root, script := setupDispatch(t, "we")
		payload := `{"session_id":"s1"}`
		out, errOut, code := runDispatch(t, script, root, nil, payload, "activity", "pause")
		if code != 0 || errOut != "" {
			t.Fatalf("code=%d err=%q", code, errOut)
		}
		want := "args:hook activity pause\npayload:" + payload + "\n"
		if out != want {
			t.Fatalf("stdout = %q want %q", out, want)
		}
	})

	t.Run("open hooks ignore binary failure", func(t *testing.T) {
		root, script := setupDispatch(t, "we")
		out, errOut, code := runDispatch(t, script, root, []string{"FAKE_EXIT=3"}, `{}`, "plan-exit")
		if code != 0 || errOut != "" || out == "" {
			t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
		}
	})

	t.Run("next-prompt fails closed on binary failure", func(t *testing.T) {
		root, script := setupDispatch(t, "we")
		_, errOut, code := runDispatch(t, script, root, []string{"FAKE_EXIT=3"}, `{}`, "next-prompt")
		if code != 2 || !strings.Contains(errOut, "warn") {
			t.Fatalf("code=%d err=%q", code, errOut)
		}
	})

	t.Run("next-prompt succeeds", func(t *testing.T) {
		root, script := setupDispatch(t, "we")
		out, _, code := runDispatch(t, script, root, nil, `{}`, "next-prompt")
		if code != 0 || !strings.HasPrefix(out, "args:hook next-prompt\n") {
			t.Fatalf("code=%d out=%q", code, out)
		}
	})

	t.Run("we.exe fallback", func(t *testing.T) {
		root, script := setupDispatch(t, "we.exe")
		out, _, code := runDispatch(t, script, root, nil, `{}`, "session-start")
		if code != 0 || !strings.HasPrefix(out, "args:hook session-start\n") {
			t.Fatalf("code=%d out=%q", code, out)
		}
	})
}
