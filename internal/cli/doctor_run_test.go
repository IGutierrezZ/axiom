package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/diagnostics"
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
