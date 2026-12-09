package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/engram"
	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// engramPromptCaptureDisabled dice si el axiom.yaml del proyecto apaga la captura de
// prompts de Engram (`engram.capture_prompts: false`). Solo rige en el ámbito de
// proyecto: en el global no hay axiom.yaml que consultar. Sin proyecto, o con un
// axiom.yaml que no carga, la captura queda como siempre; la propia orden ya
// informa del error de configuración.
func engramPromptCaptureDisabled(scope InstallScope, workspaceDir string) bool {
	if scope != ScopeWorkspace || workspaceDir == "" {
		return false
	}
	loc, err := workspace.Locate(workspaceDir)
	if err != nil || loc.Config == nil {
		return false
	}
	return !loc.Config.PromptCaptureEnabled()
}

// engramProjectConfigPath es el fichero con el que Engram fija el proyecto de una
// carpeta (`engram init`): `project_name` manda sobre la detección por carpeta.
var engramProjectConfigPath = filepath.Join(".engram", "config.json")

// ensureEngramWorkspaceProject fija el proyecto de Engram de un multirepo (H-19) y lo
// devuelve para la entrada MCP del proyecto (`--project`). La maestra contiene varios
// repositorios y Engram la ve ambigua; desde un repositorio o un worktree resolvería
// el nombre de su remoto. El nombre es el `project_name` que ya declare
// `<maestra>/.engram/config.json`, que nunca se reescribe; si no existe, se crea con
// el nombre de la carpeta maestra en minúsculas y created es su ruta.
//
// Fuera del ámbito workspace, sin axiom.yaml o en otra topología no hace nada. Un
// fichero ilegible tampoco se toca: Engram ya informa de él, y sin nombre fiable la
// entrada MCP queda como siempre.
func ensureEngramWorkspaceProject(scope InstallScope, workspaceDir string) (project, created string, err error) {
	if scope != ScopeWorkspace || workspaceDir == "" {
		return "", "", nil
	}
	loc, locErr := workspace.Locate(workspaceDir)
	if locErr != nil || loc.Config == nil || loc.Config.Workspace.Topology != workspace.TopologyMultirepo {
		return "", "", nil
	}
	path := filepath.Join(loc.Master, engramProjectConfigPath)
	raw, readErr := os.ReadFile(path)
	switch {
	case readErr == nil:
		var cfg struct {
			ProjectName string `json:"project_name"`
		}
		if json.Unmarshal(raw, &cfg) != nil {
			return "", "", nil
		}
		return strings.TrimSpace(cfg.ProjectName), "", nil
	case !os.IsNotExist(readErr):
		return "", "", fmt.Errorf("leer %s: %w", path, readErr)
	}
	project = strings.ToLower(filepath.Base(filepath.Clean(loc.Master)))
	content, _ := json.MarshalIndent(map[string]string{"project_name": project}, "", "  ")
	if _, err := filemerge.WriteFileAtomic(path, append(content, '\n'), 0o644); err != nil {
		return "", "", fmt.Errorf("fijar el proyecto de Engram en %s: %w", path, err)
	}
	return project, path, nil
}

// engramInjectOptions reúne las opciones de inyección de Engram que comparten setup y
// sync: las asignaciones de modelos de Codex, la versión instalada, la captura de
// prompts del proyecto y, en un multirepo, su proyecto de Engram, que crea si falta
// (created es entonces la ruta de `.engram/config.json`).
func engramInjectOptions(selection model.Selection, version string, scope InstallScope, workspaceDir string) (opts engram.InjectOptions, created string, err error) {
	project, created, err := ensureEngramWorkspaceProject(scope, workspaceDir)
	if err != nil {
		return engram.InjectOptions{}, "", err
	}
	return engram.InjectOptions{
		CodexOrchestratorAssignment: selection.CodexOrchestratorAssignment,
		CodexCarrilModelAssignments: selection.CodexCarrilModelAssignments,
		CodexModelAssignments:       selection.CodexModelAssignments,
		Version:                     version,
		DisablePromptCapture:        engramPromptCaptureDisabled(scope, workspaceDir),
		Project:                     project,
	}, created, nil
}
