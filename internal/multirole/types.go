package multirole

import "strings"

// RoleFullstack is the reserved role identity the kickoff assigns when a
// change is not subdivided into specialized roles (RF-PRE-02). It is valid
// in every workspace, declared in axiom.yaml or not, because RF-PRE-02
// requires every SDD change to carry at least one informed role and a
// workspace cannot be excluded from that guarantee just because its
// axiom.yaml was never edited to list it (design.md D-07).
const RoleFullstack = "fullstack"

// RoleSpecOnly es la identidad reservada de un cambio que solo modifica la spec (por ejemplo,
// una adopción por áreas en multirepo, H-20): no toca ningún repositorio de código, de modo
// que el plan de ramas y la instantánea del kickoff solo llevan el repositorio de specs. Solo
// se sella sola y en multirepo (kickoff.ApplyTopology).
const RoleSpecOnly = "spec-only"

// IsReservedRole reports whether role names an identity the engine
// recognises on its own, independent of any workspace's declared roles
// (RoleFullstack and RoleSpecOnly). It is the single, shared predicate both
// copies of roleExists (this package's detector.go and
// internal/handoff/validator.go) consult, so the reserved set can never
// silently diverge between the two (design.md D-07).
func IsReservedRole(role string) bool {
	return strings.EqualFold(role, RoleFullstack) || strings.EqualFold(role, RoleSpecOnly)
}

// TouchesEveryRepository dice si el rol toca todos los repositorios declarados sin
// declararlos: solo `fullstack` (RF-BRA-04). `spec-only` es reservado pero no toca ninguno.
func TouchesEveryRepository(role string) bool {
	return strings.EqualFold(role, RoleFullstack)
}

// UsesSharedTaskFiles dice si el rol trabaja con el par sin sufijo tasks.md y
// verify-report.md: los roles reservados, que nunca comparten el cambio con otro rol.
func UsesSharedTaskFiles(role string) bool {
	return role == RoleFullstack || role == RoleSpecOnly
}

// GatePolicy define la política de compuerta y el nivel de exigencia de un rol frente a la barrera de sincronización.
type GatePolicy string

const (
	// PolicyBlocking exige que el rol complete el 100% de tareas y obtenga verificación PASS para autorizar el cierre.
	PolicyBlocking GatePolicy = "blocking"

	// PolicyDeferred permite que el rol continúe de forma asíncrona (ej. E2E); no bloquea la entrega principal y sus tareas pendientes se migran.
	PolicyDeferred GatePolicy = "deferred"

	// PolicyOptional representa tareas accesorias no vinculantes que no condicionan la barrera.
	PolicyOptional GatePolicy = "optional"
)

// GatePolicies devuelve el vocabulario cerrado de `gate_policy` (blocking,
// deferred y optional), en una copia nueva por llamada.
func GatePolicies() []GatePolicy {
	return []GatePolicy{PolicyBlocking, PolicyDeferred, PolicyOptional}
}

// RoleAssignment representa la asignación formal de un rol en un cambio SDD.
type RoleAssignment struct {
	Role         string     `yaml:"role"`
	Name         string     `yaml:"name,omitempty"`
	GatePolicy   GatePolicy `yaml:"gate_policy"`
	Repositories []string   `yaml:"repositories,omitempty"`
	Deliverables []string   `yaml:"deliverables,omitempty"`
}

// RoleTaskProgress almacena el desglose numérico y porcentual de tareas de un rol. Deferred cuenta
// las tareas diferidas (DeferredReason): están en Total y nunca en Pending.
type RoleTaskProgress struct {
	Total     int
	Completed int
	Pending   int
	Deferred  int
	Percent   float64
}

// RoleExecutionStatus consolida el estado del ciclo de vida de un rol en el cambio.
type RoleExecutionStatus struct {
	Assignment RoleAssignment
	TasksFound bool
	Tasks      RoleTaskProgress
	ApplyDone  bool
	VerifyDone bool
	Verdict    string // "pass", "fail", "missing"
	Compliant  bool
}

// DeferredTask representa una tarea no concluida de un rol diferido con su trazabilidad de origen.
// Reason y State solo los lleva una tarea con marcador `[diferida: …]` (H-42/H-45), que sigue en su plan y
// no se migra al acumulativo; el panel la lista junto a las de los roles diferidos (H-206).
type DeferredTask struct {
	Change       string
	Role         string
	TaskText     string
	SpecRef      string
	ChangeDirRef string
	Reason       string
	State        string
}

// BarrierReport consolida la evaluación determinista de la barrera de sincronización en Archive / Staging.
type BarrierReport struct {
	Satisfied     bool
	Change        string
	Roles         []RoleExecutionStatus
	Blockers      []string
	Warnings      []string
	DeferredTasks []DeferredTask
}
