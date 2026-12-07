// Package upgradereport es el resultado estructurado de una actualización solo del binario
// (D-06). Lo produce internal/app y lo leen la CLI y el panel; quien solo lee el informe no
// importa el ejecutor de internal/update/upgrade ni la CLI.
package upgradereport

// Literales de estado de Report.Status y ToolOutcome.Status. Reflejan
// upgrade.ToolUpgradeStatus para que quien solo lee el informe no importe upgrade (D-06).
const (
	StatusSucceeded = "succeeded"
	StatusFailed    = "failed"
	StatusSkipped   = "skipped"
)

// ToolOutcome is the structured outcome of one tool inside a
// binary-only upgrade run (D-06). Status carries the executor status verbatim:
// "succeeded", "failed" or "skipped".
type ToolOutcome struct {
	ToolName   string
	Status     string
	NewVersion string
	// ManualHint is populated when Status is "skipped" and the executor
	// supplied an actionable manual fallback (ManualFallbackError.Hint).
	ManualHint string
}

// Report is the structured result of a binary-only upgrade run
// (D-06). It is derived from executor structure, never from parsed prose.
//
// Status is "failed" when any tool failed, "skipped" when the self-tool ended
// in a manual fallback (nothing failed, but the fork binary was not replaced),
// and "succeeded" otherwise.
type Report struct {
	PerTool []ToolOutcome
	// SelfToolName is the registry name of the self-tool ("axiom").
	SelfToolName string
	// RestartRequired is true only when the self-tool terminated in
	// UpgradeSucceeded, i.e. the running binary was replaced (REQ-22.6).
	// It is derived from the shared identity predicate (D-08).
	RestartRequired bool
	// ManualHint is populated when the self-tool outcome is "skipped".
	ManualHint string
	Status     string
}

// ResolveSyncSkip encodes the post-upgrade sync skip rule (REQ-22.6): when the
// running axiom binary was replaced, sync MUST NOT run and MUST be reported
// with an explicit reason. A fatal upgrade failure also skips sync. This is the
// single source of truth for Web UI and TUI (D-08).
//
//	u.RestartRequired    -> true,  "restart-required"
//	u.Status == "failed" -> true,  "upgrade-failed"
//	otherwise            -> false, ""
func ResolveSyncSkip(u Report) (bool, string) {
	if u.RestartRequired {
		return true, "restart-required"
	}
	if u.Status == StatusFailed {
		return true, "upgrade-failed"
	}
	return false, ""
}
