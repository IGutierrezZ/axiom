package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// additionalDirsMultirepo monta, junto al HOME aislado de workspaceRootFixture, una
// carpeta maestra multirepo con el repositorio de specs dentro y un repositorio de rol
// hermano, fuera de la maestra. Devuelve (maestra, repositorio externo, home).
func additionalDirsMultirepo(t *testing.T) (master, external, home string) {
	t.Helper()
	_, _, home = workspaceRootFixture(t, false, false)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	master = filepath.Join(base, "maestra")
	external = filepath.Join(base, "repo-externo")
	for _, dir := range []string{filepath.Join(master, "repo-specs", "openspec", "changes"), filepath.Join(master, "repo-backend"), external} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWriteFile(t, filepath.Join(master, ".axiom-workspace"), []byte("config: repo-specs/axiom.yaml\n"))
	mustWriteFile(t, filepath.Join(master, "repo-specs", "axiom.yaml"), []byte(`workspace:
  name: ejemplo-multi
  topology: multirepo
  specs_repository: repo-specs
roles:
  backend:
    name: Backend
    repositories:
      - path: repo-backend
  frontend:
    name: Frontend
    repositories:
      - path: ../repo-externo
`))
	return master, external, home
}

// readAdditionalDirectories devuelve permissions.additionalDirectories del
// settings.local.json de Claude Code en la maestra.
func readAdditionalDirectories(t *testing.T, master string) (map[string]any, []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(master, ".claude", "settings.local.json"))
	if err != nil {
		t.Fatalf("leer settings.local.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings.local.json no es JSON: %v\n%s", err, raw)
	}
	perms, _ := doc["permissions"].(map[string]any)
	var dirs []string
	if list, ok := perms["additionalDirectories"].([]any); ok {
		for _, entry := range list {
			if s, ok := entry.(string); ok {
				dirs = append(dirs, filepath.Clean(s))
			}
		}
	}
	return doc, dirs
}

// H-36: en una instalación workspace de Claude Code, la raíz de worktrees de la
// maestra y los repositorios de rol que quedan fuera de ella se declaran como
// directorios adicionales; los que están dentro de la maestra no hacen falta.
func TestInstallInWorkspaceDeclaresWorktreeRootAsClaudeAdditionalDirectory(t *testing.T) {
	master, external, _ := additionalDirsMultirepo(t)

	if _, err := InstallInWorkspace(master, []string{"--agent", "claude-code", "--component", "permissions"}, system.DetectionResult{}); err != nil {
		t.Fatalf("InstallInWorkspace() error = %v", err)
	}

	_, dirs := readAdditionalDirectories(t, master)
	worktreeRoot := filepath.Join(filepath.Dir(master), "maestra-wt")
	for _, want := range []string{worktreeRoot, external} {
		if !slices.Contains(dirs, want) {
			t.Errorf("additionalDirectories = %v, falta %s", dirs, want)
		}
	}
	if slices.Contains(dirs, filepath.Join(master, "repo-backend")) {
		t.Errorf("additionalDirectories = %v: un repositorio dentro de la maestra no hace falta", dirs)
	}
}

// La raíz de worktrees es la del hub cuando la persona guardó otra, y con el modo
// in_place no hay worktrees que declarar. Lo que el usuario ya tenía se conserva y
// repetir la instalación no duplica nada.
func TestClaudeAdditionalDirectoriesFollowTheHubPrefsAndKeepUserEntries(t *testing.T) {
	master, external, home := additionalDirsMultirepo(t)
	customRoot := filepath.Join(filepath.Dir(master), "mis-worktrees")
	manager, err := hub.NewManager(filepath.Join(system.AxiomDir(home), "workspaces.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.RegisterWithWorktreePrefs(master, "ejemplo-multi", "multirepo", hub.WorktreePrefs{Root: customRoot}); err != nil {
		t.Fatal(err)
	}
	userDir := filepath.Join(filepath.Dir(master), "docs-equipo")
	mustWriteFile(t, filepath.Join(master, ".claude", "settings.local.json"),
		[]byte(`{"enabledMcpjsonServers":["context7"],"permissions":{"additionalDirectories":["`+filepath.ToSlash(userDir)+`"]}}`))

	args := []string{"--agent", "claude-code", "--component", "permissions"}
	for range 2 {
		if _, err := InstallInWorkspace(master, args, system.DetectionResult{}); err != nil {
			t.Fatalf("InstallInWorkspace() error = %v", err)
		}
	}
	doc, dirs := readAdditionalDirectories(t, master)
	want := []string{userDir, customRoot, external}
	if !slices.Equal(dirs, want) {
		t.Errorf("additionalDirectories = %v, se esperaba %v", dirs, want)
	}
	if _, ok := doc["enabledMcpjsonServers"]; !ok {
		t.Errorf("se perdió enabledMcpjsonServers del usuario: %v", doc)
	}

	if _, err := manager.SetWorktreePrefs(master, hub.WorktreePrefs{Mode: hub.WorktreeModeInPlace}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(master, ".claude", "settings.local.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallInWorkspace(master, args, system.DetectionResult{}); err != nil {
		t.Fatalf("InstallInWorkspace() error = %v", err)
	}
	if _, dirs := readAdditionalDirectories(t, master); !slices.Equal(dirs, []string{external}) {
		t.Errorf("con in_place additionalDirectories = %v, se esperaba solo %s", dirs, external)
	}
}
