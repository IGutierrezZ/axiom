package main

import (
	"context"
	"errors"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/dashboard"
)

func TestParseUIFlags(t *testing.T) {
	got, err := parseUIFlags([]string{"--path", "/work", "--port", "8123", "--no-browser", "--post-update-sync"})
	if err != nil {
		t.Fatalf("parseUIFlags: %v", err)
	}
	want := uiOptions{port: 8123, noBrowser: true, path: "/work", postUpdateSync: true}
	if got != want {
		t.Fatalf("opciones = %+v, quiero %+v", got, want)
	}

	defaults, err := parseUIFlags(nil)
	if err != nil {
		t.Fatalf("parseUIFlags(nil): %v", err)
	}
	if defaults.port != dashboard.DefaultPort || defaults.noBrowser || defaults.path != "." || defaults.postUpdateSync {
		t.Fatalf("valores por defecto = %+v", defaults)
	}

	if _, err := parseUIFlags([]string{"--no-existe"}); err == nil {
		t.Fatal("una bandera desconocida debe dar error")
	}
}

func busyPort(t *testing.T) (int, net.Listener) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l.Addr().(*net.TCPAddr).Port, l
}

// En el arranque normal (#222) un puerto ocupado no se sortea: da ErrPortInUse.
func TestStartDashboardServerFailsOnBusyPortNormally(t *testing.T) {
	port, _ := busyPort(t)
	srv := dashboard.NewServer(dashboard.NewService(t.TempDir()))
	if _, err := startDashboardServer(srv, uiOptions{port: port}); !errors.Is(err, dashboard.ErrPortInUse) {
		t.Fatalf("startDashboardServer con el puerto ocupado = %v, quiero ErrPortInUse", err)
	}
}

// Con --post-update-sync el proceso espera a que el viejo libere el puerto y se
// queda con ese mismo puerto, sin sondear otro.
func TestStartDashboardServerPostUpdateKeepsTheSamePort(t *testing.T) {
	port, held := busyPort(t)
	go func() {
		time.Sleep(300 * time.Millisecond)
		_ = held.Close()
	}()

	srv := dashboard.NewServer(dashboard.NewService(t.TempDir()))
	got, err := startDashboardServer(srv, uiOptions{port: port, postUpdateSync: true})
	if err != nil {
		t.Fatalf("startDashboardServer tras actualizar (puerto %s): %v", strconv.Itoa(port), err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(t.Context()) })
	if got != port {
		t.Fatalf("puerto = %d, quiero el mismo %d", got, port)
	}
}

// Con --post-update-sync el proceso relanzado NO toma el dashboard viejo (aún
// sirviendo) por «ya activo»: no sondea y sigue hasta enlazar el puerto.
func TestPostUpdateSyncSkipsTheIdempotencyProbe(t *testing.T) {
	var probes int
	orig := probeAxiomFn
	t.Cleanup(func() { probeAxiomFn = orig })
	probeAxiomFn = func(context.Context, int, string) (dashboard.ProbeResult, error) {
		probes++
		return dashboard.ProbeOurs, nil // «hay un Axiom propio en el puerto»
	}

	if dashboardAlreadyRunning(context.Background(), uiOptions{port: 47700, postUpdateSync: true}, "s") != dashboard.ProbeNone {
		t.Fatal("con --post-update-sync no debe darse por activo un Axiom ya existente")
	}
	if probes != 0 {
		t.Fatalf("con --post-update-sync no debe sondear /api/health: %d sondeos", probes)
	}

	// El arranque normal sí es idempotente.
	if dashboardAlreadyRunning(context.Background(), uiOptions{port: 47700}, "s") != dashboard.ProbeOurs || probes != 1 {
		t.Fatalf("el arranque normal debe sondear y reutilizar el Axiom activo (sondeos=%d)", probes)
	}
}

// F0-7: un dashboard que se anuncia como Axiom pero rechaza el secreto de este usuario se
// distingue del propio, y el sondeo recibe el secreto.
func TestDashboardAlreadyRunningDistinguishesForeign(t *testing.T) {
	orig := probeAxiomFn
	t.Cleanup(func() { probeAxiomFn = orig })
	var gotSecret string
	probeAxiomFn = func(_ context.Context, _ int, secret string) (dashboard.ProbeResult, error) {
		gotSecret = secret
		return dashboard.ProbeForeign, nil
	}
	if got := dashboardAlreadyRunning(context.Background(), uiOptions{port: 47700}, "mi-secreto"); got != dashboard.ProbeForeign {
		t.Fatalf("resultado = %v, se esperaba ProbeForeign", got)
	}
	if gotSecret != "mi-secreto" {
		t.Errorf("el sondeo debe presentar el secreto del usuario, recibió %q", gotSecret)
	}
	msg := errPortForeignMessage(47700)
	if !strings.Contains(msg, "47700") || !strings.Contains(msg, "--port") {
		t.Errorf("el aviso debe nombrar el puerto y sugerir --port: %q", msg)
	}
}

func TestParseUIFlagsRotateSecret(t *testing.T) {
	got, err := parseUIFlags([]string{"--rotate-secret"})
	if err != nil || !got.rotateSecret {
		t.Fatalf("--rotate-secret = %+v, %v", got, err)
	}
	if def, _ := parseUIFlags(nil); def.rotateSecret {
		t.Error("rotateSecret debe estar apagado por defecto")
	}
}

// Con --no-browser no se pide ningún código: no hay petición al servidor.
func TestOpenUISessionNoBrowserMakesNoRequest(t *testing.T) {
	if err := openUISession(1, "s", uiOpenNone); err != nil {
		t.Fatalf("openUISession(noBrowser) = %v", err)
	}
}

// El navegador se abre con la ruta de la página puente: el código de un solo uso nunca viaja en los
// argumentos del proceso, y está en el fichero, que es 0600.
func TestOpenUISessionKeepsTheCodeOutOfArgv(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	orig := openBrowserFn
	t.Cleanup(func() { openBrowserFn = orig })
	var arg string
	openBrowserFn = func(target string) error {
		arg = target
		return nil
	}
	if err := openUISession(47700, "a1b2", uiOpenBrowser); err != nil {
		t.Fatalf("openUISession: %v", err)
	}
	if arg == "" || strings.Contains(arg, "code=") || strings.Contains(arg, "/auth") {
		t.Fatalf("el navegador recibió %q: no puede llevar el código ni la URL de canje", arg)
	}
	data, err := os.ReadFile(arg)
	if err != nil {
		t.Fatalf("la página puente no existe: %v", err)
	}
	if !strings.Contains(string(data), "http://127.0.0.1:47700/auth?code=") {
		t.Errorf("la página puente no contiene la URL de canje:\n%s", data)
	}
	if runtime.GOOS != "windows" {
		if info, err := os.Stat(arg); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("la página puente debe ser 0600: %v %v", info, err)
		}
	}
}
