package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
)

func writeWorkspaceDoctorFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceChecksSkipProjectsWithoutAxiomYAML(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	for id := range runDoctorChecks(t, doctor.Options{Home: home, Root: root}) {
		// project:skills no depende de axiom.yaml: solo de que haya raíz.
		if strings.HasPrefix(string(id), "project:") && id != doctor.CheckProjectSkills {
			t.Fatalf("un proyecto sin axiom.yaml no debe tener %s", id)
		}
	}
}

func TestWorkspaceChecksMonorepo(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(root, "axiom.yaml"), "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\n")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: root})
	if r := got[doctor.CheckProjectWorkspace]; r.Status != doctor.StatusPass || r.Scope != doctor.ScopeProject {
		t.Fatalf("workspace = %+v", r)
	}
	if r := got[doctor.CheckProjectTopology]; r.Status != doctor.StatusPass || !strings.Contains(r.Detail, "monorepo-embedded") {
		t.Fatalf("topology = %+v", r)
	}
	if r := got[doctor.CheckProjectRoleRepos]; r.Status != doctor.StatusWarn {
		t.Fatalf("role repos sin git = %+v, want warn", r)
	}
	// Sin .git la raíz no es un repositorio: las specs no están versionadas.
	if r := got[doctor.CheckProjectSpecsRepo]; r.Status != doctor.StatusWarn || r.Remedy == nil {
		t.Fatalf("specs sin git = %+v, want warn con remedio", r)
	}
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
		after := runDoctorChecks(t, doctor.Options{Home: home, Root: root})
		if r := after[doctor.CheckProjectSpecsRepo]; r.Status != doctor.StatusPass {
			t.Fatalf("specs con git = %+v, want pass", r)
		}
		if r := after[doctor.CheckProjectRoleRepos]; r.Status != doctor.StatusPass {
			t.Fatalf("role repos con git = %+v, want pass", r)
		}
	}
}

func TestWorkspaceChecksMultirepoRolesAndSpecs(t *testing.T) {
	stubDoctorWorld(t)
	home, master := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(master, "axiom.yaml"), `workspace:
  name: demo
  topology: multirepo
  specs_repository: specs
roles:
  backend:
    name: Backend
    repositories:
      - path: api
      - path: worker
  frontend:
    name: Frontend
    repositories:
      - path: web
`)
	opts := doctor.Options{Home: home, Root: master}

	// Faltan los repositorios de rol y el de specs existe pero no es git.
	if err := os.MkdirAll(filepath.Join(master, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := runDoctorChecks(t, opts)
	if r := got[doctor.CheckProjectRoleRepos]; r.Status != doctor.StatusFail || !strings.Contains(r.Detail, "api (role backend)") || !strings.Contains(r.Detail, "web (role frontend)") {
		t.Fatalf("roles ausentes = %+v, want fail que nombra los repos", r)
	}
	if r := got[doctor.CheckProjectSpecsRepo]; r.Status != doctor.StatusWarn {
		t.Fatalf("specs sin git = %+v, want warn", r)
	}
	if r := got[doctor.CheckProjectWorkspace]; r.Status != doctor.StatusPass {
		t.Fatalf("workspace = %+v: los repos de rol los juzga project:role_repos, no esta comprobación", r)
	}
	if r := got[doctor.CheckProjectTopology]; !strings.Contains(r.Detail, "multirepo") || !strings.Contains(r.Detail, master) {
		t.Fatalf("topology = %+v, want topología y carpeta maestra", r)
	}

	// Existen todos pero solo api, web y specs son git: worker es un aviso.
	for _, name := range []string{"api", "web", "specs"} {
		if err := os.MkdirAll(filepath.Join(master, name, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(master, "worker"), 0o755); err != nil {
		t.Fatal(err)
	}
	got = runDoctorChecks(t, opts)
	if r := got[doctor.CheckProjectRoleRepos]; r.Status != doctor.StatusWarn || !strings.Contains(r.Detail, "worker (role backend)") {
		t.Fatalf("repo sin git = %+v, want warn", r)
	}
	if r := got[doctor.CheckProjectSpecsRepo]; r.Status != doctor.StatusPass {
		t.Fatalf("specs = %+v, want pass", r)
	}
	if r := got[doctor.CheckProjectWorkspace]; r.Status != doctor.StatusPass {
		t.Fatalf("workspace = %+v, want pass", r)
	}

	if err := os.MkdirAll(filepath.Join(master, "worker", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if r := runDoctorChecks(t, opts)[doctor.CheckProjectRoleRepos]; r.Status != doctor.StatusPass {
		t.Fatalf("todos git = %+v, want pass", r)
	}
}

func TestWorkspaceChecksReportAnUnloadableConfig(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(root, "axiom.yaml"), "workspace: [esto no es un mapa")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: root})
	r := got[doctor.CheckProjectWorkspace]
	if r.Status != doctor.StatusFail || r.Remedy == nil {
		t.Fatalf("config ilegible = %+v, want fail con remedio", r)
	}
	if _, ok := got[doctor.CheckProjectRoleRepos]; ok {
		t.Fatalf("sin configuración cargada no hay comprobación de repos")
	}
}

func TestWorkspaceChecksReportAMissingSpecsRepository(t *testing.T) {
	stubDoctorWorld(t)
	home, master := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(master, "axiom.yaml"), `workspace:
  name: demo
  topology: multirepo
  specs_repository: specs
roles:
  dev:
    name: Dev
    repositories:
      - path: api
`)

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: master})
	r := got[doctor.CheckProjectWorkspace]
	if r.Status != doctor.StatusFail || !strings.Contains(r.Detail, "specs") || r.Remedy == nil {
		t.Fatalf("specs ausente = %+v, want fail que explica la causa", r)
	}
}

// H-149 (y H-96): doctor informa de lo que sdd.legacy_sources no puede inventariar de una vez
// (carpeta de más de 2000 ficheros, binarios) en project:legacy_sources, que pasa: el legado
// declarado no degrada project:workspace ni el estado de doctor.
func TestLegacySourcesAreInformativeAndDoNotDegradeTheWorkspace(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(root, "axiom.yaml"), "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\nsdd:\n  legacy_sources:\n    - grande\n    - docs\n")
	for i := 0; i < 2001; i++ {
		writeWorkspaceDoctorFile(t, filepath.Join(root, "grande", fmt.Sprintf("n%04d.md", i)), "")
	}
	writeWorkspaceDoctorFile(t, filepath.Join(root, "docs", "plan.docx"), "x")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: root})
	if r := got[doctor.CheckProjectWorkspace]; r.Status != doctor.StatusPass || strings.Contains(r.Detail, "legacy") {
		t.Fatalf("workspace = %+v, want pass sin los avisos del legado", r)
	}
	r := got[doctor.CheckProjectLegacySources]
	if r.Status != doctor.StatusPass || r.Scope != doctor.ScopeProject || r.Remedy != nil {
		t.Fatalf("legacy_sources = %+v, want pass informativo", r)
	}
	for _, want := range []string{"2 legacy sources declared", "informative", "`grande`", "más de 2000", "docs/plan.docx"} {
		if !strings.Contains(r.Detail, want) {
			t.Errorf("el detalle no contiene %q: %s", want, r.Detail)
		}
	}
}

// H-149: una entrada de sdd.legacy_sources que no existe sí es un aviso, con su remedio, en
// project:legacy_sources; y sin la clave la comprobación no aparece.
func TestLegacySourcesWarnsAMissingEntry(t *testing.T) {
	stubDoctorWorld(t)
	home, root := t.TempDir(), t.TempDir()
	t.Chdir(t.TempDir())
	writeWorkspaceDoctorFile(t, filepath.Join(root, "axiom.yaml"), "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\nsdd:\n  legacy_sources:\n    - ausente\n")

	got := runDoctorChecks(t, doctor.Options{Home: home, Root: root})
	if r := got[doctor.CheckProjectWorkspace]; r.Status != doctor.StatusPass {
		t.Fatalf("workspace = %+v, want pass", r)
	}
	if r := got[doctor.CheckProjectLegacySources]; r.Status != doctor.StatusWarn || r.Remedy == nil || !strings.Contains(r.Detail, "ausente") {
		t.Fatalf("legacy_sources = %+v, want warn con remedio que nombra la entrada", r)
	}

	bare := t.TempDir()
	writeWorkspaceDoctorFile(t, filepath.Join(bare, "axiom.yaml"), "workspace:\n  name: demo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  dev:\n    name: Dev\n    repositories:\n      - path: .\n")
	if r, ok := runDoctorChecks(t, doctor.Options{Home: home, Root: bare})[doctor.CheckProjectLegacySources]; ok {
		t.Fatalf("sin sdd.legacy_sources no hay comprobación: %+v", r)
	}
}
