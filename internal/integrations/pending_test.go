package integrations

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/docpaths"
)

func samplePending(role, item string) PendingTime {
	return PendingTime{
		Role: role, ItemID: item, Hours: 1.5, Minutes: 90, Actor: "ana", Date: "2026-11-18",
		Source: "role.close/" + role + "/1", BaseRev: 4, ExpectedCompleted: 3.5, ExpectedRemaining: 2,
	}
}

// putPending escribe la intención de un rol, sustituyendo la que hubiera, como la dejaba `time record`
// antes de H-198: las pruebas siembran así el diario heredado.
func putPending(t *testing.T, f Folder, p PendingTime) {
	t.Helper()
	doc, err := readPending(f)
	if err != nil {
		t.Fatal(err)
	}
	replaced := false
	for i := range doc.Pending {
		if doc.Pending[i].Role == p.Role {
			doc.Pending[i], replaced = p, true
		}
	}
	if !replaced {
		doc.Pending = append(doc.Pending, p)
	}
	if err := writePending(f, doc); err != nil {
		t.Fatal(err)
	}
}

func TestPendingTimeRoundTripOnePerRole(t *testing.T) {
	f := newWorkspace(t)
	folder := f.Folder()

	if _, ok, err := PendingTimeFor(folder, "be"); err != nil || ok {
		t.Fatalf("sin diario: ok=%v err=%v", ok, err)
	}
	putPending(t, folder, samplePending("be", "205"))
	putPending(t, folder, samplePending("fe", "300"))
	// Sustituir la del mismo rol no duplica.
	putPending(t, folder, samplePending("be", "206"))
	got, ok, err := PendingTimeFor(folder, "be")
	if err != nil || !ok || got.ItemID != "206" || got.BaseRev != 4 || got.ExpectedCompleted != 3.5 {
		t.Fatalf("be = %+v ok=%v err=%v", got, ok, err)
	}
	doc, _ := readPending(folder)
	if len(doc.Pending) != 2 || doc.Schema != PendingTimeSchemaV1 {
		t.Fatalf("un elemento por rol: %+v", doc)
	}

	if err := ClearPendingTime(folder, "be"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := PendingTimeFor(folder, "be"); ok {
		t.Fatal("be debe haberse borrado")
	}
	if _, ok, _ := PendingTimeFor(folder, "fe"); !ok {
		t.Fatal("fe se conserva")
	}
	// Borrar sin intención no hace nada; borrar la última retira el fichero.
	if err := ClearPendingTime(folder, "be"); err != nil {
		t.Fatal(err)
	}
	if err := ClearPendingTime(folder, "fe"); err != nil {
		t.Fatal(err)
	}
	if fileExists(folder.path(PendingTimeFile)) {
		t.Fatal("con el diario vacío se retira el fichero")
	}
}

func TestPendingTimeRejectsCorruptFiles(t *testing.T) {
	f := newWorkspace(t)
	folder := f.Folder()
	writeTestFile(t, folder.path(PendingTimeFile), "schema: axiom.integrations-time-pending/v9\nchange: x\n")
	if _, _, err := PendingTimeFor(folder, "be"); err == nil || !strings.Contains(err.Error(), "v9") {
		t.Fatalf("esquema ajeno: %v", err)
	}
}

func TestLocalJournalsAreLocalStateAndNotIntegrationsTemporaries(t *testing.T) {
	set, err := docpaths.New("openspec", "x", docpaths.Declared{})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{
		PendingTimeFile, TrackerNotesFile,
		strings.Replace(pendingTempPattern, "*", "123", 1),
		strings.Replace(notesTempPattern, "*", "123", 1),
	}
	for _, name := range names {
		if !set.LocalState("openspec/changes/x/" + name) {
			t.Errorf("%s debe ser estado local no publicado", name)
		}
		if strings.HasPrefix(name, ".integrations-") {
			t.Errorf("%s no debe casar con .integrations-*.yaml", name)
		}
	}
}
