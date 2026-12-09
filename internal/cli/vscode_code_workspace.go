package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Las instrucciones, los agentes y los MCP de Axiom para VS Code Copilot viven en la
// carpeta maestra (.github/instructions, .github/agents y .mcp.json). La documentación de
// VS Code los sitúa en la raíz del espacio de trabajo y no dice qué hace con varias raíces;
// un .code-workspace multi-root cuyas raíces son solo los repositorios del proyecto los deja
// fuera (H-13). Axiom no genera ni modifica .code-workspace: avisa.

// codeWorkspaceDoctorChecks devuelve `project:code_workspace` cuando VS Code Copilot está
// instalado en un proyecto con axiom.yaml.
func codeWorkspaceDoctorChecks(workspaceDir string, installedAgents []string) []doctor.Check {
	if strings.TrimSpace(workspaceDir) == "" || !slices.Contains(installedAgents, string(model.AgentVSCodeCopilot)) {
		return nil
	}
	loc, err := workspace.LocateAt(workspaceDir)
	if err != nil || loc.Config == nil {
		return nil
	}
	return []doctor.Check{{ID: doctor.CheckProjectCodeWorkspace, Scope: doctor.ScopeProject, Run: func(context.Context) doctor.Result {
		return checkCodeWorkspace(loc.Master)
	}}}
}

// checkCodeWorkspace avisa de cada .code-workspace de la carpeta maestra o de su carpeta
// padre que no incluye la maestra entre sus raíces. Uno que no se puede leer se nombra
// aparte: no se sabe qué abre.
func checkCodeWorkspace(master string) doctor.Result {
	master = filepath.Clean(master)
	var files []string
	for _, dir := range []string{master, filepath.Dir(master)} {
		matches, _ := filepath.Glob(filepath.Join(dir, "*.code-workspace"))
		files = append(files, matches...)
	}
	if len(files) == 0 {
		return doctor.Result{Status: doctor.StatusPass, Detail: "no .code-workspace next to the master folder " + master}
	}
	var without, unreadable []string
	for _, file := range files {
		folders, ok := codeWorkspaceFolders(file)
		switch {
		case !ok:
			unreadable = append(unreadable, file)
		case !containsDirectory(folders, master):
			without = append(without, file)
		}
	}
	if len(without) == 0 && len(unreadable) == 0 {
		return doctor.Result{Status: doctor.StatusPass, Detail: "every .code-workspace next to the project includes the master folder " + master}
	}
	var parts []string
	if len(without) > 0 {
		parts = append(parts, "these .code-workspace files do not include the master folder "+master+": "+strings.Join(without, ", ")+"; VS Code Copilot would not load Axiom's .github/instructions, .github/agents and .mcp.json")
	}
	if len(unreadable) > 0 {
		parts = append(parts, "these .code-workspace files could not be read: "+strings.Join(unreadable, ", "))
	}
	return doctor.Result{Status: doctor.StatusWarn, Detail: strings.Join(parts, "; "),
		Remedy: doctor.NewRemedy(doctor.RemedyFixWorkspace, "Open the master folder in VS Code, or add it as the first folder of the .code-workspace")}
}

// codeWorkspaceFolders devuelve las raíces de un .code-workspace (JSON con comentarios),
// resueltas contra su carpeta cuando son relativas. ok es false si no se puede leer.
func codeWorkspaceFolders(file string) ([]string, bool) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, false
	}
	doc, err := filemerge.UnmarshalJSONObject(raw)
	if err != nil {
		return nil, false
	}
	entries, _ := doc["folders"].([]any)
	var folders []string
	for _, entry := range entries {
		object, _ := entry.(map[string]any)
		path, _ := object["path"].(string)
		if strings.TrimSpace(path) == "" {
			continue
		}
		path = filepath.FromSlash(path)
		if !filepath.IsAbs(path) {
			path = filepath.Join(filepath.Dir(file), path)
		}
		folders = append(folders, filepath.Clean(path))
	}
	return folders, true
}

// vscodeMultirepoNotes es el aviso de `setup` para VS Code Copilot en un multirepo: qué
// carpeta abrir para que Copilot cargue lo que Axiom instala.
func vscodeMultirepoNotes(scope InstallScope, workspaceDir string, agentIDs []model.AgentID) []string {
	if scope != ScopeWorkspace || strings.TrimSpace(workspaceDir) == "" || !containsAgent(agentIDs, model.AgentVSCodeCopilot) {
		return nil
	}
	loc, err := workspace.LocateAt(workspaceDir)
	if err != nil || loc.Config == nil || loc.Config.Workspace.Topology != workspace.TopologyMultirepo {
		return nil
	}
	return []string{fmt.Sprintf("En VS Code abre la carpeta maestra (%s) o inclúyela como primera raíz de tu .code-workspace: las instrucciones (.github/instructions), los agentes (.github/agents) y los MCP (.mcp.json) de Axiom están en ella, y un .code-workspace cuyas raíces son solo los repositorios no los carga. `axiom doctor` avisa de los .code-workspace que no la incluyen.", loc.Master)}
}
