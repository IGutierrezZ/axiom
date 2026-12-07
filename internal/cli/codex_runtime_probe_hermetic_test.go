package cli

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/codex"
)

// TestMainPinsCodexRuntimeVersionProbe fija el valor por defecto de TestMain (gentle-ai
// eb55b120): las pruebas de install y sync no deben depender de que la máquina tenga un
// codex que funcione.
func TestMainPinsCodexRuntimeVersionProbe(t *testing.T) {
	if err := codex.ValidateGPT56Runtime(); err != nil {
		t.Fatalf("TestMain debe fijar una versión admitida del runtime de Codex; ValidateGPT56Runtime() = %v", err)
	}
}
