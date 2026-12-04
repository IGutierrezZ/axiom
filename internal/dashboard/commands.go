package dashboard

import (
	"errors"
	"io"
	"sync"

	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
	"github.com/IGutierrezZ/axiom/v3/internal/state"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// Commands son las órdenes de la CLI que el panel ejecuta en proceso: las mismas funciones que
// `axiom doctor`, `axiom restore`, `axiom install --scope workspace`, `axiom skill check` y la
// guarda A de los escritores de un cambio. Las inyecta cmd/axiom con SetCommands, como las
// pasarelas (SetGatesGateway, SetIntegrationsGateway): el panel no importa internal/cli.
type Commands struct {
	// BuildDoctorChecks arma las comprobaciones de `axiom doctor`.
	BuildDoctorChecks func(opts doctor.Options) []doctor.Check
	// RunRestore ejecuta `axiom restore` con args y escribe su salida en stdout.
	RunRestore func(args []string, stdout io.Writer) error
	// InstallInWorkspace instala en la raíz de projectDir con el núcleo de `axiom install --scope
	// workspace` (args son sus banderas) y devuelve los agentes instalados.
	InstallInWorkspace func(projectDir string, args []string, detection system.DetectionResult) ([]model.AgentID, error)
	// GuardChangeWriter es la guarda A de un escritor de la carpeta de un cambio, en el contexto
	// `ordinary`.
	GuardChangeWriter func(changeRoot, change, op string) error
	// RunSkillCheck ejecuta `axiom skill check` y devuelve su código de salida.
	RunSkillCheck func(args []string, stdout, stderr io.Writer) int
	// ReadProjectPhaseModels lee las asignaciones de modelo por fase del estado del proyecto.
	ReadProjectPhaseModels func(projectDir string) (state.ProjectPhaseModels, error)
	// SaveProjectPhaseModels guarda las asignaciones, regenera los adaptadores agents y devuelve
	// los ficheros que cambiaron.
	SaveProjectPhaseModels func(projectDir string, agents []model.AgentID, overrides state.PhaseModelOverrides) ([]string, error)
}

// errCommandMissing es la negativa de una orden que no se inyectó: el proceso arrancó el panel
// sin SetCommands. La guarda de escritura falla en cerrado con ella.
var errCommandMissing = errors.New("orden de la CLI no disponible: el panel se arrancó sin las órdenes de axiom")

var (
	commandsMu sync.RWMutex
	commands   Commands
)

// SetCommands inyecta las órdenes de la CLI para todos los servicios del proceso.
func SetCommands(c Commands) {
	commandsMu.Lock()
	defer commandsMu.Unlock()
	commands = c
}

func currentCommands() Commands {
	commandsMu.RLock()
	defer commandsMu.RUnlock()
	return commands
}

func buildDoctorChecks(opts doctor.Options) ([]doctor.Check, error) {
	run := currentCommands().BuildDoctorChecks
	if run == nil {
		return nil, errCommandMissing
	}
	return run(opts), nil
}

func runRestore(args []string, stdout io.Writer) error {
	run := currentCommands().RunRestore
	if run == nil {
		return errCommandMissing
	}
	return run(args, stdout)
}

func installInWorkspace(projectDir string, args []string, detection system.DetectionResult) ([]model.AgentID, error) {
	run := currentCommands().InstallInWorkspace
	if run == nil {
		return nil, errCommandMissing
	}
	return run(projectDir, args, detection)
}

// guardIncrementFolder es la guarda A de los escritores del dashboard que crean o modifican la
// carpeta de un cambio (alta, migración al acumulativo y handoff), en el contexto `ordinary`. Falla
// en cerrado ante un fallo interno de la consulta o si la guarda no se inyectó, y no bloquea lo
// exento ni lo que no puede comprobar.
func guardIncrementFolder(changeRoot, change, op string) error {
	guard := currentCommands().GuardChangeWriter
	if guard == nil {
		return errCommandMissing
	}
	return guard(changeRoot, change, op)
}

func runSkillCheck(args []string, stdout, stderr io.Writer) int {
	run := currentCommands().RunSkillCheck
	if run == nil {
		_, _ = io.WriteString(stderr, errCommandMissing.Error()+"\n")
		return 1
	}
	return run(args, stdout, stderr)
}

func readProjectPhaseModels(projectDir string) (state.ProjectPhaseModels, error) {
	run := currentCommands().ReadProjectPhaseModels
	if run == nil {
		return state.ProjectPhaseModels{}, errCommandMissing
	}
	return run(projectDir)
}

func saveProjectPhaseModels(projectDir string, agents []model.AgentID, overrides state.PhaseModelOverrides) ([]string, error) {
	run := currentCommands().SaveProjectPhaseModels
	if run == nil {
		return nil, errCommandMissing
	}
	return run(projectDir, agents, overrides)
}
