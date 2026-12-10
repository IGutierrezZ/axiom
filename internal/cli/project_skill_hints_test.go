package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// seedStackProject deja en workspace un axiom.yaml multirepo cuyos roles declaran
// un stack sin Go, y un repositorio de rol con skills propias sin declarar.
func seedStackProject(t *testing.T, workspace, skillRoots string) {
	t.Helper()
	config := `workspace:
  name: "Sintetico"
  topology: "multirepo"
  specs_repository: "Specs"
` + skillRoots + `roles:
  frontend:
    name: "Front"
    repositories:
      - path: "Front"
    tech: ["angular", "typescript"]
  backend:
    name: "Back"
    repositories:
      - path: "Back"
    tech: ["dotnet"]
`
	mustWriteFile(t, filepath.Join(workspace, "axiom.yaml"), []byte(config))
	for _, dir := range []string{"Specs", "Back"} {
		if err := os.MkdirAll(filepath.Join(workspace, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWriteFile(t, filepath.Join(workspace, "Front", ".github", "skills", "front-tests", "SKILL.md"), skillDoc("front-tests"))
}

// skillDoc es un SKILL.md mínimo con el nombre dado. Cada skill de un fixture lleva
// un nombre propio: la nota omite las carpetas cuyas skills ya indexa el registro
// por nombre (H-99), así que un nombre repetido cuenta como copia.
func skillDoc(name string) []byte {
	return []byte("---\nname: " + name + "\n---\n")
}

// H-09: setup en un proyecto cuyos roles no declaran Go no instala go-testing y
// ofrece declarar en skill_roots las skills que el proyecto ya tiene.
func TestSetupSkipsStackSkillsAndOffersSkillRoots(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "")

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}

	skillsDir := filepath.Join(workspace, ".claude", "skills")
	if _, err := os.Stat(filepath.Join(skillsDir, "skill-creator", "SKILL.md")); err != nil {
		t.Fatalf("las skills que no son de stack se siguen instalando: %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, "go-testing")); !os.IsNotExist(err) {
		t.Fatalf("go-testing no debe instalarse en un stack sin Go (stat err = %v)", err)
	}
	note := strings.Join(result.Execution.ManualActions, "\n")
	want := filepath.ToSlash(filepath.Join("Front", ".github", "skills"))
	if !strings.Contains(note, "skill_roots") || !strings.Contains(note, want) {
		t.Fatalf("falta la nota de skill_roots con %s en ManualActions:\n%s", want, note)
	}

	// Un sync posterior conserva el filtro (la selección persistida no lleva skills
	// explícitas) y repite la nota.
	sync, err := RunSync([]string{"--scope", "workspace"})
	if err != nil {
		t.Fatalf("RunSync() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(skillsDir, "go-testing")); !os.IsNotExist(err) {
		t.Fatalf("sync no debe instalar go-testing en un stack sin Go (stat err = %v)", err)
	}
	if !strings.Contains(strings.Join(sync.Execution.ManualActions, "\n"), want) {
		t.Fatalf("sync debe repetir la nota de skill_roots:\n%v", sync.Execution.ManualActions)
	}
}

// C3: la nota también mira las entradas de repositories: y, en multirepo, los
// repositorios git de la maestra que no se declaran (el SDD previo de una
// migración). En esos repositorios skills/ no la indexa el registro.
func TestSetupOffersSkillRootsFromEveryProjectRepository(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "")
	config, err := os.ReadFile(filepath.Join(workspace, "axiom.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, filepath.Join(workspace, "axiom.yaml"), append(config, []byte("repositories:\n  - path: \"Tools\"\n")...))
	mustWriteFile(t, filepath.Join(workspace, "Tools", "skills", "lint", "SKILL.md"), skillDoc("lint"))
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".agents", "skills", "dominio", "SKILL.md"), skillDoc("dominio"))
	if err := os.MkdirAll(filepath.Join(workspace, "Legacy", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Una carpeta sin .git no es un repositorio: no se propone.
	mustWriteFile(t, filepath.Join(workspace, "Notas", ".agents", "skills", "borrador", "SKILL.md"), skillDoc("borrador"))
	// skills/ de un repositorio de rol ya lo indexa el registro: no se propone.
	mustWriteFile(t, filepath.Join(workspace, "Back", "skills", "api", "SKILL.md"), skillDoc("api"))

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	note := strings.Join(result.Execution.ManualActions, "\n")
	for _, want := range []string{"Front/.github/skills", "Tools/skills", "Legacy/.agents/skills"} {
		if !strings.Contains(note, `"`+want+`"`) {
			t.Fatalf("falta %s en la nota de skill_roots:\n%s", want, note)
		}
	}
	for _, unwanted := range []string{"Notas/", "Back/skills"} {
		if strings.Contains(note, unwanted) {
			t.Fatalf("la nota no debe proponer %s:\n%s", unwanted, note)
		}
	}
}

// C3: el registro lee un solo nivel, así que las skills agrupadas por categorías
// se proponen categoría a categoría, y no la carpeta que las agrupa.
func TestSetupOffersSkillRootsPerCategory(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "  skill_roots: [\"Back/.github/skills/front\"]\n")
	mustWriteFile(t, filepath.Join(workspace, "Back", ".github", "skills", "back", "api", "SKILL.md"), skillDoc("api"))
	mustWriteFile(t, filepath.Join(workspace, "Back", ".github", "skills", "shared", "estilo", "SKILL.md"), skillDoc("estilo"))
	mustWriteFile(t, filepath.Join(workspace, "Back", ".github", "skills", "front", "ui", "SKILL.md"), skillDoc("ui"))
	// Una skill directa con ejemplos anidados no es una categoría.
	mustWriteFile(t, filepath.Join(workspace, "Back", ".claude", "skills", "doc", "SKILL.md"), skillDoc("doc"))
	mustWriteFile(t, filepath.Join(workspace, "Back", ".claude", "skills", "doc", "ejemplo", "SKILL.md"), skillDoc("ejemplo"))

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	note := strings.Join(result.Execution.ManualActions, "\n")
	for _, want := range []string{"Back/.github/skills/back", "Back/.github/skills/shared", "Back/.claude/skills"} {
		if !strings.Contains(note, `"`+want+`"`) {
			t.Fatalf("falta %s en la nota de skill_roots:\n%s", want, note)
		}
	}
	for _, unwanted := range []string{`"Back/.github/skills"`, "Back/.github/skills/front", "Back/.claude/skills/doc"} {
		if strings.Contains(note, unwanted) {
			t.Fatalf("la nota no debe proponer %s:\n%s", unwanted, note)
		}
	}
}

// El registro lee las carpetas de skills de la maestra a un solo nivel: la nota
// propone sus categorías, pero no la carpeta, cuyas skills directas ya se indexan
// (ni las que instala el propio setup en .claude/skills).
func TestSetupOffersSkillRootsForMasterCategories(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "")
	mustWriteFile(t, filepath.Join(workspace, ".github", "skills", "back", "api", "SKILL.md"), skillDoc("api"))
	mustWriteFile(t, filepath.Join(workspace, "skills", "dominio", "reglas", "SKILL.md"), skillDoc("reglas"))
	mustWriteFile(t, filepath.Join(workspace, ".claude", "skills", "doc", "SKILL.md"), skillDoc("doc"))

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	note := strings.Join(result.Execution.ManualActions, "\n")
	for _, want := range []string{".github/skills/back", "skills/dominio"} {
		if !strings.Contains(note, `"`+want+`"`) {
			t.Fatalf("falta %s en la nota de skill_roots:\n%s", want, note)
		}
	}
	for _, unwanted := range []string{`".github/skills"`, `"skills"`, `".claude/skills`} {
		if strings.Contains(note, unwanted) {
			t.Fatalf("la nota no debe proponer %s:\n%s", unwanted, note)
		}
	}
}

// Con la carpeta ya declarada en skill_roots no hay nota.
func TestSetupDoesNotOfferDeclaredSkillRoots(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "  skill_roots: [\"Front/.github/skills\"]\n")

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	if note := strings.Join(result.Execution.ManualActions, "\n"); strings.Contains(note, "skill_roots") {
		t.Fatalf("la carpeta ya está declarada; no debe haber nota:\n%s", note)
	}
}

// H-99: la nota no propone carpetas cuyas skills ya indexa el registro por nombre
// (copias de una raíz declarada) ni una segunda copia de otra carpeta propuesta.
// Una carpeta con al menos una skill nueva se sigue proponiendo.
func TestSetupDoesNotOfferRootsWhoseSkillsAreAlreadyIndexed(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	seedStackProject(t, workspace, "  skill_roots: [\"Legacy/.github/skills/back\"]\n")
	for _, repo := range []string{"Legacy", "Old"} {
		if err := os.MkdirAll(filepath.Join(workspace, repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// Raíz declarada y copias de sus skills en otras carpetas de agente del repositorio.
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".github", "skills", "back", "api", "SKILL.md"), skillDoc("api"))
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".agents", "skills", "api", "SKILL.md"), skillDoc("api"))
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".claude", "skills", "api", "SKILL.md"), skillDoc("api"))
	// Una carpeta con una copia y una skill nueva sí se propone.
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".cursor", "skills", "api", "SKILL.md"), skillDoc("api"))
	mustWriteFile(t, filepath.Join(workspace, "Legacy", ".cursor", "skills", "datos", "SKILL.md"), skillDoc("datos"))
	// Dos carpetas sin declarar con las mismas skills: solo se propone la primera que
	// se examina (.claude antes que .agents).
	mustWriteFile(t, filepath.Join(workspace, "Old", ".claude", "skills", "dominio", "SKILL.md"), skillDoc("dominio"))
	mustWriteFile(t, filepath.Join(workspace, "Old", ".agents", "skills", "dominio", "SKILL.md"), skillDoc("dominio"))

	result, err := RunInstall([]string{"--scope", "workspace", "--agent", "claude-code"}, macOSDetectionResult())
	if err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}
	note := strings.Join(result.Execution.ManualActions, "\n")
	for _, want := range []string{"Front/.github/skills", "Legacy/.cursor/skills", "Old/.claude/skills"} {
		if !strings.Contains(note, `"`+want+`"`) {
			t.Fatalf("falta %s en la nota de skill_roots:\n%s", want, note)
		}
	}
	for _, unwanted := range []string{"Legacy/.agents/skills", "Legacy/.claude/skills", "Old/.agents/skills"} {
		if strings.Contains(note, unwanted) {
			t.Fatalf("la nota no debe proponer %s, cuyas skills ya están indexadas:\n%s", unwanted, note)
		}
	}
}
