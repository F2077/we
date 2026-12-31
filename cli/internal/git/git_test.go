package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/F2077/we/cli/internal/fsx"
)

func runGitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func initRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	runGitCmd(t, root, "init", "-q")
	runGitCmd(t, root, "symbolic-ref", "HEAD", "refs/heads/main")
	runGitCmd(t, root, "config", "user.email", "t@example.test")
	runGitCmd(t, root, "config", "user.name", "tester")
	runGitCmd(t, root, "config", "core.quotePath", "false")
	return root
}

func commitFile(t *testing.T, root, name, content, message string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, root, "add", "--", name)
	runGitCmd(t, root, "commit", "-q", "-m", message)
	return runGitCmd(t, root, "rev-parse", "HEAD")
}

func TestRepoBasics(t *testing.T) {
	g := NewExec()
	outside := t.TempDir()
	if g.InRepo(outside) {
		t.Fatal("plain temp dir reported as repo")
	}
	if g.Head(outside) != "" || g.Branch(outside) != "" || g.TopLevel(outside) != "" {
		t.Fatal("non-repo queries must be empty")
	}
	if g.Uncommitted(outside) != nil {
		t.Fatal("non-repo uncommitted must be empty")
	}

	root := initRepo(t)
	if !g.InRepo(root) {
		t.Fatal("repo not detected")
	}
	if g.Head(root) != "" {
		t.Fatalf("unborn HEAD = %q", g.Head(root))
	}
	if g.Branch(root) != "main" {
		t.Fatalf("branch = %q", g.Branch(root))
	}
	if fsx.ResolvePath(g.TopLevel(root)) != fsx.ResolvePath(root) {
		t.Fatalf("toplevel = %q", g.TopLevel(root))
	}
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0644); err != nil {
		t.Fatal(err)
	}
	entries := g.Uncommitted(root)
	if len(entries) != 1 || entries[0] != "?? a.txt" {
		t.Fatalf("uncommitted = %v", entries)
	}
	head := commitFile(t, root, "a.txt", "one\n", "first")
	if head != g.Head(root) || len(head) != 40 {
		t.Fatalf("head mismatch: %q vs %q", head, g.Head(root))
	}
	if entries := g.Uncommitted(root); len(entries) != 0 {
		t.Fatalf("clean tree uncommitted = %v", entries)
	}
}

func TestWorktreesAndBranches(t *testing.T) {
	g := NewExec()
	root := initRepo(t)
	commitFile(t, root, "a.txt", "one\n", "first")
	if g.IsLinkedWorktree(root) {
		t.Fatal("main checkout must not be a linked worktree")
	}
	if got := g.WorktreePaths(root); len(got) != 1 || fsx.ResolvePath(got[0]) != fsx.ResolvePath(root) {
		t.Fatalf("worktree paths = %v", got)
	}
	if fsx.ResolvePath(g.MainWorktree(root)) != fsx.ResolvePath(root) {
		t.Fatalf("main worktree = %q", g.MainWorktree(root))
	}
	linked := filepath.Join(t.TempDir(), "wt")
	runGitCmd(t, root, "worktree", "add", "-q", linked, "-b", "feat")
	if !g.IsLinkedWorktree(linked) {
		t.Fatal("linked worktree not detected")
	}
	if fsx.ResolvePath(g.MainWorktree(linked)) != fsx.ResolvePath(root) {
		t.Fatalf("linked main worktree = %q", g.MainWorktree(linked))
	}
	if g.Branch(linked) != "feat" {
		t.Fatalf("linked branch = %q", g.Branch(linked))
	}
	if got := g.WorktreePaths(root); len(got) != 2 || fsx.ResolvePath(got[0]) != fsx.ResolvePath(root) {
		t.Fatalf("worktree list = %v", got)
	}
	// Detached HEAD falls back to a short sha.
	runGitCmd(t, linked, "checkout", "-q", "--detach")
	if b := g.Branch(linked); b == "" || len(b) >= 40 || b == "feat" {
		t.Fatalf("detached branch = %q", b)
	}
}

func TestAncestorAddedAndRemoteRefs(t *testing.T) {
	g := NewExec()
	root := initRepo(t)
	first := commitFile(t, root, "a.txt", "one\n", "first")
	second := commitFile(t, root, "new file.txt", "two\n", "second")
	if err := os.WriteFile(filepath.Join(root, "新文件.txt"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, root, "add", "--", "新文件.txt")
	runGitCmd(t, root, "commit", "-q", "-m", "third")
	third := g.Head(root)
	if !g.IsAncestor(root, first, second) || !g.IsAncestor(root, first, third) {
		t.Fatal("ancestor should be true")
	}
	if g.IsAncestor(root, third, first) {
		t.Fatal("reverse ancestor must be false")
	}
	if g.IsAncestor(root, "0000000000000000000000000000000000000000", third) {
		t.Fatal("unknown sha must not be ancestor")
	}
	added := g.AddedFiles(root, first, third)
	want := []string{"new file.txt", "新文件.txt"}
	if !reflect.DeepEqual(added, want) {
		t.Fatalf("added = %v want %v", added, want)
	}
	if got := g.RemoteRefsContaining(root, second); len(got) != 0 {
		t.Fatalf("no remotes yet: %v", got)
	}
	runGitCmd(t, root, "update-ref", "refs/remotes/origin/main", third)
	runGitCmd(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	pushed := g.RemoteRefsContaining(root, second)
	if !reflect.DeepEqual(pushed, []string{"origin/main"}) {
		t.Fatalf("pushed refs = %v", pushed)
	}
}

func TestResetMixedAndStagePaths(t *testing.T) {
	g := NewExec()
	root := initRepo(t)
	base := commitFile(t, root, "a.txt", "one\n", "first")
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("two\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new.txt"), []byte("new\n"), 0644); err != nil {
		t.Fatal(err)
	}
	runGitCmd(t, root, "add", "--", "a.txt", "new.txt")
	runGitCmd(t, root, "commit", "-q", "-m", "second")
	if ok, detail := g.ResetMixed(root, base); !ok {
		t.Fatalf("reset failed: %s", detail)
	}
	if g.Head(root) != base {
		t.Fatalf("HEAD = %q want %q", g.Head(root), base)
	}
	status := runGitCmd(t, root, "status", "--porcelain")
	if !strings.Contains(status, "M a.txt") || !strings.Contains(status, "?? new.txt") {
		t.Fatalf("working tree not preserved: %q", status)
	}
	if ok, detail := g.StagePaths(root, nil); !ok {
		t.Fatalf("empty stage failed: %s", detail)
	}
	if ok, detail := g.StagePaths(root, []string{"new.txt"}); !ok {
		t.Fatalf("stage failed: %s", detail)
	}
	status = runGitCmd(t, root, "status", "--porcelain")
	if !strings.Contains(status, "A  new.txt") {
		t.Fatalf("staged file missing: %q", status)
	}
	if ok, detail := g.ResetMixed(root, "no-such-ref"); ok || detail == "" {
		t.Fatalf("bad reset should fail with detail: ok=%v detail=%q", ok, detail)
	}
}

func TestMissingGitBinaryIsSafe(t *testing.T) {
	g := &Exec{run: func(string, ...string) result { return result{ok: false, code: -1} }}
	if g.InRepo("/x") || g.Head("/x") != "" || g.Branch("/x") != "" || g.TopLevel("/x") != "" {
		t.Fatal("missing git must read as absent")
	}
	if ok, detail := g.ResetMixed("/x", "sha"); ok || detail == "" {
		t.Fatal("missing git reset must fail")
	}
	if ok, detail := g.StagePaths("/x", []string{"a"}); ok || detail == "" {
		t.Fatal("missing git add must fail")
	}
	if ok, _ := g.StagePaths("/x", nil); !ok {
		t.Fatal("empty stage paths needs no git")
	}
}
