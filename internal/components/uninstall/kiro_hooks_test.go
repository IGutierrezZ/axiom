package uninstall

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/agents"
	"github.com/IGutierrezZ/axiom/v3/internal/components/sdd"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
	"github.com/IGutierrezZ/axiom/v3/internal/state"
)

func installKiroSDD(t *testing.T, home string) agents.Adapter {
	t.Helper()
	adapter, err := agents.NewAdapter(model.AgentKiro)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdd.Inject(home, adapter, ""); err != nil {
		t.Fatalf("sdd.Inject(kiro): %v", err)
	}
	return adapter
}

// Desinstalar Kiro retira el fichero de hooks propio de Axiom y conserva los hooks
// de la persona en la misma carpeta.
func TestUninstallKiroRemovesItsHooksFileAndKeepsTheUsers(t *testing.T) {
	home := copilotHome(t)
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentKiro)}}); err != nil {
		t.Fatal(err)
	}
	adapter := installKiroSDD(t, home)
	ours := sdd.KiroSkillRegistryHooksFile(adapter, home)
	theirs := filepath.Join(filepath.Dir(ours), "lint-on-save.json")
	if err := os.WriteFile(theirs, []byte(`{"version":"v1","hooks":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := newCopilotService(t, home).PartialUninstall([]model.AgentID{model.AgentKiro}, allManagedComponents); err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	if exists(ours) {
		t.Errorf("%s sigue en pie", ours)
	}
	if !exists(theirs) {
		t.Errorf("la desinstalación borró el hook de la persona %s", theirs)
	}
}

// Un fichero de hooks de Axiom que la persona editó se conserva con un aviso.
func TestUninstallKiroKeepsAnEditedHooksFile(t *testing.T) {
	home := copilotHome(t)
	if err := state.Write(home, state.InstallState{InstalledAgents: []string{string(model.AgentKiro)}}); err != nil {
		t.Fatal(err)
	}
	adapter := installKiroSDD(t, home)
	ours := sdd.KiroSkillRegistryHooksFile(adapter, home)
	edited := strings.Replace(string(sdd.KiroSkillRegistryHooksJSON()), `"timeout": 30`, `"timeout": 90`, 1)
	if err := os.WriteFile(ours, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := newCopilotService(t, home).PartialUninstall([]model.AgentID{model.AgentKiro}, allManagedComponents)
	if err != nil {
		t.Fatalf("PartialUninstall: %v", err)
	}
	if !exists(ours) {
		t.Fatalf("se borró un fichero de hooks que la persona había editado")
	}
	found := false
	for _, action := range result.ManualActions {
		if strings.Contains(action, ours) {
			found = true
		}
	}
	if !found {
		t.Errorf("no hay aviso del fichero conservado: %v", result.ManualActions)
	}
}
