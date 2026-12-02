package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// minVersionService monta un servicio sobre un proyecto con `axiom.min_version:
// "3.12.0"` servido por un binario de la versión dada.
func minVersionService(t *testing.T, binary string) *Service {
	t.Helper()
	root := t.TempDir()
	config := "workspace:\n  name: ejemplo\n  topology: monorepo-embedded\n  specs_repository: .\naxiom:\n  min_version: \"3.12.0\"\nroles:\n  core:\n    name: Core\n    repositories:\n      - path: .\n"
	if err := os.WriteFile(filepath.Join(root, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewServiceWithHub(root, nil)
	svc.versions, _, _ = newTestVersionChecker(binary, []VersionInfo{{Latest: "v3.12.0", Status: versionStatusUpdateAvailable, UpdateAvailable: true}})
	return svc
}

func serveLocal(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Host = "127.0.0.1"
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	h.ServeHTTP(rec, req)
	return rec
}

// GET /api/system/version lleva la mínima del proyecto y dice si el binario es más
// antiguo: es lo que pinta el aviso con «Actualizar».
func TestVersionEndpoint_ReportsProjectMinVersion(t *testing.T) {
	cases := map[string]struct {
		binary string
		below  bool
	}{
		"más antiguo": {binary: "v3.11.0", below: true},
		"igual":       {binary: "v3.12.0", below: false},
		"más nuevo":   {binary: "v3.13.0", below: false},
		"dev":         {binary: "dev", below: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := serveLocal(NewServer(minVersionService(t, tc.binary)).Router(), http.MethodGet, "/api/system/version", "")
			var info VersionInfo
			if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
				t.Fatalf("JSON inválido: %v (%s)", err, rec.Body.String())
			}
			if info.ProjectMinVersion != "3.12.0" || info.BelowProjectMin != tc.below {
				t.Fatalf("project_min_version=%q below_project_min=%v, se esperaba 3.12.0 y %v", info.ProjectMinVersion, info.BelowProjectMin, tc.below)
			}
		})
	}
}

// Con un binario más antiguo, el panel rechaza sus escrituras con 409 axiom_too_old y
// el mensaje de la CLI; las lecturas siguen.
func TestMinVersionGuardRejectsPanelWrites(t *testing.T) {
	h := NewServer(minVersionService(t, "v3.11.0")).authedHandler()

	rec := serveLocal(h, http.MethodPost, "/api/settings", `{"patch":{"workflow.lane":"odd"}}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("POST /api/settings = %d, se esperaba 409 (%s)", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body["code"] != codeAxiomTooOld || body["required"] != "3.12.0" || body["current"] != "v3.11.0" {
		t.Errorf("cuerpo = %v", body)
	}
	if want := "este proyecto exige Axiom ≥ 3.12.0; tienes v3.11.0; ejecuta `axiom upgrade`"; body["error"] != want {
		t.Errorf("error = %q, se esperaba %q", body["error"], want)
	}

	for _, target := range []string{"/api/settings", "/api/system/version", "/api/workspace"} {
		if rec := serveLocal(h, http.MethodGet, target, ""); rec.Code == http.StatusConflict {
			t.Errorf("GET %s se rechazó: las lecturas del panel siguen funcionando", target)
		}
	}
	// El cambio de proyecto está exento: llega al handler, que rechaza el cuerpo vacío.
	if rec := serveLocal(h, http.MethodPost, "/api/projects/switch", ""); rec.Code == http.StatusConflict {
		t.Errorf("POST /api/projects/switch se rechazó por la versión mínima")
	}
}

// Con un binario que cumple la mínima, las escrituras llegan a su handler.
func TestMinVersionGuardLetsCompliantBinariesWrite(t *testing.T) {
	for _, binary := range []string{"v3.12.0", "dev"} {
		h := NewServer(minVersionService(t, binary)).authedHandler()
		if rec := serveLocal(h, http.MethodPost, "/api/settings", `{}`); rec.Code == http.StatusConflict {
			t.Errorf("binario %s: POST /api/settings = 409 (%s)", binary, rec.Body.String())
		}
	}
}

// Actualizar, reiniciar, abrir la sesión y cambiar de proyecto quedan fuera de la
// puerta; las lecturas también. El resto de escrituras de la API pasa por ella.
func TestMinVersionGuardedRoutes(t *testing.T) {
	for _, path := range minVersionExemptPaths {
		if minVersionGuarded(httptest.NewRequest(http.MethodPost, path, nil)) {
			t.Errorf("POST %s debía estar exento", path)
		}
	}
	for _, path := range []string{"/api/settings", "/api/increments/gate", "/api/ecosystem/sync", "/api/ecosystem/doctor/action", "/api/skills/approve"} {
		if !minVersionGuarded(httptest.NewRequest(http.MethodPost, path, nil)) {
			t.Errorf("POST %s debía pasar por la puerta", path)
		}
		if minVersionGuarded(httptest.NewRequest(http.MethodGet, path, nil)) {
			t.Errorf("GET %s no debía pasar por la puerta", path)
		}
	}
}

// El aviso del panel: con below_project_min se pinta con prioridad, como alerta, con
// la versión exigida, la actual y «Actualizar».
func TestUpdateBannerWarnsWhenBelowProjectMinVersion(t *testing.T) {
	t.Parallel()
	src := readAsset(t, "js/update.js")
	for _, marker := range []string{
		"info.below_project_min === true",
		"if (!belowMin && !restartOnly && !updatable)",
		"if (belowMin) {",
		"Este proyecto exige Axiom ≥",
		"escapeHtml(info.project_min_version)",
		"no guardar cambios hasta que actualices Axiom",
		"info.below_project_min ||",
	} {
		if !strings.Contains(src, marker) {
			t.Errorf("js/update.js no contiene %q", marker)
		}
	}
	// El aviso de la mínima va antes que el de reinicio y el de versión nueva.
	if strings.Index(src, "if (belowMin) {") > strings.Index(src, "if (restartOnly) {") {
		t.Error("el aviso de la versión mínima debe pintarse antes que el de reinicio")
	}
}
