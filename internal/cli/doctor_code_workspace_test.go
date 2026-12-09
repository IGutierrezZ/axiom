package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// H-13: las instrucciones, los agentes y los MCP de Axiom para VS Code viven en la
// carpeta maestra (.github/ y .mcp.json). Un .code-workspace multi-root cuyas raíces
// son solo los repositorios los deja fuera. doctor avisa de un .code-workspace junto a
// la maestra (en ella o en su carpeta padre) que no la incluye.
func TestDoctorWarnsAboutACodeWorkspaceWithoutTheMasterFolder(t *testing.T) {
	cases := []struct {
		name       string
		file       string // relativo al padre de la maestra
		content    string
		wantStatus doctor.Status
	}{
		{name: "solo los repositorios", file: "equipo.code-workspace", wantStatus: doctor.StatusWarn,
			content: "{\n  // raíces del equipo\n  \"folders\": [{\"path\": \"maestra/repo-backend\"}, {\"path\": \"repo-externo\"},],\n}\n"},
		{name: "incluye la maestra", file: "equipo.code-workspace", wantStatus: doctor.StatusPass,
			content: `{"folders": [{"path": "maestra"}, {"path": "repo-externo"}]}`},
		{name: "en la maestra, con ruta relativa a ella", file: "maestra/proyecto.code-workspace", wantStatus: doctor.StatusPass,
			content: `{"folders": [{"path": "."}]}`},
		{name: "sin .code-workspace", wantStatus: doctor.StatusPass},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubDoctorWorld(t)
			master, _, home := additionalDirsMultirepo(t)
			t.Chdir(t.TempDir())
			if err := state.ProjectStore(home, master).Write(state.InstallState{InstalledAgents: []string{"vscode-copilot"}}); err != nil {
				t.Fatal(err)
			}
			if tc.file != "" {
				mustWriteFile(t, filepath.Join(filepath.Dir(master), filepath.FromSlash(tc.file)), []byte(tc.content))
			}

			got := runDoctorChecks(t, doctor.Options{Home: home, Root: master})

			r, ok := got[doctor.CheckProjectCodeWorkspace]
			if !ok || r.Status != tc.wantStatus {
				t.Fatalf("project:code_workspace = %+v (presente %v), se esperaba %s", r, ok, tc.wantStatus)
			}
			if tc.wantStatus == doctor.StatusWarn && (!strings.Contains(r.Detail, "equipo.code-workspace") || r.Remedy == nil) {
				t.Errorf("detalle = %q, se esperaba que nombrara el fichero, con remedio", r.Detail)
			}
		})
	}
}

// setup, en un multirepo con VS Code Copilot, dice qué carpeta abrir.
func TestInstallInWorkspaceTellsWhichFolderToOpenInVSCodeForMultirepo(t *testing.T) {
	master, _, _ := additionalDirsMultirepo(t)
	result, err := InstallInWorkspace(master, []string{"--agent", "vscode-copilot", "--component", "permissions"}, system.DetectionResult{})
	if err != nil {
		t.Fatalf("InstallInWorkspace() error = %v", err)
	}
	notes := strings.Join(result.Execution.ManualActions, "\n")
	for _, want := range []string{master, ".code-workspace", ".github"} {
		if !strings.Contains(notes, want) {
			t.Errorf("acciones manuales = %q, falta %q", notes, want)
		}
	}
}
