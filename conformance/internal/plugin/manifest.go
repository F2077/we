// Package plugin verifies the plugin manifests, skill context rules, prose
// contracts, and hook wiring against the repository.
package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/F2077/we/conformance/internal/repo"
)

type Manifest struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Source      string   `json:"source"`
	Keywords    []string `json:"keywords"`
}

func VerifyManifest(root string) error {
	var plugin Manifest
	raw, err := repo.Read(root, "plugins/we/.claude-plugin/plugin.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &plugin); err != nil {
		return fmt.Errorf("plugin.json: %w", err)
	}
	var marketplace struct {
		Plugins []Manifest `json:"plugins"`
	}
	raw, err = repo.Read(root, ".claude-plugin/marketplace.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &marketplace); err != nil {
		return fmt.Errorf("marketplace.json: %w", err)
	}

	var problems []error
	if plugin.Name != "we" {
		problems = append(problems, fmt.Errorf("plugin name = %q, want we", plugin.Name))
	}
	if strings.TrimSpace(plugin.Description) == "" || len(plugin.Keywords) == 0 {
		problems = append(problems, errors.New("plugin description and keywords must be non-empty"))
	}
	var entries []Manifest
	for _, entry := range marketplace.Plugins {
		if entry.Name == plugin.Name {
			entries = append(entries, entry)
		}
	}
	if len(entries) != 1 {
		problems = append(problems, fmt.Errorf("marketplace has %d entries for %q", len(entries), plugin.Name))
	} else {
		if entries[0].Source != "./plugins/we" {
			problems = append(problems, fmt.Errorf("marketplace source = %q, want ./plugins/we", entries[0].Source))
		}
		if entries[0].Description != plugin.Description {
			problems = append(problems, errors.New("marketplace description differs from plugin.json"))
		}
	}
	version, err := repo.ReadString(root, "cli/internal/version/VERSION")
	if err != nil {
		return err
	}
	version = strings.TrimSpace(version)
	if plugin.Version != version {
		problems = append(problems, fmt.Errorf("plugin version %q != VERSION %q", plugin.Version, version))
	}
	return errors.Join(problems...)
}
