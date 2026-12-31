package review

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

const sampleMarkdown = "# Review dimension sets\n\n| Dimension set | Dimensions | Use when |\n| --- | --- | --- |\n| `core` | `correctness`, `proof` | code |\n| `docs` | `docs`, `conciseness` | docs |\n"

const sampleJS = "const CORE_DIMENSIONS = ['correctness', 'boundaries', 'proof']\nconst NON_CORE_DIMENSIONS = ['structure', 'docs', 'conciseness']\nconst DIMENSION_SETS = {\n  'core': ['correctness', 'proof'],\n  'docs': ['docs', 'conciseness'],\n}\n"

func TestParseDimensionSetsMarkdown(t *testing.T) {
	sets, err := parseDimensionSetsMarkdown(sampleMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if len(sets) != 2 || len(sets["core"]) != 2 || sets["core"][0] != "correctness" {
		t.Fatalf("sets = %v", sets)
	}
	if _, err := parseDimensionSetsMarkdown("no table\n"); err == nil || !strings.Contains(err.Error(), "no dimension sets") {
		t.Fatalf("empty markdown = %v", err)
	}
}

func TestParseDimensionSetsJS(t *testing.T) {
	block, err := balancedBlock(sampleJS, "const DIMENSION_SETS = {")
	if err != nil {
		t.Fatal(err)
	}
	sets := parseDimensionSetsJS(block)
	if len(sets) != 2 || sets["docs"][1] != "conciseness" {
		t.Fatalf("sets = %v", sets)
	}
}

func TestBalancedHelpers(t *testing.T) {
	if block, err := balancedBlock("x { a { b } }", "x {"); err != nil || block != "{ a { b } }" {
		t.Fatalf("balancedBlock = %q err=%v", block, err)
	}
	if _, err := balancedBlock("x {", "x {"); err == nil {
		t.Fatal("unbalanced block accepted")
	}
	if _, err := balancedBlock("none", "x {"); err == nil {
		t.Fatal("missing marker accepted")
	}
	if array, err := balancedArray("const A = ['a', ['b']]", "const A = ["); err != nil || array != "['a', ['b']]" {
		t.Fatalf("balancedArray = %q err=%v", array, err)
	}
	if _, err := balancedArray("const A = [", "const A = ["); err == nil {
		t.Fatal("unbalanced array accepted")
	}
}

func dimensionFixture() map[string]string {
	files := map[string]string{
		"plugins/we/skills/review-dimensions/references/dimension-sets.md": sampleMarkdown,
		"plugins/we/workflows/review.js":                                   sampleJS,
	}
	for _, name := range dimensionNames {
		files["plugins/we/skills/review-dimensions/references/"+name+".md"] = "Your dimension: " + name + ".\n"
	}
	files["plugins/we/skills/review-dimensions/references/scheduling.md"] = "schedule\n"
	return files
}

func TestVerifyDimensionSets(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, dimensionFixture())
	if err := VerifyDimensionSets(root); err != nil {
		t.Fatalf("valid fixture rejected: %v", err)
	}

	driftRoot := t.TempDir()
	files := dimensionFixture()
	files["plugins/we/workflows/review.js"] = strings.Replace(sampleJS, "'core': ['correctness', 'proof']", "'core': ['correctness']", 1)
	writeTree(t, driftRoot, files)
	if err := VerifyDimensionSets(driftRoot); err == nil || !strings.Contains(err.Error(), "drifted") {
		t.Fatalf("drift = %v", err)
	}

	briefRoot := t.TempDir()
	files = dimensionFixture()
	files["plugins/we/skills/review-dimensions/references/docs.md"] = "no dimension line\n"
	writeTree(t, briefRoot, files)
	if err := VerifyDimensionSets(briefRoot); err == nil || !strings.Contains(err.Error(), "does not declare its dimension") {
		t.Fatalf("missing brief dimension = %v", err)
	}
}

func TestVerifyWorkflowRejectsMissingStructure(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"plugins/we/workflows/review.js": "export const meta = { name: 'review' }\n"})
	if err := VerifyWorkflow(root); err == nil {
		t.Fatal("incomplete workflow accepted")
	}
}
