package errs

import (
	"encoding/json"
	"testing"
)

func TestConstructors(t *testing.T) {
	nt := NoTask()
	if nt.Code != ExitNoTask || nt.Name != "NoTask" || nt.Remedy == "" || nt.Message == "" {
		t.Fatalf("NoTask wrong: %+v", nt)
	}
	if nt.Error() != nt.Message {
		t.Fatalf("Error() mismatch")
	}
	if b := Blocked("m", "r"); b.Code != ExitBlocked || b.Name != "WeError" || b.Remedy != "r" {
		t.Fatalf("Blocked wrong: %+v", b)
	}
	if u := Usage("r", "m"); u.Code != ExitUsage || u.Message != "m" || u.Remedy != "r" {
		t.Fatalf("Usage wrong: %+v", u)
	}
	if n := New("Custom", ExitSchema, "r", "x %d", 3); n.Name != "Custom" || n.Code != ExitSchema || n.Message != "x 3" {
		t.Fatalf("New wrong: %+v", n)
	}
}

func TestBadSchemaMessage(t *testing.T) {
	cases := []struct {
		schema any
		want   string
	}{
		{json.Number("4"), "task state carries unknown schema 4"},
		{"4", "task state carries unknown schema '4'"},
		{nil, "task state carries unknown schema None"},
		{true, "task state carries unknown schema True"},
		{false, "task state carries unknown schema False"},
		{4.5, "task state carries unknown schema 4.5"},
	}
	for _, tc := range cases {
		e := BadSchema(tc.schema)
		if e.Code != ExitSchema || e.Name != "BadSchema" {
			t.Fatalf("BadSchema(%v) metadata wrong: %+v", tc.schema, e)
		}
		if e.Message != tc.want {
			t.Fatalf("BadSchema(%v) = %q, want %q", tc.schema, e.Message, tc.want)
		}
	}
}
