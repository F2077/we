package review

import (
	"encoding/json"
	"strings"
	"testing"
)

func envelope(t *testing.T, mutate func(map[string]any)) []byte {
	t.Helper()
	payload := map[string]any{
		"confirmed": []any{
			map[string]any{"severity": "blocking", "dimension": "correctness", "file": "a.py", "line": 3,
				"claim": "a claim", "evidence": "evidence", "suggestedFix": "a fix"},
		},
		"unresolved": []any{},
		"rejected":   []any{},
		"dropped":    []any{},
		"reviewers":  []any{map[string]any{"label": "core", "verdict": "FINDINGS"}},
		"gaps":       []any{},
	}
	if mutate != nil {
		mutate(payload)
	}
	raw, err := json.Marshal(map[string]any{"result": payload})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestNumberingAndViews(t *testing.T) {
	raw := envelope(t, nil)
	data, lines, err := Process(raw, "workflow-output.json", false, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if data["confirmed"].([]any)[0].(map[string]any)["id"] != "F1" {
		t.Fatalf("id not assigned: %#v", data["confirmed"])
	}
	if !strings.Contains(strings.Join(lines, "\n"), "confirmed: 1") {
		t.Fatalf("unexpected text lines: %v", lines)
	}
	compact, _, err := Process(raw, "f.json", false, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if compact["compact"] != true {
		t.Fatalf("compact marker missing")
	}
	finding := compact["confirmed"].([]any)[0].(map[string]any)
	if len(finding) != 6 {
		t.Fatalf("compact finding should project to six fields, got %v", finding)
	}
	counts := compact["counts"].(map[string]int)
	if counts["confirmed"] != 1 {
		t.Fatalf("counts = %v", counts)
	}
	bucket, _, err := Process(raw, "f.json", false, false, "dropped")
	if err != nil {
		t.Fatal(err)
	}
	if bucket["bucket"] != "dropped" || len(bucket["confirmed"].([]any)) != 0 {
		t.Fatalf("bucket view wrong: %v", bucket)
	}
	if bucket["counts"].(map[string]int)["confirmed"] != 1 {
		t.Fatalf("bucket view must keep full-round counts")
	}
}

func TestCompactExcerpt(t *testing.T) {
	raw := envelope(t, func(payload map[string]any) {
		payload["confirmed"].([]any)[0].(map[string]any)["claim"] = strings.Repeat("x", 300)
	})
	data, _, err := Process(raw, "f.json", false, true, "")
	if err != nil {
		t.Fatal(err)
	}
	claim := data["confirmed"].([]any)[0].(map[string]any)["claim"].(string)
	if !strings.HasSuffix(claim, "...[+100 chars]") {
		t.Fatalf("claim excerpt marker missing: %q", claim)
	}
}

func TestValidationErrors(t *testing.T) {
	if _, _, err := Process([]byte("not json"), "stdin", true, false, ""); err == nil {
		t.Fatal("invalid JSON must fail")
	}
	if _, _, err := Process([]byte(`{"result": {"confirmed": []}}`), "f", false, false, ""); err == nil {
		t.Fatal("missing keys must fail")
	}
	bad := envelope(t, func(payload map[string]any) { payload["confirmed"] = "oops" })
	if _, _, err := Process(bad, "f", false, false, ""); err == nil {
		t.Fatal("non-list bucket must fail")
	}
}

func multiBucketEnvelope(t *testing.T) []byte {
	t.Helper()
	mk := func(claim string, extra map[string]any) map[string]any {
		f := map[string]any{"severity": "minor", "dimension": "docs", "file": "b.go", "line": 10, "claim": claim}
		for k, v := range extra {
			f[k] = v
		}
		return f
	}
	payload := map[string]any{
		"confirmed":  []any{mk("c1", nil), mk("c2", map[string]any{"verdict": "accepted", "reason": "clear"})},
		"unresolved": []any{mk("u1", nil)},
		"rejected":   []any{},
		"dropped":    []any{mk("d1", nil)},
		"reviewers": []any{
			map[string]any{"label": "core", "verdict": "FINDINGS"},
			map[string]any{"verdict": "PASS"},
		},
		"gaps": []any{"core", "docs"},
	}
	raw, err := json.Marshal(map[string]any{"result": payload})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestMultipleBucketsNumberingAndText(t *testing.T) {
	raw := multiBucketEnvelope(t)
	data, lines, err := Process(raw, "f.json", false, false, "")
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, bucket := range Buckets {
		for _, item := range data[bucket].([]any) {
			ids = append(ids, item.(map[string]any)["id"].(string))
		}
	}
	if strings.Join(ids, ",") != "F1,F2,F3,F4" {
		t.Fatalf("ids = %v", ids)
	}
	text := strings.Join(lines, "\n")
	for _, want := range []string{
		"confirmed: 2, unresolved: 1, rejected: 0, dropped: 1",
		"reviewer core: FINDINGS",
		"reviewer ?: PASS",
		"gaps: core, docs",
		"F4 [dropped] docs minor b.go:10 d1",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("text missing %q:\n%s", want, text)
		}
	}
	_, bucketLines, err := Process(raw, "f.json", false, false, "unresolved")
	if err != nil {
		t.Fatal(err)
	}
	bucketText := strings.Join(bucketLines, "\n")
	if !strings.Contains(bucketText, "bucket: unresolved") || !strings.Contains(bucketText, "F3 [unresolved]") {
		t.Fatalf("bucket text wrong:\n%s", bucketText)
	}
	if strings.Contains(bucketText, "F1 [confirmed]") || strings.Contains(bucketText, "F4 [dropped]") {
		t.Fatalf("bucket text leaked other buckets:\n%s", bucketText)
	}
}

func TestCompactKeepsVerdictReason(t *testing.T) {
	raw := multiBucketEnvelope(t)
	data, _, err := Process(raw, "f.json", false, true, "")
	if err != nil {
		t.Fatal(err)
	}
	finding := data["confirmed"].([]any)[1].(map[string]any)
	if finding["verdict"] != "accepted" || finding["reason"] != "clear" {
		t.Fatalf("verdict/reason lost: %v", finding)
	}
	if len(finding) != 8 {
		t.Fatalf("expected 6 table fields + verdict + reason, got %v", finding)
	}
	plain := data["confirmed"].([]any)[0].(map[string]any)
	if _, exists := plain["verdict"]; exists {
		t.Fatalf("absent optional fields must stay absent: %v", plain)
	}
}

func TestExcerptMultibyte(t *testing.T) {
	claim := strings.Repeat("中", 201)
	got := excerpt(claim)
	if !strings.HasSuffix(got, "...[+1 chars]") {
		t.Fatalf("rune excerpt marker wrong: %q", got[len(got)-20:])
	}
	runes := []rune(strings.TrimSuffix(got, "...[+1 chars]"))
	if len(runes) != 200 {
		t.Fatalf("excerpt kept %d runes", len(runes))
	}
	if excerpt("short") != "short" {
		t.Fatal("short claim must pass through")
	}
}

func TestProcessErrorsDetail(t *testing.T) {
	_, _, err := Process([]byte("nope"), "stdin", true, false, "")
	if err == nil || !strings.Contains(err.Error(), "stdin is not JSON") {
		t.Fatalf("stdin JSON error = %v", err)
	}
	_, _, err = Process([]byte("nope"), "path/file.json", false, false, "")
	if err == nil || !strings.Contains(err.Error(), "file is not JSON: path/file.json") {
		t.Fatalf("file JSON error = %v", err)
	}
	cases := []struct {
		raw  string
		want string
	}{
		{`{"result": 5}`, "carries no we review result"},
		{`{"result": {"confirmed": [], "unresolved": [], "rejected": [], "dropped": [], "reviewers": [], "gaps": "x"}}`, "gaps is not a list"},
		{`{"result": {"confirmed": [], "unresolved": [], "rejected": [], "dropped": [], "reviewers": [1], "gaps": []}}`, "a reviewers entry is not an object"},
		{`{"result": {"confirmed": [1], "unresolved": [], "rejected": [], "dropped": [], "reviewers": [], "gaps": []}}`, "a confirmed finding is not an object"},
	}
	for _, tc := range cases {
		_, _, err := Process([]byte(tc.raw), "f.json", false, false, "")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("raw %s: err = %v want %q", tc.raw, err, tc.want)
		}
	}
}

func benchEnvelope(b *testing.B) []byte {
	b.Helper()
	finding := map[string]any{"severity": "blocking", "dimension": "correctness", "file": "a.py", "line": 3,
		"claim": strings.Repeat("claim text ", 8), "evidence": "evidence", "suggestedFix": "a fix"}
	payload := map[string]any{"reviewers": []any{map[string]any{"label": "core", "verdict": "FINDINGS"}}, "gaps": []any{}}
	for _, bucket := range Buckets {
		list := make([]any, 0, 10)
		for i := 0; i < 10; i++ {
			copyFinding := map[string]any{}
			for k, v := range finding {
				copyFinding[k] = v
			}
			list = append(list, copyFinding)
		}
		payload[bucket] = list
	}
	raw, err := json.Marshal(map[string]any{"result": payload})
	if err != nil {
		b.Fatal(err)
	}
	return raw
}

func BenchmarkProcessResult(b *testing.B) {
	raw := benchEnvelope(b)
	for i := 0; i < b.N; i++ {
		if _, _, err := Process(raw, "f.json", false, false, ""); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkProcessCompact(b *testing.B) {
	raw := benchEnvelope(b)
	for i := 0; i < b.N; i++ {
		if _, _, err := Process(raw, "f.json", false, true, ""); err != nil {
			b.Fatal(err)
		}
	}
}
