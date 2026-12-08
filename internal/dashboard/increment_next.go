package dashboard

import (
	"context"
	"path/filepath"
)

// nextAwaitGate es el `nextRecommended` del status nativo cuando una compuerta espera decisión.
const nextAwaitGate = "await-gate"

// withNextRecommended proyecta sobre el resumen de un cambio activo el `nextRecommended` del status
// nativo, que pide a la pasarela de compuertas (H-29, prov:WEB:2). Con `await-gate` apaga las
// banderas por ficheros que proponen avanzar (spec, design, verificación global y archivo) y anota
// la compuerta pendiente; con otro valor, «Listo para design» exige `design`. Sin pasarela, o si el
// status no se puede leer, el resumen queda como lo infirieron los ficheros. path es la carpeta del
// cambio, `<planning home>/changes/<nombre>`: el status se resuelve desde la raíz de su workspace,
// también cuando el cambio vive en un worktree.
func (s *Service) withNextRecommended(summary IncrementSummaryDTO, path string) IncrementSummaryDTO {
	if summary.Type != "active" {
		return summary
	}
	gw := s.gatesGateway()
	if gw == nil {
		return summary
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	stop, err := gw.Stop(context.Background(), root, summary.Name)
	if err != nil || stop.NextRecommended == "" {
		return summary
	}
	summary.NextRecommended = stop.NextRecommended
	summary.ReadyForDesign = summary.ReadyForDesign && stop.NextRecommended == "design"
	if stop.NextRecommended == nextAwaitGate {
		summary.PendingSpec, summary.ReadyForGlobalVerify, summary.ReadyForArchive = false, false, false
		if stop.Question != nil {
			summary.PendingGate = stop.Question.Gate
		}
	}
	return summary
}
