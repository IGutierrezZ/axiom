package integrations

import (
	"context"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations/manifest"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/secrets"
)

// H-82: Preview entrega en ensayo y no escribe nada: ni cola, ni vínculos.

func assertNoPreviewFiles(t *testing.T, f workspaceFixture) {
	t.Helper()
	for _, name := range []string{outboxName, LinksFile} {
		if fileExists(f.Folder().path(name)) {
			t.Errorf("la vista previa no escribe %s", name)
		}
	}
}

func TestPreviewDeliversWithADryRunAndWritesNothing(t *testing.T) {
	f, plugin, d := setup(t)
	plugin.setLinks(Link{Kind: "work_item", ID: "12345"})

	report := d.Preview(context.Background(), f.Root, specEvent("gate.spec.approved/x/dabc"))

	if report.Err != nil || report.Failed() || len(report.Operations) != 1 {
		t.Fatalf("informe = %+v", report)
	}
	if op := report.Operations[0]; op.Plugin != "fake" || op.Key != "gate.spec.approved/x/dabc" || op.Result != PreviewNoWrites {
		t.Fatalf("operación = %+v", op)
	}
	if keys := plugin.deliveredKeys(); len(keys) != 1 {
		t.Fatalf("el plugin recibe la entrega de ensayo: %v", keys)
	}
	assertNoPreviewFiles(t, f)
}

func TestPreviewUnregisteredPluginFailsWithoutQueueing(t *testing.T) {
	f := newGitWorkspace(t)
	manifest.SetCatalogForTest(t, testManifest())
	SetDefaultRegistryForTest(t)
	d := newTestDispatcher(f, "fake")

	report := d.Preview(context.Background(), f.Root, specEvent("k1"))

	if !report.Failed() || len(report.Operations) != 1 || report.Operations[0].Result != ReasonPluginNotConfigured {
		t.Fatalf("informe = %+v", report)
	}
	assertNoPreviewFiles(t, f)
}

func TestPreviewFailureIsSanitizedAndNotQueued(t *testing.T) {
	f := newGitWorkspace(t)
	plugin := newTestPlugin()
	mem := installTestPlugin(t, plugin)
	_ = mem.Set(context.Background(), secrets.Ref{Plugin: "fake", Name: "token"}, secrets.NewSecret(canarySecret))
	d := newTestDispatcher(f, "fake")
	plugin.readToken, plugin.leakToken = true, true

	report := d.Preview(context.Background(), f.Root, specEvent("k1"))

	if !report.Failed() || len(report.Operations) != 1 || report.Operations[0].Result != PreviewFailed {
		t.Fatalf("informe = %+v", report)
	}
	if text := report.Operations[0].Error; strings.Contains(text, canarySecret) || !strings.Contains(text, "[REDACTED]") {
		t.Fatalf("error = %q", text)
	}
	assertNoPreviewFiles(t, f)
}

func TestPreviewInvalidEventIsAnError(t *testing.T) {
	f, plugin, d := setup(t)

	report := d.Preview(context.Background(), f.Root, Event{Type: "no.existe", Change: "x", IdempotencyKey: "k"})

	if report.Err == nil || len(plugin.deliveredKeys()) != 0 {
		t.Fatalf("informe = %+v", report)
	}
	assertNoPreviewFiles(t, f)
}
