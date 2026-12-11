package dashboard

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// checkpointedRolesEnv monta el cambio `c` sellado con paradas y los roles core y web, con design y
// las tareas de los dos roles completas, sin ningún verify-report por rol, y aprueba la compuerta
// `role-apply` de los roles dados. El status no se puede leer: el listado usa la inferencia por
// ficheros.
func checkpointedRolesEnv(t *testing.T, approved ...string) *Service {
	t.Helper()
	svc, _, root := newNextEnv(t, sddgate.GateStop{}, errors.New("status ilegible"))
	changeDir := filepath.Join(root, "openspec", "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "design.md"), "# design\n")
	var roles []kickoff.KickoffRole
	for _, role := range []string{"core", "web"} {
		workspacetest.WriteFile(t, filepath.Join(changeDir, "tasks."+role+".md"), "- [x] 1.1 hecho\n")
		roles = append(roles, kickoff.KickoffRole{Role: role, GatePolicy: "blocking", TasksFile: "tasks." + role + ".md", VerifyFile: "verify-report." + role + ".md"})
	}
	_, ok, err := kickoff.Seal(changeDir, kickoff.Kickoff{
		Schema:    kickoff.KickoffSchemaV1,
		Change:    "c",
		SealedBy:  "prueba",
		Config:    kickoff.FlowConfig{FlowMode: kickoff.FlowSDD, ExecutionStyle: kickoff.ExecutionCheckpointed, ExecutionStyleSource: "explicit", HandoffPolicy: kickoff.HandoffNone, Roles: roles},
		Lifecycle: kickoff.Lifecycle{DeploymentTarget: "local", PostArchivePolicy: "bug_only"},
	})
	if err != nil || !ok {
		t.Fatalf("sellar el kickoff: %v (publicado: %v)", err, ok)
	}
	for _, role := range approved {
		record := kickoff.GateRecord{Gate: kickoff.RoleApplyGate(role), Decision: kickoff.DecisionApproved, Reason: "conforme", Actor: "prueba"}
		if err := kickoff.AppendGate(changeDir, record); err != nil {
			t.Fatalf("aprobar role-apply:%s: %v", role, err)
		}
	}
	return svc
}

// H-147: con todos los role-apply aprobados, el panel muestra el paso siguiente real (la verificación
// global), aunque no haya verify-report por rol: la revisión por rol es informativa.
func TestApprovedRoleApplyGatesNeedNoRoleVerifyReport(t *testing.T) {
	svc := checkpointedRolesEnv(t, "core", "web")

	inc := incrementNamed(t, svc, "c")

	if inc.WaitingRoles || len(inc.PendingRoles) != 0 {
		t.Errorf("con las dos role-apply aprobadas no hay roles en espera: waiting_roles %v, pending_roles %v", inc.WaitingRoles, inc.PendingRoles)
	}
	if !inc.ReadyForGlobalVerify {
		t.Errorf("con las dos role-apply aprobadas el cambio está listo para la verificación global: %+v", inc)
	}
}

// Un rol sin su role-apply aprobada sigue pendiente aunque sus tareas estén completas.
func TestRoleWithoutApprovedRoleApplyStaysPending(t *testing.T) {
	svc := checkpointedRolesEnv(t, "core")

	inc := incrementNamed(t, svc, "c")

	if !inc.WaitingRoles || strings.Join(inc.PendingRoles, ",") != "web" || inc.ReadyForGlobalVerify {
		t.Errorf("solo web sigue pendiente: waiting_roles %v, pending_roles %v, ready_for_global_verify %v", inc.WaitingRoles, inc.PendingRoles, inc.ReadyForGlobalVerify)
	}
}
