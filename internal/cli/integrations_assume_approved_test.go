package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
)

// H-222: `emit --dry-run --assume-approved` ensaya la entrega de un evento de compuerta que aún no
// está aprobado, para ver el PATCH a «Tech Review» antes de decidir `role-apply:<rol>`.

const assumeApprovedSuffix = "no está aprobada; no se ha registrado nada."

// assumeApprovedEnv monta el cambio x con el rol fullstack sellado, la Task 77 vinculada y en
// «Active», el simulador adotest y un tasks.md con contenido (digest vigente), sin decisión alguna
// en gates.yaml.
type assumeApprovedEnv struct {
	*adoEnv
	changeRoot string
	digest     string
}

func newAssumeApprovedEnv(t *testing.T) *assumeApprovedEnv {
	t.Helper()
	e := newADOEnv(t, adoBlock)
	seedADOTaskProcess(e, "Active")
	changeRoot := filepath.Join(e.root, "openspec", "changes", "x")
	bindADOTask(t, e.root, changeRoot)
	sealForGateTest(t, e.root, "x")
	tasks := filepath.Join(changeRoot, "tasks.md")
	writeCLIFixture(t, tasks, "- [x] 1.1 Hecho\n")
	digest, err := kickoff.ArtifactDigest([]string{tasks})
	if err != nil {
		t.Fatalf("ArtifactDigest: %v", err)
	}
	return &assumeApprovedEnv{adoEnv: e, changeRoot: changeRoot, digest: digest}
}

func (e *assumeApprovedEnv) emit(t *testing.T, extra ...string) (int, string, string) {
	t.Helper()
	args := append([]string{"emit", "--cwd", e.root, "--change", "x", "--event", "role.apply.approved", "--role", "fullstack"}, extra...)
	return runIntegrationsCLI(t, "", args...)
}

// snapshot lee los ficheros que el ensayo no puede tocar.
func (e *assumeApprovedEnv) snapshot(t *testing.T) map[string]string {
	t.Helper()
	got := map[string]string{}
	for _, name := range []string{integrations.LinksFile, "gates.yaml", ".integrations-outbox.yaml"} {
		data, err := os.ReadFile(filepath.Join(e.changeRoot, name))
		if err != nil {
			got[name] = "<ausente>"
			continue
		}
		got[name] = string(data)
	}
	return got
}

func TestIntegrationsEmitAssumeApprovedPreviewsTechReviewWithoutApproval(t *testing.T) {
	e := newAssumeApprovedEnv(t)
	before := e.snapshot(t)

	code, out, errOut := e.emit(t, "--dry-run", "--assume-approved", "--json")

	var got integrationsEmitJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
	}
	if !got.DryRun || !got.AssumedApproval {
		t.Fatalf("dryRun y assumedApproval deben ser true: %+v", got)
	}
	if len(got.Preview) != 1 || got.Preview[0].Plugin != "azure-devops" || got.Preview[0].Result != integrations.PreviewPlanned {
		t.Fatalf("vista previa = %+v", got.Preview)
	}
	assertPlannedWrite(t, got.PlannedWrites, "PATCH", "")
	var body strings.Builder
	for _, w := range got.PlannedWrites {
		body.Write(w.Body)
	}
	if !strings.Contains(body.String(), "Tech Review") || !strings.Contains(body.String(), "/rev") {
		t.Fatalf("el PATCH previsto lleva el estado destino y la prueba /rev: %s", body.String())
	}
	wantKey := integrations.RoleApplyApprovedKey("x", "fullstack", integrations.Fingerprint(e.digest, 1))
	if got.Key != wantKey {
		t.Errorf("clave = %q, se esperaba %q (digest vigente, ordinal hipotético 1)", got.Key, wantKey)
	}

	if state := adoTaskState(t, e.adoEnv); state != "Active" {
		t.Errorf("el ensayo no cambia la Task: %q", state)
	}
	if n := e.srv.AppliedPatches(adoLifecycleTask); n != 0 {
		t.Errorf("el ensayo no aplica ningún PATCH: %d", n)
	}
	after := e.snapshot(t)
	for name, content := range before {
		if after[name] != content {
			t.Errorf("el ensayo no toca %s:\nantes %q\ndespués %q", name, content, after[name])
		}
	}
	if after["gates.yaml"] != "<ausente>" {
		ledger, err := kickoff.LoadGates(e.changeRoot)
		if err != nil || len(ledger.Records) != 0 {
			t.Errorf("gates.yaml no debe tener decisiones: %+v (%v)", ledger.Records, err)
		}
	}
	if after[".integrations-outbox.yaml"] != "<ausente>" {
		t.Errorf("el ensayo no encola nada")
	}
}

func TestIntegrationsEmitAssumeApprovedTextSaysItIsAssumed(t *testing.T) {
	e := newAssumeApprovedEnv(t)

	code, text, errOut := e.emit(t, "--dry-run", "--assume-approved")

	if code != 0 {
		t.Fatalf("código %d, stdout %q, stderr %q", code, text, errOut)
	}
	for _, want := range []string{
		"Ensayo con aprobación supuesta: la compuerta role-apply:fullstack " + assumeApprovedSuffix,
		"azure-devops: planned",
		"PATCH",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("el texto debe contener %q:\n%s", want, text)
		}
	}
}

func TestIntegrationsEmitAssumeApprovedRequiresDryRun(t *testing.T) {
	e := newAssumeApprovedEnv(t)
	before := e.snapshot(t)

	code, out, errOut := e.emit(t, "--assume-approved")

	if code != integrationsExitUsage {
		t.Fatalf("código %d, se esperaba %d (stderr %q)", code, integrationsExitUsage, errOut)
	}
	if !strings.Contains(errOut, "--assume-approved") || !strings.Contains(errOut, "--dry-run") {
		t.Errorf("el error nombra las dos banderas: %q", errOut)
	}
	if !strings.Contains(out, "Uso: axiom integrations emit") {
		t.Errorf("la salida muestra el uso: %q", out)
	}
	if n := e.srv.AppliedPatches(adoLifecycleTask); n != 0 || len(e.srv.Requests()) != 0 {
		t.Errorf("sin --dry-run no se toca el tracker: %d parches, %d peticiones", n, len(e.srv.Requests()))
	}
	after := e.snapshot(t)
	for name, content := range before {
		if after[name] != content {
			t.Errorf("no se toca %s", name)
		}
	}
}

func TestIntegrationsEmitAssumeApprovedRejectsNonGateEvents(t *testing.T) {
	for _, event := range []string{"role.start", "archive"} {
		t.Run(event, func(t *testing.T) {
			e := newAssumeApprovedEnv(t)

			code, _, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", e.root, "--change", "x", "--event", event, "--role", "fullstack", "--dry-run", "--assume-approved")

			if code != integrationsExitFail {
				t.Fatalf("código %d, se esperaba %d (stderr %q)", code, integrationsExitFail, errOut)
			}
			if !strings.Contains(errOut, "--assume-approved") || !strings.Contains(errOut, "compuerta") {
				t.Errorf("el error explica que solo vale para eventos de compuerta: %q", errOut)
			}
			if len(e.srv.Requests()) != 0 {
				t.Errorf("no se toca el tracker")
			}
		})
	}
}

// Sin --assume-approved nada cambia: `emit --dry-run` sigue sin fabricar aprobaciones (RF-INT-12).
func TestIntegrationsEmitDryRunStillDoesNotFabricateApprovals(t *testing.T) {
	e := newAssumeApprovedEnv(t)

	code, _, errOut := e.emit(t, "--dry-run")

	if code != integrationsExitFail || !strings.Contains(errOut, "emit no fabrica aprobaciones") {
		t.Fatalf("código %d, stderr %q", code, errOut)
	}
	if len(e.srv.Requests()) != 0 {
		t.Errorf("no se toca el tracker")
	}
}

// Una compuerta ya aprobada se ensaya con su registro real: no se supone nada y la clave es la de la
// entrega que hizo `gate record`.
func TestIntegrationsEmitAssumeApprovedUsesTheRealApprovalWhenThereIsOne(t *testing.T) {
	root, changeRoot, fake := integrationsWorkspace(t, fakeBlock)
	sealForGateTest(t, root, "x")
	openGatesForTest(t, changeRoot, kickoff.RoleApplyGate("fullstack"))
	if _, err := gateRecordRun(t, root, "--gate", "role-apply:fullstack", "--decision", "approved", "--reason", "ok", "--actor", "Ana"); err != nil {
		t.Fatalf("gate record: %v", err)
	}
	if len(fake.DeliveredKeys()) != 1 {
		t.Fatalf("la aprobación real entrega una vez: %v", fake.DeliveredKeys())
	}
	realKey := fake.DeliveredKeys()[0]

	code, out, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.apply.approved", "--role", "fullstack", "--dry-run", "--assume-approved", "--json")

	var got integrationsEmitJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
	}
	if got.AssumedApproval || got.Key != realKey {
		t.Errorf("assumedApproval = %t, clave %q; se esperaba false y %q", got.AssumedApproval, got.Key, realKey)
	}
	code, text, _ := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.apply.approved", "--role", "fullstack", "--dry-run", "--assume-approved")
	if code != 0 || strings.Contains(text, "Ensayo con aprobación supuesta") || !strings.Contains(text, "ya está aprobada") {
		t.Errorf("el texto dice que ya está aprobada y no supone nada: %q", text)
	}
}

// Tras una aprobación y un rechazo posterior, el ensayo supone una aprobación más: el ordinal
// hipotético es el de la que registraría `gate record` ahora.
func TestIntegrationsEmitAssumeApprovedUsesTheNextApprovalOrdinal(t *testing.T) {
	root, changeRoot, _ := integrationsWorkspace(t, fakeBlock)
	sealForGateTest(t, root, "x")
	gate := kickoff.RoleApplyGate("fullstack")
	for _, decision := range []kickoff.GateDecision{kickoff.DecisionApproved, kickoff.DecisionRejected} {
		record := kickoff.GateRecord{Gate: gate, Decision: decision, Reason: "prueba", Actor: "Ana", RecordedAt: time.Now().UTC()}
		if err := kickoff.AppendGate(changeRoot, record); err != nil {
			t.Fatalf("AppendGate: %v", err)
		}
	}

	code, out, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", "role.apply.approved", "--role", "fullstack", "--dry-run", "--assume-approved", "--json")

	var got integrationsEmitJSON
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 {
		t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
	}
	want := integrations.RoleApplyApprovedKey("x", "fullstack", integrations.Fingerprint("", 2))
	if !got.AssumedApproval || got.Key != want {
		t.Errorf("assumedApproval = %t, clave %q; se esperaba true y %q", got.AssumedApproval, got.Key, want)
	}
}

// El resto de eventos de compuerta se ensayan igual: spec y design.
func TestIntegrationsEmitAssumeApprovedCoversSpecAndDesign(t *testing.T) {
	for _, tc := range []struct{ event, gate, file string }{
		{"gate.spec.approved", "spec", "proposal.md"},
		{"gate.design.approved", "design", "design.md"},
	} {
		t.Run(tc.event, func(t *testing.T) {
			root, changeRoot, fake := integrationsWorkspace(t, fakeBlock)
			sealForGateTest(t, root, "x")
			writeCLIFixture(t, filepath.Join(changeRoot, tc.file), "contenido vigente\n")

			code, out, errOut := runIntegrationsCLI(t, "", "emit", "--cwd", root, "--change", "x", "--event", tc.event, "--dry-run", "--assume-approved", "--json")

			var got integrationsEmitJSON
			if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || !got.AssumedApproval || got.Event != tc.event {
				t.Fatalf("código %d, salida %s, stderr %q, %v", code, out, errOut, err)
			}
			if len(got.Preview) != 1 || got.Preview[0].Result != integrations.PreviewPlanned || len(fake.Delivered()) != 0 {
				t.Errorf("vista previa %+v, entregas %v", got.Preview, fake.DeliveredKeys())
			}
			if fileExistsCLI(filepath.Join(changeRoot, "gates.yaml")) {
				ledger, err := kickoff.LoadGates(changeRoot)
				if err != nil || len(ledger.Records) != 0 {
					t.Errorf("gates.yaml no debe tener decisiones: %+v", ledger.Records)
				}
			}
		})
	}
}

// La ayuda de `emit` y la de `sdd gate record` dan a conocer el ensayo con aprobación supuesta.
func TestAssumeApprovedIsDocumentedInTheHelp(t *testing.T) {
	code, out, _ := runIntegrationsCLI(t, "", "emit", "--help")
	if code != integrationsExitOK || !strings.Contains(out, "[--dry-run [--assume-approved]]") || !strings.Contains(out, "  --assume-approved ") {
		t.Errorf("la ayuda de emit documenta --assume-approved: código %d, %q", code, out)
	}

	var help strings.Builder
	if err := renderSDDGateHelp(&help); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(help.String(), "--dry-run --assume-approved") {
		t.Errorf("la ayuda de gate record remite a --dry-run --assume-approved: %q", help.String())
	}
}
