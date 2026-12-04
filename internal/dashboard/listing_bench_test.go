package dashboard

// Benchmarks del listado de incrementos (GET /api/increments) con un generador de N archivados. Se
// ejecutan a mano; la CI no los corre porque en runners compartidos el ruido supera la señal. Orden,
// desde la raíz del repositorio:
//
//	go test ./internal/dashboard/ -run '^$' -bench BenchmarkGetIncrements -benchmem
//
// Para comprobar solo que compilan y corren: añade -benchtime=1x.
//
// «caliente» repite el listado con el mismo servicio (régimen estable del panel: caché de inspección
// y del motor de ramas); «frío» crea un servicio por iteración y lo evalúa todo. La métrica B-json es
// el tamaño de la respuesta serializada.

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/workspace/workspacetest"
)

// seedListing crea un monorepo embebido con git y, por cada i < n, un cambio SDD archivado completo y
// un documento ODD integrado, como los que se acumulan en un proyecto real; además, tres cambios
// activos. Devuelve la raíz del proyecto.
func seedListing(b *testing.B, n int) string {
	b.Helper()
	ws := workspacetest.Embedded(b, ".")
	tasks := "# Tareas\n" + strings.Repeat("- [x] T-01 · una tarea hecha\n", 10)
	for i := range n {
		dir := filepath.Join(ws.Home, "changes", "archive", fmt.Sprintf("2026-%02d-%02d-inc-%03d-cambio-archivado", i%12+1, i%28+1, i))
		for name, content := range map[string]string{
			"proposal.md":                 "# Propuesta\n\nIntención del cambio.\n",
			"specs/dominio/spec.md":       "# Delta\n\n## ADDED Requirements\n\n### Requirement: Algo (RF-X-1)\n",
			"design.md":                   "# Diseño\n",
			"tasks.md":                    tasks,
			"verify-report.md":            "# Verificación\n\n**Estado:** limpio\n",
			"archive-report.md":           "# Archivo\n",
			"context/work-item.json":      fmt.Sprintf(`{"external_ref":"ado:%d"}`, 1000+i),
			"context/work-item.md":        "> datos importados\n",
			"pruebas.md":                  "# Pruebas\n",
			"explicacion/resumen-spec.md": "# Resumen\n",
		} {
			workspacetest.WriteFile(b, filepath.Join(dir, filepath.FromSlash(name)), content)
		}
		odd := fmt.Sprintf("# ODD: Feature %d\n\nexternal_ref: ado:%d\n\n## Tareas\n\n%s", i, 5000+i, strings.Repeat("- [x] T · hecha\n", 5))
		workspacetest.WriteFile(b, filepath.Join(ws.Master, "odd", "tasks", fmt.Sprintf("feature-%03d.md", i)), odd)
	}
	for i := range 3 {
		dir := filepath.Join(ws.Home, "changes", fmt.Sprintf("inc-9%02d-activo", i))
		workspacetest.WriteFile(b, filepath.Join(dir, "proposal.md"), "# Propuesta\n")
		workspacetest.WriteFile(b, filepath.Join(dir, "tasks.md"), "# Tareas\n- [x] a\n- [ ] b\n")
	}
	benchGit(b, ws.Master, "init", "-q", "-b", "main")
	benchGit(b, ws.Master, "add", "-A")
	benchGit(b, ws.Master, "-c", "user.name=axiom-bench", "-c", "user.email=axiom-bench@example.invalid",
		"-c", "commit.gpgsign=false", "commit", "-q", "-m", "base")
	return ws.Master
}

func benchGit(b *testing.B, dir string, args ...string) {
	b.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	if output, err := command.CombinedOutput(); err != nil {
		b.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
}

func BenchmarkGetIncrements(b *testing.B) {
	if _, err := exec.LookPath("git"); err != nil {
		b.Skip("git no está disponible en el PATH")
	}
	for _, n := range []int{75, 500} {
		root := seedListing(b, n)
		want := 2*n + 3
		list := func(svc *Service) []IncrementSummaryDTO {
			items, _, err := svc.GetIncrements()
			if err != nil {
				b.Fatal(err)
			}
			if len(items) != want {
				b.Fatalf("el listado tiene %d incrementos, se esperaban %d", len(items), want)
			}
			return items
		}
		b.Run(fmt.Sprintf("archivados=%d/caliente", n), func(b *testing.B) {
			svc := NewService(root)
			payload, err := json.Marshal(list(svc))
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				list(svc)
			}
			b.ReportMetric(float64(len(payload)), "B-json")
		})
		b.Run(fmt.Sprintf("archivados=%d/frio", n), func(b *testing.B) {
			for b.Loop() {
				list(NewService(root))
			}
		})
	}
}
