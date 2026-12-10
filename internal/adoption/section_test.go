package adoption

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// Alcance por sección (RF-ADP-07): delimitación de unidades y huella por sección. Todos los
// textos son inventados.

const seccionesDoc = "# Doc\n\nIntro.\n\n## Area A\n\nTexto A.\n\n### A1\n\nTexto A1.\n\n#### detalle\n\nDetalle de A1.\n\n## Area B\n\nTexto B.\n\n### B1\n\nTexto B1.\n"

func anchorsOf(units []Unit) []string {
	out := make([]string, 0, len(units))
	for _, u := range units {
		out = append(out, u.Anchor)
	}
	return out
}

func TestSectionUnits_SeccionConSubseccionesHastaNivelIgualOSuperior(t *testing.T) {
	units := Units(seccionesDoc, "doc.md")
	if got := anchorsOf(units); !reflect.DeepEqual(got, []string{"doc", "area-a", "a1", "area-b", "b1"}) {
		t.Fatalf("unidades del documento = %v (el H4 no es unidad)", got)
	}
	got, err := SectionUnits(units, []string{"area-a"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"area-a", "a1"}; !reflect.DeepEqual(anchorsOf(got), want) {
		t.Fatalf("sección area-a = %v, quería %v", anchorsOf(got), want)
	}
	// Una subsección termina en el siguiente encabezado de nivel igual o superior.
	got, err = SectionUnits(units, []string{"a1"})
	if err != nil || !reflect.DeepEqual(anchorsOf(got), []string{"a1"}) {
		t.Fatalf("sección a1 = %v, err = %v", anchorsOf(got), err)
	}
	// El H1 abarca todo el documento.
	got, err = SectionUnits(units, []string{"doc"})
	if err != nil || len(got) != 5 {
		t.Fatalf("sección doc = %v, err = %v", anchorsOf(got), err)
	}
}

func TestSectionUnits_DosAnclasAnidadasDanLaUnion(t *testing.T) {
	units := Units(seccionesDoc, "doc.md")
	got, err := SectionUnits(units, []string{"a1", "area-a"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"area-a", "a1"}; !reflect.DeepEqual(anchorsOf(got), want) {
		t.Fatalf("unión = %v, quería %v (orden de documento, sin repetir)", anchorsOf(got), want)
	}
	got, err = SectionUnits(units, []string{"b1", "area-a"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"area-a", "a1", "b1"}; !reflect.DeepEqual(anchorsOf(got), want) {
		t.Fatalf("unión disjunta = %v, quería %v", anchorsOf(got), want)
	}
}

func TestSectionUnits_AnclaInexistenteDevuelveLasValidas(t *testing.T) {
	units := Units(seccionesDoc, "doc.md")
	_, err := SectionUnits(units, []string{"area-a", "area-z"})
	var anchorErr *AnchorError
	if !errors.As(err, &anchorErr) {
		t.Fatalf("error = %v, quería *AnchorError", err)
	}
	if !reflect.DeepEqual(anchorErr.Missing, []string{"area-z"}) {
		t.Fatalf("Missing = %v", anchorErr.Missing)
	}
	if want := []string{PreambleAnchor, "doc", "area-a", "a1", "area-b", "b1"}; !reflect.DeepEqual(anchorErr.Valid, want) {
		t.Fatalf("Valid = %v, quería %v", anchorErr.Valid, want)
	}

	// Un documento sin encabezados H1–H3 no admite ancla.
	plain := Units("Solo texto, sin encabezados.\n", "notas.md")
	_, err = SectionUnits(plain, []string{"x"})
	if !errors.As(err, &anchorErr) || len(anchorErr.Valid) != 0 || !strings.Contains(err.Error(), "no admite ancla") {
		t.Fatalf("documento sin encabezados: error = %v", err)
	}
}

func TestSectionDigest_SoloCubreElTextoDeLaSeccion(t *testing.T) {
	base, err := SectionDigest(seccionesDoc, []string{"area-a"})
	if err != nil || len(base) != 64 {
		t.Fatalf("huella = %q, err = %v", base, err)
	}
	// Editar otra sección no cambia la huella.
	other := strings.Replace(seccionesDoc, "Texto B.", "Texto B editado.", 1)
	if got, _ := SectionDigest(other, []string{"area-a"}); got != base {
		t.Fatal("editar otra sección cambió la huella de area-a")
	}
	intro := strings.Replace(seccionesDoc, "Intro.", "Intro editada.", 1)
	if got, _ := SectionDigest(intro, []string{"area-a"}); got != base {
		t.Fatal("editar el texto previo al encabezado cambió la huella de area-a")
	}
	// Editar la sección, su subsección o su H4 sí la cambia.
	for _, edit := range []string{"Texto A.", "Texto A1.", "Detalle de A1."} {
		edited := strings.Replace(seccionesDoc, edit, edit+" Más.", 1)
		if got, _ := SectionDigest(edited, []string{"area-a"}); got == base {
			t.Errorf("editar %q no cambió la huella de area-a", edit)
		}
	}
	if _, err := SectionDigest(seccionesDoc, []string{"area-z"}); err == nil {
		t.Fatal("un ancla inexistente debe dar error")
	}
}

func TestSectionDigest_VariasSeccionesEnOrdenSinDuplicar(t *testing.T) {
	ab, err := SectionDigest(seccionesDoc, []string{"area-a", "area-b"})
	if err != nil {
		t.Fatal(err)
	}
	if ba, _ := SectionDigest(seccionesDoc, []string{"area-b", "area-a"}); ba != ab {
		t.Fatal("el orden de las anclas no debe cambiar la huella")
	}
	a, _ := SectionDigest(seccionesDoc, []string{"area-a"})
	if nested, _ := SectionDigest(seccionesDoc, []string{"area-a", "a1"}); nested != a {
		t.Fatal("una sección anidada en otra no debe duplicarse en la huella")
	}
	if ab == a {
		t.Fatal("dos secciones disjuntas deben dar una huella distinta de la de una sola")
	}
}

func TestSectionDigest_IgnoraElFinDeLinea(t *testing.T) {
	lf, err := SectionDigest(seccionesDoc, []string{"area-a"})
	if err != nil {
		t.Fatal(err)
	}
	crlf, err := SectionDigest(strings.ReplaceAll(seccionesDoc, "\n", "\r\n"), []string{"area-a"})
	if err != nil || crlf != lf {
		t.Fatalf("la huella con CRLF (%s) debe igualar la de LF (%s), err = %v", crlf, lf, err)
	}
}

func TestScopeAnchors(t *testing.T) {
	scope := []string{"docs/a.md#b", "docs/a.md#a", "docs/otro.md#z", "docs/a.md#b", "docs/c.md"}
	if got := ScopeAnchors(scope, "docs/a.md"); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("anclas de docs/a.md = %v", got)
	}
	if got := ScopeAnchors(scope, "docs/c.md"); got != nil {
		t.Fatalf("documento entero debe dar nil, da %v", got)
	}
	if got := ScopeAnchors(append(scope, "docs/a.md"), "docs/a.md"); got != nil {
		t.Fatalf("el documento entero absorbe sus anclas, da %v", got)
	}
	if got := ScopeAnchors(nil, "docs/a.md"); got != nil {
		t.Fatalf("sin alcance debe dar nil, da %v", got)
	}
}

// H-134: el preámbulo son las unidades fuera de toda sección H2 (cada H1 y las H3 que cuelgan
// de una H1 antes de su primera H2); `#:preambulo` las selecciona sin arrastrar las H2.
const preambuloDoc = "Texto previo RF-009.\n\n# T1\n\nIntro RF-010.\n\n### Nota\n\nNota.\n\n## A\n\nTexto A.\n\n### A1\n\nTexto A1.\n\n# T2\n\nOtra intro.\n\n## B\n\nTexto B.\n"

func TestSectionUnits_PreambuloSeleccionaLasUnidadesFueraDeLasH2(t *testing.T) {
	units := Units(preambuloDoc, "doc.md")
	got, err := SectionUnits(units, []string{PreambleAnchor})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"t1", "nota", "t2"}; !reflect.DeepEqual(anchorsOf(got), want) {
		t.Fatalf("preámbulo = %v, quería %v", anchorsOf(got), want)
	}
	// Combinado con una sección, la unión va en orden de documento.
	got, err = SectionUnits(units, []string{"a", PreambleAnchor})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"t1", "nota", "a", "a1", "t2"}; !reflect.DeepEqual(anchorsOf(got), want) {
		t.Fatalf("unión = %v, quería %v", anchorsOf(got), want)
	}
	// El documento de las otras pruebas: su preámbulo es el H1.
	if got, err := SectionUnits(Units(seccionesDoc, "doc.md"), []string{PreambleAnchor}); err != nil || !reflect.DeepEqual(anchorsOf(got), []string{"doc"}) {
		t.Fatalf("preámbulo de seccionesDoc = %v, err = %v", anchorsOf(got), err)
	}
}

// H-134: sin H2, o sin nada fuera de ellas, no hay preámbulo: `#:preambulo` es un ancla
// inexistente y no figura entre las válidas; con preámbulo encabeza la lista.
func TestSectionUnits_PreambuloSoloExisteConH2YAlgoFueraDeEllas(t *testing.T) {
	var anchorErr *AnchorError
	for _, doc := range []string{"# Doc\n\nTexto.\n\n### Detalle\n", "## A\n\nTexto.\n\n### A1\n\n## B\n", "Solo texto.\n"} {
		_, err := SectionUnits(Units(doc, "doc.md"), []string{PreambleAnchor})
		if !errors.As(err, &anchorErr) || slicesContains(anchorErr.Valid, PreambleAnchor) {
			t.Errorf("%q: error = %v, quería un ancla inexistente sin %s entre las válidas", doc, err, PreambleAnchor)
		}
	}
	_, err := SectionUnits(Units(seccionesDoc, "doc.md"), []string{"area-z"})
	if !errors.As(err, &anchorErr) || len(anchorErr.Valid) == 0 || anchorErr.Valid[0] != PreambleAnchor {
		t.Fatalf("con preámbulo, %s encabeza las anclas válidas: %v", PreambleAnchor, err)
	}
}

func slicesContains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// H-134: la huella del preámbulo cubre las líneas fuera de toda H2, también las anteriores al
// primer encabezado, y ninguna de las secciones H2; la de una H2 no cambia.
func TestSectionDigest_PreambuloCubreSoloElTextoFueraDeLasH2(t *testing.T) {
	digest := func(doc, anchor string) string {
		t.Helper()
		d, err := SectionDigest(doc, []string{anchor})
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	base, area := digest(preambuloDoc, PreambleAnchor), digest(preambuloDoc, "a")
	for _, edit := range []struct{ old, new string }{{"Texto previo", "Texto anterior"}, {"Intro RF-010", "Intro cambiada"}, {"Otra intro", "Otra"}} {
		changed := strings.Replace(preambuloDoc, edit.old, edit.new, 1)
		if digest(changed, PreambleAnchor) == base {
			t.Errorf("editar %q debe cambiar la huella del preámbulo", edit.old)
		}
		if digest(changed, "a") != area {
			t.Errorf("editar %q no debe cambiar la huella de la sección A", edit.old)
		}
	}
	for _, old := range []string{"Texto A.", "Texto A1.", "Texto B."} {
		if digest(strings.Replace(preambuloDoc, old, "Cambiado.", 1), PreambleAnchor) != base {
			t.Errorf("editar %q (dentro de una H2) no debe cambiar la huella del preámbulo", old)
		}
	}
}

// H-134: los identificadores del texto anterior al primer encabezado pasan a la primera unidad.
func TestUnits_ElTextoAnteriorAlPrimerEncabezadoVaALaPrimeraUnidad(t *testing.T) {
	units := Units(preambuloDoc, "doc.md")
	if want := []string{"RF-009", "RF-010"}; !reflect.DeepEqual(units[0].ForeignIDs, want) {
		t.Fatalf("identificadores de la primera unidad = %v, quería %v", units[0].ForeignIDs, want)
	}
}
