package communitytool

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const kiroCodeGraphEntry = `{"mcpServers":{"codegraph":{"type":"stdio","command":"codegraph","args":["serve","--mcp"]}}}`

// Kiro detectado sin el servidor (destino añadido en una versión posterior a la
// instalación de CodeGraph): la conciliación lanza su destino y devuelve el
// mcp.json cambiado, sin avisos.
func TestReconcileNativeCodeGraphTargetsRegistersMissingKiro(t *testing.T) {
	home := t.TempDir()
	mcpPath := filepath.Join(home, ".kiro", "settings", "mcp.json")
	mustWrite(t, mcpPath, `{"mcpServers":{}}`)

	var commands []string
	result, err := ReconcileNativeCodeGraphTargets(home, RunnerFunc(func(name string, args ...string) error {
		commands = append(commands, recordedCommand(name, args))
		mustWrite(t, mcpPath, kiroCodeGraphEntry)
		return nil
	}))
	if err != nil {
		t.Fatalf("ReconcileNativeCodeGraphTargets() error = %v", err)
	}
	if want := []string{"codegraph install --target kiro --location global --yes"}; !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %q, want %q", commands, want)
	}
	if !result.Changed || !reflect.DeepEqual(result.Files, []string{mcpPath}) || len(result.Notes) != 0 {
		t.Fatalf("result = %#v, want changed Kiro mcp.json without notes", result)
	}
}

// Un agente nativo ya cableado no lanza el instalador ni cambia ficheros.
func TestReconcileNativeCodeGraphTargetsSkipsWiredAgents(t *testing.T) {
	home := t.TempDir()
	mustWrite(t, filepath.Join(home, ".kiro", "settings", "mcp.json"), kiroCodeGraphEntry)

	result, err := ReconcileNativeCodeGraphTargets(home, RunnerFunc(func(name string, args ...string) error {
		t.Fatalf("installer ran for a wired agent: %s", recordedCommand(name, args))
		return nil
	}))
	if err != nil || result.Changed || len(result.Notes) != 0 {
		t.Fatalf("result = %#v, err = %v; want no changes", result, err)
	}
}

// Un destino que falla deja un aviso con la orden que lo repara y no impide
// registrar el siguiente; tampoco es un error de sync.
func TestReconcileNativeCodeGraphTargetsFailureIsANoteAndContinues(t *testing.T) {
	home := t.TempDir()
	mustWrite(t, filepath.Join(home, ".kiro", "settings", "mcp.json"), `{"mcpServers":{}}`)
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	claudePath := filepath.Join(home, ".claude.json")

	var commands []string
	result, err := ReconcileNativeCodeGraphTargets(home, RunnerFunc(func(name string, args ...string) error {
		command := recordedCommand(name, args)
		commands = append(commands, command)
		if strings.Contains(command, "--target kiro ") {
			return errors.New("unknown target kiro")
		}
		mustWrite(t, claudePath, `{"mcpServers":{"codegraph":{"command":"codegraph","args":["serve","--mcp"]}}}`)
		return nil
	}))
	if err != nil {
		t.Fatalf("ReconcileNativeCodeGraphTargets() error = %v", err)
	}
	if len(commands) != 2 {
		t.Fatalf("commands = %q, want one per missing target", commands)
	}
	if len(result.Notes) != 1 || !strings.Contains(result.Notes[0], "`codegraph install --target kiro --location global --yes`") || !strings.Contains(result.Notes[0], "unknown target kiro") {
		t.Fatalf("notes = %q, want one Kiro note with the repair command", result.Notes)
	}
	if !result.Changed || !reflect.DeepEqual(result.Files, []string{claudePath}) {
		t.Fatalf("result files = %q, want only the Claude config", result.Files)
	}
}
