package sdd

import (
	"encoding/json"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v3/internal/agents"
)

// kiroSkillRegistryCommand refresca el registro de skills. Kiro ejecuta las acciones
// command en la raíz del proyecto (https://kiro.dev/docs/hooks/), así que basta
// --cwd . y no hace falta expandir variables de ninguna shell. Fuera de un proyecto
// Axiom el comando no hace nada.
const kiroSkillRegistryCommand = "axiom skill-registry refresh --quiet --no-gitignore --cwd ."

// kiroHooksFile es un fichero de hooks de Kiro (.kiro/hooks/<id>.json, esquema v1,
// compartido por Kiro IDE 1.0 y Kiro CLI V3).
type kiroHooksFile struct {
	Version string     `json:"version"`
	Hooks   []kiroHook `json:"hooks"`
}

type kiroHook struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Trigger     string         `json:"trigger"`
	Action      kiroHookAction `json:"action"`
	Timeout     int            `json:"timeout"`
}

type kiroHookAction struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

// KiroSkillRegistryHooksFile es el fichero de hooks propio de Axiom en la carpeta
// .kiro de root: el proyecto en ámbito workspace (lo leen Kiro IDE y Kiro CLI) o la
// carpeta de usuario en ámbito global (solo lo carga Kiro CLI V3). El fichero es
// entero de Axiom: los hooks de la persona van en otros ficheros de .kiro/hooks.
func KiroSkillRegistryHooksFile(adapter agents.Adapter, root string) string {
	return filepath.Join(adapter.GlobalConfigDir(root), "hooks", "axiom-skill-registry.json")
}

// KiroSkillRegistryHooksJSON es el contenido de ese fichero: un hook SessionStart,
// el único evento de inicio común a Kiro IDE y Kiro CLI V3
// (https://kiro.dev/docs/hooks/types/).
func KiroSkillRegistryHooksJSON() []byte {
	data, err := json.MarshalIndent(kiroHooksFile{
		Version: "v1",
		Hooks: []kiroHook{{
			Name:        "axiom-skill-registry",
			Description: "Axiom: refresca .atl/skill-registry.md al empezar la sesión. Fuera de un proyecto Axiom no hace nada.",
			Trigger:     "SessionStart",
			Action:      kiroHookAction{Type: "command", Command: kiroSkillRegistryCommand},
			Timeout:     30,
		}},
	}, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(data, '\n')
}
