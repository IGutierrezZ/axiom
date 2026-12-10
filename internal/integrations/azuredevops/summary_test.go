package azuredevops_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/azuredevops"
)

const summaryItem = 90

func (e *taskEnv) seedSummaryItem(tags, description string) {
	e.srv.SeedWorkItem(summaryItem, 1, map[string]any{
		"System.WorkItemType": "User Story",
		"System.Tags":         tags,
		"System.Description":  description,
	})
}

func (e *taskEnv) summary(t *testing.T, html, prefix string, max int, tags ...string) (integrations.SummaryResult, error) {
	t.Helper()
	return e.p.UpdateSummary(context.Background(), integrations.SummaryRequest{
		PortRequest: e.port, ItemID: itoa(summaryItem), HTML: html, TagPrefix: prefix, Tags: tags, TagMax: max,
	})
}

func (e *taskEnv) summaryFields(t *testing.T) (description string, tags []string) {
	t.Helper()
	wi, ok := e.srv.WorkItem(summaryItem)
	if !ok {
		t.Fatal("falta el work item")
	}
	raw, _ := wi.Fields["System.Tags"].(string)
	for _, tag := range strings.Split(raw, ";") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}
	description, _ = wi.Fields["System.Description"].(string)
	return description, tags
}

func TestUpdateSummaryWithoutDifferencesDoesNotWrite(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("req:RF-A-1; req:RF-A-2; equipo", azuredevops.SummaryBlock("<h2>x</h2>"))

	res, err := e.summary(t, "<h2>x</h2>", "req:", 50, "req:RF-A-2", "req:RF-A-1")

	if err != nil || res.Wrote || res.DescriptionChanged || res.TagsSent {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	if e.srv.AppliedPatches(summaryItem) != 0 {
		t.Fatal("sin diferencias no hay PATCH")
	}
}

func TestUpdateSummaryWritesOnceKeepsForeignTagsAndReportsTheDiff(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("equipo; axiom:cambio; prov:ADO:1; req:RF-A-9", "viejo")

	res, err := e.summary(t, "<h2>nuevo</h2>", "req:", 50, "req:RF-A-1", "req:RF-A-2")

	if err != nil || !res.Wrote || !res.DescriptionChanged || !res.TagsSent {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	if e.srv.AppliedPatches(summaryItem) != 1 {
		t.Fatalf("una sola escritura, hubo %d", e.srv.AppliedPatches(summaryItem))
	}
	description, tags := e.summaryFields(t)
	if description != "viejo"+azuredevops.SummaryBlock("<h2>nuevo</h2>") {
		t.Fatalf("descripción = %q", description)
	}
	want := "equipo,axiom:cambio,prov:ADO:1,req:RF-A-1,req:RF-A-2"
	if strings.Join(tags, ",") != want {
		t.Fatalf("etiquetas = %v, esperaba %s", tags, want)
	}
	if strings.Join(res.Added, ",") != "req:RF-A-1,req:RF-A-2" || strings.Join(res.Removed, ",") != "req:RF-A-9" {
		t.Fatalf("Added = %v, Removed = %v", res.Added, res.Removed)
	}
}

func TestUpdateSummaryOverTheCapRemovesEveryOwnTagAndKeepsTheDescription(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("equipo; req:RF-A-1; req:prov:ADO:1", "viejo")

	res, err := e.summary(t, "<h2>nuevo</h2>", "req:", 2, "req:RF-A-1", "req:RF-A-2", "req:RF-A-3")

	if err != nil || !res.Wrote || !hasCode(res.Warnings, "req_tags_over_limit") {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	description, tags := e.summaryFields(t)
	if description != "viejo"+azuredevops.SummaryBlock("<h2>nuevo</h2>") || strings.Join(tags, ",") != "equipo" {
		t.Fatalf("descripción = %q, etiquetas = %v", description, tags)
	}
}

func TestUpdateSummaryTotalOverOneHundredIsOverTheLimit(t *testing.T) {
	e := newTaskEnv(t)
	foreign := make([]string, 0, 60)
	for i := 0; i < 60; i++ {
		foreign = append(foreign, fmt.Sprintf("ajena-%d", i))
	}
	e.seedSummaryItem(strings.Join(foreign, "; "), "")
	desired := make([]string, 0, 50)
	for i := 0; i < 50; i++ {
		desired = append(desired, fmt.Sprintf("req:RF-A-%d", i))
	}

	res, err := e.summary(t, "x", "req:", 50, desired...)

	if err != nil || !hasCode(res.Warnings, "req_tags_over_limit") || res.TagsSent {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	if _, tags := e.summaryFields(t); len(tags) != 60 {
		t.Fatalf("quedan %d etiquetas, esperaba las 60 ajenas", len(tags))
	}
}

func TestUpdateSummaryInvalidTagWarnsAndWritesNoRequirementTag(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("req:RF-A-1", "")

	res, err := e.summary(t, "x", "req:", 50, "req:RF-A-1", "req:con;punto")

	if err != nil || !hasCode(res.Warnings, "req_tag_invalid") {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	if _, tags := e.summaryFields(t); len(tags) != 0 {
		t.Fatalf("etiquetas = %v, esperaba ninguna", tags)
	}
}

func TestUpdateSummaryUsesTheConfiguredPrefixWithCaseSensitivity(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("Req:ajena; spec/RF-A-0", "")

	res, err := e.summary(t, "x", "spec/", 50, "spec/RF-A-1")

	if err != nil || !res.Wrote {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	_, tags := e.summaryFields(t)
	if strings.Join(tags, ",") != "Req:ajena,spec/RF-A-1" {
		t.Fatalf("etiquetas = %v: «Req:» no es del prefijo spec/ y se conserva", tags)
	}
}

func TestUpdateSummaryRetriesRevConflictsUpToThreeAttempts(t *testing.T) {
	edit := map[string]any{"System.Title": "editado por otra persona"}

	t.Run("se recupera al tercer intento", func(t *testing.T) {
		e := newTaskEnv(t)
		e.seedSummaryItem("", "")
		e.srv.EditAfterNextRead(summaryItem, edit)
		e.srv.EditAfterNextRead(summaryItem, edit)

		res, err := e.summary(t, "x", "req:", 50, "req:RF-A-1")

		if err != nil || !res.Wrote {
			t.Fatalf("resultado = %+v, %v", res, err)
		}
		if got := e.srv.Count("GET", "/contoso/Fabrikam/_apis/wit/workitems/90"); got != 3 {
			t.Fatalf("lecturas = %d, esperaba 3", got)
		}
	})

	t.Run("agota los tres intentos", func(t *testing.T) {
		e := newTaskEnv(t)
		e.seedSummaryItem("", "")
		for i := 0; i < 3; i++ {
			e.srv.EditAfterNextRead(summaryItem, edit)
		}

		_, err := e.summary(t, "x", "req:", 50, "req:RF-A-1")

		if !errors.Is(err, integrations.ErrRevConflict) {
			t.Fatalf("error = %v", err)
		}
		if e.srv.AppliedPatches(summaryItem) != 0 {
			t.Fatal("ningún PATCH se aplicó")
		}
	})
}

func TestUpdateSummaryMissingItemIsTaskNotFound(t *testing.T) {
	e := newTaskEnv(t)

	_, err := e.summary(t, "x", "req:", 50)

	if !errors.Is(err, integrations.ErrTaskNotFound) {
		t.Fatalf("error = %v", err)
	}
}

// summaryTagOps devuelve las operaciones sobre System.Tags de los PATCH recibidos.
func (e *taskEnv) summaryTagOps(t *testing.T) []string {
	t.Helper()
	var ops []string
	for _, r := range e.srv.Requests() {
		if r.Method != "PATCH" {
			continue
		}
		var patch []wirePatchOp
		if err := json.Unmarshal(r.Body, &patch); err != nil {
			t.Fatal(err)
		}
		for _, op := range patch {
			if op.Path == "/fields/System.Tags" {
				ops = append(ops, op.Op)
			}
		}
	}
	return ops
}

// wirePatchOp es una operación JSON Patch tal como viaja.
type wirePatchOp struct{ Op, Path string }

// H-56: con etiquetas previas el conjunto se fija con «replace» («add» no retira ninguna); sin
// etiquetas basta «add».
func TestUpdateSummaryReplacesExistingTagsAndAddsWhenThereAreNone(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("equipo; req:prov:ADO:1", "x")

	if _, err := e.summary(t, "x", "req:", 50, "req:RF-A-1"); err != nil {
		t.Fatal(err)
	}
	if ops := e.summaryTagOps(t); strings.Join(ops, ",") != "replace" {
		t.Fatalf("operaciones sobre System.Tags = %v, esperaba replace", ops)
	}
	if _, tags := e.summaryFields(t); strings.Join(tags, ",") != "equipo,req:RF-A-1" {
		t.Fatalf("la etiqueta provisional debe desaparecer: %v", tags)
	}

	empty := newTaskEnv(t)
	empty.seedSummaryItem("", "x")
	if _, err := empty.summary(t, "x", "req:", 50, "req:RF-A-1"); err != nil {
		t.Fatal(err)
	}
	if ops := empty.summaryTagOps(t); strings.Join(ops, ",") != "add" {
		t.Fatalf("sin etiquetas previas, operaciones = %v, esperaba add", ops)
	}
}

// H-53: summary push escribe y reescribe solo su bloque y conserva la descripción del PO, también
// tras el saneado de HTML del servicio (que quita comentarios y atributos).
func TestUpdateSummaryKeepsThePODescriptionAcrossTwoPushes(t *testing.T) {
	e := newTaskEnv(t)
	po := "<p>Como <strong>usuario</strong> quiero entrar.</p><!-- nota del PO --><ul><li>CA-1</li></ul>"
	e.seedSummaryItem("", po)

	first, err := e.summary(t, "<h2>uno</h2>", "req:", 50)
	if err != nil || !first.Wrote || !first.DescriptionChanged {
		t.Fatalf("primera: %+v, %v", first, err)
	}
	stored, _ := e.summaryFields(t)
	if stored != "<p>Como <strong>usuario</strong> quiero entrar.</p><ul><li>CA-1</li></ul>"+azuredevops.SummaryBlock("<h2>uno</h2>") {
		t.Fatalf("la primera escritura conserva el texto del PO y añade el bloque debajo:\n%s", stored)
	}

	second, err := e.summary(t, "<h2>dos</h2>", "req:", 50)
	if err != nil || !second.Wrote {
		t.Fatalf("segunda: %+v, %v", second, err)
	}
	stored, _ = e.summaryFields(t)
	if stored != "<p>Como <strong>usuario</strong> quiero entrar.</p><ul><li>CA-1</li></ul>"+azuredevops.SummaryBlock("<h2>dos</h2>") {
		t.Fatalf("la segunda escritura solo reescribe el bloque:\n%s", stored)
	}

	third, err := e.summary(t, "<h2>dos</h2>", "req:", 50)
	if err != nil || third.Wrote || e.srv.AppliedPatches(summaryItem) != 2 {
		t.Fatalf("repetir no escribe: %+v, %v, %d PATCH", third, err, e.srv.AppliedPatches(summaryItem))
	}
}

// H-66: el servicio guarda el bloque normalizado (sin los saltos de línea entre etiquetas y con las
// entidades reescritas); repetir el resumen con el mismo HTML no vuelve a escribir.
func TestUpdateSummaryRepeatedOverTheNormalizedBlockDoesNotWrite(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("", "<p>Historia del PO.</p>")
	html := "<h2>alfa</h2>\n<h3>Alta (prov:A:1)</h3>\n<p>El &#34;usuario&#34; puede darse de alta si &lt;no&gt; existe y lo ve &#39;ya&#39;.</p>\n"

	if first, err := e.summary(t, html, "req:", 50); err != nil || !first.Wrote || !first.DescriptionChanged {
		t.Fatalf("primera: %+v, %v", first, err)
	}
	stored, _ := e.summaryFields(t)
	if strings.Contains(stored, "\n<h3>") || strings.Contains(stored, "&#34;") {
		t.Fatalf("el doble guarda el HTML normalizado:\n%s", stored)
	}

	second, err := e.summary(t, html, "req:", 50)
	if err != nil || second.Wrote || second.DescriptionChanged || e.srv.AppliedPatches(summaryItem) != 1 {
		t.Fatalf("repetir no escribe: %+v, %v, %d PATCH", second, err, e.srv.AppliedPatches(summaryItem))
	}

	third, err := e.summary(t, strings.Replace(html, "alfa", "beta", 1), "req:", 50)
	if err != nil || !third.Wrote || !third.DescriptionChanged {
		t.Fatalf("un cambio real del contenido sí escribe: %+v, %v", third, err)
	}
}

// H-66: el editor web envuelve la descripción en div; el bloque envuelto con el mismo contenido no se
// reescribe.
func TestUpdateSummaryBlockWrappedByTheEditorDoesNotWrite(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("", "<div><p>Historia del PO.</p></div><div>"+azuredevops.SummaryBlock("<h2>uno</h2><p>it's</p>")+"</div>")

	res, err := e.summary(t, "<h2>uno</h2>\n<p>it&#39;s</p>\n", "req:", 50)

	if err != nil || res.Wrote || res.DescriptionChanged || e.srv.AppliedPatches(summaryItem) != 0 {
		t.Fatalf("resultado = %+v, %v, %d PATCH", res, err, e.srv.AppliedPatches(summaryItem))
	}
}

// H-53: sin descripción previa, la descripción es solo el bloque.
func TestUpdateSummaryOnAnEmptyDescriptionWritesOnlyTheBlock(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("", "")

	if _, err := e.summary(t, "<h2>uno</h2>", "req:", 50); err != nil {
		t.Fatal(err)
	}
	if stored, _ := e.summaryFields(t); stored != azuredevops.SummaryBlock("<h2>uno</h2>") {
		t.Fatalf("descripción = %q", stored)
	}
}

// H-53: si el servicio reorganiza las etiquetas del bloque, se sustituye el bloque con su envoltorio
// y nunca el texto del PO que lo rodea.
func TestUpdateSummaryReplacesARewrappedBlockOnly(t *testing.T) {
	e := newTaskEnv(t)
	e.seedSummaryItem("", `<div><p>Antes</p><div><p>[axiom:resumen:inicio] Resumen de Axiom</p><h2>viejo</h2><p>[axiom:resumen:fin]</p></div><p>Después</p></div>`)

	if _, err := e.summary(t, "<h2>nuevo</h2>", "req:", 50); err != nil {
		t.Fatal(err)
	}
	want := "<div><p>Antes</p>" + azuredevops.SummaryBlock("<h2>nuevo</h2>") + "<p>Después</p></div>"
	if stored, _ := e.summaryFields(t); stored != want {
		t.Fatalf("descripción =\n%s\nesperaba\n%s", stored, want)
	}
}

// H-53: con las marcas dañadas no se toca la descripción, se avisa y las etiquetas se sincronizan.
func TestUpdateSummaryWithDamagedMarkersKeepsTheDescriptionAndWarns(t *testing.T) {
	cases := map[string]string{
		"sin fin":       "<p>PO</p><p>[axiom:resumen:inicio]</p><h2>x</h2>",
		"sin inicio":    "<p>PO</p><h2>x</h2><p>[axiom:resumen:fin]</p>",
		"desordenadas":  "<p>[axiom:resumen:fin]</p><p>PO</p><p>[axiom:resumen:inicio]</p>",
		"dos de inicio": "<p>[axiom:resumen:inicio]</p><p>[axiom:resumen:inicio]</p><p>[axiom:resumen:fin]</p>",
	}
	for name, description := range cases {
		t.Run(name, func(t *testing.T) {
			e := newTaskEnv(t)
			e.seedSummaryItem("equipo", description)

			res, err := e.summary(t, "<h2>nuevo</h2>", "req:", 50, "req:RF-A-1")

			if err != nil || res.DescriptionChanged || !hasCode(res.Warnings, "summary_block_damaged") || !res.TagsSent {
				t.Fatalf("resultado = %+v, %v", res, err)
			}
			stored, tags := e.summaryFields(t)
			if stored != description || strings.Join(tags, ",") != "equipo,req:RF-A-1" {
				t.Fatalf("descripción = %q, etiquetas = %v", stored, tags)
			}
		})
	}
}
