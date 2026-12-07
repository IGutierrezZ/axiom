package main

import (
	"github.com/IGutierrezZ/axiom/v3/internal/app"
	"github.com/IGutierrezZ/axiom/v3/internal/cli"
	"github.com/IGutierrezZ/axiom/v3/internal/dashboard"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
	"github.com/IGutierrezZ/axiom/v3/internal/state"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// El panel recibe las órdenes al cargar el paquete, antes de main y de las pruebas, en todos los
// sitios en que cmd/axiom crea un servicio del panel; también la versión, que Version ya tiene
// resuelta antes de init.
func init() {
	dashboard.AppVersion = Version
	dashboard.SetCommands(dashboardCommands())
}

// dashboardCommands son las órdenes de la CLI que el panel ejecuta en proceso. El panel no importa
// internal/cli ni internal/app: las recibe de aquí con dashboard.SetCommands.
func dashboardCommands() dashboard.Commands {
	return dashboard.Commands{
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
