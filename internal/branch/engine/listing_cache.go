package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// ListingCache guarda, entre las rondas del sondeo del panel (F1-2, A-01), lo que el listado de
// incrementos calcula lanzando git: el estado de cada worktree ODD y los cambios pendientes de
// archivar. Cada entrada lleva una clave que se lee de ficheros, sin procesos: si la clave coincide,
// se devuelve lo guardado y no se lanza ningún git. Solo la usa el panel (WithListingCache); la CLI y
// la TUI evalúan siempre. El valor cero está listo para usarse.
//
// La clave de un worktree ODD reúne el HEAD del worktree y la rama a la que apunta, las referencias
// de las bases candidatas, el sello de `packed-refs`, el del `index` del worktree y la huella de
// `odd/tasks`. Un cambio sin preparar en un fichero ajeno a `odd/tasks` que no toque el `index` no la
// cambia: solo afecta a la marca informativa de worktree integrado, y la acepta el diseño aprobado.
// Con el backend reftable las referencias no están en ficheros y no hay caché.
type ListingCache struct {
	mu      sync.Mutex
	odd     map[string]oddCacheEntry
	pending map[string]pendingCacheEntry
}

type oddCacheEntry struct {
	key   string
	state ODDWorktree
}

type pendingCacheEntry struct {
	key     string
	pending []branch.PendingChange
}

// WithListingCache hace que el motor reutilice las evaluaciones guardadas en cache. Con nil evalúa
// siempre, como Default.
func (e *Engine) WithListingCache(cache *ListingCache) *Engine {
	e.listing = cache
	return e
}

func (c *ListingCache) oddState(root, key string) (ODDWorktree, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.odd[root]
	if !ok || entry.key != key {
		return ODDWorktree{}, false
	}
	return cloneODDWorktree(entry.state), true
}

func (c *ListingCache) storeODDState(root, key string, state ODDWorktree) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.odd == nil {
		c.odd = map[string]oddCacheEntry{}
	}
	c.odd[root] = oddCacheEntry{key: key, state: cloneODDWorktree(state)}
}

// retainODD olvida los worktrees que no se evaluaron en la última ronda (cerrados o de otro proyecto).
func (c *ListingCache) retainODD(roots []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for root := range c.odd {
		if !slices.Contains(roots, root) {
			delete(c.odd, root)
		}
	}
}

func (c *ListingCache) pendingChanges(workspaceRoot, key string) ([]branch.PendingChange, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.pending[workspaceRoot]
	if !ok || entry.key != key {
		return nil, false
	}
	return slices.Clone(entry.pending), true
}

func (c *ListingCache) storePendingChanges(workspaceRoot, key string, pending []branch.PendingChange) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.pending == nil {
		c.pending = map[string]pendingCacheEntry{}
	}
	c.pending[workspaceRoot] = pendingCacheEntry{key: key, pending: slices.Clone(pending)}
}

func cloneODDWorktree(state ODDWorktree) ODDWorktree {
	state.Docs = slices.Clone(state.Docs)
	return state
}

// oddWorktreeKey es la clave de caché de un worktree ODD. ok es falso si no se puede leer de ficheros
// (reftable, HEAD ilegible o un nombre de referencia que no es una ruta segura): entonces se evalúa.
func oddWorktreeKey(loc workspace.Location, planningRoot, common string, record branch.Record, registered branch.RecordBranch) (string, bool) {
	root := registered.Worktree
	gitDir, err := gitcommon.GitDirFromFiles(root)
	if err != nil {
		return "", false
	}
	head, ok := headStamp(gitDir, common)
	if !ok {
		return "", false
	}
	repo := branch.RepoPlan{GitRoot: planningRoot, IntegrationBranch: integrationBranchOf(loc, planningRoot), BaseRef: record.Exceptions.Base}
	refs, ok := baseRefsStamp(common, repo)
	if !ok {
		return "", false
	}
	return strings.Join([]string{
		record.Change, registered.Name, repo.IntegrationBranch, repo.BaseRef, head, refs,
		"index=" + fileStamp(filepath.Join(gitDir, "index")),
		"odd=" + dirStamp(filepath.Join(root, filepath.FromSlash(ODDTasksDir))),
	}, "\n"), true
}

// pendingArchiveKey es la clave de caché de los cambios pendientes de archivar: el resultado depende
// solo del árbol de la base resuelta, que no cambia mientras no cambien sus referencias.
func pendingArchiveKey(loc workspace.Location) (string, bool) {
	root, ok := gitcommon.GitRootFromFiles(loc.WorkspaceRoot)
	if !ok {
		return "", false
	}
	common, err := gitcommon.CommonDirFromFiles(root)
	if err != nil {
		return "", false
	}
	integration := integrationBranchOf(loc, root)
	refs, ok := baseRefsStamp(common, branch.RepoPlan{GitRoot: root, IntegrationBranch: integration})
	if !ok {
		return "", false
	}
	return strings.Join([]string{root, loc.PlanningHome, integration, refs}, "\n"), true
}

// headStamp es el contenido del HEAD de un git dir y, si apunta a una rama, el de la referencia de
// esa rama en el common dir.
func headStamp(gitDir, common string) (string, bool) {
	content, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", false
	}
	head := strings.TrimSpace(string(content))
	target, symbolic := strings.CutPrefix(head, "ref:")
	if !symbolic {
		return head, true
	}
	target = strings.TrimSpace(target)
	if strings.HasSuffix(target, "/.invalid") {
		return "", false
	}
	loose, ok := looseRefStamp(common, target)
	if !ok {
		return "", false
	}
	return head + "=" + loose, true
}

// baseRefsStamp reúne las referencias de las bases candidatas de repo (baseCandidates) tal como están
// en ficheros: la suelta de cada una y el sello de `packed-refs`, que las contiene empaquetadas. Es
// más amplia que la base resuelta, así que cualquier cambio de esta la cambia.
func baseRefsStamp(common string, repo branch.RepoPlan) (string, bool) {
	if _, err := os.Stat(filepath.Join(common, "reftable")); err == nil {
		return "", false
	}
	refs := []string{}
	for _, candidate := range baseCandidates(repo) {
		if strings.HasPrefix(candidate.full, "refs/") {
			refs = append(refs, candidate.full)
		}
	}
	if repo.BaseRef != "" {
		refs = append(refs, "refs/tags/"+repo.BaseRef)
	}
	parts := []string{"packed=" + fileStamp(filepath.Join(common, "packed-refs"))}
	for _, ref := range refs {
		loose, ok := looseRefStamp(common, ref)
		if !ok {
			return "", false
		}
		parts = append(parts, ref+"="+loose)
	}
	return strings.Join(parts, "\n"), true
}

// looseRefStamp es el contenido de la referencia suelta ref del common dir, o "-" si no existe. ok
// es falso si ref no es un nombre de referencia que se pueda leer como ruta sin salir del common dir.
func looseRefStamp(common, ref string) (string, bool) {
	if !strings.HasPrefix(ref, "refs/") || strings.Contains(ref, "..") || strings.Contains(ref, `\`) {
		return "", false
	}
	content, err := os.ReadFile(filepath.Join(common, filepath.FromSlash(ref)))
	if err != nil {
		return "-", true
	}
	return strings.TrimSpace(string(content)), true
}

// fileStamp es el mtime y el tamaño de un fichero, o "-" si no existe.
func fileStamp(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "-"
	}
	return fmt.Sprintf("%d:%d", info.ModTime().UnixNano(), info.Size())
}

// dirStamp es el mtime de un directorio y el nombre, el mtime y el tamaño de cada entrada, o "-" si
// no se puede leer.
func dirStamp(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "-"
	}
	var stamp strings.Builder
	stamp.WriteString(fileStamp(dir))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return "-"
		}
		fmt.Fprintf(&stamp, "|%s:%d:%d", entry.Name(), info.ModTime().UnixNano(), info.Size())
	}
	return stamp.String()
}
