package git

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/F2077/we/cli/internal/fsx"
)

type Runner interface {
	InRepo(root string) bool
	Uncommitted(root string) []string
	Head(root string) string
	IsAncestor(root, ancestor, descendant string) bool
	TopLevel(root string) string
	WorktreePaths(root string) []string
	MainWorktree(root string) string
	Branch(root string) string
	IsLinkedWorktree(root string) bool
	RemoteRefsContaining(root, rev string) []string
	AddedFiles(root, base, head string) []string
	ResetMixed(root, target string) (bool, string)
	StagePaths(root string, paths []string) (bool, string)
}

type result struct {
	stdout string
	stderr string
	code   int
	ok     bool
}

type Exec struct {
	run func(root string, args ...string) result
}

func NewExec() *Exec {
	return &Exec{run: runGit}
}

func runGit(root string, args ...string) result {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	if err == nil {
		return result{outBuf.String(), errBuf.String(), 0, true}
	}
	if exitErr, isExit := err.(*exec.ExitError); isExit {
		return result{outBuf.String(), errBuf.String(), exitErr.ExitCode(), true}
	}
	return result{"", "", -1, false}
}

func (e *Exec) cmd(root string, args ...string) result {
	return e.run(root, args...)
}

func splitLines(out string) []string {
	lines := strings.Split(out, "\n")
	res := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		res = append(res, line)
	}
	return res
}

func (e *Exec) TopLevel(root string) string {
	r := e.cmd(root, "rev-parse", "--show-toplevel")
	if !r.ok || r.code != 0 || strings.TrimSpace(r.stdout) == "" {
		return ""
	}
	return filepath.Clean(strings.TrimSpace(r.stdout))
}

func (e *Exec) InRepo(root string) bool {
	r := e.cmd(root, "rev-parse", "--git-dir")
	return r.ok && r.code == 0
}

func (e *Exec) Uncommitted(root string) []string {
	r := e.cmd(root, "status", "--porcelain")
	if !r.ok || r.code != 0 {
		return nil
	}
	res := []string{}
	for _, line := range splitLines(r.stdout) {
		if strings.TrimSpace(line) != "" {
			res = append(res, line)
		}
	}
	return res
}

func (e *Exec) Head(root string) string {
	r := e.cmd(root, "rev-parse", "HEAD")
	if !r.ok || r.code != 0 {
		return ""
	}
	return strings.TrimSpace(r.stdout)
}

func (e *Exec) IsAncestor(root, ancestor, descendant string) bool {
	r := e.cmd(root, "merge-base", "--is-ancestor", ancestor, descendant)
	return r.ok && r.code == 0
}

func (e *Exec) WorktreePaths(root string) []string {
	r := e.cmd(root, "worktree", "list", "--porcelain")
	if !r.ok || r.code != 0 {
		return []string{root}
	}
	paths := []string{}
	for _, line := range splitLines(r.stdout) {
		if strings.HasPrefix(line, "worktree ") {
			paths = append(paths, filepath.Clean(strings.TrimPrefix(line, "worktree ")))
		}
	}
	if len(paths) == 0 {
		return []string{root}
	}
	return paths
}

func (e *Exec) MainWorktree(root string) string {
	paths := e.WorktreePaths(root)
	if len(paths) > 0 {
		return paths[0]
	}
	return root
}

func (e *Exec) Branch(root string) string {
	r := e.cmd(root, "symbolic-ref", "--short", "HEAD")
	if r.ok && r.code == 0 && strings.TrimSpace(r.stdout) != "" {
		return strings.TrimSpace(r.stdout)
	}
	r = e.cmd(root, "rev-parse", "--short", "HEAD")
	if r.ok && r.code == 0 && strings.TrimSpace(r.stdout) != "" {
		return strings.TrimSpace(r.stdout)
	}
	return ""
}

func (e *Exec) IsLinkedWorktree(root string) bool {
	return fsx.ResolvePath(e.MainWorktree(root)) != fsx.ResolvePath(root)
}

func (e *Exec) RemoteRefsContaining(root, rev string) []string {
	r := e.cmd(root, "branch", "-r", "--contains", rev)
	if !r.ok || r.code != 0 {
		return nil
	}
	res := []string{}
	for _, line := range splitLines(r.stdout) {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.Contains(trimmed, "->") {
			res = append(res, trimmed)
		}
	}
	return res
}

func (e *Exec) AddedFiles(root, base, head string) []string {
	r := e.cmd(root, "diff", "--name-only", "--diff-filter=A", "-z", base, head)
	if !r.ok || r.code != 0 {
		return nil
	}
	res := []string{}
	for _, p := range strings.Split(r.stdout, "\x00") {
		if p != "" {
			res = append(res, p)
		}
	}
	return res
}

func (e *Exec) ResetMixed(root, target string) (bool, string) {
	r := e.cmd(root, "reset", "--mixed", target)
	if !r.ok {
		return false, "git is not available"
	}
	if r.code != 0 {
		detail := strings.TrimSpace(r.stderr)
		if detail == "" {
			detail = strings.TrimSpace(r.stdout)
		}
		return false, detail
	}
	return true, ""
}

func (e *Exec) StagePaths(root string, paths []string) (bool, string) {
	if len(paths) == 0 {
		return true, ""
	}
	r := e.cmd(root, append([]string{"add", "--"}, paths...)...)
	if !r.ok {
		return false, "git is not available"
	}
	if r.code != 0 {
		detail := strings.TrimSpace(r.stderr)
		if detail == "" {
			detail = strings.TrimSpace(r.stdout)
		}
		return false, detail
	}
	return true, ""
}
