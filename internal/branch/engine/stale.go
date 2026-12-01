package engine

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/branch"
	"github.com/IGutierrezZ/axiom/v3/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v3/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v3/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// Acciones que resuelven una entrada obsoleta del registro local.
const (
	// StaleActionDone limpia el registro de un cambio cuya rama ya no existe (`axiom branch done`).
	StaleActionDone = "done"
	// StaleActionEnsure restaura el worktree de una rama que sigue existiendo (`axiom branch ensure`).
	StaleActionEnsure = "ensure"
)

// StaleWorktree es una entrada del registro local cuyo worktree ya no existe o no es accesible. Es el
// dato estructurado detrás del aviso de RegisteredChanges y de ODDWorktrees: el dashboard lo usa para
// ofrecer la acción sin interpretar el texto.
type StaleWorktree struct {
	// Change es el nombre del cambio y Lane su carril.
	Change string
	Lane   branch.Lane
	// Branch es la rama registrada, Kind su clase (`change` o `archive`) y Worktree la ruta ausente.
	Branch   string
	Kind     branch.BranchKind
	Worktree string
	// BranchExists dice si la rama sigue existiendo en su repositorio, en local o como rama de
	// seguimiento de `origin`. Sin rama no hay nada que restaurar: solo queda el registro.
	BranchExists bool
	// WorkspaceRoot es la raíz desde la que se ejecuta la acción.
	WorkspaceRoot string
}

// Action es la acción correcta para la entrada: restaurar el worktree si la rama existe; limpiar el
// registro si no, porque `ensure` recrearía desde la integración una rama de un cambio ya terminado.
func (s StaleWorktree) Action() string {
	if s.BranchExists {
		return StaleActionEnsure
	}
	return StaleActionDone
}

// Warning es el aviso en castellano de la entrada, con la orden que la resuelve.
func (s StaleWorktree) Warning() string {
	command := fmt.Sprintf("axiom branch %s --change %s --cwd %s", s.Action(), pathquote.ShellWord(s.Change), pathquote.Quote(s.WorkspaceRoot))
	if s.Lane == branch.LaneODD {
		command += " --lane odd"
	}
	verb := "límpialo del registro con"
	if s.Action() == StaleActionEnsure {
		verb = "restáuralo con"
		if s.Kind == branch.KindArchive {
			command += " --archive"
		}
	}
	return fmt.Sprintf(
		"el worktree %s de la rama %s del cambio %s figura en el registro local pero ya no existe o no es accesible; se omite (%s `%s`)",
		s.Worktree, s.Branch, s.Change, verb, command)
}

func (e *Engine) staleWorktree(ctx context.Context, change string, lane branch.Lane, repo branch.RecordRepo, registered branch.RecordBranch, workspaceRoot string) StaleWorktree {
	return StaleWorktree{
		Change: change, Lane: lane, Branch: registered.Name, Kind: registered.Kind, Worktree: registered.Worktree,
		BranchExists:  e.branchExists(ctx, repo, registered.Name),
		WorkspaceRoot: workspaceRoot,
	}
}

// branchExists dice si la rama existe como la ve `done`: la local según git y, si no, la rama de
// seguimiento de `origin`. Solo se consulta para entradas cuyo worktree falta. Si git no puede
// responder (repositorio ausente o ilegible), cae a leer las referencias de los ficheros.
func (e *Engine) branchExists(ctx context.Context, repo branch.RecordRepo, name string) bool {
	local, err := e.git.BranchExists(ctx, repo.GitRoot, name)
	if err != nil {
		return branchRefExists(repo.CommonDir, name)
	}
	if local {
		return true
	}
	_, remote, err := e.git.ResolveCommit(ctx, repo.GitRoot, "refs/remotes/origin/"+name)
	if err != nil {
		return branchRefExists(repo.CommonDir, name)
	}
	return remote
}

// StaleWorktrees lista las entradas del registro local de ambos carriles cuyo worktree ya no existe.
// Como RegisteredChanges, lee ficheros y solo consulta a git por la rama de cada entrada obsoleta; nunca falla: sin repositorio o sin registro devuelve nada.
func (e *Engine) StaleWorktrees(ctx context.Context, loc workspace.Location) []StaleWorktree {
	if ctx.Err() != nil {
		return nil
	}
	planningRoot, ok := gitcommon.GitRootFromFiles(loc.WorkspaceRoot)
	if !ok {
		return nil
	}
	common, err := gitcommon.CommonDirFromFiles(planningRoot)
	if err != nil {
		return nil
	}
	var stale []StaleWorktree
	for _, lane := range []branch.Lane{branch.LaneSDD, branch.LaneODD} {
		records, err := e.registry.List(common, lane)
		if err != nil {
			continue
		}
		for _, record := range records {
			for _, repo := range record.Repositories {
				if !pathidentity.SameDirectory(repo.CommonDir, common) {
					continue
				}
				for _, registered := range repo.Branches {
					if registered.Worktree == "" || (registered.Kind != branch.KindChange && registered.Kind != branch.KindArchive) {
						continue
					}
					if info, err := os.Stat(registered.Worktree); err != nil || !info.IsDir() {
						stale = append(stale, e.staleWorktree(ctx, record.Change, lane, repo, registered, loc.WorkspaceRoot))
					}
				}
			}
		}
	}
	return stale
}

// branchRefExists es el respaldo de branchExists cuando git no responde: dice, solo leyendo ficheros del git common dir, si existe la rama como local o como
// rama de seguimiento de `origin`: la referencia suelta o una línea de `packed-refs`.
func branchRefExists(commonDir, name string) bool {
	if commonDir == "" || name == "" || strings.Contains(name, "..") || filepath.IsAbs(name) || strings.HasPrefix(name, "/") {
		return false
	}
	refs := []string{"refs/heads/" + name, "refs/remotes/origin/" + name}
	for _, ref := range refs {
		if info, err := os.Stat(filepath.Join(commonDir, filepath.FromSlash(ref))); err == nil && info.Mode().IsRegular() {
			return true
		}
	}
	packed, err := os.ReadFile(filepath.Join(commonDir, "packed-refs"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(packed), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		for _, ref := range refs {
			if fields[1] == ref {
				return true
			}
		}
	}
	return false
}
