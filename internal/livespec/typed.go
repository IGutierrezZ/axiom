package livespec

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Códigos de rechazo de los documentos de spec tipados (H-95).
const (
	// CodeSpecDocumentDisabled: la delta es de un tipo de la lista cerrada que el proyecto no
	// activa en `sdd.spec_documents`.
	CodeSpecDocumentDisabled = "spec_document_disabled"
	// CodeDocumentMissing: MODIFIED, REMOVED o RENAMED sobre un documento que no existe.
	CodeDocumentMissing = "document_missing"
	// CodeEntryDiverged: un ADDED cuyo título ya está integrado con otro cuerpo.
	CodeEntryDiverged = "entry_diverged"
	// CodeDocumentUnparseable: la delta no tiene secciones `Entries` ni entradas.
	CodeDocumentUnparseable = "document_unparseable"
	// CodeDocumentCompositionFailed: ComposeEntries rechazó la delta.
	CodeDocumentCompositionFailed = "document_composition_failed"
)

// DocumentDelta es la delta de un documento de spec tipado de una capacidad (H-95): el
// fichero `specs/<capacidad>/<tipo>.md` de un cambio SDD o una valla `openspec <tipo>` de un
// documento ODD.
type DocumentDelta struct {
	Capability string
	Type       string
	// Text es la delta tal como se escribió.
	Text string
	// File es el fichero de origen, relativo al workspace, para los motivos.
	File string
	// Line es la línea (desde 1) de origen en File: la `### Capacidad:` de un documento ODD;
	// 0 en un fichero propio.
	Line int
	// TextLine es, en un documento ODD, la línea (desde 1) en la que empieza Text, la
	// siguiente a la de apertura de la valla; 0 en un fichero propio.
	TextLine int
}

// DocumentPlan es la integración calculada de un documento tipado.
type DocumentPlan struct {
	Capability string
	Type       string
	// Path es la ruta absoluta de openspec/specs/<capacidad>/<tipo>.md.
	Path    string
	Outcome Outcome
	// Content es el documento resultante; vacío con OutcomeAlready.
	Content string
	Existed bool
	// Skipped son las entradas ya integradas que una reanudación no vuelve a componer.
	Skipped []SkippedRequirement
}

// DocumentReport es el resultado de un documento tipado en los informes de integración.
type DocumentReport struct {
	Capability string               `json:"capability"`
	Type       string               `json:"type"`
	Path       string               `json:"path"`
	Outcome    Outcome              `json:"outcome"`
	Skipped    []SkippedRequirement `json:"skipped,omitempty"`
}

// DocumentError es el rechazo tipado de un documento de spec tipado.
type DocumentError struct {
	Code         string
	Capability   string
	Type         string
	Entry        string
	File         string
	Reason       string
	Continuation string
}

func (e *DocumentError) Error() string {
	return fmt.Sprintf("capacidad %s, documento %s: %s; %s", e.Capability, e.Type, e.Reason, e.Continuation)
}

// specDocumentsEnabled devuelve los tipos activados en `sdd.spec_documents`; nil sin la clave.
func specDocumentsEnabled(loc workspace.Location) map[string]bool {
	if loc.Declarations.SDD == nil || len(loc.Declarations.SDD.SpecDocuments) == 0 {
		return nil
	}
	enabled := map[string]bool{}
	for _, t := range loc.Declarations.SDD.SpecDocuments {
		enabled[t] = true
	}
	return enabled
}

// disabledDocument es el rechazo de una delta de un tipo que el proyecto no activa.
func disabledDocument(d DocumentDelta) error {
	where := d.File
	if d.Line > 0 {
		where = fmt.Sprintf("%s (línea %d)", d.File, d.Line)
	}
	return &DocumentError{Code: CodeSpecDocumentDisabled, Capability: d.Capability, Type: d.Type, File: d.File,
		Reason:       fmt.Sprintf("%s trae una delta del documento tipado %s, pero el proyecto no activa ese tipo en sdd.spec_documents (axiom.yaml)", where, d.Type),
		Continuation: fmt.Sprintf("añade %s a sdd.spec_documents en axiom.yaml o retira esa delta", d.Type)}
}

// documentPath es la ruta de un documento tipado en la spec viva.
func documentPath(loc workspace.Location, capability, docType string) string {
	return filepath.Join(loc.PlanningHome, "specs", capability, docType+".md")
}

// planDocument calcula la integración de un documento tipado (prov:SPD:4): crea el documento
// si no existe (solo con ADDED, o copiando un documento completo sin secciones `Entries`),
// compone la delta entera sobre él o, si se rechaza, solo lo pendiente, y da
// OutcomeAlready si todo está integrado. text es la delta ya sustituida con el mapa de
// provisionales; origin nombra el cambio o el documento ODD en un documento nuevo. Un
// documento nuevo toma el final de línea de la delta y uno existente conserva el suyo
// (openspecdoc.LineEnding), sin mezclar (H-226).
func planDocument(loc workspace.Location, d DocumentDelta, text, origin string) (DocumentPlan, error) {
	step := DocumentPlan{Capability: d.Capability, Type: d.Type, Path: documentPath(loc, d.Capability, d.Type)}
	fail := func(code, entry, reason, continuation string) error {
		return &DocumentError{Code: code, Capability: d.Capability, Type: d.Type, Entry: entry, File: d.File, Reason: reason, Continuation: continuation}
	}

	delta := openspecdoc.ParseEntryDelta(text)
	fullDocument := false
	if delta.Empty() {
		if entries := openspecdoc.ParseEntries(text); len(entries) > 0 {
			delta.Added, fullDocument = entries, true
		}
	}
	if delta.Empty() {
		return DocumentPlan{}, fail(CodeDocumentUnparseable, "", fmt.Sprintf("la delta de %s no tiene secciones `## ADDED Entries`, `## MODIFIED Entries`, `## REMOVED Entries` ni `## RENAMED Entries`, ni entradas `### <Título>`", d.File),
			"escribe la delta con esas secciones y una entrada `### <Título>` por bloque")
	}

	data, err := os.ReadFile(step.Path)
	switch {
	case err == nil:
		step.Existed = true
	case os.IsNotExist(err):
	default:
		return DocumentPlan{}, &CapabilityError{Capability: d.Capability, Err: fmt.Errorf("no se puede leer %s: %w; comprueba los permisos del fichero", step.Path, err)}
	}

	if !step.Existed {
		for _, group := range []struct {
			section string
			entries []openspecdoc.Requirement
		}{{"MODIFIED", delta.Modified}, {"REMOVED", delta.Removed}, {"RENAMED", delta.Renamed}} {
			if len(group.entries) > 0 {
				return DocumentPlan{}, fail(CodeDocumentMissing, group.entries[0].Name,
					fmt.Sprintf("la delta tiene una sección %s, pero %s no existe en la spec viva", group.section, filepath.ToSlash(filepath.Join("specs", d.Capability, d.Type+".md"))),
					"solo ADDED crea un documento tipado: cambia la operación o corrige la capacidad")
			}
		}
		step.Outcome, step.Content = OutcomeCreated, text
		if !fullDocument {
			title := d.Type
			if t, ok := workspace.LookupSpecDocumentType(d.Type); ok {
				title = t.Title
			}
			// ParseEntryDelta entrega los cuerpos en LF: el documento nuevo toma el final de
			// línea de la delta tal como se escribió (H-226).
			step.Content = openspecdoc.WithLineEnding(openspecdoc.RenderNewDocument(title+": "+d.Capability, origin, delta.Added), openspecdoc.LineEnding(text))
		}
		return step, nil
	}

	canonical := string(data)
	pending, err := pendingEntries(delta, canonical, fail)
	if err != nil {
		return DocumentPlan{}, err
	}
	if pending.Empty() {
		step.Outcome = OutcomeAlready
		return step, nil
	}
	if !fullDocument {
		if composed, err := openspecdoc.ComposeEntries(canonical, text); err == nil {
			step.Outcome, step.Content = OutcomeComposed, composed
			return step, nil
		}
	}
	resumed, err := openspecdoc.ComposeEntries(canonical, renderDelta(pending, "Entries"))
	if err != nil {
		return DocumentPlan{}, fail(CodeDocumentCompositionFailed, "", err.Error(), "corrige la delta de ese documento y vuelve a ejecutar la integración")
	}
	step.Outcome, step.Content, step.Skipped = OutcomeResumed, resumed, skippedOf(delta, pending)
	if fullDocument && len(step.Skipped) == 0 {
		step.Outcome = OutcomeComposed
	}
	return step, nil
}

// pendingEntries separa lo pendiente de lo ya integrado, por título exacto: un ADDED o un
// MODIFIED con el mismo cuerpo normalizado ya está; un REMOVED sin la entrada ya está; un
// RENAMED con el nombre nuevo y sin el antiguo ya está. Un ADDED integrado con otro cuerpo
// es entry_diverged.
func pendingEntries(delta openspecdoc.Delta, canonical string, fail func(code, entry, reason, continuation string) error) (openspecdoc.Delta, error) {
	present := map[string]openspecdoc.Requirement{}
	for _, e := range openspecdoc.ParseEntries(canonical) {
		present[e.Name] = e
	}
	same := func(a, b openspecdoc.Requirement) bool {
		return openspecdoc.NormalizeBody(a.Body) == openspecdoc.NormalizeBody(b.Body)
	}
	var pending openspecdoc.Delta
	for _, e := range delta.Added {
		got, ok := present[e.Name]
		switch {
		case !ok:
			pending.Added = append(pending.Added, e)
		case !same(got, e):
			return openspecdoc.Delta{}, fail(CodeEntryDiverged, e.Name,
				fmt.Sprintf("la entrada %q ya está integrada con un cuerpo distinto del de la delta", e.Name),
				"si quieres cambiarla, muévela a `## MODIFIED Entries`; si la integrada es la correcta, alinea la delta con ella")
		}
	}
	for _, e := range delta.Modified {
		if got, ok := present[e.Name]; !ok || !same(got, e) {
			pending.Modified = append(pending.Modified, e)
		}
	}
	for _, e := range delta.Removed {
		if _, ok := present[e.Name]; ok {
			pending.Removed = append(pending.Removed, e)
		}
	}
	for _, e := range delta.Renamed {
		oldName, newName, ok := openspecdoc.SplitRename(e.Name)
		_, oldPresent := present[oldName]
		_, newPresent := present[newName]
		if ok && newPresent && !oldPresent {
			continue
		}
		pending.Renamed = append(pending.Renamed, e)
	}
	return pending, nil
}

// documentReports proyecta los planes de documentos tipados al formato de los informes; nil
// sin documentos, de modo que el campo `documents` no aparece.
func documentReports(plans []DocumentPlan, relative func(string) string) []DocumentReport {
	var out []DocumentReport
	for _, p := range plans {
		out = append(out, DocumentReport{Capability: p.Capability, Type: p.Type, Path: relative(p.Path), Outcome: p.Outcome, Skipped: p.Skipped})
	}
	return out
}

// DocumentLines es el apartado de texto de los documentos tipados de un informe.
func DocumentLines(documents []DocumentReport) string {
	if len(documents) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nDocumentos tipados:\n")
	for _, d := range documents {
		fmt.Fprintf(&b, "  - %s/%s: %s (%s)\n", d.Capability, d.Type, d.Outcome, d.Path)
		for _, s := range d.Skipped {
			fmt.Fprintf(&b, "      omitida, ya integrada: %s %s\n", s.Section, s.Requirement)
		}
	}
	return b.String()
}
