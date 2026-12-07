package opencode

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/capabilitymanifest"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/sharedskills"
	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/installcmd"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	config "github.com/IGutierrezZ/axiom/v4/internal/opencode"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

var LookPathOverride = exec.LookPath

type statResult struct {
	isDir bool
	err   error
}

type Adapter struct {
	lookPath func(string) (string, error)
	statPath func(string) statResult
	resolver installcmd.Resolver

	// workspaceRoot, cuando no está vacío, es la raíz del proyecto a la que se
	// ha ligado el adaptador (WithWorkspace).
	workspaceRoot string
}

func NewAdapter() *Adapter {
	return &Adapter{
		lookPath: LookPathOverride,
		statPath: defaultStat,
		resolver: installcmd.NewResolver(),
	}
}

// --- Identity ---

func (a *Adapter) Agent() model.AgentID {
	return model.AgentOpenCode
}

func (a *Adapter) Tier() model.SupportTier {
	return model.TierFull
}

// --- Detection ---

func (a *Adapter) Detect(_ context.Context, homeDir string) (bool, string, string, bool, error) {
	configPath := a.configDir(homeDir)

	binaryPath, err := a.lookPath("opencode")
	installed := err == nil

	stat := a.statPath(configPath)
	if stat.err != nil {
		if os.IsNotExist(stat.err) {
			return installed, binaryPath, configPath, false, nil
		}
		return false, "", "", false, stat.err
	}

	return installed, binaryPath, configPath, stat.isDir, nil
}

// --- Installation ---

func (a *Adapter) CapabilityManifest() capabilitymanifest.AgentCapabilityManifest {
	return capabilitymanifest.MustForAgent(model.AgentOpenCode)
}

func (a *Adapter) InstallCommand(profile system.PlatformProfile) ([][]string, error) {
	resolver := a.resolver
	if resolver == nil {
		resolver = installcmd.NewResolver()
	}

	return resolver.ResolveAgentInstall(profile, a.Agent())
}

// --- Config paths ---

func (a *Adapter) GlobalConfigDir(homeDir string) string {
	return a.configDir(homeDir)
}

func (a *Adapter) SystemPromptDir(homeDir string) string {
	return a.configDir(homeDir)
}

// SystemPromptFile es AGENTS.md en la carpeta global. En el proyecto es el
// fichero propio de Axiom (.opencode/axiom.md), que se registra en la lista
// instructions de opencode.json: el AGENTS.md de la raíz es del equipo.
func (a *Adapter) SystemPromptFile(homeDir string) string {
	if a.inWorkspace(homeDir) {
		return filepath.Join(a.configDir(homeDir), projectInstructionsFileName)
	}
	return filepath.Join(ConfigPath(homeDir), "AGENTS.md")
}

// SkillsDir es la carpeta de skills de la carpeta global y, en el proyecto, la
// compartida .agents/skills: OpenCode la lee, junto a .opencode/skills y
// .claude/skills, y una sola copia evita las skills duplicadas.
func (a *Adapter) SkillsDir(homeDir string) string {
	if a.inWorkspace(homeDir) {
		return sharedskills.Dir(homeDir)
	}
	return filepath.Join(a.configDir(homeDir), "skills")
}

// SettingsPath prefiere opencode.jsonc si ya existe como fichero regular y, en
// otro caso, opencode.json. En el proyecto el fichero está en la raíz, no dentro
// de .opencode.
func (a *Adapter) SettingsPath(homeDir string) string {
	configDir := a.settingsDir(homeDir)
	jsoncPath := filepath.Join(configDir, "opencode.jsonc")
	if regularFileExists(jsoncPath) {
		return jsoncPath
	}
	return filepath.Join(configDir, "opencode.json")
}

func regularFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// --- Config strategies ---

func (a *Adapter) SystemPromptStrategy() model.SystemPromptStrategy {
	return model.StrategyFileReplace
}

func (a *Adapter) MCPStrategy() model.MCPStrategy {
	return model.StrategyMergeIntoSettings
}

// --- MCP ---

func (a *Adapter) MCPConfigPath(homeDir string, serverName string) string {
	// OpenCode merges into opencode.json, but this provides the path
	// for components that use the separate-file strategy fallback.
	return a.SettingsPath(homeDir)
}

// EffectiveCodeGraphWiring validates OpenCode's effective MCP entry while
// keeping OpenCode's JSON/JSONC schema behind the adapter boundary.
func (a *Adapter) EffectiveCodeGraphWiring(homeDir string) (string, bool) {
	file, entry, native := a.codeGraphEntry(homeDir)
	if entry == nil {
		return "", false
	}
	if native {
		if disabled, exists := entry["disabled"]; exists && disabled != false {
			return "", false
		}
		// V2 does not interpret legacy enabled inside a native server.
		entry = map[string]any{"type": entry["type"], "command": entry["command"]}
	}
	if isEffectiveCodeGraphEntry(entry) {
		return file, true
	}
	return "", false
}

// PinnedCodeGraphPath informa de la entrada autoritativa de CodeGraph, nativa o
// heredada, cuya orden fija un proyecto con --path, --path= o -p. Un servidor
// fijado ignora el rootUri del cliente, así que no es cableado gestionado: es
// configuración del usuario, que install y sync dejan como está. Los
// interruptores de activación no cambian de quién es, así que no se consultan.
func (a *Adapter) PinnedCodeGraphPath(homeDir string) (string, bool) {
	file, entry, _ := a.codeGraphEntry(homeDir)
	if entry == nil || entry["type"] != "local" {
		return "", false
	}
	if valid, pinned := parseCodeGraphCommand(entry["command"]); valid && pinned {
		return file, true
	}
	return "", false
}

// NativeCodeGraphWiringError explica por qué una entrada nativa
// (mcp.servers.codegraph) no es efectiva: el instalador de CodeGraph escribe la
// forma heredada y no puede repararla, así que lanzarlo solo haría fallar la
// poscondición. Devuelve nil sin entrada nativa autoritativa y con una entrada
// fijada a un proyecto, que es configuración del usuario.
func (a *Adapter) NativeCodeGraphWiringError(homeDir string) error {
	file, entry, native := a.codeGraphEntry(homeDir)
	if entry == nil || !native {
		return nil
	}
	if valid, pinned := parseCodeGraphCommand(entry["command"]); entry["type"] == "local" && valid && pinned {
		return nil
	}
	reason := ""
	if disabled, exists := entry["disabled"]; exists && disabled != false {
		reason = "disabled must be false (or absent); enable or remove this entry to complete sync"
	} else if entry["type"] != "local" {
		reason = "type must be local"
	} else if !isCodeGraphCommand(entry["command"]) {
		reason = "command must be a string array with only supported arguments"
	}
	if reason == "" {
		return nil
	}
	return fmt.Errorf("edit %s at mcp.servers.codegraph: %s; expected type local and command [codegraph serve --mcp], optionally with --no-watch or --no-telemetry, using a bare codegraph or an absolute executable path; the CodeGraph installer cannot repair this native entry", file, reason)
}

// codeGraphEntry devuelve la entrada autoritativa de CodeGraph: manda el primer
// fichero de configuración que tenga una, y el de menor prioridad no se
// consulta después aunque esa entrada esté deshabilitada o mal formada.
func (a *Adapter) codeGraphEntry(homeDir string) (string, map[string]any, bool) {
	for _, file := range a.codeGraphSettingsPaths(homeDir) {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		root, err := filemerge.UnmarshalJSONObject(data)
		if err != nil {
			continue
		}
		if entry, native := config.MCPEntry(root, "codegraph"); entry != nil {
			return file, entry, native
		}
	}
	return "", nil, false
}

// codeGraphSettingsPaths ordena por prioridad los dos ficheros que OpenCode
// carga: opencode.jsonc primero cuando existe (SettingsPath ya lo prefiere) y
// opencode.json después.
func (a *Adapter) codeGraphSettingsPaths(homeDir string) []string {
	settingsPath := a.SettingsPath(homeDir)
	if base, ok := strings.CutSuffix(settingsPath, ".jsonc"); ok {
		return []string{settingsPath, base + ".json"}
	}
	return []string{settingsPath, strings.TrimSuffix(settingsPath, ".json") + ".jsonc"}
}

func isEffectiveCodeGraphEntry(value any) bool {
	entry, ok := value.(map[string]any)
	if !ok || entry["type"] != "local" {
		return false
	}
	if enabled, exists := entry["enabled"]; exists && enabled != true {
		return false
	}
	return isCodeGraphCommand(entry["command"])
}

// isCodeGraphCommand acepta la orden de servidor MCP de CodeGraph que sirve el
// proyecto del cliente: una orden válida que no fija proyecto.
func isCodeGraphCommand(value any) bool {
	valid, pinned := parseCodeGraphCommand(value)
	return valid && !pinned
}

// parseCodeGraphCommand valida una orden `codegraph serve --mcp` y dice si fija
// un proyecto con un valor no vacío de --path, --path= o -p. Admite las
// opciones de `codegraph serve` que no cambian el proyecto servido (--no-watch
// y --no-telemetry, según `codegraph serve --help` de la versión fijada) y
// rechaza cualquier otro argumento.
func parseCodeGraphCommand(value any) (valid, pinned bool) {
	values, ok := value.([]any)
	if !ok || len(values) < 3 {
		return false, false
	}
	args := make([]string, len(values))
	for i, item := range values {
		if args[i], ok = item.(string); !ok {
			return false, false
		}
	}
	if !isCodeGraphExecutable(args[0]) || args[1] != "serve" {
		return false, false
	}
	mcp := false
	for i := 2; i < len(args); i++ {
		switch arg := args[i]; {
		case arg == "--mcp":
			mcp = true
		case arg == "--no-watch", arg == "--no-telemetry":
		case arg == "--path", arg == "-p":
			i++
			if i >= len(args) || args[i] == "" || strings.HasPrefix(args[i], "-") {
				return false, false
			}
			pinned = true
		case strings.HasPrefix(arg, "--path=") && arg != "--path=":
			pinned = true
		default:
			return false, false
		}
	}
	if !mcp {
		return false, false
	}
	return true, pinned
}

// isCodeGraphExecutable acepta el nombre desnudo codegraph o una ruta absoluta
// cuyo nombre base sea codegraph, codegraph.exe o codegraph.cmd (la shim de npm
// en Windows). Las rutas de Windows se reconocen también al inspeccionar la
// configuración desde POSIX, y al revés.
func isCodeGraphExecutable(executable string) bool {
	if executable == "codegraph" {
		return true
	}
	slashed := strings.ReplaceAll(executable, `\`, "/")
	// "/..." cubre las rutas POSIX y las UNC (//servidor/recurso).
	absolute := strings.HasPrefix(slashed, "/") ||
		len(slashed) > 3 && slashed[1] == ':' && slashed[2] == '/' && isASCIILetter(slashed[0])
	if !absolute {
		return false
	}
	switch strings.ToLower(path.Base(slashed)) {
	case "codegraph", "codegraph.exe", "codegraph.cmd":
		return true
	}
	return false
}

func isASCIILetter(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

// --- Optional capabilities ---

func (a *Adapter) SupportsOutputStyles() bool {
	return a.CapabilityManifest().Features.OutputStyles
}

func (a *Adapter) OutputStyleDir(_ string) string {
	return ""
}

func (a *Adapter) SupportsSlashCommands() bool {
	return a.CapabilityManifest().Features.SlashCommands
}

func (a *Adapter) CommandsDir(homeDir string) string {
	return filepath.Join(a.configDir(homeDir), "commands")
}

func (a *Adapter) SupportsSubAgents() bool {
	return a.CapabilityManifest().Features.FileSubAgents
}

func (a *Adapter) SubAgentsDir(_ string) string {
	return ""
}

func (a *Adapter) EmbeddedSubAgentsDir() string {
	return ""
}

func (a *Adapter) SupportsSkills() bool {
	return a.CapabilityManifest().Features.Skills
}

func (a *Adapter) SupportsSystemPrompt() bool {
	return a.CapabilityManifest().Features.SystemPrompt
}

func (a *Adapter) SupportsMCP() bool {
	return a.CapabilityManifest().Features.MCP
}

func defaultStat(path string) statResult {
	info, err := os.Stat(path)
	if err != nil {
		return statResult{err: err}
	}

	return statResult{isDir: info.IsDir()}
}
