package assets

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// planningArtifactFunc extrae del workflow real la función de bash que decide qué
// ficheros son artefactos de planificación (los que dejan omitir las pruebas).
var planningArtifactFunc = regexp.MustCompile(`(?s)is_planning_artifact\(\) \{.*?\n\s*\}\n`)

// H-172: una PR que solo toca documentos ODD no puede omitir `Go Format` ni
// `Unit Tests`, porque las guardas transversales (TestRepositoryLegacyIDResidues,
// entre otras) leen `odd/`. Se ejecuta la función tal como está en ci.yml.
func TestCIPlanningArtifactsLeaveOutODDDocuments(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("la función se comprueba con el bash de Linux; el de Windows puede ser el de WSL")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash no está disponible")
	}
	data, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	fn := planningArtifactFunc.FindString(string(data))
	if fn == "" {
		t.Fatal("ci.yml no declara la función is_planning_artifact del job changes")
	}

	cases := map[string]bool{
		"odd/tasks/demo.md":                   false,
		"odd/context/demo/work-item.md":       false,
		"openspec/changes/demo/proposal.md":   true,
		"openspec/specs/demo/spec.md":         true,
		"openspec/changes/archive/x/tasks.md": true,
		"docs/plan/backlog.md":                true,
		"docs/usage.md":                       false,
		"internal/assets/assets.go":           false,
	}
	for path, want := range cases {
		cmd := exec.Command(bash, "-c", fn+`is_planning_artifact "$1"`, "bash", path)
		out, err := cmd.CombinedOutput()
		got := err == nil
		if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
			t.Fatalf("bash %s: %v\n%s", path, err, out)
		}
		if got != want {
			t.Errorf("is_planning_artifact %s = %v, se esperaba %v (%s)", path, got, want, strings.TrimSpace(string(out)))
		}
	}
}
