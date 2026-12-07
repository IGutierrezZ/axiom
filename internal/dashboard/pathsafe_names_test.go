package dashboard

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// F0-1: un archivado se encuentra por su nombre sin fecha, exacto o seguido de guion; nunca por
// subcadena, de modo que `inc-1` no abre `inc-10`, y varias candidatas son un error que las nombra.
func TestLocateIncrementMatchesArchivedWithoutSubstring(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	archive := filepath.Join(ws.Home, "changes", "archive")
	workspacetest.WriteFile(t, filepath.Join(archive, "2026-01-01-inc-1-uno", "proposal.md"), "# uno\n")
	workspacetest.WriteFile(t, filepath.Join(archive, "2026-01-02-inc-10-diez", "proposal.md"), "# diez\n")
	svc := NewService(ws.Master)

	for name, want := range map[string]string{
		"inc-1":                  "2026-01-01-inc-1-uno",
		"inc-10":                 "2026-01-02-inc-10-diez",
		"inc-1-uno":              "2026-01-01-inc-1-uno",
		"2026-01-02-inc-10-diez": "2026-01-02-inc-10-diez",
	} {
		location, err := svc.locateIncrement(name)
		if err != nil {
			t.Fatalf("locateIncrement(%q): %v", name, err)
		}
		if got := filepath.Base(location.path); got != want || location.kind != "archived" {
			t.Errorf("locateIncrement(%q) = %s (%s); quería %s", name, got, location.kind, want)
		}
	}

	_, err := svc.locateIncrement("inc")
	if err == nil || !strings.Contains(err.Error(), "ambiguo") {
		t.Fatalf("`inc` coincide con dos archivados y debía ser ambiguo: %v", err)
	}
	if _, err := svc.locateIncrement("uno"); err == nil {
		t.Error("`uno` es solo una subcadena y no debía encontrar nada")
	}
}

// F0-1: un nombre que no es un único componente de ruta se rechaza antes de componer ninguna ruta.
func TestLocateIncrementRejectsPathNames(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	svc := NewService(ws.Master)
	for _, name := range []string{"..", "../x", `..\x`, "a/b", "C:", ""} {
		_, err := svc.locateIncrement(name)
		if !errors.Is(err, pathsafe.ErrInvalidComponent) {
			t.Errorf("locateIncrement(%q) = %v; quería ErrInvalidComponent", name, err)
		}
	}
}

// F0-1: el detalle de un incremento y el de una spec viva responden 400 a un nombre con la barra
// invertida codificada (`%5C`), que en Windows separaría rutas.
func TestDetailEndpointsRejectEncodedTraversal(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	server := NewServer(NewService(ws.Master))

	for _, target := range []string{
		"/api/increments/..%5C..%5Cx",
		"/api/archive/specs/..%5C..%5Cx",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		switch {
		case strings.HasPrefix(target, "/api/increments/"):
			server.handleIncrementDetail(rec, req)
		default:
			server.handleArchiveSpecDetail(rec, req)
		}
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s = %d; quería 400 (%s)", target, rec.Code, rec.Body.String())
		}
	}
}

// F0-1: `migrate-cumulative` rechaza un rol con ruta antes de crear nada fuera del planning home.
func TestMigrateCumulativeRejectsRoleWithPath(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "archive", "2026-01-01-origen", "tasks.md"), "- [ ] 1.1 a\n")
	server := NewServer(NewService(ws.Master))

	body := `{"change":"origen","role":"../../fuera"}`
	rec := httptest.NewRecorder()
	server.handleMigrateCumulative(rec, httptest.NewRequest(http.MethodPost, "/api/increments/migrate-cumulative", strings.NewReader(body)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("rol con ruta = %d; quería 400 (%s)", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(ws.Home, "fuera")); !os.IsNotExist(err) {
		t.Errorf("no debía crearse nada fuera de changes/: %v", err)
	}
}

// F0-1: un identificador de respaldo que no es un componente o que empieza por guion (se leería
// como bandera de `axiom restore`) se rechaza sin ejecutar la restauración.
func TestRestoreBackupRejectsInvalidID(t *testing.T) {
	svc := NewService(t.TempDir())
	for _, name := range []string{"--list", "-x", "../x", ""} {
		res, err := svc.RestoreBackup(name)
		if err != nil {
			t.Fatalf("RestoreBackup(%q): %v", name, err)
		}
		if res.Success || !strings.Contains(res.Error, "nombre no válido") {
			t.Errorf("RestoreBackup(%q) = %+v; quería un rechazo", name, res)
		}
	}
}
