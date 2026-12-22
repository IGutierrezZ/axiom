package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
	"github.com/IGutierrezZ/axiom/v4/internal/update/upgrade"
)

// Quien conserva AXIOM_CHANNEL=beta con un Axiom compilado desde main ve en update y en
// upgrade que el canal se retiró y qué orden lo devuelve a la release publicada; nada se
// compila ni se instala por su cuenta.
func TestUpdateYUpgradeAvisanDelCanalRetiradoYDelBinarioDeMain(t *testing.T) {
	t.Setenv(system.EnvChannelAxiom, "beta")
	origAll, origFiltered, origExecute := updateCheckAll, updateCheckFiltered, upgradeExecuteWithOptions
	t.Cleanup(func() {
		updateCheckAll, updateCheckFiltered, upgradeExecuteWithOptions = origAll, origFiltered, origExecute
	})
	results := []update.UpdateResult{{
		Tool:             update.ToolInfo{Name: update.SelfToolName},
		InstalledVersion: "v4.1.1-0.20261222101500-0b9359c51aaa",
		LatestVersion:    "4.1.0",
		Status:           update.UpToDate,
	}}
	updateCheckAll = func(context.Context, string, system.PlatformProfile) []update.UpdateResult { return results }
	updateCheckFiltered = func(context.Context, string, system.PlatformProfile, []string) []update.UpdateResult { return results }
	upgradeExecuteWithOptions = func(context.Context, []update.UpdateResult, system.PlatformProfile, string, bool, upgrade.ExecuteOptions) upgrade.UpgradeReport {
		return upgrade.UpgradeReport{}
	}

	var updateOut, upgradeOut bytes.Buffer
	if err := runUpdate(context.Background(), "", system.PlatformProfile{OS: "linux"}, &updateOut); err != nil {
		t.Fatalf("runUpdate() error = %v", err)
	}
	if err := runUpgrade(context.Background(), upgradeArgs{}, system.DetectionResult{}, &upgradeOut); err != nil {
		t.Fatalf("runUpgrade() error = %v", err)
	}
	for name, out := range map[string]string{"update": updateOut.String(), "upgrade": upgradeOut.String()} {
		for _, want := range []string{"AXIOM_CHANNEL=beta ya no tiene efecto", "`axiom upgrade --to v4.1.0`"} {
			if strings.Count(out, want) != 1 {
				t.Errorf("%s debe decir una vez %q:\n%s", name, want, out)
			}
		}
	}
}
