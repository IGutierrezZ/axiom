package adoption

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Adopción por áreas (H-14): alcance con Sources, exclusiones y documentos nombrados.

func TestScan_SourcesAcotanYGuardanElAlcance(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"specs/dominio-a/requisitos.md": requisitosDoc,
		"specs/dominio-b/requisitos.md": requisitosDoc,
		"specs/notas.md":                "# Notas sin identificadores\n\n## Una sección\n",
		"docs/prd.md":                   requisitosDoc,
	})
	inv, err := Scan(root, ScanOptions{Sources: []string{"specs/notas.md", "specs/dominio-a", "specs/dominio-a/requisitos.md"}})
	if err != nil {
		t.Fatal(err)
	}
	// El documento nombrado es origen aunque no traiga identificadores; la carpeta se
	// recorre con las reglas ordinarias; los repetidos cuentan una vez.
	if got := sourcePaths(inv); !reflect.DeepEqual(got, []string{"specs/dominio-a/requisitos.md", "specs/notas.md"}) {
		t.Fatalf("orígenes = %v", got)
	}
	if want := []string{"specs/dominio-a", "specs/dominio-a/requisitos.md", "specs/notas.md"}; !reflect.DeepEqual(inv.Scope, want) {
		t.Fatalf("scope = %v, quería %v", inv.Scope, want)
	}
	// Sin Sources no hay alcance y el inventario no lleva el campo.
	full := mustScan(t, root)
	if full.Scope != nil {
		t.Fatalf("sin Sources, scope = %v", full.Scope)
	}
	data, err := full.Marshal()
	if err != nil || strings.Contains(string(data), "scope") {
		t.Fatalf("el inventario sin alcance no debe llevar `scope` (err %v):\n%s", err, data)
	}
}

func TestScan_DocumentoNombradoHasta32MiB(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"specs/grande.md": "# RF-001 Grande\n" + strings.Repeat("x", 3<<20)})
	inv, err := Scan(root, ScanOptions{Sources: []string{"specs/grande.md"}})
	if err != nil || len(inv.Sources) != 1 || len(inv.Warnings) != 0 {
		t.Fatalf("inventario = %+v, err = %v", inv, err)
	}

	// Al recorrer carpetas el mismo documento solo se avisa, con la continuación --source.
	walked := mustScan(t, root)
	if len(walked.Sources) != 0 || len(walked.Warnings) != 1 || !strings.Contains(walked.Warnings[0], "--source specs/grande.md") {
		t.Fatalf("recorrido: orígenes = %v, avisos = %v", sourcePaths(walked), walked.Warnings)
	}

	huge := filepath.Join(root, "specs", "enorme.md")
	if err := os.WriteFile(huge, make([]byte, maxSourceFileSize+1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Scan(root, ScanOptions{Sources: []string{"specs/enorme.md"}}); err == nil || !strings.Contains(err.Error(), "32 MiB") {
		t.Fatalf("un documento de más de 32 MiB debe negarse: %v", err)
	}
}

func TestScan_ExclusionesPorDefectoYTechnicalContext(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"docs/requisitos.md":       requisitosDoc,
		"Context/arquitectura.md":  "# RF-100 x\n",
		"docs/informes/i.md":       "# RF-101 x\n",
		"docs/planes/p.md":         "# RF-102 x\n",
		"adrs/0001.md":             "# RF-103 x\n",
		"docs/decisions/d1.md":     "# RF-104 x\n",
		"conocimiento/glosario.md": "# RF-105 x\n",
		"conocimiento/otro/x.md":   "# RF-106 x\n",
	})
	opts := ScanOptions{ContextPaths: []string{"conocimiento/glosario.md", "conocimiento/otro/"}}
	inv, err := Scan(root, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got := sourcePaths(inv); !reflect.DeepEqual(got, []string{"docs/requisitos.md"}) {
		t.Fatalf("orígenes = %v, quería solo docs/requisitos.md", got)
	}
	// docs/decisions sigue siendo candidato a technical_context aunque no se recorra.
	found := false
	for _, c := range inv.ContextCandidates {
		found = found || c.Path == "docs/decisions/"
	}
	if !found {
		t.Fatalf("docs/decisions/ debe seguir proponiéndose: %+v", inv.ContextCandidates)
	}

	opts.NoDefaultExcludes = true
	all, err := Scan(root, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Sources) != 8 {
		t.Fatalf("con NoDefaultExcludes, orígenes = %v", sourcePaths(all))
	}
}

func TestScan_SourcesInvalidos(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"docs/requisitos.md":    requisitosDoc,
		"docs/requirements.txt": "flask\n",
		"odd/tasks/x.md":        "# RF-001\n",
		".privado/r.md":         "# RF-001\n",
	})
	for _, source := range []string{"", ".", "..", "docs/falta.md", "odd/tasks/x.md", ".privado/r.md", "docs/requirements.txt", filepath.Join(t.TempDir(), "fuera.md")} {
		if _, err := Scan(root, ScanOptions{Sources: []string{source}}); err == nil || !strings.Contains(err.Error(), "--source") {
			t.Errorf("Sources %q debe negarse nombrando --source: %v", source, err)
		}
	}
	// Una ruta absoluta dentro del workspace es válida y se guarda relativa.
	inv, err := Scan(root, ScanOptions{Sources: []string{filepath.Join(root, "docs", "requisitos.md")}})
	if err != nil || !reflect.DeepEqual(inv.Scope, []string{"docs/requisitos.md"}) {
		t.Fatalf("scope = %v, err = %v", inv.Scope, err)
	}
}

func TestSourceFlags(t *testing.T) {
	if got := SourceFlags(nil); got != "" {
		t.Fatalf("sin alcance = %q", got)
	}
	if got := SourceFlags([]string{"specs/a.md", "docs/con espacio"}); got != " --source specs/a.md --source 'docs/con espacio'" && got != ` --source specs/a.md --source "docs/con espacio"` {
		t.Fatalf("banderas = %q", got)
	}
}
