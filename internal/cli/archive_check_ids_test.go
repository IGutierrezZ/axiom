package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

func writeCheckIDsSpec(t *testing.T, home, capability, requirements string) {
	t.Helper()
	workspacetest.WriteFile(t, filepath.Join(home, "specs", capability, "spec.md"), "# "+capability+"\n\n"+requirements)
}

func checkIDsRequirement(title string) string {
	return "### Requirement: " + title + "\n\nTexto.\n\n#### Scenario: S\n- DADO x\n\n"
}

// Dos specs que comparten un identificador: la orden falla y nombra el identificador y los
// dos ficheros; el informe JSON lleva lo mismo con ok falso.
func TestArchiveCheckIDsFailsOnADuplicateAcrossSpecs(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	writeCheckIDsSpec(t, ws.Home, "facturacion", checkIDsRequirement("Emitir factura (REQ-1.1)")+checkIDsRequirement("Anular factura (REQ-1.2)"))
	writeCheckIDsSpec(t, ws.Home, "pagos", checkIDsRequirement("Cobrar (REQ-1.2)"))

	var stdout bytes.Buffer
	err := RunArchiveCheckIDs([]string{"--path", ws.Master}, &stdout)
	if err == nil {
		t.Fatal("un identificador repetido debe hacer fallar la orden")
	}
	for _, want := range []string{"REQ-1.2 aparece 2 veces", "openspec/specs/facturacion/spec.md", "openspec/specs/pagos/spec.md", "`axiom archive check-ids`"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error debe contener %q:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "REQ-1.1") {
		t.Errorf("REQ-1.1 no está repetido:\n%v", err)
	}

	stdout.Reset()
	if err := RunArchiveCheckIDs([]string{"--path", ws.Master, "--json"}, &stdout); err == nil {
		t.Fatal("con --json la orden también falla")
	}
	var report specIDsReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("informe JSON ilegible: %v\n%s", err, stdout.String())
	}
	want := []specIDsDuplicate{{ID: "REQ-1.2", Files: []string{"openspec/specs/facturacion/spec.md", "openspec/specs/pagos/spec.md"}}}
	if report.Schema != specIDsSchema || report.OK || !reflect.DeepEqual(report.Duplicates, want) {
		t.Errorf("informe = %+v", report)
	}
}

// Un identificador repetido dentro de la misma spec también es un duplicado.
func TestArchiveCheckIDsFailsOnADuplicateInsideOneSpec(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	writeCheckIDsSpec(t, ws.Home, "facturacion", checkIDsRequirement("Emitir factura (REQ-1.1)")+checkIDsRequirement("Rectificar factura (REQ-1.1)"))

	err := RunArchiveCheckIDs([]string{"--path", ws.Master}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "REQ-1.1 aparece 2 veces: openspec/specs/facturacion/spec.md, openspec/specs/facturacion/spec.md") {
		t.Fatalf("error = %v", err)
	}
}

// Specs sanas: la orden pasa y lo dice.
func TestArchiveCheckIDsPassesWithUniqueIDs(t *testing.T) {
	ws := workspacetest.Embedded(t, "")
	writeCheckIDsSpec(t, ws.Home, "facturacion", checkIDsRequirement("Emitir factura (REQ-1.1)"))
	writeCheckIDsSpec(t, ws.Home, "pagos", checkIDsRequirement("Cobrar (REQ-2.1)"))

	var stdout bytes.Buffer
	if err := RunArchiveCheckIDs([]string{"--cwd", ws.Master}, &stdout); err != nil {
		t.Fatalf("specs sanas no deben fallar: %v", err)
	}
	if !strings.Contains(stdout.String(), "Sin identificadores de requisito duplicados en openspec/specs.") {
		t.Errorf("stdout = %q", stdout.String())
	}
}

// TestRepositorySpecIDsAreUnique es la guarda de este repositorio (scripts/pre-pr-guards.txt):
// ningún identificador de requisito se repite en su spec viva.
func TestRepositorySpecIDsAreUnique(t *testing.T) {
	var stdout bytes.Buffer
	err := RunArchiveCheckIDs([]string{"--path", filepath.Join("..", ".."), "--json"}, &stdout)
	var report specIDsReport
	if jerr := json.Unmarshal(stdout.Bytes(), &report); jerr != nil {
		t.Fatalf("informe JSON ilegible: %v (%v)", jerr, err)
	}
	if filepath.Base(report.PlanningHome) != "openspec" {
		t.Fatalf("la guarda debe leer openspec/ del repositorio, leyó %q", report.PlanningHome)
	}
	if err != nil {
		t.Fatal(err)
	}
}
