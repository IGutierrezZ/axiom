package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/diagnostics"
)

// isolateDoctorRun aísla RunDoctor: HOME y carpeta actual temporales, herramientas
// presentes, disco de sobra y Engram respondiendo. Devuelve el HOME. Sin t.Parallel:
// sustituye variables del paquete.
func isolateDoctorRun(t *testing.T) string {
	t.Helper()
	origLookPath, origAvail, origHTTP := lookPathFn, availableBytesFn, httpGetFn
	origPathDirs, origHomeDir, origExecutable := pathDirsFn, osUserHomeDirDoctor, osExecutableDoctor
	t.Cleanup(func() {
		lookPathFn, availableBytesFn, httpGetFn = origLookPath, origAvail, origHTTP
		pathDirsFn, osUserHomeDirDoctor, osExecutableDoctor = origPathDirs, origHomeDir, origExecutable
	})
	stubDoctorUserPath(t, nil)
	t.Chdir(t.TempDir())
	home := t.TempDir()
	lookPathFn = func(name string) (string, error) { return "/usr/local/bin/" + name, nil }
	availableBytesFn = func(string) (int64, error) { return 1 << 30, nil }
	httpGetFn = func(string, time.Duration) (int, error) { return 200, nil }
	pathDirsFn = func() []string { return []string{"/usr/local/bin"} }
	osUserHomeDirDoctor = func() (string, error) { return home, nil }
	osExecutableDoctor = func() (string, error) { return "/usr/local/bin/axiom", nil }
	t.Setenv(engramHealthEnvVar, "")
	setStdioProbeForTest(t, nil)
	return home
}

// corruptDoctorState deja un state.json ilegible en el HOME: state:json falla.
func corruptDoctorState(t *testing.T, home string) {
	t.Helper()
	dir := filepath.Join(home, ".axiom")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state.json"), []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunDoctorRejectsUnknownOptionsWithoutRunning(t *testing.T) {
	ran := false
	orig := osUserHomeDirDoctor
	t.Cleanup(func() { osUserHomeDirDoctor = orig })
	osUserHomeDirDoctor = func() (string, error) { ran = true; return t.TempDir(), nil }

	for _, args := range [][]string{{"--verbose"}, {"--json", "-x"}, {"informe"}} {
		var buf bytes.Buffer
		err := RunDoctor(context.Background(), args, &buf)
		if err == nil || errors.Is(err, ErrDoctorUnhealthy) {
			t.Errorf("RunDoctor(%v) = %v, se esperaba un error de uso", args, err)
		}
		if buf.Len() != 0 {
			t.Errorf("RunDoctor(%v) escribió %q", args, buf.String())
		}
	}
	if ran {
		t.Error("el doctor no debe ejecutarse con una opción desconocida")
	}
}

func TestRunDoctorHelp(t *testing.T) {
	var buf bytes.Buffer
	if err := RunDoctor(context.Background(), []string{"--help"}, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "--json") {
		t.Fatalf("ayuda sin --json: %q", buf.String())
	}
}

func TestRunDoctorJSONIsValidAndFailsWhenUnhealthy(t *testing.T) {
	home := isolateDoctorRun(t)
	corruptDoctorState(t, home)

	var buf bytes.Buffer
	err := RunDoctor(context.Background(), []string{"--json"}, &buf)
	if !errors.Is(err, ErrDoctorUnhealthy) {
		t.Fatalf("RunDoctor --json = %v, se esperaba ErrDoctorUnhealthy", err)
	}
	var report diagnostics.Report
	dec := json.NewDecoder(&buf)
	if err := dec.Decode(&report); err != nil {
		t.Fatalf("la salida no es JSON válido: %v", err)
	}
	if dec.More() {
		t.Fatal("la salida lleva algo más que el documento JSON")
	}
	if report.Healthy || len(report.Checks) == 0 || report.Timestamp == "" {
		t.Fatalf("informe = %+v", report)
	}
	found := false
	for _, c := range report.Checks {
		if c.Name == "state:json" {
			found = c.Status == "error"
		}
	}
	if !found {
		t.Fatalf("state:json no está en error: %+v", report.Checks)
	}
}

func TestRunDoctorTextFailsWhenUnhealthy(t *testing.T) {
	home := isolateDoctorRun(t)
	corruptDoctorState(t, home)

	var buf bytes.Buffer
	if err := RunDoctor(context.Background(), nil, &buf); !errors.Is(err, ErrDoctorUnhealthy) {
		t.Fatalf("RunDoctor = %v, se esperaba ErrDoctorUnhealthy", err)
	}
	if !strings.Contains(buf.String(), "Status:  unhealthy") {
		t.Fatalf("el informe debe imprimirse antes del error:\n%s", buf.String())
	}
}

func TestRunDoctorBundleIsAnonymous(t *testing.T) {
	home := isolateDoctorRun(t)
	const token = "tok-SEMBRADO-cli-5e4d3c2b"
	project := filepath.Join(home, "proyectos", "demo")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\nintegrations:\n  azure-devops:\n    token: " + token + "\n"
	if err := os.WriteFile(filepath.Join(project, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	uiLog := filepath.Join(t.TempDir(), "ui.log")
	logText := "error al abrir " + filepath.Join(home, ".axiom", "state.json") + "\nAuthorization: Bearer " + token + "\n"
	if err := os.WriteFile(uiLog, []byte(logText), 0o600); err != nil {
		t.Fatal(err)
	}
	origLog := doctorUILogPath
	t.Cleanup(func() { doctorUILogPath = origLog })
	doctorUILogPath = func() (string, error) { return uiLog, nil }
	t.Chdir(project)

	out := filepath.Join(t.TempDir(), "diag.zip")
	var buf bytes.Buffer
	if err := RunDoctor(context.Background(), []string{"--bundle", out}, &buf); err != nil && !errors.Is(err, ErrDoctorUnhealthy) {
		t.Fatalf("RunDoctor --bundle: %v", err)
	}
	if !strings.Contains(buf.String(), "Paquete de diagnóstico: "+out) {
		t.Errorf("la salida no nombra el paquete:\n%s", buf.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("el paquete no es un zip: %v", err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, _ := io.ReadAll(rc)
		_ = rc.Close()
		lower := strings.ToLower(string(content))
		for _, form := range []string{home, filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\`)} {
			if strings.Contains(lower, strings.ToLower(form)) {
				t.Errorf("%s contiene el HOME real:\n%s", f.Name, content)
			}
		}
		if strings.Contains(string(content), token) {
			t.Errorf("%s contiene el token sembrado:\n%s", f.Name, content)
		}
	}
	for _, name := range []string{"doctor.json", "environment.json", "axiom.yaml", "ui.log"} {
		if !names[name] {
			t.Errorf("falta %s en el paquete (hay %v)", name, names)
		}
	}
}

func TestRunDoctorBundleNeedsAPath(t *testing.T) {
	for _, args := range [][]string{{"--bundle"}, {"--bundle", "--json"}, {"--bundle="}} {
		if err := RunDoctor(context.Background(), args, io.Discard); err == nil || errors.Is(err, ErrDoctorUnhealthy) {
			t.Errorf("RunDoctor(%v) = %v, se esperaba un error de uso", args, err)
		}
	}
}
