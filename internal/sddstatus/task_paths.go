package sddstatus

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Rutas de código de las tareas en un multirepo (H-177, RF-CLI-16).
//
// En un multirepo cada ruta de código de `tasks.md` o `tasks.<rol>.md` empieza por el nombre de un
// repositorio declarado en axiom.yaml (`web-app/src/app.ts`): así la misma línea vale en cualquier
// máquina y en cualquier worktree. La autoridad de edición y la guarda de ramas la resuelven en ese
// repositorio. Una ruta con `..` o absoluta depende de dónde está cada carpeta en la máquina de quien
// escribe el plan: se rechaza, también con `(read-only)`, y nunca se publica.

// taskPathNotPortablePrefix es el motivo tipado de una ruta que no es portable en un multirepo.
const taskPathNotPortablePrefix = "blocked(task_path_not_portable)"

// declaredRepositories devuelve, en un multirepo, el nombre de cada repositorio declarado en
// axiom.yaml (el último segmento de su ruta, como `--branch <repo>=<rama>`) con su directorio
// absoluto, el de specs incluido. Fuera de un multirepo, o sin configuración legible, es nil.
func declaredRepositories(location workspace.Location) map[string]string {
	if topologyOf(location) != workspace.TopologyMultirepo {
		return nil
	}
	repositories := map[string]string{}
	add := func(declared string) {
		name := branch.DeclaredRepositoryName(declared)
		if name == "" {
			return
		}
		dir := filepath.FromSlash(strings.ReplaceAll(strings.TrimSpace(declared), `\`, "/"))
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(location.Master, dir)
		}
		repositories[name] = filepath.Clean(dir)
	}
	add(location.Config.Workspace.SpecsRepository)
	for _, role := range location.Config.Roles {
		for _, repository := range role.Repositories {
			add(repository.Path)
		}
	}
	return repositories
}

// repositoryNames son los nombres de los repositorios declarados, en orden.
func repositoryNames(repositories map[string]string) []string {
	names := make([]string, 0, len(repositories))
	for name := range repositories {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// repositoryPrefixRebase lleva al repositorio que nombra el primer segmento la ruta de una tarea que
// el detector resolvió contra un checkout del repositorio de specs (specsRoots): `<specs>/web-app/x`
// pasa a `<dirs[web-app]>/x`. Una ruta fuera de esos checkouts, o cuyo primer segmento no es un
// repositorio declarado, queda igual. La comparación es léxica: el detector une la base y la ruta
// de la tarea con la misma grafía con que la base llega aquí.
func repositoryPrefixRebase(specsRoots []string, dirs map[string]string) func(string) string {
	return func(path string) string {
		for _, root := range specsRoots {
			if root == "" {
				continue
			}
			rel, err := filepath.Rel(root, path)
			if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			first, rest, _ := strings.Cut(filepath.ToSlash(rel), "/")
			if dir, ok := dirs[first]; ok {
				return filepath.Join(dir, filepath.FromSlash(rest))
			}
		}
		return path
	}
}

// NonPortableTaskPaths devuelve, en orden y sin repetir, las rutas entre comillas invertidas de las
// casillas reales de un plan (fuera de bloques vallados) que no son portables en un multirepo: las
// que tienen un segmento `..` y las absolutas (letra de unidad, UNC, `~/`, o `/` con extensión; una
// `/ruta` sin extensión es una ruta HTTP). Cuenta también las marcadas `(read-only)`: lo que se
// publica en el plan no puede llevar la disposición de carpetas de una máquina. Una URL o una orden
// (con un argumento que empieza por `-` o un operador de shell) no es una ruta.
func NonPortableTaskPaths(tasksText string) []string {
	var paths []string
	seen := map[string]bool{}
	for _, box := range planCheckboxes(tasksText) {
		for _, match := range backtickedSpan.FindAllStringSubmatch(box.raw, -1) {
			token := strings.TrimSpace(match[1])
			if seen[token] || !nonPortablePath(token) {
				continue
			}
			seen[token] = true
			paths = append(paths, token)
		}
	}
	return paths
}

// nonPortablePath dice si un fragmento entre comillas invertidas es una ruta no portable.
func nonPortablePath(token string) bool {
	if token == "" || strings.Contains(token, "://") || shellCommandLike(token) {
		return false
	}
	if windowsAbsolutePrefix.MatchString(token) || strings.HasPrefix(token, "~/") || strings.HasPrefix(token, `~\`) {
		return true
	}
	if strings.HasPrefix(token, "/") && filepath.Ext(token) != "" {
		return true
	}
	for _, segment := range strings.FieldsFunc(token, func(r rune) bool { return r == '/' || r == '\\' }) {
		if segment == ".." {
			return true
		}
	}
	return false
}

// shellCommandLike dice si un fragmento con espacios es una orden: un argumento que empieza por `-`
// o un operador de shell. Es la misma regla con que spacedTokenIsPath descarta las órdenes.
func shellCommandLike(token string) bool {
	if !strings.ContainsAny(token, " \t") {
		return false
	}
	for _, word := range strings.Fields(token) {
		if strings.HasPrefix(word, "-") {
			return true
		}
	}
	for _, marker := range shellOperatorMarkers {
		if strings.Contains(token, marker) {
			return true
		}
	}
	return false
}

// taskPathNotPortableReason es el motivo `blocked(task_path_not_portable)`: nombra los ficheros del
// plan, las rutas tal como están escritas y los repositorios declarados con los que se reescriben.
func taskPathNotPortableReason(paths, files, repositories []string) string {
	quoted := make([]string, 0, len(paths))
	for _, path := range paths {
		quoted = append(quoted, "`"+path+"`")
	}
	example := "<repositorio>/src/..."
	if len(repositories) != 0 {
		example = repositories[0] + "/src/..."
	}
	return fmt.Sprintf(
		"%s: %s nombra rutas que no son portables en un multirepo: %s; reescribe cada ruta de código empezando por el nombre del repositorio declarado en axiom.yaml (%s), por ejemplo `%s`, sin `..` ni rutas absolutas, también en las marcadas (read-only)",
		taskPathNotPortablePrefix, fileList(files), strings.Join(quoted, ", "), quotedNames(repositories), example,
	)
}

// quotedNames presenta los nombres de los repositorios para un motivo.
func quotedNames(names []string) string {
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, pathquote.Quote(name))
	}
	return strings.Join(quoted, ", ")
}
