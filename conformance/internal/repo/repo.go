package repo

import (
	"errors"
	"os"
	"path/filepath"
)

// Root finds the repository root by walking up from the current directory until
// it finds the marketplace manifest and the CLI module side by side.
func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if isFile(filepath.Join(dir, ".claude-plugin", "marketplace.json")) &&
			isFile(filepath.Join(dir, "cli", "go.mod")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repository root not found; run the tests from inside the checkout")
		}
		dir = parent
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func Read(root, rel string) ([]byte, error) {
	return os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
}

func ReadString(root, rel string) (string, error) {
	data, err := Read(root, rel)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func Glob(root, pattern string) ([]string, error) {
	return filepath.Glob(filepath.Join(root, filepath.FromSlash(pattern)))
}
