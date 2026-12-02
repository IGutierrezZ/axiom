package engram

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/model"
)

// assertCaptureOff comprueba que una superficie renderizada con la captura
// apagada pide `capture_prompt: false`, no menciona `mem_save_prompt` ni el
// valor por defecto `true`, y no conserva marcadores.
func assertCaptureOff(t *testing.T, name, rendered string) {
	t.Helper()
	for _, banned := range []string{"mem_save_prompt", "default `true`", "capture_prompt: true", "<!-- capture:", "<!-- /capture:"} {
		if strings.Contains(rendered, banned) {
			t.Errorf("%s con la captura apagada contiene %q", name, banned)
		}
	}
	for _, want := range []string{"capture_prompt: false", "engram.capture_prompts: false"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("%s con la captura apagada no contiene %q", name, want)
		}
	}
}

// Con la captura apagada, todas las superficies que salen del protocolo piden
// `capture_prompt: false` y no mencionan `mem_save_prompt`.
func TestProtocolWithPromptCaptureOff(t *testing.T) {
	assertCaptureOff(t, "full", protocolFull(false))
	assertCaptureOff(t, "slim", protocolSlim(false))
	assertCaptureOff(t, "codex-instructions", codexInstructions(false))
}

// Con la captura activada no queda ningún marcador ni texto de la variante
// apagada: la salida es la de siempre (protocol_test.go la compara byte a byte
// con el activo anterior).
func TestProtocolWithPromptCaptureOnHasNoMarkers(t *testing.T) {
	for name, rendered := range map[string]string{
		"full": protocolFull(true), "slim": protocolSlim(true), "codex-instructions": codexInstructions(true),
	} {
		if strings.Contains(rendered, "capture:") || strings.Contains(rendered, "engram.capture_prompts") {
			t.Errorf("%s con la captura activada conserva la variante apagada o un marcador", name)
		}
	}
}

// protocolFor elige la variante según InjectOptions, tanto en la sección
// reducida (Claude Code con Engram reciente) como en la completa.
func TestProtocolForHonoursDisablePromptCapture(t *testing.T) {
	off := InjectOptions{Version: "engram 3.7.2", DisablePromptCapture: true}
	assertCaptureOff(t, "claude slim", protocolFor(model.AgentClaudeCode, off))
	assertCaptureOff(t, "opencode full", protocolFor(model.AgentOpenCode, off))

	on := InjectOptions{Version: "engram 3.7.2"}
	if got := protocolFor(model.AgentClaudeCode, on); got != protocolSlim(true) {
		t.Fatal("sin DisablePromptCapture la sección debe ser la de siempre")
	}
}

// La inyección en un proyecto con la captura apagada escribe en el fichero de
// instrucciones del agente la variante apagada.
func TestInjectWorkspaceWritesPromptCaptureOffProtocol(t *testing.T) {
	mockEngramLookPath(t, "", "not found")
	workspace := t.TempDir()
	a := claudeAdapter()
	if _, err := InjectWorkspaceWithOptions(workspace, a, InjectOptions{DisablePromptCapture: true}); err != nil {
		t.Fatalf("InjectWorkspaceWithOptions() error = %v", err)
	}
	raw, err := os.ReadFile(a.SystemPromptFile(workspace))
	if err != nil {
		t.Fatalf("leer el fichero de instrucciones: %v", err)
	}
	assertCaptureOff(t, "CLAUDE.md del proyecto", string(raw))

	// Volver a activarla en el siguiente sync restaura la variante de siempre.
	if _, err := InjectWorkspaceWithOptions(workspace, a, InjectOptions{}); err != nil {
		t.Fatalf("InjectWorkspaceWithOptions() error = %v", err)
	}
	raw, err = os.ReadFile(a.SystemPromptFile(workspace))
	if err != nil {
		t.Fatalf("leer el fichero de instrucciones: %v", err)
	}
	if !strings.Contains(string(raw), "mem_save_prompt") || strings.Contains(string(raw), "engram.capture_prompts: false") {
		t.Fatal("al reactivar la captura el protocolo debe volver a la variante de siempre")
	}
}

// El aviso de los hooks del plugin de Antigravity sigue la captura de prompts:
// apagada, no pide cargar mem_save_prompt; activada, es el de siempre.
func TestAntigravityHooksHonourPromptCapture(t *testing.T) {
	home := t.TempDir()
	hooksPath := filepath.Join(home, ".gemini", "antigravity-cli", "plugins", "axiom-engram", "hooks.json")
	readHooks := func() string {
		t.Helper()
		raw, err := os.ReadFile(hooksPath)
		if err != nil {
			t.Fatalf("leer hooks.json: %v", err)
		}
		return string(raw)
	}

	if _, err := InjectWithOptions(home, antigravityAdapter(), InjectOptions{DisablePromptCapture: true}); err != nil {
		t.Fatalf("InjectWithOptions(captura apagada) error = %v", err)
	}
	off := readHooks()
	if strings.Contains(off, "mem_save_prompt") {
		t.Fatalf("con la captura apagada hooks.json menciona mem_save_prompt:\n%s", off)
	}
	for _, want := range []string{"mem_capture_passive, mem_update", "optional mem_review"} {
		if !strings.Contains(off, want) {
			t.Errorf("con la captura apagada hooks.json no contiene %q:\n%s", want, off)
		}
	}

	if _, err := InjectWithOptions(home, antigravityAdapter(), InjectOptions{}); err != nil {
		t.Fatalf("InjectWithOptions(captura activada) error = %v", err)
	}
	if on := readHooks(); on != string(antigravityEngramHooksJSON(true)) || !strings.Contains(on, "mem_capture_passive, mem_save_prompt, mem_update") {
		t.Fatalf("con la captura activada hooks.json debe ser el de siempre:\n%s", on)
	}
}
