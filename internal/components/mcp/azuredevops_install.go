package mcp

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// El servidor MCP de Azure DevOps no se lanza con `npx`, que resolvería las
// dependencias transitivas por rangos y sin lockfile y ejecutaría sus scripts de
// instalación. Axiom lo instala una vez, en `axiom sync`, en
// <AxiomDir>/mcp/azure-devops/<versión>/ con el package-lock.json incrustado en el
// binario y `npm ci --ignore-scripts --omit=optional`, y el agente lo lanza con
// `node <punto de entrada>`.
//
// Por qué --omit=optional: los únicos paquetes del árbol con scripts de
// instalación son `keytar` y `@azure/msal-node-extensions`, la rama opcional del
// *broker* nativo de autenticación. Sin scripts, keytar no tiene su binario y el
// broker no se puede cargar; el servidor lo importa dentro de un try/catch y sigue
// con el inicio de sesión interactivo de Entra en el navegador. Omitir esa rama
// deja el árbol sin un solo script de instalación ni código nativo.
//
// Subir de versión: cambiar la versión en azuredevops/package.json, regenerar el
// lockfile en ese directorio con `npm install --package-lock-only --ignore-scripts`,
// comprobar con las pruebas de este paquete que ningún paquete obligatorio declara
// scripts de instalación, y publicar una versión de Axiom. Renovate (gestor npm)
// propone las dos cosas en la misma PR.

//go:embed azuredevops/package.json azuredevops/package-lock.json
var azureDevOpsInstallFS embed.FS

const (
	// azureDevOpsPackage es el paquete npm del servidor oficial.
	azureDevOpsPackage = "@azure-devops/mcp"
	// azureDevOpsBin es el ejecutable que declara el paquete; su ruta es el punto
	// de entrada que lanza el agente.
	azureDevOpsBin = "mcp-server-azuredevops"
	// azureDevOpsEntryRel es esa ruta dentro del paquete.
	azureDevOpsEntryRel = "dist/index.js"
)

// azureDevOpsNPMCIArgs instala exactamente el árbol del lockfile (npm ci falla si
// package.json y el lockfile no casan o si una integridad no coincide), sin scripts
// de instalación y sin la rama opcional.
var azureDevOpsNPMCIArgs = []string{"ci", "--ignore-scripts", "--omit=optional", "--no-audit", "--no-fund"}

// runAzureDevOpsNPM ejecuta npm con args en dir. Es una costura para las pruebas.
var runAzureDevOpsNPM = func(dir string, args []string) error {
	cmd := exec.Command("npm", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "npm_config_ignore_scripts=true")
	output, err := cmd.CombinedOutput()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("no se encuentra npm: el servidor MCP de Azure DevOps necesita Node.js 20 o superior con npm")
	}
	if err != nil {
		return fmt.Errorf("npm %s: %w\n%s", strings.Join(args, " "), err, lastLines(string(output), 20))
	}
	return nil
}

func lastLines(text string, n int) string {
	lines := strings.Split(strings.TrimRight(text, "\r\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// azureDevOpsLockPackage es una entrada de `packages` del lockfile.
type azureDevOpsLockPackage struct {
	Version          string            `json:"version"`
	Resolved         string            `json:"resolved"`
	Integrity        string            `json:"integrity"`
	HasInstallScript bool              `json:"hasInstallScript"`
	Optional         bool              `json:"optional"`
	Dev              bool              `json:"dev"`
	Link             bool              `json:"link"`
	Dependencies     map[string]string `json:"dependencies"`
}

type azureDevOpsLockfile struct {
	LockfileVersion int                               `json:"lockfileVersion"`
	Packages        map[string]azureDevOpsLockPackage `json:"packages"`
}

// azureDevOpsPinned es el resultado de leer los ficheros incrustados.
type azureDevOpsPinned struct {
	packageJSON []byte
	lockfile    []byte
	lock        azureDevOpsLockfile
	version     string
}

var exactVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

var loadAzureDevOpsPinned = sync.OnceValues(func() (azureDevOpsPinned, error) {
	packageJSON, err := azureDevOpsInstallFS.ReadFile("azuredevops/package.json")
	if err != nil {
		return azureDevOpsPinned{}, err
	}
	lockfile, err := azureDevOpsInstallFS.ReadFile("azuredevops/package-lock.json")
	if err != nil {
		return azureDevOpsPinned{}, err
	}
	return parseAzureDevOpsPinned(packageJSON, lockfile)
})

// parseAzureDevOpsPinned valida que package.json fije una versión exacta del
// servidor y que el lockfile la resuelva.
func parseAzureDevOpsPinned(packageJSON, lockfile []byte) (azureDevOpsPinned, error) {
	var manifest struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(packageJSON, &manifest); err != nil {
		return azureDevOpsPinned{}, fmt.Errorf("package.json incrustado de %s: %w", azureDevOpsPackage, err)
	}
	version := manifest.Dependencies[azureDevOpsPackage]
	if !exactVersion.MatchString(version) || len(manifest.Dependencies) != 1 {
		return azureDevOpsPinned{}, fmt.Errorf("el package.json incrustado debe fijar solo %s con una versión exacta; tiene %v", azureDevOpsPackage, manifest.Dependencies)
	}
	var lock azureDevOpsLockfile
	if err := json.Unmarshal(lockfile, &lock); err != nil {
		return azureDevOpsPinned{}, fmt.Errorf("package-lock.json incrustado de %s: %w", azureDevOpsPackage, err)
	}
	root, ok := lock.Packages[""]
	if lock.LockfileVersion < 2 || !ok || root.Dependencies[azureDevOpsPackage] != version {
		return azureDevOpsPinned{}, fmt.Errorf("el package-lock.json incrustado no corresponde al package.json (%s@%s)", azureDevOpsPackage, version)
	}
	if lock.Packages["node_modules/"+azureDevOpsPackage].Version != version {
		return azureDevOpsPinned{}, fmt.Errorf("el package-lock.json incrustado no resuelve %s@%s", azureDevOpsPackage, version)
	}
	return azureDevOpsPinned{packageJSON: packageJSON, lockfile: lockfile, lock: lock, version: version}, nil
}

// AzureDevOpsMCPInstall es una instalación verificada del servidor.
type AzureDevOpsMCPInstall struct {
	// Dir es el directorio de la instalación.
	Dir string
	// EntryPoint es el fichero que el agente lanza con `node`.
	EntryPoint string
	// Changed indica si esta llamada instaló o reinstaló el servidor.
	Changed bool
}

func azureDevOpsEntryPoint(dir string) string {
	return filepath.Join(dir, "node_modules", filepath.FromSlash(azureDevOpsPackage), filepath.FromSlash(azureDevOpsEntryRel))
}

// EnsureAzureDevOpsMCP deja instalado el servidor MCP de Azure DevOps con la
// versión y el árbol fijados por el lockfile incrustado. Reutiliza una instalación
// que coincide con él; si no la hay, instala en un directorio temporal, la verifica
// y solo entonces la pone en su sitio. Falla cerrada: cualquier diferencia con el
// lockfile incrustado es un error y no deja instalación que registrar.
func EnsureAzureDevOpsMCP(homeDir string) (AzureDevOpsMCPInstall, error) {
	pinned, err := loadAzureDevOpsPinned()
	if err != nil {
		return AzureDevOpsMCPInstall{}, err
	}
	dir := filepath.Join(system.AxiomDir(homeDir), "mcp", "azure-devops", pinned.version)
	install := AzureDevOpsMCPInstall{Dir: dir, EntryPoint: azureDevOpsEntryPoint(dir)}
	if verifyAzureDevOpsInstall(dir, pinned) == nil {
		return install, nil
	}

	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return AzureDevOpsMCPInstall{}, fmt.Errorf("crear %s: %w", parent, err)
	}
	staging, err := os.MkdirTemp(parent, pinned.version+".tmp-")
	if err != nil {
		return AzureDevOpsMCPInstall{}, fmt.Errorf("crear el directorio de instalación de %s: %w", azureDevOpsPackage, err)
	}
	defer os.RemoveAll(staging)
	for name, content := range map[string][]byte{"package.json": pinned.packageJSON, "package-lock.json": pinned.lockfile} {
		if err := os.WriteFile(filepath.Join(staging, name), content, 0o644); err != nil {
			return AzureDevOpsMCPInstall{}, fmt.Errorf("escribir %s: %w", name, err)
		}
	}
	if err := runAzureDevOpsNPM(staging, azureDevOpsNPMCIArgs); err != nil {
		return AzureDevOpsMCPInstall{}, fmt.Errorf("instalar %s@%s: %w", azureDevOpsPackage, pinned.version, err)
	}
	if err := verifyAzureDevOpsInstall(staging, pinned); err != nil {
		return AzureDevOpsMCPInstall{}, fmt.Errorf("la instalación de %s@%s no coincide con el lockfile de Axiom: %w; no se registra el servidor", azureDevOpsPackage, pinned.version, err)
	}
	if err := os.RemoveAll(dir); err != nil {
		return AzureDevOpsMCPInstall{}, fmt.Errorf("retirar la instalación anterior %s: %w", dir, err)
	}
	if err := os.Rename(staging, dir); err != nil {
		// Otro proceso pudo terminar antes la misma instalación.
		if verifyAzureDevOpsInstall(dir, pinned) == nil {
			return install, nil
		}
		return AzureDevOpsMCPInstall{}, fmt.Errorf("mover la instalación de %s a %s: %w", azureDevOpsPackage, dir, err)
	}
	install.Changed = true
	return install, nil
}

// verifyAzureDevOpsInstall comprueba que dir tenga el package.json y el lockfile
// incrustados byte a byte, que cada paquete obligatorio del lockfile esté instalado
// con su versión y que el ejecutable del servidor sea el punto de entrada esperado.
func verifyAzureDevOpsInstall(dir string, pinned azureDevOpsPinned) error {
	for name, want := range map[string][]byte{"package.json": pinned.packageJSON, "package-lock.json": pinned.lockfile} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("%s difiere del incrustado", name)
		}
	}
	for key, pkg := range pinned.lock.Packages {
		if key == "" || pkg.Optional || pkg.Dev || pkg.Link {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(key), "package.json"))
		if err != nil {
			return fmt.Errorf("falta %s: %w", key, err)
		}
		var installed struct {
			Version string          `json:"version"`
			Bin     json.RawMessage `json:"bin"`
		}
		if err := json.Unmarshal(raw, &installed); err != nil {
			return fmt.Errorf("%s/package.json: %w", key, err)
		}
		if installed.Version != pkg.Version {
			return fmt.Errorf("%s tiene la versión %q; el lockfile fija %q", key, installed.Version, pkg.Version)
		}
		if key == "node_modules/"+azureDevOpsPackage {
			var bins map[string]string
			if err := json.Unmarshal(installed.Bin, &bins); err != nil || path.Clean(bins[azureDevOpsBin]) != azureDevOpsEntryRel {
				return fmt.Errorf("%s no declara %s en %s", azureDevOpsPackage, azureDevOpsBin, azureDevOpsEntryRel)
			}
		}
	}
	if info, err := os.Stat(azureDevOpsEntryPoint(dir)); err != nil || info.IsDir() {
		return fmt.Errorf("falta el punto de entrada %s", azureDevOpsEntryPoint(dir))
	}
	return nil
}
