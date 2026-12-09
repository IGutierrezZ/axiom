package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/testenv"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-25: sin user.name y user.email, compuertas y kickoff registran el actor «cli».
// doctor lo avisa por cada repositorio del proyecto, antes de registrar nada.
func TestDoctorWarnsAboutProjectReposWithoutGitIdentity(t *testing.T) {
	testenv.RequireGit(t)
	stubDoctorWorld(t)
	home := t.TempDir()
	t.Chdir(t.TempDir())
	ws := workspacetest.Canonical(t)
	for _, dir := range []string{ws.Specs, ws.Backend, ws.Frontend} {
		integrateInitRepo(t, dir)
	}
	integrateGit(t, ws.Backend, "config", "user.name", "Persona Ejemplo")
	integrateGit(t, ws.Backend, "config", "user.email", "persona@ejemplo.invalid")
	integrateGit(t, ws.Frontend, "config", "user.name", "Persona Ejemplo")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: ws.Master})

	r, ok := got[doctor.CheckProjectGitIdentity]
	if !ok || r.Status != doctor.StatusWarn || r.Remedy == nil {
		t.Fatalf("project:git_identity = %+v (presente %v), se esperaba un aviso con remedio", r, ok)
	}
	for _, want := range []string{ws.Specs + " (user.name, user.email)", ws.Frontend + " (user.email)", "cli"} {
		if !strings.Contains(r.Detail, want) {
			t.Errorf("detalle = %q, falta %q", r.Detail, want)
		}
	}
	if strings.Contains(r.Detail, ws.Backend) {
		t.Errorf("detalle = %q nombra %s, que tiene identidad completa", r.Detail, ws.Backend)
	}
}

// setup avisa de lo mismo en sus acciones manuales, al dar de alta el proyecto.
func TestInstallInWorkspaceNotesReposWithoutGitIdentity(t *testing.T) {
	testenv.RequireGit(t)
	master, external, _ := additionalDirsMultirepo(t)
	specs := filepath.Join(master, "repo-specs")
	for _, dir := range []string{specs, external} {
		integrateInitRepo(t, dir)
	}
	integrateGit(t, specs, "config", "user.name", "Persona Ejemplo")
	integrateGit(t, specs, "config", "user.email", "persona@ejemplo.invalid")

	result, err := InstallInWorkspace(master, []string{"--agent", "claude-code", "--component", "permissions"}, system.DetectionResult{})
	if err != nil {
		t.Fatalf("InstallInWorkspace() error = %v", err)
	}
	notes := strings.Join(result.Execution.ManualActions, "\n")
	if !strings.Contains(notes, external) || !strings.Contains(notes, "git config") {
		t.Fatalf("acciones manuales = %q, se esperaba el aviso de identidad git de %s", notes, external)
	}
	if strings.Contains(notes, specs+" (") {
		t.Errorf("acciones manuales = %q nombran %s, que tiene identidad completa", notes, specs)
	}
}
