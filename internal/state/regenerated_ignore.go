package state

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
)

// teamRootDirs son las carpetas de la raíz del proyecto en las que Axiom escribe ficheros propios
// pero que también son del equipo (flujos de CI, ajustes del editor): nunca se excluyen enteras,
// para no ocultar un fichero nuevo del equipo, sino fichero a fichero.
var teamRootDirs = map[string]bool{".github": true, ".vscode": true}

// regeneratedBlockBegin y regeneratedBlockEnd delimitan, en `info/exclude`, las líneas de lo que
// Axiom regenera en la raíz del proyecto de prefix. El bloque es uno por proyecto del repositorio.
func regeneratedBlockBegin(prefix string) string {
	return "# Axiom: ficheros que regenera sync en " + prefix + " (no versionar)"
}

func regeneratedBlockEnd(prefix string) string {
	return "# Axiom: fin de los ficheros que regenera sync en " + prefix
}

// EnsureRegeneratedIgnored excluye de git lo que Axiom regenera en la raíz del proyecto root
// (paths, rutas absolutas de lo que acaba de escribir) para que no aparezca como cambios sin
// versionar en un proyecto ajeno (H-159). Escribe en el `info/exclude` del common dir, como
// EnsureProjectStateIgnored, dentro de un bloque delimitado por proyecto que la desinstalación
// retira entero (RemoveProjectIgnored).
//
// Lo que git ya sigue no se excluye. Una carpeta de la raíz en la que git no sigue nada se excluye
// entera; si sigue algo dentro, o es una carpeta del equipo (teamRootDirs), se excluyen uno a uno
// los ficheros. El bloque conserva lo que ya tenía (un `sync` parcial no lo encoge, porque no borra
// lo de los demás agentes) salvo lo que git haya pasado a seguir y lo que ya no existe en el
// proyecto, como las rutas de un agente desinstalado (H-190). Las rutas fuera de root y las de
// `.axiom/` y `.git/` se ignoran.
//
// Es idempotente, conserva las líneas ajenas y trabaja solo sobre ficheros. No hace nada si root no
// está en un repositorio git.
func EnsureRegeneratedIgnored(root string, paths []string) error {
	_, _, err := rewriteRegeneratedBlock(root, paths)
	return err
}

// PruneRegeneratedIgnored retira del bloque de lo que Axiom regenera en la raíz del proyecto root
// las entradas que git ya sigue o que ya no existen, sin añadir ninguna: lo usa la desinstalación de
// un agente cuando quedan otros en el proyecto (H-190). Devuelve el fichero y las entradas que
// quitó; sin nada que quitar no escribe.
func PruneRegeneratedIgnored(root string) (excludePath string, removed []string, err error) {
	return rewriteRegeneratedBlock(root, nil)
}

// rewriteRegeneratedBlock es el cuerpo de EnsureRegeneratedIgnored y PruneRegeneratedIgnored:
// rehace el bloque de root con lo que conserva y las entradas de paths, y devuelve las entradas
// del bloque anterior que ya no están.
func rewriteRegeneratedBlock(root string, paths []string) (string, []string, error) {
	excludePath, prefix, ok, err := projectExcludeTarget(root)
	if err != nil || !ok {
		return "", nil, err
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", nil, fmt.Errorf("resolver la raíz del proyecto %q: %w", root, err)
	}
	index := readTrackedIndex(absRoot)

	existingBytes, err := os.ReadFile(excludePath)
	if err != nil && !os.IsNotExist(err) {
		return "", nil, fmt.Errorf("leer %s: %w", excludePath, err)
	}
	existing := string(existingBytes)
	eol := "\n"
	if strings.Contains(existing, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	before, block, after, found := cutRegeneratedBlock(lines, prefix)

	wanted := map[string]bool{}
	for _, entry := range block {
		if !index.tracksEntry(entry, prefix) && entryExists(absRoot, prefix, entry) {
			wanted[entry] = true
		}
	}
	for _, entry := range regeneratedEntries(absRoot, prefix, paths, index) {
		wanted[entry] = true
	}
	entries := withoutCoveredEntries(wanted)
	if (found && slices.Equal(entries, block)) || (!found && len(entries) == 0) {
		return excludePath, nil, nil
	}
	var removed []string
	for _, entry := range block {
		if !slices.Contains(entries, entry) {
			removed = append(removed, entry)
		}
	}

	out := append([]string{}, before...)
	if len(entries) > 0 {
		out = append(out, regeneratedBlockBegin(prefix))
		out = append(out, entries...)
		out = append(out, regeneratedBlockEnd(prefix))
	}
	out = append(out, after...)
	updated := ""
	if len(out) > 0 {
		updated = strings.Join(out, eol) + eol
	}
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return "", nil, fmt.Errorf("crear %s: %w", filepath.Dir(excludePath), err)
	}
	if _, err := filemerge.WriteFileAtomic(excludePath, []byte(updated), 0o644); err != nil {
		return "", nil, fmt.Errorf("escribir %s: %w", excludePath, err)
	}
	return excludePath, removed, nil
}

// entryExists dice si sigue existiendo en el proyecto lo que excluye una entrada del bloque (un
// fichero o una carpeta, anclados con prefix en la raíz absRoot). Una entrada sin el prefijo del
// proyecto, o que no se puede comprobar, no se da por desaparecida.
func entryExists(absRoot, prefix, entry string) bool {
	if !strings.HasPrefix(entry, prefix) {
		return true
	}
	rel := strings.TrimSuffix(strings.TrimPrefix(entry, prefix), "/")
	_, err := os.Lstat(filepath.Join(absRoot, filepath.FromSlash(rel)))
	return !os.IsNotExist(err)
}

// regeneratedEntries traduce paths a patrones anclados con prefix según la regla de
// EnsureRegeneratedIgnored.
func regeneratedEntries(absRoot, prefix string, paths []string, index trackedIndex) []string {
	gitPrefix := strings.TrimPrefix(prefix, "/")
	var entries []string
	for _, path := range paths {
		rel, err := filepath.Rel(absRoot, path)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		rel = filepath.ToSlash(rel)
		top, _, nested := strings.Cut(rel, "/")
		if top == ".axiom" || top == ".git" {
			continue
		}
		switch {
		case nested && !teamRootDirs[top] && !index.tracksUnder(gitPrefix+top+"/"):
			entries = append(entries, prefix+top+"/")
		case !index.tracksFile(gitPrefix + rel):
			entries = append(entries, prefix+rel)
		}
	}
	return entries
}

// withoutCoveredEntries ordena las entradas y quita las que ya cubre una carpeta excluida entera.
func withoutCoveredEntries(wanted map[string]bool) []string {
	entries := make([]string, 0, len(wanted))
	for entry := range wanted {
		covered := false
		for other := range wanted {
			if other != entry && strings.HasSuffix(other, "/") && strings.HasPrefix(entry, other) {
				covered = true
				break
			}
		}
		if !covered {
			entries = append(entries, entry)
		}
	}
	sort.Strings(entries)
	return entries
}

// cutRegeneratedBlock separa lines (sin finales de línea) en lo anterior al bloque de prefix, sus
// patrones y lo posterior. Sin bloque, before es lines entero. Un bloque sin línea de cierre
// termina en la primera línea vacía o de comentario.
func cutRegeneratedBlock(lines []string, prefix string) (before, block, after []string, found bool) {
	begin, end := regeneratedBlockBegin(prefix), regeneratedBlockEnd(prefix)
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == begin {
			start = i
			break
		}
	}
	if start < 0 {
		return lines, nil, nil, false
	}
	i := start + 1
	for ; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == end {
			return lines[:start], block, lines[i+1:], true
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			break
		}
		block = append(block, trimmed)
	}
	return lines[:start], block, lines[i:], true
}

// trackedIndex es lo que git sigue en el repositorio, leído del índice sin lanzar procesos. known
// es false si el índice no se pudo interpretar: entonces no se da nada por seguido en un fichero
// (excluir un fichero seguido no tiene efecto en git) y sí en una carpeta (se excluye fichero a
// fichero), y no se retira nada que ya estuviera en el bloque.
type trackedIndex struct {
	paths []string
	known bool
}

func readTrackedIndex(absRoot string) trackedIndex {
	gitRoot, found := gitcommon.GitRootFromFiles(absRoot)
	if !found {
		return trackedIndex{}
	}
	paths, err := gitcommon.TrackedPathsFromFiles(gitRoot)
	switch {
	case err == nil:
		return trackedIndex{paths: paths, known: true}
	case errors.Is(err, gitcommon.ErrNoIndex):
		return trackedIndex{known: true}
	default:
		return trackedIndex{}
	}
}

func (t trackedIndex) tracksFile(rel string) bool {
	for _, path := range t.paths {
		if path == rel {
			return true
		}
	}
	return false
}

func (t trackedIndex) tracksUnder(dir string) bool {
	if !t.known {
		return true
	}
	for _, path := range t.paths {
		if strings.HasPrefix(path, dir) {
			return true
		}
	}
	return false
}

// tracksEntry dice si git sigue ya lo que excluye una entrada del bloque (el fichero, o algo bajo
// la carpeta). Con el índice sin interpretar no retira nada.
func (t trackedIndex) tracksEntry(entry, prefix string) bool {
	if !t.known || !strings.HasPrefix(entry, prefix) {
		return false
	}
	rel := strings.TrimPrefix(entry, "/")
	if strings.HasSuffix(rel, "/") {
		return t.tracksUnder(rel)
	}
	return t.tracksFile(rel)
}
