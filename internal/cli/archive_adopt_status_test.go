package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// `axiom archive adopt status` (RF-ADP-08): el avance de la adopción por documento. Todos los
// textos son inventados.

const adoptStatusDoc = "## Area A\n\nTexto A.\n\n## Area B\n\nTexto B.\n\n## Area C\n\nTexto C.\n\n## Area D\n\nTexto D.\n"

const adoptStatusDelta = `# Delta

## ADDED Requirements

### Requirement: Area A (RF-001)

El sistema DEBE algo.

Origen: docs/req.md#area-a (RF-001)

#### Scenario: Uno
- **DADO** x
- **CUANDO** y
- **ENTONCES** z
`

// adoptStatusWorkspace monta un proyecto con un documento de cuatro unidades declarado en
// sdd.legacy_sources: una adoptada por un cambio archivado, una descartada y dos pendientes.
func adoptStatusWorkspace(t *testing.T) workspacetest.Workspace {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	config := filepath.Join(ws.Master, "axiom.yaml")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	workspacetest.WriteFile(t, config, string(data)+"sdd:\n  legacy_sources:\n    - docs/req.md\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptStatusDoc)
	archived := filepath.Join(ws.Home, "changes", "archive", "2026-12-01-adopcion-a")
	workspacetest.WriteFile(t, filepath.Join(archived, "specs", "cap-a", "spec.md"), adoptStatusDelta)
	workspacetest.WriteFile(t, filepath.Join(archived, "adoption.md"), "# Adopción\n\n## Descartado\n\n- docs/req.md#area-b: no es un requisito\n")
	return ws
}

func TestArchiveAdoptStatusText(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	stdout, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master)
	if err != nil {
		t.Fatalf("archive adopt status: %v\n%s", err, stdout)
	}
	for _, want := range []string{
		"docs/req.md",
		"1 adoptada(s), 1 descartada(s), 2 pendiente(s)",
		"adoptada: cambio adopcion-a, capacidad cap-a, requisito «Area A (RF-001)»",
		"descartada: cambio adopcion-a (no es un requisito)",
		"pendiente",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("la salida debe contener %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "en curso") || strings.Contains(stdout, "activo") {
		t.Errorf("no hay columna de cambios activos:\n%s", stdout)
	}
}

func TestArchiveAdoptStatusTextWithoutDocuments(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	stdout, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master)
	if err != nil || !strings.Contains(stdout, "No hay documentos del legado") {
		t.Fatalf("sin documentos: %v\n%s", err, stdout)
	}
}

func TestArchiveAdoptStatusJSON(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	stdout, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master, "--json")
	if err != nil {
		t.Fatalf("archive adopt status --json: %v\n%s", err, stdout)
	}
	var report struct {
		Schema    string `json:"schema"`
		Documents []struct {
			Path      string `json:"path"`
			Exists    bool   `json:"exists"`
			Adopted   int    `json:"adopted"`
			Discarded int    `json:"discarded"`
			Pending   int    `json:"pending"`
			Units     []struct {
				Anchor    string `json:"anchor"`
				State     string `json:"state"`
				Adoptions []struct {
					Change      string `json:"change"`
					Capability  string `json:"capability"`
					Requirement string `json:"requirement"`
				} `json:"adoptions"`
				Discard *struct {
					Change string `json:"change"`
					Reason string `json:"reason"`
				} `json:"discard"`
			} `json:"units"`
		} `json:"documents"`
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("la salida no es JSON: %v\n%s", err, stdout)
	}
	if report.Schema != "axiom.openspec-adoption-status/v1" || len(report.Documents) != 1 || report.Warnings == nil {
		t.Fatalf("informe = %+v", report)
	}
	doc := report.Documents[0]
	if doc.Path != "docs/req.md" || !doc.Exists || doc.Adopted != 1 || doc.Discarded != 1 || doc.Pending != 2 || len(doc.Units) != 4 {
		t.Fatalf("documento = %+v", doc)
	}
	if a := doc.Units[0]; a.Anchor != "area-a" || a.State != "adopted" || len(a.Adoptions) != 1 || a.Adoptions[0].Change != "adopcion-a" || a.Adoptions[0].Capability != "cap-a" {
		t.Errorf("area-a = %+v", a)
	}
	if b := doc.Units[1]; b.State != "discarded" || b.Discard == nil || b.Discard.Change != "adopcion-a" {
		t.Errorf("area-b = %+v", b)
	}
	again, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master, "--json")
	if err != nil || again != stdout {
		t.Errorf("dos ejecuciones sobre el mismo árbol deben dar la misma salida (err %v)", err)
	}
}

func TestArchiveAdoptStatusIsReadOnly(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	before := adoptSnapshot(t, ws.Master)
	for _, args := range [][]string{{"status", "--path", ws.Master}, {"status", "--path", ws.Master, "--json"}} {
		if _, err := runArchiveAdoptCLI(t, args...); err != nil {
			t.Fatal(err)
		}
	}
	if after := adoptSnapshot(t, ws.Master); !reflect.DeepEqual(before, after) {
		t.Errorf("adopt status no debe escribir nada:\nantes   %v\ndespués %v", before, after)
	}
}

func TestArchiveAdoptStatusExitsZeroWithPending(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	stdout, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master, "--json")
	if err != nil {
		t.Fatalf("lo pendiente es progreso, no un fallo: %v", err)
	}
	if !strings.Contains(stdout, `"pending": 2`) && !strings.Contains(stdout, `"pending":2`) {
		t.Errorf("el informe debe listar lo pendiente:\n%s", stdout)
	}
}

func TestArchiveAdoptStatusRejectsChangeFlag(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	for _, flagArgs := range [][]string{{"--change", "x"}, {"--source", "docs/req.md"}, {"--exclude", "docs"}} {
		_, err := runArchiveAdoptCLI(t, append([]string{"status", "--path", ws.Master}, flagArgs...)...)
		if err == nil || !strings.Contains(err.Error(), "-"+flagArgs[0][2:]) {
			t.Errorf("status no acepta %s: %v", flagArgs[0], err)
		}
	}
}

func TestArchiveAdoptStatusNamesTypedEntry(t *testing.T) {
	ws := adoptStatusWorkspace(t)
	archived := filepath.Join(ws.Home, "changes", "archive", "2026-12-01-adopcion-a")
	workspacetest.WriteFile(t, filepath.Join(archived, "specs", "cap-a", "glosario.md"),
		"# Delta\n\n## ADDED Entries\n\n### Paciente\n\nDefinición de prueba.\n\nOrigen: docs/req.md#area-c\n")

	stdout, err := runArchiveAdoptCLI(t, "status", "--path", ws.Master)
	if err != nil {
		t.Fatalf("archive adopt status: %v\n%s", err, stdout)
	}
	if want := "adoptada: cambio adopcion-a, capacidad cap-a, entrada «Paciente» de glosario"; !strings.Contains(stdout, want) {
		t.Errorf("la salida debe contener %q:\n%s", want, stdout)
	}
	if !strings.Contains(stdout, "requisito «Area A (RF-001)»") {
		t.Errorf("el requisito de spec.md conserva su texto:\n%s", stdout)
	}
}
