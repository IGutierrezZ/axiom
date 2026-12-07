package registry

// Benchmarks del registro local de ramas, que el listado del panel lee en cada petición para agregar
// los cambios de los worktrees. Se ejecutan a mano; la CI no los corre porque en runners compartidos
// el ruido supera la señal. Orden, desde la raíz del repositorio:
//
//	go test ./internal/branch/registry/ -run '^$' -bench . -benchmem
//
// Para comprobar solo que compilan y corren: añade -benchtime=1x.

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// seedRecords guarda n registros SDD válidos, uno por cambio, en el registro de commonDir.
func seedRecords(b *testing.B, root, commonDir string, n int) {
	b.Helper()
	store := New()
	for i := range n {
		change := fmt.Sprintf("inc-%03d-cambio", i)
		record := validRecord(root, commonDir)
		record.Change = change
		record.Exceptions.Branch = "inc/" + change
		repo := &record.Repositories[0]
		repo.Branches = []branch.RecordBranch{
			{Name: "inc/" + change, Kind: branch.KindChange, Worktree: filepath.Join(filepath.Dir(root), change, "axiom")},
			{Name: "inc/" + change + "-core", Kind: branch.KindRole, RoleID: "core", Worktree: filepath.Join(filepath.Dir(root), change+"-core", "axiom")},
		}
		if err := store.Save(commonDir, record); err != nil {
			b.Fatalf("guardar el registro %d: %v", i, err)
		}
	}
}

func BenchmarkStoreList(b *testing.B) {
	for _, n := range []int{20, 75, 500} {
		b.Run(fmt.Sprintf("registros=%d", n), func(b *testing.B) {
			base := b.TempDir()
			root := filepath.Join(base, "repo")
			commonDir := filepath.Join(root, ".git")
			seedRecords(b, root, commonDir, n)
			store := New()
			for b.Loop() {
				records, err := store.List(commonDir, branch.LaneSDD)
				if err != nil {
					b.Fatal(err)
				}
				if len(records) != n {
					b.Fatalf("List devolvió %d registros, se esperaban %d", len(records), n)
				}
			}
		})
	}
}
