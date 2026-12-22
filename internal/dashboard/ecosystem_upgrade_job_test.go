package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/upgradereport"
)

// postEcosystemUpgrade lanza POST /api/ecosystem/upgrade y devuelve el estado con
// el que responde.
func postEcosystemUpgrade(t *testing.T, svc *Service, body string) (int, UpdateJobStatus) {
	t.Helper()
	rr := httptest.NewRecorder()
	NewServer(svc).Router().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/ecosystem/upgrade", strings.NewReader(body)))
	var st UpdateJobStatus
	if err := json.Unmarshal(rr.Body.Bytes(), &st); err != nil {
		t.Fatalf("respuesta no es un estado de trabajo: %v (%s)", err, rr.Body.String())
	}
	return rr.Code, st
}

// TestEcosystemUpgradeJob_RunsTheChainInTheBackground fija el arreglo de
// «Actualizar» de Ecosistema: la petición contesta enseguida (202) y la cadena
// upgrade -> sync corre en el trabajo del proceso, con el informe consolidado en
// result. Un «channel» de un panel anterior se ignora.
func TestEcosystemUpgradeJob_RunsTheChainInTheBackground(t *testing.T) {
	release := make(chan struct{})
	origReport, origSync := upgradeSequenceReportFn, upgradeSequenceSyncFn
	t.Cleanup(func() { upgradeSequenceReportFn, upgradeSequenceSyncFn = origReport, origSync })
	upgradeSequenceReportFn = func(context.Context, io.Writer) (upgradereport.Report, error) {
		<-release // la cadena sigue en curso cuando la petición ya ha contestado
		return upgradereport.Report{Status: upgradereport.StatusSucceeded, SelfToolName: "axiom"}, nil
	}
	upgradeSequenceSyncFn = func(*Service) (*EcosystemActionResponse, error) {
		return &EcosystemActionResponse{Success: true, Action: "sync", Output: []string{"synced"}}, nil
	}
	svc := updateTestService(t, availableVersion)

	code, st := postEcosystemUpgrade(t, svc, `{"channel":"main"}`)
	if code != http.StatusAccepted {
		t.Fatalf("POST /api/ecosystem/upgrade = %d, quiero 202", code)
	}
	if st.Kind != updateJobKindEcosystem || !st.Running || st.Phase != updatePhaseUpgrading {
		t.Fatalf("estado inicial = %+v, quiero ecosystem en curso (upgrading)", st)
	}
	close(release)

	final := waitUpdateFinished(t, svc)
	if final.Phase != updatePhaseDone {
		t.Fatalf("estado final = %+v, quiero done", final)
	}
	if final.Result == nil || final.Result.Phases == nil || !final.Result.Phases.Sync.Executed {
		t.Fatalf("result = %+v, quiero el informe con la sincronización ejecutada", final.Result)
	}
	if final.Sync == nil || !final.Sync.Success {
		t.Fatalf("sync = %+v, quiero correcta", final.Sync)
	}
}

// TestEcosystemUpgradeJob_RelaunchesWhenAxiomIsReplaced: si la cadena sustituye
// Axiom, el trabajo entra en reinicio y relanza el dashboard como la barra lateral.
func TestEcosystemUpgradeJob_RelaunchesWhenAxiomIsReplaced(t *testing.T) {
	syncCalls := stubUpgradeSequence(t,
		upgradereport.Report{Status: upgradereport.StatusSucceeded, SelfToolName: "axiom", RestartRequired: true},
		nil, nil, nil,
	)
	svc := updateTestService(t, availableVersion)
	relaunched := make(chan *UpdateSyncSummary, 1)
	svc.restartFn = func(sync *UpdateSyncSummary) { relaunched <- sync }

	if _, started := svc.StartEcosystemUpgrade(); !started {
		t.Fatal("StartEcosystemUpgrade debía lanzar un trabajo nuevo")
	}
	select {
	case sync := <-relaunched:
		if sync == nil || sync.Executed || sync.SkippedReason != "restart-required" {
			t.Fatalf("sync = %+v, quiero omitida por restart-required", sync)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no se relanzó el dashboard: %+v", svc.UpdateStatus())
	}
	st := svc.UpdateStatus()
	if st.Phase != updatePhaseRestarting || st.Result == nil || !st.Result.Phases.Upgrade.RestartRequired {
		t.Fatalf("estado = %+v, quiero restarting con el informe", st)
	}
	if *syncCalls != 0 {
		t.Fatalf("el proceso viejo no debe sincronizar: %d invocaciones", *syncCalls)
	}
}

// TestEcosystemUpgradeJob_FailureKeepsTheReportAndTheManualHint: un fallo deja el
// informe por fases y la orden manual.
func TestEcosystemUpgradeJob_FailureKeepsTheReportAndTheManualHint(t *testing.T) {
	stubUpgradeSequence(t, upgradereport.Report{Status: upgradereport.StatusFailed}, errors.New("sin red"), nil, nil)
	svc := updateTestService(t, availableVersion)

	svc.StartEcosystemUpgrade()
	st := waitUpdateFinished(t, svc)
	if st.Phase != updatePhaseFailed || st.ManualHint != manualUpdateHint {
		t.Fatalf("estado = %+v, quiero failed con la orden manual", st)
	}
	if st.Result == nil || st.Result.Phases == nil || st.Result.Phases.Upgrade.Error != "sin red" {
		t.Fatalf("result = %+v, quiero el informe con el error de upgrade", st.Result)
	}
}

// TestEcosystemUpgradeJob_ReturnsTheJobInProgress: con otro trabajo en curso no se
// lanza un segundo; se devuelve el que hay.
func TestEcosystemUpgradeJob_ReturnsTheJobInProgress(t *testing.T) {
	release := make(chan struct{})
	origReport, origSync := upgradeSequenceReportFn, upgradeSequenceSyncFn
	t.Cleanup(func() { upgradeSequenceReportFn, upgradeSequenceSyncFn = origReport, origSync })
	upgradeSequenceReportFn = func(context.Context, io.Writer) (upgradereport.Report, error) {
		<-release
		return upgradereport.Report{Status: upgradereport.StatusSucceeded}, nil
	}
	upgradeSequenceSyncFn = func(*Service) (*EcosystemActionResponse, error) {
		return &EcosystemActionResponse{Success: true}, nil
	}
	svc := updateTestService(t, availableVersion)

	if _, started := svc.StartUpdate(); !started {
		t.Fatal("StartUpdate debía lanzar un trabajo nuevo")
	}
	st, started := svc.StartEcosystemUpgrade()
	if started || st.Kind != updateJobKindUpdate || !st.Running {
		t.Fatalf("StartEcosystemUpgrade = %+v, %v; quiero el trabajo de actualización en curso", st, started)
	}
	close(release)
	waitUpdateFinished(t, svc)
}
