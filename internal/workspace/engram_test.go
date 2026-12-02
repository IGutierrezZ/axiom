package workspace

import (
	"strings"
	"testing"
)

// `engram.capture_prompts` vale true sin declarar y se lee tal cual cuando se
// declara.
func TestPromptCaptureIsLoaded(t *testing.T) {
	cases := map[string]struct {
		blocks string
		want   bool
	}{
		"sin bloque":          {blocks: "", want: true},
		"bloque sin la clave": {blocks: "engram: {}\n", want: true},
		"true":                {blocks: "engram:\n  capture_prompts: true\n", want: true},
		"false":               {blocks: "engram:\n  capture_prompts: false\n", want: false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := ParseConfig([]byte(declarationsBase + tc.blocks))
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			if got := cfg.PromptCaptureEnabled(); got != tc.want {
				t.Fatalf("PromptCaptureEnabled() = %v, se esperaba %v", got, tc.want)
			}
		})
	}
}

// Sin configuración la captura sigue como siempre.
func TestPromptCaptureWithoutConfig(t *testing.T) {
	var cfg *WorkspaceConfig
	if !cfg.PromptCaptureEnabled() {
		t.Fatal("sin configuración la captura debe seguir activada")
	}
}

// Un valor que no es booleano es un error de configuración que nombra la clave.
func TestPromptCaptureRejectsNonBool(t *testing.T) {
	_, err := ParseConfig([]byte(declarationsBase + "engram:\n  capture_prompts: quizá\n"))
	wantErrorContains(t, err, "capture_prompts")
}

// El bloque `engram:` documentado en axiom.example.yaml carga y apaga la captura.
func TestExampleConfigDocumentsCapturePrompts(t *testing.T) {
	example := readExampleConfig(t)
	cfg, err := ParseConfig([]byte(example + "\nengram:\n  capture_prompts: false\n"))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	if cfg.PromptCaptureEnabled() {
		t.Fatal("con capture_prompts: false la captura debe quedar apagada")
	}
	if !strings.Contains(example, "#   capture_prompts: false") {
		t.Error("axiom.example.yaml debe documentar engram.capture_prompts")
	}
}
