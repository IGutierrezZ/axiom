package cli

import "github.com/IGutierrezZ/axiom/v3/internal/workspace"

// engramPromptCaptureDisabled dice si el axiom.yaml del proyecto apaga la captura de
// prompts de Engram (`engram.capture_prompts: false`). Solo rige en el ámbito de
// proyecto: en el global no hay axiom.yaml que consultar. Sin proyecto, o con un
// axiom.yaml que no carga, la captura queda como siempre; la propia orden ya
// informa del error de configuración.
func engramPromptCaptureDisabled(scope InstallScope, workspaceDir string) bool {
	if scope != ScopeWorkspace || workspaceDir == "" {
		return false
	}
	loc, err := workspace.Locate(workspaceDir)
	if err != nil || loc.Config == nil {
		return false
	}
	return !loc.Config.PromptCaptureEnabled()
}
