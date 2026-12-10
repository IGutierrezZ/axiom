package dashboard

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// Ruta de avance de la adopción (prov:LDO:4, prov:LDO:5, RF-LDO-10). Todos los textos son
// inventados.

const adoptionLegacyDoc = "## Area A\n\nTexto A.\n\n## Area B\n\nTexto B.\n"

func adoptionProject(t *testing.T, sddBlock string) workspacetest.Workspace {
	t.Helper()
	ws := workspacetest.Embedded(t, ".")
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\nroles:\n  fullstack:\n    name: Fullstack\n    repositories:\n      - path: .\n" + sddBlock
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"), config)
	return ws
}

func getRaw(t *testing.T, ws workspacetest.Workspace, method, target string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	NewServer(NewService(ws.Master)).Router().ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec.Code, rec.Body.String()
}

func getAdoption(t *testing.T, ws workspacetest.Workspace) adoption.Status {
	t.Helper()
	code, body := getRaw(t, ws, http.MethodGet, "/api/archive/adoption")
	if code != http.StatusOK {
		t.Fatalf("GET /api/archive/adoption = %d: %s", code, body)
	}
	var st adoption.Status
	if err := json.Unmarshal([]byte(body), &st); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	return st
}

func treeListing(t *testing.T, root string) string {
	t.Helper()
	var sb strings.Builder
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil {
			info, _ := d.Info()
			sb.WriteString(path)
			if info != nil && !d.IsDir() {
				fmt.Fprintf(&sb, " %d %s", info.Size(), info.ModTime())
			}
			sb.WriteString("\n")
		}
		return nil
	})
	return sb.String()
}

func TestArchiveAdoptionWithoutLegacyIsEmptyArrays(t *testing.T) {
	ws := adoptionProject(t, "")
	code, body := getRaw(t, ws, http.MethodGet, "/api/archive/adoption")
	if code != http.StatusOK {
		t.Fatalf("código = %d: %s", code, body)
	}
	for _, want := range []string{`"schema":"axiom.openspec-adoption-status/v1"`, `"documents":[]`, `"warnings":[]`} {
		if !strings.Contains(body, want) {
			t.Errorf("el cuerpo no contiene %s: %s", want, body)
		}
	}
}

func TestArchiveAdoptionCountsUnitsAndDiscards(t *testing.T) {
	ws := adoptionProject(t, "sdd:\n  legacy_sources: [docs/req.md]\n  spec_documents: [glosario]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptionLegacyDoc+"\n## Area C\n\nTexto C.\n")

	st := getAdoption(t, ws)
	if len(st.Documents) != 1 || st.Documents[0].Pending != 3 || st.Documents[0].Adopted != 0 {
		t.Fatalf("sin reclamaciones todo está pendiente: %+v", st.Documents)
	}

	live := "# Spec\n\n## Requirements\n\n### Requirement: Viva (RF-010)\n\nEl sistema DEBE vivir.\n\nOrigen: docs/req.md#area-a (RF-010)\n\n#### Scenario: Uno\n- **DADO** x\n- **CUANDO** y\n- **ENTONCES** z\n"
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "cap-v", "spec.md"), live)
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "proyecto", "glosario.md"), "### Paciente\n\nDefinición de prueba.\n\nOrigen: docs/req.md#area-b\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "archive", "2026-12-01-adopcion-a", "adoption.md"), "# Adopción\n\n## Descartado\n\n- docs/req.md#area-c: no es un requisito\n")

	st = getAdoption(t, ws)
	doc := st.Documents[0]
	if doc.Adopted != 2 || doc.Discarded != 1 || doc.Pending != 0 {
		t.Fatalf("recuentos = %+v", doc)
	}
	byAnchor := map[string]adoption.UnitStatus{}
	for _, u := range doc.Units {
		byAnchor[u.Anchor] = u
	}
	if a := byAnchor["area-a"]; len(a.Adoptions) != 1 || a.Adoptions[0].Capability != "cap-v" || a.Adoptions[0].Change != "" {
		t.Errorf("area-a = %+v", a)
	}
	if b := byAnchor["area-b"]; len(b.Adoptions) != 1 || b.Adoptions[0].Document != "glosario" {
		t.Errorf("area-b = %+v", b)
	}
	if c := byAnchor["area-c"]; c.Discard == nil || c.Discard.Change != "adopcion-a" || c.Discard.Reason != "no es un requisito" {
		t.Errorf("area-c = %+v", c)
	}
}

func TestArchiveAdoptionIsReadOnly(t *testing.T) {
	ws := adoptionProject(t, "sdd:\n  legacy_sources: [docs/req.md]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptionLegacyDoc)

	if code, _ := getRaw(t, ws, http.MethodPost, "/api/archive/adoption"); code != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d; quería 405", code)
	}
	before := treeListing(t, ws.Master)
	code, body := getRaw(t, ws, http.MethodGet, "/api/archive/adoption")
	if code != http.StatusOK {
		t.Fatalf("GET = %d: %s", code, body)
	}
	if after := treeListing(t, ws.Master); after != before {
		t.Errorf("un GET cambió el árbol:\n%s\n---\n%s", before, after)
	}
	if strings.Contains(body, "integrations") {
		t.Errorf("el cuerpo no debe contener claves de integrations: %s", body)
	}
}

func TestArchiveSpecsListTypedDocumentsWithoutAdoption(t *testing.T) {
	ws := adoptionProject(t, "sdd:\n  legacy_sources: [docs/req.md]\n  spec_documents: [glosario]\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "docs", "req.md"), adoptionLegacyDoc)
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "specs", "datos", "glosario.md"), "### Cliente\n\nQuien compra.\n")

	code, body := getRaw(t, ws, http.MethodGet, "/api/archive/specs")
	if code != http.StatusOK || !strings.Contains(body, `"documents"`) {
		t.Fatalf("el catálogo debe listar documents: %d %s", code, body)
	}
	if strings.Contains(body, "area-a") || strings.Contains(body, "pending") {
		t.Errorf("el catálogo no debe calcular el avance: %s", body)
	}
	if code, body := getRaw(t, ws, http.MethodGet, "/api/archive/specs/datos"); code != http.StatusOK {
		t.Errorf("detalle sin spec.md = %d: %s", code, body)
	}
}
