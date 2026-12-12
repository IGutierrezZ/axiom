package dashboard

import (
	"context"
	"path/filepath"
	"time"
)

// nextAwaitGate es el `nextRecommended` del status nativo cuando una compuerta espera decisión.
const nextAwaitGate = "await-gate"

// listingStatusBudgetDefault es el límite de tiempo de la consulta del status nativo en una ronda del
// listado (H-62, RF-WEB-61). Con la pasarela real cada cambio cuesta del orden de 250 ms en frío: con
// unas decenas de cambios activos, la primera carga pasaría de los 10 s. Agotado, los cambios que
// faltan se completan en las rondas siguientes del sondeo.
const listingStatusBudgetDefault = 2 * time.Second

// statusBudget devuelve el límite de una ronda: listingStatusBudget si se fijó, o el valor por defecto.
func (s *Service) statusBudget() time.Duration {
	if s.listingStatusBudget > 0 {
		return s.listingStatusBudget
	}
	return listingStatusBudgetDefault
}

// withNextRecommended proyecta sobre el resumen de un cambio activo el `nextRecommended` del status
// nativo, que pide a la pasarela de compuertas (H-29, prov:WEB:2). Con `await-gate` apaga las
// banderas por ficheros que proponen avanzar (spec, design, verificación global y archivo) y las de
// roles en espera, y anota la compuerta pendiente; con otro valor, «Listo para design» exige
// `design`. La verificación global exige siempre `verify` y el archivo, `archive`. Sin pasarela, o si el status no se puede leer, el resumen queda como lo infirieron los
// ficheros. path es la carpeta del cambio, `<planning home>/changes/<nombre>`: el status se resuelve
// desde la raíz de su workspace, también cuando el cambio vive en un worktree.
//
// ctx lleva el límite de tiempo de la ronda (H-62). Si ya se agotó, el status no se consulta y el
// resumen vuelve incompleto (false), con la inferencia por ficheros, para que no se guarde en la caché.
func (s *Service) withNextRecommended(ctx context.Context, summary IncrementSummaryDTO, path string) (IncrementSummaryDTO, bool) {
	if summary.Type != "active" {
		return summary, true
	}
	gw := s.gatesGateway()
	if gw == nil {
		return summary, true
	}
	if ctx.Err() != nil {
		return summary, false
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	stop, err := gw.Stop(ctx, root, summary.Name)
	if err != nil {
		// Un status ilegible es un resultado; un corte por el límite, no.
		return summary, ctx.Err() == nil
	}
	if stop.NextRecommended == "" {
		return summary, true
	}
	summary.NextRecommended = stop.NextRecommended
	summary.ReadyForDesign = summary.ReadyForDesign && stop.NextRecommended == "design"
	// La verificación global y el archivo son los que recomienda el status: el verify global solo
	// cuando es obligatorio (ISO), y tras la última compuerta toca archivar aunque no haya
	// verify-report.md (H-178).
	summary.ReadyForGlobalVerify = stop.NextRecommended == "verify"
	summary.ReadyForArchive = stop.NextRecommended == "archive"
	if stop.NextRecommended == nextAwaitGate {
		summary.PendingSpec = false
		// Lo que espera es una decisión, no el trabajo de un rol (H-147).
		summary.WaitingRoles, summary.PendingRoles = false, nil
		if stop.Question != nil {
			summary.PendingGate = stop.Question.Gate
		}
	}
	return summary, true
}

// detailSummary es el resumen del detalle de un cambio, con el `nextRecommended` del status nativo
// proyectado como en el listado (H-178): la cabecera propone el mismo paso que la fila de Inicio.
func (s *Service) detailSummary(path, kind string) IncrementSummaryDTO {
	ctx, cancel := context.WithTimeout(context.Background(), s.statusBudget())
	defer cancel()
	summary, _ := s.withNextRecommended(ctx, s.inspectIncrement(path, filepath.Base(path), kind), path)
	return summary
}
