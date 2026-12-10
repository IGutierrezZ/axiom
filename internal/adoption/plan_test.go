package adoption

import (
	"fmt"
	"strings"
	"testing"
)

// H-97: sin legado declarado, el plan toma los documentos de primer nivel y no entra en
// incrementos, bugs, prompts ni artefactos, ni propone changelog ni checklist.
func TestPlanTakesFirstLevelDocumentsAndSkipsWorkFolders(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"README.md":                         "# Proyecto\n",
		"prd.md":                            "# PRD\n\n## RF-001 Alta\n",
		"specs/01_requisitos.md":            "# Requisitos\n\n## RF-002 Baja\n",
		"specs/CHANGELOG.md":                "# Cambios\n\nUS-10 entregada\n",
		"specs/Checklist_US-10.md":          "# Checklist\n\nUS-10\n",
		"specs/prompt-agente.md":            "# Prompt\n\nRF-002\n",
		"specs/dominio/detalle.md":          "# Detalle\n\nRF-003\n",
		"specs/increments/US-10/spec.md":    "# US-10\n\nRF-004\n",
		"specs/bugs/BUG-1.md":               "# BUG-1\n\nRF-005\n",
		"specs/artifacts/clientes/notas.md": "# Notas\n\nRF-006\n",
		"otros/dominio-a/requisitos.md":     "# A\n\nRF-007\n",
		"otros/prompts/p.md":                "# P\n\nRF-008\n",
	}
	writeTree(t, root, files)

	inv, err := Plan(root, PlanOptions{})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	want := []string{"otros/dominio-a/requisitos.md", "prd.md", "specs/01_requisitos.md"}
	if got := sourcePaths(inv); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("orígenes = %v, quería %v", got, want)
	}
}

// Con miles de incrementos, el plan no toca el tope de ficheros: no los recorre.
func TestPlanDoesNotReachTheLimitWithManyIncrements(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"specs/00_glosario.md": "# Glosario\n\nRF-001\n"}
	for i := 0; i < maxFiles+50; i++ {
		files[fmt.Sprintf("specs/increments/US-%d/spec.md", i)] = "# US\n\nRF-001\n"
	}
	writeTree(t, root, files)

	inv, err := Plan(root, PlanOptions{})
	if err != nil {
		t.Fatalf("el plan no debe llegar al tope: %v", err)
	}
	if got := sourcePaths(inv); len(got) != 1 || got[0] != "specs/00_glosario.md" {
		t.Fatalf("orígenes = %v", got)
	}
}

// Con `sdd.legacy_sources`, el plan parte de sus entradas: un documento declarado es origen
// aunque no cite identificadores, y de una carpeta toma sus documentos de primer nivel.
func TestPlanStartsFromLegacySources(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"docs/requisitos.md":       "# Requisitos\n\nRF-001\n",
		"legado/00_glosario.md":    "# Glosario\n\nRF-002\n",
		"legado/sub/detalle.md":    "# Detalle\n\nRF-003\n",
		"legado/bugs/BUG-1.md":     "# Bug\n\nRF-004\n",
		"notas/modelo-de-datos.md": "# Modelo de datos\n\nSin identificadores.\n",
	})

	inv, err := Plan(root, PlanOptions{LegacySources: []string{"legado", "notas/modelo-de-datos.md"}})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	want := []string{"legado/00_glosario.md", "notas/modelo-de-datos.md"}
	if got := sourcePaths(inv); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("orígenes = %v, quería %v", got, want)
	}
}

// Una entrada del legado que no existe es un aviso y el plan parte de todo el workspace.
func TestPlanFallsBackToTheWorkspaceWithABadLegacyEntry(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/requisitos.md": "# Requisitos\n\nRF-001\n"})

	inv, err := Plan(root, PlanOptions{LegacySources: []string{"no-existe"}})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if got := sourcePaths(inv); len(got) != 1 || got[0] != "docs/requisitos.md" {
		t.Fatalf("orígenes = %v", got)
	}
	if len(inv.Warnings) != 1 || !strings.Contains(inv.Warnings[0], LegacySourcesKey) || !strings.Contains(inv.Warnings[0], "todo el workspace") {
		t.Fatalf("avisos = %v", inv.Warnings)
	}
}

// Un documento de primer nivel de más de 2 MiB se inventaría entero (hasta 32 MiB), en lugar
// de quedarse en un aviso.
func TestPlanReadsLargeFirstLevelDocuments(t *testing.T) {
	root := t.TempDir()
	big := "# Requisitos\n\n## RF-001 Alta\n\n" + strings.Repeat("texto de relleno\n", (maxFileSize/17)+10)
	writeTree(t, root, map[string]string{"specs/01_requisitos.md": big})

	inv, err := Plan(root, PlanOptions{})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(inv.Sources) != 1 || len(inv.Sources[0].Units) != 2 || len(inv.Warnings) != 0 {
		t.Fatalf("inventario = %+v", inv)
	}
}

// H-32: un área por sección H2, con sus H3; un documento sin H2 es un área entera. H-134: el
// preámbulo (el H1 «Requisitos» y su introducción) es un área más, detrás de las H2.
func TestPlanAreasProposesOneAreaPerH2Section(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"specs/01_requisitos.md": "# Requisitos\n\nIntro RF-000.\n\n## Gestión de usuarios\n\n### RF-001 Alta\n\n### RF-002 Baja\n\n## Informes\n\n### RF-003 Mensual\n",
		"specs/02_glosario.md":   "# Glosario\n\nRF-004 término.\n",
	})
	inv, err := Plan(root, PlanOptions{})
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	got := PlanAreas(inv)
	want := []Area{
		{Source: "specs/01_requisitos.md#gestión-de-usuarios", Document: "specs/01_requisitos.md", Title: "Gestión de usuarios", Units: 3},
		{Source: "specs/01_requisitos.md#informes", Document: "specs/01_requisitos.md", Title: "Informes", Units: 2},
		{Source: "specs/01_requisitos.md#:preambulo", Document: "specs/01_requisitos.md", Title: "Preámbulo", Units: 1},
		{Source: "specs/02_glosario.md", Document: "specs/02_glosario.md", Title: "02_glosario.md", Units: 1},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("áreas = %+v\nquería %+v", got, want)
	}
}
