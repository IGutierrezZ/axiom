package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// repeatedFlag es una opción de `axiom init` que se puede repetir (`--role`, `--role-tech`):
// guarda cada valor en el orden en que llega.
type repeatedFlag []string

func (f *repeatedFlag) String() string { return strings.Join(*f, " ") }

func (f *repeatedFlag) Set(value string) error {
	*f = append(*f, value)
	return nil
}

// splitList separa una lista con comas y descarta los elementos vacíos.
func splitList(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

// splitAssignment separa `<clave>=<lista>` y exige las dos partes.
func splitAssignment(flagName, raw string) (string, []string, error) {
	key, list, found := strings.Cut(raw, "=")
	key = strings.TrimSpace(key)
	values := splitList(list)
	if !found || key == "" || len(values) == 0 {
		return "", nil, fmt.Errorf("--%s %q no es válido: usa --%s <clave>=<valor>[,<valor>...]", flagName, raw, flagName)
	}
	return key, values, nil
}

// initRoles convierte las opciones `--role <clave>=<repo>[,<repo>...]` y
// `--role-tech <clave>=<tech>[,<tech>...]` en los roles del alta (H-01), en el orden de
// `--role`. Una clave repetida, una tecnología de un rol no declarado o una opción sin
// valores es un error. Las rutas y las claves las valida después el alta, con las mismas
// reglas que el formulario de la UI.
func initRoles(roles, techs []string) ([]hub.RoleInput, error) {
	var out []hub.RoleInput
	index := map[string]int{}
	for _, raw := range roles {
		key, repos, err := splitAssignment("role", raw)
		if err != nil {
			return nil, err
		}
		if _, dup := index[key]; dup {
			return nil, fmt.Errorf("--role %q repite el rol %q: declara todos sus repositorios en una sola opción", raw, key)
		}
		index[key] = len(out)
		out = append(out, hub.RoleInput{Key: key, Repositories: repos})
	}
	for _, raw := range techs {
		key, tech, err := splitAssignment("role-tech", raw)
		if err != nil {
			return nil, err
		}
		i, ok := index[key]
		if !ok {
			return nil, fmt.Errorf("--role-tech %q nombra el rol %q, que no se declara con --role", raw, key)
		}
		out[i].Tech = append(out[i].Tech, tech...)
	}
	return out, nil
}

// multirepoOnlyOptions comprueba que las opciones del alta multirepo solo llegan con esa
// topología: en monorepo-embedded el repositorio de specs es el propio y el único rol es
// `fullstack`.
func multirepoOnlyOptions(topology, specsRepo string, roles []hub.RoleInput) error {
	if topology == "multirepo" {
		return nil
	}
	if strings.TrimSpace(specsRepo) != "" {
		return fmt.Errorf("--specs-repo solo se admite con --topology multirepo")
	}
	if len(roles) > 0 {
		return fmt.Errorf("--role y --role-tech solo se admiten con --topology multirepo: en %s el único rol es fullstack", topology)
	}
	return nil
}

// activeHubProject devuelve el proyecto activo del hub antes del alta, o nil si no hay hub,
// no hay proyecto activo o no se puede leer el registro.
func activeHubProject(manager *hub.Manager) *hub.WorkspaceRecord {
	if manager == nil {
		return nil
	}
	cfg, err := manager.Load()
	if err != nil || cfg.ActiveWorkspace == "" {
		return nil
	}
	for i, w := range cfg.Workspaces {
		if w.ID == cfg.ActiveWorkspace || w.Path == cfg.ActiveWorkspace {
			return &cfg.Workspaces[i]
		}
	}
	return nil
}

// printActiveProject explica que el alta deja record como proyecto activo del hub (H-11): qué
// abre `axiom ui` sin --path y, si había otro proyecto activo, cuál era y cómo volver a él.
func printActiveProject(stdout io.Writer, record hub.WorkspaceRecord, previous *hub.WorkspaceRecord) {
	if previous == nil || previous.ID == record.ID {
		fmt.Fprintf(stdout, "  - Proyecto activo del hub: %s. `axiom ui` sin --path abrirá este proyecto.\n", record.Name)
		return
	}
	fmt.Fprintf(stdout, "  - Proyecto activo del hub: %s (antes: %s). `axiom ui` sin --path abrirá este proyecto; para volver al anterior: `axiom project switch %s`.\n",
		record.Name, previous.Name, previous.ID)
}
