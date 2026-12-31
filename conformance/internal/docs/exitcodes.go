package docs

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

func declaredExitCodes(root string) (map[int]bool, error) {
	path := filepath.Join(root, "cli", "internal", "errs", "errs.go")
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		return nil, err
	}
	codes := map[int]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range spec.Names {
			if !strings.HasPrefix(name.Name, "Exit") || i >= len(spec.Values) {
				continue
			}
			lit, ok := spec.Values[i].(*ast.BasicLit)
			if !ok || lit.Kind != token.INT {
				continue
			}
			if code, err := strconv.Atoi(lit.Value); err == nil {
				codes[code] = true
			}
		}
		return true
	})
	if len(codes) == 0 {
		return nil, errors.New("no Exit* integer constants found in errs.go")
	}
	return codes, nil
}

func formatCodes(codes map[int]bool) string {
	out := make([]int, 0, len(codes))
	for code := range codes {
		out = append(out, code)
	}
	sort.Ints(out)
	parts := make([]string, len(out))
	for i, code := range out {
		parts[i] = strconv.Itoa(code)
	}
	return strings.Join(parts, ",")
}

func VerifyExitCodes(root string) error {
	doc, err := repo.ReadString(root, "plugins/we/skills/we/references/cli.md")
	if err != nil {
		return err
	}
	match := regexp.MustCompile(`(?s)## Exit codes\n(.*?)\n## `).FindStringSubmatch(doc)
	if match == nil {
		return errors.New("cli.md has no ## Exit codes section")
	}
	documented := map[int]bool{}
	for _, m := range regexp.MustCompile("`(\\d+)`").FindAllStringSubmatch(match[1], -1) {
		code, err := strconv.Atoi(m[1])
		if err != nil {
			return err
		}
		documented[code] = true
	}
	declared, err := declaredExitCodes(root)
	if err != nil {
		return err
	}
	if formatCodes(documented) != formatCodes(declared) {
		return fmt.Errorf("cli.md documents exit codes [%s] but errs.go declares [%s]", formatCodes(documented), formatCodes(declared))
	}
	return nil
}
