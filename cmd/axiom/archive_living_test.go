package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

const archiveLivingGlossary = "# Glosario\n\n### Cliente\n\nQuien compra.\n\n### Pedido\n\nUna compra.\n"

// archiveLivingProject monta un proyecto embebido con el bloque sdd: dado (vacío: sin
// bloque). Todos los textos son inventados.
func archiveLivingProject(t *testing.T, sddBlock string) workspacetest.Workspace {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\nroles:\n  fullstack:\n    name: Fullstack\n    repositories:\n      - path: .\n" + sddBlock
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"), config)
	return ws
}

// H-140 (RF-LDO-08): `archive show` de una capacidad solo tipada lista sus documentos con su
// ruta, sus entradas y su Markdown; antes el cuerpo salía vacío.
func TestArchiveShowListsTheTypedDocumentsOfATypedOnlyCapability(t *testing.T) {
	ws := archiveLivingProject(t, "sdd:\n  spec_documents: [glosario]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "datos", "glosario.md"), archiveLivingGlossary)

	var out bytes.Buffer
	if code := archiveShowCommand([]string{"--path", ws.Master, "datos"}, &out); code != 0 {
		t.Fatalf("código %d:\n%s", code, out.String())
	}
	for _, want := range []string{"Documentos tipados: glosario", "=== Glosario · openspec/specs/datos/glosario.md · 2 entradas ===", "### Cliente", "Quien compra."} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("la salida no contiene %q:\n%s", want, out.String())
		}
	}
}

// H-140 (RF-LDO-08) y H-142: con spec.md, show imprime su contenido y después los
// documentos; los avisos del detalle salen antes de la cabecera.
func TestArchiveShowPrintsSpecThenDocumentsAndTheWarnings(t *testing.T) {
	ws := archiveLivingProject(t, "sdd:\n  spec_documents: [glosario]\n")
	spec := "# Proyecto\n\n## Requirements\n\n### Requirement: Alta\n\nEl sistema DEBE dar de alta.\n\n#### Scenario: Alta\n\n- GIVEN algo\n- WHEN pasa\n- THEN sale\n"
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "proyecto", "spec.md"), spec)
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "proyecto", "glosario.md"), archiveLivingGlossary)
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "proyecto", "flujos.md"), "### Alta\n")

	var out bytes.Buffer
	if code := archiveShowCommand([]string{"--path", ws.Master, "proyecto"}, &out); code != 0 {
		t.Fatalf("código %d:\n%s", code, out.String())
	}
	text := out.String()
	warning, header := strings.Index(text, "[AVISO]"), strings.Index(text, "=== ESPECIFICACIÓN VIVA")
	if warning < 0 || !strings.Contains(text, "flujos.md") || warning > header {
		t.Errorf("el aviso de flujos.md debe ir antes de la cabecera:\n%s", text)
	}
	specAt, docAt := strings.Index(text, "El sistema DEBE dar de alta."), strings.Index(text, "=== Glosario")
	if specAt < 0 || docAt < 0 || specAt > docAt {
		t.Errorf("spec.md va antes que el glosario:\n%s", text)
	}
}

// H-140 (RF-LDO-07): con documentos tipados la tabla lleva la columna DOCUMENTOS; sin ellos
// es la de siempre.
func TestArchiveListShowsTheDocumentsColumnOnlyWithTypedDocuments(t *testing.T) {
	ws := archiveLivingProject(t, "sdd:\n  spec_documents: [glosario]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "datos", "glosario.md"), archiveLivingGlossary)

	var out bytes.Buffer
	if code := archiveListCommand([]string{"--path", ws.Master}, &out); code != 0 {
		t.Fatalf("código %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "DOCUMENTOS") {
		t.Fatalf("falta la columna DOCUMENTOS:\n%s", out.String())
	}
	var row string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "datos ") {
			row = line
		}
	}
	if !strings.Contains(row, "glosario") {
		t.Errorf("la fila de datos debe listar glosario: %q\n%s", row, out.String())
	}

	plain := archiveLivingProject(t, "")
	workspacetest.WriteFile(t, filepath.Join(plain.Home, "specs", "proyecto", "spec.md"), "# Proyecto\n\n## Requirements\n\n### Requirement: Alta\n\nEl sistema DEBE dar de alta.\n")
	workspacetest.WriteFile(t, filepath.Join(plain.Home, "specs", "proyecto", "glosario.md"), archiveLivingGlossary)
	out.Reset()
	if code := archiveListCommand([]string{"--path", plain.Master}, &out); code != 0 {
		t.Fatalf("código %d:\n%s", code, out.String())
	}
	if strings.Contains(out.String(), "DOCUMENTOS") {
		t.Errorf("sin sdd.spec_documents la tabla es la de siempre:\n%s", out.String())
	}
}

// Una opción desconocida termina con 2 y -h con 0, como con flag.ExitOnError.
func TestArchiveReadCommandsKeepTheFlagExitCodes(t *testing.T) {
	var out bytes.Buffer
	if code := archiveListCommand([]string{"--nada"}, &out); code != 2 {
		t.Errorf("list --nada = %d; quiero 2", code)
	}
	if code := archiveShowCommand([]string{"-h"}, &out); code != 0 {
		t.Errorf("show -h = %d; quiero 0", code)
	}
	if code := archiveShowCommand(nil, &out); code != 1 {
		t.Errorf("show sin dominio = %d; quiero 1", code)
	}
}

// H-188: `archive show <dominio> --path x` leía el directorio actual, porque flag.Parse se
// detiene en el primer posicional y --path quedaba sin aplicar (como H-175 en `project add`).
func TestArchiveShowAppliesThePathAfterTheDomain(t *testing.T) {
	ws := archiveLivingProject(t, "sdd:\n  spec_documents: [glosario]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "datos", "glosario.md"), archiveLivingGlossary)
	t.Chdir(t.TempDir())

	var out bytes.Buffer
	if code := archiveShowCommand([]string{"datos", "--path", ws.Master}, &out); code != 0 {
		t.Fatalf("show datos --path = %d:\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "=== Glosario · openspec/specs/datos/glosario.md") {
		t.Errorf("show no leyó el proyecto de --path:\n%s", out.String())
	}
}

// H-188: un posicional de más no se ignora: `show` admite un dominio y `list` ninguno.
func TestArchiveReadCommandsRejectAnExtraArgument(t *testing.T) {
	var out bytes.Buffer
	if code := archiveShowCommand([]string{"uno", "dos"}, &out); code != 2 || !strings.Contains(out.String(), `"dos"`) {
		t.Errorf("show uno dos = %d; quiero 2 y que nombre \"dos\":\n%s", code, out.String())
	}
	out.Reset()
	if code := archiveListCommand([]string{"uno", "--path", "."}, &out); code != 2 || !strings.Contains(out.String(), `"uno"`) {
		t.Errorf("list uno = %d; quiero 2 y que nombre \"uno\":\n%s", code, out.String())
	}
}
