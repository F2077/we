package review

import "testing"

func BenchmarkParseDimensionSetsMarkdown(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := parseDimensionSetsMarkdown(sampleMarkdown); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseDimensionSetsJS(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if sets := parseDimensionSetsJS(sampleJS); len(sets) == 0 {
			b.Fatal("no dimension sets parsed")
		}
	}
}

func BenchmarkBalancedBlock(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := balancedBlock(sampleJS, "const DIMENSION_SETS = {"); err != nil {
			b.Fatal(err)
		}
	}
}
