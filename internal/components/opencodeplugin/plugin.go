// Package opencodeplugin removes the OpenCode community plugins that earlier
// Axiom versions registered. Axiom no longer installs or updates them.
package opencodeplugin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

type Definition struct {
	ID          model.OpenCodeCommunityPluginID
	Name        string
	PackageName string
	RepoURL     string
}

var definitions = []Definition{
	{
		ID:          model.OpenCodePluginSubAgentStatusline,
		Name:        "Sub-agent Statusline",
		PackageName: "opencode-subagent-statusline",
		RepoURL:     "https://github.com/Joaquinvesapa/sub-agent-statusline",
	},
	{
		ID:          model.OpenCodePluginSDDEngramManage,
		Name:        "SDD Engram Manager",
		PackageName: "opencode-sdd-engram-manage",
		RepoURL:     "https://github.com/j0k3r-dev-rgl/sdd-engram-plugin",
	},
}

func DefinitionFor(id model.OpenCodeCommunityPluginID) (Definition, bool) {
	for _, def := range definitions {
		if def.ID == id {
			return def, true
		}
	}
	return Definition{}, false
}

// removeTUIPlugin removes every occurrence of pkg from tui.json's plugin[] list
// and keeps every other entry as it was. It returns the exact replacement bytes
// without writing so the caller can perform a guarded write.
// If the file is missing or pkg is not present, it returns (false, nil, nil).
func removeTUIPlugin(path, pkg string) (bool, []byte, error) {
	root := map[string]any{"$schema": "https://opencode.ai/tui.json"}
	data, readErr := os.ReadFile(path)
	switch {
	case readErr == nil && len(bytes.TrimSpace(data)) > 0:
		if err := json.Unmarshal(data, &root); err != nil {
			return false, nil, fmt.Errorf("parse OpenCode TUI config %q: %w", path, err)
		}
	case readErr != nil && !os.IsNotExist(readErr):
		return false, nil, fmt.Errorf("read OpenCode TUI config %q: %w", path, readErr)
	}

	plugins, _ := root["plugin"].([]any)
	kept := make([]any, 0, len(plugins))
	changedAny := false
	for _, existing := range plugins {
		if isTUIPluginEntry(existing, pkg) {
			changedAny = true
			continue
		}
		kept = append(kept, existing)
	}
	if !changedAny {
		return false, nil, nil
	}
	root["plugin"] = kept

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return false, nil, err
	}
	out = append(out, '\n')
	return true, out, nil
}

// isTUIPluginEntry reports whether a plugin[] entry loads pkg. OpenCode accepts
// "pkg", "pkg@version" and [spec, options].
func isTUIPluginEntry(entry any, pkg string) bool {
	if tuple, ok := entry.([]any); ok && len(tuple) > 0 {
		entry = tuple[0]
	}
	spec, _ := entry.(string)
	spec = strings.TrimSpace(spec)
	return spec == pkg || strings.HasPrefix(spec, pkg+"@")
}
