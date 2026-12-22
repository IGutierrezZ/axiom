package cli

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// realAgentDetection devuelve la detección real a la prueba (TestMain da todos los
// agentes por detectados). Cursor y Trae solo se detectan por su carpeta en HOME, así
// que el resultado no depende de la máquina.
func realAgentDetection(t *testing.T) {
	t.Helper()
	restore := agents.DetectedOverride
	agents.DetectedOverride = nil
	t.Cleanup(func() { agents.DetectedOverride = restore })
}

// Un --agent que no está en el equipo se rechaza entero, aunque vaya con otro que sí
// está, sin escribir nada ni lanzar comandos.
func TestRunInstallRejectsUndetectedAgents(t *testing.T) {
	for _, scope := range []string{"global", "workspace"} {
		t.Run(scope, func(t *testing.T) {
			home, workspace, commands := footprintEnv(t)
			t.Setenv("AXIOM_STATE_DIR", "")
			realAgentDetection(t)
			seedTraeHome(t, home)
			before := permissionsTreeSnapshot(t, home)

			_, err := RunInstall([]string{"--scope", scope, "--agent", "trae-ide,cursor"}, system.DetectionResult{})
			if err == nil {
				t.Fatal("RunInstall() con un agente no detectado debe fallar")
			}
			if !strings.Contains(err.Error(), "no se detecta en este equipo: cursor.") {
				t.Errorf("el error debe nombrar solo el agente que falta: %v", err)
			}
			assertSameTree(t, "home", before, permissionsTreeSnapshot(t, home))
			if len(commands.get()) != 0 {
				t.Errorf("no debe lanzarse ningún comando, se lanzaron %v", commands.get())
			}
			if entries, _ := os.ReadDir(workspace); len(entries) != 0 {
				t.Errorf("el proyecto debe quedar vacío, contiene %v", entries)
			}
		})
	}
}

// Sin --agent y sin ningún agente en el equipo no se configura ninguno.
func TestRunInstallWithoutDetectedAgentsFails(t *testing.T) {
	home, workspace, commands := footprintEnv(t)
	t.Setenv("AXIOM_STATE_DIR", "")
	before := permissionsTreeSnapshot(t, home)

	_, err := RunInstall([]string{"--scope", "workspace"}, makeDetectionWithAgents())
	if err == nil || !strings.Contains(err.Error(), "no se detecta ningún agente") {
		t.Fatalf("RunInstall() error = %v, quiero el aviso de que no hay agentes", err)
	}
	assertSameTree(t, "home", before, permissionsTreeSnapshot(t, home))
	if len(commands.get()) != 0 {
		t.Errorf("no debe lanzarse ningún comando, se lanzaron %v", commands.get())
	}
	if entries, _ := os.ReadDir(workspace); len(entries) != 0 {
		t.Errorf("el proyecto debe quedar vacío, contiene %v", entries)
	}
}

// Un agente detectado se instala con la detección real.
func TestRunInstallConfiguresADetectedAgent(t *testing.T) {
	home, _, _ := footprintEnv(t)
	t.Setenv("AXIOM_STATE_DIR", "")
	realAgentDetection(t)
	if err := os.MkdirAll(home+"/.cursor", 0o755); err != nil {
		t.Fatal(err)
	}
	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "cursor", "--component", "permissions"}, system.DetectionResult{})
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	if want := []model.AgentID{model.AgentCursor}; !slices.Equal(result.Selection.Agents, want) {
		t.Errorf("agentes = %v, quiero %v", result.Selection.Agents, want)
	}
}

func TestRunSyncRejectsAnExplicitUndetectedAgent(t *testing.T) {
	root, _, _ := workspaceAgentsFixture(t)
	t.Chdir(root)
	realAgentDetection(t)
	_, err := RunSync([]string{"--scope", "workspace", "--agent", "cursor"})
	if err == nil || !strings.Contains(err.Error(), "no se detecta en este equipo: cursor.") {
		t.Fatalf("RunSync() error = %v, quiero el rechazo del agente no detectado", err)
	}
}

// Los agentes registrados que no están en el equipo se omiten con un aviso, no se
// escribe nada por ellos y siguen en el estado del proyecto.
func TestRunSyncOmitsUndetectedRegisteredAgentsAndKeepsThem(t *testing.T) {
	root, _, home := workspaceAgentsFixture(t)
	t.Chdir(root)
	agentsRestore := agents.DetectedOverride
	agents.DetectedOverride = func(id model.AgentID, _ string) bool { return id == model.AgentClaudeCode }
	t.Cleanup(func() { agents.DetectedOverride = agentsRestore })
	store := state.ProjectStore(home, root)
	if err := store.Write(persistedAgents("claude-code", "cursor")); err != nil {
		t.Fatal(err)
	}
	notices := captureWorkspaceAgentsNotice(t)

	result, err := RunSync([]string{"--scope", "workspace"})
	if err != nil {
		t.Fatalf("RunSync() error = %v", err)
	}
	if want := []model.AgentID{model.AgentClaudeCode}; !slices.Equal(result.Agents, want) {
		t.Errorf("agentes sincronizados = %v, quiero %v", result.Agents, want)
	}
	if !strings.Contains(notices.String(), "cursor omitido: no se detecta en este equipo") {
		t.Errorf("falta el aviso de cursor:\n%s", notices)
	}
	if _, err := os.Stat(root + "/.cursor"); !os.IsNotExist(err) {
		t.Errorf("no debe escribirse la configuración de cursor (err=%v)", err)
	}
	persisted, err := store.Read()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"claude-code", "cursor"}; !slices.Equal(persisted.InstalledAgents, want) {
		t.Errorf("agentes registrados = %v, quiero %v", persisted.InstalledAgents, want)
	}
}
