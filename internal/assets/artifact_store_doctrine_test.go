package assets

import (
	"strings"
	"testing"
)

// H-251 (RF-PRE-12): los artefactos SDD se guardan siempre en OpenSpec y en Engram. La doctrina no
// puede decir que sin declaración el almacén es `openspec`, ni pedir que se pregunte.
func TestArtifactStoreDoctrineAlwaysPersistsToBothStores(t *testing.T) {
	const reported = "`hybrid` when `openspec/config.yaml` declares nothing or declares `openspec`"
	for _, path := range []string{
		"skills/_shared/sdd-orchestrator-sections.md",
		"claude/sdd-orchestrator-workflow.md",
		"skills/_shared/persistence-contract.md",
		"skills/_shared/sdd-status-contract.md",
	} {
		content := MustRead(path)
		requireContains(t, path, content, reported)
		if strings.Contains(content, "`openspec` when `openspec/config.yaml` declares nothing") {
			t.Errorf("%s: todavía dice que sin declaración el almacén es openspec", path)
		}
	}
	for _, path := range []string{
		"skills/_shared/sdd-orchestrator-sections.md",
		"claude/sdd-orchestrator-workflow.md",
	} {
		requireContains(t, path, MustRead(path), "report the Engram copy as pending")
	}
	for _, name := range []string{"sdd-new", "sdd-continue", "sdd-ff"} {
		path := "opencode/commands/" + name + ".md"
		if strings.Contains(MustRead(path), "Artifact store mode: ask") {
			t.Errorf("%s: pide preguntar el almacén, que es fijo", path)
		}
	}
}
