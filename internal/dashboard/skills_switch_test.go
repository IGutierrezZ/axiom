package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/autoskill"
)

// setRegistryMode fija el modo del registro como lo haría el enlazador y lo restaura al acabar.
// Las pruebas que lo usan no son paralelas: la variable es global.
func setRegistryMode(t *testing.T, mode string) {
	t.Helper()
	original := autoskill.RegistryMode
	autoskill.RegistryMode = mode
	t.Cleanup(func() { autoskill.RegistryMode = original })
}

func serveSkills(t *testing.T, root, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	NewServer(NewService(root)).Router().ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	return recorder
}

func readSkillsStatus(t *testing.T, root string) SkillsStatusDTO {
	t.Helper()
	recorder := serveSkills(t, root, http.MethodGet, "/api/skills/status", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /api/skills/status = %d: %s", recorder.Code, recorder.Body.String())
	}
	var status SkillsStatusDTO
	if err := json.Unmarshal(recorder.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	return status
}

func TestSkillsScanConAutoskillsEncendido(t *testing.T) {
	root := t.TempDir()
	if status := readSkillsStatus(t, root); !status.ScanEnabled || status.Reason != "" {
		t.Errorf("estado = %+v, want escaneo disponible y sin motivo", status)
	}
	if recorder := serveSkills(t, root, http.MethodPost, "/api/skills/scan", `{"offline":true}`); recorder.Code != http.StatusOK {
		t.Errorf("POST /api/skills/scan = %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestSkillsScanConAutoskillsApagadoSeRechazaEnElServidor(t *testing.T) {
	setRegistryMode(t, "disabled")
	root := t.TempDir()

	status := readSkillsStatus(t, root)
	if status.ScanEnabled || status.Reason != autoskill.ErrRegistryDisabled.Error() {
		t.Errorf("estado = %+v, want escaneo apagado con su motivo", status)
	}
	for _, body := range []string{`{"offline":false}`, `{"offline":true}`, ``} {
		recorder := serveSkills(t, root, http.MethodPost, "/api/skills/scan", body)
		if recorder.Code != http.StatusForbidden {
			t.Errorf("POST /api/skills/scan %q = %d, want 403", body, recorder.Code)
		}
		var refusal map[string]string
		if err := json.Unmarshal(recorder.Body.Bytes(), &refusal); err != nil {
			t.Fatalf("cuerpo del rechazo: %v", err)
		}
		if refusal["code"] != "autoskills_disabled" || refusal["error"] != autoskill.ErrRegistryDisabled.Error() {
			t.Errorf("rechazo = %v", refusal)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".axiom", "skills")); !os.IsNotExist(err) {
		t.Errorf("el rechazo no debe crear el buzón (stat err = %v)", err)
	}
}

// El buzón y las skills instaladas no dependen del registro.
func TestSkillsInboxFuncionaConAutoskillsApagado(t *testing.T) {
	setRegistryMode(t, "disabled")
	root := t.TempDir()
	writeFixtureFile(t, root, ".axiom/skills/inbox/previa/SKILL.md", "---\nname: previa\ndescription: \"Trigger: prueba.\"\n---\n\nCuerpo.\n")
	writeFixtureFile(t, root, ".axiom/skills/inbox/descartable/SKILL.md", "# Descartable\n")

	if body := serveSkills(t, root, http.MethodGet, "/api/skills/inbox", "").Body.String(); !strings.Contains(body, "previa") {
		t.Errorf("GET /api/skills/inbox no lista la propuesta previa: %s", body)
	}
	if recorder := serveSkills(t, root, http.MethodPost, "/api/skills/approve", `{"name":"previa"}`); recorder.Code != http.StatusOK {
		t.Errorf("POST /api/skills/approve = %d: %s", recorder.Code, recorder.Body.String())
	}
	if recorder := serveSkills(t, root, http.MethodPost, "/api/skills/reject", `{"name":"descartable"}`); recorder.Code != http.StatusOK {
		t.Errorf("POST /api/skills/reject = %d: %s", recorder.Code, recorder.Body.String())
	}
	if body := serveSkills(t, root, http.MethodGet, "/api/skills", "").Body.String(); !strings.Contains(body, "previa") {
		t.Errorf("GET /api/skills no lista la skill aprobada: %s", body)
	}
}

// La pantalla arranca sin el botón y solo lo muestra cuando el servidor no lo ha apagado.
func TestSkillsScreenDependeDelEstadoDelEscaneo(t *testing.T) {
	html := readAsset(t, "index.html")
	for _, marker := range []string{
		`id="btn-scan-skills" class="btn btn-primary" hidden`,
		`id="scan-off" class="alert alert-neutral" role="note" hidden`,
	} {
		if !strings.Contains(html, marker) {
			t.Errorf("index.html no contiene %q", marker)
		}
	}
	js := readAsset(t, "js/screens/skills.js")
	for _, marker := range []string{
		"scanView(await api('/api/skills/status'))",
		"$('#btn-scan-skills').hidden = !ctx.scan.canScan;",
		"escapeHtml(ctx.scan.reason)",
	} {
		if !strings.Contains(js, marker) {
			t.Errorf("skills.js no contiene %q", marker)
		}
	}
}
