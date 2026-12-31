package review

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/F2077/we/cli/internal/errs"
)

var Buckets = []string{"confirmed", "unresolved", "rejected", "dropped"}

var payloadKeys = []string{"confirmed", "unresolved", "rejected", "dropped", "reviewers", "gaps"}

const claimExcerpt = 200

func excerpt(claim string) string {
	runes := []rune(claim)
	if len(runes) <= claimExcerpt {
		return claim
	}
	return string(runes[:claimExcerpt]) + fmt.Sprintf("...[+%d chars]", len(runes)-claimExcerpt)
}

func compactFinding(finding map[string]any) map[string]any {
	claim := ""
	if v, ok := finding["claim"]; ok {
		if s, isStr := v.(string); isStr {
			claim = s
		} else {
			claim = strVal(v)
		}
	}
	projected := map[string]any{
		"id":        finding["id"],
		"dimension": finding["dimension"],
		"severity":  finding["severity"],
		"file":      finding["file"],
		"line":      finding["line"],
		"claim":     excerpt(claim),
	}
	for _, key := range []string{"verdict", "reason"} {
		if v, ok := finding[key]; ok {
			projected[key] = v
		}
	}
	return projected
}

func BuildView(payload map[string]any, compact bool, bucket string) map[string]any {
	view := make(map[string]any, len(payload)+3)
	for k, v := range payload {
		view[k] = v
	}
	counts := map[string]int{}
	for _, name := range Buckets {
		counts[name] = len(payload[name].([]any))
	}
	view["counts"] = counts
	if bucket != "" {
		view["bucket"] = bucket
		for _, name := range Buckets {
			if name != bucket {
				view[name] = []any{}
			}
		}
	}
	if compact {
		view["compact"] = true
		for _, name := range Buckets {
			findings := view[name].([]any)
			projected := make([]any, 0, len(findings))
			for _, item := range findings {
				projected = append(projected, compactFinding(item.(map[string]any)))
			}
			view[name] = projected
		}
	}
	return view
}

func valueOr(finding map[string]any, key string, def any) any {
	if v, ok := finding[key]; ok {
		return v
	}
	return def
}

func strVal(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprint(v)
	}
}

func Process(raw []byte, source string, fromStdin bool, compact bool, bucket string) (map[string]any, []string, error) {
	var decoded any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		if fromStdin {
			return nil, nil, errs.New("WeError", errs.ExitUsage,
				"pipe the review envelope JSON, not a log or transcript",
				"the review result on stdin is not JSON")
		}
		return nil, nil, errs.New("WeError", errs.ExitUsage,
			"pass the Workflow output file, not a log or transcript",
			"the review result file is not JSON: %s", source)
	}
	envelope, _ := decoded.(map[string]any)
	var payload map[string]any
	if envelope != nil {
		payload, _ = envelope["result"].(map[string]any)
	}
	valid := payload != nil
	if valid {
		for _, key := range payloadKeys {
			if _, ok := payload[key]; !ok {
				valid = false
				break
			}
		}
	}
	if !valid {
		subject := "the file"
		if fromStdin {
			subject = "stdin"
		}
		return nil, nil, errs.New("WeError", errs.ExitUsage,
			"the envelope's result needs confirmed, unresolved, rejected, dropped, reviewers and gaps",
			"%s carries no we review result", subject)
	}
	for _, key := range payloadKeys {
		if _, ok := payload[key].([]any); !ok {
			return nil, nil, errs.New("WeError", errs.ExitUsage, "",
				"the review result's %s is not a list", key)
		}
	}
	reviewers := payload["reviewers"].([]any)
	for _, r := range reviewers {
		if _, ok := r.(map[string]any); !ok {
			return nil, nil, errs.New("WeError", errs.ExitUsage, "", "a reviewers entry is not an object")
		}
	}
	number := 0
	for _, name := range Buckets {
		list := payload[name].([]any)
		for _, item := range list {
			finding, ok := item.(map[string]any)
			if !ok {
				return nil, nil, errs.New("WeError", errs.ExitUsage, "", "a %s finding is not an object", name)
			}
			number++
			finding["id"] = fmt.Sprintf("F%d", number)
		}
	}

	var lines []string
	countParts := make([]string, 0, len(Buckets))
	for _, name := range Buckets {
		countParts = append(countParts, fmt.Sprintf("%s: %d", name, len(payload[name].([]any))))
	}
	lines = append(lines, strings.Join(countParts, ", "))
	for _, r := range reviewers {
		reviewer := r.(map[string]any)
		label := "?"
		if v, ok := reviewer["label"]; ok {
			label = strVal(v)
		}
		verdict := "?"
		if v, ok := reviewer["verdict"]; ok {
			verdict = strVal(v)
		}
		lines = append(lines, fmt.Sprintf("reviewer %s: %s", label, verdict))
	}
	gaps := payload["gaps"].([]any)
	if len(gaps) > 0 {
		parts := make([]string, 0, len(gaps))
		for _, gap := range gaps {
			parts = append(parts, strVal(gap))
		}
		lines = append(lines, "gaps: "+strings.Join(parts, ", "))
	}
	if bucket != "" {
		lines = append(lines, "bucket: "+bucket)
	}
	for _, name := range Buckets {
		if bucket != "" && name != bucket {
			continue
		}
		for _, item := range payload[name].([]any) {
			finding := item.(map[string]any)
			lines = append(lines, fmt.Sprintf("%s [%s] %s %s %s:%s %s",
				strVal(finding["id"]), name,
				strVal(valueOr(finding, "dimension", "?")),
				strVal(valueOr(finding, "severity", "?")),
				strVal(valueOr(finding, "file", "?")),
				strVal(valueOr(finding, "line", "?")),
				strVal(valueOr(finding, "claim", "")),
			))
		}
	}
	var data map[string]any
	if compact || bucket != "" {
		data = BuildView(payload, compact, bucket)
	} else {
		data = payload
	}
	return data, lines, nil
}
