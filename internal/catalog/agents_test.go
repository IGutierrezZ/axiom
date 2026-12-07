package catalog

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

func TestAllAgentsIncludesPi(t *testing.T) {
	agents := AllAgents()

	for _, agent := range agents {
		if agent.ID != model.AgentPi {
			continue
		}

		if agent.Name != "Pi" {
			t.Fatalf("Pi Name = %q, want Pi", agent.Name)
		}

		if agent.Tier != model.TierFull {
			t.Fatalf("Pi Tier = %q, want %q", agent.Tier, model.TierFull)
		}

		if agent.ConfigPath != "~/.pi" {
			t.Fatalf("Pi ConfigPath = %q, want ~/.pi", agent.ConfigPath)
		}

		return
	}

	t.Fatalf("AllAgents() missing %s", model.AgentPi)
}

func TestAllAgentsIncludesAntigravity(t *testing.T) {
	agents := AllAgents()

	for _, agent := range agents {
		if agent.ID != model.AgentAntigravity {
			continue
		}

		if agent.Name != "Google Antigravity" {
			t.Fatalf("Antigravity Name = %q, want Google Antigravity", agent.Name)
		}

		if agent.Tier != model.TierFull {
			t.Fatalf("Antigravity Tier = %q, want %q", agent.Tier, model.TierFull)
		}

		if agent.ConfigPath != "~/.gemini/antigravity-cli" {
			t.Fatalf("Antigravity ConfigPath = %q, want ~/.gemini/antigravity-cli", agent.ConfigPath)
		}

		return
	}

	t.Fatalf("AllAgents() missing %s", model.AgentAntigravity)
}

func TestIsSupportedAgentAcceptsPi(t *testing.T) {
	if !IsSupportedAgent(model.AgentPi) {
		t.Fatalf("IsSupportedAgent(%q) = false, want true", model.AgentPi)
	}
}

func TestAllAgentsIncludesGitHubCopilotCLIAsDistinctFromVSCode(t *testing.T) {
	var cli, vscode *Agent
	for _, agent := range AllAgents() {
		agent := agent
		switch agent.ID {
		case model.AgentGitHubCopilotCLI:
			cli = &agent
		case model.AgentVSCodeCopilot:
			vscode = &agent
		}
	}
	if cli == nil || vscode == nil {
		t.Fatalf("AllAgents() missing Copilot entries: cli=%v vscode=%v", cli, vscode)
	}
	if cli.Name != "GitHub Copilot CLI" || cli.Tier != model.TierFull || cli.ConfigPath != "~/.copilot" {
		t.Fatalf("Copilot CLI entry = %+v", *cli)
	}
	if cli.ID == vscode.ID || cli.Name == vscode.Name {
		t.Fatalf("Copilot CLI and VS Code Copilot must be distinct entries: %+v / %+v", *cli, *vscode)
	}
	if !IsSupportedAgent(model.AgentGitHubCopilotCLI) {
		t.Fatal("IsSupportedAgent(github-copilot-cli) = false, want true")
	}
}

// El estado filtra los agentes retirados con model.IsKnownAgentID: su lista debe
// coincidir con la del catálogo.
func TestModelKnownAgentsMatchCatalog(t *testing.T) {
	for _, agent := range AllAgents() {
		if !model.IsKnownAgentID(agent.ID) {
			t.Errorf("model.IsKnownAgentID(%q) = false, pero el catálogo lo admite", agent.ID)
		}
	}
	for _, id := range []model.AgentID{"kiro-ide", "windsurf", "kimi", "hermes", "openclaw", "kilocode", "no-existe"} {
		if model.IsKnownAgentID(id) || IsSupportedAgent(id) {
			t.Errorf("%q no debe ser un agente admitido", id)
		}
	}
	known := 0
	for _, id := range []model.AgentID{model.AgentClaudeCode, model.AgentOpenCode, model.AgentGeminiCLI, model.AgentCursor, model.AgentVSCodeCopilot, model.AgentCodex, model.AgentAntigravity, model.AgentQwenCode, model.AgentPi, model.AgentTrae, model.AgentGitHubCopilotCLI, model.AgentKiro} {
		if model.IsKnownAgentID(id) {
			known++
		}
	}
	if known != len(AllAgents()) {
		t.Errorf("model conoce %d agentes y el catálogo %d", known, len(AllAgents()))
	}
}
