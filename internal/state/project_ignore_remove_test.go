package state

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// RemoveProjectIgnored deshace lo que añadió EnsureProjectStateIgnored y deja
// el contenido previo del fichero.
func TestRemoveProjectIgnoredRestoresTheExcludeFile(t *testing.T) {
	gitAvailable(t)
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	exclude := filepath.Join(root, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("*.secreto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EnsureProjectStateIgnored(root); err != nil {
		t.Fatal(err)
	}

	path, removed, err := RemoveProjectIgnored(root, ".gates.lock")
	if err != nil {
		t.Fatalf("RemoveProjectIgnored() = %v", err)
	}
	if path != exclude || len(removed) != 2 {
		t.Fatalf("path=%q removed=%v, want %q y las dos líneas", path, removed, exclude)
	}
	if got := string(readBytes(t, exclude)); got != "*.secreto\n" {
		t.Errorf("info/exclude = %q, want el contenido previo", got)
	}
	if gitIgnored(t, root, ".axiom/state.json") {
		t.Error("git sigue ignorando el estado tras retirarlo")
	}

	// Segunda llamada: nada que retirar.
	path, removed, err = RemoveProjectIgnored(root, ".gates.lock")
	if err != nil || path != "" || len(removed) != 0 {
		t.Fatalf("la segunda llamada debe ser un no-op: path=%q removed=%v err=%v", path, removed, err)
	}
}

// La cabecera se queda mientras otro proyecto del mismo repositorio use sus patrones.
func TestRemoveProjectIgnoredKeepsTheEntriesOfOtherProjectsInTheRepository(t *testing.T) {
	gitAvailable(t)
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	first := filepath.Join(repo, "servicios", "api")
	second := filepath.Join(repo, "servicios", "web")
	for _, dir := range []string{first, second} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := EnsureProjectStateIgnored(dir); err != nil {
			t.Fatal(err)
		}
	}

	if _, _, err := RemoveProjectIgnored(first, ".gates.lock"); err != nil {
		t.Fatal(err)
	}

	if gitIgnored(t, repo, "servicios/api/.axiom/state.json") {
		t.Error("el estado del primer proyecto debe dejar de ignorarse")
	}
	if !gitIgnored(t, repo, "servicios/web/.axiom/state.json") {
		t.Error("el estado del segundo proyecto debe seguir ignorado")
	}
	if got := string(readBytes(t, filepath.Join(repo, ".git", "info", "exclude"))); !strings.Contains(got, excludeHeader) {
		t.Errorf("la cabecera debe quedarse mientras queden patrones de Axiom:\n%s", got)
	}

	if _, _, err := RemoveProjectIgnored(second, ".gates.lock"); err != nil {
		t.Fatal(err)
	}
	if got := string(readBytes(t, filepath.Join(repo, ".git", "info", "exclude"))); strings.Contains(got, excludeHeader) || strings.Contains(got, ".axiom") {
		t.Errorf("sin proyectos que los usen, debe desaparecer todo lo de Axiom:\n%s", got)
	}
}

func TestRemoveProjectIgnoredOutsideGitDoesNothing(t *testing.T) {
	path, removed, err := RemoveProjectIgnored(t.TempDir(), ".gates.lock")
	if err != nil || path != "" || len(removed) != 0 {
		t.Fatalf("fuera de git no hay nada que retirar: path=%q removed=%v err=%v", path, removed, err)
	}
}

// ensureAllProjectIgnored escribe los tres grupos de líneas que Axiom añade para un proyecto: estado,
// contexto importado y cerrojo de compuertas.
func ensureAllProjectIgnored(t *testing.T, root string) {
	t.Helper()
	if err := EnsureProjectStateIgnored(root); err != nil {
		t.Fatal(err)
	}
	if err := EnsureChangeContextIgnored(root); err != nil {
		t.Fatal(err)
	}
	if err := EnsureGatesLockIgnored(root, ".gates.lock"); err != nil {
		t.Fatal(err)
	}
}

// H-83: la desinstalación deja `info/exclude` como estaba, también sin las líneas del contexto
// importado y de `.gates.lock` ni sus cabeceras.
func TestRemoveProjectIgnoredRestoresContextAndGatesLockLines(t *testing.T) {
	gitAvailable(t)
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	exclude := filepath.Join(root, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("*.secreto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ensureAllProjectIgnored(t, root)

	path, removed, err := RemoveProjectIgnored(root, ".gates.lock")
	if err != nil {
		t.Fatalf("retirar las exclusiones = %v", err)
	}
	if path != exclude || len(removed) != 7 {
		t.Fatalf("path=%q removed=%v, want %q y las siete líneas", path, removed, exclude)
	}
	if got := string(readBytes(t, exclude)); got != "*.secreto\n" {
		t.Errorf("info/exclude = %q, want el contenido previo", got)
	}
	for _, rel := range []string{"odd/context/f/work-item.md", "openspec/changes/c/context/work-item.md", "openspec/changes/c/.gates.lock"} {
		if gitIgnored(t, root, rel) {
			t.Errorf("git sigue ignorando %s tras desinstalar", rel)
		}
	}

	path, removed, err = RemoveProjectIgnored(root, ".gates.lock")
	if err != nil || path != "" || len(removed) != 0 {
		t.Fatalf("la segunda llamada debe ser un no-op: path=%q removed=%v err=%v", path, removed, err)
	}
}

// `.gates.lock` es global al repositorio y la cabecera del contexto puede ser de otro workspace: se
// quedan mientras otro proyecto del repositorio siga teniendo líneas de Axiom, aunque solo sean de
// contexto.
func TestRemoveProjectIgnoredKeepsSharedLinesWhileAnotherProjectUsesThem(t *testing.T) {
	gitAvailable(t)
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	exclude := filepath.Join(repo, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("*.secreto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	api := filepath.Join(repo, "servicios", "api")
	web := filepath.Join(repo, "servicios", "web")
	for _, dir := range []string{api, web} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ensureAllProjectIgnored(t, api)
	// El segundo proyecto no tiene estado (instalación global): solo contexto y compuertas.
	if err := EnsureChangeContextIgnored(web); err != nil {
		t.Fatal(err)
	}

	if _, _, err := RemoveProjectIgnored(api, ".gates.lock"); err != nil {
		t.Fatal(err)
	}
	if gitIgnored(t, repo, "servicios/api/odd/context/f/work-item.md") {
		t.Error("el contexto del proyecto desinstalado debe dejar de ignorarse")
	}
	if !gitIgnored(t, repo, "servicios/web/odd/context/f/work-item.md") {
		t.Error("el contexto del otro proyecto debe seguir ignorado")
	}
	if !gitIgnored(t, repo, "servicios/web/openspec/changes/c/.gates.lock") {
		t.Error(".gates.lock debe seguir ignorado mientras otro proyecto use Axiom en el repositorio")
	}
	got := string(readBytes(t, exclude))
	if strings.Contains(got, excludeHeader) {
		t.Errorf("sin líneas de estado debe desaparecer su cabecera:\n%s", got)
	}
	if !strings.Contains(got, contextExcludeHeader) || !strings.Contains(got, gatesLockExcludeHeader) {
		t.Errorf("las cabeceras del contexto y de compuertas deben quedarse:\n%s", got)
	}

	if _, _, err := RemoveProjectIgnored(web, ".gates.lock"); err != nil {
		t.Fatal(err)
	}
	if got := string(readBytes(t, exclude)); got != "*.secreto\n" {
		t.Errorf("sin proyectos que las usen, info/exclude = %q, want el contenido previo", got)
	}
}
