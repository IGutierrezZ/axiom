package cli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/communitytool"
)

// Kiro detectado sin el servidor de CodeGraph: sync lo registra (antes solo lo
// hacía `axiom install`) y cuenta el mcp.json como cambiado.
func TestCodeGraphGuidanceSyncStepRegistersMissingNativeTarget(t *testing.T) {
	home := t.TempDir()
	mcpPath := filepath.Join(home, ".kiro", "settings", "mcp.json")
	mustWriteFile(t, mcpPath, []byte(`{"mcpServers":{}}`))

	restoreLookPath := cmdLookPath
	t.Cleanup(func() { cmdLookPath = restoreLookPath })
	cmdLookPath = func(string) (string, error) { return "/bin/codegraph", nil }

	var commands, changed, notes []string
	step := codeGraphGuidanceSyncStep{
		id:      "sync:community-tool:codegraph-guidance",
		homeDir: home,
		runner: communitytool.RunnerFunc(func(name string, args ...string) error {
			commands = append(commands, name+" "+strings.Join(args, " "))
			mustWriteFile(t, mcpPath, []byte(`{"mcpServers":{"codegraph":{"type":"stdio","command":"codegraph","args":["serve","--mcp"]}}}`))
			return nil
		}),
		changedFiles: &changed,
		notes:        &notes,
	}
	if err := step.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if want := []string{"codegraph install --target kiro --location global --yes"}; !reflect.DeepEqual(commands, want) {
		t.Fatalf("commands = %q, want %q", commands, want)
	}
	if len(changed) == 0 || changed[0] != mcpPath || len(notes) != 0 {
		t.Fatalf("changed = %q, notes = %q; want Kiro mcp.json first and no notes", changed, notes)
	}
}

// Un instalador que falla para un destino nativo no rompe sync: deja un aviso.
func TestCodeGraphGuidanceSyncStepNativeTargetFailureIsANote(t *testing.T) {
	home := t.TempDir()
	mcpPath := filepath.Join(home, ".kiro", "settings", "mcp.json")
	mustWriteFile(t, mcpPath, []byte(`{"mcpServers":{}}`))

	restoreLookPath := cmdLookPath
	t.Cleanup(func() { cmdLookPath = restoreLookPath })
	cmdLookPath = func(string) (string, error) { return "/bin/codegraph", nil }

	var notes []string
	step := codeGraphGuidanceSyncStep{
		id:      "sync:community-tool:codegraph-guidance",
		homeDir: home,
		runner:  communitytool.RunnerFunc(func(string, ...string) error { return errors.New("unknown target kiro") }),
		notes:   &notes,
	}
	if err := step.Run(); err != nil {
		t.Fatalf("Run() error = %v, want a note instead", err)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "codegraph install --target kiro --location global --yes") {
		t.Fatalf("notes = %q, want the Kiro repair command", notes)
	}
	content, err := os.ReadFile(mcpPath)
	if err != nil || string(content) != `{"mcpServers":{}}` {
		t.Fatalf("Kiro mcp.json = %s (err %v), want untouched", content, err)
	}
}
