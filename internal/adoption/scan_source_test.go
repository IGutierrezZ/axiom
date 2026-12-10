package adoption

import (
	"crypto/sha256"
	"encoding/hex"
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

// Alcance por sección (RF-ADP-07): `--source <documento>#<ancla>`.

const areasDoc = "# Doc\n\nIntro.\n\n## Area A\n\nTexto A.\n\n### A1\n\nTexto A1.\n\n#### detalle\n\nDetalle.\n\n## Area B\n\nTexto B.\n\n### B1\n\nTexto B1.\n"

func scanAreas(t *testing.T, sources ...string) (Inventory, error) {
	t.Helper()
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/req.md": areasDoc})
	return Scan(root, ScanOptions{Sources: sources})
}

func TestScan_SourceConAnclaAcotaLaSeccionYSusSubsecciones(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md#area-a")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.Scope, []string{"docs/req.md#area-a"}) {
		t.Fatalf("scope = %v", inv.Scope)
	}
	if len(inv.Sources) != 1 || inv.Sources[0].Path != "docs/req.md" {
		t.Fatalf("orígenes = %v", sourcePaths(inv))
	}
	if got := anchorsOf(inv.Sources[0].Units); !reflect.DeepEqual(got, []string{"area-a", "a1"}) {
		t.Fatalf("unidades = %v, quería [area-a a1]", got)
	}
	want, err := SectionDigest(areasDoc, []string{"area-a"})
	if err != nil || inv.Sources[0].SHA256 != want {
		t.Fatalf("SHA256 = %s, quería la huella de la sección %s (err %v)", inv.Sources[0].SHA256, want, err)
	}
}

func TestScan_SourceConAnclaInexistente(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md#area-z")
	if err == nil {
		t.Fatal("un ancla inexistente debe dar error")
	}
	for _, want := range []string{"--source docs/req.md#area-z", "#area-z", "#:preambulo", "#area-a", "#b1", "6 en total"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("el error no contiene %q: %v", want, err)
		}
	}
	if len(inv.Sources) != 0 {
		t.Fatalf("no debe devolver inventario: %+v", inv)
	}
}

func TestScan_SourceConAnclaEnBinarioOCarpeta(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/req.md": areasDoc, "docs/spec.docx": "binario"})
	for _, source := range []string{"docs/spec.docx#x", "docs#area-a"} {
		_, err := Scan(root, ScanOptions{Sources: []string{source}})
		if err == nil || !strings.Contains(err.Error(), "--source "+source) {
			t.Errorf("%q debe rechazarse nombrándolo: %v", source, err)
		}
	}
}

func TestScan_SourceConAnclaVacia(t *testing.T) {
	_, err := scanAreas(t, "docs/req.md#")
	if err == nil || !strings.Contains(err.Error(), "--source docs/req.md#") {
		t.Fatalf("un ancla vacía debe rechazarse nombrando la entrada: %v", err)
	}
}

func TestScan_DocumentoEnteroAbsorbeSusAnclas(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md#area-a", "docs/req.md")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.Scope, []string{"docs/req.md"}) {
		t.Fatalf("scope = %v, quería [docs/req.md]", inv.Scope)
	}
	if got := anchorsOf(inv.Sources[0].Units); len(got) != 5 {
		t.Fatalf("unidades = %v, quería el documento entero", got)
	}
	whole := sha256.Sum256([]byte(areasDoc))
	if inv.Sources[0].SHA256 != hex.EncodeToString(whole[:]) {
		t.Fatal("con el documento entero la huella es la del fichero")
	}
}

func TestScan_DosAnclasAnidadas(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md#area-a", "docs/req.md#a1", "docs/req.md#a1")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"docs/req.md#a1", "docs/req.md#area-a"}; !reflect.DeepEqual(inv.Scope, want) {
		t.Fatalf("scope = %v, quería %v", inv.Scope, want)
	}
	if got := anchorsOf(inv.Sources[0].Units); !reflect.DeepEqual(got, []string{"area-a", "a1"}) {
		t.Fatalf("unidades = %v, quería la unión sin repetir", got)
	}
}

func TestScan_AnclaDentroDeCarpetaDelAlcanceSeRechaza(t *testing.T) {
	_, err := scanAreas(t, "docs", "docs/req.md#area-a")
	if err == nil || !strings.Contains(err.Error(), "--source docs/req.md#area-a") || !strings.Contains(err.Error(), "dentro de la carpeta `docs`") {
		t.Fatalf("el ancla dentro de una carpeta del alcance debe rechazarse: %v", err)
	}
}

func TestScan_FicheroConAlmohadillaEnElNombre(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{"docs/req#v2.md": areasDoc})
	inv, err := Scan(root, ScanOptions{Sources: []string{"docs/req#v2.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.Scope, []string{"docs/req#v2.md"}) || len(inv.Sources) != 1 || len(inv.Sources[0].Units) != 5 {
		t.Fatalf("scope = %v, orígenes = %v", inv.Scope, sourcePaths(inv))
	}
}

func TestScan_SinAnclaElSHA256EsElDelFichero(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(areasDoc))
	if inv.Sources[0].SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("SHA256 = %s, quería el del fichero", inv.Sources[0].SHA256)
	}
}

// H-134: `--source documento#:preambulo` inventaría las unidades fuera de toda H2, guarda el
// alcance con el ancla reservada y su huella es la del preámbulo.
func TestScan_SourceDelPreambulo(t *testing.T) {
	inv, err := scanAreas(t, "docs/req.md#"+PreambleAnchor)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.Scope, []string{"docs/req.md#:preambulo"}) {
		t.Fatalf("scope = %v", inv.Scope)
	}
	if got := anchorsOf(inv.Sources[0].Units); !reflect.DeepEqual(got, []string{"doc"}) {
		t.Fatalf("unidades = %v, quería [doc]", got)
	}
	want, err := SectionDigest(areasDoc, []string{PreambleAnchor})
	if err != nil || inv.Sources[0].SHA256 != want {
		t.Fatalf("SHA256 = %s, quería la huella del preámbulo %s (err %v)", inv.Sources[0].SHA256, want, err)
	}
}
