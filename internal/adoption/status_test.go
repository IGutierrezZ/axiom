package adoption

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// `adopt status` (RF-ADP-08): el avance de la adopción por documento del legado. Todos los
// textos son inventados.

const statusDoc = "## Area A\n\nTexto A.\n\n## Area B\n\nTexto B.\n\n## Area C\n\nTexto C.\n\n## Area D\n\nTexto D.\n"

func statusFixture(t *testing.T, files map[string]string) (root, home string) {
	t.Helper()
	root = t.TempDir()
	writeTree(t, root, files)
	return root, filepath.Join(root, "openspec")
}

func findDoc(t *testing.T, st Status, rel string) DocumentStatus {
	t.Helper()
	for _, d := range st.Documents {
		if d.Path == rel {
			return d
		}
	}
	t.Fatalf("el informe no incluye %s: %+v", rel, st.Documents)
	return DocumentStatus{}
}

func unitStates(d DocumentStatus) map[string]string {
	out := map[string]string{}
	for _, u := range d.Units {
		out[u.Anchor] = u.State
	}
	return out
}

func TestAdoptionStatus_CuentaAdoptadasDescartadasYPendientes(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md": statusDoc,
		"openspec/changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Area A (RF-001)", "docs/req.md#area-a (RF-001)"),
		"openspec/changes/archive/2026-12-01-adopcion-a/adoption.md":         "# Adopción\n\n## Descartado\n\n- docs/req.md#area-b: no es un requisito\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if st.Schema != StatusSchema || StatusSchema != "axiom.openspec-adoption-status/v1" {
		t.Errorf("esquema = %q", st.Schema)
	}
	doc := findDoc(t, st, "docs/req.md")
	if !doc.Exists || doc.Adopted != 1 || doc.Discarded != 1 || doc.Pending != 2 {
		t.Fatalf("recuentos = %+v", doc)
	}
	want := map[string]string{"area-a": StateAdopted, "area-b": StateDiscarded, "area-c": StatePending, "area-d": StatePending}
	if got := unitStates(doc); !reflect.DeepEqual(got, want) {
		t.Fatalf("estados = %v, quería %v", got, want)
	}
	a := doc.Units[0]
	if len(a.Adoptions) != 1 || a.Adoptions[0].Change != "adopcion-a" || a.Adoptions[0].Capability != "cap-a" || !strings.Contains(a.Adoptions[0].Requirement, "RF-001") {
		t.Errorf("adopción de area-a = %+v", a.Adoptions)
	}
	if b := doc.Units[1]; b.Discard == nil || b.Discard.Change != "adopcion-a" || b.Discard.Reason != "no es un requisito" {
		t.Errorf("descarte de area-b = %+v", b.Discard)
	}
	if len(st.Warnings) != 0 {
		t.Errorf("sin avisos esperados: %v", st.Warnings)
	}
}

func TestAdoptionStatus_SpecVivaCuentaComoAdoptada(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md":                  statusDoc,
		"openspec/specs/cap-v/spec.md": "# Spec\n\n## Requirements\n\n### Requirement: Viva (RF-010)\n\nEl sistema DEBE vivir.\n\nOrigen: docs/req.md#area-c (RF-010)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatal(err)
	}
	doc := findDoc(t, st, "docs/req.md")
	if doc.Adopted != 1 || doc.Pending != 3 {
		t.Fatalf("recuentos = %+v", doc)
	}
	c := doc.Units[2]
	if c.State != StateAdopted || len(c.Adoptions) != 1 || c.Adoptions[0].Change != "" || c.Adoptions[0].Capability != "cap-v" {
		t.Errorf("area-c = %+v", c)
	}
}

func TestAdoptionStatus_ActivoCuentaComoPendiente(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md": statusDoc,
		"openspec/changes/adopcion-b/specs/cap-b/spec.md": deltaWithOrigin("Area B (RF-002)", "docs/req.md#area-b (RF-002)"),
		"openspec/changes/adopcion-b/adoption.md":         "# Adopción\n\n## Descartado\n\n- docs/req.md#area-d: sin motivo de negocio\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatal(err)
	}
	doc := findDoc(t, st, "docs/req.md")
	if doc.Adopted != 0 || doc.Discarded != 0 || doc.Pending != 4 {
		t.Fatalf("un cambio activo no cuenta: %+v", doc)
	}
}

func TestAdoptionStatus_AnclaReclamadaDesaparecidaEsAviso(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md":                  statusDoc,
		"openspec/specs/cap-v/spec.md": "# Spec\n\n## Requirements\n\n### Requirement: Viva (RF-010)\n\nEl sistema DEBE vivir.\n\nOrigen: docs/req.md#area-z (RF-010)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatalf("un ancla desaparecida no es un fallo: %v", err)
	}
	if len(st.Warnings) != 1 || !strings.Contains(st.Warnings[0], "docs/req.md#area-z") {
		t.Fatalf("avisos = %v", st.Warnings)
	}
	if doc := findDoc(t, st, "docs/req.md"); doc.Pending != 4 || doc.Adopted != 0 {
		t.Errorf("recuentos = %+v", doc)
	}
}

func TestAdoptionStatus_DocumentoAusente(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"openspec/changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Area A (RF-001)", "docs/borrado.md#area-a (RF-001)"),
	})
	st, err := AdoptionStatus(root, home, StatusOptions{})
	if err != nil {
		t.Fatal(err)
	}
	doc := findDoc(t, st, "docs/borrado.md")
	if doc.Exists || doc.Adopted != 1 || len(doc.Units) != 1 || doc.Units[0].Anchor != "area-a" || doc.Units[0].State != StateAdopted {
		t.Fatalf("documento ausente = %+v", doc)
	}
	if len(st.Warnings) != 1 || !strings.Contains(st.Warnings[0], "docs/borrado.md") {
		t.Errorf("avisos = %v", st.Warnings)
	}
}

func TestAdoptionStatus_OrigenFueraDelWorkspaceSeOmite(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"openspec/specs/cap-v/spec.md": "# Spec\n\n## Requirements\n\n### Requirement: Viva (RF-010)\n\nEl sistema DEBE vivir.\n\nOrigen: ../escape/ajeno.md#area-a (RF-010)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Documents) != 0 {
		t.Fatalf("un origen fuera del workspace no se lee ni se lista: %+v", st.Documents)
	}
	if len(st.Warnings) != 1 || !strings.Contains(st.Warnings[0], "fuera del workspace") {
		t.Errorf("avisos = %v", st.Warnings)
	}
}

func TestAdoptionStatus_ErrorDeLegacySourcesEsAviso(t *testing.T) {
	root, home := statusFixture(t, map[string]string{"docs/req.md": statusDoc})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/no-existe.md"}})
	if err != nil {
		t.Fatalf("un origen del legado inválido es un aviso: %v", err)
	}
	if len(st.Warnings) != 1 || !strings.Contains(st.Warnings[0], LegacySourcesKey) {
		t.Fatalf("avisos = %v", st.Warnings)
	}
}

func TestAdoptionStatus_SinDocumentosYDeterminista(t *testing.T) {
	root, home := statusFixture(t, map[string]string{"README.txt": "nada"})
	st, err := AdoptionStatus(root, home, StatusOptions{})
	if err != nil || len(st.Documents) != 0 || st.Documents == nil || st.Warnings == nil {
		t.Fatalf("sin documentos: %+v, %v", st, err)
	}
	root, home = statusFixture(t, map[string]string{
		"docs/b.md": statusDoc, "docs/a.md": statusDoc, "docs/m.docx": "binario",
	})
	opts := StatusOptions{LegacySources: []string{"docs"}}
	first, _ := AdoptionStatus(root, home, opts)
	second, _ := AdoptionStatus(root, home, opts)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("dos ejecuciones difieren:\n%+v\n%+v", first, second)
	}
	var paths []string
	for _, d := range first.Documents {
		paths = append(paths, d.Path)
	}
	if !reflect.DeepEqual(paths, []string{"docs/a.md", "docs/b.md", "docs/m.docx"}) {
		t.Errorf("documentos = %v", paths)
	}
	if bin := findDoc(t, first, "docs/m.docx"); len(bin.Units) != 1 || bin.Pending != 1 {
		t.Errorf("un binario es una unidad de fichero entero: %+v", bin)
	}
}

func TestAdoptionStatus_EntradaDeLaSpecVivaCuentaComoAdoptada(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md":                      statusDoc,
		"openspec/specs/cap-v/glosario.md": "# Glosario\n\n### Area C\n\nDefinición de prueba.\n\nOrigen: docs/req.md#area-c\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatal(err)
	}
	doc := findDoc(t, st, "docs/req.md")
	if doc.Adopted != 1 || doc.Pending != 3 {
		t.Fatalf("recuentos = %+v", doc)
	}
	c := doc.Units[2]
	if c.State != StateAdopted || len(c.Adoptions) != 1 || c.Adoptions[0].Document != "glosario" ||
		c.Adoptions[0].Capability != "cap-v" || c.Adoptions[0].Requirement != "Area C" || c.Adoptions[0].Change != "" {
		t.Errorf("area-c = %+v", c)
	}
}

// H-127: un `Origen:` o un descarte sin ancla de un documento con secciones solo reclama un
// fichero entero; `status` deja las secciones pendientes y explica por qué.
func TestAdoptionStatus_ReclamacionSinAnclaDeUnDocumentoConSeccionesAvisa(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/req.md": statusDoc,
		"openspec/changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Area A (RF-001)", "docs/req.md (RF-001)"),
		"openspec/changes/archive/2026-12-01-adopcion-a/adoption.md":         "# Adopción\n\n## Descartado\n\n- docs/req.md: no aplica\n",
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/req.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if doc := findDoc(t, st, "docs/req.md"); doc.Pending != 4 || doc.Adopted != 0 || doc.Discarded != 0 {
		t.Fatalf("sin ancla no se reclama ninguna sección: %+v", doc)
	}
	if len(st.Warnings) != 2 {
		t.Fatalf("un aviso por reclamación sin ancla: %v", st.Warnings)
	}
	joined := strings.Join(st.Warnings, "\n")
	for _, want := range []string{"`docs/req.md` se cita sin ancla en un `Origen:` de el cambio archivado adopcion-a", "en un descarte", "4 secciones", "`docs/req.md#<ancla>`"} {
		if !strings.Contains(joined, want) {
			t.Errorf("los avisos deben contener %q: %v", want, st.Warnings)
		}
	}
}

// H-127: en un fichero sin encabezados el `Origen:` sin ancla es la forma correcta y no avisa.
func TestAdoptionStatus_ReclamacionSinAnclaDeUnFicheroEnteroNoAvisa(t *testing.T) {
	root, home := statusFixture(t, map[string]string{
		"docs/notas.md": "Solo texto con RF-001.\n",
		"openspec/changes/archive/2026-12-01-adopcion-a/specs/cap-a/spec.md": deltaWithOrigin("Notas (RF-001)", "docs/notas.md (RF-001)"),
	})
	st, err := AdoptionStatus(root, home, StatusOptions{LegacySources: []string{"docs/notas.md"}})
	if err != nil {
		t.Fatal(err)
	}
	if doc := findDoc(t, st, "docs/notas.md"); doc.Adopted != 1 || doc.Pending != 0 || len(st.Warnings) != 0 {
		t.Fatalf("documento = %+v, avisos = %v", doc, st.Warnings)
	}
}
