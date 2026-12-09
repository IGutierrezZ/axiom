package workspace_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

func canonicalWithContext(t *testing.T, paths string) (*workspace.WorkspaceConfig, workspacetest.Workspace) {
	t.Helper()
	ws := workspacetest.Canonical(t)
	cfg, err := workspace.ParseConfig([]byte("workspace:\n  name: ejemplo\n  topology: multirepo\n  specs_repository: repo-specs\nroles:\n  backend:\n    name: Backend\n    repositories:\n      - path: repo-backend\n" +
		"technical_context:\n  reference:\n    paths: [" + paths + "]\n"))
	if err != nil {
		t.Fatal(err)
	}
	return cfg, ws
}

// H-08: las rutas de technical_context se resuelven contra workspaceRoot (el repositorio de
// specs). Una ruta que no existe ahí pero sí relativa a la carpeta maestra se escribió con la
// base equivocada: es un error que nombra la base y la ruta corregida, no un aviso.
func TestContextPathWrittenAgainstTheMasterIsAnError(t *testing.T) {
	cfg, ws := canonicalWithContext(t, "repo-specs/context")
	workspacetest.WriteFile(t, filepath.Join(ws.Specs, "context", "INDICE.md"), "# índice\n")

	errs, warnings := workspace.ValidateDeclarationPaths(cfg, ws.Master)

	joined := strings.Join(errs, "\n")
	if len(errs) != 1 || !strings.Contains(joined, "'repo-specs/context'") || !strings.Contains(joined, "'context'") || !strings.Contains(joined, ws.Specs) {
		t.Fatalf("se esperaba un error que nombre la ruta, la base %s y la corrección 'context'; errores %q, avisos %q", ws.Specs, errs, warnings)
	}
	if len(warnings) != 0 {
		t.Errorf("la ruta con la base equivocada no debía avisarse además: %q", warnings)
	}
}

// H-08: una ruta que no existe en ninguna de las dos bases sigue siendo un aviso (un documento
// mantenido puede crearse al archivar), y el aviso nombra la base contra la que se resuelve.
func TestMissingContextPathWarnsNamingTheBase(t *testing.T) {
	cfg, ws := canonicalWithContext(t, "context")

	errs, warnings := workspace.ValidateDeclarationPaths(cfg, ws.Master)

	if len(errs) != 0 {
		t.Fatalf("una ruta inexistente no es un error: %q", errs)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "relativa a '"+ws.Specs+"'") {
		t.Errorf("el aviso debía nombrar la base %s: %q", ws.Specs, warnings)
	}
}
