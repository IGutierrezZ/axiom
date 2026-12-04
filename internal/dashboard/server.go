package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/IGutierrezZ/axiom/v3/internal/backup"
	"github.com/IGutierrezZ/axiom/v3/internal/branch"
	"github.com/IGutierrezZ/axiom/v3/internal/explainer"
	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// init registra los tipos MIME de los recursos estáticos del dashboard.
//
// Go resuelve el Content-Type por extensión y, en Windows, lo toma del registro
// del sistema: un .js asociado a text/plain haría que el navegador rechace los
// módulos ES (<script type="module">). Se fijan explícitamente. .woff2 no lo
// conoce el paquete mime y se registra para cuando se embeban las fuentes
// (assets/fonts/, paso posterior).
func init() {
	for ext, typ := range map[string]string{
		".js":    "text/javascript; charset=utf-8",
		".mjs":   "text/javascript; charset=utf-8",
		".css":   "text/css; charset=utf-8",
		".svg":   "image/svg+xml",
		".woff2": "font/woff2",

		".webmanifest": "application/manifest+json",
	} {
		_ = mime.AddExtensionType(ext, typ)
	}
}

// Server representa el servidor HTTP local para el dashboard web de Axiom.
type Server struct {
	service    *Service
	mux        *http.ServeMux
	httpServer *http.Server
	listener   net.Listener
	port       int
	version    string

	// secrets guarda el secreto por usuario; codes, los códigos de un solo uso pendientes (F0-7).
	// now es el reloj de la sesión: nil usa time.Now y las pruebas lo sustituyen.
	secrets *secretStore
	codes   *codeBook
	now     func() time.Time

	// integrationsLock es el cerrojo de connect y discover (D-05): una petición solapada responde
	// 409 integration_busy. integrationBudget es su plazo; las pruebas lo reducen.
	integrationsLock  sync.Mutex
	integrationBudget time.Duration

	// workItemLock es el cerrojo propio del alta desde un work item y de su descarte (D-08);
	// workItemBudget es su plazo (las pruebas lo reducen).
	workItemLock   sync.Mutex
	workItemBudget time.Duration

	// errLog es el destino del registro de errores internos (internal_error.go): nil escribe en
	// ui.log y las pruebas lo sustituyen. errLogMu serializa las escrituras.
	errLog   io.Writer
	errLogMu sync.Mutex
}

// NewServer inicializa el servidor HTTP y configura las rutas de la API y assets estáticos.
func NewServer(svc *Service) *Server {
	s := &Server{
		service:           svc,
		mux:               http.NewServeMux(),
		integrationBudget: defaultIntegrationBudget,
		workItemBudget:    defaultWorkItemBudget,
		secrets:           newSecretStore(defaultSecretPath),
		codes:             &codeBook{},
	}
	svc.restartFn = s.relaunchAfterUpdate
	s.registerRoutes()
	return s
}

// Router retorna el ServeMux para pruebas unitarias con httptest.
func (s *Server) Router() http.Handler {
	return s.mux
}

// handler es el servidor completo: el mux dentro de la cadena de seguridad de withHeaders, que
// valida la sesión antes de la puerta de `axiom.min_version` (withMinVersion). Lo usan serve() y
// las pruebas de seguridad; Router() se conserva sin envoltorio para el resto de pruebas.
func (s *Server) handler() http.Handler {
	return s.withHeaders(s.withMinVersion(s.mux))
}

func (s *Server) registerRoutes() {
	// 1. Endpoints de la API REST
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.mux.HandleFunc("/api/session/challenge", s.handleChallenge)
	s.mux.HandleFunc("/auth", s.handleAuth)
	s.mux.HandleFunc("/api/projects", s.handleProjects)
	s.mux.HandleFunc("/api/projects/switch", s.handleProjectsSwitch)
	s.mux.HandleFunc("/api/projects/add", s.handleProjectsAdd)
	s.mux.HandleFunc("/api/projects/init", s.handleProjectsInit)
	s.mux.HandleFunc("/api/adapters", s.handleAdapters)
	s.mux.HandleFunc("/api/agents", s.handleAgents)
	s.mux.HandleFunc("/api/agents/install", s.handleAgentsInstall)
	s.mux.HandleFunc("/api/projects/active/worktree-prefs", s.handleActiveWorktreePrefs)
	s.mux.HandleFunc("/api/fs/directories", s.handleFSDirectories)
	s.mux.HandleFunc("/api/fs/native-picker", s.handleFSNativePicker)
	s.mux.HandleFunc("/api/workspace", s.handleWorkspace)
	s.mux.HandleFunc("/api/settings", s.handleSettings)
	s.mux.HandleFunc("/api/settings/personal", s.handleSettingsPersonal)
	s.mux.HandleFunc("/api/integrations", s.handleIntegrations)
	s.mux.HandleFunc("/api/integrations/secret", s.handleIntegrationsSecret)
	s.mux.HandleFunc("/api/integrations/secret/delete", s.handleIntegrationsSecretDelete)
	s.mux.HandleFunc("/api/integrations/connect", s.handleIntegrationsConnect)
	s.mux.HandleFunc("/api/integrations/discover", s.handleIntegrationsDiscover)
	s.mux.HandleFunc("/api/integrations/change", s.handleChangeIntegrations)
	s.mux.HandleFunc("/api/integrations/start", s.handleWorkItemStart)
	s.mux.HandleFunc("/api/integrations/start/discard", s.handleWorkItemDiscard)
	s.mux.HandleFunc("/api/workspace/specs/sync-status", s.handleSpecsSyncStatus)
	s.mux.HandleFunc("/api/branch/stale", s.handleStaleWorktrees)
	s.mux.HandleFunc("/api/branch/stale/resolve", s.handleStaleWorktreeResolve)
	s.mux.HandleFunc("/api/workspace/repos/sync-status", s.handleReposSyncStatus)
	s.mux.HandleFunc("/api/workspace/repos/fetch", s.handleReposFetch)
	s.mux.HandleFunc("/api/workspace/repos/pull", s.handleReposPull)
	s.mux.HandleFunc("/api/increments", s.handleIncrements)
	s.mux.HandleFunc("/api/increments/verify", s.handleIncrementVerify)
	s.mux.HandleFunc("/api/increments/marks", s.handleIncrementMark)
	s.mux.HandleFunc("/api/increments/marks/publish", s.handleIncrementMarksPublish)
	s.mux.HandleFunc("/api/increments/gate/stop", s.handleGateStop)
	s.mux.HandleFunc("/api/increments/gate", s.handleGateRecord)
	s.mux.HandleFunc("/api/increments/gate/publish", s.handleGatePublish)
	s.mux.HandleFunc("/api/increments/migrate-cumulative", s.handleMigrateCumulative)
	s.mux.HandleFunc("/api/increments/", s.handleIncrementDetail)
	s.mux.HandleFunc("/api/explainer", s.handleExplainer)
	s.mux.HandleFunc("/api/roles", s.handleRoles)
	s.mux.HandleFunc("/api/handoffs", s.handleHandoffs)
	s.mux.HandleFunc("/api/skills", s.handleSkills)
	s.mux.HandleFunc("/api/skills/inbox", s.handleSkillsInbox)
	s.mux.HandleFunc("/api/skills/scan", s.handleSkillsScan)
	s.mux.HandleFunc("/api/skills/approve", s.handleSkillsApprove)
	s.mux.HandleFunc("/api/skills/reject", s.handleSkillsReject)
	s.mux.HandleFunc("/api/archive/specs", s.handleArchiveSpecs)
	s.mux.HandleFunc("/api/archive/specs/", s.handleArchiveSpecDetail)
	s.mux.HandleFunc("/api/archive/sync", s.handleArchiveSync)
	s.mux.HandleFunc("/api/ecosystem/doctor", s.handleEcosystemDoctor)
	s.mux.HandleFunc("/api/ecosystem/doctor/action", s.handleEcosystemDoctorAction)
	s.mux.HandleFunc("/api/ecosystem/sync", s.handleEcosystemSync)
	s.mux.HandleFunc("/api/ecosystem/upgrade", s.handleEcosystemUpgrade)
	s.mux.HandleFunc("/api/ecosystem/backups", s.handleEcosystemBackups)
	s.mux.HandleFunc("/api/ecosystem/backups/create", s.handleEcosystemBackupCreate)
	s.mux.HandleFunc("/api/ecosystem/backups/restore", s.handleEcosystemBackupRestore)
	s.mux.HandleFunc("/api/ecosystem/backups/pin", s.handleEcosystemBackupPin)
	s.mux.HandleFunc("/api/ecosystem/models", s.handleEcosystemModels)
	s.mux.HandleFunc("/api/system/version", s.handleSystemVersion)
	s.mux.HandleFunc("/api/system/version/main", s.handleSystemVersionMain)
	s.mux.HandleFunc("/api/system/update", s.handleSystemUpdate)
	s.mux.HandleFunc("/api/system/update/status", s.handleSystemUpdateStatus)
	s.mux.HandleFunc("/api/system/restart", s.handleSystemRestart)

	// Iconos PNG de la aplicación, rasterizados en Go (sin binarios en el repo).
	s.mux.HandleFunc("/icons/icon-192.png", iconHandler(192, false))
	s.mux.HandleFunc("/icons/icon-512.png", iconHandler(512, false))
	s.mux.HandleFunc("/icons/icon-maskable-512.png", iconHandler(512, true))

	// 2. Servidor de Archivos Estáticos Embebidos
	subFS, err := fs.Sub(AssetsFS, "assets")
	if err == nil {
		fileServer := http.FileServer(http.FS(subFS))
		s.mux.Handle("/", fileServer)
	} else {
		s.mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Assets embebidos no disponibles", http.StatusInternalServerError)
		})
	}
}

// ListenAndServe escucha exactamente en 127.0.0.1:port. No reasigna el puerto:
// si está ocupado devuelve un error que envuelve ErrPortInUse.
func (s *Server) ListenAndServe(port int) (int, error) {
	return s.ListenAndServeWithRetry(port, 0)
}

// ListenAndServeWithRetry es ListenAndServe con reintentos mientras el puerto siga
// ocupado, hasta retryFor. Lo usa solo el proceso que se relanza tras una
// actualización (--post-update-sync): el dashboard viejo aún está liberando el puerto
// y sondear otro rompería la URL que el navegador (o la PWA instalada) ya tiene. Con
// retryFor <= 0 no reintenta. Un fallo distinto de «puerto ocupado» no se reintenta.
// Si el puerto no queda libre a tiempo, el error envuelve ErrPortInUse.
func (s *Server) ListenAndServeWithRetry(port int, retryFor time.Duration) (int, error) {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	deadline := time.Now().Add(retryFor)
	for {
		listener, err := net.Listen("tcp", addr)
		if err == nil {
			s.serve(listener, port)
			return port, nil
		}
		if !isAddrInUse(err) {
			return 0, err
		}
		if !time.Now().Before(deadline) {
			return 0, fmt.Errorf("puerto %d: %w", port, ErrPortInUse)
		}
		time.Sleep(listenRetryInterval)
	}
}

// listenRetryInterval es la pausa entre reintentos de ListenAndServeWithRetry.
const listenRetryInterval = 100 * time.Millisecond

// serve arranca el servidor HTTP sobre un listener ya enlazado.
func (s *Server) serve(listener net.Listener, port int) {
	s.listener = listener
	s.port = listener.Addr().(*net.TCPAddr).Port

	// ReadHeaderTimeout corta las conexiones que envían las cabeceras gota a gota e IdleTimeout
	// cierra las conexiones keep-alive ociosas (F0-3).
	s.httpServer = &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		_ = s.httpServer.Serve(listener)
	}()
}

// Shutdown detiene el servidor de forma ordenada.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer != nil {
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

// Port retorna el puerto donde está escuchando el servidor.
func (s *Server) Port() int {
	return s.port
}

// Códigos de Winsock para un puerto ocupado (WSAEADDRINUSE) o reservado
// (WSAEACCES). Windows no los traduce a syscall.EADDRINUSE y su texto va
// localizado, así que se comparan por número.
const (
	wsaEAddrInUse = syscall.Errno(10048)
	wsaEAccess    = syscall.Errno(10013)
)

// isAddrInUse distingue «puerto ocupado» de otros fallos de escucha.
func isAddrInUse(err error) bool {
	if errors.Is(err, syscall.EADDRINUSE) || errors.Is(err, wsaEAddrInUse) || errors.Is(err, wsaEAccess) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "address already in use") ||
		strings.Contains(msg, "only one usage of each socket address") ||
		strings.Contains(msg, "forbidden by its access permissions")
}

// dashboardCSP es la política general de toda respuesta (prov:WEB:1, D-01): todo del propio
// origen, sin scripts ni estilos en línea, sin plugins y sin poder ser enmarcado. /api/explainer
// la sustituye por la suya (explainerCSP, RF-WEB-15) con Header().Set, de modo que sale una sola.
const dashboardCSP = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; " +
	"frame-ancestors 'none'"

// maxRequestBody es el límite global del cuerpo de cualquier petición: 1 MiB, holgado para los
// JSON del panel, que no recibe ficheros.
const maxRequestBody = 1 << 20

// isIntegrationsPath dice si la ruta es /api/integrations o cuelga de ella.
func isIntegrationsPath(path string) bool {
	return path == "/api/integrations" || strings.HasPrefix(path, "/api/integrations/")
}

// needsLocalGuard decide qué peticiones exigen Host y Origin locales (prov:WEB:2): toda la API
// con cualquier método (la lectura de /api/settings o /api/integrations también expone estado
// de integración y es el blanco del DNS rebinding) y cualquier método que mute en cualquier ruta.
// El resto (GET y HEAD de los assets estáticos) no expone nada que no sea público en el binario.
func needsLocalGuard(r *http.Request) bool {
	if strings.HasPrefix(r.URL.Path, "/api/") || isIntegrationsPath(r.URL.Path) || r.URL.Path == pathAuth || inAPISpace(r.URL.Path) {
		return true
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

// withHeaders es la cadena de seguridad única de todas las respuestas: fija las cabeceras antes
// de llamar al handler (así las llevan también los 403, 404, 405, 500, 304 y HEAD), no emite
// ninguna cabecera Access-Control-* (el dashboard es de un solo origen), rechaza con 403 las
// peticiones sin Host y Origin locales antes de leer el cuerpo y responde 405 a OPTIONS.
func (s *Server) withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", dashboardCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if isIntegrationsPath(r.URL.Path) {
			h.Set("Cache-Control", "no-store")
		}

		if needsLocalGuard(r) && !s.isLocalRequest(r) {
			s.respondJSON(w, http.StatusForbidden, map[string]string{
				"code":  "forbidden_origin",
				"error": "Petición rechazada: solo se admiten peticiones del propio dashboard",
			})
			return
		}

		if r.Method == http.MethodOptions {
			http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Toda la API exige credencial (F0-7): Host y Origin frenan al navegador ajeno, la sesión
		// frena a otros procesos y a otros usuarios de la máquina que comparten el bucle local.
		if !s.requireSession(w, r) {
			return
		}

		// Ningún endpoint recibe subidas: un cuerpo declarado mayor que maxRequestBody se rechaza
		// sin leerlo, y uno sin longitud declarada se corta al alcanzarlo (F0-3). Los handlers con
		// un límite más estricto lo siguen aplicando por encima de este.
		if r.ContentLength > maxRequestBody {
			s.respondJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
				"code":  "body_too_large",
				"error": fmt.Sprintf("El cuerpo de la petición supera %d bytes", maxRequestBody),
			})
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	projects, err := s.service.GetProjects()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "projects_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, projects)
}

func (s *Server) handleProjectsSwitch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req ProjectSwitchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	target := req.Path
	if target == "" {
		target = req.ID
	}
	if target == "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Debes especificar 'id' o 'path'"})
		return
	}

	// Si target no es un directorio físico directo, buscarlo en el Hub por ID o nombre
	if !dirExists(target) && s.service.GetHubManager() != nil {
		rec, err := s.service.GetHubManager().FindWorkspace(target)
		if err == nil && rec != nil {
			target = rec.Path
		}
	}

	ws, err := s.service.SwitchWorkspace(target)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.respondJSON(w, http.StatusOK, ws)
}

func (s *Server) handleProjectsAdd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req ProjectAddRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	if err := validateWorktreePrefs(req.WorktreeMode, req.WorktreeRoot); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	rec, err := s.service.AddProject(req)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	s.respondJSON(w, http.StatusOK, rec)
}

func (s *Server) handleProjectsInit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	// El alta escribe ficheros e instala adaptadores: solo la acepta el propio dashboard.
	if !s.isLocalRequest(r) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
		return
	}
	var req ProjectInitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}

	if err := validateWorktreePrefs(req.WorktreeMode, req.WorktreeRoot); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	res, err := s.service.InitProject(req)
	if err != nil {
		// Una configuración inválida es un error del usuario: 400 con todas las
		// violaciones, para que el modal las muestre una a una. Solo lo inesperado
		// es un 500.
		var invalid *hub.InitValidationError
		if errors.As(err, &invalid) {
			s.respondJSON(w, http.StatusBadRequest, map[string]any{
				"error":      "La configuración del proyecto no es válida.",
				"violations": invalid.Violations,
			})
			return
		}
		s.respondError(w, http.StatusInternalServerError, "project_init_failed", err)
		return
	}

	s.respondJSON(w, http.StatusOK, res)
}

// handleAdapters devuelve el catálogo de adaptadores que se pueden elegir al dar de
// alta un proyecto, con si admiten el modo workspace.
func (s *Server) handleAdapters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.respondJSON(w, http.StatusOK, map[string]any{"adapters": s.service.ListAdapters()})
}

// handleAgents devuelve los agentes del catálogo con sus tres marcas (admitido,
// detectado en el equipo e instalado en el proyecto activo). Es de solo lectura.
func (s *Server) handleAgents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.respondJSON(w, http.StatusOK, s.service.ListProjectAgents())
}

// handleAgentsInstall instala un agente en el proyecto activo (ámbito workspace).
// Escribe en el repositorio y, según el agente, en la carpeta de usuario: solo la
// acepta el propio dashboard.
func (s *Server) handleAgentsInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !s.isLocalRequest(r) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
		return
	}
	var req AgentInstallRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	resp, err := s.service.InstallProjectAgent(req.Agent)
	var rejected *AgentInstallError
	switch {
	case errors.As(err, &rejected):
		s.respondJSON(w, rejected.Status, map[string]string{"error": rejected.Error()})
	case err != nil && resp == nil:
		s.respondError(w, http.StatusInternalServerError, "agent_install_failed", err)
	case err != nil:
		// El mensaje nombra el agente; la causa (la orden que falló y por qué) queda en ui.log.
		resp.Error = s.internalErrorMessage("", "agent_install_failed", err)
		s.respondJSON(w, http.StatusInternalServerError, resp)
	default:
		s.respondJSON(w, http.StatusOK, resp)
	}
}

func (s *Server) handleFSDirectories(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	targetPath := r.URL.Query().Get("path")
	res, err := s.service.BrowseDirectories(targetPath)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, res)
}

func (s *Server) handleFSNativePicker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req NativePickerRequest
	// Un cuerpo vacío abre el selector sin carpeta inicial; un JSON mal formado es un error.
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
		return
	}

	selected, err := s.service.PickFolderNative(r.Context(), req.InitialPath)
	if err != nil {
		s.respondJSON(w, http.StatusOK, NativePickerResult{
			Canceled: true,
			Error:    err.Error(),
		})
		return
	}

	s.respondJSON(w, http.StatusOK, NativePickerResult{
		Path:     selected,
		Canceled: selected == "",
	})
}

// handleWorkspace responde `GET /api/workspace` con los metadatos del workspace y su política de
// ramas (RF-WEB-01). Es solo lectura: cualquier otro método responde 405. El único camino que
// escribe axiom.yaml es `PUT /api/settings` (RF-WEB-10), mediante internal/settings.
func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	dto, err := s.service.GetWorkspace()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "workspace_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, dto)
}

func (s *Server) handleSpecsSyncStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	dto, err := s.service.GetSpecsSyncStatus(r.Context())
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "specs_sync_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, dto)
}

func (s *Server) handleReposSyncStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.respondJSON(w, http.StatusOK, s.service.GetReposSyncStatus(r.Context()))
}

// handleReposFetch trae el remoto de los repositorios del proyecto cuyo último fetch tiene más de
// 5 minutos, o de todos si el cuerpo pide {"force": true}. Responde 200 con el estado aunque un
// fetch falle: el fallo viaja en el fetch_error de ese repositorio, nunca como error HTTP.
func (s *Server) handleReposFetch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Force bool `json:"force"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body)
	}
	s.respondJSON(w, http.StatusOK, s.service.FetchRepos(r.Context(), body.Force))
}

// handleReposPull hace pull de un repositorio identificado por el id que el propio servidor
// publicó en el estado; nunca acepta una ruta del cliente.
func (s *Server) handleReposPull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ID string `json:"id"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body)
	}
	dto, err := s.service.PullRepo(r.Context(), body.ID)
	switch {
	case errors.Is(err, ErrRepoNotFound):
		s.respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrRepoNotPullable), errors.Is(err, ErrRepoBusy):
		s.respondJSON(w, http.StatusConflict, dto)
	case err != nil && dto == nil:
		s.respondError(w, http.StatusInternalServerError, "repo_pull_failed", err)
	case err != nil:
		// El mensaje y la salida de git pueden llevar rutas: van a ui.log y la respuesta conserva el
		// estado del repositorio para repintar su fila.
		cause := fmt.Errorf("%s: %w", dto.Message, err)
		if dto.Output != "" {
			cause = fmt.Errorf("%w\nsalida de git:\n%s", cause, dto.Output)
		}
		dto.Message = s.internalErrorMessage("No se pudo actualizar el repositorio", "repo_pull_failed", cause)
		dto.Output = ""
		s.respondJSON(w, http.StatusInternalServerError, dto)
	default:
		s.respondJSON(w, http.StatusOK, dto)
	}
}
func (s *Server) handleIncrements(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, notes, err := s.service.GetIncrements()
		if err != nil {
			s.respondError(w, http.StatusInternalServerError, "increments_unreadable", err)
			return
		}
		// RF-WEB-11: los avisos informativos (cambios pendientes de archivar, worktrees desaparecidos,
		// falta de la referencia de integración) viajan en la cabecera, no en el cuerpo, que sigue
		// siendo un array. Sin avisos no hay cabecera.
		if header := notesHeader(notes); header != "" {
			w.Header().Set(notesHeaderName, header)
		}
		s.respondJSON(w, http.StatusOK, list)
	case http.MethodPost:
		var req CreateIncrementRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
			return
		}
		res, err := s.service.CreateIncrement(req)
		if err != nil {
			// RF-WEB-09: un rechazo tipado de `ensure` o de la guarda A es un 409 con su código y su
			// continuación (o, en `decision_required`, con la decisión), no un 400 genérico.
			var refusal *branch.RefusalError
			if errors.As(err, &refusal) {
				s.respondJSON(w, http.StatusConflict, conflictBody(refusal))
				return
			}
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		s.respondJSON(w, http.StatusCreated, res)
	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleIncrementVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req IncrementActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
		return
	}
	res, err := s.service.VerifyIncrement(req.Name)
	if err != nil {
		s.respondJSON(w, nameErrorStatus(err, http.StatusNotFound), map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, res)
}

func (s *Server) handleIncrementDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/api/increments/")
	name = strings.TrimSpace(name)
	if name == "" {
		http.Error(w, "Nombre de incremento requerido", http.StatusBadRequest)
		return
	}

	dto, err := s.service.GetIncrementDetail(name)
	if err != nil {
		s.respondJSON(w, nameErrorStatus(err, http.StatusNotFound), map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, dto)
}

func (s *Server) handleMigrateCumulative(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req MigrateCumulativeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	if strings.TrimSpace(req.Change) == "" || strings.TrimSpace(req.Role) == "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Campos 'change' y 'role' son requeridos"})
		return
	}

	count, err := s.service.MigrateIncompleteTasksToCumulative(req.Change, req.Role)
	if err != nil {
		// Un rechazo tipado de la guarda A es un 409 con su código y su continuación, como en el alta
		// de un cambio (RF-WEB-09); solo lo inesperado es un error interno.
		var refusal *branch.RefusalError
		if errors.As(err, &refusal) {
			s.respondJSON(w, http.StatusConflict, conflictBody(refusal))
			return
		}
		s.respondError(w, nameErrorStatus(err, http.StatusInternalServerError), "cumulative_migration_failed", err)
		return
	}

	s.respondJSON(w, http.StatusOK, map[string]interface{}{
		"migrated": count,
		"change":   req.Change,
		"role":     req.Role,
	})
}

func (s *Server) handleRoles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	change := r.URL.Query().Get("change")
	if change == "" {
		http.Error(w, "Parámetro 'change' es requerido", http.StatusBadRequest)
		return
	}

	barrier, err := s.service.GetRoleStatus(change)
	if err != nil {
		s.respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, NewBarrierDTO(barrier))
}

func (s *Server) handleHandoffs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		change := r.URL.Query().Get("change")
		if change == "" {
			http.Error(w, "Parámetro 'change' es requerido", http.StatusBadRequest)
			return
		}

		ho, err := s.service.GetHandoff(change)
		if err != nil {
			s.respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		s.respondJSON(w, http.StatusOK, NewHandoffDTO(ho))
	case http.MethodPost:
		var req CreateHandoffRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
			return
		}
		res, err := s.service.CreateHandoff(req)
		if err != nil {
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		s.respondJSON(w, http.StatusCreated, res)
	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	skills, err := s.service.GetSkills()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "skills_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, skills)
}

func (s *Server) handleSkillsInbox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	proposals, err := s.service.GetSkillsInbox()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "skills_inbox_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, proposals)
}

func (s *Server) handleSkillsScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	report, err := s.service.ScanSkills(r.Context(), req.Role, req.Offline)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "skills_scan_failed", err)
		return
	}
	s.respondJSON(w, http.StatusOK, report)
}

func (s *Server) handleSkillsApprove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Campo 'name' es requerido en el cuerpo JSON", http.StatusBadRequest)
		return
	}

	warning, err := s.service.ApproveSkill(req.Name)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	message := fmt.Sprintf("Skill '%s' aprobada e instalada con éxito", req.Name)
	if warning != "" {
		// Warning, never an error: the promotion stands (RF-SKI-04).
		message += " (aviso: " + warning + ")"
	}
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status":  "approved",
		"message": message,
	})
}

func (s *Server) handleSkillsReject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req SkillActionDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		http.Error(w, "Campo 'name' es requerido en el cuerpo JSON", http.StatusBadRequest)
		return
	}

	if err := s.service.RejectSkill(req.Name); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status":  "rejected",
		"message": fmt.Sprintf("Propuesta '%s' descartada del buzón", req.Name),
	})
}

func (s *Server) handleArchiveSpecs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	catalog, err := s.service.GetLivingSpecs(r.Context())
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "living_specs_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, catalog)
}

func (s *Server) handleArchiveSpecDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	domain := strings.TrimPrefix(r.URL.Path, "/api/archive/specs/")
	domain = strings.TrimSpace(domain)
	if domain == "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Dominio de especificación requerido"})
		return
	}
	entry, content, err := s.service.GetLivingSpecDetail(domain)
	if err != nil {
		s.respondJSON(w, nameErrorStatus(err, http.StatusNotFound), map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, http.StatusOK, map[string]interface{}{
		"entry":   entry,
		"content": content,
	})
}

func (s *Server) handleArchiveSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	report, err := s.service.SyncLivingDocs(r.Context())
	if err != nil {
		// Con un `baseline:` residual el servicio rechaza sin escribir: 409 con el
		// mensaje, que nombra el bloque retirado y la migración (RF-TOP-12).
		var retired *workspace.BaselineRetiredError
		if errors.As(err, &retired) {
			s.respondJSON(w, http.StatusConflict, map[string]string{
				"error": err.Error(),
				"code":  retired.Code(),
			})
			return
		}
		s.respondError(w, http.StatusInternalServerError, "living_docs_sync_failed", err)
		return
	}
	s.respondJSON(w, http.StatusOK, report)
}

func (s *Server) handleEcosystemDoctor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	// force=1 («Volver a diagnosticar» y tras una operación) se salta el diagnóstico guardado (F1-2).
	report, err := s.service.GetDoctorDiagnostics(r.URL.Query().Get("force") == "1")
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "doctor_failed", err)
		return
	}
	s.respondJSON(w, http.StatusOK, report)
}

// handleEcosystemDoctorAction responde POST /api/ecosystem/doctor/action {"action": "<id>"}: ejecuta
// una acción de remedio de la lista cerrada del servidor. Una acción desconocida es 400.
func (s *Server) handleEcosystemDoctorAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req DoctorActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "cuerpo no válido"})
		return
	}
	resp, err := s.service.RunDoctorAction(req.Action)
	switch {
	case errors.Is(err, ErrUnknownDoctorAction):
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrDoctorActionBusy):
		s.respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	case err != nil:
		s.respondError(w, http.StatusInternalServerError, "doctor_action_failed", err)
	default:
		s.respondJSON(w, http.StatusOK, resp)
	}
}

func (s *Server) handleEcosystemSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req EcosystemSyncRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	// El dashboard solo sincroniza el proyecto abierto: el ámbito global se pide
	// en la terminal con `axiom sync --scope global`.
	if scope := strings.TrimSpace(req.Scope); scope != "" && scope != "workspace" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "el dashboard solo sincroniza el ámbito workspace; para el global usa `axiom sync --scope global` en la terminal"})
		return
	}
	resp, err := s.service.RunSync("workspace")
	if err != nil {
		s.respondActionFailure(w, "sync_failed", resp, err)
		return
	}
	s.respondJSON(w, http.StatusOK, resp)
}

// handleEcosystemUpgrade responde POST /api/ecosystem/upgrade: arranca la cadena
// upgrade -> sync en el trabajo en segundo plano del proceso, con el canal pedido,
// y contesta enseguida (202) con su estado, como POST /api/system/update. El
// informe por fases llega en `result` de GET /api/system/update/status. Ejecutarla
// dentro de la petición superaba el WriteTimeout (15 s): el navegador perdía la
// respuesta y nadie relanzaba el dashboard si Axiom se sustituía.
func (s *Server) handleEcosystemUpgrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req EcosystemUpgradeRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	st, _ := s.service.StartEcosystemUpgrade(req.Channel)
	s.respondJSON(w, http.StatusAccepted, st)
}

func (s *Server) handleEcosystemBackups(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	backups, err := s.service.GetBackups()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "backups_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, backups)
}

func (s *Server) handleEcosystemBackupCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req BackupActionRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	item, err := s.service.CreateBackup(req.Description)
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "backup_create_failed", err)
		return
	}
	s.respondJSON(w, http.StatusCreated, item)
}

func (s *Server) handleEcosystemBackupRestore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req BackupActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Identificador de respaldo (name) requerido"})
		return
	}
	resp, err := s.service.RestoreBackup(req.Name)
	if err != nil {
		s.respondActionFailure(w, "backup_restore_failed", resp, err)
		return
	}
	s.respondJSON(w, http.StatusOK, resp)
}

// handleEcosystemBackupPin fija o suelta un respaldo (RF-UIP-03): un respaldo fijado no entra en
// la rotación. Exige el identificador y el valor de pinned.
func (s *Server) handleEcosystemBackupPin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req BackupActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" || req.Pinned == nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Identificador de respaldo (name) y valor de pinned requeridos"})
		return
	}
	item, err := s.service.SetBackupPinned(req.Name, *req.Pinned)
	switch {
	case errors.Is(err, backup.ErrBackupNotFound):
		s.respondJSON(w, http.StatusNotFound, map[string]string{"error": fmt.Sprintf("No existe el respaldo %s", req.Name)})
	case err != nil:
		s.respondError(w, http.StatusInternalServerError, "backup_pin_failed", err)
	default:
		s.respondJSON(w, http.StatusOK, item)
	}
}

// handleEcosystemModels responde GET y POST /api/ecosystem/models sobre el proyecto
// abierto (su raíz registrada, nunca el directorio actual del proceso). GET devuelve las
// asignaciones de modelo por fase de cada adaptador instalado y sus opciones. POST guarda
// las de un adaptador en el estado del proyecto y regenera sus ficheros; escribe, así que
// solo lo acepta el propio dashboard.
func (s *Server) handleEcosystemModels(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		models, err := s.service.GetModelAssignments()
		if err != nil {
			s.respondError(w, http.StatusInternalServerError, "models_unreadable", err)
			return
		}
		s.respondJSON(w, http.StatusOK, models)
	case http.MethodPost:
		if !s.isLocalRequest(r) {
			s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
			return
		}
		var req ModelsSaveRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		resp, err := s.service.SaveModelAssignments(r.Context(), req)
		var invalid *ModelsValidationError
		switch {
		case errors.As(err, &invalid):
			s.respondJSON(w, http.StatusBadRequest, map[string]any{
				"error":      "Las asignaciones de modelo no son válidas.",
				"violations": invalid.Violations,
			})
		case errors.Is(err, ErrNoProjectOpen):
			s.respondJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		case err != nil:
			s.respondError(w, http.StatusInternalServerError, "models_save_failed", err)
		default:
			s.respondJSON(w, http.StatusOK, resp)
		}
	default:
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	}
}

// decisionRequiredBody es el cuerpo del 409 de `decision_required` (RF-WEB-09): el estado con su
// etiqueta, el código y la decisión que la interfaz presenta antes de repetir la creación con `mode`.
type decisionRequiredBody struct {
	Status      string           `json:"status"`
	StatusLabel string           `json:"statusLabel"`
	Code        branch.Code      `json:"code"`
	Decision    *branch.Decision `json:"decision"`
}

// refusalBody es el cuerpo del 409 de cualquier otro rechazo de `ensure` o de la guarda A: el
// código tipado, el mensaje y la continuación ejecutable.
type refusalBody struct {
	Code         branch.Code `json:"code"`
	Error        string      `json:"error"`
	Continuation string      `json:"continuation"`
}

// conflictBody traduce un rechazo tipado al cuerpo del 409: `{status, statusLabel, code, decision}`
// para `decision_required` y `{code, error, continuation}` para el resto.
func conflictBody(refusal *branch.RefusalError) any {
	if refusal.Code == branch.CodeDecisionRequired && refusal.Decision != nil {
		status := string(branch.StatusDecisionRequired)
		return decisionRequiredBody{
			Status:      status,
			StatusLabel: branch.Label(status),
			Code:        refusal.Code,
			Decision:    refusal.Decision,
		}
	}
	return refusalBody{Code: refusal.Code, Error: refusal.Message, Continuation: refusal.Continuation}
}

// isLocalRequest protege frente a CSRF y DNS rebinding: exige que Host y, si viene, Origin sean
// el propio dashboard, con una lista cerrada de nombres (127.0.0.1, localhost y ::1, sin
// distinguir mayúsculas y con el punto final de un FQDN) en el puerto realmente enlazado. Un
// Host vacío se rechaza y cualquier otro nombre DNS también, aunque resuelva a bucle local. Sin
// servidor escuchando (puerto 0, pruebas con httptest) se acepta cualquier puerto, pero solo con
// esos nombres de host. Origin debe ser exactamente http://<host local>[:puerto], sin ruta,
// credenciales, consulta ni fragmento (rechaza «null» y https).
func (s *Server) isLocalRequest(r *http.Request) bool {
	if !s.localHostPort(r.Host) {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Opaque != "" ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return false
	}
	return s.localHostPort(u.Host)
}

// localHostPort valida un «host[:puerto]» contra la lista cerrada de nombres locales.
// net.SplitHostPort devuelve el host de «[::1]:80» sin corchetes; sin puerto, «[::1]» se
// recorta a mano.
func (s *Server) localHostPort(hostport string) bool {
	if hostport == "" {
		return false
	}
	host, port, err := net.SplitHostPort(hostport)
	if err != nil {
		host, port = strings.TrimSuffix(strings.TrimPrefix(hostport, "["), "]"), ""
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return false
	}
	return s.port == 0 || port == strconv.Itoa(s.port)
}

func (s *Server) respondJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

// notesHeaderName es la cabecera de `GET /api/increments` con los avisos informativos de los
// listados (RF-WEB-11, design D-20): un array JSON de frases en castellano.
const notesHeaderName = "X-Axiom-Notes"

// notesHeader codifica los avisos como un array JSON en ASCII: un valor de cabecera HTTP no debe
// llevar bytes fuera de ASCII, de modo que los acentos y el resto de caracteres no ASCII (también los
// de las rutas) viajan escapados como `\uXXXX`, que cualquier decodificador JSON restituye. Sin avisos
// devuelve la cadena vacía y la cabecera no se emite.
func notesHeader(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	encoded, err := json.Marshal(notes)
	if err != nil {
		return ""
	}
	var header strings.Builder
	for _, r := range string(encoded) {
		switch {
		case r < 0x7f:
			header.WriteRune(r)
		case r > 0xffff:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&header, `\u%04x\u%04x`, high, low)
		default:
			fmt.Fprintf(&header, `\u%04x`, r)
		}
	}
	return header.String()
}

// explainerCSP es la política del HTML explicativo: sin scripts, sin recursos externos y solo
// imágenes data:. Va en el handler (decisión 8 del diseño) y sustituye a dashboardCSP; lleva
// frame-ancestors 'self' en lugar de 'none' porque se enmarca en un iframe del mismo origen (F0-3).
const explainerCSP = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'"

// handleExplainer sirve GET|HEAD /api/explainer?change=<n>&kind=spec|design. La ruta del fichero
// la construye el servidor a partir del cambio y de una lista blanca de dos nombres.
func (s *Server) handleExplainer(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", explainerCSP)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	query := r.URL.Query()
	change, kind := query.Get("change"), explainer.Kind(query.Get("kind"))
	if pathsafe.Component(change) != nil || !explainer.ValidKind(kind) {
		http.Error(w, "Cambio o tipo de resumen inválidos", http.StatusBadRequest)
		return
	}
	data, err := s.service.ReadExplainer(change, kind)
	switch {
	case errors.Is(err, ErrExplainerNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	case errors.Is(err, explainer.ErrTooLarge):
		http.Error(w, "el resumen supera el límite de 5 MiB", http.StatusInternalServerError)
		return
	case err != nil:
		http.Error(w, "No se pudo leer el resumen", http.StatusInternalServerError)
		return
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

// nameErrorStatus es el código HTTP de un error de servicio: 400 cuando la causa es un nombre de
// la petición que no es un único componente de ruta (pathsafe), y fallback en cualquier otro caso.
func nameErrorStatus(err error, fallback int) int {
	if errors.Is(err, pathsafe.ErrInvalidComponent) {
		return http.StatusBadRequest
	}
	return fallback
}

// handleStaleWorktrees (GET /api/branch/stale) lista las entradas del registro local cuyo worktree ya no
// existe, con la acción que las resuelve. Solo lee ficheros.
func (s *Server) handleStaleWorktrees(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	list, err := s.service.GetStaleWorktrees()
	if err != nil {
		s.respondError(w, http.StatusInternalServerError, "stale_worktrees_unreadable", err)
		return
	}
	s.respondJSON(w, http.StatusOK, list)
}

// handleStaleWorktreeResolve (POST /api/branch/stale/resolve) resuelve una entrada obsoleta del registro
// con `done` o `ensure`, según la rama exista. El cliente solo nombra el cambio, el carril y la clase: el
// servidor localiza la entrada y decide la acción.
func (s *Server) handleStaleWorktreeResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req ResolveStaleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido: " + err.Error()})
		return
	}
	res, err := s.service.ResolveStaleWorktree(r.Context(), req)
	if err != nil {
		var refusal *branch.RefusalError
		switch {
		case errors.As(err, &refusal):
			s.respondJSON(w, http.StatusConflict, conflictBody(refusal))
		case errors.Is(err, errStaleNotFound):
			s.respondJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		default:
			s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		}
		return
	}
	s.respondJSON(w, http.StatusOK, res)
}
