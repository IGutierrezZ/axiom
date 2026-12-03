package engram

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// El payload del hook de Antigravity va entre comillas simples de shell: un apóstrofo
// no puede cerrar las comillas ni inyectar otra orden (alerta go/unsafe-quoting).
func TestAntigravityPrintCommandEscapesSingleQuotes(t *testing.T) {
	payload := `{"ephemeralMessage":"it's'; touch pwned; echo '"}`
	got := antigravityPrintCommand(payload)
	want := `printf '%s\n' '{"ephemeralMessage":"it'\''s'\''; touch pwned; echo '\''"}'`
	if got != want {
		t.Fatalf("orden escapada:\n got %s\nwant %s", got, want)
	}

	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sin sh para comprobar la orden en un shell POSIX")
	}
	out, err := exec.Command(sh, "-c", got).Output()
	if err != nil {
		t.Fatalf("sh -c %s: %v", got, err)
	}
	if string(out) != payload+"\n" {
		t.Fatalf("el shell imprimió %q, se esperaba el payload intacto %q", out, payload+"\n")
	}
}

// El escapado no cambia los hooks ya instalados: el mensaje actual no lleva apóstrofos,
// así que la orden es byte a byte la de antes.
func TestAntigravityEngramHooksCommandUnchangedWithoutQuotes(t *testing.T) {
	for _, capture := range []bool{true, false} {
		var cfg map[string]map[string][]map[string]string
		if err := json.Unmarshal(antigravityEngramHooksJSON(capture), &cfg); err != nil {
			t.Fatal(err)
		}
		command := cfg["axiom-engram-tools"]["PreInvocation"][0]["command"]
		if !strings.HasPrefix(command, `printf '%s\n' '{"injectSteps":`) || !strings.HasSuffix(command, `}]}'`) {
			t.Fatalf("capture=%v: la orden cambió de forma: %s", capture, command)
		}
		if strings.Contains(command, `'\''`) {
			t.Fatalf("capture=%v: el mensaje actual no lleva apóstrofos y no debería escaparse: %s", capture, command)
		}
	}
}
