package plugin

import (
	"strings"
	"testing"
)

func validManifestFiles() map[string]string {
	return map[string]string{
		"plugins/we/.claude-plugin/plugin.json": `{"name":"we","version":"1.2.3","description":"demo","keywords":["k"]}`,
		".claude-plugin/marketplace.json":       `{"plugins":[{"name":"we","source":{"source":"url","url":"https://github.com/F2077/we.git","ref":"dist"},"description":"demo"}]}`,
		"cli/internal/version/VERSION":          "1.2.3\n",
	}
}

func TestVerifyManifest(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, validManifestFiles())
	if err := VerifyManifest(root); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}

	cases := []struct {
		name  string
		path  string
		value string
		want  string
	}{
		{"wrong plugin name", "plugins/we/.claude-plugin/plugin.json", `{"name":"other","version":"1.2.3","description":"demo","keywords":["k"]}`, "plugin name"},
		{"missing metadata", "plugins/we/.claude-plugin/plugin.json", `{"name":"we","version":"1.2.3","description":"","keywords":[]}`, "non-empty"},
		{"bad json", "plugins/we/.claude-plugin/plugin.json", `{`, "plugin.json"},
		{"missing marketplace entry", ".claude-plugin/marketplace.json", `{"plugins":[]}`, "marketplace has 0"},
		{"path source", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":"./plugins/we","description":"demo"}]}`, "marketplace source"},
		{"github source", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":{"source":"github","repo":"F2077/we","ref":"dist"},"description":"demo"}]}`, "marketplace source"},
		{"ssh url source", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":{"source":"url","url":"git@github.com:F2077/we.git","ref":"dist"},"description":"demo"}]}`, "marketplace source"},
		{"missing url source", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":{"source":"url","ref":"dist"},"description":"demo"}]}`, "url dist"},
		{"wrong source ref", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":{"source":"url","url":"https://github.com/F2077/we.git","ref":"main"},"description":"demo"}]}`, "marketplace source"},
		{"description mismatch", ".claude-plugin/marketplace.json", `{"plugins":[{"name":"we","source":{"source":"url","url":"https://github.com/F2077/we.git","ref":"dist"},"description":"different"}]}`, "description differs"},
		{"version mismatch", "cli/internal/version/VERSION", "9.9.9\n", "plugin version"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			files := validManifestFiles()
			files[tc.path] = tc.value
			writeTree(t, root, files)
			err := VerifyManifest(root)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("VerifyManifest = %v want substring %q", err, tc.want)
			}
		})
	}
}
