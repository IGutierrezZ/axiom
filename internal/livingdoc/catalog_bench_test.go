package livingdoc

// Benchmarks del catálogo de la spec viva (GET /api/livingdocs del panel y `axiom archive list`), que
// relee <planning home>/specs en cada consulta. Se ejecutan a mano; la CI no los corre porque en
// runners compartidos el ruido supera la señal. Orden, desde la raíz del repositorio:
//
//	go test ./internal/livingdoc/ -run '^$' -bench . -benchmem
//
// Para comprobar solo que compilan y corren: añade -benchtime=1x.
//
// El generador modela la spec viva que dejan N archivados: nueve requisitos con dos escenarios por
// archivado (la proporción de este repositorio, unos 660 requisitos con 75 archivados), repartidos en
// 50 dominios.

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

const (
	benchDomains            = 50
	benchRequirementsPerArc = 9
)

// seedSpecs escribe la spec viva de n archivados en un monorepo embebido y devuelve su raíz y el
// número de requisitos.
func seedSpecs(b *testing.B, n int) (string, int) {
	b.Helper()
	ws := workspacetest.Embedded(b, ".")
	total := n * benchRequirementsPerArc
	specs := make([]strings.Builder, benchDomains)
	for d := range specs {
		fmt.Fprintf(&specs[d], "# Dominio %d\n\n## Purpose\n\nCapacidad generada para el benchmark.\n\n## Requirements\n\n", d+1)
	}
	for r := range total {
		d := r % benchDomains
		fmt.Fprintf(&specs[d], "### Requirement: Requisito %d (REQ-%d.%d)\n\nEl sistema DEBE hacer algo concreto y verificable.\n\n", r, d+1, r/benchDomains+1)
		for s := range 2 {
			fmt.Fprintf(&specs[d], "#### Scenario: Escenario %d\n- **DADO** un estado\n- **CUANDO** ocurre algo\n- **ENTONCES** pasa lo esperado\n\n", s+1)
		}
	}
	for d := range specs {
		workspacetest.WriteFile(b, filepath.Join(ws.Home, "specs", fmt.Sprintf("dominio-%02d", d+1), "spec.md"), specs[d].String())
	}
	return ws.Master, total
}

func BenchmarkGetCatalog(b *testing.B) {
	for _, n := range []int{75, 500} {
		b.Run(fmt.Sprintf("archivados=%d", n), func(b *testing.B) {
			root, requirements := seedSpecs(b, n)
			svc := NewService(root, nil, nil)
			for b.Loop() {
				catalog, err := svc.GetCatalog(context.Background())
				if err != nil {
					b.Fatal(err)
				}
				if catalog.TotalRequirements != requirements {
					b.Fatalf("el catálogo tiene %d requisitos, se esperaban %d", catalog.TotalRequirements, requirements)
				}
			}
		})
	}
}
