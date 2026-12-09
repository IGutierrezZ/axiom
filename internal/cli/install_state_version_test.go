package cli

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// H-10: un setup en un proyecto nuevo lee el estado global como semilla; la fusión
// conservaba la versión del binario de esa semilla en vez de la del binario que
// acaba de instalar, y doctor avisaba de recursos desfasados que no lo estaban.
func TestPersistInstallStateStampsTheInstallingBinaryVersion(t *testing.T) {
	for _, tt := range []struct {
		name  string
		flags InstallFlags
	}{
		{name: "instalación completa", flags: InstallFlags{}},
		{name: "agentes explícitos", flags: InstallFlags{Agents: []string{"codex"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AXIOM_STATE_DIR", "")
			home, project := t.TempDir(), t.TempDir()
			if err := state.Write(home, state.InstallState{InstalledAgents: []string{"opencode"}, InstalledBinaryVersion: "v3.9.0"}); err != nil {
				t.Fatal(err)
			}
			store := state.ProjectStore(home, project)
			fresh := state.InstallState{InstalledAgents: []string{"codex"}, InstalledBinaryVersion: "v4.0.0"}
			if err := persistInstallState(store, fresh, []string{"codex"}, tt.flags, "sha256:writer"); err != nil {
				t.Fatal(err)
			}
			got, err := store.Read()
			if err != nil {
				t.Fatal(err)
			}
			if got.InstalledBinaryVersion != "v4.0.0" {
				t.Fatalf("installed_binary_version = %q, quiero v4.0.0 (la del binario que instala)", got.InstalledBinaryVersion)
			}
			global, err := state.Read(home)
			if err != nil || global.InstalledBinaryVersion != "v3.9.0" {
				t.Fatalf("el estado global no debe cambiar: %#v, err = %v", global, err)
			}
		})
	}
}
