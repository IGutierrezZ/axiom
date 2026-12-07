package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/upgradereport"
)

// stubUpgradeTo sustituye la fase upgrade de `--to` y la sincronización; la fase
// upgrade de la última versión no debe ejecutarse. Devuelve la versión recibida.
func stubUpgradeTo(t *testing.T, report upgradereport.Report, err error) *string {
	t.Helper()
	var got string
	origTo, origReport, origSync := upgradeToReportFn, upgradeSequenceReportFn, upgradeSequenceSyncFn
	t.Cleanup(func() {
		upgradeToReportFn, upgradeSequenceReportFn, upgradeSequenceSyncFn = origTo, origReport, origSync
	})
	upgradeToReportFn = func(_ context.Context, w io.Writer, tag string) (upgradereport.Report, error) {
		got = tag
		_, _ = io.WriteString(w, "Aviso: con Axiom v3.10.0, estos proyectos registrados exigen una versión mayor\n")
		return report, err
	}
	upgradeSequenceReportFn = func(context.Context, io.Writer, ...string) (upgradereport.Report, error) {
		t.Error("con una versión pedida no se debe actualizar a la última del canal")
		return upgradereport.Report{Status: upgradereport.StatusFailed}, nil
	}
	upgradeSequenceSyncFn = func(*Service) (*EcosystemActionResponse, error) {
		return &EcosystemActionResponse{Success: true, Action: "sync"}, nil
	}
	return &got
}

// Con una versión, «Actualizar» de Ecosistema ejecuta la orden de `axiom upgrade
// --to` en el trabajo del proceso y conserva su salida (con el aviso por
// axiom.min_version) en el informe.
func TestEcosystemUpgradeToRunsTheRequestedVersion(t *testing.T) {
	got := stubUpgradeTo(t, upgradereport.Report{Status: upgradereport.StatusSucceeded, SelfToolName: "axiom"}, nil)
	svc := updateTestService(t, availableVersion)

	code, st := postEcosystemUpgrade(t, svc, `{"channel":"main","version":" v3.10.0 "}`)
	if code != http.StatusAccepted || st.Kind != updateJobKindEcosystem || !strings.Contains(st.Message, "v3.10.0") {
		t.Fatalf("POST = %d %+v, quiero 202 con el trabajo de Ecosistema hacia v3.10.0", code, st)
	}
	final := waitUpdateFinished(t, svc)
	if final.Phase != updatePhaseDone || *got != "v3.10.0" {
		t.Fatalf("estado final = %+v, versión = %q; quiero done con v3.10.0", final, *got)
	}
	if final.Result == nil || !strings.Contains(strings.Join(final.Result.Phases.Upgrade.Output, "\n"), "exigen una versión mayor") {
		t.Fatalf("result = %+v, quiero la salida de --to con el aviso", final.Result)
	}
}

func TestEcosystemUpgradeToFailureNamesTheManualCommand(t *testing.T) {
	stubUpgradeTo(t, upgradereport.Report{Status: upgradereport.StatusFailed}, errors.New("sin red"))
	svc := updateTestService(t, availableVersion)

	svc.StartEcosystemUpgradeTo("v3.10.0")
	st := waitUpdateFinished(t, svc)
	if st.Phase != updatePhaseFailed || st.ManualHint != "axiom upgrade --to v3.10.0" {
		t.Fatalf("estado = %+v, quiero failed con la orden manual de --to", st)
	}
}

// Una versión que no es vX.Y.Z se rechaza con 400 y no lanza ningún trabajo.
func TestEcosystemUpgradeRejectsAVersionThatIsNotStable(t *testing.T) {
	stubUpgradeTo(t, upgradereport.Report{Status: upgradereport.StatusSucceeded}, nil)
	svc := updateTestService(t, availableVersion)

	for _, version := range []string{"3.10.0", "v3.10", "v3.10.0-rc.1"} {
		rr := httptest.NewRecorder()
		NewServer(svc).Router().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/ecosystem/upgrade", strings.NewReader(`{"version":"`+version+`"}`)))
		if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), "invalid_version") || !strings.Contains(rr.Body.String(), "vX.Y.Z") {
			t.Errorf("POST version %q = %d %s, quiero 400 invalid_version", version, rr.Code, rr.Body.String())
		}
	}
	if st := svc.UpdateStatus(); st.Running || st.Phase != updatePhaseIdle {
		t.Fatalf("estado = %+v, no debía lanzarse ningún trabajo", st)
	}
}

// La consulta previa nombra los proyectos registrados cuya mínima supera la versión,
// con la misma regla que `axiom upgrade --to`.
func TestEcosystemUpgradeMinVersionListsTheBlockedProjects(t *testing.T) {
	svc := updateTestService(t, availableVersion)
	hubPath := filepath.Join(t.TempDir(), "workspaces.json")
	blocked := registerMinVersionProject(t, hubPath, "equipo-a", "3.11.0")
	registerMinVersionProject(t, hubPath, "equipo-b", "3.9.0")
	mgr, err := hub.NewManager(hubPath)
	if err != nil {
		t.Fatal(err)
	}
	svc.hubManager = mgr

	rr := httptest.NewRecorder()
	NewServer(svc).Router().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/ecosystem/upgrade/min-version?version=v3.10.0", nil))
	var resp MinVersionCheckResponse
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &resp) != nil {
		t.Fatalf("GET = %d %s, quiero 200 con la lista", rr.Code, rr.Body.String())
	}
	want := hub.MinVersionProject{Name: "equipo-a", Path: blocked, Required: "3.11.0"}
	if resp.Version != "3.10.0" || len(resp.Projects) != 1 || resp.Projects[0] != want || resp.Error != "" {
		t.Fatalf("respuesta = %+v, quiero solo %+v", resp, want)
	}

	rr = httptest.NewRecorder()
	NewServer(svc).Router().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/ecosystem/upgrade/min-version?version=3.10.0", nil))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("GET con 3.10.0 = %d, quiero 400", rr.Code)
	}
}

func TestEcosystemUpgradeMinVersionSaysWhenTheHubCannotBeRead(t *testing.T) {
	svc := updateTestService(t, availableVersion)
	hubPath := filepath.Join(t.TempDir(), "workspaces.json")
	if err := os.WriteFile(hubPath, []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr, err := hub.NewManager(hubPath)
	if err != nil {
		t.Fatal(err)
	}
	svc.hubManager = mgr

	if resp := svc.ProjectsAboveVersion("v3.10.0"); resp.Error == "" || len(resp.Projects) != 0 {
		t.Fatalf("respuesta = %+v, quiero el error del registro y ninguna lista", resp)
	}
}

// registerMinVersionProject registra en el hub de hubPath un proyecto con
// axiom.min_version y devuelve su carpeta.
func registerMinVersionProject(t *testing.T, hubPath, name, minVersion string) string {
	t.Helper()
	dir := t.TempDir()
	config := "workspace:\n  name: " + name + "\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  core:\n    name: Core\n    repositories:\n      - path: .\naxiom:\n  min_version: " + minVersion + "\n"
	if err := os.WriteFile(filepath.Join(dir, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := hub.HubConfig{Version: hub.DefaultSchemaVersion}
	if raw, err := os.ReadFile(hubPath); err == nil {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			t.Fatal(err)
		}
	}
	cfg.Workspaces = append(cfg.Workspaces, hub.WorkspaceRecord{ID: name, Name: name, Path: dir})
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hubPath, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
