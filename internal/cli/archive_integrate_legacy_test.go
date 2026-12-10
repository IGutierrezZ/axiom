package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-24: los identificadores del legado declarado en `sdd.legacy_sources` ocupan números al
// integrar, aunque esa área aún no se haya adoptado. Todos los textos son inventados.

const oddLegacyConfig = `workspace:
  name: ejemplo-embebido
  topology: monorepo-embedded
  specs_repository: "."
roles:
  core:
    name: Core
    repositories:
      - path: .
sdd:
  legacy_sources:
    - docs/legado.md
`

const oddLegacyDoc = "# Requisitos previos\n\n## REQ-31.2 Abono parcial\n\nTexto.\n\n## REQ-31.3 Devolución\n\nTexto.\n"

func TestArchiveIntegrateSkipsTheNumbersOfTheDeclaredLegacy(t *testing.T) {
	f := newODDFixtureWith(t, true, map[string]string{"axiom.yaml": oddLegacyConfig, "docs/legado.md": oddLegacyDoc})
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	out, err := f.run(t, "--json")
	if err != nil {
		t.Fatalf("RunArchiveIntegrate: %v", err)
	}
	report := decodeODDReport(t, out)
	if len(report.Assignments) != 1 || report.Assignments[0].Definitive != "REQ-31.4" {
		t.Fatalf("el provisional debe saltar REQ-31.2 y REQ-31.3 del legado: %+v", report.Assignments)
	}
}

func TestArchiveIntegrateRefusesAMissingLegacySource(t *testing.T) {
	f := newODDFixtureWith(t, true, map[string]string{"axiom.yaml": strings.Replace(oddLegacyConfig, "docs/legado.md", "docs/no-existe.md", 1)})
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	_, err := f.run(t, "--json")
	if err == nil || !strings.Contains(err.Error(), "sdd.legacy_sources") || !strings.Contains(err.Error(), "docs/no-existe.md") || strings.Contains(err.Error(), "--source") {
		t.Fatalf("un origen del legado que no existe debe negarse nombrando sdd.legacy_sources: %v", err)
	}
	if doc := readODDFile(t, f.docPath(oddFeature)); !strings.Contains(doc, "prov:31:1") {
		t.Errorf("la negativa no escribe el documento:\n%s", doc)
	}
}

// H-78 (RF-RID-18): un binario en el legado no se lee y se avisa, sin bloquear el archivo.
const oddLegacyBinaryConfig = `workspace:
  name: ejemplo-embebido
  topology: monorepo-embedded
  specs_repository: "."
roles:
  core:
    name: Core
    repositories:
      - path: .
sdd:
  legacy_sources:
    - docs/legado
`

func oddLegacyBinaryFiles() map[string]string {
	return map[string]string{
		"axiom.yaml":              oddLegacyBinaryConfig,
		"docs/legado/reglas.md":   oddLegacyDoc,
		"docs/legado/manual.docx": "no es texto",
	}
}

func TestArchiveIntegrateWarnsLegacyBinariesOnStdout(t *testing.T) {
	f := newODDFixtureWith(t, true, oddLegacyBinaryFiles())
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	var out, errOut bytes.Buffer
	err := runArchiveIntegrate([]string{"--odd", oddFeature, "--path", f.root}, &out, &errOut)
	if err != nil {
		t.Fatalf("los avisos no bloquean el archivo: %v", err)
	}
	if !strings.Contains(out.String(), "Aviso: ") || !strings.Contains(out.String(), "manual.docx") {
		t.Errorf("sin --json el aviso del binario sale por stdout:\n%s", out.String())
	}
	if errOut.Len() != 0 {
		t.Errorf("sin --json no se escribe nada por stderr: %q", errOut.String())
	}
}

func TestArchiveIntegrateJSONWarnsLegacyBinariesOnStderr(t *testing.T) {
	f := newODDFixtureWith(t, true, oddLegacyBinaryFiles())
	f.writeDoc(t, oddProvDoc(oddProvDelta))

	var out, errOut bytes.Buffer
	err := runArchiveIntegrate([]string{"--odd", oddFeature, "--path", f.root, "--json"}, &out, &errOut)
	if err != nil {
		t.Fatalf("los avisos no bloquean el archivo: %v", err)
	}
	decodeODDReport(t, out.String())
	if !strings.Contains(errOut.String(), "Aviso: ") || !strings.Contains(errOut.String(), "manual.docx") {
		t.Errorf("con --json el aviso sale por stderr:\n%s", errOut.String())
	}
	if strings.Contains(out.String(), "Aviso") {
		t.Errorf("con --json el stdout sigue siendo solo JSON:\n%s", out.String())
	}
}

func TestSDDArchiveIntegrateWarnsLegacyBinaries(t *testing.T) {
	ws := sddIntegrateProject(t, sddIntegrateFiles())
	config := filepath.Join(ws.Master, "axiom.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, config, string(data)+"sdd:\n  legacy_sources:\n    - docs/legado\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "legado", "reglas.md"), "# Legado\n\n## REQ-30.3 Cobro en efectivo\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "legado", "manual.docx"), "no es texto")

	var out, errOut bytes.Buffer
	args := []string{"--cwd", ws.Master, "--change", sealChange}
	if err := runSDDArchiveIntegrate(args, &out, &errOut); err != nil {
		t.Fatalf("los avisos no bloquean el archivo: %v", err)
	}
	if !strings.Contains(out.String(), "Aviso: ") || !strings.Contains(out.String(), "manual.docx") {
		t.Errorf("sin --json el aviso sale por stdout:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if err := runSDDArchiveIntegrate(append(args, "--json", "--check"), &out, &errOut); err != nil {
		t.Fatalf("--json: %v", err)
	}
	decodeSDDReport(t, out.String())
	if !strings.Contains(errOut.String(), "manual.docx") {
		t.Errorf("con --json el aviso sale por stderr:\n%s", errOut.String())
	}
}

// H-24 en el carril SDD: `sdd archive-integrate` también salta los números del legado.
func TestSDDArchiveIntegrateSkipsTheNumbersOfTheDeclaredLegacy(t *testing.T) {
	ws := sddIntegrateProject(t, sddIntegrateFiles())
	config := filepath.Join(ws.Master, "axiom.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "\nsdd:") {
		t.Fatalf("el fixture ya declara sdd:; la prueba necesita añadir el bloque:\n%s", data)
	}
	workspacetest.WriteFile(t, config, string(data)+"sdd:\n  legacy_sources:\n    - docs/legado.md\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "legado.md"), "# Legado\n\n## REQ-30.3 Cobro en efectivo\n\n## REQ-30.4 Cobro con tarjeta\n")

	out, err := runSDDIntegrate(t, ws, "--json")
	if err != nil {
		t.Fatalf("RunSDDArchiveIntegrate: %v", err)
	}
	got := map[string]string{}
	for _, a := range decodeSDDReport(t, out).Assignments {
		got[a.Provisional] = a.Definitive
	}
	if got["prov:30:1"] != "REQ-30.5" {
		t.Fatalf("el provisional debe saltar REQ-30.3 y REQ-30.4 del legado: %v", got)
	}
}

// H-76: un ADDED con el identificador de un requisito del legado solo se integra si lo
// adopta con una línea `Origen:`; sin ella es id_collision con las dos salidas.
func TestSDDArchiveIntegrateLegacyIDNeedsAnOrigin(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		collides   bool
	}{
		{"sin Origen", "El sistema DEBE cobrar en efectivo.\n", true},
		{"con Origen", "El sistema DEBE cobrar en efectivo.\n\nOrigen: docs/legado.md#cobro-en-efectivo (REQ-30.3)\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := sddIntegrateFiles()
			delete(files, "changes/x/specs/nuevo/spec.md")
			delete(files, "changes/x/verify-report.md")
			files["changes/x/tasks.md"] = "- [ ] 1.1 Hacer\n"
			files["changes/x/specs/pagos/spec.md"] = "## ADDED Requirements\n\n### Requirement: Cobro en efectivo (REQ-30.3)\n\n" + tc.body
			ws := sddIntegrateProject(t, files)
			config := filepath.Join(ws.Master, "axiom.yaml")
			data, err := os.ReadFile(config)
			if err != nil {
				t.Fatal(err)
			}
			workspacetest.WriteFile(t, config, string(data)+"sdd:\n  legacy_sources:\n    - docs/legado.md\n")
			workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "legado.md"), "# Legado\n\n## REQ-30.3 Cobro en efectivo\n")

			out, err := runSDDIntegrate(t, ws, "--json")
			report := decodeSDDReport(t, out)
			if !tc.collides {
				if err != nil || report.Error != nil {
					t.Fatalf("la adopción con `Origen:` debe integrarse: %v %+v", err, report.Error)
				}
				return
			}
			if err == nil || report.Error == nil || report.Error.Code != "id_collision" || report.Error.Token != "REQ-30.3" {
				t.Fatalf("sin `Origen:` debe ser id_collision: %v %+v", err, report.Error)
			}
			for _, want := range []string{"Origen:", "REQ-30.4"} {
				if !strings.Contains(report.Error.Continuation, want) {
					t.Errorf("la continuación debe nombrar %q: %s", want, report.Error.Continuation)
				}
			}
		})
	}
}
