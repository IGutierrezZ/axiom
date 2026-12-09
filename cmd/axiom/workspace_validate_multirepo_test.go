package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-02: un multirepo con la spec en una carpeta maestra sin versionar y un rol sobre esa misma
// carpeta ya no pasa en silencio: `validate` sigue siendo conforme (el triaje decidió avisar),
// pero lo avisa nombrando la spec sin versionar y el repositorio de rol que no es git.
func TestWorkspaceValidateWarnsAboutAnUnversionedMultirepo(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	outsideAnyGitRepository(t, ws.Master)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"),
		"workspace:\n  name: maestra\n  topology: multirepo\n  specs_repository: openspec\n  root: .\nroles:\n  fullstack:\n    name: Fullstack\n    repositories:\n      - path: .\n")

	output, code := runAxiom(t, "workspace", "validate", "--path", ws.Master)

	if code != 0 {
		t.Fatalf("los avisos no alteran el código de salida; salió con %d:\n%s", code, output)
	}
	wantOutput(t, output, "Advertencias:", "la spec", "no está en ningún repositorio git", "el repositorio '.' del rol 'fullstack'", "COMPLIANT")
	if strings.Contains(output, "NON-COMPLIANT") {
		t.Errorf("el resultado debe seguir siendo conforme:\n%s", output)
	}
}

// H-02: un multirepo con la spec y los roles versionados no recibe esos avisos.
func TestWorkspaceValidateDoesNotWarnAboutAVersionedMultirepo(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	outsideAnyGitRepository(t, ws.Master)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"),
		"workspace:\n  name: maestra\n  topology: multirepo\n  specs_repository: repo-specs\nroles:\n  backend:\n    name: Backend\n    repositories:\n      - path: repo-api\n")
	workspacetest.MkdirAll(t, filepath.Join(ws.Master, "repo-specs", ".git"))
	workspacetest.MkdirAll(t, filepath.Join(ws.Master, "repo-specs", "openspec", "changes"))
	workspacetest.MkdirAll(t, filepath.Join(ws.Master, "repo-api", ".git"))

	output, code := runAxiom(t, "workspace", "validate", "--path", ws.Master)

	if code != 0 {
		t.Fatalf("salió con %d:\n%s", code, output)
	}
	if strings.Contains(output, "ningún repositorio git") {
		t.Errorf("no debía avisarse de nada sin versionar:\n%s", output)
	}
}
