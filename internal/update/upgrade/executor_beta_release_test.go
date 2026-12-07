package upgrade

import (
	"context"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// Un binario de release en el canal beta cuya relación con main no se pudo
// establecer muestra el aviso de la comprobación (conservar el binario o la
// orden manual), no la indicación genérica de una compilación antigua.
func TestExecute_BetaReleaseVersionUnknownCarriesTheCheckerGuidance(t *testing.T) {
	const reason = "main va por detrás de la release instalada v4.0.0: conserva el binario instalado"
	results := []update.UpdateResult{
		makeResult("axiom", update.VersionUnknown, "4.0.0", "main@222222222222", update.InstallBinary),
	}
	results[0].UpdateHint = reason

	report := Execute(context.Background(), results, linuxProfile(), t.TempDir(), false)

	if len(report.Results) != 1 || report.Results[0].Status != UpgradeSkipped {
		t.Fatalf("Results = %+v, want one skipped result", report.Results)
	}
	if report.Results[0].ManualHint != reason {
		t.Fatalf("ManualHint = %q, want %q", report.Results[0].ManualHint, reason)
	}
}
