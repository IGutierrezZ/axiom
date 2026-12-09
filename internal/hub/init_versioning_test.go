package hub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// skipInsideGit salta la prueba si dir ya está dentro de un repositorio git: entonces la
// spec sí estaría versionada y el aviso no aplica.
func skipInsideGit(t *testing.T, dir string) {
	t.Helper()
	for current := dir; ; {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			t.Skipf("el directorio temporal %s está dentro de un repositorio git", dir)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return
		}
		current = parent
	}
}

// H-02: un alta multirepo que deja la spec en una carpeta que no está en ningún repositorio
// git lo avisa: la spec quedaría fuera de git y nadie más la vería.
func TestInitMultirepoWarnsWhenTheSpecIsNotVersioned(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	skipInsideGit(t, master)

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if !notesContain(res.Notes, "no está en ningún repositorio git") {
		t.Errorf("faltaba el aviso de spec sin versionar en las notas: %q", res.Notes)
	}
}

// H-02: con el repositorio de specs propio ya versionado no hay aviso.
func TestInitMultirepoDoesNotWarnWhenTheSpecsRepositoryIsVersioned(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	if err := os.MkdirAll(filepath.Join(master, "repo-specs", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if notesContain(res.Notes, "no está en ningún repositorio git") {
		t.Errorf("con el repositorio de specs versionado no debía avisarse: %q", res.Notes)
	}
}

// H-02: un alta multirepo sin repositorio de specs ni roles lista los repositorios git que
// cuelgan de la carpeta maestra y propone la orden que los declara.
func TestInitMultirepoListsTheGitRepositoriesFound(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	for _, dir := range []string{"repo-api/.git", "repo-web/.git", "repo-specs/.git", "documentos", ".oculto/.git"} {
		if err := os.MkdirAll(filepath.Join(master, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	res, err := NewInitializer(nil, nil).Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo"})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	var listing string
	for _, note := range res.Notes {
		if strings.Contains(note, "repositorios git") && strings.Contains(note, "--specs-repo") {
			listing = note
		}
	}
	if listing == "" {
		t.Fatalf("faltaba la nota con los repositorios git encontrados: %q", res.Notes)
	}
	for _, want := range []string{"repo-api", "repo-web", "repo-specs", "--role"} {
		if !strings.Contains(listing, want) {
			t.Errorf("la nota no nombra %q: %s", want, listing)
		}
	}
	for _, unwanted := range []string{"documentos", ".oculto"} {
		if strings.Contains(listing, unwanted) {
			t.Errorf("la nota no debía nombrar %q: %s", unwanted, listing)
		}
	}
}

// H-02: con el repositorio de specs y los roles declarados no se listan repositorios.
func TestInitMultirepoWithSpecsAndRolesDoesNotListRepositories(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	for _, dir := range []string{"repo-backend/.git", "repo-frontend/.git", "repo-specs/.git"} {
		if err := os.MkdirAll(filepath.Join(master, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	res, err := NewInitializer(nil, nil).Init(InitOptions{
		Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Roles: multirepoRoles(),
	})
	if err != nil {
		t.Fatalf("Init multirepo falló: %v", err)
	}
	if notesContain(res.Notes, "repositorios git encontrados") {
		t.Errorf("con specs y roles declarados no debía listarse nada: %q", res.Notes)
	}
}

// H-02: la orden que propone la nota con repositorio de specs (repetir el alta con --force y los
// roles) declara los roles sobre el mismo repositorio de specs.
func TestInitMultirepoSuggestedCommandDeclaresTheRoles(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	for _, dir := range []string{"repo-backend/.git", "repo-frontend/.git", "repo-specs/.git"} {
		if err := os.MkdirAll(filepath.Join(master, filepath.FromSlash(dir)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ini := NewInitializer(nil, nil)
	first, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs"})
	if err != nil {
		t.Fatalf("primer alta: %v", err)
	}
	if !notesContain(first.Notes, "--force --role") {
		t.Fatalf("faltaba la orden con --force en las notas: %q", first.Notes)
	}

	second, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Force: true, Roles: multirepoRoles()})
	if err != nil {
		t.Fatalf("la orden propuesta falló: %v", err)
	}
	data, err := os.ReadFile(second.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "repo-backend") || !strings.Contains(string(data), "repo-frontend") {
		t.Errorf("el axiom.yaml regenerado no declara los roles:\n%s", data)
	}
}

// La re-alta sin roles sobre una maestra con puntero conserva el axiom.yaml: la nota no propone
// repetirla con --force (regeneraría el fichero y perdería sus roles). Si el fichero no declara roles
// de código, pide editar su bloque roles:; si ya los declara, no hay nota de repositorios.
func TestInitMultirepoReRunKeepingTheConfigDoesNotProposeForce(t *testing.T) {
	newMaster := func(t *testing.T) string {
		master := filepath.Join(t.TempDir(), "maestra")
		for _, dir := range []string{"repo-backend/.git", "repo-frontend/.git", "repo-specs/.git"} {
			if err := os.MkdirAll(filepath.Join(master, filepath.FromSlash(dir)), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		return master
	}
	t.Run("sin roles de código", func(t *testing.T) {
		master := newMaster(t)
		ini := NewInitializer(nil, nil)
		if _, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs"}); err != nil {
			t.Fatalf("primer alta: %v", err)
		}
		again, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs"})
		if err != nil {
			t.Fatalf("re-alta: %v", err)
		}
		if notesContain(again.Notes, "--force --role") {
			t.Errorf("la re-alta que conserva el axiom.yaml no debía proponer --force: %q", again.Notes)
		}
		if !notesContain(again.Notes, "repositorios git encontrados") || !notesContain(again.Notes, "roles:") {
			t.Errorf("la nota debía listar los repositorios y pedir editar roles: %q", again.Notes)
		}
	})
	t.Run("con roles de código", func(t *testing.T) {
		master := newMaster(t)
		ini := NewInitializer(nil, nil)
		if _, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs", Roles: multirepoRoles()}); err != nil {
			t.Fatalf("primer alta: %v", err)
		}
		again, err := ini.Init(InitOptions{Path: master, Name: "Multi", Topology: "multirepo", SpecsRepository: "repo-specs"})
		if err != nil {
			t.Fatalf("re-alta: %v", err)
		}
		if notesContain(again.Notes, "repositorios git encontrados") {
			t.Errorf("con roles ya declarados no debía haber nota de repositorios: %q", again.Notes)
		}
	})
}
