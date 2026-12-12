package dashboard

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// newNextEnv monta un embebido con el cambio activo `c` con spec y sin design (los ficheros dicen
// «Listo para design») y la pasarela doble con la parada dada.
func newNextEnv(t *testing.T, stop sddgate.GateStop, stopErr error) (*Service, *fakeGatesGateway, string) {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	changeDir := filepath.Join(ws.Home, "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "proposal.md"), "# c\n")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "spec.md"), "# spec\n")
	svc := NewServiceWithHub(ws.Master, nil)
	gw := &fakeGatesGateway{stop: stop, stopErr: stopErr}
	svc.SetGatesGateway(gw)
	return svc, gw, ws.Master
}

func incrementNamed(t *testing.T, svc *Service, name string) IncrementSummaryDTO {
	t.Helper()
	list, _, err := svc.GetIncrements()
	if err != nil {
		t.Fatal(err)
	}
	for _, inc := range list {
		if inc.Name == name {
			return inc
		}
	}
	t.Fatalf("el listado no tiene el cambio %q: %+v", name, list)
	return IncrementSummaryDTO{}
}

// H-29 (prov:WEB:2): con la compuerta spec pendiente, el panel no dice «Listo para design».
func TestIncrementsFollowNextRecommendedAwaitingAGate(t *testing.T) {
	svc, gw, root := newNextEnv(t, gateStopFor("", "spec"), nil)

	inc := incrementNamed(t, svc, "c")

	if inc.ReadyForDesign || inc.PendingSpec || inc.ReadyForGlobalVerify || inc.ReadyForArchive {
		t.Errorf("con await-gate ninguna bandera propone avanzar: %+v", inc)
	}
	if inc.NextRecommended != "await-gate" || inc.PendingGate != "spec" {
		t.Errorf("nextRecommended %q, pendingGate %q; se esperaba await-gate y spec", inc.NextRecommended, inc.PendingGate)
	}
	if stop, _, _ := gw.counts(); stop != 1 || !samePath(gw.stopCWD, root) {
		t.Errorf("la parada se pide una vez desde la raíz del cambio: %d llamadas, cwd %q (raíz %q)", stop, gw.stopCWD, root)
	}
}

// H-147: con una compuerta pendiente, lo que espera es una decisión: el cambio no figura como
// esperando a roles ni sale en el filtro por rol, aunque los ficheros digan que hay roles pendientes.
func TestIncrementsAwaitingAGateAreNotWaitingForRoles(t *testing.T) {
	svc, _, root := newNextEnv(t, gateStopFor("", "role-apply:web"), nil)
	changeDir := filepath.Join(root, "openspec", "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "design.md"), "# design\n")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "tasks.core.md"), "- [ ] 1.1 núcleo\n")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "tasks.web.md"), "- [ ] 1.1 web\n")

	inc := incrementNamed(t, svc, "c")

	if inc.WaitingRoles || len(inc.PendingRoles) != 0 {
		t.Errorf("con await-gate no hay roles en espera: waiting_roles %v, pending_roles %v", inc.WaitingRoles, inc.PendingRoles)
	}
	if inc.NextRecommended != "await-gate" || inc.PendingGate != "role-apply:web" {
		t.Errorf("nextRecommended %q, pendingGate %q; se esperaba await-gate y role-apply:web", inc.NextRecommended, inc.PendingGate)
	}
}

func TestIncrementsReadyForDesignRequiresTheStatusToSayDesign(t *testing.T) {
	for next, want := range map[string]bool{"design": true, "spec": false} {
		svc, _, _ := newNextEnv(t, sddgate.GateStop{Change: "c", NextRecommended: next}, nil)
		if inc := incrementNamed(t, svc, "c"); inc.ReadyForDesign != want || inc.NextRecommended != next || inc.PendingGate != "" {
			t.Errorf("nextRecommended %q: ready_for_design = %v, se esperaba %v (%+v)", next, inc.ReadyForDesign, want, inc)
		}
	}
}

// Sin status legible se conserva la inferencia por ficheros.
func TestIncrementsKeepFileInferenceWhenTheStatusFails(t *testing.T) {
	svc, _, _ := newNextEnv(t, sddgate.GateStop{}, errors.New("status ilegible"))
	if inc := incrementNamed(t, svc, "c"); !inc.ReadyForDesign || inc.NextRecommended != "" {
		t.Errorf("sin status, ready_for_design por ficheros y sin nextRecommended: %+v", inc)
	}
}

// newAppliedEnv es newNextEnv con design y tasks completas y sin verify-report.md: por ficheros, el
// cambio está listo para la verificación global.
func newAppliedEnv(t *testing.T, stop sddgate.GateStop) *Service {
	t.Helper()
	svc, _, root := newNextEnv(t, stop, nil)
	changeDir := filepath.Join(root, "openspec", "changes", "c")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "design.md"), "# design\n")
	workspacetest.WriteFile(t, filepath.Join(changeDir, "tasks.md"), "- [x] 1.1 hecho\n")
	return svc
}

// H-178: la verificación global y el archivo son los que recomienda el status. Tras la última
// compuerta (`archive`) el cambio está listo para archivar aunque no tenga verify-report.md; el
// verify global solo se propone cuando el status lo pide (ISO).
func TestIncrementsReadyForArchiveAndGlobalVerifyFollowTheStatus(t *testing.T) {
	for _, tt := range []struct {
		next                 string
		wantVerify, wantArch bool
	}{
		{next: "archive", wantArch: true},
		{next: "verify", wantVerify: true},
		{next: "apply"},
	} {
		svc := newAppliedEnv(t, sddgate.GateStop{Change: "c", NextRecommended: tt.next})
		inc := incrementNamed(t, svc, "c")
		if inc.ReadyForGlobalVerify != tt.wantVerify || inc.ReadyForArchive != tt.wantArch || inc.NextRecommended != tt.next {
			t.Errorf("nextRecommended %q: ready_for_global_verify %v (se esperaba %v), ready_for_archive %v (se esperaba %v)", tt.next, inc.ReadyForGlobalVerify, tt.wantVerify, inc.ReadyForArchive, tt.wantArch)
		}
	}
}

// H-178: el detalle proyecta el nextRecommended como el listado, para que la cabecera muestre la
// compuerta pendiente y no proponga la verificación global que inferían los ficheros.
func TestIncrementDetailFollowsNextRecommended(t *testing.T) {
	svc := newAppliedEnv(t, gateStopFor("", "integration"))

	detail, err := svc.GetIncrementDetail("c")
	if err != nil {
		t.Fatal(err)
	}
	s := detail.Summary
	if s.NextRecommended != "await-gate" || s.PendingGate != "integration" || s.ReadyForGlobalVerify || s.ReadyForArchive {
		t.Errorf("el detalle sigue el status: nextRecommended %q, pendingGate %q, ready_for_global_verify %v, ready_for_archive %v", s.NextRecommended, s.PendingGate, s.ReadyForGlobalVerify, s.ReadyForArchive)
	}
}

func samePath(a, b string) bool {
	ea, _ := filepath.EvalSymlinks(a)
	eb, _ := filepath.EvalSymlinks(b)
	return strings.EqualFold(filepath.Clean(ea), filepath.Clean(eb))
}

// La bandera de la compuerta pendiente manda sobre las demás en Inicio y en la lista.
func TestStatusFlagShowsThePendingGate(t *testing.T) {
	t.Parallel()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node no está disponible: se omite la prueba de ejecución de statusFlag")
	}
	dir := t.TempDir()
	for _, name := range []string{"api", "icons", "increment", "state", "overview"} {
		src := readAsset(t, "js/core/"+name+".js")
		src = regexp.MustCompile(`from '\./([a-z]+)\.js'`).ReplaceAllString(src, "from './$1.mjs'")
		if err := os.WriteFile(filepath.Join(dir, name+".mjs"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	script := `import { statusFlag, attentionItems } from './increment.mjs';
const gate = { name: 'g', type: 'active', phase: 'spec', nextRecommended: 'await-gate', pendingGate: 'spec', waiting_roles: true };
const design = { name: 'd', type: 'active', phase: 'design', ready_for_design: true };
console.log(JSON.stringify({ flag: statusFlag(gate), order: attentionItems([design, gate]).map(i => i.inc.name) }));
`
	if err := os.WriteFile(filepath.Join(dir, "run.mjs"), []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(node, "run.mjs")
	cmd.Dir = dir
	raw, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node falló: %v\n%s", err, raw)
	}
	var res struct {
		Flag  struct{ ID, Label string } `json:"flag"`
		Order []string                   `json:"order"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("salida de node: %v\n%s", err, raw)
	}
	if res.Flag.ID != "gate" || res.Flag.Label != "Compuerta spec pendiente" {
		t.Errorf("bandera = %+v, se esperaba la compuerta spec pendiente", res.Flag)
	}
	if strings.Join(res.Order, ",") != "g,d" {
		t.Errorf("orden de atención = %v, la compuerta va antes que design", res.Order)
	}
}
