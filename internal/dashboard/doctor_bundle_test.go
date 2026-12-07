package dashboard

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/diagnostics"
)

// Sin t.Parallel: añaden líneas al ui.log del HOME aislado del paquete.

const bundleToken = "tok-SEMBRADO-panel-7a6b5c4d"

// doctorBundleTarget es la cadena de seguridad completa de un panel abierto sobre un proyecto
// bajo el HOME aislado, con un axiom.yaml y un ui.log que llevan el HOME y un token, y un
// diagnóstico de prueba (run) en lugar del doctor real.
func doctorBundleTarget(t *testing.T, run func(root string) (*DoctorReport, error)) (http.Handler, string) {
	t.Helper()
	root, err := os.MkdirTemp(sandboxHome, "proyecto-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\nintegrations:\n  azure-devops:\n    token: " + bundleToken + "\n"
	if err := os.WriteFile(filepath.Join(root, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	uiLog, err := diagnostics.UILogPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(uiLog), 0o700); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(uiLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString("abriendo " + filepath.Join(sandboxHome, ".axiom", "state.json") + "\nAuthorization: Bearer " + bundleToken + "\n")
	_ = f.Close()

	svc := NewService(root)
	svc.doctorRun = run
	s := NewServer(svc)
	secretPath := filepath.Join(t.TempDir(), "panel-secret")
	s.secrets = newSecretStore(func() (string, error) { return secretPath, nil })
	return s.handler(), testSecret(t, s)
}

func TestEcosystemDoctorBundleIsAnonymous(t *testing.T) {
	h, secret := doctorBundleTarget(t, func(root string) (*DoctorReport, error) {
		return &DoctorReport{Project: root, Healthy: true, Checks: []DoctorCheck{
			{Name: "state:json", Category: "global", Status: "ok", Details: "leído " + filepath.Join(sandboxHome, ".axiom", "state.json")},
		}}, nil
	})

	rr := do(h, http.MethodGet, "/api/ecosystem/doctor/bundle", bearer(secret))
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/zip" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rr.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment; filename=\"axiom-diagnostico-") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	data := rr.Body.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("la respuesta no es un zip: %v", err)
	}
	names := map[string]bool{}
	for _, file := range zr.File {
		names[file.Name] = true
		rc, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(rc)
		_ = rc.Close()
		lower := strings.ToLower(string(content))
		for _, form := range []string{sandboxHome, filepath.ToSlash(sandboxHome), strings.ReplaceAll(sandboxHome, `\`, `\\`)} {
			if strings.Contains(lower, strings.ToLower(form)) {
				t.Errorf("%s contiene el HOME real:\n%s", file.Name, content)
			}
		}
		if strings.Contains(string(content), bundleToken) {
			t.Errorf("%s contiene el token sembrado:\n%s", file.Name, content)
		}
	}
	for _, name := range []string{"doctor.json", "environment.json", "axiom.yaml", "ui.log"} {
		if !names[name] {
			t.Errorf("falta %s en el paquete (hay %v)", name, names)
		}
	}
}

func TestEcosystemDoctorBundleRequiresSessionAndLocalOrigin(t *testing.T) {
	h, secret := doctorBundleTarget(t, func(root string) (*DoctorReport, error) {
		return &DoctorReport{Project: root, Healthy: true}, nil
	})
	if rr := do(h, http.MethodGet, "/api/ecosystem/doctor/bundle", nil); rr.Code != http.StatusUnauthorized || rr.Header().Get("Content-Type") == "application/zip" {
		t.Errorf("sin sesión = %d (%s), se esperaba 401 sin paquete", rr.Code, rr.Header().Get("Content-Type"))
	}
	foreign := func(r *http.Request) {
		bearer(secret)(r)
		r.Header.Set("Origin", "http://evil.example")
	}
	if rr := do(h, http.MethodGet, "/api/ecosystem/doctor/bundle", foreign); rr.Code != http.StatusForbidden || rr.Header().Get("Content-Type") == "application/zip" {
		t.Errorf("origen ajeno = %d (%s), se esperaba 403 sin paquete", rr.Code, rr.Header().Get("Content-Type"))
	}
	if rr := do(h, http.MethodPost, "/api/ecosystem/doctor/bundle", bearer(secret)); rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d, se esperaba 405", rr.Code)
	}
}

func TestEcosystemDoctorBundleFailureIsSanitized(t *testing.T) {
	leaked := filepath.Join(sandboxHome, "ruta-secreta", "state.json")
	h, secret := doctorBundleTarget(t, func(string) (*DoctorReport, error) {
		return nil, errors.New("open " + leaked + ": acceso denegado")
	})
	rr := do(h, http.MethodGet, "/api/ecosystem/doctor/bundle", bearer(secret))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, se esperaba 500", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, `"doctor_bundle_failed"`) || strings.Contains(body, "ruta-secreta") {
		t.Errorf("cuerpo = %s: debe llevar el código y no la ruta", body)
	}
}
