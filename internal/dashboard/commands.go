package dashboard

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
	"github.com/IGutierrezZ/axiom/v3/internal/state"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/upgradereport"
)

// AppVersion es la versión del binario que sirve el panel, la misma que imprime `axiom
// --version`. La fija cmd/axiom al cargar, como cli.AppVersion; sin fijar vale "dev".
var AppVersion = "dev"

// Commands son las órdenes de la CLI que el panel ejecuta en proceso: las mismas funciones que
// `axiom doctor`, `axiom restore`, `axiom install --scope workspace`, `axiom skill check`, la
// guarda A de los escritores de un cambio, y las de internal/app: una línea de `axiom`, la
// actualización del binario y el índice de skills. Las inyecta cmd/axiom con SetCommands, como
// las pasarelas (SetGatesGateway, SetIntegrationsGateway): el panel no importa internal/cli ni,
// directa o transitivamente, nada que dependa de ella.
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
	// RunArgsFrom ejecuta en proceso la línea de `axiom` args con startDir como raíz del proyecto.
	RunArgsFrom func(args []string, stdout io.Writer, startDir string) error
	// RunUpgradeReport ejecuta la actualización solo del binario, en el canal channel si no está
	// vacío, y devuelve su informe estructurado.
	RunUpgradeReport func(ctx context.Context, stdout io.Writer, channel string) (upgradereport.Report, error)
	// RegenerateSkillsIndex regenera el índice unificado de skills de cwd.
	RegenerateSkillsIndex func(cwd, home string) error
	// RunSkillIndex ejecuta `axiom skill index` y devuelve su código de salida.
	RunSkillIndex func(args []string, stdout, stderr io.Writer) int
	// RunUpgradeTo ejecuta `axiom upgrade --to <tag>` (tag es vX.Y.Z), escribe su salida en stdout
	// y devuelve el resultado estructurado.
	RunUpgradeTo func(ctx context.Context, stdout io.Writer, tag string) (upgradereport.Report, error)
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

func runAppArgs(args []string, stdout io.Writer, startDir string) error {
	run := currentCommands().RunArgsFrom
	if run == nil {
		return errCommandMissing
	}
	return run(args, stdout, startDir)
}

func runUpgradeReport(ctx context.Context, stdout io.Writer, channel string) (upgradereport.Report, error) {
	run := currentCommands().RunUpgradeReport
	if run == nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, errCommandMissing
	}
	return run(ctx, stdout, channel)
}

func regenerateSkillsIndex(cwd, home string) error {
	run := currentCommands().RegenerateSkillsIndex
	if run == nil {
		return errCommandMissing
	}
	return run(cwd, home)
}

func runSkillIndex(args []string, stdout, stderr io.Writer) int {
	run := currentCommands().RunSkillIndex
	if run == nil {
		_, _ = io.WriteString(stderr, errCommandMissing.Error()+"\n")
		return 1
	}
	return run(args, stdout, stderr)
}

func runUpgradeTo(ctx context.Context, stdout io.Writer, tag string) (upgradereport.Report, error) {
	run := currentCommands().RunUpgradeTo
	if run == nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, errCommandMissing
	}
	return run(ctx, stdout, tag)
}
