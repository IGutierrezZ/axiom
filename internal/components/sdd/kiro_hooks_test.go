package sdd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// Kiro recibe un fichero propio en .kiro/hooks con un único hook SessionStart que
// refresca el registro de skills, en el esquema v1 que comparten Kiro IDE 1.0 y Kiro
// CLI V3. La instalación es idempotente.
func TestInstallKiroSkillRegistryHook(t *testing.T) {
	root := t.TempDir()
	adapter := mustAdapter(t, model.AgentKiro)

	first, err := installSkillRegistryAutomation(root, adapter)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".kiro", "hooks", "axiom-skill-registry.json")
	if !first.Changed || len(first.Files) != 1 || first.Files[0] != path {
		t.Fatalf("primera instalación = %+v, quiero %s", first, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, KiroSkillRegistryHooksJSON()) {
		t.Fatalf("contenido inesperado:\n%s", data)
	}

	var doc struct {
		Version string `json:"version"`
		Hooks   []struct {
			Name    string `json:"name"`
			Trigger string `json:"trigger"`
			Matcher string `json:"matcher"`
			Action  struct {
				Type    string `json:"type"`
				Command string `json:"command"`
			} `json:"action"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("el fichero no es JSON válido: %v", err)
	}
	if doc.Version != "v1" || len(doc.Hooks) != 1 {
		t.Fatalf("quiero version v1 y un hook: %+v", doc)
	}
	hook := doc.Hooks[0]
	if hook.Trigger != "SessionStart" || hook.Matcher != "" || hook.Action.Type != "command" ||
		hook.Action.Command != "axiom skill-registry refresh --quiet --no-gitignore --cwd ." {
		t.Fatalf("hook inesperado: %+v", hook)
	}

	second, err := installSkillRegistryAutomation(root, adapter)
	if err != nil || second.Changed {
		t.Fatalf("segunda instalación = %+v, %v; quiero sin cambios", second, err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(after, data) {
		t.Fatalf("la segunda instalación cambió el fichero")
	}
}

// Sdd.Inject instala el hook junto al resto de lo que escribe para Kiro.
func TestInjectKiroInstallsTheSkillRegistryHook(t *testing.T) {
	home := t.TempDir()
	if _, err := Inject(home, mustAdapter(t, model.AgentKiro), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".kiro", "hooks", "axiom-skill-registry.json")); err != nil {
		t.Fatalf("Inject no instaló el hook de Kiro: %v", err)
	}
}
