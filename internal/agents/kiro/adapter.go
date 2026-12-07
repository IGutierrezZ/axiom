// Package kiro es el adaptador de Kiro. Un solo agente cubre Kiro IDE (1.0+) y
// Kiro CLI (V3+): los dos leen la misma configuración, con los mismos formatos,
// en ~/.kiro y en <proyecto>/.kiro (https://kiro.dev/docs/).
//
//	steering/       instrucciones persistentes (Axiom escribe steering/axiom.md)
//	skills/         skills, una carpeta por skill con su SKILL.md
//	agents/         agentes personalizados (.md con front matter), uno por fase SDD
//	settings/       mcp.json, con la clave mcpServers
//
// En ámbito workspace las mismas rutas cuelgan de la raíz del proyecto: Axiom
// llama a estos métodos con esa raíz y no toca ~/.kiro.
package kiro

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/capabilitymanifest"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// binaryNames son los ejecutables que delatan una instalación de Kiro, por orden:
// el de Kiro CLI y el lanzador de terminal de Kiro IDE.
var binaryNames = []string{"kiro-cli", "kiro"}

type statResult struct {
	isDir bool
	err   error
}

type Adapter struct {
	lookPath func(string) (string, error)
	statPath func(string) statResult
}

func NewAdapter() *Adapter {
	return &Adapter{
		lookPath: exec.LookPath,
		statPath: defaultStat,
	}
}

// --- Identity ---

func (a *Adapter) Agent() model.AgentID {
	return model.AgentKiro
}

func (a *Adapter) Tier() model.SupportTier {
	return model.TierFull
}

// --- Detection ---

// Detect da Kiro por instalado si encuentra en el PATH el binario de Kiro CLI o
// el lanzador de Kiro IDE, o si existe ~/.kiro, que comparten los dos.
func (a *Adapter) Detect(_ context.Context, homeDir string) (bool, string, string, bool, error) {
	configPath := a.kiroRoot(homeDir)

	stat := a.statPath(configPath)
	if stat.err != nil && !os.IsNotExist(stat.err) {
		return false, "", "", false, stat.err
	}
	configFound := stat.err == nil && stat.isDir

	binaryPath := ""
	for _, name := range binaryNames {
		path, err := a.lookPath(name)
		if err == nil {
			binaryPath = path
			break
		}
		if !errors.Is(err, exec.ErrNotFound) && !errors.Is(err, exec.ErrDot) {
			return false, "", configPath, configFound, err
		}
	}

	return binaryPath != "" || configFound, binaryPath, configPath, configFound, nil
}

// --- Installation ---

func (a *Adapter) CapabilityManifest() capabilitymanifest.AgentCapabilityManifest {
	return capabilitymanifest.MustForAgent(model.AgentKiro)
}

func (a *Adapter) InstallCommand(_ system.PlatformProfile) ([][]string, error) {
	return nil, AgentNotInstallableError{Agent: model.AgentKiro}
}

// --- Config paths ---

func (a *Adapter) GlobalConfigDir(homeDir string) string {
	return a.kiroRoot(homeDir)
}

func (a *Adapter) SystemPromptDir(homeDir string) string {
	return filepath.Join(a.kiroRoot(homeDir), "steering")
}

// SystemPromptFile es un fichero de steering propio de Axiom. Sin front matter,
// Kiro lo incluye siempre (modo `inclusion: always` por defecto).
func (a *Adapter) SystemPromptFile(homeDir string) string {
	return filepath.Join(a.SystemPromptDir(homeDir), "axiom.md")
}

// LegacySystemPromptFiles lists the earlier prompt file names Axiom no longer
// writes. A managed copy is retired on sync so the prompt is not duplicated.
func (a *Adapter) LegacySystemPromptFiles(homeDir string) []string {
	return []string{filepath.Join(a.SystemPromptDir(homeDir), "gentle-ai.md")}
}

func (a *Adapter) SkillsDir(homeDir string) string {
	return filepath.Join(a.kiroRoot(homeDir), "skills")
}

// SettingsPath está vacío: Kiro no tiene un settings.json en el que Axiom
// escriba. Los permisos van en cada agente de .kiro/agents.
func (a *Adapter) SettingsPath(_ string) string {
	return ""
}

// --- Config strategies ---

func (a *Adapter) SystemPromptStrategy() model.SystemPromptStrategy {
	return model.StrategyFileReplace
}

func (a *Adapter) MCPStrategy() model.MCPStrategy {
	return model.StrategyMCPConfigFile
}

// --- MCP ---

func (a *Adapter) MCPConfigPath(homeDir string, _ string) string {
	return filepath.Join(a.kiroRoot(homeDir), "settings", "mcp.json")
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

func (a *Adapter) CommandsDir(_ string) string {
	return ""
}

func (a *Adapter) SupportsSubAgents() bool {
	return a.CapabilityManifest().Features.FileSubAgents
}

// SubAgentsDir es la carpeta de agentes personalizados de Kiro. Kiro IDE y Kiro
// CLI los cargan de ahí y cualquiera de ellos se puede invocar como subagente.
func (a *Adapter) SubAgentsDir(homeDir string) string {
	return filepath.Join(a.kiroRoot(homeDir), "agents")
}

func (a *Adapter) EmbeddedSubAgentsDir() string {
	return "kiro/agents"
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

// AgentNotInstallableError is returned when InstallCommand is called on an agent
// Axiom does not install.
type AgentNotInstallableError struct {
	Agent model.AgentID
}

func (e AgentNotInstallableError) Error() string {
	return "agent " + string(e.Agent) + " is not installed by axiom; install Kiro from https://kiro.dev"
}

func (a *Adapter) kiroRoot(homeDir string) string {
	return filepath.Join(homeDir, ".kiro")
}

func defaultStat(path string) statResult {
	info, err := os.Stat(path)
	if err != nil {
		return statResult{err: err}
	}
	return statResult{isDir: info.IsDir()}
}
