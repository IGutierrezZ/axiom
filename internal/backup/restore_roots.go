package backup

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/opencode"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/trae"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/vscode"
	"github.com/IGutierrezZ/axiom/v4/internal/copilotconfig"
)

// ProjectRootFor devuelve la raíz del proyecto que debe registrar el manifiesto de
// un respaldo: workspaceDir cuando es absoluta, distinta de home y algún destino
// cae estrictamente dentro; "" en otro caso.
//
// La registran los respaldos de install, sync, uninstall y el manual del panel,
// porque la restauración no siempre corre en el proyecto (el panel, por ejemplo) y
// sin ella rechazaría el manifiesto entero cuando el proyecto no cuelga de home.
func ProjectRootFor(homeDir, workspaceDir string, targets []string) string {
	if !filepath.IsAbs(workspaceDir) {
		return ""
	}
	workspace := filepath.Clean(workspaceDir)
	if samePath(workspace, filepath.Clean(homeDir)) {
		return ""
	}
	if !anyStrictlyWithin(targets, workspace) {
		return ""
	}
	return workspace
}

// projectRestoreRoot devuelve la raíz del proyecto que admite una restauración con
// las raíces por defecto: la que registró el manifiesto o, en un manifiesto
// anterior a ese campo, el directorio de trabajo de este proceso.
//
// El manifiesto es un fichero editable, así que su valor se valida antes de
// admitirlo: absoluto, no es una raíz de volumen, no es home ni lo contiene (léxica
// ni canónicamente, para no abrir otros perfiles), existe como directorio y alguna
// entrada cae estrictamente dentro. Si no supera la validación no se admite y no se
// recurre al directorio de trabajo: la restauración falla cerrada. El directorio de
// trabajo de un manifiesto antiguo pasa la misma validación.
func projectRestoreRoot(homeDir string, manifest Manifest) (string, bool) {
	candidate := manifest.ProjectRoot
	if candidate == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", false
		}
		candidate = wd
	}
	if !filepath.IsAbs(candidate) {
		return "", false
	}
	root := filepath.Clean(candidate)
	home := filepath.Clean(homeDir)
	switch {
	case filepath.Dir(root) == root:
		return "", false
	case sameOrWithin(home, root) || sameOrWithin(canonicalPath(home), canonicalPath(root)):
		return "", false
	case !anyStrictlyWithin(manifest.OriginalPaths(), root):
		return "", false
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return "", false
	}
	return root, true
}

// OriginalPaths devuelve la ruta original de cada entrada del manifiesto: los
// destinos que eligen las raíces de WithConfigRoots y la raíz del proyecto.
func (m Manifest) OriginalPaths() []string {
	paths := make([]string, 0, len(m.Entries))
	for _, entry := range m.Entries {
		paths = append(paths, entry.OriginalPath)
	}
	return paths
}

// coveredByRoots dice si una raíz admitida ya cubre dir, léxica o canónicamente
// (enlaces simbólicos, nombres cortos 8.3). Un directorio escrito dentro de home
// pero enlazado fuera no se añade: debe seguir rechazándolo la comprobación de
// ancestros enlazados de isPathUnderRoot.
func coveredByRoots(dir string, roots []string) bool {
	canonicalDir := canonicalPath(dir)
	return slices.ContainsFunc(roots, func(root string) bool {
		return sameOrWithin(dir, filepath.Clean(root)) || sameOrWithin(canonicalDir, canonicalPath(root))
	})
}

// anyStrictlyWithin dice si alguna ruta absoluta de paths cae estrictamente dentro
// de dir, léxica o canónicamente.
func anyStrictlyWithin(paths []string, dir string) bool {
	canonicalDir := canonicalPath(dir)
	return slices.ContainsFunc(paths, func(path string) bool {
		if !filepath.IsAbs(path) {
			return false
		}
		clean := filepath.Clean(path)
		return strictlyWithin(clean, dir) || strictlyWithin(canonicalPath(clean), canonicalDir)
	})
}

// canonicalPath resuelve los enlaces simbólicos y, en Windows, los nombres cortos
// 8.3 del ancestro existente más profundo de path y le une el resto, de modo que
// una ruta que aún no existe se compara con su ubicación real.
func canonicalPath(path string) string {
	clean := filepath.Clean(path)
	existing := clean
	for {
		if _, err := os.Lstat(existing); err == nil {
			break
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return clean
		}
		existing = parent
	}
	resolved, err := filepath.EvalSymlinks(existing)
	if err != nil {
		return clean
	}
	rest, err := filepath.Rel(existing, clean)
	if err != nil {
		return clean
	}
	return filepath.Join(resolved, rest)
}

// samePath dice si a y b son la misma ruta. filepath.Rel no distingue mayúsculas
// en Windows, a diferencia de ==.
func samePath(a, b string) bool {
	rel, err := filepath.Rel(b, a)
	return err == nil && rel == "."
}

// sameOrWithin dice si path es dir o cae dentro.
func sameOrWithin(path, dir string) bool {
	return samePath(path, dir) || strictlyWithin(path, dir)
}

// strictlyWithin dice si path cae estrictamente dentro de dir, comparando las dos
// rutas con la misma grafía (las dos tal cual o las dos canónicas).
func strictlyWithin(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// ConfigRootsGOOS selecciona el sistema para el que WithConfigRoots resuelve las
// carpetas de configuración de producto. Variable de paquete para las pruebas, que
// cubren cada sistema desde cualquier anfitrión.
var ConfigRootsGOOS = runtime.GOOS

// WithConfigRoots devuelve roots ampliado con cada carpeta de configuración de
// producto en la que cae estrictamente algún destino y que ninguna raíz admitida
// cubre ya.
//
// El entorno puede sacar esas carpetas de home: la redirección de %APPDATA% en
// Windows, XDG_CONFIG_HOME en Linux. Sin ellas la restauración rechazaba el
// manifiesto entero. Solo son candidatas las carpetas exactas de producto, nunca
// %APPDATA% ni XDG_CONFIG_HOME enteros, que guardan datos de otras aplicaciones.
// Cada una sale del resolutor que construye los destinos, con el entorno de este
// proceso y nunca del manifiesto; los destinos solo eligen cuáles aplican, así que
// un manifiesto manipulado no amplía las raíces.
//
// Una candidata que una raíz admitida ya cubre, léxica o canónicamente, no se
// añade (véase coveredByRoots), y fuera de los casos anteriores todas caen en home,
// así que las raíces quedan exactamente como las dio quien llama. La raíz añadida
// conserva la grafía del resolutor. La restauración por defecto y el rollback de
// install y sync derivan sus raíces con esta función.
func WithConfigRoots(roots []string, homeDir string, targets []string) []string {
	for _, configRoot := range productConfigDirs(homeDir) {
		if !filepath.IsAbs(configRoot) || coveredByRoots(configRoot, roots) {
			continue
		}
		if anyStrictlyWithin(targets, configRoot) {
			roots = append(roots, configRoot)
		}
	}
	return roots
}

// productConfigDirs devuelve las carpetas de configuración de producto que el
// entorno puede sacar de home, cada una del resolutor con el que escribe su
// adaptador: las carpetas User de VS Code y Trae (%APPDATA% en Windows,
// XDG_CONFIG_HOME en Linux), la de Copilot (COPILOT_HOME, donde escriben Copilot
// CLI y el mcp-config.json de VS Code) y la global de OpenCode (XDG_CONFIG_HOME).
// Los resolutores solo respetan el entorno para el home real del usuario; con
// cualquier otro home caen dentro de él y WithConfigRoots las descarta.
func productConfigDirs(homeDir string) []string {
	dirs := []string{
		vscode.UserDir(homeDir, ConfigRootsGOOS),
		trae.UserDir(homeDir, ConfigRootsGOOS),
		copilotconfig.Root(homeDir),
		opencode.ConfigPath(homeDir),
	}
	for i, dir := range dirs {
		dirs[i] = filepath.Clean(dir)
	}
	return dirs
}
