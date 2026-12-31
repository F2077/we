package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/F2077/we/cli/internal/errs"
)

func contains(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func levenshtein(a, b []rune) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			min := prev[j] + 1
			if cur[j-1]+1 < min {
				min = cur[j-1] + 1
			}
			if prev[j-1]+cost < min {
				min = prev[j-1] + cost
			}
			cur[j] = min
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

func similarity(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	maxLen := len(ra)
	if len(rb) > maxLen {
		maxLen = len(rb)
	}
	if maxLen == 0 {
		return 1
	}
	return 1 - float64(levenshtein(ra, rb))/float64(maxLen)
}

func closest(value string, choices []string) string {
	best := ""
	bestScore := 0.6
	for _, c := range choices {
		score := similarity(value, c)
		if score >= 0.6 && (best == "" || score > bestScore) {
			best = c
			bestScore = score
		}
	}
	return best
}

func invalidChoice(name, value string, choices []string) *errs.ExitError {
	msg := fmt.Sprintf("invalid choice: '%s'", value)
	if name != "" {
		msg = fmt.Sprintf("argument %s: %s", name, msg)
	}
	msg += fmt.Sprintf(" (choose from %s)", "'"+strings.Join(choices, "', '")+"'")
	if close := closest(value, choices); close != "" {
		msg += "\ndid you mean: " + close + "?"
	}
	return &errs.ExitError{Message: msg, Code: errs.ExitUsage, Remedy: "run we --help", Name: "UsageError"}
}

func invalidCommand(value string, choices []string) *errs.ExitError {
	msg := fmt.Sprintf("invalid choice: '%s' (choose from %s)", value, "'"+strings.Join(choices, "', '")+"'")
	if close := closest(value, choices); close != "" {
		msg += "\ndid you mean: " + close + "?"
	}
	return &errs.ExitError{Message: msg, Code: errs.ExitUsage, Remedy: "run we --help", Name: "UsageError"}
}

func exactArgs(n int, names string) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) < n {
			return errs.Usage("run we --help", "the following arguments are required: "+names)
		}
		if len(args) > n {
			return errs.Usage("run we --help", "unrecognized arguments: "+strings.Join(args[n:], " "))
		}
		return nil
	}
}

func walkFlags(cmd *cobra.Command, acc map[string]bool) {
	visit := func(f *pflag.Flag) { acc["--"+f.Name] = true }
	cmd.Flags().VisitAll(visit)
	cmd.PersistentFlags().VisitAll(visit)
	for _, sub := range cmd.Commands() {
		walkFlags(sub, acc)
	}
}

func AppendFlagSuggestion(root *cobra.Command, message string) string {
	const prefix = "unknown flag: "
	idx := strings.Index(message, prefix)
	if idx < 0 {
		return message
	}
	rest := message[idx+len(prefix):]
	rest = strings.TrimSpace(strings.SplitN(rest, "\n", 2)[0])
	rest = strings.Trim(rest, `"'`)
	if !strings.HasPrefix(rest, "-") {
		return message
	}
	known := map[string]bool{}
	walkFlags(root, known)
	if known[rest] {
		return message
	}
	var names []string
	for name := range known {
		names = append(names, name)
	}
	if close := closest(rest, names); close != "" {
		return message + "\ndid you mean: " + close + "?"
	}
	return message
}
