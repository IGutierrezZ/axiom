package sddstatus

import (
	"path/filepath"
	"testing"
)

// TestEngramStatusListsDeferredTasks fija H-87: con almacén Engram el plan es el texto de la
// observación `sdd/<cambio>/tasks`, no un fichero; `taskProgress.deferredTasks` lista igualmente las
// diferidas que `taskProgress.deferred` ya cuenta. Con `artifact_store: hybrid` declarado, el cambio
// que solo está en Engram las lista igual, aunque el almacén informado sea `hybrid` (H-254).
func TestEngramStatusListsDeferredTasks(t *testing.T) {
	for _, tc := range []struct {
		name, declared string
		store          ArtifactStore
	}{
		{name: "sin declarar", store: ArtifactStoreEngram},
		{name: "hybrid declarado", declared: "hybrid", store: ArtifactStoreHybrid},
	} {
		t.Run(tc.name, func(t *testing.T) { checkEngramDeferredTasks(t, tc.declared, tc.store) })
	}
}

func checkEngramDeferredTasks(t *testing.T, declared string, store ArtifactStore) {
	t.Helper()
	workspace := t.TempDir()
	planning := filepath.Join(workspace, "planning")
	initEditAuthorityGitRepo(t, planning, true)
	mkdir(t, filepath.Join(planning, ".engram"))
	if declared != "" {
		declareArtifactStore(t, planning, declared)
	}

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
	if status.ArtifactStore != store {
		t.Fatalf("ArtifactStore = %q, se esperaba %q", status.ArtifactStore, store)
	}
	if status.TaskProgress.Deferred != 1 {
		t.Fatalf("taskProgress.deferred = %d, se esperaba 1", status.TaskProgress.Deferred)
	}
	want := DeferredTask{File: "tasks.md", Line: 2, Text: "QA-10 E2E en pre [diferida: despliegue]", Reason: "despliegue", State: DeferredPending}
	if len(status.DeferredTasks) != 1 || status.DeferredTasks[0] != want {
		t.Fatalf("deferredTasks = %+v, se esperaba [%+v]", status.DeferredTasks, want)
	}
}
