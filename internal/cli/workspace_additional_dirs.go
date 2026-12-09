package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pipeline"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// claudeAdditionalDirsPath es la ruta, bajo la raíz del proyecto, del fichero de
// configuración personal de Claude Code: Claude Code no lo versiona (es local de cada
// persona) y es donde escribe él mismo las aprobaciones de MCP.
var claudeAdditionalDirsPath = filepath.Join(".claude", "settings.local.json")

// claudeAdditionalDirsKey es la lista de Claude Code con las carpetas fuera de la
// raíz de la sesión en las que el agente puede leer, editar y ejecutar órdenes.
var claudeAdditionalDirsKey = []string{"permissions", "additionalDirectories"}

// claudeAdditionalDirsStep declara como directorios adicionales de Claude Code las
// carpetas del proyecto que quedan fuera de la maestra (H-36): la raíz de worktrees
// en la que `axiom branch ensure` crea los de cada cambio y, en multirepo, los
// repositorios de specs y de rol declarados fuera de ella. Sin esto, una sesión
// abierta en la maestra pide permiso en cada lectura o escritura del worktree y no
// puede ejecutar sus pruebas.
//
// Va a settings.local.json y no a settings.json: la raíz de worktrees es una
// preferencia personal (el hub puede guardar otra) y las rutas son absolutas de esta
// máquina. Se fusiona por unión: lo que el usuario ya declaró se conserva.
type claudeAdditionalDirsStep struct {
	id           string
	homeDir      string
	workspaceDir string

	// changedFiles es el acumulador de sync. Install lo deja en nil.
	changedFiles *[]string
}

func (s claudeAdditionalDirsStep) ID() string { return s.id }

func (s claudeAdditionalDirsStep) Run() error {
	dirs := claudeAdditionalDirectories(s.homeDir, s.workspaceDir)
	if len(dirs) == 0 {
		return nil
	}
	path := filepath.Join(s.workspaceDir, claudeAdditionalDirsPath)
	changed, err := mergeClaudeAdditionalDirectories(path, dirs)
	if err != nil {
		return err
	}
	if changed && s.changedFiles != nil {
		*s.changedFiles = append(*s.changedFiles, path)
	}
	return nil
}

// workspaceSettingsSteps devuelve los pasos que ajustan la configuración de proyecto
// de los agentes en una instalación de proyecto: el registro del fichero de
// instrucciones (OpenCode y Gemini solo lo cargan si está en su configuración) y, con
// Claude Code, sus directorios adicionales. idPrefix distingue los de sync.
func workspaceSettingsSteps(idPrefix, homeDir, workspaceDir string, scope InstallScope, agentIDs []model.AgentID, changedFiles *[]string) []pipeline.Step {
	if scope != ScopeWorkspace {
		return nil
	}
	var steps []pipeline.Step
	if registersWorkspaceInstructions(agentIDs) {
		steps = append(steps, workspaceInstructionsStep{id: idPrefix + "workspace-instructions", workspaceDir: workspaceDir, agents: agentIDs, changedFiles: changedFiles})
	}
	if strings.TrimSpace(workspaceDir) != "" && containsAgent(agentIDs, model.AgentClaudeCode) {
		steps = append(steps, claudeAdditionalDirsStep{id: idPrefix + "workspace-additional-dirs", homeDir: homeDir, workspaceDir: workspaceDir, changedFiles: changedFiles})
	}
	return steps
}

// claudeAdditionalDirectories devuelve, en orden y sin repetir, las carpetas del
// proyecto de workspaceDir que el agente necesita fuera de la maestra. Sin axiom.yaml
// no hay worktrees de Axiom ni repositorios declarados: no devuelve nada.
func claudeAdditionalDirectories(homeDir, workspaceDir string) []string {
	loc, err := workspace.LocateAt(workspaceDir)
	if err != nil || loc.Config == nil {
		return nil
	}
	master := filepath.Clean(loc.Master)
	var dirs []string
	if root, ok := projectWorktreeRoot(homeDir, master); ok {
		dirs = append(dirs, root)
	}
	if loc.Config.Workspace.Topology == workspace.TopologyMultirepo {
		for _, repo := range workspace.ProjectRepositories(loc) {
			dir := filepath.Clean(repo.Dir)
			if !pathidentity.Contains(master, dir) && !containsDirectory(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	return dirs
}

// projectWorktreeRoot es la raíz de worktrees efectiva del proyecto: la del hub si la
// persona guardó otra, o la de por defecto. ok es false con el modo in_place, en el
// que `ensure` no crea worktrees. Un hub ilegible no impide trabajar: rige el valor
// por defecto, como en el motor de ramas.
func projectWorktreeRoot(homeDir, master string) (string, bool) {
	manager, err := hub.NewManager(filepath.Join(system.AxiomDir(homeDir), "workspaces.json"))
	if err != nil {
		return branch.DefaultWorktreeRoot(master), true
	}
	prefs, _, err := manager.LookupWorktreePrefs(master)
	if err != nil {
		return branch.DefaultWorktreeRoot(master), true
	}
	if prefs.Mode == hub.WorktreeModeInPlace {
		return "", false
	}
	return filepath.Clean(prefs.Root), true
}

// mergeClaudeAdditionalDirectories añade a la lista del fichero las carpetas que
// faltan y conserva el resto del fichero. Un fichero que existe con contenido que no
// es JSON no se sobrescribe: es del usuario y perderlo no tiene vuelta atrás.
func mergeClaudeAdditionalDirectories(path string, dirs []string) (bool, error) {
	base, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, fmt.Errorf("leer %s: %w", path, err)
	}
	var declared []string
	if len(bytes.TrimSpace(base)) > 0 {
		doc, parseErr := filemerge.UnmarshalJSONObject(base)
		if parseErr != nil {
			return false, fmt.Errorf("%s no es JSON válido y Axiom no lo sobrescribe: corrígelo o muévelo y vuelve a ejecutar: %w", path, parseErr)
		}
		declared = jsonStringList(doc, claudeAdditionalDirsKey)
	}
	var missing []string
	for _, dir := range dirs {
		if !containsDirectory(declared, dir) {
			missing = append(missing, dir)
		}
	}
	if len(missing) == 0 {
		return false, nil
	}
	overlay, err := jsonNestedList(claudeAdditionalDirsKey, missing)
	if err != nil {
		return false, err
	}
	overlay, err = filemerge.UnionJSONArrays(base, overlay, claudeAdditionalDirsKey)
	if err != nil {
		return false, err
	}
	merged, err := filemerge.MergeJSONObjectsForPath(path, base, overlay)
	if err != nil {
		return false, fmt.Errorf("fusionar los directorios adicionales en %s: %w", path, err)
	}
	write, err := filemerge.WriteFileAtomic(path, merged, 0o644)
	if err != nil {
		return false, err
	}
	return write.Changed, nil
}

// containsDirectory dice si list ya nombra dir, comparando las rutas limpias (sin
// distinguir mayúsculas en Windows) o, si existen, por identidad de directorio.
func containsDirectory(list []string, dir string) bool {
	for _, entry := range list {
		clean := filepath.Clean(entry)
		if clean == dir || (runtime.GOOS == "windows" && strings.EqualFold(clean, dir)) || pathidentity.SameDirectory(clean, dir) {
			return true
		}
	}
	return false
}

// jsonStringList devuelve las cadenas de la lista que nombra key en doc.
func jsonStringList(doc map[string]any, key []string) []string {
	var node any = doc
	for _, part := range key {
		object, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = object[part]
	}
	list, _ := node.([]any)
	var out []string
	for _, entry := range list {
		if s, ok := entry.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// jsonNestedList devuelve un objeto JSON con values en la ruta key.
func jsonNestedList(key []string, values []string) ([]byte, error) {
	var node any = values
	for i := len(key) - 1; i >= 0; i-- {
		node = map[string]any{key[i]: node}
	}
	return json.Marshal(node)
}
