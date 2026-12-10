package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// H-143, H-121 y H-122: un documento tipado de un tipo activado en `sdd.spec_documents` es
// artefacto de la compuerta `spec` en cualquier cambio. Todos los textos son inventados.

const typedGateGlossary = "## ADDED Entries\n\n### Recibo\n\nJustificante de un cobro.\n"

// typedGateWorkspace sella un cambio checkpointed en un proyecto que activa los tipos dados.
func typedGateWorkspace(t *testing.T, types string) (root, changeRoot string) {
	t.Helper()
	root, changeRoot = newGovernanceWorkspace(t, "inc-99-example")
	writeCLIFixture(t, filepath.Join(root, "axiom.yaml"), "workspace:\n  name: ejemplo\n  topology: monorepo-embedded\n  specs_repository: .\n"+
		"sdd:\n  spec_documents: ["+types+"]\n")
	sealForGateTest(t, root, "inc-99-example")
	return root, changeRoot
}

func specGateOf(t *testing.T, root string) (sddstatus.Status, string) {
	t.Helper()
	status, err := sddstatus.Resolve(sddstatus.ResolveOptions{CWD: root, ChangeName: "inc-99-example"})
	if err != nil {
		t.Fatalf("sddstatus.Resolve() error = %v", err)
	}
	if status.Governance != nil {
		for _, gate := range status.Governance.Gates {
			if string(gate.Key) == string(kickoff.GateSpec) {
				return status, gate.Status
			}
		}
	}
	return status, ""
}

// H-143: un cambio de adopción solo con un documento tipado activado abre y aprueba `spec` sin
// ningún spec.md, y el estado proyecta el artefacto hecho y la compuerta aprobada.
func TestRecordGateSpecOpensWithTypedDocumentsOnly(t *testing.T) {
	root, changeRoot := typedGateWorkspace(t, "glosario, modelo-datos")
	writeCLIFixture(t, filepath.Join(changeRoot, "specs", "identidad", "glosario.md"), typedGateGlossary)

	approve := sddgate.GateRecordInput{CWD: root, Change: "inc-99-example", Gate: kickoff.GateSpec, Decision: kickoff.DecisionApproved, Actor: "maintainer"}
	if _, err := RecordGate(context.Background(), approve); err != nil {
		t.Fatalf("la compuerta spec debe abrirse con solo un documento tipado activado: %v", err)
	}
	status, gate := specGateOf(t, root)
	if status.Artifacts["specs"] != sddstatus.ArtifactDone {
		t.Fatalf("Artifacts[specs] = %q, want done", status.Artifacts["specs"])
	}
	if gate != "approved" {
		t.Fatalf("compuerta spec = %q, want approved", gate)
	}
}

// Un tipo que el proyecto no activa no cuenta: la compuerta `spec` sigue cerrada y no se escribe
// gates.yaml.
func TestRecordGateSpecIgnoresDisabledTypedDocuments(t *testing.T) {
	root, changeRoot := typedGateWorkspace(t, "modelo-datos")
	writeCLIFixture(t, filepath.Join(changeRoot, "specs", "identidad", "glosario.md"), typedGateGlossary)

	approve := sddgate.GateRecordInput{CWD: root, Change: "inc-99-example", Gate: kickoff.GateSpec, Decision: kickoff.DecisionApproved, Actor: "maintainer"}
	_, err := RecordGate(context.Background(), approve)
	wantGateCode(t, err, sddgate.GateCodeNotOpen)
	if _, statErr := os.Stat(filepath.Join(changeRoot, "gates.yaml")); !os.IsNotExist(statErr) {
		t.Fatalf("la negativa no debe escribir gates.yaml (stat = %v)", statErr)
	}
}

// H-122: la huella de `spec` que guarda `gate record` cubre el documento tipado. Un rechazo sigue
// vigente mientras nada cambia y, al corregir solo el documento tipado, la compuerta vuelve a
// `pending`, igual que con un spec.md.
func TestRunSDDGateRecordSpecDigestCoversTypedDocuments(t *testing.T) {
	root, changeRoot := typedGateWorkspace(t, "glosario")
	writeCLIFixture(t, filepath.Join(changeRoot, "specs", "identidad", "spec.md"), "## ADDED Requirements\n\n### Requirement: Alta\n\n#### Scenario: Alta\n")
	glossary := filepath.Join(changeRoot, "specs", "identidad", "glosario.md")
	writeCLIFixture(t, glossary, typedGateGlossary)

	var out strings.Builder
	if err := RunSDDGate([]string{"record", "--cwd", root, "--change", "inc-99-example", "--gate", "spec", "--decision", "rejected", "--reason", "falta una definición", "--actor", "reviewer"}, &out); err != nil {
		t.Fatalf("RunSDDGate() error = %v", err)
	}
	if _, gate := specGateOf(t, root); gate != "rejected" {
		t.Fatalf("tras el rechazo, compuerta spec = %q, want rejected", gate)
	}

	writeCLIFixture(t, glossary, typedGateGlossary+"\n### Cobro\n\nImporte abonado.\n")
	if _, gate := specGateOf(t, root); gate != "pending" {
		t.Fatalf("corregido el documento tipado, compuerta spec = %q, want pending", gate)
	}
}

// H-143: `summary push` en un cambio continuous exige el artefacto de spec con la regla del estado,
// que cuenta el documento tipado activado y no el desactivado.
func TestSummaryDeltasExistCountsEnabledTypedDocuments(t *testing.T) {
	_, enabledRoot := typedGateWorkspace(t, "glosario")
	writeCLIFixture(t, filepath.Join(enabledRoot, "specs", "identidad", "glosario.md"), typedGateGlossary)
	if _, ok := summaryDeltasExist(enabledRoot); !ok {
		t.Fatalf("un documento tipado activado es el artefacto de spec del cambio")
	}

	_, disabledRoot := typedGateWorkspace(t, "modelo-datos")
	writeCLIFixture(t, filepath.Join(disabledRoot, "specs", "identidad", "glosario.md"), typedGateGlossary)
	if _, ok := summaryDeltasExist(disabledRoot); ok {
		t.Fatalf("un tipo no activado no cuenta como artefacto de spec")
	}
}
