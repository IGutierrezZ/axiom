package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/claude"
	"github.com/IGutierrezZ/axiom/v4/internal/backup"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// embeddedWithCapture monta un proyecto monorepo-embedded y añade a su axiom.yaml
// el bloque `engram:` indicado (vacío = sin bloque).
func embeddedWithCapture(t *testing.T, block string) string {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	if block == "" {
		return ws.Master
	}
	path := filepath.Join(ws.Master, "axiom.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, []byte(block)...), 0o644); err != nil {
		t.Fatal(err)
	}
	return ws.Master
}

// La captura solo se apaga en el ámbito de proyecto con `capture_prompts: false`;
// sin clave, sin proyecto o en el ámbito global queda como siempre.
func TestEngramPromptCaptureDisabled(t *testing.T) {
	off := embeddedWithCapture(t, "engram:\n  capture_prompts: false\n")
	on := embeddedWithCapture(t, "engram:\n  capture_prompts: true\n")
	absent := embeddedWithCapture(t, "")

	cases := []struct {
		name  string
		scope InstallScope
		dir   string
		want  bool
	}{
		{"proyecto con false", ScopeWorkspace, off, true},
		{"proyecto con true", ScopeWorkspace, on, false},
		{"proyecto sin la clave", ScopeWorkspace, absent, false},
		{"carpeta sin axiom.yaml", ScopeWorkspace, t.TempDir(), false},
		{"ámbito global", ScopeGlobal, off, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := engramPromptCaptureDisabled(tc.scope, tc.dir); got != tc.want {
				t.Fatalf("engramPromptCaptureDisabled() = %v, se esperaba %v", got, tc.want)
			}
		})
	}
}

// `axiom sync` en un proyecto con `engram.capture_prompts: false` escribe en el
// CLAUDE.md del proyecto el protocolo que pide no capturar prompts.
func TestRunSyncEngramPropagatesPromptCaptureOff(t *testing.T) {
	home := t.TempDir()
	workspace := embeddedWithCapture(t, "engram:\n  capture_prompts: false\n")
	restoreBackupHome := backup.UserHomeDirFn
	backup.UserHomeDirFn = func() (string, error) { return home, nil }
	t.Cleanup(func() { backup.UserHomeDirFn = restoreBackupHome })

	selection := model.Selection{
		Agents:     []model.AgentID{model.AgentClaudeCode},
		Components: []model.ComponentID{model.ComponentEngram},
	}
	if _, err := RunSyncWithSelectionScoped(home, workspace, ScopeWorkspace, selection); err != nil {
		t.Fatalf("RunSyncWithSelectionScoped() error = %v", err)
	}

	promptPath := claude.NewAdapter().SystemPromptFile(componentInjectionDirScoped(home, workspace, ScopeWorkspace, claude.NewAdapter()))
	raw, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatalf("leer el CLAUDE.md del proyecto: %v", err)
	}
	text := string(raw)
	if strings.Contains(text, "mem_save_prompt") || strings.Contains(text, "default `true`") {
		t.Errorf("con capture_prompts: false el protocolo no debe pedir capturar prompts:\n%s", text)
	}
	if !strings.Contains(text, "engram.capture_prompts: false") || !strings.Contains(text, "capture_prompt: false") {
		t.Errorf("el protocolo debe pedir capture_prompt: false:\n%s", text)
	}
}
