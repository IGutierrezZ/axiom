package sddstatus

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// typedSpecWorkspace monta un proyecto embebido que activa los tipos dados en
// `sdd.spec_documents` y un cambio demo con proposal, design y tasks, sin specs.
// Todos los textos son inventados.
func typedSpecWorkspace(t *testing.T, types string) (root, changeRoot string) {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	config, err := os.ReadFile(filepath.Join(ws.Master, "axiom.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(ws.Master, "axiom.yaml"), string(config)+"sdd:\n  spec_documents: ["+types+"]\n")
	root = ws.Master
	changeRoot = filepath.Join(ws.Home, "changes", "demo")
	write(t, filepath.Join(changeRoot, "proposal.md"), "# Propuesta\n")
	write(t, filepath.Join(changeRoot, "design.md"), "# Diseño\n")
	write(t, filepath.Join(changeRoot, "tasks.md"), "- [ ] 1.1 Trabajo\n")
	return root, changeRoot
}

const typedGlossaryDelta = "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n"

// H-143 / H-121: un cambio cuyo único artefacto de spec es un documento tipado de un tipo
// activado tiene su artefacto de spec hecho, sin el motivo de disposición de specs/.
func TestResolveTypedDocumentOnlyCountsAsSpecArtifact(t *testing.T) {
	t.Parallel()
	root, changeRoot := typedSpecWorkspace(t, "glosario, modelo-datos")
	glossary := filepath.Join(changeRoot, "specs", "pagos", "glosario.md")
	write(t, glossary, typedGlossaryDelta)

	status, err := Resolve(ResolveOptions{CWD: root, ChangeName: "demo"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	assertArtifact(t, status, "specs", ArtifactDone)
	if !reflect.DeepEqual(status.ArtifactPaths.Specs, []string{glossary}) {
		t.Fatalf("ArtifactPaths.Specs = %v, want [%s]", status.ArtifactPaths.Specs, glossary)
	}
	for _, reason := range status.BlockedReasons {
		if strings.Contains(reason, "sdd.spec_documents") {
			t.Fatalf("BlockedReasons trae el motivo de disposición con un documento tipado activado: %v", status.BlockedReasons)
		}
	}
}

// Un tipo de la lista cerrada que el proyecto no activa no cuenta: specs/ queda `partial` y el
// motivo, en castellano, nombra la clave `sdd.spec_documents`.
func TestResolveDisabledTypedDocumentDoesNotCount(t *testing.T) {
	t.Parallel()
	root, changeRoot := typedSpecWorkspace(t, "modelo-datos")
	write(t, filepath.Join(changeRoot, "specs", "pagos", "glosario.md"), typedGlossaryDelta)

	status, err := Resolve(ResolveOptions{CWD: root, ChangeName: "demo"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	assertArtifact(t, status, "specs", ArtifactPartial)
	if len(status.ArtifactPaths.Specs) != 0 {
		t.Fatalf("ArtifactPaths.Specs = %v, un tipo no activado no cuenta", status.ArtifactPaths.Specs)
	}
	wantContains(t, "BlockedReasons", status.BlockedReasons, "openspec/changes/demo/specs/ tiene ficheros", "sdd.spec_documents")
}

// La regla de findSpecFiles: `spec.md` a cualquier profundidad y `<capacidad>/<tipo>.md` de un tipo
// activado; un tipado plano, anidado o no activado no cuenta. El orden es alfabético.
func TestFindSpecFilesCountsEnabledTypedDocumentsPerCapability(t *testing.T) {
	t.Parallel()
	specsRoot := filepath.Join(t.TempDir(), "specs")
	for _, rel := range []string{"pagos/spec.md", "pagos/glosario.md", "pagos/seguridad.md", "glosario.md", "pagos/notas/glosario.md", "cobros/glosario.md"} {
		write(t, filepath.Join(specsRoot, filepath.FromSlash(rel)), "contenido\n")
	}

	got, err := findSpecFiles(specsRoot, map[string]bool{"glosario": true})
	if err != nil {
		t.Fatalf("findSpecFiles() error = %v", err)
	}
	want := []string{
		filepath.Join(specsRoot, "cobros", "glosario.md"),
		filepath.Join(specsRoot, "pagos", "glosario.md"),
		filepath.Join(specsRoot, "pagos", "spec.md"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findSpecFiles() = %v, want %v", got, want)
	}

	if got, _ := findSpecFiles(specsRoot, nil); !reflect.DeepEqual(got, []string{filepath.Join(specsRoot, "pagos", "spec.md")}) {
		t.Fatalf("sin tipos activados solo cuenta spec.md: %v", got)
	}
}

// Los lectores de requisitos solo leen `spec.md`, nunca un documento tipado.
func TestRequirementDeltaPathsKeepsOnlySpecFiles(t *testing.T) {
	t.Parallel()
	in := []string{
		filepath.Join("c", "specs", "pagos", "glosario.md"),
		filepath.Join("c", "specs", "pagos", "spec.md"),
		filepath.Join("c", "spec.md"),
	}
	got := RequirementDeltaPaths(in)
	want := []string{in[1], in[2]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RequirementDeltaPaths() = %v, want %v", got, want)
	}
}

// H-122: la compuerta `spec` juzga también los documentos tipados activados, en el mismo orden
// que el estado, y SpecGateArtifactPaths es esa misma regla.
func TestSpecGateArtifactPathsIncludesTypedDocuments(t *testing.T) {
	t.Parallel()
	_, changeRoot := typedSpecWorkspace(t, "glosario")
	spec := filepath.Join(changeRoot, "specs", "pagos", "spec.md")
	glossary := filepath.Join(changeRoot, "specs", "pagos", "glosario.md")
	write(t, spec, "## ADDED Requirements\n\n### Requirement: Cobro\n\n#### Scenario: Cobro\n")
	write(t, glossary, typedGlossaryDelta)

	got, err := SpecGateArtifactPaths(changeRoot)
	if err != nil {
		t.Fatalf("SpecGateArtifactPaths() error = %v", err)
	}
	if want := []string{glossary, spec}; !reflect.DeepEqual(got, want) {
		t.Fatalf("SpecGateArtifactPaths() = %v, want %v", got, want)
	}
}
