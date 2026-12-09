package app

import (
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// TestResolveEngramProjectMultirepoReadsTheMasterConfig is the regression for
// C1 (prov:ENG:1): in a multirepo the skill-index mirror saves under the
// project fixed in `<master>/.engram/config.json`, the same value the Engram
// MCP entry receives as `--project`, also from the specs repository.
func TestResolveEngramProjectMultirepoReadsTheMasterConfig(t *testing.T) {
	ws := workspacetest.Canonical(t)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, ".engram", "config.json"), `{"project_name": "equipo-x"}`+"\n")

	for _, dir := range []string{ws.Master, ws.Specs} {
		if got, want := resolveEngramProject(dir), "equipo-x"; got != want {
			t.Errorf("resolveEngramProject(%s) = %q, want %q", dir, got, want)
		}
	}
}

// TestResolveEngramProjectWithoutMasterConfigKeepsTheFolderName pins the
// current answer elsewhere: the workspace folder name.
func TestResolveEngramProjectWithoutMasterConfigKeepsTheFolderName(t *testing.T) {
	ws := workspacetest.Canonical(t)
	if got, want := resolveEngramProject(ws.Specs), "repo-specs"; got != want {
		t.Errorf("multirepo without config: resolveEngramProject = %q, want %q", got, want)
	}

	embedded := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(embedded.Master, ".engram", "config.json"), `{"project_name": "ignored"}`+"\n")
	if got, want := resolveEngramProject(embedded.Master), filepath.Base(embedded.Master); got != want {
		t.Errorf("monorepo: resolveEngramProject = %q, want %q", got, want)
	}
}
