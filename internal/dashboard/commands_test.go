package dashboard

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/app"
	"github.com/IGutierrezZ/axiom/v4/internal/cli"
	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/upgradereport"
)

// cliCommands son las mismas órdenes que inyecta cmd/axiom (dashboardCommands), para que las
// pruebas del paquete ejerzan la CLI real.
func cliCommands() Commands {
	return Commands{
		BuildDoctorChecks: cli.BuildDoctorChecks,
		RunRestore:        cli.RunRestore,
		InstallInWorkspace: func(projectDir string, args []string, detection system.DetectionResult) ([]model.AgentID, error) {
			result, err := cli.InstallInWorkspace(projectDir, args, detection)
			if err != nil {
				return nil, err
			}
			return result.Selection.Agents, nil
		},
		GuardChangeWriter:      cli.GuardChangeWriter,
		RunSkillCheck:          cli.RunSkillCheck,
		ReadProjectPhaseModels: cli.ReadProjectPhaseModels,
		SaveProjectPhaseModels: func(projectDir string, agents []model.AgentID, overrides state.PhaseModelOverrides) ([]string, error) {
			result, err := cli.SaveProjectPhaseModels(projectDir, agents, overrides)
			if err != nil {
				return nil, err
			}
			return result.ChangedFiles, nil
		},
		RunArgsFrom:           app.RunArgsFrom,
		RunUpgradeReport:      app.RunUpgradeReportWithChannel,
		RegenerateSkillsIndex: app.RegenerateSkillsIndex,
		RunSkillIndex:         app.RunSkillIndex,
		RunUpgradeTo:          app.RunUpgradeReportTo,
	}
}

// Sin órdenes inyectadas, cada una responde errCommandMissing y la guarda de escritura falla en
// cerrado: nada se escribe con una guarda ausente.
func TestCommandsMissingFailClosed(t *testing.T) {
	previous := currentCommands()
	SetCommands(Commands{})
	t.Cleanup(func() { SetCommands(previous) })

	if err := guardIncrementFolder(t.TempDir(), "c", "crear el incremento"); !errors.Is(err, errCommandMissing) {
		t.Errorf("guarda sin inyectar = %v, quiero errCommandMissing", err)
	}
	if _, err := buildDoctorChecks(doctor.Options{}); !errors.Is(err, errCommandMissing) {
		t.Errorf("doctor sin inyectar = %v", err)
	}
	if err := runRestore(nil, &bytes.Buffer{}); !errors.Is(err, errCommandMissing) {
		t.Errorf("restore sin inyectar = %v", err)
	}
	if _, err := installInWorkspace(t.TempDir(), nil, system.DetectionResult{}); !errors.Is(err, errCommandMissing) {
		t.Errorf("install sin inyectar = %v", err)
	}
	if _, err := readProjectPhaseModels(t.TempDir()); !errors.Is(err, errCommandMissing) {
		t.Errorf("lectura de modelos sin inyectar = %v", err)
	}
	if _, err := saveProjectPhaseModels(t.TempDir(), nil, state.PhaseModelOverrides{}); !errors.Is(err, errCommandMissing) {
		t.Errorf("guardado de modelos sin inyectar = %v", err)
	}
	if report, err := runUpgradeTo(context.Background(), &bytes.Buffer{}, "v3.10.0"); !errors.Is(err, errCommandMissing) || report.Status != upgradereport.StatusFailed {
		t.Errorf("upgrade --to sin inyectar = %+v, %v", report, err)
	}
	var stderr bytes.Buffer
	if code := runSkillCheck(nil, &bytes.Buffer{}, &stderr); code == 0 || stderr.Len() == 0 {
		t.Errorf("skill check sin inyectar = %d, %q", code, stderr.String())
	}
	if err := runAppArgs([]string{"sync"}, &bytes.Buffer{}, t.TempDir()); !errors.Is(err, errCommandMissing) {
		t.Errorf("línea de axiom sin inyectar = %v", err)
	}
	if report, err := runUpgradeReport(context.Background(), &bytes.Buffer{}, ""); !errors.Is(err, errCommandMissing) || report.Status != upgradereport.StatusFailed {
		t.Errorf("upgrade sin inyectar = %+v, %v", report, err)
	}
	if err := regenerateSkillsIndex(t.TempDir(), t.TempDir()); !errors.Is(err, errCommandMissing) {
		t.Errorf("índice de skills sin inyectar = %v", err)
	}
	stderr.Reset()
	if code := runSkillIndex(nil, &bytes.Buffer{}, &stderr); code == 0 || stderr.Len() == 0 {
		t.Errorf("skill index sin inyectar = %d, %q", code, stderr.String())
	}
}
