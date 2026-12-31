package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func toSlashPath(p string) string {
	return filepath.ToSlash(p)
}

func splitComma(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

func readStatuslinePayload(ctx *Context) map[string]any {
	if f, ok := ctx.In.(*os.File); ok {
		if fi, err := f.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
			return nil
		}
	}
	ch := make(chan []byte, 1)
	go func() {
		raw, err := io.ReadAll(ctx.In)
		if err != nil {
			ch <- nil
			return
		}
		ch <- raw
	}()
	select {
	case raw := <-ch:
		if raw == nil || strings.TrimSpace(string(raw)) == "" {
			return nil
		}
		var decoded any
		if err := json.Unmarshal(raw, &decoded); err != nil {
			return nil
		}
		if m, ok := decoded.(map[string]any); ok {
			return m
		}
		return nil
	case <-time.After(100 * time.Millisecond):
		return nil
	}
}
