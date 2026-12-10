package sddstatus

import (
	"path/filepath"
	"testing"
)

// TestEngramStatusListsDeferredTasks fija H-87: con almacén Engram el plan es el texto de la
// observación `sdd/<cambio>/tasks`, no un fichero; `taskProgress.deferredTasks` lista igualmente las
// diferidas que `taskProgress.deferred` ya cuenta.
func TestEngramStatusListsDeferredTasks(t *testing.T) {
	workspace := t.TempDir()
	planning := filepath.Join(workspace, "planning")
	initEditAuthorityGitRepo(t, planning, true)
	mkdir(t, filepath.Join(planning, ".engram"))

	restore := stubEngramExport(t, []engramObservation{
		{Title: "sdd/diferidas/proposal", Content: "## Proposal\nX", Project: "planning", Scope: "project"},
		{Title: "sdd/diferidas/spec", Content: "## Requirements\n- SHALL x", Project: "planning", Scope: "project"},
		{Title: "sdd/diferidas/design", Content: "## Design\nX", Project: "planning", Scope: "project"},
		{Title: "sdd/diferidas/tasks", Content: "- [x] 1.1 Hecha\n- [ ] QA-10 E2E en pre [diferida: despliegue]\n", Project: "planning", Scope: "project"},
	})
	defer restore()

	status, err := Resolve(ResolveOptions{CWD: planning})
	if err != nil {
		t.Fatal(err)
	}
	if status.ArtifactStore != ArtifactStoreEngram {
		t.Fatalf("ArtifactStore = %q, se esperaba %q", status.ArtifactStore, ArtifactStoreEngram)
	}
	if status.TaskProgress.Deferred != 1 {
		t.Fatalf("taskProgress.deferred = %d, se esperaba 1", status.TaskProgress.Deferred)
	}
	want := DeferredTask{File: "tasks.md", Line: 2, Text: "QA-10 E2E en pre [diferida: despliegue]", Reason: "despliegue", State: DeferredPending}
	if len(status.DeferredTasks) != 1 || status.DeferredTasks[0] != want {
		t.Fatalf("deferredTasks = %+v, se esperaba [%+v]", status.DeferredTasks, want)
	}
}
