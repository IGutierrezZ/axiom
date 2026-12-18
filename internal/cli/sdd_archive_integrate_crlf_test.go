package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/livespec"
	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
)

// H-226 (ronda 9, F7.8 F4): con core.autocrlf=true en Windows las deltas del cambio y los
// documentos vivos están en CRLF. `axiom sdd archive-integrate` debe dejar cada documento
// tipado con el final de línea de su delta (documento nuevo) o de su canónica (existente), sin
// mezclar. Todos los textos son inventados.

func crlfFixture(s string) string { return strings.ReplaceAll(s, "\n", "\r\n") }

// requireUniformCRLF falla si el documento tiene algún `\n` sin `\r` o algún `\r` suelto.
func requireUniformCRLF(t *testing.T, name, text string) {
	t.Helper()
	if rest := strings.ReplaceAll(text, "\r\n", ""); strings.ContainsAny(rest, "\r\n") {
		t.Errorf("%s mezcla finales de línea:\n%q", name, text)
	}
}

// Con core.autocrlf=true, git deja en CRLF en disco lo que está en LF en el repositorio: la
// delta archivada y el documento vivo llegan al integrador como en Windows.
func TestSDDArchiveIntegrateTypedDocumentsWithGitAutoCRLF(t *testing.T) {
	ws := sddIntegrateTypedProject(t, "glosario, modelo-datos", map[string]string{
		"changes/x/specs/pagos/glosario.md":     "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n",
		"changes/x/specs/pagos/modelo-datos.md": "## ADDED Entries\n\n### Lote\n\nConjunto de cobros.\n",
		"specs/pagos/modelo-datos.md":           "# Modelo de datos: pagos\n\nIntegrado desde el cambio SDD `antes`.\n\n### Cobro\n\nEntidad con importe y fecha.\n",
	})
	integrateGit(t, ws.Master, "config", "core.autocrlf", "true")
	rels := []string{"changes/x/specs/pagos/glosario.md", "changes/x/specs/pagos/modelo-datos.md", "specs/pagos/modelo-datos.md"}
	for _, rel := range rels {
		path := filepath.Join(ws.Home, filepath.FromSlash(rel))
		integrateGit(t, ws.Master, "add", "--", path)
	}
	integrateGit(t, ws.Master, "commit", "-q", "-m", "documentos tipados")
	for _, rel := range rels {
		path := filepath.Join(ws.Home, filepath.FromSlash(rel))
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		integrateGit(t, ws.Master, "checkout", "--", path)
		if !strings.Contains(readODDFile(t, path), "\r\n") {
			t.Fatalf("precondición: con core.autocrlf=true git debía dejar %s en CRLF", rel)
		}
	}

	out, err := runSDDIntegrate(t, ws, "--json")
	if err != nil {
		t.Fatalf("RunSDDArchiveIntegrate: %v\n%s", err, out)
	}
	for _, name := range []string{"glosario.md", "modelo-datos.md"} {
		live := readODDFile(t, filepath.Join(ws.Home, "specs", "pagos", name))
		requireUniformCRLF(t, name, live)
		if !strings.Contains(live, "\r\n") {
			t.Errorf("%s debía quedar en CRLF como su delta archivada: %q", name, live)
		}
	}
}

func TestSDDArchiveIntegrateTypedDocumentsKeepCRLF(t *testing.T) {
	glossaryDelta := crlfFixture("## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n")
	modelDelta := crlfFixture("## MODIFIED Entries\n\n### Cobro\n\nEntidad con importe, fecha y divisa.\n\n## ADDED Entries\n\n### Lote\n\nConjunto de cobros.\n")
	modelCanonical := crlfFixture("# Modelo de datos: pagos\n\nIntegrado desde el cambio SDD `antes`.\n\n### Cobro\n\nEntidad con importe y fecha.\n")
	ws := sddIntegrateTypedProject(t, "glosario, modelo-datos", map[string]string{
		"changes/x/specs/pagos/glosario.md":     glossaryDelta,
		"changes/x/specs/pagos/modelo-datos.md": modelDelta,
		"specs/pagos/modelo-datos.md":           modelCanonical,
	})

	out, err := runSDDIntegrate(t, ws, "--json")
	if err != nil {
		t.Fatalf("RunSDDArchiveIntegrate: %v\n%s", err, out)
	}
	outcomes := map[string]livespec.Outcome{}
	for _, d := range decodeSDDReport(t, out).Documents {
		outcomes[d.Type] = d.Outcome
	}
	if outcomes["glosario"] != livespec.OutcomeCreated || outcomes["modelo-datos"] != livespec.OutcomeComposed {
		t.Fatalf("resultados = %v; quiero glosario created y modelo-datos composed (sin reanudar)", outcomes)
	}

	glossary := readODDFile(t, filepath.Join(ws.Home, "specs", "pagos", "glosario.md"))
	model := readODDFile(t, filepath.Join(ws.Home, "specs", "pagos", "modelo-datos.md"))
	requireUniformCRLF(t, "glosario.md", glossary)
	requireUniformCRLF(t, "modelo-datos.md", model)
	// Las entradas de la delta entran con sus bytes, finales de línea incluidos.
	if want := crlfFixture("### Recibo\n\nJustificante de un cobro.\n\n### Remesa\n\nAgrupación de recibos.\n"); !strings.HasSuffix(glossary, want) {
		t.Errorf("glosario.md debe terminar con las entradas de su delta:\n%q", glossary)
	}
	if want := crlfFixture("### Cobro\n\nEntidad con importe, fecha y divisa.\n\n### Lote\n\nConjunto de cobros.\n"); !strings.Contains(model, want) {
		t.Errorf("modelo-datos.md debe llevar las entradas de su delta:\n%q", model)
	}
	for name, text := range map[string]string{"glosario.md": glossary, "modelo-datos.md": model} {
		if got, want := openspecdoc.LineEnding(text), "\r\n"; got != want {
			t.Errorf("%s: final de línea %q, quiero %q", name, got, want)
		}
	}

	// Una segunda ejecución no cambia ni un byte.
	again, err := runSDDIntegrate(t, ws)
	if err != nil || !strings.Contains(again, "No había nada que integrar") {
		t.Fatalf("segunda ejecución: %v\n%s", err, again)
	}
	if readODDFile(t, filepath.Join(ws.Home, "specs", "pagos", "glosario.md")) != glossary {
		t.Error("la segunda ejecución cambió glosario.md")
	}
}
