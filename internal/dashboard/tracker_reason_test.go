package dashboard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/changestart"
	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/integrations"
	"github.com/IGutierrezZ/axiom/v3/internal/integrations/secrets"
)

// El 502 integration_failed lleva el motivo que dio el servicio externo cuando el fallo es un
// *integrations.PortError (RF-WEB-57): solo su Message, redactado, nunca el texto que lo envuelve.

const (
	trackerReason   = "TF400813: el usuario no está autorizado a acceder a este recurso"
	trackerWrapPath = `C:\Users\persona\.axiom\estado-interno.json`
)

// trackerPortError envuelve un PortError con el PAT en su motivo en un texto que nombra una ruta.
func trackerPortError() error {
	port := &integrations.PortError{Plugin: "fake", Port: integrations.PortIdentity, Message: trackerReason + " (token " + apiSentinel + ")"}
	return fmt.Errorf("leer %s: %w", trackerWrapPath, port)
}

// assertTrackerReason comprueba que el mensaje lleva el motivo redactado y la referencia, no la ruta
// del envoltorio ni el PAT, y que ui.log tiene el error completo bajo esa referencia.
func assertTrackerReason(t *testing.T, label, message string) {
	t.Helper()
	want := "el servicio externo devolvió un error: " + trackerReason + " (token [redactado])"
	if !strings.HasPrefix(message, want) {
		t.Errorf("%s: el mensaje debe empezar por %q: %q", label, want, message)
	}
	if strings.Contains(message, trackerWrapPath) || strings.Contains(message, apiSentinel) {
		t.Errorf("%s: el mensaje no puede llevar la ruta del envoltorio ni el PAT: %q", label, message)
	}
	entry := uiLogEntry(t, internalRef(t, message))
	if !strings.Contains(entry, trackerWrapPath) || !strings.Contains(entry, trackerReason) || strings.Contains(entry, apiSentinel) {
		t.Errorf("%s: ui.log debe tener el error completo y redactado: %s", label, entry)
	}
}

func TestIntegrationsAPIPortErrorShowsTheTrackerReason(t *testing.T) {
	e := newAPIEnv(t)
	_ = e.memory.Set(context.Background(), secrets.Ref{Plugin: "fake", Name: "token"}, secrets.NewSecret(apiSentinel))
	e.gw.connect = func(context.Context, string, string, string) (integrations.IntegrationConnectOutcome, error) {
		return integrations.IntegrationConnectOutcome{}, trackerPortError()
	}
	e.gw.discover = func(context.Context, string, string) (integrations.Discovery, error) {
		return integrations.Discovery{}, trackerPortError()
	}

	for _, route := range []string{"/api/integrations/connect", "/api/integrations/discover"} {
		r := e.post(route, `{"plugin":"fake"}`)
		if r.Code != http.StatusBadGateway || r.code(t) != "integration_failed" {
			t.Fatalf("%s: estado %d código %q: %s", route, r.Code, r.code(t), r.body())
		}
		message, _ := r.json(t)["error"].(string)
		assertTrackerReason(t, route, message)
	}
}

func TestIntegrationsAPIOtherGatewayErrorsStaySanitized(t *testing.T) {
	e := newAPIEnv(t)
	_ = e.memory.Set(context.Background(), secrets.Ref{Plugin: "fake", Name: "token"}, secrets.NewSecret(apiSentinel))
	e.gw.connect = func(context.Context, string, string, string) (integrations.IntegrationConnectOutcome, error) {
		return integrations.IntegrationConnectOutcome{}, errors.New("guardar " + trackerWrapPath + ": acceso denegado")
	}

	r := e.post("/api/integrations/connect", `{"plugin":"fake"}`)

	if r.Code != http.StatusBadGateway || r.code(t) != "integration_failed" {
		t.Fatalf("estado %d código %q: %s", r.Code, r.code(t), r.body())
	}
	message, _ := r.json(t)["error"].(string)
	if !strings.HasPrefix(message, "el servicio externo devolvió un error. Error interno (ref. ") || strings.Contains(message, trackerWrapPath) {
		t.Errorf("un error que no es del puerto queda saneado: %q", message)
	}
	if entry := uiLogEntry(t, internalRef(t, message)); !strings.Contains(entry, trackerWrapPath) {
		t.Errorf("ui.log debe tener el error completo: %s", entry)
	}
}

func TestWorkItemStartPortErrorShowsTheTrackerReason(t *testing.T) {
	e := newWIEnv(t, hub.WorktreeModeWorktree)
	e.gw.startWI = func(context.Context, string, string) (changestart.WorkItemStartOutcome, error) {
		return changestart.WorkItemStartOutcome{}, trackerPortError()
	}

	r := e.start(`{"ref":"12"}`)

	body := wantStatus(t, r, http.StatusBadGateway, "integration_failed")
	message, _ := body["error"].(string)
	assertTrackerReason(t, "alta", message)
	e.untouched(t)
}

func TestWorkItemStartOtherGatewayErrorsStaySanitized(t *testing.T) {
	e := newWIEnv(t, hub.WorktreeModeWorktree)
	e.gw.startWI = func(context.Context, string, string) (changestart.WorkItemStartOutcome, error) {
		return changestart.WorkItemStartOutcome{}, errors.New("leer " + trackerWrapPath + ": acceso denegado")
	}

	r := e.start(`{"ref":"12"}`)

	body := wantStatus(t, r, http.StatusBadGateway, "integration_failed")
	message, _ := body["error"].(string)
	if !strings.HasPrefix(message, "el servicio externo devolvió un error. Error interno (ref. ") || strings.Contains(message, trackerWrapPath) {
		t.Errorf("un error de la pasarela que no es del puerto queda saneado: %q", message)
	}
	if entry := uiLogEntry(t, internalRef(t, message)); !strings.Contains(entry, trackerWrapPath) {
		t.Errorf("ui.log debe tener el error completo: %s", entry)
	}
	e.untouched(t)
}

func TestTrackerFailureLeadKeepsTheLeadWithoutAPortReason(t *testing.T) {
	t.Parallel()
	same := func(s string) string { return s }
	const lead = "el servicio externo devolvió un error"
	cases := map[string]error{
		"sin PortError":  errors.New("algo con " + trackerWrapPath),
		"motivo vacío":   &integrations.PortError{Plugin: "fake", Port: integrations.PortIdentity, Message: "  "},
		"error nulo":     nil,
		"envuelto vacío": fmt.Errorf("x %s: %w", trackerWrapPath, &integrations.PortError{}),
	}
	for name, err := range cases {
		if got := trackerFailureLead(lead, err, same); got != lead {
			t.Errorf("%s: %q", name, got)
		}
	}
}
