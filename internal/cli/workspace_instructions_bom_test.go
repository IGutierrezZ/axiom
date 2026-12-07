package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

const utf8BOM = "\xEF\xBB\xBF"

// assertSingleLeadingBOM falla si path no empieza por exactamente una BOM UTF-8.
func assertSingleLeadingBOM(t *testing.T, path string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("no se pudo leer %s: %v", path, err)
	}
	if !bytes.HasPrefix(raw, []byte(utf8BOM)) || bytes.Count(raw, []byte(utf8BOM)) != 1 {
		t.Fatalf("%s debe conservar una sola BOM al principio:\n%q", path, raw)
	}
}

// Un opencode.json del proyecto guardado con BOM (Bloc de notas, PowerShell 5.1) se
// fusiona en vez de rechazarse: conserva las instrucciones y claves del usuario,
// añade la de Axiom y mantiene su BOM. Solo persona: el componente sdd fija
// default_agent con opencodedefault, que vuelve a codificar el documento entero.
func TestWorkspaceOpenCodeInstructionsAcceptUTF8BOM(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	settingsPath := filepath.Join(workspace, "opencode.json")
	mustWriteFile(t, settingsPath, []byte(utf8BOM+`{"instructions":["CONTRIBUTING.md"],"user":"kept"}`))

	if _, err := RunInstall([]string{"--scope", "workspace", "--agent", "opencode", "--component", "persona"}, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}

	if got := instructionsOf(t, settingsPath); !slices.Equal(got, []string{"CONTRIBUTING.md", ".opencode/axiom.md"}) {
		t.Errorf("instructions = %v, quiero [CONTRIBUTING.md .opencode/axiom.md]", got)
	}
	if got := readJSONObject(t, settingsPath)["user"]; got != "kept" {
		t.Errorf("se perdió la clave del usuario: %v", got)
	}
	assertSingleLeadingBOM(t, settingsPath)
}

// Lo mismo para context.fileName de .gemini/settings.json.
func TestWorkspaceGeminiContextFileAcceptsUTF8BOM(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	_, workspace, _ := footprintEnv(t)
	settingsPath := filepath.Join(workspace, ".gemini", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	mustWriteFile(t, settingsPath, []byte(utf8BOM+`{"context":{"fileName":["TEAM.md"]},"user":"kept"}`))

	if _, err := RunInstall([]string{"--scope", "workspace", "--agent", "gemini-cli"}, macOSDetectionResult()); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}

	if got := contextFileNamesOf(t, settingsPath); !slices.Equal(got, []string{"TEAM.md", ".gemini/AXIOM.md"}) {
		t.Errorf("context.fileName = %v, quiero [TEAM.md .gemini/AXIOM.md]", got)
	}
	if got := readJSONObject(t, settingsPath)["user"]; got != "kept" {
		t.Errorf("se perdió la clave del usuario: %v", got)
	}
	assertSingleLeadingBOM(t, settingsPath)
}
