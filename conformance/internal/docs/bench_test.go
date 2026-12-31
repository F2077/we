package docs

import "testing"

func BenchmarkParseChangelog(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if got := parseChangelog(validChangelog); len(got) == 0 {
			b.Fatal("no sections parsed")
		}
	}
}

func BenchmarkVersionCompare(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if compareVersions([3]int{1, 2, 3}, [3]int{1, 10, 0}) >= 0 {
			b.Fatal("comparison failed")
		}
	}
}
