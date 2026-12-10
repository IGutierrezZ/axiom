package livingdoc

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

const glossaryText = "# Glosario\n\n### Cliente\n\nQuien compra.\n\n### Pedido\n\nUna compra.\n\n```\n### Falso\n```\n"

// typedProject monta un proyecto embebido con el bloque sdd: dado (vacío: sin bloque).
func typedProject(t *testing.T, sddBlock string) workspacetest.Workspace {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\nroles:\n  fullstack:\n    name: Fullstack\n    repositories:\n      - path: .\n" + sddBlock
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"), config)
	return ws
}

func typedBlock(types string) string {
	return "sdd:\n  spec_documents: [" + types + "]\n"
}

func specFile(ws workspacetest.Workspace, domain, name string) string {
	return filepath.Join(ws.Home, "specs", domain, name)
}

func typedCatalog(t *testing.T, ws workspacetest.Workspace) *LivingCatalog {
	t.Helper()
	catalog, err := NewService(ws.Master, nil, nil).GetCatalog(context.Background())
	if err != nil {
		t.Fatalf("GetCatalog no debe fallar: %v", err)
	}
	return catalog
}

func entryOf(t *testing.T, catalog *LivingCatalog, domain string) LivingSpecEntry {
	t.Helper()
	for _, spec := range catalog.Specs {
		if spec.Domain == domain {
			return spec
		}
	}
	t.Fatalf("no hay capacidad %q en %v", domain, catalogDomains(catalog))
	return LivingSpecEntry{}
}

func documentTypes(entry LivingSpecEntry) []string {
	types := make([]string, 0, len(entry.Documents))
	for _, d := range entry.Documents {
		types = append(types, d.Type)
	}
	return types
}

// prov:LDO:1: sin la clave, un glosario.md no cambia el catálogo ni el JSON.
func TestTypedWithoutTheKeyTheCatalogIsUnchanged(t *testing.T) {
	ws := typedProject(t, "")
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	before := typedCatalog(t, ws)

	workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), glossaryText)
	after := typedCatalog(t, ws)

	before.LastSync = after.LastSync
	if !reflect.DeepEqual(before, after) {
		t.Errorf("el catálogo cambia sin la clave:\nantes  %+v\ndespués %+v", before, after)
	}
	raw, err := json.Marshal(after)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"documents"`) {
		t.Errorf("el JSON no debe llevar documents sin la clave: %s", raw)
	}
}

// Sin la clave no se mira el fichero: un glosario.md que es un directorio no avisa.
func TestTypedWithoutTheKeyAGlossaryDirectoryDoesNotWarn(t *testing.T) {
	ws := typedProject(t, "")
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.MkdirAll(t, specFile(ws, "proyecto", "glosario.md"))

	catalog := typedCatalog(t, ws)
	if len(catalog.Warnings) != 0 {
		t.Errorf("sin la clave no debe haber avisos: %v", catalog.Warnings)
	}
}

// prov:LDO:1: orden canónico, ruta relativa y entradas sin cuerpo.
func TestTypedDocumentsAreListedInCanonicalOrder(t *testing.T) {
	ws := typedProject(t, typedBlock("flujos, glosario"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "flujos.md"), "# Flujos\n\n### Alta\n\nPasos.\n")
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), glossaryText)

	catalog := typedCatalog(t, ws)
	entry := entryOf(t, catalog, "proyecto")
	if got := strings.Join(documentTypes(entry), ","); got != "glosario,flujos" {
		t.Fatalf("tipos = %q, se esperaba glosario,flujos", got)
	}
	glossary := entry.Documents[0]
	if glossary.Path != "openspec/specs/proyecto/glosario.md" {
		t.Errorf("path = %q", glossary.Path)
	}
	if glossary.Title != "Glosario" {
		t.Errorf("title = %q", glossary.Title)
	}
	if glossary.Content != "" {
		t.Errorf("el catálogo no lleva contenido: %q", glossary.Content)
	}
	if len(glossary.Entries) != 2 || glossary.Entries[0].Title != "Cliente" || glossary.Entries[1].Title != "Pedido" {
		t.Errorf("entradas = %+v, un ### dentro de una valla no cuenta", glossary.Entries)
	}
	if len(entry.Requirements) != 1 {
		t.Errorf("los requisitos de spec.md se conservan: %+v", entry.Requirements)
	}
	if len(catalog.Warnings) != 0 {
		t.Errorf("avisos inesperados: %v", catalog.Warnings)
	}
}

// prov:LDO:2: una capacidad solo con documentos tipados aparece, sin requisitos.
func TestTypedOnlyCapabilityAppearsWithoutRequirements(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.WriteFile(t, specFile(ws, "datos", "glosario.md"), glossaryText)

	catalog := typedCatalog(t, ws)
	if got := strings.Join(catalogDomains(catalog), ","); got != "datos,proyecto" {
		t.Fatalf("dominios = %q, se esperaba datos,proyecto", got)
	}
	entry := entryOf(t, catalog, "datos")
	if entry.Requirements == nil || len(entry.Requirements) != 0 || entry.TotalScenarios != 0 {
		t.Errorf("requisitos = %#v, escenarios = %d", entry.Requirements, entry.TotalScenarios)
	}
	if entry.Title != "datos" || entry.FilePath != "" || len(entry.Documents) != 1 {
		t.Errorf("entrada = %+v", entry)
	}
	if catalog.TotalRequirements != 1 || catalog.TotalScenarios != 1 {
		t.Errorf("los totales son solo los de spec.md: %d/%d", catalog.TotalRequirements, catalog.TotalScenarios)
	}
}

// Tipo activado sin fichero: nada. Documento sin ### : entries es [].
func TestTypedActiveTypeWithoutFileAndDocumentWithoutEntries(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario, flujos"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), "# Glosario\n\nSin entradas.\n")

	catalog := typedCatalog(t, ws)
	entry := entryOf(t, catalog, "proyecto")
	if got := strings.Join(documentTypes(entry), ","); got != "glosario" {
		t.Fatalf("tipos = %q, solo glosario existe", got)
	}
	if entry.Documents[0].Entries == nil || len(entry.Documents[0].Entries) != 0 {
		t.Errorf("entries = %#v, se esperaba []", entry.Documents[0].Entries)
	}
	if len(catalog.Warnings) != 0 {
		t.Errorf("un tipo activado sin fichero no avisa: %v", catalog.Warnings)
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"entries":[]`) {
		t.Errorf("el JSON debe llevar entries vacío: %s", raw)
	}
}

// prov:LDO:3: un tipo no activado con fichero avisa y no se lista; un .md ajeno ni se mira.
func TestTypedInactiveTypeWarnsAndForeignFileIsIgnored(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), glossaryText)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "flujos.md"), "### Alta\n")
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "notas.md"), "### Nota\n")

	catalog := typedCatalog(t, ws)
	entry := entryOf(t, catalog, "proyecto")
	if got := strings.Join(documentTypes(entry), ","); got != "glosario" {
		t.Errorf("tipos = %q, flujos no está activado", got)
	}
	if len(catalog.Warnings) != 1 {
		t.Fatalf("avisos = %v, se esperaba uno", catalog.Warnings)
	}
	warning := catalog.Warnings[0]
	if !strings.Contains(warning, "openspec/specs/proyecto/flujos.md") || !strings.Contains(warning, "sdd.spec_documents") {
		t.Errorf("el aviso debe nombrar el fichero y sdd.spec_documents: %q", warning)
	}
	if strings.Contains(warning, "notas") {
		t.Errorf("notas.md no se mira: %q", warning)
	}
}

// RF-LDO-03: un documento activado e ilegible avisa y no hace fallar el catálogo.
func TestTypedUnreadableActiveDocumentWarns(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.MkdirAll(t, specFile(ws, "proyecto", "glosario.md"))

	catalog := typedCatalog(t, ws)
	entry := entryOf(t, catalog, "proyecto")
	if len(entry.Documents) != 0 {
		t.Errorf("un documento ilegible no se lista: %+v", entry.Documents)
	}
	if joined := strings.Join(catalog.Warnings, "\n"); !strings.Contains(joined, "openspec/specs/proyecto/glosario.md") {
		t.Errorf("el aviso debe nombrar el fichero: %v", catalog.Warnings)
	}
}

// Una capacidad cuyo único documento es ilegible no crea entrada.
func TestTypedCapabilityWithoutListableDocumentsCreatesNoEntry(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.MkdirAll(t, specFile(ws, "datos", "glosario.md"))

	catalog := typedCatalog(t, ws)
	if len(catalog.Specs) != 0 {
		t.Errorf("no debe haber capacidades: %v", catalogDomains(catalog))
	}
}

// RF-LDO-10: el detalle de una capacidad solo tipada es 200 con content vacío.
func TestTypedDetailOfATypedOnlyCapability(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario"))
	workspacetest.WriteFile(t, specFile(ws, "datos", "glosario.md"), glossaryText)

	entry, content, err := NewService(ws.Master, nil, nil).GetSpecDetail("datos")
	if err != nil {
		t.Fatalf("GetSpecDetail: %v", err)
	}
	if content != "" {
		t.Errorf("content = %q, se esperaba vacío", content)
	}
	if len(entry.Documents) != 1 || entry.Documents[0].Content != glossaryText {
		t.Errorf("documents = %+v, se esperaba el glosario íntegro", entry.Documents)
	}
}

// RF-LDO-10: con spec.md el detalle conserva su contenido y adjunta los documentos.
func TestTypedDetailKeepsSpecContentAndAttachesDocuments(t *testing.T) {
	ws := typedProject(t, typedBlock("glosario, flujos"))
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "spec.md"), sampleSpec)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "glosario.md"), glossaryText)
	workspacetest.WriteFile(t, specFile(ws, "proyecto", "flujos.md"), "### Alta\n")

	entry, content, err := NewService(ws.Master, nil, nil).GetSpecDetail("proyecto")
	if err != nil {
		t.Fatalf("GetSpecDetail: %v", err)
	}
	if content != sampleSpec {
		t.Errorf("content = %q, se esperaba el de spec.md", content)
	}
	if got := strings.Join(documentTypes(*entry), ","); got != "glosario,flujos" {
		t.Fatalf("tipos = %q", got)
	}
	if entry.Documents[0].Content != glossaryText || entry.Documents[1].Content != "### Alta\n" {
		t.Errorf("los documentos del detalle llevan su contenido: %+v", entry.Documents)
	}
}

// Sin la clave, o sin documentos activados, el detalle de una capacidad sin spec.md da el
// error de hoy (404 en el handler).
func TestTypedDetailWithoutListableDocumentsKeepsTheError(t *testing.T) {
	for name, block := range map[string]string{
		"sin la clave":              "",
		"solo otro tipo activado":   typedBlock("flujos"),
		"tipo activado sin fichero": typedBlock("glosario, flujos"),
	} {
		t.Run(name, func(t *testing.T) {
			ws := typedProject(t, block)
			if name != "tipo activado sin fichero" {
				workspacetest.WriteFile(t, specFile(ws, "datos", "glosario.md"), glossaryText)
			} else {
				workspacetest.MkdirAll(t, filepath.Join(ws.Home, "specs", "datos"))
			}
			_, _, err := NewService(ws.Master, nil, nil).GetSpecDetail("datos")
			if err == nil {
				t.Fatal("se esperaba un error")
			}
			if !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "no encontrada") {
				t.Errorf("error = %v, se esperaba el de hoy", err)
			}
		})
	}
}
