package version

import (
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestEmbeddedVersionIsValidSemver(t *testing.T) {
	if err := Valid(); err != nil {
		t.Fatalf("VERSION file is not strict semver: %v", err)
	}
	if _, err := semver.StrictNewVersion(String()); err != nil {
		t.Fatalf("String() is not strict semver: %q %v", String(), err)
	}
	if String() == "" {
		t.Fatal("String() must not be empty")
	}
}

func TestResolvePrecedence(t *testing.T) {
	cases := []struct {
		name  string
		over  string
		build string
		want  string
	}{
		{"embedded fallback", "", "", "0.1.0\n"},
		{"build info devel ignored", "", "(devel)", "0.1.0\n"},
		{"build info wins over embedded", "", "v1.2.3", "v1.2.3"},
		{"override wins over build info", "v2.0.0-rc.1+build", "v1.2.3", "v2.0.0-rc.1+build"},
		{"override wins over embedded", "3.0.0", "", "3.0.0"},
	}
	for _, tc := range cases {
		if got := resolve(tc.over, tc.build); got != tc.want {
			t.Fatalf("%s: resolve = %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestStringStripsVPrefix(t *testing.T) {
	old := override
	defer func() { override = old }()
	override = "v9.8.7"
	if got := String(); got != "9.8.7" {
		t.Fatalf("String() = %q want 9.8.7", got)
	}
	override = "not-a-version"
	if got := String(); got != "not-a-version" {
		t.Fatalf("invalid override should pass through raw, got %q", got)
	}
}
