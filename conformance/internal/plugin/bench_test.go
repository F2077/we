package plugin

import (
	"strings"
	"testing"
)

const benchFrontmatter = "---\nname: demo\ndescription: \"A benchmark skill description with several: tokens and spaces.\"\nuser-invocable: false\nallowed-tools: \"Bash(we status), Bash(we --help)\"\n---\n\nBody text.\n"

func BenchmarkParseFrontmatter(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, ok := parseFrontmatter(benchFrontmatter); !ok {
			b.Fatal("frontmatter rejected")
		}
	}
}

func BenchmarkShingles(b *testing.B) {
	text := strings.Repeat("the entry rule and the flow skill share a bounded set of hard rules today ", 40)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = shingles(text)
	}
}

func BenchmarkVerifyManifest(b *testing.B) {
	root := b.TempDir()
	writeTree(b, root, validManifestFiles())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := VerifyManifest(root); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerifySkillFrontmatter(b *testing.B) {
	root := b.TempDir()
	writeTree(b, root, validSkillFiles())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := VerifySkillFrontmatter(root); err != nil {
			b.Fatal(err)
		}
	}
}
