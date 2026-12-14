package adoption

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

func writeLegacyFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func mustPattern(t *testing.T, templates ...string) reqid.Pattern {
	t.Helper()
	pattern, err := reqid.ParseList(templates)
	if err != nil {
		t.Fatal(err)
	}
	return pattern
}

// H-24: LegacyIDs lee con el patrón del proyecto los identificadores del legado declarado,
// con las exclusiones del escaneo.
func TestLegacyIDsReadsEverySeriesOfTheDeclaredSources(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{
		"docs/fichajes.md":          "# Fichajes\n\n## RF-TIM-001 Fichar\n\nVer RF-TIM-004 y RF-5008-01.\n",
		"legado/hu/historias.md":    "# Historias\n\n## RF-5008-02 Corregir\n\nTexto. NFR-007.\n",
		"legado/context/notas.md":   "# Notas\n\nRF-TIM-099 no cuenta: context/ se excluye.\n",
		"otros/fuera-del-legado.md": "# Otros\n\n## RF-TIM-050 No declarado\n",
	})
	pattern := mustPattern(t, "RF-<DOM>-<NNN>", "RF-<n>-<NN>")
	read, err := LegacyIDs(root, []string{"docs/fichajes.md", "legado"}, nil, pattern)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"RF-5008-01", "RF-5008-02", "RF-TIM-001", "RF-TIM-004"}; !reflect.DeepEqual(read.IDs, want) {
		t.Fatalf("LegacyIDs = %q, quiero %q (NFR-007 no es del patrón; context/ y lo no declarado no cuentan)", read.IDs, want)
	}

	_, err = LegacyIDs(root, []string{"docs/no-existe.md"}, nil, pattern)
	if err == nil || !strings.Contains(err.Error(), "docs/no-existe.md") {
		t.Fatalf("un origen que no existe es un error que lo nombra: %v", err)
	}
}

// H-96: el legado se lee entero, sin el tope de 2000 ficheros candidatos del escaneo.
func TestLegacyIDsSinTopeDeCandidatos(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{}
	for i := 0; i < 2001; i++ {
		files[fmt.Sprintf("legado/n%04d.md", i)] = "# Nota\n"
	}
	files["legado/zz-ultimo.md"] = "# Último\n\n## RF-TIM-009 Tarde\n"
	writeLegacyFiles(t, root, files)

	read, err := LegacyIDs(root, []string{"legado"}, nil, mustPattern(t, "RF-<DOM>-<NNN>"))
	if err != nil {
		t.Fatalf("con más de 2000 candidatos no debe fallar: %v", err)
	}
	if want := []string{"RF-TIM-009"}; !reflect.DeepEqual(read.IDs, want) {
		t.Fatalf("IDs = %q, quiero %q", read.IDs, want)
	}
}

func TestLegacyIDsExcluyeTechnicalContext(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{
		"legado/req.md":          "# Req\n\n## RF-TIM-001 Uno\n",
		"legado/arquitectura.md": "# Arquitectura\n\nRF-TIM-070 no es un requisito.\n",
		"legado/ctx/diseno.md":   "# Diseño\n\nRF-TIM-071 tampoco.\n",
	})
	read, err := LegacyIDs(root, []string{"legado"}, []string{"legado/arquitectura.md", "legado/ctx"}, mustPattern(t, "RF-<DOM>-<NNN>"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"RF-TIM-001"}; !reflect.DeepEqual(read.IDs, want) {
		t.Fatalf("IDs = %q, quiero %q (technical_context no ocupa números)", read.IDs, want)
	}
}

func TestLegacyIDsLeeTextosSinNombreDeRequisitos(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{"legado/notas.md": "# Notas\n\nKV-001 y KV-002 del legado.\n"})
	read, err := LegacyIDs(root, []string{"legado"}, nil, mustPattern(t, "KV-<NNN>"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"KV-001", "KV-002"}; !reflect.DeepEqual(read.IDs, want) {
		t.Fatalf("IDs = %q, quiero %q (se lee todo texto, sin filtro de nombre ni de IDs ajenos)", read.IDs, want)
	}
}

func TestLegacyIDsErrorNombraLaClave(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{"legado/a.md": "# A\n"})
	pattern := mustPattern(t, "RF-<DOM>-<NNN>")
	for name, source := range map[string]string{
		"inexistente": "docs/no-existe.md",
		"vacío":       " ",
		"fuera":       "../fuera",
		"ancla":       "legado/a.md#seccion",
	} {
		_, err := LegacyIDs(root, []string{source}, nil, pattern)
		if err == nil {
			t.Fatalf("%s: quería un error", name)
		}
		if !strings.Contains(err.Error(), LegacySourcesKey) || strings.Contains(err.Error(), "--source") {
			t.Errorf("%s: el error debe nombrar %s y no --source: %v", name, LegacySourcesKey, err)
		}
	}
}

func TestLegacyIDsAvisaDeUnBinarioEnSingular(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{"legado/a.pdf": "binario"})
	read, err := LegacyIDs(root, []string{"legado"}, nil, mustPattern(t, "RF-<DOM>-<NNN>"))
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Warnings) != 1 || !strings.HasPrefix(read.Warnings[0], "1 binario del legado (.docx, .xlsx, .pdf) no se lee ") {
		t.Errorf("aviso de un solo binario: %v", read.Warnings)
	}
}

func TestLegacyIDsAvisaDeBinariosYFicherosGrandes(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"legado/ok.md": "# Ok\n\n## RF-TIM-001 Uno\n"}
	for _, n := range []string{"a.docx", "b.pdf", "c.xlsx", "d.docx"} {
		files["legado/"+n] = "binario"
	}
	writeLegacyFiles(t, root, files)
	big, err := os.Create(filepath.Join(root, "legado", "grande.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := big.Truncate(maxSourceFileSize + 1); err != nil {
		t.Fatal(err)
	}
	big.Close()

	read, err := LegacyIDs(root, []string{"legado"}, nil, mustPattern(t, "RF-<DOM>-<NNN>"))
	if err != nil {
		t.Fatalf("binarios y ficheros grandes no son un error: %v", err)
	}
	if want := []string{"RF-TIM-001"}; !reflect.DeepEqual(read.IDs, want) {
		t.Fatalf("IDs = %q, quiero %q", read.IDs, want)
	}
	if len(read.Warnings) != 2 {
		t.Fatalf("avisos = %q, quiero uno por el fichero grande y uno que resume los binarios", read.Warnings)
	}
	all := strings.Join(read.Warnings, "\n")
	for _, want := range []string{"legado/grande.md supera 32 MiB", "4 binarios", "legado/a.docx", "legado/b.pdf", "legado/c.xlsx"} {
		if !strings.Contains(all, want) {
			t.Errorf("los avisos no contienen %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "legado/d.docx") {
		t.Errorf("el aviso nombra como mucho tres ejemplos:\n%s", all)
	}
}

// El recorrido del legado y el de scan excluyen lo mismo: una tabla común de rutas.
func TestLegacyWalkYScanCompartenExclusiones(t *testing.T) {
	root := t.TempDir()
	body := "# Req\n\n## RF-TIM-001 Uno\n"
	rels := []string{
		"legado/ok.md", "legado/sub/ok.md",
		"legado/context/c.md", "legado/adr/a.md", "legado/reports/r.md", "legado/plans/p.md",
		"legado/node_modules/n.md", "legado/vendor/v.md", "legado/testdata/t.md",
		"legado/.oculto/h.md", "legado/odd/o.md", "legado/openspec/s.md",
		"legado/ctx/propio.md", "legado/excluida/e.md",
	}
	files := map[string]string{}
	for _, rel := range rels {
		files[rel] = body
	}
	writeLegacyFiles(t, root, files)
	contextPaths := []string{"legado/ctx", "legado/excluida"}

	inv, err := Scan(root, ScanOptions{Sources: []string{"legado"}, ContextPaths: contextPaths})
	if err != nil {
		t.Fatal(err)
	}
	var fromScan []string
	for _, src := range inv.Sources {
		fromScan = append(fromScan, src.Path)
	}
	var fromWalk []string
	if err := walkLegacy(root, []string{"legado"}, contextPaths, func(f legacyFile) { fromWalk = append(fromWalk, f.Rel) }); err != nil {
		t.Fatal(err)
	}
	sort.Strings(fromScan)
	sort.Strings(fromWalk)
	if want := []string{"legado/ok.md", "legado/sub/ok.md"}; !reflect.DeepEqual(fromScan, want) {
		t.Fatalf("scan = %q, quiero %q", fromScan, want)
	}
	if !reflect.DeepEqual(fromScan, fromWalk) {
		t.Fatalf("walkLegacy = %q, scan = %q: deben excluir lo mismo", fromWalk, fromScan)
	}
}

// H-96: una carpeta con más de maxFiles candidatos avisa, sin leer contenido y sin fallar.
func TestAuditLegacy_CarpetaGrande(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{"pequena/a.md": "# A\n"}
	for i := 0; i < maxFiles+1; i++ {
		files[fmt.Sprintf("grande/n%04d.md", i)] = ""
	}
	writeLegacyFiles(t, root, files)

	audit := AuditLegacy(root, []string{"grande", "pequena"}, nil)
	if len(audit.Problems) != 0 {
		t.Fatalf("una carpeta grande no es un problema: %q", audit.Problems)
	}
	got := audit.Notes
	if len(got) != 1 {
		t.Fatalf("avisos = %q, quería uno solo (la carpeta pequeña no avisa)", got)
	}
	for _, want := range []string{"sdd.legacy_sources", "`grande`", "2000", "archive-integrate", "--source"} {
		if !strings.Contains(got[0], want) {
			t.Errorf("el aviso %q no contiene %q", got[0], want)
		}
	}

	// Justo en el tope no avisa: es la misma condición que LimitError en el escaneo.
	exact := t.TempDir()
	atLimit := map[string]string{}
	for i := 0; i < maxFiles; i++ {
		atLimit[fmt.Sprintf("justo/n%04d.md", i)] = ""
	}
	writeLegacyFiles(t, exact, atLimit)
	if got := AuditLegacy(exact, []string{"justo"}, nil).Warnings(); len(got) != 0 {
		t.Fatalf("con %d candidatos no debe avisar: %q", maxFiles, got)
	}
}

// H-96 y H-78: los binarios se listan y una entrada ausente o inválida es un aviso por entrada.
func TestAuditLegacy_BinariosYAusentes(t *testing.T) {
	root := t.TempDir()
	writeLegacyFiles(t, root, map[string]string{
		"legado/a.docx":         "x",
		"legado/sub/b.pdf":      "x",
		"legado/sub/c.xlsx":     "x",
		"legado/sub/d.pdf":      "x",
		"legado/notas.md":       "# Notas\n",
		"legado/ctx/excluida.d": "x",
		"solo/ok.md":            "# Ok\n",
	})

	audit := AuditLegacy(root, []string{"legado", "no-existe", "solo", "../fuera"}, nil)
	if len(audit.Problems) != 2 || len(audit.Notes) != 1 || !strings.Contains(audit.Notes[0], "4 binarios") {
		t.Fatalf("problemas = %q (ausente e inválida), notas = %q (binarios)", audit.Problems, audit.Notes)
	}
	got := audit.Warnings()
	if len(got) != 3 {
		t.Fatalf("avisos = %q, quería binarios, ausente e inválida (la carpeta sana no avisa)", got)
	}
	joined := strings.Join(got, "\n")
	for _, want := range []string{"4 binarios", "legado/a.docx", ", …", "no-existe", "../fuera", "sdd.legacy_sources"} {
		if !strings.Contains(joined, want) {
			t.Errorf("los avisos no contienen %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "`solo`") || strings.Contains(joined, "solo/ok.md") {
		t.Errorf("una entrada sana no avisa:\n%s", joined)
	}
	if got := AuditLegacy(root, nil, nil).Warnings(); got != nil {
		t.Fatalf("sin entradas no hay avisos: %q", got)
	}
}
