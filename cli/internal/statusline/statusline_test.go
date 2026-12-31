package statusline

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStatuslineWrapperParse(t *testing.T) {
	abs := filepath.ToSlash(filepath.Join(t.TempDir(), "a b.sh"))
	path, ok := statuslineWrapper("sh '"+abs+"'", "/root")
	if !ok || path != abs {
		t.Fatalf("got %q ok=%v want %q", path, ok, abs)
	}
	root := t.TempDir()
	path, ok = statuslineWrapper("bash rel.sh", root)
	if want := filepath.Join(root, "rel.sh"); !ok || path != want {
		t.Fatalf("relative wrapper: got %q ok=%v want %q", path, ok, want)
	}
	if _, ok := statuslineWrapper("sh a b", "/root"); ok {
		t.Fatal("three tokens must not parse as a wrapper")
	}
	if _, ok := statuslineWrapper("python x.sh", "/root"); ok {
		t.Fatal("unknown shell must not parse as a wrapper")
	}
}

func TestWrapperBodyQuotesAndPreserves(t *testing.T) {
	body := wrapperBody("echo 'hi there'", "")
	if !strings.Contains(body, "sh -c 'echo '\"'\"'hi there'\"'\"''") {
		t.Fatalf("existing command not shell-escaped: %s", body)
	}
	body = wrapperBody("", "foreign cmd")
	if !strings.Contains(body, "sh -c 'foreign cmd'") {
		t.Fatalf("shadowed command missing: %s", body)
	}
	if !strings.Contains(body, `[ -n "$we" ] && printf '%s\n' "$we"`) {
		t.Fatalf("statusline output line missing: %s", body)
	}
}

func TestTruncateColsWide(t *testing.T) {
	if got := truncateCols("中文", 4); got != "中文" {
		t.Fatalf("wide chars fit: %q", got)
	}
	if got := truncateCols("中文", 3); got != "中\u2026" {
		t.Fatalf("wide truncation: %q", got)
	}
	if got := truncateCols("abcdef", 4); got != "abc\u2026" {
		t.Fatalf("ascii truncation: %q", got)
	}
}

func TestRunsWeStatusline(t *testing.T) {
	if !runsWeStatusline("sh '/x/.claude/we-statusline.sh'") {
		t.Fatal("wrapper command must be recognized")
	}
	if runsWeStatusline("sh '/x/other.sh'") {
		t.Fatal("foreign command must not be recognized")
	}
}
