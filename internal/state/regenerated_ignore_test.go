package state

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeProjectFiles crea en root los ficheros rels (con `/`) y devuelve sus rutas absolutas.
func writeProjectFiles(t *testing.T, root string, rels ...string) []string {
	t.Helper()
	paths := make([]string, 0, len(rels))
	for _, rel := range rels {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(rel+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths
}

// commitProjectFiles hace que git siga rels en root. Usa `add -f`, como haría el equipo con un
// fichero bajo una carpeta que Axiom ya excluye entera.
func commitProjectFiles(t *testing.T, root string, rels ...string) {
	t.Helper()
	runGit(t, root, append([]string{"add", "-f", "--"}, rels...)...)
	runGit(t, root, "-c", "user.name=Prueba", "-c", "user.email=prueba@ejemplo.invalid", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "equipo")
}

func gitStatusPorcelain(t *testing.T, root string) string {
	t.Helper()
	command := exec.Command("git", "-C", root, "status", "--porcelain", "--untracked-files=all")
	command.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git status: %v\n%s", err, out)
	}
	return string(out)
}

// H-159: lo que Axiom regenera en la raíz de un proyecto ajeno no aparece en `git status`; lo que
// el equipo ya versiona no se excluye y una carpeta con algo versionado no se excluye entera.
func TestEnsureRegeneratedIgnoredHidesWhatAxiomWritesButNotTeamFiles(t *testing.T) {
	gitAvailable(t)
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	writeProjectFiles(t, root, "opencode.json", ".claude/CLAUDE.md", "README.md")
	commitProjectFiles(t, root, "opencode.json", ".claude/CLAUDE.md", "README.md")
	regenerated := []string{
		"opencode.json", ".claude/CLAUDE.md", ".claude/settings.json", ".claude/skills/sdd-apply/SKILL.md",
		".agents/skills/go-testing/SKILL.md", ".axiom-default-agent.json", ".mcp.json",
		".opencode/axiom.md", ".github/agents/sdd-apply.agent.md",
	}
	paths := writeProjectFiles(t, root, regenerated...)
	// Fuera de la raíz y en `.axiom/` no se excluye nada.
	paths = append(paths, filepath.Join(filepath.Dir(root), "ajeno.json"), filepath.Join(root, ".axiom", "inbox", "x.md"))

	if err := EnsureRegeneratedIgnored(root, paths); err != nil {
		t.Fatalf("EnsureRegeneratedIgnored() = %v", err)
	}

	if status := gitStatusPorcelain(t, root); status != "" {
		t.Errorf("git status debe quedar limpio tras excluir lo regenerado:\n%s", status)
	}
	exclude := string(readBytes(t, filepath.Join(root, ".git", "info", "exclude")))
	for _, want := range []string{"\n/.agents/\n", "\n/.opencode/\n", "\n/.axiom-default-agent.json\n", "\n/.mcp.json\n", "\n/.claude/settings.json\n", "\n/.claude/skills/sdd-apply/SKILL.md\n", "\n/.github/agents/sdd-apply.agent.md\n"} {
		if !strings.Contains(exclude, want) {
			t.Errorf("info/exclude no contiene %q:\n%s", strings.TrimSpace(want), exclude)
		}
	}
	for _, unwanted := range []string{"/opencode.json", "/.claude/\n", "/.claude/CLAUDE.md", "/.github/\n", "ajeno.json", ".axiom/"} {
		if strings.Contains(exclude, unwanted) {
			t.Errorf("info/exclude no debe contener %q:\n%s", strings.TrimSpace(unwanted), exclude)
		}
	}
	// Un fichero nuevo del equipo en .github o en .claude sigue apareciendo.
	writeProjectFiles(t, root, ".github/workflows/ci.yml", ".claude/commands/equipo.md")
	if status := gitStatusPorcelain(t, root); !strings.Contains(status, ".github/workflows/ci.yml") || !strings.Contains(status, ".claude/commands/equipo.md") {
		t.Errorf("los ficheros nuevos del equipo deben seguir visibles:\n%s", status)
	}
}

// La exclusión es idempotente, conserva las líneas ajenas y el bloque de otro proyecto del mismo
// repositorio, y un segundo sync con menos rutas no encoge el bloque.
func TestEnsureRegeneratedIgnoredIsIdempotentAndKeepsOtherLines(t *testing.T) {
	gitAvailable(t)
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	exclude := filepath.Join(repo, ".git", "info", "exclude")
	if err := os.WriteFile(exclude, []byte("*.secreto\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(repo, "servicios", "api")
	nestedPaths := writeProjectFiles(t, nested, ".agents/skills/x/SKILL.md")
	if err := EnsureRegeneratedIgnored(nested, nestedPaths); err != nil {
		t.Fatal(err)
	}
	paths := writeProjectFiles(t, repo, ".mcp.json", ".cursor/mcp.json")
	if err := EnsureRegeneratedIgnored(repo, paths); err != nil {
		t.Fatal(err)
	}
	first := readBytes(t, exclude)

	if err := EnsureRegeneratedIgnored(repo, paths); err != nil {
		t.Fatal(err)
	}
	if err := EnsureRegeneratedIgnored(repo, paths[:1]); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, readBytes(t, exclude)) {
		t.Errorf("las llamadas repetidas han cambiado info/exclude:\n%s\n---\n%s", first, readBytes(t, exclude))
	}
	content := string(first)
	if !strings.HasPrefix(content, "*.secreto\n") {
		t.Errorf("se perdió la línea ajena:\n%s", content)
	}
	for _, want := range []string{"/servicios/api/.agents/\n", "/.mcp.json\n", "/.cursor/\n"} {
		if strings.Count(content, want) != 1 {
			t.Errorf("%q debe aparecer una vez:\n%s", strings.TrimSpace(want), content)
		}
	}
	if !gitIgnored(t, repo, "servicios/api/.agents/skills/x/SKILL.md") || gitIgnored(t, repo, ".agents/skills/x/SKILL.md") {
		t.Errorf("el bloque del proyecto anidado debe valer solo para él:\n%s", content)
	}
}

// Cuando git pasa a seguir algo bajo una carpeta excluida entera, el siguiente sync la cambia por
// sus ficheros; un fichero que pasa a versionarse sale del bloque.
func TestEnsureRegeneratedIgnoredDropsWhatGitStartsTracking(t *testing.T) {
	gitAvailable(t)
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	paths := writeProjectFiles(t, root, ".claude/settings.json", ".mcp.json")
	if err := EnsureRegeneratedIgnored(root, paths); err != nil {
		t.Fatal(err)
	}
	writeProjectFiles(t, root, ".claude/CLAUDE.md")
	commitProjectFiles(t, root, ".claude/CLAUDE.md")
	runGit(t, root, "add", "-f", "--", ".mcp.json")

	if err := EnsureRegeneratedIgnored(root, paths[:1]); err != nil {
		t.Fatal(err)
	}

	exclude := string(readBytes(t, filepath.Join(root, ".git", "info", "exclude")))
	if strings.Contains(exclude, "/.claude/\n") || !strings.Contains(exclude, "/.claude/settings.json\n") {
		t.Errorf("la carpeta con algo versionado debe pasar a excluirse fichero a fichero:\n%s", exclude)
	}
	if strings.Contains(exclude, "/.mcp.json") {
		t.Errorf("un fichero que git sigue debe salir del bloque:\n%s", exclude)
	}
}

// H-190: lo que ya no existe en el proyecto sale del bloque, tanto al podarlo como en el siguiente
// sync; lo que sigue existiendo se queda aunque ese sync no lo nombre.
func TestPruneRegeneratedIgnoredDropsWhatNoLongerExists(t *testing.T) {
	gitAvailable(t)
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	paths := writeProjectFiles(t, root, ".codex/config.toml", ".claude/settings.json", ".mcp.json")
	if err := EnsureRegeneratedIgnored(root, paths); err != nil {
		t.Fatal(err)
	}
	exclude := filepath.Join(root, ".git", "info", "exclude")
	if err := os.RemoveAll(filepath.Join(root, ".codex")); err != nil {
		t.Fatal(err)
	}

	excludePath, removed, err := PruneRegeneratedIgnored(root)
	if err != nil {
		t.Fatalf("PruneRegeneratedIgnored() = %v", err)
	}
	content := string(readBytes(t, exclude))
	if strings.Contains(content, "/.codex/") || !strings.Contains(content, "/.claude/\n") || !strings.Contains(content, "/.mcp.json\n") {
		t.Errorf("la poda debe quitar solo /.codex/:\n%s", content)
	}
	if strings.Join(removed, ",") != "/.codex/" || filepath.Base(excludePath) != "exclude" {
		t.Errorf("PruneRegeneratedIgnored() = (%q, %v), quiero (…/info/exclude, [/.codex/])", excludePath, removed)
	}
	if _, removed, err := PruneRegeneratedIgnored(root); err != nil || len(removed) != 0 {
		t.Errorf("una segunda poda no debe quitar nada: %v, %v", removed, err)
	}

	if err := os.Remove(filepath.Join(root, ".mcp.json")); err != nil {
		t.Fatal(err)
	}
	if err := EnsureRegeneratedIgnored(root, paths[1:2]); err != nil {
		t.Fatal(err)
	}
	if content := string(readBytes(t, exclude)); strings.Contains(content, "/.mcp.json") || !strings.Contains(content, "/.claude/\n") {
		t.Errorf("el sync debe quitar lo que ya no existe y conservar lo demás:\n%s", content)
	}
}

// RemoveProjectIgnored retira el bloque entero y deja el fichero como estaba.
func TestRemoveProjectIgnoredRemovesTheRegeneratedBlock(t *testing.T) {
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
	if err := EnsureRegeneratedIgnored(root, writeProjectFiles(t, root, ".agents/skills/x/SKILL.md", ".mcp.json")); err != nil {
		t.Fatal(err)
	}

	_, removed, err := RemoveProjectIgnored(root, ".gates.lock")
	if err != nil {
		t.Fatalf("RemoveProjectIgnored() = %v", err)
	}
	if got := string(readBytes(t, exclude)); got != "*.secreto\n" {
		t.Errorf("info/exclude = %q, quiero el contenido previo", got)
	}
	joined := strings.Join(removed, "\n")
	for _, want := range []string{"/.agents/", "/.mcp.json", "/.axiom/state.json"} {
		if !strings.Contains(joined, want) {
			t.Errorf("removed = %v, falta %s", removed, want)
		}
	}
}

func TestEnsureRegeneratedIgnoredOutsideGitDoesNothing(t *testing.T) {
	root := t.TempDir()
	if err := EnsureRegeneratedIgnored(root, writeProjectFiles(t, root, ".mcp.json")); err != nil {
		t.Fatalf("EnsureRegeneratedIgnored() = %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); !os.IsNotExist(err) {
		t.Errorf("no debe crear nada de git; stat = %v", err)
	}
}
