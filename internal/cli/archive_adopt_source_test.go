package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// Adopción por áreas (H-14): `adopt scan --source`, las exclusiones por defecto y el tope
// de ficheros como error. Todos los textos son inventados.

// adoptScanPaths decodifica la salida JSON de scan y devuelve las rutas de sus orígenes y
// su alcance (`scope`), sin depender de los tipos del paquete.
func adoptScanPaths(t *testing.T, stdout string) (sources, scope []string) {
	t.Helper()
	var raw struct {
		Sources []struct {
			Path string `json:"path"`
		} `json:"sources"`
		Scope []string `json:"scope"`
	}
	if err := json.Unmarshal([]byte(stdout), &raw); err != nil {
		t.Fatalf("la salida no es un inventario JSON: %v\n%s", err, stdout)
	}
	sources = []string{}
	for _, s := range raw.Sources {
		sources = append(sources, s.Path)
	}
	sort.Strings(sources)
	return sources, raw.Scope
}

// Un documento de más de 2 MiB nombrado con --source se inventaría solo, y el inventario
// guarda su alcance.
func TestArchiveAdoptScanSourceInventoriesOnlyThatOrigin(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	big := "# Funcional\n\n## RF-010 Exportar informe\n\nEl sistema exporta.\n\n## RF-011 Importar\n\nEl sistema importa.\n" + strings.Repeat("relleno ", (2<<20)/8+16)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "specs", "funcional.md"), big)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "requisitos.md"), adoptCLIRequisitos)

	stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "specs/funcional.md", "--change", adoptCLIChange, "--json")
	if err != nil {
		t.Fatalf("archive adopt scan --source: %v\n%s", err, stdout)
	}
	sources, scope := adoptScanPaths(t, stdout)
	if !reflect.DeepEqual(sources, []string{"specs/funcional.md"}) {
		t.Fatalf("orígenes = %v, quería solo specs/funcional.md", sources)
	}
	if !reflect.DeepEqual(scope, []string{"specs/funcional.md"}) {
		t.Fatalf("scope = %v, quería [specs/funcional.md]", scope)
	}
	inv, err := adoption.ReadInventory(adoptChangeRoot(ws))
	if err != nil || len(inv.Sources) != 1 || len(inv.Sources[0].Units) != 3 {
		t.Fatalf("inventario escrito = %+v, err = %v", inv, err)
	}

	text, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "specs/funcional.md", "--change", adoptCLIChange)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Alcance: specs/funcional.md", "--source specs/funcional.md"} {
		if !strings.Contains(text, want) {
			t.Errorf("la salida legible debe contener %q:\n%s", want, text)
		}
	}
}

// Sin --source, el contexto técnico, los informes, los planes y los ADR no son orígenes;
// --no-default-excludes los recupera y --exclude añade exclusiones.
func TestArchiveAdoptScanExcludesContextReportsPlansAndADRByDefault(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	for rel, content := range map[string]string{
		"docs/requisitos.md":           adoptCLIRequisitos,
		"context/TECHNICAL_CONTEXT.md": "# Contexto\n\n## RF-900 Cita\n",
		"artifacts/reports/r1.md":      "# Informe\n\n## RF-901 Cita\n",
		"plans/plan.md":                "# Plan\n\n## RF-902 Cita\n",
		"docs/adr/0001-x.md":           "# ADR\n\n## RF-903 Cita\n",
	} {
		workspacetest.WriteFile(t, filepath.Join(ws.Master, filepath.FromSlash(rel)), content)
	}

	stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--json")
	if err != nil {
		t.Fatalf("archive adopt scan: %v\n%s", err, stdout)
	}
	if sources, _ := adoptScanPaths(t, stdout); !reflect.DeepEqual(sources, []string{"docs/requisitos.md"}) {
		t.Fatalf("orígenes = %v, quería solo docs/requisitos.md", sources)
	}

	stdout, err = runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--no-default-excludes", "--json")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"artifacts/reports/r1.md", "context/TECHNICAL_CONTEXT.md", "docs/adr/0001-x.md", "docs/requisitos.md", "plans/plan.md"}
	if sources, _ := adoptScanPaths(t, stdout); !reflect.DeepEqual(sources, want) {
		t.Fatalf("con --no-default-excludes, orígenes = %v, quería %v", sources, want)
	}

	stdout, err = runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--exclude", "docs", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if sources, _ := adoptScanPaths(t, stdout); len(sources) != 0 {
		t.Fatalf("con --exclude docs, orígenes = %v, quería ninguno", sources)
	}

	// Una ruta nombrada con --source nunca queda excluida.
	stdout, err = runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "plans", "--json")
	if err != nil {
		t.Fatal(err)
	}
	if sources, _ := adoptScanPaths(t, stdout); !reflect.DeepEqual(sources, []string{"plans/plan.md"}) {
		t.Fatalf("con --source plans, orígenes = %v, quería [plans/plan.md]", sources)
	}
}

// Superar el tope de ficheros es un error que explica cómo acotar y no escribe nada.
func TestArchiveAdoptScanStopsAtTheFileLimitExplainingHowToNarrow(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	for i := 0; i < 2005; i++ {
		path := filepath.Join(ws.Master, "docs", fmt.Sprintf("doc%04d.md", i))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("# RF-001 x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := adoptSnapshot(t, ws.Master)
	stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--change", adoptCLIChange)
	if err == nil {
		t.Fatalf("superar el tope debe ser un error:\n%s", stdout)
	}
	for _, want := range []string{"2000", "--source", "--exclude"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error debe contener %q: %v", want, err)
		}
	}
	if after := adoptSnapshot(t, ws.Master); !reflect.DeepEqual(before, after) {
		t.Fatalf("con el tope superado no se escribe nada: %v", contextCLIChanged(before, after))
	}
}

// --source se niega con una ruta que no existe, que sale del workspace o que está en
// openspec/.
func TestArchiveAdoptScanSourceRefusesInvalidPaths(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "requisitos.md"), adoptCLIRequisitos)
	for _, source := range []string{"docs/no-existe.md", "../fuera.md", "openspec/specs", "docs/requisitos.go"} {
		if source == "docs/requisitos.go" {
			workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "requisitos.go"), "package docs\n")
		}
		stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", source)
		if err == nil || !strings.Contains(err.Error(), "--source") {
			t.Errorf("--source %s debe negarse nombrando --source; err = %v\n%s", source, err, stdout)
		}
	}
}

// H-18: con el inventario acotado por --source, `check` pasa aunque otra área del mismo
// repositorio esté sin migrar y tenga identificadores en conflicto, e informa del alcance.
func TestArchiveAdoptCheckWithSourceOnlyDemandsThatOrigin(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	declareAdoptPattern(t, ws, "sdd:\n  id_pattern: \"RF-<NNN>\"\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "requisitos.md"), adoptCLIRequisitos)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "otros", "requisitos-legado.md"), "# Legado\n\n## RF-100 Uno\n\n## RF-100 Dos\n\n## RNF-7 Tres\n")
	if out, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "docs/requisitos.md", "--change", adoptCLIChange); err != nil {
		t.Fatalf("scan --source --change: %v\n%s", err, out)
	}
	workspacetest.WriteFile(t, filepath.Join(adoptChangeRoot(ws), "specs", "proyecto", "spec.md"), adoptCLIDelta)
	workspacetest.WriteFile(t, filepath.Join(adoptChangeRoot(ws), adoption.DiscardsFileName), adoptCLIDiscards)

	text, err := runArchiveAdoptCLI(t, "check", "--path", ws.Master, "--change", adoptCLIChange)
	if err != nil {
		t.Fatalf("check con alcance debe pasar: %v\n%s", err, text)
	}
	for _, want := range []string{"Alcance: docs/requisitos.md", "superada"} {
		if !strings.Contains(text, want) {
			t.Errorf("la salida de check debe contener %q:\n%s", want, text)
		}
	}
	// --source no es una bandera de check: el alcance sale del inventario.
	if _, err := runArchiveAdoptCLI(t, "check", "--path", ws.Master, "--change", adoptCLIChange, "--source", "docs/requisitos.md"); err == nil {
		t.Fatal("check no admite --source: el alcance lo fija el inventario")
	}
}

// Alcance por sección (RF-ADP-07): `adopt scan --source <documento>#<ancla>`.

const adoptCLIAreas = "# Doc\n\nIntro.\n\n## Area A\n\nTexto A.\n\n### A1\n\nTexto A1.\n\n## Area B\n\nTexto B.\n\n### B1\n\nTexto B1.\n"

func TestArchiveAdoptScanSourceAnchorWritesScopedInventory(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptCLIAreas)

	stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "docs/req.md#area-a", "--change", adoptCLIChange, "--json")
	if err != nil {
		t.Fatalf("archive adopt scan --source doc#ancla: %v\n%s", err, stdout)
	}
	if _, scope := adoptScanPaths(t, stdout); !reflect.DeepEqual(scope, []string{"docs/req.md#area-a"}) {
		t.Fatalf("scope = %v", scope)
	}
	inv, err := adoption.ReadInventory(adoptChangeRoot(ws))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.Scope, []string{"docs/req.md#area-a"}) || len(inv.Sources) != 1 {
		t.Fatalf("inventario escrito = %+v", inv)
	}
	var anchors []string
	for _, u := range inv.Sources[0].Units {
		anchors = append(anchors, u.Anchor)
	}
	if !reflect.DeepEqual(anchors, []string{"area-a", "a1"}) {
		t.Fatalf("unidades escritas = %v, quería [area-a a1]", anchors)
	}

	text, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "docs/req.md#area-a", "--change", adoptCLIChange)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "--source docs/req.md#area-a") && !strings.Contains(text, "--source 'docs/req.md#area-a'") {
		t.Fatalf("la continuación debe repetir el ancla:\n%s", text)
	}
}

func TestArchiveAdoptScanSourceAnchorMissingWritesNothing(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptCLIAreas)
	before := adoptSnapshot(t, ws.Master)

	stdout, err := runArchiveAdoptCLI(t, "scan", "--path", ws.Master, "--source", "docs/req.md#area-z", "--change", adoptCLIChange)
	if err == nil {
		t.Fatalf("un ancla inexistente debe ser un error:\n%s", stdout)
	}
	for _, want := range []string{"docs/req.md#area-z", "#area-a", "#b1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error debe contener %q: %v", want, err)
		}
	}
	if after := adoptSnapshot(t, ws.Master); !reflect.DeepEqual(before, after) {
		t.Fatalf("con un ancla inexistente no se escribe nada: %v", contextCLIChanged(before, after))
	}
}
