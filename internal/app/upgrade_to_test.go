package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/update"
	"github.com/IGutierrezZ/axiom/v3/internal/update/upgrade"
	"github.com/IGutierrezZ/axiom/v3/internal/upgradereport"
)

// upgradeToFixture sustituye la comprobación y la ejecución de `upgrade` y deja un
// hub propio en AXIOM_STATE_DIR.
type upgradeToFixture struct {
	t         *testing.T
	stateDir  string
	gotFilter []string
	gotOpts   update.CheckOptions
	gotDryRun bool
	gotChecks []update.UpdateResult
}

func newUpgradeToFixture(t *testing.T, installed string) *upgradeToFixture {
	t.Helper()
	unsetEnv(t, envSelfUpdateDone)
	f := &upgradeToFixture{t: t, stateDir: t.TempDir()}
	t.Setenv("AXIOM_STATE_DIR", f.stateDir)

	origFiltered, origWithOptions, origExecute := updateCheckFiltered, updateCheckWithOptions, upgradeExecuteWithOptions
	t.Cleanup(func() {
		updateCheckFiltered, updateCheckWithOptions, upgradeExecuteWithOptions = origFiltered, origWithOptions, origExecute
	})
	updateCheckFiltered = func(context.Context, string, system.PlatformProfile, []string) []update.UpdateResult {
		t.Fatal("--to must check only the requested release, not the latest one")
		return nil
	}
	updateCheckWithOptions = func(_ context.Context, _ string, _ system.PlatformProfile, filter []string, opts update.CheckOptions) []update.UpdateResult {
		f.gotFilter, f.gotOpts = filter, opts
		return []update.UpdateResult{{
			Tool:             update.ToolInfo{Name: update.SelfToolName, InstallMethod: update.InstallBinary},
			InstalledVersion: installed,
			LatestVersion:    opts.SelfTarget,
			Status:           update.UpdateAvailable,
		}}
	}
	upgradeExecuteWithOptions = func(_ context.Context, results []update.UpdateResult, _ system.PlatformProfile, _ string, dryRun bool, _ upgrade.ExecuteOptions) upgrade.UpgradeReport {
		f.gotChecks, f.gotDryRun = results, dryRun
		status := upgrade.UpgradeSucceeded
		if dryRun {
			status = upgrade.UpgradeSkipped
		}
		return upgrade.UpgradeReport{DryRun: dryRun, Results: []upgrade.ToolUpgradeResult{{
			ToolName:   update.SelfToolName,
			OldVersion: installed,
			NewVersion: results[0].LatestVersion,
			Status:     status,
		}}}
	}
	return f
}

// project registra en el hub un proyecto con `axiom.min_version` (vacío: sin la
// clave; "-": sin axiom.yaml) y devuelve su carpeta.
func (f *upgradeToFixture) project(name, minVersion string) string {
	f.t.Helper()
	dir := f.t.TempDir()
	if minVersion != "-" {
		config := "workspace:\n  name: " + name + "\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  core:\n    name: Core\n    repositories:\n      - path: .\n"
		if minVersion != "" {
			config += "axiom:\n  min_version: " + minVersion + "\n"
		}
		if err := os.WriteFile(filepath.Join(dir, "axiom.yaml"), []byte(config), 0o644); err != nil {
			f.t.Fatal(err)
		}
	}
	cfg := hub.HubConfig{Version: hub.DefaultSchemaVersion}
	path := filepath.Join(f.stateDir, "workspaces.json")
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &cfg); err != nil {
			f.t.Fatal(err)
		}
	}
	cfg.Workspaces = append(cfg.Workspaces, hub.WorkspaceRecord{ID: name, Name: name, Path: dir})
	raw, err := json.Marshal(cfg)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		f.t.Fatal(err)
	}
	return dir
}

func runUpgradeTo(t *testing.T, args upgradeArgs) string {
	t.Helper()
	var buf bytes.Buffer
	detection := system.DetectionResult{System: system.SystemInfo{Profile: system.PlatformProfile{OS: "linux", PackageManager: "apt", Supported: true}}}
	if err := runUpgrade(context.Background(), args, detection, &buf); err != nil {
		t.Fatalf("runUpgrade(%+v) error = %v\n%s", args, err, buf.String())
	}
	return buf.String()
}

// --to comprueba solo Axiom contra la release pedida, en el canal estable, y le
// pasa ese resultado a la ejecución de siempre (descarga y verificación incluidas).
func TestRunUpgradeToSelectsTheRequestedRelease(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")

	out := runUpgradeTo(t, upgradeArgs{to: "3.10.0"})

	if len(f.gotFilter) != 1 || f.gotFilter[0] != update.SelfToolName {
		t.Fatalf("filter = %v, want only %q", f.gotFilter, update.SelfToolName)
	}
	if f.gotOpts.SelfTarget != "3.10.0" || f.gotOpts.Channel != update.ChannelStable {
		t.Fatalf("CheckOptions = %+v, want SelfTarget 3.10.0 on the stable channel", f.gotOpts)
	}
	if len(f.gotChecks) != 1 || f.gotChecks[0].LatestVersion != "3.10.0" || f.gotDryRun {
		t.Fatalf("executor got %+v (dryRun %v), want the 3.10.0 result for a real run", f.gotChecks, f.gotDryRun)
	}
	if !strings.Contains(out, "Axiom queda en v3.10.0") || !strings.Contains(out, "AXIOM_NO_SELF_UPDATE=1") {
		t.Fatalf("output lacks the note on staying at v3.10.0:\n%s", out)
	}
}

// Bajar por debajo de la mínima de un proyecto registrado avisa con su nombre, su
// ruta y su mínima, y la vuelta atrás sigue.
func TestRunUpgradeToWarnsAboutProjectsThatRequireANewerAxiom(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")
	blocked := f.project("equipo-a", "3.11.0")
	f.project("equipo-b", "v3.9.0")
	f.project("equipo-c", "")
	f.project("sin-config", "-")

	out := runUpgradeTo(t, upgradeArgs{to: "3.10.0"})

	if !strings.Contains(out, "con Axiom v3.10.0, estos proyectos registrados exigen una versión mayor") {
		t.Fatalf("output lacks the min_version warning:\n%s", out)
	}
	if want := "  - equipo-a (" + blocked + "): axiom.min_version 3.11.0"; !strings.Contains(out, want) {
		t.Fatalf("output does not name the blocked project %q:\n%s", want, out)
	}
	for _, other := range []string{"equipo-b", "equipo-c", "sin-config"} {
		if strings.Contains(out, other) {
			t.Errorf("output names %s, which is not blocked by v3.10.0:\n%s", other, out)
		}
	}
	if len(f.gotChecks) != 1 {
		t.Fatalf("the warning must not stop the rollback; executor got %+v", f.gotChecks)
	}
}

func TestRunUpgradeToDryRunWarnsWithoutReplacing(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")
	f.project("equipo-a", "3.11.0")

	out := runUpgradeTo(t, upgradeArgs{to: "3.10.0", dryRun: true})

	if !f.gotDryRun {
		t.Fatal("--dry-run was not forwarded to the executor")
	}
	if !strings.Contains(out, "equipo-a") {
		t.Fatalf("dry-run output lacks the min_version warning:\n%s", out)
	}
	if strings.Contains(out, "Axiom queda en") {
		t.Fatalf("dry-run must not claim the rollback happened:\n%s", out)
	}
}

func TestRunUpgradeToSaysWhenTheHubCannotBeRead(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")
	if err := os.WriteFile(filepath.Join(f.stateDir, "workspaces.json"), []byte("{no es json"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runUpgradeTo(t, upgradeArgs{to: "3.10.0"})

	if !strings.Contains(out, "no se pudo leer el registro de proyectos") {
		t.Fatalf("output does not say the projects were not checked:\n%s", out)
	}
	if len(f.gotChecks) != 1 {
		t.Fatal("an unreadable hub must not stop the rollback")
	}
}

// RunUpgradeReportTo es la entrada del panel: con la etiqueta vX.Y.Z hace lo mismo
// que `axiom upgrade --to`, aviso por axiom.min_version incluido.
func TestRunUpgradeReportToRunsTheRequestedRelease(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")
	f.project("equipo-a", "3.11.0")
	origDetect := detectSystem
	t.Cleanup(func() { detectSystem = origDetect })
	detectSystem = func(context.Context) (system.DetectionResult, error) {
		return system.DetectionResult{System: system.SystemInfo{Profile: system.PlatformProfile{OS: "linux", PackageManager: "apt", Supported: true}}}, nil
	}

	var buf bytes.Buffer
	report, err := RunUpgradeReportTo(context.Background(), &buf, "v3.10.0")
	if err != nil {
		t.Fatalf("RunUpgradeReportTo error = %v\n%s", err, buf.String())
	}
	if f.gotOpts.SelfTarget != "3.10.0" || f.gotOpts.Channel != update.ChannelStable {
		t.Fatalf("CheckOptions = %+v, want SelfTarget 3.10.0 on the stable channel", f.gotOpts)
	}
	if report.Status != upgradereport.StatusSucceeded {
		t.Fatalf("status = %q, want %q", report.Status, upgradereport.StatusSucceeded)
	}
	if !strings.Contains(buf.String(), "equipo-a") {
		t.Fatalf("output lacks the min_version warning:\n%s", buf.String())
	}
}

func TestRunUpgradeReportToRejectsATagThatIsNotStable(t *testing.T) {
	f := newUpgradeToFixture(t, "3.11.0")
	origDetect := detectSystem
	t.Cleanup(func() { detectSystem = origDetect })
	detectSystem = func(context.Context) (system.DetectionResult, error) {
		t.Fatal("an invalid tag must be rejected before detecting the system")
		return system.DetectionResult{}, nil
	}

	for _, tag := range []string{"3.10.0", "v3.10", "v3.10.0-rc.1", ""} {
		report, err := RunUpgradeReportTo(context.Background(), io.Discard, tag)
		if !errors.Is(err, errInvalidUpgradeTarget) || report.Status != upgradereport.StatusFailed {
			t.Errorf("RunUpgradeReportTo(%q) = %+v, %v; want a failed report with errInvalidUpgradeTarget", tag, report, err)
		}
	}
	if f.gotChecks != nil {
		t.Fatal("an invalid tag must not reach the executor")
	}
}
