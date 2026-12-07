package livingdoc

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// F0-1: el dominio de GetSpecDetail es un único componente de ruta; uno que sale de specs/ se
// rechaza sin leer nada, aunque exista un spec.md al otro lado.
func TestGetSpecDetailRejectsDomainOutsideSpecs(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "web", "spec.md"), "# web\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "fuera", "spec.md"), "# fuera\n")
	svc := NewService(ws.Master, nil, nil)

	if _, content, err := svc.GetSpecDetail("web"); err != nil || content != "# web\n" {
		t.Fatalf("GetSpecDetail(web) = %q, %v", content, err)
	}
	for _, domain := range []string{"../fuera", `..\fuera`, "..", "web/../../fuera"} {
		if _, _, err := svc.GetSpecDetail(domain); !errors.Is(err, pathsafe.ErrInvalidComponent) {
			t.Errorf("GetSpecDetail(%q) = %v; quería ErrInvalidComponent", domain, err)
		}
	}
}
