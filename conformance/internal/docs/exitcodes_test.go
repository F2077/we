package docs

import (
	"strings"
	"testing"
)

const errsSource = `package errs

const (
	ExitOK      = 0
	ExitBlocked = 1
	ExitUsage   = 2
)
`

const cliDoc = "# CLI\n\n## Exit codes\n\n- `0` success.\n- `1` blocker.\n- `2` usage.\n\n## Settings\n\nnone\n"

func TestDeclaredExitCodes(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"cli/internal/errs/errs.go": errsSource})
	codes, err := declaredExitCodes(root)
	if err != nil {
		t.Fatal(err)
	}
	if formatCodes(codes) != "0,1,2" {
		t.Fatalf("codes = %s", formatCodes(codes))
	}
}

func TestVerifyExitCodes(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"cli/internal/errs/errs.go":              errsSource,
		"plugins/we/skills/we/references/cli.md": cliDoc,
	})
	if err := VerifyExitCodes(root); err != nil {
		t.Fatalf("matching docs rejected: %v", err)
	}

	mismatch := t.TempDir()
	writeTree(t, mismatch, map[string]string{
		"cli/internal/errs/errs.go":              errsSource,
		"plugins/we/skills/we/references/cli.md": strings.Replace(cliDoc, "- `2` usage.\n", "", 1),
	})
	if err := VerifyExitCodes(mismatch); err == nil || !strings.Contains(err.Error(), "documents exit codes") {
		t.Fatalf("mismatch = %v", err)
	}

	noSection := t.TempDir()
	writeTree(t, noSection, map[string]string{
		"cli/internal/errs/errs.go":              errsSource,
		"plugins/we/skills/we/references/cli.md": "# CLI\n",
	})
	if err := VerifyExitCodes(noSection); err == nil || !strings.Contains(err.Error(), "no ## Exit codes") {
		t.Fatalf("missing section = %v", err)
	}
}
