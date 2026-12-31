package render

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestTruncateTextKeepsBoundary(t *testing.T) {
	text := "next: first\n" + "second\n" + strings.Repeat("x", 100) + "\n"
	got := TruncateText(text, 200, 40)
	if !strings.HasPrefix(got, "next: first\nsecond\n") {
		t.Fatalf("head cut unexpectedly: %q", got)
	}
	if !strings.Contains(got, "truncated 1 lines") {
		t.Fatalf("missing truncation marker: %q", got)
	}
	if strings.Contains(got, "xxx") {
		t.Fatalf("long line was not cut: %q", got)
	}
	if full := TruncateText(text, 200, 10000); full != text {
		t.Fatalf("small text must pass through unchanged")
	}
}

func TestOutputSayFirstSurvivesTruncate(t *testing.T) {
	out := New()
	out.Say(strings.Repeat("y", 20000))
	out.SayFirst("next: do the thing")
	got := TruncateText(out.Text(), MaxLines, MaxBytes)
	if !strings.HasPrefix(got, "next: do the thing\n") {
		t.Fatalf("next line lost: %q", got[:40])
	}
	if !strings.Contains(got, "truncated") {
		t.Fatalf("expected truncation marker")
	}
}

func TestNoteUncommitted(t *testing.T) {
	out := New()
	NoteUncommitted(out, []string{" M a.go", "?? b.go", "?? c.go", "?? d.go", "?? e.go"})
	want := "note: 5 uncommitted changes (a.go, b.go, c.go, +2 more)\n"
	if out.Text() != want {
		t.Fatalf("got %q want %q", out.Text(), want)
	}
}

func TestTruncateTextLineLimit(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 250; i++ {
		b.WriteString("line\n")
	}
	got := TruncateText(b.String(), MaxLines, MaxBytes)
	if strings.Count(got, "line\n") != MaxLines {
		t.Fatalf("kept %d lines, want %d", strings.Count(got, "line\n"), MaxLines)
	}
	if !strings.Contains(got, "truncated 50 lines") {
		t.Fatalf("line-limit marker wrong: %q", got[len(got)-80:])
	}
	exact := b.String()
	if len(exact) <= MaxBytes && TruncateText(exact, 250, MaxBytes) != exact {
		t.Fatal("text within bounds must pass through unchanged")
	}
}

func TestWriteTextAndWriteJSON(t *testing.T) {
	out := New()
	out.Say("next: do it")
	out.Say(strings.Repeat("z", 30000))

	var full, bounded bytes.Buffer
	WriteText(&full, out, true)
	WriteText(&bounded, out, false)
	if !strings.HasPrefix(bounded.String(), "next: do it\n") || !strings.Contains(bounded.String(), "truncated") {
		t.Fatalf("bounded write wrong: %q", bounded.String()[:60])
	}
	if strings.Contains(full.String(), "truncated") || !strings.Contains(full.String(), strings.Repeat("z", 30000)) {
		t.Fatal("full write must not truncate")
	}

	var jsonBuf bytes.Buffer
	WriteJSON(&jsonBuf, map[string]any{"html": "<x>", "n": 1})
	if !strings.Contains(jsonBuf.String(), "<x>") || strings.Count(jsonBuf.String(), "\n") != 1 {
		t.Fatalf("JSON write wrong: %q", jsonBuf.String())
	}
}

func BenchmarkTruncateTextFits(b *testing.B) {
	text := strings.Repeat("next: do the thing\n", 50)
	for i := 0; i < b.N; i++ {
		TruncateText(text, MaxLines, MaxBytes)
	}
}

func BenchmarkTruncateTextLong(b *testing.B) {
	var sb strings.Builder
	for i := 0; i < 500; i++ {
		sb.WriteString(strings.Repeat("x", 60))
		sb.WriteByte('\n')
	}
	text := sb.String()
	for i := 0; i < b.N; i++ {
		TruncateText(text, MaxLines, MaxBytes)
	}
}

func BenchmarkWriteJSONState(b *testing.B) {
	payload := map[string]any{
		"schema": 1, "id": "abc123def456", "title": "demo task", "phase": "build",
		"steps": []map[string]any{{"label": "1", "kind": "build"}, {"label": "2", "kind": "user-review"}},
		"next":  "implement step 2, commit it and run build advance",
	}
	for i := 0; i < b.N; i++ {
		WriteJSON(io.Discard, payload)
	}
}
