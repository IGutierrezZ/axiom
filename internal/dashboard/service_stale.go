package dashboard

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/branch"
	"github.com/IGutierrezZ/axiom/v3/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v3/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// Avisos de worktree desaparecido con acción (panel-incrementos). El dashboard no interpreta el texto
// del aviso: pide al motor las entradas obsoletas del registro local (engine.StaleWorktrees) y resuelve
// una ejecutando en proceso `done` o `ensure`, como el resto de acciones de ramas del panel.

// errStaleNotFound indica que la entrada pedida ya no es obsoleta (se resolvió o el worktree volvió).
var errStaleNotFound = errors.New("la entrada ya no figura como worktree desaparecido")

func (s *Service) staleWorktrees() ([]engine.StaleWorktree, workspace.Location, error) {
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		return nil, loc, err
	}
	return engine.Default().StaleWorktrees(context.Background(), loc), loc, nil
}

// GetStaleWorktrees lista las entradas obsoletas del registro local con su acción.
func (s *Service) GetStaleWorktrees() ([]StaleWorktreeDTO, error) {
	stale, _, err := s.staleWorktrees()
	if err != nil {
		return nil, err
	}
	result := make([]StaleWorktreeDTO, 0, len(stale))
	for _, entry := range stale {
		result = append(result, StaleWorktreeDTO{
			Change: entry.Change, Lane: string(entry.Lane), Kind: string(entry.Kind), Branch: entry.Branch,
			Worktree: entry.Worktree, BranchExists: entry.BranchExists, Action: entry.Action(), Warning: entry.Warning(),
		})
	}
	return result, nil
}

// ResolveStaleWorktree recalcula la lista, localiza la entrada pedida y ejecuta su acción: `done` si la
// rama ya no existe (limpia el registro sin recrear nada) o `ensure` en modo worktree si existe. Un
// rechazo del motor sale como *branch.RefusalError (409 tipado); una entrada que ya no es obsoleta, como
// errStaleNotFound.
func (s *Service) ResolveStaleWorktree(ctx context.Context, req ResolveStaleRequest) (*ResolveStaleResponse, error) {
	if err := pathsafe.Component(req.Change); err != nil {
		return nil, err
	}
	lane := branch.Lane(req.Lane)
	if lane == "" {
		lane = branch.LaneSDD
	}
	if lane != branch.LaneSDD && lane != branch.LaneODD {
		return nil, fmt.Errorf("el carril %q no es válido: usa sdd u odd", req.Lane)
	}
	kind := branch.BranchKind(req.Kind)
	if kind == "" {
		kind = branch.KindChange
	}
	if kind != branch.KindChange && kind != branch.KindArchive {
		return nil, fmt.Errorf("la clase %q no es válida: usa change o archive", req.Kind)
	}
	stale, _, err := s.staleWorktrees()
	if err != nil {
		return nil, err
	}
	var entry *engine.StaleWorktree
	for i := range stale {
		if stale[i].Change == req.Change && stale[i].Lane == lane && stale[i].Kind == kind {
			entry = &stale[i]
			break
		}
	}
	if entry == nil {
		return nil, errStaleNotFound
	}

	cwd := entry.WorkspaceRoot
	action := entry.Action()
	var result branch.Result
	var message string
	if action == engine.StaleActionDone {
		result = engine.Default().Done(ctx, engine.DoneRequest{CWD: cwd, Change: entry.Change, Lane: lane})
		message = "Se ejecutó `axiom branch done`. " + doneSummary(result)
	} else {
		result = engine.Default().Ensure(ctx, engine.EnsureRequest{
			CWD: cwd, Change: entry.Change, Lane: lane, Mode: branch.ModeWorktree, Archive: kind == branch.KindArchive,
		})
		message = fmt.Sprintf("Se restauró el worktree de la rama %s del cambio %s.", entry.Branch, entry.Change)
	}
	if result.Status != branch.StatusReady {
		refusal := ensureRefusal(result, entry.Change, cwd)
		if action == engine.StaleActionDone {
			refusal.Message += " " + doneSummary(result)
		}
		return nil, refusal
	}
	return &ResolveStaleResponse{Success: true, Action: action, Change: entry.Change, Message: message}, nil
}

// doneSummary resume lo que hizo `done` rama a rama, en todos los repositorios del cambio: las que
// eliminó con su worktree, las que conservó (fusión no confirmada u otro motivo) y las que ya no existían.
func doneSummary(result branch.Result) string {
	var removed, kept, absent []string
	for _, repository := range result.Repositories {
		for _, b := range repository.Branches {
			name := b.Name
			if len(result.Repositories) > 1 {
				name = repository.Name + ":" + b.Name
			}
			switch b.Outcome {
			case branch.OutcomeRemoved:
				removed = append(removed, name)
			case branch.OutcomeKept:
				kept = append(kept, name)
			case branch.OutcomeAbsent:
				absent = append(absent, name)
			}
		}
	}
	var parts []string
	if len(removed) > 0 {
		parts = append(parts, "Eliminadas con su worktree: "+strings.Join(removed, ", ")+".")
	}
	if len(kept) > 0 {
		parts = append(parts, "Conservadas (fusión no confirmada u otro motivo): "+strings.Join(kept, ", ")+".")
	}
	if len(absent) > 0 {
		parts = append(parts, "Ya no existían: "+strings.Join(absent, ", ")+".")
	}
	if len(parts) == 0 {
		return "No había ramas que procesar."
	}
	return strings.Join(parts, " ")
}
