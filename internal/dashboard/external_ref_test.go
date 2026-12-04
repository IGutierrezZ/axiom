package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseODDDocReadsTheExternalRefOfTheHeader(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, content, want string
	}{
		{"línea simple", "# ODD: x\n\nexternal_ref: ado:1234\n\n## Objetivo\n", "ado:1234"},
		{"elemento de lista en negrita", "# ODD: x\n\n- **external_ref:** `ado:77`\n", "ado:77"},
		{"clave entre comillas de código", "# ODD: x\n`external_ref`: jira:AX-9\n", "jira:AX-9"},
		{"fuera de la cabecera no cuenta", "# ODD: x\n\n## Notas\n\nexternal_ref: ado:5\n", ""},
		{"sin referencia", "# ODD: x\n- [ ] T1\n", ""},
		{"solo la primera", "# ODD: x\nexternal_ref: ado:1\nexternal_ref: ado:2\n", "ado:1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseODDDoc(tc.content).ExternalRef; got != tc.want {
				t.Errorf("ExternalRef = %q, se esperaba %q", got, tc.want)
			}
		})
	}
}

// TestIncrementsCarryTheExternalRefOfTheWorkItem cubre el campo external_ref del listado: un cambio con
// context/work-item.json lo lleva y uno sin él no lo serializa.
func TestIncrementsCarryTheExternalRefOfTheWorkItem(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	changes := filepath.Join(tmp, "openspec", "changes")
	withRef := filepath.Join(changes, "archive", "2026-01-02-inc-02-con-wi")
	writeFixture(t, filepath.Join(withRef, "proposal.md"), "# Con work item\n")
	writeFixture(t, filepath.Join(withRef, "context", "work-item.json"), `{"schema":"axiom.change-start.context/v1","plugin":"azure-devops","id":"1234","external_ref":"ado:1234"}`)
	writeFixture(t, filepath.Join(changes, "inc-03-sin-wi", "proposal.md"), "# Sin work item\n")
	writeFixture(t, filepath.Join(changes, "inc-04-wi-roto", "context", "work-item.json"), "{")

	list, _, err := NewService(tmp).GetIncrements()
	if err != nil {
		t.Fatalf("GetIncrements: %v", err)
	}
	got := map[string]IncrementSummaryDTO{}
	for _, inc := range list {
		got[inc.Name] = inc
	}
	if ref := got["2026-01-02-inc-02-con-wi"].ExternalRef; ref != "ado:1234" {
		t.Errorf("external_ref del archivado = %q, se esperaba ado:1234", ref)
	}
	for _, name := range []string{"inc-03-sin-wi", "inc-04-wi-roto"} {
		data, err := json.Marshal(got[name])
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "external_ref") {
			t.Errorf("%s no debe llevar external_ref: %s", name, data)
		}
	}
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
