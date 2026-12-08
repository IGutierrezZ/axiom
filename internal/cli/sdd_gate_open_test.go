package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// prov:GAT:1 (H-44): aprobar role-apply con tareas pendientes se rechaza sin escribir, con el mismo
// criterio que `axiom sdd status`; un rechazo sigue admitido y, terminadas las tareas, se aprueba.
func TestRecordGateRefusesRoleApplyWithPendingTasks(t *testing.T) {
	root, changeRoot := newGovernanceWorkspace(t, "inc-99-example")
	sealForGateTest(t, root, "inc-99-example")
	tasksPath := filepath.Join(changeRoot, "tasks.md")
	writeCLIFixture(t, tasksPath, "# Tareas\n\n- [x] 1.1 Hecha\n- [ ] 1.2 Pendiente\n- [ ] 1.3 Pendiente\n")
	approve := sddgate.GateRecordInput{
		CWD: root, Change: "inc-99-example", Gate: kickoff.RoleApplyGate("fullstack"),
		Decision: kickoff.DecisionApproved, Actor: "maintainer",
	}

	_, err := RecordGate(context.Background(), approve)
	coded := wantGateCode(t, err, sddgate.GateCodeNotOpen)
	for _, want := range []string{"role-apply:fullstack", "2 tareas pendientes", tasksPath, "axiom sdd status"} {
		if !strings.Contains(coded.Error(), want) {
			t.Errorf("el mensaje no nombra %q:\n%s", want, coded.Error())
		}
	}
	if _, statErr := os.Stat(filepath.Join(changeRoot, "gates.yaml")); !os.IsNotExist(statErr) {
		t.Fatalf("la negativa no debe escribir gates.yaml (stat = %v)", statErr)
	}

	reject := approve
	reject.Decision, reject.Reason = kickoff.DecisionRejected, "faltan pruebas"
	if _, err := RecordGate(context.Background(), reject); err != nil {
		t.Fatalf("un rechazo con tareas pendientes sigue admitido: %v", err)
	}

	writeCLIFixture(t, tasksPath, "# Tareas\n\n- [x] 1.1 Hecha\n- [x] 1.2 Hecha\n- [x] 1.3 Hecha\n")
	if _, err := RecordGate(context.Background(), approve); err != nil {
		t.Fatalf("con las tareas terminadas la compuerta está abierta: %v", err)
	}
	if records := ledgerRecords(t, changeRoot); len(records) != 2 || records[1].Decision != kickoff.DecisionApproved {
		t.Fatalf("registros = %+v, se esperaban el rechazo y la aprobación", records)
	}
}

// prov:GAT:1: la CLI devuelve la misma negativa que el núcleo.
func TestRunSDDGateRecordRefusesAClosedGate(t *testing.T) {
	root, changeRoot := newGovernanceWorkspace(t, "inc-99-example")
	sealForGateTest(t, root, "inc-99-example")
	writeCLIFixture(t, filepath.Join(changeRoot, "tasks.md"), "- [ ] 1.1 Pendiente\n")

	var out strings.Builder
	err := RunSDDGate([]string{"record", "--cwd", root, "--change", "inc-99-example", "--gate", "role-apply:fullstack", "--decision", "approved", "--actor", "maintainer"}, &out)
	wantGateCode(t, err, sddgate.GateCodeNotOpen)
	if _, statErr := os.Stat(filepath.Join(changeRoot, "gates.yaml")); !os.IsNotExist(statErr) {
		t.Fatalf("la negativa no debe escribir gates.yaml (stat = %v)", statErr)
	}
}

// openGatesForTest escribe el artefacto mínimo que abre cada compuerta dada, con el criterio de
// `axiom sdd status` (prov:GAT:1): spec.md, design.md, los ficheros de tareas del roster con todo
// marcado y verify-report.md. Lo usan las pruebas que aprueban una compuerta sin producir antes
// su artefacto; un role-apply y tasks requieren el kickoff ya sellado.
func openGatesForTest(t *testing.T, changeRoot string, gates ...kickoff.GateKey) {
	t.Helper()
	sealed, err := kickoff.Load(changeRoot)
	if err != nil {
		t.Fatalf("kickoff.Load: %v", err)
	}
	var roles []kickoff.KickoffRole
	if sealed != nil {
		roles = sealed.Config.Roles
	}
	done := "# Tareas\n\n- [x] 1.1 Hecha\n"
	for _, gate := range gates {
		switch gate {
		case kickoff.GateSpec:
			writeCLIFixture(t, filepath.Join(changeRoot, "spec.md"), "# Spec\n\nRequisito de prueba.\n")
		case kickoff.GateDesign:
			writeCLIFixture(t, filepath.Join(changeRoot, "design.md"), "# Diseño\n\nDecisión de prueba.\n")
		case kickoff.GateTasks:
			for _, path := range sddstatus.TasksGateArtifactPaths(changeRoot, roles) {
				writeCLIFixture(t, path, done)
			}
		case kickoff.GateIntegration:
			writeCLIFixture(t, filepath.Join(changeRoot, "verify-report.md"), "# Verify\n\n**Estado:** limpio\n")
		default:
			for _, role := range roles {
				if kickoff.RoleApplyGate(role.Role) == gate {
					writeCLIFixture(t, filepath.Join(changeRoot, role.TasksFile), done)
				}
			}
		}
	}
}
