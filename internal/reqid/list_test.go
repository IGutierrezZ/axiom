package reqid_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// mixedTemplates son tres series vivas a la vez: la de dominio (canónica), la de historia
// de usuario y la de requisitos no funcionales.
var mixedTemplates = []string{"RF-<DOM>-<NNN>", "RF-<n>-<NN>", "NFR-<NNN>"}

func mustParseList(t testing.TB, templates ...string) reqid.Pattern {
	t.Helper()
	p, err := reqid.ParseList(templates)
	if err != nil {
		t.Fatalf("ParseList(%q): %v", templates, err)
	}
	return p
}

func TestParseListRecognisesEveryAlternative(t *testing.T) {
	p := mustParseList(t, mixedTemplates...)
	for id, want := range map[string]bool{
		"RF-IDT-001": true, "RF-5008-01": true, "NFR-001": true, "NFR-1234": true,
		"RF-IDT-01": false, "RF-5008-001": false, "NFR-01": false, "REQ-1.1": false,
	} {
		if got := p.Valid(id); got != want {
			t.Errorf("Valid(%q) = %v, quiero %v", id, got, want)
		}
	}
}

func TestParseListKeepsTheCanonicalForWhatItMakes(t *testing.T) {
	p := mustParseList(t, mixedTemplates...)
	if got := p.Template(); got != "RF-<DOM>-<NNN>" {
		t.Errorf("Template() = %q, quiero la canónica", got)
	}
	if got := p.Templates(); !reflect.DeepEqual(got, mixedTemplates) {
		t.Errorf("Templates() = %q, quiero %q", got, mixedTemplates)
	}
	pv, err := p.ParseProvisional("prov:TIM:1")
	if err != nil {
		t.Fatalf("ParseProvisional: %v", err)
	}
	series, ok := pv.Series()
	if !ok {
		t.Fatal("el provisional prov:TIM:1 debe fijar la serie RF-TIM-* de la canónica")
	}
	if got := p.Format(series, 5); got != "RF-TIM-005" {
		t.Errorf("Format de la serie del provisional = %q, quiero RF-TIM-005", got)
	}
}

func TestParseListSeriesNumberAndFormatFollowTheMatchingAlternative(t *testing.T) {
	p := mustParseList(t, mixedTemplates...)
	cases := []struct {
		id, series string
		number     int
		next       string
	}{
		{"RF-IDT-004", "RF-IDT-*", 4, "RF-IDT-005"},
		{"RF-5008-01", "RF-5008-*", 1, "RF-5008-02"},
		{"NFR-009", "NFR-*", 9, "NFR-010"},
	}
	for _, c := range cases {
		s, ok := p.Series(c.id)
		if !ok || s.String() != c.series {
			t.Errorf("Series(%q) = %q, %v; quiero %q", c.id, s, ok, c.series)
			continue
		}
		if n, ok := p.Number(c.id); !ok || n != c.number {
			t.Errorf("Number(%q) = %d, %v; quiero %d", c.id, n, ok, c.number)
		}
		if got := p.Format(s, c.number+1); got != c.next {
			t.Errorf("Format(%s, %d) = %q, quiero %q", s, c.number+1, got, c.next)
		}
		a := reqid.NewAllocator(p)
		if err := a.Occupy(c.id); err != nil {
			t.Fatalf("Occupy(%q): %v", c.id, err)
		}
		if got, err := a.Next(s); err != nil || got != c.next {
			t.Errorf("Next(%s) = %q, %v; quiero %q", s, got, err, c.next)
		}
	}
}

func TestParseListScansTitlesAndCandidatesOfEverySeries(t *testing.T) {
	p := mustParseList(t, mixedTemplates...)
	valid, malformed := p.Scan("Cubre RF-IDT-001, RF-5008-01 y NFR-002; no RF-X ni NFR-01.")
	if want := []string{"RF-IDT-001", "RF-5008-01", "NFR-002"}; !reflect.DeepEqual(valid, want) {
		t.Errorf("Scan válidos = %q, quiero %q", valid, want)
	}
	if want := []string{"RF-X", "NFR-01"}; !reflect.DeepEqual(malformed, want) {
		t.Errorf("Scan mal formados = %q, quiero %q", malformed, want)
	}
	if got := p.InTitle("Fichar en móvil (RF-5008-01)"); got != "RF-5008-01" {
		t.Errorf("InTitle = %q, quiero RF-5008-01", got)
	}
	if got := p.InTitle("Rendimiento (NFR-002) revisado (RF-IDT-003)"); got != "RF-IDT-003" {
		t.Errorf("InTitle con dos = %q, quiero el último, RF-IDT-003", got)
	}
	if rest, id, ok := p.TrailingCandidate("Tiempo de respuesta (NFR-002)"); !ok || id != "NFR-002" || rest != "Tiempo de respuesta" {
		t.Errorf("TrailingCandidate = %q, %q, %v", rest, id, ok)
	}
}

func TestParseListOfOneIsParse(t *testing.T) {
	if got, want := mustParseList(t, "RF-<DOM>-<NN>"), mustParse(t, "RF-<DOM>-<NN>"); got != want {
		t.Error("una lista de una plantilla debe ser el mismo patrón que Parse")
	}
	if got, want := mustParseList(t, mixedTemplates...), mustParseList(t, mixedTemplates...); got != want {
		t.Error("dos ParseList iguales deben dar valores Pattern iguales")
	}
	if got := mustParse(t, "RF-<DOM>-<NN>").Templates(); !reflect.DeepEqual(got, []string{"RF-<DOM>-<NN>"}) {
		t.Errorf("Templates() de una plantilla = %q", got)
	}
}

func TestParseListRejectsEmptyInvalidAndRepeated(t *testing.T) {
	if _, err := reqid.ParseList(nil); err == nil {
		t.Error("una lista vacía debe rechazarse")
	}
	_, err := reqid.ParseList([]string{"RF-<DOM>-<NN>", "rf-<m>"})
	var te *reqid.TemplateError
	if !errors.As(err, &te) || te.Template != "rf-<m>" {
		t.Errorf("una plantilla inválida debe dar *TemplateError que la nombre: %v", err)
	}
	_, err = reqid.ParseList([]string{"RF-<DOM>-<NN>", "NFR-<NNN>", "RF-<DOM>-<NN>"})
	if err == nil || !strings.Contains(err.Error(), "RF-<DOM>-<NN>") || !strings.Contains(err.Error(), "repet") {
		t.Errorf("una plantilla repetida debe rechazarse nombrándola: %v", err)
	}
}
