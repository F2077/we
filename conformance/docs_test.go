package conformance

import (
	"testing"

	"github.com/F2077/we/conformance/internal/docs"
	"github.com/F2077/we/conformance/internal/language"
)

func TestChangelogFormat(t *testing.T) {
	if err := docs.VerifyChangelog(root); err != nil {
		t.Fatal(err)
	}
}

func TestExitCodesMatchCLIReference(t *testing.T) {
	if err := docs.VerifyExitCodes(root); err != nil {
		t.Fatal(err)
	}
}

func TestRepositoryLanguage(t *testing.T) {
	if err := language.Verify(root); err != nil {
		t.Fatal(err)
	}
}
