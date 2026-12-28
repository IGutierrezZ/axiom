package sdd

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/assets"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

// orchestratorTextsByRuntime devuelve el texto del orquestador SDD que recibe cada runtime.
func orchestratorTextsByRuntime() map[string]string {
	texts := map[string]string{
		// Claude carga el flujo SDD completo desde este fichero, bajo demanda.
		"claude-code (sdd-orchestrator-workflow.md)": assets.MustRead("claude/sdd-orchestrator-workflow.md"),
	}
	for _, agent := range []model.AgentID{
		model.AgentOpenCode, model.AgentCodex, model.AgentCursor, model.AgentGeminiCLI, model.AgentQwenCode,
		model.AgentAntigravity, model.AgentVSCodeCopilot, model.AgentGitHubCopilotCLI, model.AgentKiro, model.AgentTrae,
	} {
		texts[string(agent)] = composeOrchestratorPrompt(agent)
	}
	return texts
}

// H-255 (RF-PRE-12): los artefactos SDD se guardan en OpenSpec y en Engram. La
// guarda de inicio de todos los agentes comprueba las dos copias, y seguir sin
// Engram no la detiene.
func TestInitGuardChecksBothCopiesOnEveryRuntime(t *testing.T) {
	for name, content := range orchestratorTextsByRuntime() {
		t.Run(name, func(t *testing.T) {
			_, guard, found := strings.Cut(content, "### SDD Init Guard (MANDATORY)\n")
			if !found {
				t.Fatal("falta la guarda de inicio")
			}
			guard, _, _ = strings.Cut(guard, "\n### ")
			for _, required := range []string{
				"Use the `artifactStore` that `axiom sdd status` reports.",
				"In `hybrid` mode, check both copies.",
				"If every copy you checked contains initialized project context and testing capabilities, proceed normally",
				"If any of those copies is missing, ",
				"If Engram is unavailable in `hybrid` mode, rely on the files, report the Engram copy as pending, and continue.",
				// H-260: un config.yaml existente solo lo cambia la persona.
				"`sdd-init` never changes an existing `openspec/config.yaml` without the person's approval",
				"it writes nothing and returns `blocked` with the proposed change",
				"ask the person and STOP, also with an automatic pace",
				"Your delegation, the session pace and earlier approvals are never that approval.",
			} {
				if !strings.Contains(guard, required) {
					t.Errorf("falta %q", required)
				}
			}
			if strings.Contains(guard, "1. Search Engram:") {
				t.Error("la guarda decide mirando solo Engram")
			}
			if strings.Contains(guard, "just run init silently") {
				t.Error("la guarda manda inicializar en silencio, sin la excepción de config.yaml")
			}
		})
	}
}

// H-257: el reenvío del TDD miraba solo Engram. Con la búsqueda vacía, el agente trabajaba sin
// TDD aunque openspec/config.yaml lo declarase.
func TestStrictTDDIsResolvedFromTheReportedStoreOnEveryRuntime(t *testing.T) {
	for name, content := range orchestratorTextsByRuntime() {
		t.Run(name, func(t *testing.T) {
			_, section, found := strings.Cut(content, "Strict TDD Forwarding (MANDATORY)\n")
			if !found {
				// Codex reúne el TDD y el progreso previo en una sola sección.
				_, section, found = strings.Cut(content, "Apply/Verify Context Forwarding (MANDATORY)\n")
			}
			if !found {
				t.Fatal("falta la sección que reenvía el TDD")
			}
			section, _, _ = strings.Cut(section, "\n###")
			for _, required := range []string{
				"from the `artifactStore` that `axiom sdd status` reports.",
				"With `openspec` or `hybrid`, read `openspec/config.yaml` first.",
				"A failed Engram search never turns off the TDD that `openspec/config.yaml` declares",
			} {
				if !strings.Contains(section, required) {
					t.Errorf("falta %q", required)
				}
			}
		})
	}
}

// H-263: el orquestador buscaba el progreso anterior de `sdd-apply` solo con `mem_search`. Sin
// Engram, la segunda tanda no recibía el aviso aunque existiera `apply-progress.md`.
func TestApplyProgressIsResolvedFromEveryCopyOnEveryRuntime(t *testing.T) {
	for name, content := range orchestratorTextsByRuntime() {
		t.Run(name, func(t *testing.T) {
			_, section, found := strings.Cut(content, "Apply-Progress Continuity (MANDATORY)\n")
			if !found {
				// Codex reúne el TDD y el progreso previo en una sola sección.
				_, section, found = strings.Cut(content, "Apply/Verify Context Forwarding (MANDATORY)\n")
			}
			if !found {
				t.Fatal("falta la sección que reenvía el progreso anterior")
			}
			section, _, _ = strings.Cut(section, "\n###")
			for _, required := range []string{
				"the file at `artifactPaths.applyProgress` with `openspec` or `hybrid`",
				"mem_search(query: \"sdd/{change-name}/apply-progress\", project: \"{project}\")",
				"with `engram` or `hybrid`",
				"In `hybrid` one copy is enough",
				"n empty or failed Engram search never means there is no progress while the file exists",
				"in every copy the reported store keeps, BOTH with",
			} {
				if !strings.Contains(section, required) {
					t.Errorf("falta %q", required)
				}
			}
			for _, old := range []string{"EXISTS at topic_key", "1. Search for existing apply-progress"} {
				if strings.Contains(section, old) {
					t.Errorf("todavía busca el progreso anterior solo en Engram: %q", old)
				}
			}
		})
	}
}
