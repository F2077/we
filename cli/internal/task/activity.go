package task

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/F2077/we/cli/internal/jsonx"
)

const activityFile = "activity.json"

type Activity struct {
	TaskID        string  `json:"task_id"`
	ActiveSeconds float64 `json:"active_seconds"`
	ActiveSince   float64 `json:"active_since"`
}

func ActivityPath(root string) string {
	return filepath.Join(root, StateDir, activityFile)
}

func defaultActivity(taskID string) Activity {
	return Activity{TaskID: taskID}
}

func numberOf(v any) float64 {
	switch t := v.(type) {
	case json.Number:
		f, err := t.Float64()
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || f < 0 {
			return 0
		}
		return f
	case float64:
		if math.IsNaN(t) || math.IsInf(t, 0) || t < 0 {
			return 0
		}
		return t
	default:
		return 0
	}
}

func LoadActivity(root, taskID string) Activity {
	text, err := os.ReadFile(ActivityPath(root))
	if err != nil {
		return defaultActivity(taskID)
	}
	dec := json.NewDecoder(bytes.NewReader(text))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return defaultActivity(taskID)
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return defaultActivity(taskID)
	}
	if id, ok := m["task_id"].(string); !ok || id != taskID {
		return defaultActivity(taskID)
	}
	return Activity{
		TaskID:        taskID,
		ActiveSeconds: numberOf(m["active_seconds"]),
		ActiveSince:   numberOf(m["active_since"]),
	}
}

func saveActivity(root string, record Activity) {
	if _, err := EnsureStateDir(root); err != nil {
		return
	}
	_ = jsonx.WriteIndent(ActivityPath(root), record)
}

func seconds(now time.Time) float64 {
	return float64(now.UnixNano()) / 1e9
}

func ActivityStart(root, taskID string, now time.Time) Activity {
	record := LoadActivity(root, taskID)
	record.ActiveSince = seconds(now)
	saveActivity(root, record)
	return record
}

func ActivitySettle(root, taskID string, now time.Time) Activity {
	record := LoadActivity(root, taskID)
	if record.ActiveSince > 0 {
		elapsed := seconds(now) - record.ActiveSince
		if elapsed > 0 {
			record.ActiveSeconds += elapsed
		}
		record.ActiveSince = 0
		saveActivity(root, record)
	}
	return record
}

func ActivityResume(root, taskID string, now time.Time) Activity {
	record := LoadActivity(root, taskID)
	if record.ActiveSince == 0 {
		record.ActiveSince = seconds(now)
		saveActivity(root, record)
	}
	return record
}

func ActivityTotal(root, taskID string, now time.Time) int {
	record := LoadActivity(root, taskID)
	total := record.ActiveSeconds
	if record.ActiveSince > 0 {
		elapsed := seconds(now) - record.ActiveSince
		if elapsed > 0 {
			total += elapsed
		}
	}
	if total < 0 {
		total = 0
	}
	return maxInt(0, int(math.RoundToEven(total)))
}

func ClearActivity(root string) {
	_ = os.Remove(ActivityPath(root))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
