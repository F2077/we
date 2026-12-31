package task

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/jsonx"
)

func sanitizeTitle(title string) string {
	var kept strings.Builder
	for _, c := range title {
		if unicode.IsLetter(c) || unicode.IsDigit(c) || c == '-' || c == '_' || c == '.' {
			kept.WriteRune(c)
		} else {
			kept.WriteRune('-')
		}
	}
	s := kept.String()
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	runes := []rune(s)
	if len(runes) > 60 {
		runes = runes[:60]
	}
	t := strings.Trim(string(runes), "-")
	if t == "" {
		return "task"
	}
	return t
}

func ArchiveDir(mainWorktree string) string {
	return filepath.Join(mainWorktree, StateDir, "archives")
}

func NextArchivePath(mainWorktree, title string, now time.Time) string {
	dir := ArchiveDir(mainWorktree)
	base := now.Format("20060102-150405") + "-" + sanitizeTitle(title)
	candidate := filepath.Join(dir, base+".zip")
	suffix := 2
	for fsx.Exists(candidate) {
		candidate = filepath.Join(dir, fmt.Sprintf("%s-%d.zip", base, suffix))
		suffix++
	}
	return candidate
}

func readPlanText(planFile string) (string, bool) {
	if planFile == "" {
		return "", false
	}
	data, err := os.ReadFile(planFile)
	if err != nil || !utf8.Valid(data) {
		return "", false
	}
	return string(data), true
}

func WriteArchive(st *State, outcome, reason string, activeSeconds int, now time.Time, mainWorktree string) (string, error) {
	if _, err := EnsureStateDir(mainWorktree); err != nil {
		return "", err
	}
	dir := ArchiveDir(mainWorktree)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	target := NextArchivePath(mainWorktree, st.Title, now)
	planText, planIncluded := readPlanText(st.PlanFile)
	base, err := jsonx.MarshalIndent(st)
	if err != nil {
		return "", err
	}
	var summary map[string]any
	if err := json.Unmarshal(base, &summary); err != nil {
		return "", err
	}
	delete(summary, "next")
	if activeSeconds < 0 {
		activeSeconds = 0
	}
	summary["closure"] = map[string]any{
		"at":             now.Format("2006-01-02T15:04:05"),
		"outcome":        outcome,
		"reason":         reason,
		"plan_included":  planIncluded,
		"active_seconds": activeSeconds,
	}
	summaryBytes, err := jsonx.MarshalIndent(summary)
	if err != nil {
		return "", err
	}
	f, err := os.Create(target)
	if err != nil {
		return "", err
	}
	bundle := zip.NewWriter(f)
	writeEntry := func(name string, content []byte) error {
		w, err := bundle.Create(name)
		if err != nil {
			return err
		}
		_, err = w.Write(content)
		return err
	}
	fail := func(err error) (string, error) {
		bundle.Close()
		f.Close()
		os.Remove(target)
		return "", err
	}
	if err := writeEntry("summary.json", summaryBytes); err != nil {
		return fail(err)
	}
	if planIncluded {
		if err := writeEntry("plan.md", []byte(planText)); err != nil {
			return fail(err)
		}
	}
	if err := writeEntry("intent.txt", []byte(st.Intent)); err != nil {
		return fail(err)
	}
	if err := bundle.Close(); err != nil {
		f.Close()
		os.Remove(target)
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(target)
		return "", err
	}
	return target, nil
}
