package dashboard

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

func inspect(t *testing.T, router http.Handler, path string) ProjectInspectDTO {
	t.Helper()
	rr := request(router, http.MethodGet, "/api/projects/inspect?path="+url.QueryEscape(path), "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/projects/inspect = %d: %s", rr.Code, rr.Body.String())
	}
	var dto ProjectInspectDTO
	if err := json.Unmarshal(rr.Body.Bytes(), &dto); err != nil {
		t.Fatal(err)
	}
	return dto
}

// Una carpeta maestra con puntero se describe con lo que declara su axiom.yaml, sin escribir nada.
func TestProjectsInspectDescribesTheSharedConfig(t *testing.T) {
	ws := workspacetest.Canonical(t)
	router, _, hubPath := newPrefsServer(t, t.TempDir())

	dto := inspect(t, router, ws.Master)
	if !dto.Configured || dto.Topology != "multirepo" || dto.ConfigPath == "" {
		t.Fatalf("inspect = %+v; quiero configurada, multirepo y con ruta del axiom.yaml", dto)
	}
	if dto.Registered {
		t.Error("la carpeta aún no está registrada")
	}
	if dto.Roles == nil || dto.Integrations == nil {
		t.Error("roles e integraciones salen siempre como listas")
	}
	if _, err := os.Stat(hubPath); err == nil {
		data, _ := os.ReadFile(hubPath)
		if json.Valid(data) && len(listProjectsFromFile(t, hubPath)) > 0 {
			t.Error("inspeccionar no debe registrar nada")
		}
	}
}

func listProjectsFromFile(t *testing.T, hubPath string) []any {
	t.Helper()
	data, err := os.ReadFile(hubPath)
	if err != nil {
		return nil
	}
	var cfg struct {
		Workspaces []any `json:"workspaces"`
	}
	_ = json.Unmarshal(data, &cfg)
	return cfg.Workspaces
}

// Una carpeta sin axiom.yaml ni puntero sale sin configurar.
func TestProjectsInspectUnconfiguredFolder(t *testing.T) {
	router, _, _ := newPrefsServer(t, t.TempDir())
	if dto := inspect(t, router, t.TempDir()); dto.Configured {
		t.Errorf("inspect = %+v; quiero sin configurar", dto)
	}
}

// Unirse: el alta registra la topología declarada, guarda autofetch, instala los adaptadores
// pedidos y no toca axiom.yaml.
func TestProjectsAddJoinsWithPersonalSettingsOnly(t *testing.T) {
	dir := newProjectDir(t, "clonado")
	before, err := os.ReadFile(filepath.Join(dir, "axiom.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var gotDir string
	var gotIDs []string
	stubInstallAdapters(t, func(d string, ids []string) ([]string, error) {
		gotDir, gotIDs = d, ids
		return ids, nil
	})
	router, mgr, _ := newPrefsServer(t, t.TempDir())

	rr := request(router, http.MethodPost, "/api/projects/add", `{"path":`+quoteJSON(dir)+`,"topology":"multirepo","autofetch":true,"adapters":["claude-code"]}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("POST /api/projects/add = %d: %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Topology string           `json:"topology"`
		Adapters *AdaptersOutcome `json:"adapters"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Topology != "monorepo-embedded" {
		t.Errorf("topología = %q; manda la declarada en axiom.yaml", resp.Topology)
	}
	if resp.Adapters == nil || len(resp.Adapters.Installed) != 1 || gotDir != dir || len(gotIDs) != 1 {
		t.Errorf("adaptadores = %+v (dir %q, ids %v); quiero claude-code instalado en el proyecto", resp.Adapters, gotDir, gotIDs)
	}
	if enabled, registered, err := mgr.LookupAutofetch(dir); err != nil || !registered || !enabled {
		t.Errorf("autofetch = %v, registrado = %v, err = %v; quiero activado", enabled, registered, err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "axiom.yaml"))
	if string(after) != string(before) {
		t.Error("unirse no debe modificar axiom.yaml")
	}
}

// Un adaptador inválido se rechaza sin registrar nada.
func TestProjectsAddRejectsAnUnknownAdapterBeforeRegistering(t *testing.T) {
	dir := newProjectDir(t, "clonado")
	stubInstallAdapters(t, func(string, []string) ([]string, error) {
		t.Error("no debe instalar nada")
		return nil, nil
	})
	router, mgr, _ := newPrefsServer(t, t.TempDir())
	rr := request(router, http.MethodPost, "/api/projects/add", `{"path":`+quoteJSON(dir)+`,"adapters":["no-existe"]}`)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/projects/add = %d; quiero 400", rr.Code)
	}
	if _, err := mgr.FindWorkspace(dir); err == nil {
		t.Error("el alta rechazada no debe registrar el proyecto")
	}
}

// El alta solo la acepta el propio dashboard.
func TestProjectsAddRejectsAForeignOrigin(t *testing.T) {
	dir := newProjectDir(t, "clonado")
	router, _, _ := newPrefsServer(t, t.TempDir())
	rr := requestFrom(router, http.MethodPost, "/api/projects/add", `{"path":`+quoteJSON(dir)+`}`, "evil.example", "http://evil.example")
	if rr.Code != http.StatusForbidden {
		t.Fatalf("POST /api/projects/add desde un origen ajeno = %d; quiero 403", rr.Code)
	}
}
