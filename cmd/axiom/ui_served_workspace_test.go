package main

import (
	"bytes"
	"context"
	"net"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/dashboard"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-100: `ui` y `ui --print-url` avisan cuando el panel que ya atiende el puerto sirve
// otro espacio de trabajo; con el mismo proyecto (también pedido desde el repositorio
// de especificaciones de un multirepo) o con un panel que no lo publica, no avisan.
func TestServedWorkspaceNotice(t *testing.T) {
	ws := workspacetest.Canonical(t)
	other := workspacetest.Embedded(t, ".")

	notice := servedWorkspaceNotice(47700, ws.Master, other.Master)
	for _, want := range []string{"[AVISO]", "http://127.0.0.1:47700", other.Master, ws.Master, "--port"} {
		if !strings.Contains(notice, want) {
			t.Errorf("el aviso no contiene %q:\n%s", want, notice)
		}
	}

	for name, c := range map[string]struct{ baseDir, served string }{
		"mismo proyecto":                  {ws.Master, ws.Master},
		"desde el repositorio de specs":   {ws.Specs, ws.Master},
		"desde un subdirectorio de specs": {filepath.Join(ws.Home, "changes"), ws.Master},
		"panel que no publica workspace":  {ws.Master, ""},
	} {
		if got := servedWorkspaceNotice(47700, c.baseDir, c.served); got != "" {
			t.Errorf("%s: no debe avisar, dio %q", name, got)
		}
	}
}

// H-100 de punta a punta: con un panel real de otro proyecto en el puerto, el aviso sale
// antes del enlace; con el panel del mismo proyecto, no.
func TestWarnIfServingAnotherWorkspace(t *testing.T) {
	ws := workspacetest.Canonical(t)
	other := workspacetest.Embedded(t, ".")
	panel := httptest.NewServer(dashboard.NewServer(dashboard.NewService(other.Master)).Router())
	t.Cleanup(panel.Close)
	port := panel.Listener.Addr().(*net.TCPAddr).Port

	var out bytes.Buffer
	warnIfServingAnotherWorkspace(context.Background(), &out, port, ws.Specs)
	if !strings.Contains(out.String(), "[AVISO]") || !strings.Contains(out.String(), other.Master) {
		t.Errorf("se esperaba el aviso con el espacio servido %q:\n%s", other.Master, out.String())
	}

	out.Reset()
	warnIfServingAnotherWorkspace(context.Background(), &out, port, other.Master)
	if out.Len() != 0 {
		t.Errorf("con el mismo proyecto no debe avisar:\n%s", out.String())
	}
}
