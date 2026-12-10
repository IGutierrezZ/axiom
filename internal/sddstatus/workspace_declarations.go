package sddstatus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// decorateWorkspaceDeclarations proyecta sobre el status lo que la resolución
// del workspace (workspace.Locate) tiene que comunicar: los avisos de Location
// (un axiom.yaml directo que no se pudo cargar y un planning home divergente de
// <maestra>/openspec) y las declaraciones válidas de axiom.yaml, `technical_context:`, como campo
// aditivo y opcional (D-05, REQ-24.19, RF-CTX-03), más el carril efectivo `workflow` (RF-CLI-08), que se proyecta
// siempre. Es un decorador que actúa fuera de baseStatus, de modo que la
// firma que usa status_v2_clean_break_test no cambia.
//
// Un bloque inválido no se proyecta, ni parcial ni por defecto (REQ-24.18), y sin
// declaración la clave no existe en el JSON: un proyecto sin axiom.yaml, o
// con uno que no declara los bloques, produce el mismo status que antes.
//
// Un aviso es informativo: nunca modifica la ruta recomendada ni las
// dependencias. Si el status ya lleva instrucciones de fase, se vuelven a
// generar para que reflejen lo añadido.
func decorateWorkspaceDeclarations(status *Status, location workspace.Location) {
	status.TechnicalContext = projectTechnicalContext(location)
	status.Workflow = projectWorkflow(location)

	changed := len(location.Notes) > 0
	status.Notes = append(status.Notes, location.Notes...)
	if blockArchiveOnDeclarations(status, location) {
		changed = true
	}
	if note, ok := siblingRepositoryPathNote(status, location); ok {
		status.Notes = append(status.Notes, note)
		changed = true
	}
	// Un axiom.yaml sin seguimiento en su repositorio git se avisa (H-22): lo publicado depende de él.
	if location.ConfigPath != "" && location.ConfigErr == nil {
		if tracking, ok := workspace.TrackConfig(location.ConfigPath); ok && tracking.Untracked {
			status.Notes = append(status.Notes, workspace.UntrackedConfigWarning(tracking))
			changed = true
		}
	}
	if note, ok := designGateContextNote(status, location); ok {
		status.Notes = append(status.Notes, note)
		changed = true
	}
	archiveLine := contextPrepareLine(status, location)
	if status.PhaseInstructions == nil || (!changed && archiveLine == "") {
		return
	}
	instructions := renderPhaseInstructions(*status)
	if archiveLine != "" {
		instructions.Archive = append(instructions.Archive, archiveLine)
	}
	status.PhaseInstructions = &instructions
}

// projectTechnicalContext devuelve la proyección del contexto técnico declarado,
// o nil si no hay declaración o no es válida. Un modo no declarado no aparece.
func projectTechnicalContext(location workspace.Location) *TechnicalContextProjection {
	declarations := location.Declarations
	if declarations.TechnicalContextErr != nil || declarations.TechnicalContext == nil {
		return nil
	}
	projectMode := func(mode *workspace.ContextMode) *ContextModeProjection {
		if mode == nil {
			return nil
		}
		projected := &ContextModeProjection{Paths: make([]string, 0, len(mode.Paths))}
		for _, declared := range mode.Paths {
			projected.Paths = append(projected.Paths, absoluteDeclaredPath(location.WorkspaceRoot, declared))
		}
		if strings.TrimSpace(mode.Entry) != "" {
			projected.Entry = absoluteDeclaredPath(location.WorkspaceRoot, mode.Entry)
		}
		return projected
	}
	return &TechnicalContextProjection{
		Maintained: projectMode(declarations.TechnicalContext.Maintained),
		Reference:  projectMode(declarations.TechnicalContext.Reference),
	}
}

// projectWorkflow devuelve el carril efectivo del proyecto (RF-CLI-08). Siempre
// responde, con o sin cambio seleccionado, y falla cerrado hacia preguntar: sin
// axiom.yaml o con uno que no se puede leer proyecta ask. Las reglas se evalúan en
// este orden:
//
//  1. sin axiom.yaml: ask / no_workspace;
//  2. axiom.yaml ilegible, base que no carga o bloque `workflow:` inválido (aunque
//     el bloque fuera válido y la base no), o `sdd.iso: true` contradictorio con
//     `workflow.lane: odd` (RF-ISO-01): ask / invalid;
//  3. bloque con `lane` declarado: el declarado / declared;
//  4. el resto: sdd / default.
//
// Es informativo: no añade notas ni bloqueos y no cambia la ruta recomendada.
func projectWorkflow(location workspace.Location) *WorkflowProjection {
	declarations := location.Declarations
	switch {
	case location.ConfigPath == "":
		return &WorkflowProjection{Lane: string(workspace.WorkflowLaneAsk), Source: "no_workspace"}
	case location.ConfigErr != nil, declarations.ParseErr != nil, declarations.WorkflowErr != nil,
		errors.Is(declarations.SDDErr, workspace.ErrISOWorkflowContradiction):
		return &WorkflowProjection{Lane: string(workspace.WorkflowLaneAsk), Source: "invalid"}
	case declarations.Workflow != nil && declarations.Workflow.Lane != "":
		return &WorkflowProjection{Lane: string(declarations.Workflow.Lane), Source: "declared"}
	}
	return &WorkflowProjection{Lane: string(workspace.DefaultWorkflowLane), Source: "default"}
}

// absoluteDeclaredPath resuelve una ruta declarada, relativa a workspaceRoot y
// con «/» o «\» como separadores, a una ruta absoluta y limpia del sistema.
func absoluteDeclaredPath(workspaceRoot, declared string) string {
	slashed := strings.ReplaceAll(strings.TrimSpace(declared), `\`, "/")
	return filepath.Clean(filepath.Join(workspaceRoot, filepath.FromSlash(slashed)))
}

// contextImpactFile es el delta de contexto de un cambio con contexto técnico
// mantenido (RF-CTX-06). Solo se comprueba su existencia: no se proyecta en el
// status ni altera los localizadores de artefactos (RF-CTX-03).
const contextImpactFile = "context-impact.md"

// blockArchiveOnDeclarations aplica las causas de D-05 a un status con cambio
// seleccionado y no archivado: una declaración inválida, un `baseline:`
// residual o un axiom.yaml ilegible, la ausencia del delta de contexto y un
// almacén sin ficheros con un contexto mantenido. Cada causa bloquea solo el
// archivado (dependencies.archive en blocked) y se informa por dos canales:
//
//   - notes, siempre salvo la del delta de contexto, que solo avisa cuando el
//     delta ya debería existir (contextDeltaNoteDue, H-72);
//   - blockedReasons, solo cuando, sin las causas, la ruta sería archive. El
//     contrato de los consumidores prohíbe apply con blockedReasons no vacío, así
//     que una declaración mal escrita no puede bloquear la planificación ni la
//     implementación (REQ-24.18). Sigue el patrón de archiveDependencyFromGovernance.
//
// Si la ruta era archive, pasa a resolve-blockers, que es lo que
// resolveNextRecommended devuelve con archive bloqueado y todo lo demás hecho.
// Devuelve si añadió alguna causa.
func blockArchiveOnDeclarations(status *Status, location workspace.Location) bool {
	if status.ChangeName == nil || status.Archived != nil {
		return false
	}
	causes, deltaCause := declarationCauses(status, location)
	if len(causes) == 0 {
		return false
	}
	status.Dependencies.Archive = DependencyBlocked
	for _, cause := range causes {
		if cause != deltaCause || contextDeltaNoteDue(status) {
			status.Notes = append(status.Notes, cause)
		}
	}
	if status.NextRecommended == string(PhaseArchive) {
		status.BlockedReasons = append(status.BlockedReasons, causes...)
		status.NextRecommended = "resolve-blockers"
	}
	return true
}

// contextDeltaNoteDue indica si la falta del delta de contexto merece una nota
// (H-72): el delta lo escribe sdd-design (RF-CTX-06), así que antes de que design
// esté hecho no puede existir todavía, y en la parada design ya avisa
// designGateContextNote (RF-GAT-36). La causa bloquea el archivo en todo caso.
func contextDeltaNoteDue(status *Status) bool {
	if status.Artifacts["design"] != ArtifactDone {
		return false
	}
	gate, open := firstOpenGate(status.Governance)
	return !open || gate.Key != kickoff.GateDesign
}

// declarationCauses devuelve, con los textos de cara al usuario, las causas que
// impiden archivar y, aparte, cuál de ellas es la del delta de contexto ("" si no
// la hay). Sin axiom.yaml, o con uno que no declara los bloques nuevos, no hay
// ninguna: un proyecto solo de openspec/ nunca se bloquea por esta vía (R1).
func declarationCauses(status *Status, location workspace.Location) (causes []string, deltaCause string) {
	declarations := location.Declarations

	if invalid := invalidDeclarationErrors(declarations); len(invalid) > 0 {
		causes = append(causes, fmt.Sprintf(
			"La declaración de axiom.yaml no es válida: %s. Ejecuta `axiom workspace validate --path %s` y corrígela antes de archivar.",
			strings.Join(invalid, "; "), pathquote.Quote(location.Master)))
	}

	maintained := status.TechnicalContext != nil && status.TechnicalContext.Maintained != nil
	if !maintained {
		return causes, ""
	}
	store := effectiveArtifactStore(status, location)
	switch store {
	case ArtifactStoreOpenSpec, ArtifactStoreHybrid:
		if maintained && status.ChangeRoot != nil {
			if delta, missing := contextDeltaMissing(*status.ChangeRoot); missing {
				deltaCause = fmt.Sprintf(
					"Falta el delta de contexto %s: registra las entradas del impacto o «Sin impacto: <motivo>».",
					pathquote.Quote(delta))
				causes = append(causes, deltaCause)
			}
		}
	case ArtifactStoreEngram, ArtifactStoreNone:
		causes = append(causes, fmt.Sprintf(
			"El contexto técnico mantenido (`technical_context.maintained`) exige un almacén de ficheros y el almacén es `%s`: declara `artifact_store: openspec` o `hybrid` en `openspec/config.yaml`, o retira la declaración.",
			store))
	}
	return causes, deltaCause
}

// effectiveArtifactStore es el almacén de REQ-24.62: el que declara
// openspec/config.yaml y, solo si no declara ninguno, el que resolvió el status.
// El declarado prevalece porque el resolutor informa openspec para un none
// declarado cuando el cambio está en disco.
func effectiveArtifactStore(status *Status, location workspace.Location) ArtifactStore {
	root := location.WorkspaceRoot
	if root == "" {
		root = status.ActionContext.WorkspaceRoot
	}
	if declared, ok := workspace.DeclaredArtifactStore(root); ok {
		return ArtifactStore(declared)
	}
	return status.ArtifactStore
}

// invalidDeclarationErrors reúne, en líneas sueltas, las causas por las que las
// declaraciones no son válidas: un axiom.yaml ilegible, un bloque `baseline:` retirado
// o un bloque que no supera la validación. Con axiom.yaml ausente o sin bloques nuevos, es vacío.
func invalidDeclarationErrors(declarations workspace.Declarations) []string {
	var lines []string
	// La baseline retirada es un puntero: se añade aparte para que un nil tipado no
	// se convierta en un error no nulo (RF-TOP-12).
	candidates := []error{declarations.ParseErr}
	if declarations.BaselineRetiredErr != nil {
		candidates = append(candidates, declarations.BaselineRetiredErr)
	}
	for _, err := range append(candidates, declarations.TechnicalContextErr) {
		if err != nil {
			lines = append(lines, errorLines(err)...)
		}
	}
	return lines
}

// errorLines aplana un error, incluidos los acumulados con errors.Join, en una
// lista de mensajes de una sola línea cada uno.
func errorLines(err error) []string {
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		var lines []string
		for _, inner := range joined.Unwrap() {
			lines = append(lines, errorLines(inner)...)
		}
		return lines
	}
	return strings.Split(strings.TrimSpace(err.Error()), "\n")
}

// contextPrepareLine es la línea que gana phaseInstructions.archive cuando el
// cambio seleccionado tiene contexto técnico mantenido: nombra el verbo que
// prepara la integración del contexto. Vacía en los demás casos.
func contextPrepareLine(status *Status, location workspace.Location) string {
	if status.ChangeName == nil || status.Archived != nil {
		return ""
	}
	if status.TechnicalContext == nil || status.TechnicalContext.Maintained == nil {
		return ""
	}
	root := location.WorkspaceRoot
	if root == "" {
		root = status.ActionContext.WorkspaceRoot
	}
	return fmt.Sprintf(
		"Con contexto técnico mantenido, prepara la integración antes de archivar: `axiom archive context prepare --cwd %s --change %s`.",
		pathquote.Quote(root), *status.ChangeName)
}

// backtickedPath recoge los fragmentos entre comillas invertidas de tasks.md.
var backtickedPath = regexp.MustCompile("`([^`\\n]+)`")

// siblingRepositoryPathNote avisa (R30) de que tasks.md cita, entre comillas
// invertidas, rutas relativas cuyo primer segmento es el nombre de un repositorio
// de código hermano de workspaceRoot y que no existen bajo workspaceRoot: en
// multirepo los repositorios de código se nombran como `../<repo>/...` o con ruta
// absoluta. Es solo informativo y de solo lectura.
func siblingRepositoryPathNote(status *Status, location workspace.Location) (string, bool) {
	if status.ChangeName == nil || status.Archived != nil || location.Config == nil {
		return "", false
	}
	siblings := siblingRepositoryNames(location)
	if len(siblings) == 0 {
		return "", false
	}
	// Per-role changes keep one plan per role file, so the note reads them all.
	var tasksTexts []string
	for _, path := range status.ArtifactPaths.Tasks {
		tasksTexts = append(tasksTexts, readText(path))
	}
	tasks := strings.Join(tasksTexts, "\n")
	if tasks == "" {
		return "", false
	}

	var offending []string
	seen := map[string]bool{}
	for _, match := range backtickedPath.FindAllStringSubmatch(tasks, -1) {
		cited := strings.TrimSpace(match[1])
		slashed := strings.ReplaceAll(cited, `\`, "/")
		if !strings.Contains(slashed, "/") || strings.HasPrefix(slashed, "/") || strings.HasPrefix(slashed, ".") ||
			strings.HasPrefix(slashed, "~") || filepath.IsAbs(cited) || seen[cited] {
			continue
		}
		first := strings.SplitN(slashed, "/", 2)[0]
		if !siblings[first] {
			continue
		}
		if _, err := os.Stat(filepath.Join(location.WorkspaceRoot, filepath.FromSlash(slashed))); err == nil {
			continue
		}
		seen[cited] = true
		offending = append(offending, cited)
	}
	if len(offending) == 0 {
		return "", false
	}
	examples := offending
	if len(examples) > 3 {
		examples = examples[:3]
	}
	return fmt.Sprintf(
		"tasks.md cita %d ruta(s) relativa(s) que no existen bajo %s pero cuyo primer segmento es un repositorio de código hermano (%s). En multirepo los repositorios de código se nombran como `../<repo>/...` o con ruta absoluta.",
		len(offending), pathquote.Quote(location.WorkspaceRoot), "`"+strings.Join(examples, "`, `")+"`"), true
}

// siblingRepositoryNames devuelve los nombres de directorio de los repositorios
// de rol que son hermanos de workspaceRoot (comparten su directorio padre).
func siblingRepositoryNames(location workspace.Location) map[string]bool {
	siblings := map[string]bool{}
	parent := filepath.Dir(location.WorkspaceRoot)
	for _, role := range location.Config.Roles {
		for _, repository := range role.Repositories {
			declared := filepath.FromSlash(strings.ReplaceAll(strings.TrimSpace(repository.Path), `\`, "/"))
			if declared == "" {
				continue
			}
			path := declared
			if !filepath.IsAbs(path) {
				path = filepath.Join(location.Master, path)
			}
			path = filepath.Clean(path)
			if path == filepath.Clean(location.WorkspaceRoot) {
				continue
			}
			if filepath.Dir(path) == parent || pathidentity.SameDirectory(filepath.Dir(path), parent) {
				siblings[filepath.Base(path)] = true
			}
		}
	}
	return siblings
}
