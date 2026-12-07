package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/cli"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/update"
	"github.com/IGutierrezZ/axiom/v3/internal/update/upgrade"
	"github.com/IGutierrezZ/axiom/v3/internal/upgradereport"
)

// RunUpgradeReport runs the same binary-only upgrade the `upgrade` verb runs
// (never install, never sync) and returns the structured outcome.
func RunUpgradeReport(ctx context.Context, stdout io.Writer) (upgradereport.Report, error) {
	return RunUpgradeReportWithChannel(ctx, stdout, "")
}

// RunUpgradeReportWithChannel runs the binary-only upgrade with an optional channel override (e.g. "main", "beta", "stable").
func RunUpgradeReportWithChannel(ctx context.Context, stdout io.Writer, channel string) (upgradereport.Report, error) {
	detection, err := detectSystem(ctx)
	if err != nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, fmt.Errorf("detect system: %w", err)
	}

	if channel != "" {
		normalized := channel
		if strings.EqualFold(channel, "main") || strings.EqualFold(channel, "nightly") {
			normalized = "beta"
		}
		origAxiom, hadAxiom := os.LookupEnv("AXIOM_CHANNEL")
		_ = os.Setenv("AXIOM_CHANNEL", normalized)
		defer func() {
			if hadAxiom {
				_ = os.Setenv("AXIOM_CHANNEL", origAxiom)
			} else {
				_ = os.Unsetenv("AXIOM_CHANNEL")
			}
		}()
	}

	return runUpgradeReport(ctx, upgradeArgs{}, detection, stdout)
}

// RunUpgradeReportTo ejecuta `axiom upgrade --to <tag>` (tag es vX.Y.Z) y
// devuelve el resultado estructurado: la misma comprobación de la etiqueta, la
// misma verificación de lo descargado y el mismo aviso por axiom.min_version. El
// panel la recibe de cmd/axiom con dashboard.SetCommands.
func RunUpgradeReportTo(ctx context.Context, stdout io.Writer, tag string) (upgradereport.Report, error) {
	target, err := parseUpgradeTarget(tag)
	if err != nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, err
	}
	detection, err := detectSystem(ctx)
	if err != nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, fmt.Errorf("detect system: %w", err)
	}
	return runUpgradeReport(ctx, upgradeArgs{to: target}, detection, stdout)
}

// runUpgradeReport holds the binary-only upgrade logic shared by the CLI verb
// and RunUpgradeReport. It executes exactly what runUpgrade executed before the
// structured report existed and additionally classifies the outcome (D-06).
// Issue #535: args are the once-parsed upgradeArgs; this function never
// reparses raw CLI arguments.
func runUpgradeReport(ctx context.Context, args upgradeArgs, detection system.DetectionResult, stdout io.Writer) (upgradereport.Report, error) {
	dryRun := args.dryRun
	noBackup := args.noBackup
	toolFilter := args.toolFilter

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return upgradereport.Report{Status: upgradereport.StatusFailed}, fmt.Errorf("resolve home directory: %w", err)
	}

	profile := cli.ResolveInstallProfile(detection)

	// Check for available updates (filtered to requested tools if specified).
	// With --to, only Axiom is checked, against the requested release.
	sp := upgrade.NewSpinner(stdout, "Checking for updates")
	var checkResults []update.UpdateResult
	if args.to != "" {
		checkResults = updateCheckWithOptions(ctx, Version, profile, []string{update.SelfToolName}, update.CheckOptions{
			Channel:    update.ChannelStable,
			SelfTarget: args.to,
		})
	} else {
		checkResults = updateCheckFiltered(ctx, Version, profile, toolFilter)
	}
	checkErr := updateCheckError(checkResults)
	sp.Finish(checkErr == nil)
	if checkErr != nil {
		_, _ = fmt.Fprint(stdout, update.RenderCLI(checkResults))
		return upgradereport.Report{Status: upgradereport.StatusFailed}, checkErr
	}
	if args.to != "" {
		warnProjectsAboveTarget(stdout, args.to)
	}

	// Execute upgrades (no-op if nothing is UpdateAvailable). Use the options
	// seam so CLI-only flags (e.g. --no-backup) remain testable without invoking
	// real package-manager strategies.
	execReport := upgradeExecuteWithOptions(ctx, checkResults, profile, homeDir, dryRun, upgrade.ExecuteOptions{
		Progress:          stdout,
		BackupDiagnostics: stdout,
		SkipBackup:        noBackup,
	})

	_, _ = fmt.Fprint(stdout, upgrade.RenderUpgradeReport(execReport))

	structured := classifyUpgradeRun(execReport)

	// Return error only if any tool failed (not for skipped/manual).
	var errs []error
	for _, r := range execReport.Results {
		if r.Status == upgrade.UpgradeFailed && r.Err != nil {
			errs = append(errs, fmt.Errorf("upgrade failed for %q: %w", r.ToolName, r.Err))
		}
	}

	if err := errors.Join(errs...); err != nil {
		return structured, err
	}
	if !dryRun {
		if latestVersion, ok := selfUpgradeSucceeded(execReport); ok {
			if err := restartAfterSelfUpgrade(latestVersion, stdout); err != nil {
				return structured, err
			}
			// CLI upgrade path: print the doctor advisory so the user can verify
			// ecosystem health against the post-upgrade state. Informational only;
			// does not run any checks or change exit status.
			printPostUpgradeDoctorAdvisory(stdout)
			if args.to != "" {
				_, _ = fmt.Fprintf(stdout, "Axiom queda en v%s. Mientras no quieras la última versión, define %s=1 para que no te proponga actualizar al arrancar.\n", args.to, envNoSelfUpdate)
			}
			return structured, nil
		}
	}
	return structured, nil
}

// classifyUpgradeRun derives the structured report from executor results. The
// restart flag and the manual hint come from the shared identity predicate, so
// a rename of the self-tool can never disable them (RF-UPD-03, D-08).
func classifyUpgradeRun(report upgrade.UpgradeReport) upgradereport.Report {
	structured := upgradereport.Report{
		SelfToolName: selfToolRegistryName(),
		Status:       upgradereport.StatusSucceeded,
	}
	anyFailed := false
	selfSkipped := false

	for _, r := range report.Results {
		structured.PerTool = append(structured.PerTool, upgradereport.ToolOutcome{
			ToolName:   r.ToolName,
			Status:     string(r.Status),
			NewVersion: r.NewVersion,
			ManualHint: r.ManualHint,
		})
		if r.Status == upgrade.UpgradeFailed {
			anyFailed = true
		}
		if !update.IsSelfToolName(r.ToolName) {
			continue
		}
		switch r.Status {
		case upgrade.UpgradeSucceeded:
			structured.RestartRequired = true
		case upgrade.UpgradeSkipped:
			selfSkipped = true
			structured.ManualHint = r.ManualHint
		}
	}

	switch {
	case anyFailed:
		structured.Status = upgradereport.StatusFailed
	case selfSkipped:
		structured.Status = upgradereport.StatusSkipped
	default:
		structured.Status = upgradereport.StatusSucceeded
	}
	return structured
}

// selfToolRegistryName returns the registry name of the self-tool as the
// running binary knows it ("axiom").
func selfToolRegistryName() string {
	for _, tool := range update.Tools {
		if update.IsSelfToolName(tool.Name) {
			return tool.Name
		}
	}
	return ""
}
