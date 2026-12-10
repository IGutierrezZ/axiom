package main

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-98: `project list` da por configurada la carpeta maestra de un multirepo, que no tiene
// axiom.yaml propio sino un puntero .axiom-workspace que resuelve a uno (como el panel, H-31);
// una carpeta sin configuración y una con el puntero roto siguen saliendo «SIN CONFIG».
func TestProjectListStatusFollowsTheWorkspacePointer(t *testing.T) {
	canonical := workspacetest.Canonical(t)
	embedded := workspacetest.Embedded(t, ".")
	broken := workspacetest.Canonical(t, workspacetest.WithBrokenPointer())
	for name, c := range map[string]struct{ path, want string }{
		"maestra multirepo con puntero": {canonical.Master, "CONFIGURADO"},
		"axiom.yaml propio":             {embedded.Master, "CONFIGURADO"},
		"sin configuración":             {t.TempDir(), "SIN CONFIG"},
		"puntero roto":                  {broken.Master, "SIN CONFIG"},
	} {
		if got := projectConfigStatus(c.path); got != c.want {
			t.Errorf("%s: projectConfigStatus(%q) = %q, se esperaba %q", name, c.path, got, c.want)
		}
	}
}
