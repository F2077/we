package fsx

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsFileAndExists(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "a.txt")
	if Exists(file) || IsFile(file) {
		t.Fatal("missing file reported as present")
	}
	if err := os.WriteFile(file, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if !Exists(file) || !IsFile(file) {
		t.Fatal("file not detected")
	}
	if !Exists(root) || IsFile(root) {
		t.Fatal("directory should exist but not be a file")
	}
}

func TestResolvePathFollowsSymlink(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if ResolvePath(link) != ResolvePath(target) {
		t.Fatalf("symlink not resolved: %q vs %q", ResolvePath(link), ResolvePath(target))
	}
	missing := filepath.Join(root, "nope", "..", "nope2")
	if got := ResolvePath(missing); got != filepath.Clean(missing) && got != filepath.Join(ResolvePath(root), "nope2") {
		t.Fatalf("nonexistent path resolved unexpectedly: %q", got)
	}
}

func TestCopyFilePreservesContentAndMode(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src.sh")
	dst := filepath.Join(root, "dst.sh")
	if err := os.WriteFile(src, []byte("#!/bin/sh\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := CopyFile(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "#!/bin/sh\n" {
		t.Fatalf("content = %q", data)
	}
	info, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0755 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
	if err := CopyFile(filepath.Join(root, "missing"), dst); err == nil {
		t.Fatal("missing source must error")
	}
}
