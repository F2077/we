package task

import "fmt"

var findingBuckets = []string{"confirmed", "unresolved", "rejected", "dropped"}

var staticNext = map[string]string{
	"init": "draft the plan in plan mode, present it on the ExitPlanMode card for approval, then settle the review schedule with the user; /we:next enters build",
	"done": "report the archive path, the active time and the cleanup choices to the user",
	"drop": "leave plan mode if still in it (ExitPlanMode), then report the archive path, the reason, the active time and the cleanup choices to the user",
}

func StaticNext(path string) (string, bool) {
	v, ok := staticNext[path]
	return v, ok
}

func NextBuild(st *State) string {
	total := len(st.Steps)
	if total == 0 || st.Cursor >= total {
		return "summarize what was built, then wait for the user's /we:next to wrap up"
	}
	kind := st.StepKind(st.Cursor)
	if kind == "user-review" {
		if st.Cursor > 0 {
			prev := st.StepKind(st.Cursor - 1)
			if prev == "build" || prev == "fix" {
				return "tell the user what to review in the uncommitted changes and wait for /we:next; on the signal commit the reviewed work with a pathspec, then run build advance"
			}
		}
		return "tell the user what to review and wait for /we:next; on the signal commit any reviewed changes with a pathspec, then run build advance"
	}
	if kind == "agent-review" {
		return "run the review round over the agreed scope per references/review.md without editing, present the findings and disposition (plus the fix review choice when fixes are accepted), then run build advance with the matching --insert sequence to close the review step"
	}
	label := st.StepLabel(st.Cursor)
	if label == "" {
		label = fmt.Sprint(st.Cursor + 1)
	}
	if st.FollowingStepKind() == "user-review" {
		return fmt.Sprintf("implement step %s, leave it uncommitted (stage new files) and run build advance into the user review", label)
	}
	return fmt.Sprintf("implement step %s, commit it and run build advance", label)
}

func sliceLen(v any) int {
	switch t := v.(type) {
	case []any:
		return len(t)
	case []string:
		return len(t)
	default:
		return 0
	}
}

func toInt(v any) int {
	switch t := v.(type) {
	case int:
		return t
	case int64:
		return int(t)
	case float64:
		return int(t)
	default:
		return 0
	}
}

func NextReviewResult(data map[string]any) string {
	total := 0
	if cv, exists := data["counts"]; exists && cv != nil {
		if counts, ok := cv.(map[string]int); ok {
			for _, bucket := range findingBuckets {
				total += counts[bucket]
			}
		} else if counts, ok := cv.(map[string]any); ok {
			for _, bucket := range findingBuckets {
				total += toInt(counts[bucket])
			}
		}
	} else {
		for _, bucket := range findingBuckets {
			total += sliceLen(data[bucket])
		}
	}
	if total > 0 {
		return "present the findings table and disposition per references/review.md, then run build advance (for accepted fixes pass the matching --insert sequence; the fix step runs its confirmation pass and commits, or leaves work uncommitted before an inserted user review)"
	}
	if sliceLen(data["gaps"]) > 0 {
		return "fill or record the coverage gaps before closing the review step; a gap is never a clean round"
	}
	return "record the clean round and report it, then run build advance to close the review step"
}
