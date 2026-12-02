package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// minVersionProject crea un proyecto con `axiom.min_version` (vacío: sin la clave)
// y devuelve su carpeta.
func minVersionProject(t *testing.T, minVersion string) string {
	t.Helper()
	dir := t.TempDir()
	config := "workspace:\n  name: ejemplo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  core:\n    name: Core\n    repositories:\n      - path: .\n"
	if minVersion != "" {
		config += "axiom:\n  min_version: " + minVersion + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func failingGetwd() (string, error) { return "", errors.New("sin directorio actual") }

// Una orden que escribe se bloquea con un binario más antiguo que la mínima, y el
// mensaje dice qué versión exige el proyecto, cuál se tiene y cómo actualizar.
func TestMinVersionGateBlocksWritingCommands(t *testing.T) {
	dir := minVersionProject(t, `"3.12.0"`)
	commands := [][]string{
		{"sdd", "gate", "record", "--cwd", dir, "--change", "c", "--gate", "spec", "--decision", "approved"},
		{"sdd", "kickoff", "seal", "--cwd=" + dir},
		{"branch", "ensure", "--cwd", dir, "--change", "c"},
		{"archive", "integrate", "--odd", "f", "--cwd", dir},
		{"sync", "--scope=workspace", "-cwd", dir},
		{"change", "start", "--from", "123", "--cwd", dir},
		{"init", "--path", dir},
	}
	for _, args := range commands {
		t.Run(strings.Join(args[:2], " "), func(t *testing.T) {
			err := CheckMinVersion(args, "v3.11.0", failingGetwd)
			if err == nil {
				t.Fatal("la orden debía bloquearse")
			}
			want := "este proyecto exige Axiom ≥ 3.12.0; tienes v3.11.0; ejecuta `axiom upgrade`"
			if err.Error() != want {
				t.Fatalf("mensaje = %q, se esperaba %q", err.Error(), want)
			}
		})
	}
}

// Las órdenes exentas funcionan con un binario antiguo: información, diagnóstico,
// actualización, el panel y las subórdenes de solo lectura.
func TestMinVersionGateLetsExemptCommandsRun(t *testing.T) {
	dir := minVersionProject(t, `"3.12.0"`)
	getwd := func() (string, error) { return dir, nil }
	commands := [][]string{
		{"version"}, {"--version"}, {"-v"}, {"help"}, {"--help"}, {"-h"},
		{"upgrade"}, {"update"}, {"doctor"}, {"ui"},
		{"sdd", "status", "--cwd", dir, "--json"},
		{"sdd-status", "--cwd", dir},
		{"sdd", "gate", "show", "--cwd", dir},
		{"sdd", "kickoff", "show", "--cwd", dir},
		{"sdd", "archive-check", "--cwd", dir},
		{"workspace", "validate"},
		{"workspace", "context", "--cwd", dir},
		{"branch", "status", "--cwd", dir},
		{"branch", "scope", "--cwd", dir, "--change", "c"},
		{"branch", "guard", "--agent", "claude-code"},
		{"project", "list"},
		{"role", "list"}, {"role", "status"},
		{"handoff", "show"}, {"handoff", "validate"},
		{"change", "start", "--cwd", dir, "--json"},
		{"sdd", "gate", "record", "--help"},
	}
	for _, args := range commands {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			if err := CheckMinVersion(args, "v3.11.0", getwd); err != nil {
				t.Fatalf("la orden exenta se bloqueó: %v", err)
			}
		})
	}
}

// Sin `--cwd` ni `--path`, la puerta mira el directorio actual.
func TestMinVersionGateUsesTheWorkingDirectory(t *testing.T) {
	dir := minVersionProject(t, `"3.12.0"`)
	err := CheckMinVersion([]string{"sdd", "publish", "--change", "c"}, "v3.11.0", func() (string, error) { return dir, nil })
	if err == nil {
		t.Fatal("la orden debía bloquearse con el proyecto del directorio actual")
	}
}

// Un binario igual o más nuevo que la mínima, o `dev`, no se bloquea; tampoco un
// proyecto sin la clave, una carpeta sin proyecto ni una configuración que no carga
// (la propia orden informa de ella).
func TestMinVersionGateLetsCompliantBinariesRun(t *testing.T) {
	required := minVersionProject(t, `"3.12.0"`)
	for _, binary := range []string{"v3.12.0", "v3.12.5", "v4.0.0", "dev"} {
		if err := CheckMinVersion([]string{"sdd", "publish", "--cwd", required}, binary, failingGetwd); err != nil {
			t.Errorf("binario %s: %v", binary, err)
		}
	}
	for name, dir := range map[string]string{
		"sin la clave":   minVersionProject(t, ""),
		"sin proyecto":   t.TempDir(),
		"clave inválida": minVersionProject(t, "pronto"),
	} {
		if err := CheckMinVersion([]string{"sdd", "publish", "--cwd", dir}, "v1.0.0", failingGetwd); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := CheckMinVersion([]string{"sdd", "publish"}, "v1.0.0", failingGetwd); err != nil {
		t.Errorf("sin directorio actual la puerta no decide: %v", err)
	}
}
