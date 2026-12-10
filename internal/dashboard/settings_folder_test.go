package dashboard

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
)

// prov:WEB:1: el catálogo marca las claves que son rutas de carpeta con su base y el GET publica
// las carpetas base, para que el panel ofrezca el explorador y relativice la ruta elegida.
func TestSettingsGetMarksFolderKeysAndPublishesTheirBases(t *testing.T) {
	t.Parallel()
	root := newSettingsProject(t, settingsProjectYAML)
	router, _, _ := newPrefsServer(t, root)
	rr := request(router, http.MethodGet, "/api/settings", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/settings = %d: %s", rr.Code, rr.Body.String())
	}
	var dto struct {
		MasterDir     string `json:"masterDir"`
		WorkspaceRoot string `json:"workspaceRoot"`
		Entries       []struct {
			Key        string `json:"key"`
			FolderBase string `json:"folderBase"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &dto); err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(dto.MasterDir) != filepath.Clean(root) || dto.WorkspaceRoot == "" {
		t.Errorf("masterDir = %q, workspaceRoot = %q; quiero la carpeta del proyecto y su raíz", dto.MasterDir, dto.WorkspaceRoot)
	}
	want := map[string]string{
		"workspace.specs_repository": "master",
		"workspace.root":             "master",
		"sdd.legacy_sources":         "workspace",
		"workspace.name":             "",
		"git.integration_branch":     "",
	}
	seen := map[string]bool{}
	for _, entry := range dto.Entries {
		if base, ok := want[entry.Key]; ok {
			seen[entry.Key] = true
			if entry.FolderBase != base {
				t.Errorf("%s: folderBase = %q; quiero %q", entry.Key, entry.FolderBase, base)
			}
		}
	}
	for key := range want {
		if !seen[key] {
			t.Errorf("el catálogo no publica %s", key)
		}
	}
}
