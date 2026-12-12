package state

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
)

// excludeHeader encabeza las líneas que Axiom añade a `.git/info/exclude`.
const excludeHeader = "# Axiom: estado local del proyecto (no versionar)"

// EnsureProjectStateIgnored excluye de git el estado de proyecto de root (el
// fichero y su cerrojo) escribiendo en `.git/info/exclude` del repositorio al que
// pertenece root. No hace nada si root no está en un repositorio git.
//
// Se usa `info/exclude` y no `.gitignore` porque el estado es personal y local: no
// ensucia el árbol de trabajo del usuario ni añade un cambio que haya que
// commitear en proyectos ajenos. El patrón excluye solo los dos ficheros y no el
// directorio `.axiom/`, que ya tiene otros usos que sí pueden versionarse
// (`.axiom/inbox/skills/`, la caché y el buzón de autoskills). En un worktree
// enlazado el fichero es el del git common dir, el que git lee en todos ellos.
//
// Es idempotente y trabaja solo sobre ficheros, sin lanzar procesos.
func EnsureProjectStateIgnored(root string) error {
	excludePath, prefix, ok, err := projectExcludeTarget(root)
	if err != nil || !ok {
		return err
	}

	return ensureExcludeEntries(excludePath, excludeHeader, projectStateExcludeEntries(prefix), func(covered map[string]bool) bool {
		return coversWholeAxiomDir(covered, prefix)
	})
}

// contextExcludeHeader encabeza las líneas que Axiom añade para el contexto importado de work items.
const contextExcludeHeader = "# Axiom: contexto importado de work items (no versionar)"

// EnsureChangeContextIgnored excluye de git el contexto importado de un work item (D-16) escribiendo en
// el `info/exclude` del common dir del repositorio que contiene workspaceRoot, el que leen todos los
// worktrees. Las entradas llevan el prefijo del workspace dentro de la raíz git y cubren `context/` y
// los temporales de copia de un cambio SDD (activo y archivado) y `odd/context/` (con sus temporales).
// Es idempotente, conserva las líneas ajenas y trabaja solo sobre ficheros. No hace nada si
// workspaceRoot no está en un repositorio git.
func EnsureChangeContextIgnored(workspaceRoot string) error {
	excludePath, prefix, ok, err := projectExcludeTarget(workspaceRoot)
	if err != nil || !ok {
		return err
	}
	return ensureExcludeEntries(excludePath, contextExcludeHeader, changeContextExcludeEntries(prefix), nil)
}

// gatesLockExcludeHeader encabeza la línea que Axiom añade para el cerrojo de compuertas.
const gatesLockExcludeHeader = "# Axiom: cerrojo de compuertas de los cambios (no versionar)"

// EnsureGatesLockIgnored excluye de git el cerrojo de `gates.yaml` (`.gates.lock`) de cualquier cambio,
// activo o archivado, escribiendo un patrón sin anclar en el `info/exclude` del common dir del
// repositorio que contiene changeRoot. Es idempotente, conserva las líneas ajenas y trabaja solo sobre
// ficheros. No hace nada si changeRoot no está en un repositorio git.
func EnsureGatesLockIgnored(changeRoot, lockName string) error {
	excludePath, _, ok, err := projectExcludeTarget(changeRoot)
	if err != nil || !ok {
		return err
	}
	return ensureExcludeEntries(excludePath, gatesLockExcludeHeader, []string{lockName}, nil)
}

// changeContextExcludeEntries son las cuatro entradas del contexto importado, ancladas con prefix.
func changeContextExcludeEntries(prefix string) []string {
	return []string{
		prefix + "openspec/changes/*/context/",
		prefix + "openspec/changes/*/.context-tmp/",
		prefix + "openspec/changes/archive/*/context/",
		prefix + "odd/context/",
	}
}

// ensureExcludeEntries añade a excludePath, de forma idempotente y atómica, las entradas que falten bajo
// header y conserva las líneas ajenas. satisfied, si no es nil, da por cubierto todo el conjunto (una
// exclusión previa más amplia).
func ensureExcludeEntries(excludePath, header string, entries []string, satisfied func(covered map[string]bool) bool) error {
	existingBytes, err := os.ReadFile(excludePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("leer %s: %w", excludePath, err)
	}
	existing := string(existingBytes)
	covered := excludeCoveredLines(existing)

	var missing []string
	for _, entry := range entries {
		if !covered[entry] {
			missing = append(missing, entry)
		}
	}
	if len(missing) == 0 || (satisfied != nil && satisfied(covered)) {
		return nil
	}

	var out strings.Builder
	out.WriteString(existing)
	if existing != "" && !strings.HasSuffix(existing, "\n") {
		out.WriteString("\n")
	}
	if !strings.Contains(existing, header) {
		out.WriteString(header + "\n")
	}
	for _, entry := range missing {
		out.WriteString(entry + "\n")
	}
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return fmt.Errorf("crear %s: %w", filepath.Dir(excludePath), err)
	}
	if _, err := filemerge.WriteFileAtomic(excludePath, []byte(out.String()), 0o644); err != nil {
		return fmt.Errorf("escribir %s: %w", excludePath, err)
	}
	return nil
}

// projectExcludeTarget localiza el `info/exclude` del repositorio al que pertenece
// root y el prefijo (relativo a la raíz del repositorio) con que se escriben sus
// patrones. ok es false si root no está en un repositorio git.
func projectExcludeTarget(root string) (excludePath, prefix string, ok bool, err error) {
	gitRoot, found := gitcommon.GitRootFromFiles(root)
	if !found {
		return "", "", false, nil
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", "", false, fmt.Errorf("resolver la raíz del proyecto %q: %w", root, err)
	}
	rel, err := filepath.Rel(gitRoot, absRoot)
	if err != nil {
		return "", "", false, fmt.Errorf("situar %s dentro de %s: %w", absRoot, gitRoot, err)
	}
	commonDir, err := gitcommon.CommonDirFromFiles(gitRoot)
	if err != nil {
		return "", "", false, err
	}
	prefix = "/"
	if rel != "." {
		prefix += filepath.ToSlash(rel) + "/"
	}
	return filepath.Join(commonDir, "info", "exclude"), prefix, true, nil
}

// projectStateExcludeEntries son los dos patrones que Axiom añade: el estado de
// proyecto y su cerrojo.
func projectStateExcludeEntries(prefix string) []string {
	return []string{prefix + ".axiom/" + stateFile, prefix + ".axiom/" + stateFile + ".lock"}
}

// RemoveProjectIgnored deshace EnsureProjectStateIgnored, EnsureChangeContextIgnored,
// EnsureRegeneratedIgnored y EnsureGatesLockIgnored para el proyecto de root: retira de
// `.git/info/exclude` las líneas ancladas con su prefijo (las dos del estado, las cuatro del contexto
// importado y el bloque de lo que Axiom regenera en la raíz) y deja el resto del fichero como estaba. Cada cabecera se retira solo si no queda debajo ninguna línea de su grupo de otro
// proyecto del repositorio. gatesLockName (`.gates.lock`) es un patrón sin anclar, común a todo el
// repositorio: se retira, con su cabecera, solo si tampoco queda ninguna línea de estado ni de
// contexto de otro proyecto; si otro proyecto registra compuertas sin dejar ninguna, su siguiente
// `gate record` lo vuelve a escribir. No hace nada si root no está en un repositorio git, si el
// fichero no existe o si no hay nada que retirar. Devuelve las líneas de patrón que quitó (no las
// cabeceras). Es idempotente.
func RemoveProjectIgnored(root, gatesLockName string) (excludePath string, removed []string, err error) {
	excludePath, prefix, ok, err := projectExcludeTarget(root)
	if err != nil || !ok {
		return "", nil, err
	}
	existingBytes, err := os.ReadFile(excludePath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil, nil
		}
		return "", nil, fmt.Errorf("leer %s: %w", excludePath, err)
	}
	existing := string(existingBytes)
	eol := "\n"
	if strings.Contains(existing, "\r\n") {
		eol = "\r\n"
	}
	owned := map[string]bool{}
	for _, entry := range append(projectStateExcludeEntries(prefix), changeContextExcludeEntries(prefix)...) {
		owned[entry] = true
	}

	lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	// El bloque de lo que regenera Axiom en la raíz (EnsureRegeneratedIgnored) es solo de este
	// proyecto: se retira entero, con sus dos líneas de comentario.
	before, block, after, _ := cutRegeneratedBlock(lines, prefix)
	removed = append(removed, block...)
	kept := make([]string, 0, len(lines))
	for _, line := range append(append([]string{}, before...), after...) {
		trimmed := strings.TrimSpace(line)
		if owned[trimmed] {
			removed = append(removed, trimmed)
			continue
		}
		kept = append(kept, line)
	}

	// Lo que siguen usando otros proyectos del mismo repositorio se lee del propio fichero: una
	// cabecera se queda mientras quede alguna línea de su grupo.
	stateInUse, contextInUse := false, false
	for _, line := range kept {
		trimmed := strings.TrimSpace(line)
		stateInUse = stateInUse || strings.Contains(trimmed, ".axiom/"+stateFile)
		contextInUse = contextInUse || isChangeContextExcludeEntry(trimmed)
	}
	drop := map[string]bool{}
	if !stateInUse {
		drop[excludeHeader] = true
	}
	if !contextInUse {
		drop[contextExcludeHeader] = true
	}
	if !stateInUse && !contextInUse && gatesLockName != "" {
		drop[gatesLockExcludeHeader] = true
		drop[gatesLockName] = true
	}
	final := kept[:0:0]
	for _, line := range kept {
		trimmed := strings.TrimSpace(line)
		if drop[trimmed] {
			if !strings.HasPrefix(trimmed, "#") {
				removed = append(removed, trimmed)
			}
			continue
		}
		final = append(final, line)
	}
	if len(final) == len(lines) {
		return "", nil, nil
	}
	updated := strings.Join(final, eol)
	if _, err := filemerge.WriteFileAtomic(excludePath, []byte(updated), 0o644); err != nil {
		return "", nil, fmt.Errorf("escribir %s: %w", excludePath, err)
	}
	return excludePath, removed, nil
}

// isChangeContextExcludeEntry reconoce una línea del contexto importado de cualquier proyecto del
// repositorio: una de sus cuatro entradas con un prefijo anclado cualquiera.
func isChangeContextExcludeEntry(line string) bool {
	if !strings.HasPrefix(line, "/") {
		return false
	}
	for _, entry := range changeContextExcludeEntries("/") {
		if strings.HasSuffix(line, entry) {
			return true
		}
	}
	return false
}

func excludeCoveredLines(content string) map[string]bool {
	covered := make(map[string]bool)
	for _, line := range strings.Split(content, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			covered[trimmed] = true
		}
	}
	return covered
}

// coversWholeAxiomDir reconoce una exclusión previa de `.axiom/` entera para este
// proyecto, que ya cubre el estado.
func coversWholeAxiomDir(covered map[string]bool, prefix string) bool {
	return covered[prefix+".axiom/"] || covered[prefix+".axiom"] ||
		(prefix == "/" && (covered[".axiom/"] || covered[".axiom"]))
}
