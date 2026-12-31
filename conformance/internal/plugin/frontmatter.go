package plugin

import "strings"

type frontmatterPair struct {
	key   string
	value string
}

var allowedFrontmatterFields = map[string]bool{
	"name": true, "description": true, "when_to_use": true, "argument-hint": true,
	"arguments": true, "disable-model-invocation": true, "user-invocable": true,
	"allowed-tools": true, "disallowed-tools": true, "model": true, "effort": true,
	"context": true, "agent": true, "background": true, "hooks": true, "paths": true,
	"shell": true, "metadata": true, "license": true, "compatibility": true,
}

var booleanFrontmatterFields = map[string]bool{
	"disable-model-invocation": true, "user-invocable": true, "background": true,
}

var yamlKeywords = map[string]bool{
	"on": true, "off": true, "yes": true, "no": true, "y": true, "n": true,
	"true": true, "false": true, "null": true, "~": true,
}

func parseFrontmatter(text string) ([]frontmatterPair, bool) {
	if !strings.HasPrefix(text, "---\n") {
		return nil, false
	}
	rest := text[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		return nil, false
	}
	var pairs []frontmatterPair
	for _, line := range strings.Split(rest[:end], "\n") {
		if line == "" || line[0] == ' ' || line[0] == '\t' || line[0] == '#' {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		pairs = append(pairs, frontmatterPair{key: strings.TrimSpace(key), value: strings.TrimSpace(value)})
	}
	return pairs, true
}

func frontmatterMap(pairs []frontmatterPair) map[string]string {
	data := map[string]string{}
	for _, pair := range pairs {
		data[pair.key] = pair.value
	}
	return data
}

func unquotedScalar(value string) string {
	if len(value) >= 2 && value[0] == value[len(value)-1] && (value[0] == '"' || value[0] == '\'') {
		return value[1 : len(value)-1]
	}
	return value
}
