package sddstatus

import (
	"path/filepath"
	"strings"
	"testing"
)

// forbidEngramExport hace fallar la prueba si el estado consulta Engram: informar
// `hybrid` no cambia de dónde lee el estado (H-251).
func forbidEngramExport(t *testing.T) {
	t.Helper()
	previous := engramExport
	engramExport = func(string) ([]engramObservation, error) {
		t.Error("el estado exportó Engram sin que el proyecto lo declare")
		return nil, nil
	}
	t.Cleanup(func() { engramExport = previous })
}

// Los artefactos SDD se guardan siempre en OpenSpec y en Engram: sin declaración,
// y también con `openspec` declarado, el almacén que reciben las fases es `hybrid`.
func TestFileBackedStatusReportsHybrid(t *testing.T) {
	stores := []struct{ name, declared string }{
		{"sin declaración", ""},
		{"openspec declarado", "openspec"},
	}
	scenarios := []struct {
		name   string
		change string
		seed   func(t *testing.T, root string)
	}{
		{"cambio activo", "add-auth", func(t *testing.T, root string) {
			seedReadyChange(t, root, "add-auth", "- [ ] 1.1 Work\n")
		}},
		{"sin cambios", "", func(t *testing.T, root string) { mkdir(t, filepath.Join(root, "openspec", "changes")) }},
		{"cambio inexistente", "missing", func(t *testing.T, root string) {
			seedReadyChange(t, root, "add-auth", "- [ ] 1.1 Work\n")
		}},
		{"varios cambios", "", func(t *testing.T, root string) {
			seedReadyChange(t, root, "add-auth", "- [ ] 1.1 Work\n")
			seedReadyChange(t, root, "add-billing", "- [ ] 1.1 Work\n")
		}},
		{"cambio archivado", "add-auth", func(t *testing.T, root string) {
			write(t, filepath.Join(root, "openspec", "changes", "archive", "2026-12-01-add-auth", "proposal.md"), "# Proposal\n")
		}},
	}
	for _, store := range stores {
		for _, scenario := range scenarios {
			t.Run(store.name+"/"+scenario.name, func(t *testing.T) {
				forbidEngramExport(t)
				root := t.TempDir()
				scenario.seed(t, root)
				if store.declared != "" {
					declareArtifactStore(t, root, store.declared)
				}

				status, err := Resolve(ResolveOptions{CWD: root, ChangeName: scenario.change, IncludeInstructions: true})
				if err != nil {
					t.Fatalf("Resolve() error = %v", err)
				}
				if status.ArtifactStore != ArtifactStoreHybrid {
					t.Errorf("ArtifactStore = %q, want hybrid", status.ArtifactStore)
				}
				assertInstructionsNameStore(t, status, ArtifactStoreHybrid)
			})
		}
	}
}

// Las instrucciones de fase nombraban `openspec` aunque el estado dijera `hybrid`.
func TestDeclaredHybridInstructionsNameHybrid(t *testing.T) {
	root := t.TempDir()
	seedReadyChange(t, root, "add-auth", "- [ ] 1.1 Work\n")
	declareArtifactStore(t, root, "hybrid")
	defer stubEngramExport(t, nil)()

	status, err := Resolve(ResolveOptions{CWD: root, ChangeName: "add-auth", IncludeInstructions: true})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	assertInstructionsNameStore(t, status, ArtifactStoreHybrid)
}

// Un `none` declarado no se convierte en `hybrid`: no pide guardar nada.
func TestDeclaredNoneIsNotReportedAsHybrid(t *testing.T) {
	root := t.TempDir()
	seedReadyChange(t, root, "add-auth", "- [ ] 1.1 Work\n")
	declareArtifactStore(t, root, "none")

	status, err := Resolve(ResolveOptions{CWD: root, ChangeName: "add-auth"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if status.ArtifactStore == ArtifactStoreHybrid {
		t.Error("un `none` declarado se informó como hybrid")
	}
}

func assertInstructionsNameStore(t *testing.T, status Status, want ArtifactStore) {
	t.Helper()
	if status.PhaseInstructions == nil {
		t.Fatal("faltan las instrucciones de fase")
	}
	joined := strings.Join(status.PhaseInstructions.Apply, "\n")
	if !strings.Contains(joined, "Artifact store: "+string(want)+";") {
		t.Errorf("las instrucciones de apply no nombran %q:\n%s", want, joined)
	}
}
