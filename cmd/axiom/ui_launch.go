package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/dashboard"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/pathidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

const (
	// detachWaitTimeout es el tiempo máximo que espera el proceso lanzador a que
	// el servidor desacoplado responda en /api/health.
	detachWaitTimeout = 10 * time.Second
	// detachPollInterval es el intervalo de sondeo mientras se espera al servidor.
	detachPollInterval = 200 * time.Millisecond
)

// openBrowserFn es la costura del navegador: las pruebas la sustituyen para ver qué argumento recibe.
var openBrowserFn = openBrowser

// uiOut es donde --print-url escribe el enlace de sesión; las pruebas la sustituyen.
var uiOut io.Writer = os.Stdout

// detachedChildArgs construye los argumentos del servidor desacoplado: nunca
// lleva --detach (evita un bucle de relanzamientos) y nunca abre el navegador.
func detachedChildArgs(port int, baseDir string) []string {
	return []string{"ui", "--no-browser", "--port", strconv.Itoa(port), "--path", baseDir}
}

// uiBaseDir resuelve la carpeta que sirve `axiom ui`. Sin --path (pathFlag ".") y desde una
// carpeta sin configuración, usa el proyecto activo del hub si está configurado y lo dice en w
// (H-150a): el panel, o el enlace de --print-url, será de ese proyecto y no de la carpeta
// actual. En cualquier otro caso devuelve baseDir sin escribir nada.
func uiBaseDir(w io.Writer, pathFlag, baseDir string, hubMgr *hub.Manager) string {
	if pathFlag != "." || hubMgr == nil || hasWorkspaceConfig(baseDir) {
		return baseDir
	}
	active, err := hubMgr.GetActive()
	if err != nil || active == nil || !hasWorkspaceConfig(active.Path) {
		return baseDir
	}
	fmt.Fprintf(w, "[AVISO] %s no es un proyecto de Axiom configurado: se usa el proyecto activo del hub, %s (%s). "+
		"Para abrir otro, ejecuta `axiom ui --path <carpeta>` o cambia el activo con `axiom project switch <proyecto>`.\n",
		pathquote.Quote(baseDir), active.Name, pathquote.Quote(active.Path))
	return active.Path
}

// servedWorkspaceNotice devuelve el aviso de H-100 cuando el panel propio que ya atiende el
// puerto sirve un espacio de trabajo distinto del pedido, o "" si es el mismo o no se sabe
// (un panel que no publica `workspace`). Es el mismo proyecto si coinciden los directorios o
// las carpetas maestras que resuelve workspace.Locate, de modo que pedirlo desde el
// repositorio de especificaciones de un multirepo no avisa.
func servedWorkspaceNotice(port int, baseDir, served string) string {
	if served == "" || sameProject(baseDir, served) {
		return ""
	}
	return fmt.Sprintf("[AVISO] El panel de http://127.0.0.1:%d sirve otro espacio de trabajo: %s, no %s. "+
		"Cambia de proyecto en el panel o abre uno propio en otro puerto: `axiom ui --port <puerto> --path %s`.",
		port, pathquote.Quote(served), pathquote.Quote(baseDir), pathquote.Quote(baseDir))
}

// sameProject dice si dos directorios son el mismo proyecto: el mismo directorio o la misma
// carpeta maestra resuelta.
func sameProject(a, b string) bool {
	for _, x := range projectDirs(a) {
		for _, y := range projectDirs(b) {
			if pathidentity.SameDirectory(x, y) {
				return true
			}
		}
	}
	return false
}

func projectDirs(dir string) []string {
	dirs := []string{dir}
	if loc, err := workspace.Locate(dir); err == nil && loc.Origin != workspace.OriginStart {
		dirs = append(dirs, loc.Master)
	}
	return dirs
}

// warnIfServingAnotherWorkspace escribe en w el aviso de H-100 antes de abrir o imprimir el
// enlace de un panel ya activo. Si la consulta falla no avisa: el sondeo ya confirmó que es propio.
func warnIfServingAnotherWorkspace(ctx context.Context, w io.Writer, port int, baseDir string) {
	served, err := dashboard.ServedWorkspace(ctx, port)
	if err != nil {
		return
	}
	if notice := servedWorkspaceNotice(port, baseDir, served); notice != "" {
		fmt.Fprintln(w, notice)
	}
}

// waitForAxiom sondea hasta que probe devuelva true, el contexto termine o se
// agote el timeout. Devuelve true si el servidor llegó a responder.
func waitForAxiom(ctx context.Context, probe func(context.Context) bool, interval, timeout time.Duration) bool {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if probe(ctx) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
}

// portIsFree comprueba rápidamente si 127.0.0.1:port admite una escucha.
func portIsFree(port int) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// newDetachedServerCommand construye el comando del servidor desacoplado. El
// workspace llega por --path; el cwd del hijo queda fuera de él.
func newDetachedServerCommand(exe string, port int, baseDir string) *exec.Cmd {
	cmd := exec.Command(exe, detachedChildArgs(port, baseDir)...)
	cmd.Dir = dashboard.ServerWorkDir(baseDir)
	return cmd
}

// startDetachedServer relanza este ejecutable como servidor sin consola y sin
// vínculo con el proceso actual. Devuelve la ruta del log donde escribe.
func startDetachedServer(port int, baseDir string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("no se pudo localizar el ejecutable: %w", err)
	}
	logFile, logPath, err := dashboard.OpenUILog()
	if err != nil {
		return "", err
	}
	defer logFile.Close()

	cmd := newDetachedServerCommand(exe, port, baseDir)
	cmd.Stdin = nil // os/exec lo conecta a os.DevNull
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	dashboard.ApplyDetachAttrs(cmd)
	if err := cmd.Start(); err != nil {
		return logPath, fmt.Errorf("no se pudo lanzar el servidor en segundo plano: %w", err)
	}
	// No se espera al hijo: se libera para que sobreviva a este proceso.
	_ = cmd.Process.Release()
	return logPath, nil
}

// runUIDetached lanza el servidor en segundo plano, espera a que responda y
// abre la ventana. Devuelve el código de salida del proceso lanzador.
func runUIDetached(port int, baseDir, secret string, mode uiOpen) int {
	if !portIsFree(port) {
		fmt.Println(errPortBusyMessage(port))
		return 1
	}
	logPath, err := startDetachedServer(port, baseDir)
	if err != nil {
		fmt.Printf("[ERROR] %v\n", err)
		return 1
	}
	var seen dashboard.ProbeResult
	probe := func(ctx context.Context) bool {
		seen, _ = probeAxiomFn(ctx, port, secret)
		return seen != dashboard.ProbeNone
	}
	if !waitForAxiom(context.Background(), probe, detachPollInterval, detachWaitTimeout) {
		fmt.Printf("[ERROR] El servidor no respondió en %s. Revisa el registro: %s\n", detachWaitTimeout, logPath)
		return 1
	}
	if seen == dashboard.ProbeForeign {
		fmt.Println(errPortForeignMessage(port))
		return 1
	}
	fmt.Printf("Axiom activo en http://127.0.0.1:%d\n", port)
	if err := openUISession(port, secret, mode); err != nil {
		fmt.Printf("[ERROR] %v\n", err)
		return 1
	}
	return 0
}

// openUISession acuña en local un código de un solo uso ligado al puerto, lo deja en una página
// puente (ui-open.html, 0600, en el directorio de estado del usuario) y abre el navegador con la
// ruta de ESA página, nunca con la URL de canje: la ruta puede verse en los argumentos del proceso
// del navegador, el código no. No hay ninguna petición al servidor: el secreto no sale del proceso.
// La página puente caduca sola con el código (60 s): un proceso que sigue vivo la borra pasado ese
// plazo y uno que sale enseguida la deja. Con --no-browser no emite nada. Con --print-url (H-03)
// imprime en uiOut la URL de canje, sin navegador ni página puente: quien la pida la abre en el
// navegador que quiera; el código sigue acuñándose aquí, así que nadie más lee el secreto.
func openUISession(port int, secret string, mode uiOpen) error {
	if mode == uiOpenNone {
		return nil
	}
	code, err := dashboard.NewSessionCode(secret, port, time.Now())
	if err != nil {
		return fmt.Errorf("no se pudo iniciar la sesión del panel: %w", err)
	}
	if mode == uiOpenPrint {
		fmt.Fprintf(uiOut, "Enlace de sesión (un solo uso, caduca en 60 s):\n%s\n", dashboard.AuthURL(port, code))
		return nil
	}
	page, err := dashboard.WriteOpenBridge(port, code)
	if err != nil {
		return err
	}
	dashboard.ScheduleOpenBridgeCleanup()
	if err := openBrowserFn(page); err != nil {
		fmt.Printf("  (Aviso: No se pudo abrir el navegador automáticamente: %v)\n", err)
	}
	return nil
}

// errPortForeignMessage avisa de que el puerto lo atiende un dashboard que no acepta nuestro secreto.
func errPortForeignMessage(port int) string {
	return fmt.Sprintf("[ERROR] El puerto %d lo atiende un dashboard de Axiom que no acepta tu sesión "+
		"(de otro usuario de esta máquina o de una versión anterior). No se abre. Usa `axiom ui --port <otro>`.", port)
}

func errPortBusyMessage(port int) string {
	return fmt.Sprintf("[ERROR] El puerto %d está ocupado por otra aplicación. Usa `axiom ui --port <otro>`.", port)
}
