package upgrade

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/communitytool"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

func fakeCommunityToolInstall(t *testing.T, err error) *[]model.CommunityToolID {
	t.Helper()
	previous := communityToolInstall
	t.Cleanup(func() { communityToolInstall = previous })
	var calls []model.CommunityToolID
	communityToolInstall = func(id model.CommunityToolID, _ string, runner communitytool.Runner) (communitytool.Result, error) {
		calls = append(calls, id)
		if runner == nil {
			t.Error("el instalador debe recibir un runner")
		}
		return communitytool.Result{Tool: id}, err
	}
	return &calls
}

func codeGraphUpdate() update.UpdateResult {
	return makeResult("codegraph", update.UpdateAvailable, "1.6.2", "1.6.7", update.InstallCommunityTool)
}

func TestExecuteUpgradesCodeGraphWithTheCommunityToolInstaller(t *testing.T) {
	calls := fakeCommunityToolInstall(t, nil)
	origExecCommand := execCommand
	t.Cleanup(func() { execCommand = origExecCommand })
	execCommand = func(name string, args ...string) *exec.Cmd {
		t.Errorf("la actualización de CodeGraph no debe ejecutar órdenes por su cuenta: %s", name)
		return mockCmd("false")
	}

	report := Execute(context.Background(), []update.UpdateResult{codeGraphUpdate()}, linuxProfile(), t.TempDir(), false)

	if len(*calls) != 1 || (*calls)[0] != model.CommunityToolCodeGraph {
		t.Fatalf("llamadas al instalador = %#v, want una para codegraph", *calls)
	}
	if len(report.Results) != 1 || report.Results[0].Status != UpgradeSucceeded {
		t.Fatalf("report = %#v, want una actualización correcta", report.Results)
	}
	if report.Results[0].Method != update.InstallCommunityTool {
		t.Fatalf("Method = %q, want %q", report.Results[0].Method, update.InstallCommunityTool)
	}
}

func TestExecuteCodeGraphDryRunNeverInstalls(t *testing.T) {
	calls := fakeCommunityToolInstall(t, nil)

	report := Execute(context.Background(), []update.UpdateResult{codeGraphUpdate()}, linuxProfile(), t.TempDir(), true)

	if len(*calls) != 0 {
		t.Fatalf("el simulacro no debe instalar: %#v", *calls)
	}
	if len(report.Results) != 1 || report.Results[0].Status != UpgradeSkipped {
		t.Fatalf("report = %#v, want una omisión", report.Results)
	}
}

func TestExecuteCodeGraphInstallFailureIsReported(t *testing.T) {
	fakeCommunityToolInstall(t, errors.New("integridad no coincide"))

	report := Execute(context.Background(), []update.UpdateResult{codeGraphUpdate()}, linuxProfile(), t.TempDir(), false)

	if len(report.Results) != 1 || report.Results[0].Status != UpgradeFailed || report.Results[0].Err == nil {
		t.Fatalf("report = %#v, want un fallo con su error", report.Results)
	}
}

func TestExecuteSkipsCodeGraphWhenNotInstalledOrUpToDate(t *testing.T) {
	calls := fakeCommunityToolInstall(t, nil)
	notInstalled := makeResult("codegraph", update.NotInstalled, "", "1.6.7", update.InstallCommunityTool)
	upToDate := makeResult("codegraph", update.UpToDate, "1.6.7", "1.6.7", update.InstallCommunityTool)

	report := Execute(context.Background(), []update.UpdateResult{notInstalled, upToDate}, linuxProfile(), t.TempDir(), false)

	if len(*calls) != 0 || len(report.Results) != 0 {
		t.Fatalf("calls = %#v, report = %#v, want nada que actualizar", *calls, report.Results)
	}
}

func TestEffectiveMethodCommunityToolIgnoresHomebrewAndGo(t *testing.T) {
	tool := codeGraphUpdate().Tool
	tool.GoImportPath = "ejemplo.invalido/cmd/codegraph"
	for _, profile := range []struct {
		name string
		goOK bool
	}{{"con Go", true}, {"sin Go", false}} {
		t.Run(profile.name, func(t *testing.T) {
			p := brewProfile()
			p.GoAvailable = profile.goOK
			if got := effectiveMethod(tool, p); got != update.InstallCommunityTool {
				t.Fatalf("effectiveMethod() = %q, want %q", got, update.InstallCommunityTool)
			}
		})
	}
}
