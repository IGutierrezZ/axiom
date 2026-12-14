package dashboard

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// checkpointedRolesEnv monta el cambio `c` sellado con paradas y los roles core y web, con design y
// las tareas de los dos roles completas, sin ningún verify-report por rol, y aprueba la compuerta
// `role-apply` de los roles dados. El status no se puede leer: el listado usa la inferencia por
// ficheros.
func checkpointedRolesEnv(t *testing.T, approved ...string) *Service {
	t.Helper()
	return checkpointedRolePoliciesEnv(t, multirole.PolicyBlocking, approved...)
}

func checkpointedRolePoliciesEnv(t *testing.T, webPolicy multirole.GatePolicy, approved ...string) *Service {
	t.Helper()
	svc, _, root := newNextEnv(t, sddgate.GateStop{}, errors.New("status ilegible"))
	changeDir := filepath.Join(root, "openspec", "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "design.md"), "# design\n")
	var roles []kickoff.KickoffRole
	for _, role := range []string{"core", "web"} {
		workspacetest.WriteFile(t, filepath.Join(changeDir, "tasks."+role+".md"), "- [x] 1.1 hecho\n")
		policy := multirole.PolicyBlocking
		if role == "web" {
			policy = webPolicy
		}
		roles = append(roles, kickoff.KickoffRole{Role: role, GatePolicy: policy, TasksFile: "tasks." + role + ".md", VerifyFile: "verify-report." + role + ".md"})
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

func TestRoleEndpointsProjectMarkedDeferredTaskState(t *testing.T) {
	for _, tc := range []struct {
		name     string
		decision kickoff.GateDecision
		evidence kickoff.EvidenceKind
		want     string
	}{
		{"sin decisión", "", "", "pending"},
		{"despliegue rechazado", kickoff.DecisionRejected, kickoff.EvidenceDeployment, "pending"},
		{"PR fusionada", kickoff.DecisionApproved, kickoff.EvidencePRMerged, "pending"},
		{"despliegue aprobado", kickoff.DecisionApproved, kickoff.EvidenceDeployment, "closed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := checkpointedRolePoliciesEnv(t, multirole.PolicyDeferred, "core")
			path, _, err := svc.FindIncrementPath("c")
			if err != nil {
				t.Fatal(err)
			}
			workspacetest.WriteFile(t, filepath.Join(path, "tasks.web.md"), "- [ ] 1.1 Trabajo por migrar\n- [ ] 1.2 Humo [diferida: tras el despliegue]\n")
			workspacetest.WriteFile(t, filepath.Join(path, "verify-report.core.md"), "**Estado:** limpio\n")
			if tc.decision != "" {
				if err := kickoff.AppendGate(path, kickoff.GateRecord{Gate: kickoff.GateIntegration, Decision: tc.decision,
					EvidenceKind: tc.evidence, EvidenceRef: "preproducción", Reason: tc.name, Actor: "prueba"}); err != nil {
					t.Fatal(err)
				}
			}
			router := NewServer(svc).Router()
			for _, endpoint := range []string{"/api/roles?change=c", "/api/increments/c"} {
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, endpoint, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("%s = %d: %s", endpoint, rec.Code, rec.Body.String())
				}
				var response struct {
					BarrierDTO
					Detail *BarrierDTO `json:"barrier_report"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
					t.Fatalf("%s: %v", endpoint, err)
				}
				report := &response.BarrierDTO
				if response.Detail != nil {
					report = response.Detail
				}
				if !report.Satisfied || len(report.DeferredTasks) != 2 {
					t.Fatalf("%s: barrera o tareas diferidas incorrectas: %+v", endpoint, report)
				}
				pending, marked := report.DeferredTasks[0], report.DeferredTasks[1]
				if !strings.Contains(pending.TaskText, "Trabajo por migrar") || pending.State != "" || pending.Reason != "" {
					t.Errorf("%s: pendiente migrable alterada: %+v", endpoint, pending)
				}
				if marked.State != tc.want || marked.Role != "web" || marked.Reason != "tras el despliegue" || marked.ChangeDirRef != "tasks.web.md:2" {
					t.Errorf("%s: diferida = %+v, se esperaba estado %q", endpoint, marked, tc.want)
				}
			}
		})
	}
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

// H-197: la barrera del panel (`GET /api/roles` y el `barrier_report` del detalle) evalúa el elenco
// sellado en kickoff.yaml, como `axiom role barrier`, y no los roles que deduciría design.md (que
// aquí no declara ninguno: antes salía un único rol de compatibilidad).
func TestRoleBarrierUsesTheSealedRoster(t *testing.T) {
	svc := checkpointedRolesEnv(t, "core", "web")
	path, _, err := svc.FindIncrementPath("c")
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"core", "web"} {
		workspacetest.WriteFile(t, filepath.Join(path, "verify-report."+role+".md"), "# Verificación\n\n**Estado:** limpio\n")
	}

	report, err := svc.GetRoleStatus("c")
	if err != nil {
		t.Fatalf("GetRoleStatus: %v", err)
	}
	var roles []string
	for _, r := range report.Roles {
		roles = append(roles, r.Assignment.Role)
	}
	if strings.Join(roles, ",") != "core,web" || !report.Satisfied {
		t.Errorf("GET /api/roles debe evaluar el elenco sellado core,web con la barrera satisfecha: roles %v, satisfied %v, blockers %v", roles, report.Satisfied, report.Blockers)
	}

	detail, err := svc.GetIncrementDetail("c")
	if err != nil {
		t.Fatalf("GetIncrementDetail: %v", err)
	}
	if detail.BarrierReport == nil {
		t.Fatal("el detalle debe llevar barrier_report")
	}
	roles = nil
	for _, r := range detail.BarrierReport.Roles {
		roles = append(roles, r.Role)
	}
	if strings.Join(roles, ",") != "core,web" || !detail.BarrierReport.Satisfied {
		t.Errorf("el barrier_report del detalle debe coincidir con GET /api/roles: roles %v, satisfied %v, blockers %v", roles, detail.BarrierReport.Satisfied, detail.BarrierReport.Blockers)
	}
}

// H-206: con la barrera superada, la tarea con marcador [diferida: …] sale en las diferidas de
// GET /api/roles y del detalle, con su rol, su motivo y su línea, y cuenta como diferida en el avance
// del rol (no como pendiente), como en `axiom sdd status`; antes la lista salía vacía.
func TestRoleBarrierListsMarkedDeferredTasks(t *testing.T) {
	svc := checkpointedRolesEnv(t, "core", "web")
	path, _, err := svc.FindIncrementPath("c")
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, filepath.Join(path, "tasks.web.md"), "- [x] 1.1 hecho\n- [ ] 1.2 humo en preproducción [diferida: tras el despliegue]\n")
	for _, role := range []string{"core", "web"} {
		workspacetest.WriteFile(t, filepath.Join(path, "verify-report."+role+".md"), "# Verificación\n\n**Estado:** limpio\n")
	}

	report, err := svc.GetRoleStatus("c")
	if err != nil {
		t.Fatalf("GetRoleStatus: %v", err)
	}
	if !report.Satisfied || len(report.DeferredTasks) != 1 {
		t.Fatalf("barrera satisfecha con una diferida: satisfied %v, blockers %v, diferidas %+v", report.Satisfied, report.Blockers, report.DeferredTasks)
	}
	if task := report.DeferredTasks[0]; task.Change != "c" || task.Role != "web" || task.Reason != "tras el despliegue" ||
		task.ChangeDirRef != "tasks.web.md:2" || !strings.Contains(task.TaskText, "humo en preproducción") {
		t.Errorf("diferida = %+v", task)
	}

	detail, err := svc.GetIncrementDetail("c")
	if err != nil || detail.BarrierReport == nil {
		t.Fatalf("detalle: %v", err)
	}
	if deferred := detail.BarrierReport.DeferredTasks; len(deferred) != 1 || deferred[0].Reason != "tras el despliegue" {
		t.Errorf("deferred_tasks del detalle = %+v", deferred)
	}
	for _, role := range detail.BarrierReport.Roles {
		if role.Role == "web" && (role.Tasks.Total != 2 || role.Tasks.Pending != 0 || role.Tasks.Deferred != 1 || !role.Compliant) {
			t.Errorf("avance de web = %+v (compliant %v)", role.Tasks, role.Compliant)
		}
	}
}

// taskFileRole: el rol sale del nombre del plan; tasks.md solo es de un rol si el elenco es único.
func TestTaskFileRole(t *testing.T) {
	single := []multirole.RoleAssignment{{Role: "fullstack"}}
	pair := []multirole.RoleAssignment{{Role: "core"}, {Role: "web"}}
	for _, c := range []struct {
		name  string
		roles []multirole.RoleAssignment
		want  string
	}{
		{"tasks.web.md", pair, "web"},
		{"tasks.md", single, "fullstack"},
		{"tasks.md", pair, ""},
	} {
		if got := taskFileRole(c.name, c.roles); got != c.want {
			t.Errorf("taskFileRole(%q, %d roles) = %q, quiero %q", c.name, len(c.roles), got, c.want)
		}
	}
}
