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

// RF-GAT-35 (H-44): aprobar role-apply con tareas pendientes se rechaza sin escribir, con el mismo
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
	// H-203: el motivo nombra el fichero de tareas relativo a la carpeta maestra, no su ruta absoluta.
	for _, want := range []string{"role-apply:fullstack", "2 tareas pendientes", `"openspec/changes/inc-99-example/tasks.md"`, "axiom sdd status"} {
		if !strings.Contains(coded.Error(), want) {
			t.Errorf("el mensaje no nombra %q:\n%s", want, coded.Error())
		}
	}
	if strings.Contains(coded.Error(), tasksPath) {
		t.Errorf("el mensaje cita la ruta absoluta %q:\n%s", tasksPath, coded.Error())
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

// RF-GAT-35: la CLI devuelve la misma negativa que el núcleo.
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
// `axiom sdd status` (RF-GAT-35): spec.md, design.md, los ficheros de tareas del roster con todo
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

// sealRoleDoneForGateTest sella un cambio checkpointed de un solo rol fullstack (ISO si iso), con
// sus tareas terminadas y su role-apply aprobado.
func sealRoleDoneForGateTest(t *testing.T, iso bool) (root, changeRoot string) {
	t.Helper()
	root, changeRoot = newGovernanceWorkspace(t, "inc-99-example")
	sealed := kickoff.Kickoff{
		Schema: kickoff.KickoffSchemaV1, Change: "inc-99-example", SealedBy: "test",
		Config: kickoff.FlowConfig{
			FlowMode: kickoff.FlowSDD, ExecutionStyle: kickoff.ExecutionCheckpointed, ExecutionStyleSource: "explicit",
			HandoffPolicy: kickoff.HandoffNone,
			Roles:         []kickoff.KickoffRole{{Role: "fullstack", GatePolicy: "blocking", TasksFile: "tasks.md", VerifyFile: "verify-report.md"}},
		},
		Lifecycle: kickoff.Lifecycle{DeploymentTarget: "local", PostArchivePolicy: "bug_only"},
	}
	if iso {
		sealed.SDD = &kickoff.SDDSnapshot{ISO: true}
	}
	if _, ok, err := kickoff.Seal(changeRoot, sealed); err != nil || !ok {
		t.Fatalf("kickoff.Seal: ok=%v err=%v", ok, err)
	}
	openGatesForTest(t, changeRoot, kickoff.RoleApplyGate("fullstack"))
	if err := kickoff.AppendGate(changeRoot, kickoff.GateRecord{Gate: kickoff.RoleApplyGate("fullstack"), Decision: kickoff.DecisionApproved, Actor: "maintainer"}); err != nil {
		t.Fatal(err)
	}
	return root, changeRoot
}

// RF-GAT-35 (H-54): sin verify-report.md, integration se aprueba en un cambio no ISO con su rol
// aprobado y se niega, nombrando el verify, en un cambio ISO.
func TestRecordGateIntegrationWithoutVerify(t *testing.T) {
	integration := func(root string) sddgate.GateRecordInput {
		return sddgate.GateRecordInput{
			CWD: root, Change: "inc-99-example", Gate: kickoff.GateIntegration, Decision: kickoff.DecisionApproved,
			Reason: "validado en preproducción", EvidenceKind: kickoff.EvidenceAttestation, Evidence: "validado a mano", Actor: "maintainer",
		}
	}
	t.Run("no ISO: se registra", func(t *testing.T) {
		root, changeRoot := sealRoleDoneForGateTest(t, false)
		if _, err := RecordGate(context.Background(), integration(root)); err != nil {
			t.Fatalf("integration sin verify en un cambio no ISO: %v", err)
		}
		if records := ledgerRecords(t, changeRoot); len(records) != 2 || records[1].Gate != kickoff.GateIntegration {
			t.Fatalf("registros = %+v", records)
		}
	})
	t.Run("ISO: se niega nombrando el verify", func(t *testing.T) {
		root, changeRoot := sealRoleDoneForGateTest(t, true)
		_, err := RecordGate(context.Background(), integration(root))
		coded := wantGateCode(t, err, sddgate.GateCodeNotOpen)
		if !strings.Contains(coded.Error(), `"openspec/changes/inc-99-example/verify-report.md"`) || !strings.Contains(coded.Error(), "cambio ISO") {
			t.Fatalf("el mensaje debe nombrar el verify, relativo a la carpeta maestra (H-203), y el cambio ISO:\n%s", coded.Error())
		}
		if strings.Contains(coded.Error(), filepath.Join(changeRoot, "verify-report.md")) {
			t.Fatalf("el mensaje cita la ruta absoluta del verify:\n%s", coded.Error())
		}
		if records := ledgerRecords(t, changeRoot); len(records) != 1 {
			t.Fatalf("la negativa no escribe: registros = %+v", records)
		}
	})
}

// RF-GAT-36 (H-55): aprobar design con contexto mantenido y sin context-impact.md registra la
// aprobación y avisa del delta ausente; con el delta no avisa.
func TestRecordGateDesignWarnsAboutTheMissingContextDelta(t *testing.T) {
	setup := func(t *testing.T) (string, string) {
		root, changeRoot := newGovernanceWorkspace(t, "inc-99-example")
		writeCLIFixture(t, filepath.Join(root, "axiom.yaml"), "workspace:\n  name: ejemplo\n  topology: monorepo-embedded\n  specs_repository: .\n"+
			"technical_context:\n  maintained:\n    entry: context/TECHNICAL_CONTEXT.md\n    paths: [context/]\n")
		sealForGateTest(t, root, "inc-99-example")
		openGatesForTest(t, changeRoot, kickoff.GateDesign)
		return root, changeRoot
	}
	approve := func(root string) sddgate.GateRecordInput {
		return sddgate.GateRecordInput{CWD: root, Change: "inc-99-example", Gate: kickoff.GateDesign, Decision: kickoff.DecisionApproved, Actor: "maintainer"}
	}
	contextNotices := func(outcome sddgate.GateRecordOutcome) []string {
		var texts []string
		for _, n := range outcome.Notices {
			if n.Source == gateNoticeContextDelta {
				texts = append(texts, n.Text)
			}
		}
		return texts
	}

	t.Run("sin delta: registra y avisa", func(t *testing.T) {
		root, changeRoot := setup(t)
		outcome, err := RecordGate(context.Background(), approve(root))
		if err != nil {
			t.Fatalf("el aviso no impide aprobar: %v", err)
		}
		texts := contextNotices(outcome)
		if len(texts) != 1 || !strings.Contains(texts[0], `"openspec/changes/inc-99-example/context-impact.md"`) || strings.Contains(texts[0], changeRoot) {
			t.Fatalf("avisos del delta = %q, se esperaba uno con la ruta de context-impact.md relativa a la carpeta maestra (H-203)", texts)
		}
		if records := ledgerRecords(t, changeRoot); len(records) != 1 {
			t.Fatalf("la aprobación se registra: %+v", records)
		}
	})
	t.Run("con delta: sin aviso", func(t *testing.T) {
		root, changeRoot := setup(t)
		writeCLIFixture(t, filepath.Join(changeRoot, "context-impact.md"), "Sin impacto: prueba.\n")
		outcome, err := RecordGate(context.Background(), approve(root))
		if err != nil || len(contextNotices(outcome)) != 0 {
			t.Fatalf("err = %v, avisos = %+v", err, outcome.Notices)
		}
	})
}

// H-42/H-45: una tarea diferida no mantiene cerrada role-apply, y el motivo de cierre enseña la
// marca en lugar de invitar a sacar la tarea del plan.
func TestRecordGateOpensRoleApplyWithOnlyDeferredTasksLeft(t *testing.T) {
	root, changeRoot := newGovernanceWorkspace(t, "inc-99-example")
	sealForGateTest(t, root, "inc-99-example")
	tasksPath := filepath.Join(changeRoot, "tasks.md")
	writeCLIFixture(t, tasksPath, "- [x] 1.1 Hecha\n- [ ] 1.2 Pendiente\n- [ ] QA-08 E2E contra pre [diferida: despliegue]\n")
	approve := sddgate.GateRecordInput{
		CWD: root, Change: "inc-99-example", Gate: kickoff.RoleApplyGate("fullstack"),
		Decision: kickoff.DecisionApproved, Actor: "maintainer",
	}

	_, err := RecordGate(context.Background(), approve)
	coded := wantGateCode(t, err, sddgate.GateCodeNotOpen)
	for _, want := range []string{"1 tareas pendientes", "[diferida: <motivo>]"} {
		if !strings.Contains(coded.Error(), want) {
			t.Errorf("el mensaje no nombra %q:\n%s", want, coded.Error())
		}
	}
	if strings.Contains(coded.Error(), "saca de su plan") {
		t.Errorf("el mensaje no debe invitar a sacar la tarea del plan:\n%s", coded.Error())
	}

	writeCLIFixture(t, tasksPath, "- [x] 1.1 Hecha\n- [x] 1.2 Hecha\n- [ ] QA-08 E2E contra pre [diferida: despliegue]\n")
	if _, err := RecordGate(context.Background(), approve); err != nil {
		t.Fatalf("con solo la diferida por hacer la compuerta está abierta: %v", err)
	}
}
