package render

import (
	"fmt"
	"io"
	"strings"

	"github.com/F2077/we/cli/internal/jsonx"
)

const (
	MaxLines = 200
	MaxBytes = 16384
)

type Output struct {
	lines []string
}

func New() *Output { return &Output{} }

func (o *Output) Say(s string) {
	o.lines = append(o.lines, s+"\n")
}

func (o *Output) SayFirst(s string) {
	o.lines = append([]string{s + "\n"}, o.lines...)
}

func (o *Output) Text() string {
	return strings.Join(o.lines, "")
}

func splitLinesKeepEnds(text string) []string {
	if text == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			lines = append(lines, text[start:i+1])
			start = i + 1
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

func TruncateText(text string, maxLines, maxBytes int) string {
	encoded := len(text)
	lines := splitLinesKeepEnds(text)
	if len(lines) <= maxLines && encoded <= maxBytes {
		return text
	}
	var kept strings.Builder
	size := 0
	keptCount := 0
	for _, line := range lines {
		width := len(line)
		if keptCount >= maxLines || size+width > maxBytes {
			break
		}
		kept.WriteString(line)
		size += width
		keptCount++
	}
	head := kept.String()
	if head != "" && !strings.HasSuffix(head, "\n") {
		head += "\n"
	}
	return head + fmt.Sprintf("... [truncated %d lines (%d bytes); rerun with --full]", len(lines)-keptCount, encoded-size) + "\n"
}

func WriteText(w io.Writer, out *Output, full bool) {
	text := out.Text()
	if !full {
		text = TruncateText(text, MaxLines, MaxBytes)
	}
	if text != "" {
		fmt.Fprint(w, text)
	}
}

func MarshalLine(payload any) ([]byte, error) {
	return jsonx.MarshalLine(payload)
}

func WriteJSON(w io.Writer, payload any) {
	data, err := MarshalLine(payload)
	if err != nil {
		fmt.Fprintf(w, "we: cannot encode JSON: %s\n", err)
		return
	}
	_, _ = w.Write(data)
}

func NoteUncommitted(out *Output, entries []string) {
	if len(entries) == 0 {
		return
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if len(entry) > 3 {
			paths = append(paths, entry[3:])
		}
	}
	shown := strings.Join(firstN(paths, 3), ", ")
	if len(paths) > 3 {
		shown += fmt.Sprintf(", +%d more", len(paths)-3)
	}
	changes := "changes"
	if len(entries) == 1 {
		changes = "change"
	}
	out.Say(fmt.Sprintf("note: %d uncommitted %s (%s)", len(entries), changes, shown))
}

func firstN(items []string, n int) []string {
	if len(items) <= n {
		return items
	}
	return items[:n]
}
