package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
	"github.com/IGutierrezZ/axiom/v4/internal/upgradereport"
)

// Fases del trabajo de actualización que expone GET /api/system/update/status.
const (
	updatePhaseIdle       = "idle" // todavía no se ha lanzado ninguna actualización
	updatePhaseChecking   = "checking"
	updatePhaseUpgrading  = "upgrading"
	updatePhaseRestarting = "restarting"
	updatePhaseSyncing    = "syncing"
	updatePhaseDone       = "done"
	updatePhaseFailed     = "failed"
)

// manualUpdateHint es el comando manual que se ofrece cuando la actualización
// automática no puede completarse y la herramienta no aporta uno propio.
const manualUpdateHint = "go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest"

// manualBetaUpdateHint es el comando manual del canal beta, que instala la cabeza
// de main y no la última release.
const manualBetaUpdateHint = "go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main"

// manualUpdateHintFor devuelve el comando manual del canal al que pertenece latest:
// la comprobación beta anuncia `main@<sha>`.
func manualUpdateHintFor(latest string) string {
	if strings.HasPrefix(strings.TrimSpace(latest), "main@") {
		return manualBetaUpdateHint
	}
	return manualUpdateHint
}

// UpdateSyncSummary es el resultado de la sincronización del workspace asociada a
// la actualización. Executed es false cuando se omitió (y SkippedReason dice por qué).
type UpdateSyncSummary struct {
	Executed      bool     `json:"executed"`
	Success       bool     `json:"success"`
	SkippedReason string   `json:"skipped_reason"`
	Output        []string `json:"output,omitempty"`
	Error         string   `json:"error,omitempty"`
}

// Tipos del trabajo de actualización: qué acción lo lanzó.
const (
	updateJobKindUpdate    = "update"    // aviso de versión nueva (POST /api/system/update)
	updateJobKindRestart   = "restart"   // «Reiniciar con la última versión» (POST /api/system/restart)
	updateJobKindEcosystem = "ecosystem" // «Actualizar» de Ecosistema (POST /api/ecosystem/upgrade)
)

// UpdateJobStatus es la respuesta de GET /api/system/update/status.
type UpdateJobStatus struct {
	// Kind dice qué acción lanzó el trabajo; vacío en la sincronización posterior al
	// relanzamiento.
	Kind       string `json:"kind"`
	Phase      string `json:"phase"`
	Running    bool   `json:"running"`
	Message    string `json:"message"`
	ManualHint string `json:"manual_hint"`
	// FromVersion es la versión que servía el dashboard al lanzar el trabajo: la UI
	// espera a que el servidor responda con otra distinta para recargar.
	FromVersion string             `json:"from_version"`
	Sync        *UpdateSyncSummary `json:"sync"`
	// Result es el informe consolidado de la cadena upgrade -> sync (RF-UPD-04) de un
	// trabajo de Ecosistema; no cambia una vez guardado.
	Result *EcosystemActionResponse `json:"result,omitempty"`
}

// updateJobState guarda el único trabajo de actualización del proceso. Vive en el
// servicio, no en la petición HTTP: la actualización puede tardar más que el
// WriteTimeout del servidor y debe seguir aunque el navegador cierre la conexión.
type updateJobState struct {
	mu      sync.Mutex
	status  UpdateJobStatus
	running bool
	done    chan struct{} // se cierra al terminar el trabajo en curso
	// pendingSync: la sincronización posterior a la actualización está anunciada
	// (MarkPostUpdateSyncPending) pero aún no arrancada (StartPostUpdateSync).
	pendingSync bool
}

func (j *updateJobState) snapshot() UpdateJobStatus {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.snapshotLocked()
}

func (j *updateJobState) snapshotLocked() UpdateJobStatus {
	st := j.status
	if st.Phase == "" {
		st.Phase = updatePhaseIdle
	}
	st.Running = j.running
	if j.status.Sync != nil {
		cp := *j.status.Sync
		cp.Output = append([]string(nil), cp.Output...)
		st.Sync = &cp
	}
	return st
}

// setPhase cambia de fase sin tocar el resto del estado.
func (j *updateJobState) setPhase(phase, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status.Phase = phase
	j.status.Message = message
}

// setRestarting entra en la fase de reinicio y deja el comando manual a la vista por
// si la versión nueva no llega a arrancar.
func (j *updateJobState) setRestarting(message, manualHint string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status.Phase = updatePhaseRestarting
	j.status.Message = message
	j.status.ManualHint = manualHint
}

// setResult guarda el informe consolidado de la cadena upgrade -> sync.
func (j *updateJobState) setResult(resp *EcosystemActionResponse) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status.Result = resp
}

// finish cierra el trabajo: fase terminal (done o failed) y fin de «en curso».
func (j *updateJobState) finish(phase, message, manualHint string, sync *UpdateSyncSummary) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.status.Phase = phase
	j.status.Message = message
	j.status.ManualHint = manualHint
	if sync != nil {
		j.status.Sync = sync
	}
	j.running = false
	if j.done != nil {
		close(j.done)
		j.done = nil
	}
}

// StartUpdate arranca la actualización en segundo plano. Hay un único trabajo a la
// vez: si ya hay uno en curso (en cualquier fase no terminal) devuelve su estado y
// no lanza otro. Devuelve el estado y si se ha lanzado un trabajo nuevo.
func (s *Service) StartUpdate() (UpdateJobStatus, bool) {
	return s.startUpdateJob(false)
}

// StartRestart arranca el reinicio forzado con la última versión (RF-UPD-10): el
// mismo trabajo que StartUpdate, pero relanza el dashboard siempre, también cuando
// no hay nada que instalar. Comparte con StartUpdate el único trabajo del proceso.
func (s *Service) StartRestart() (UpdateJobStatus, bool) {
	return s.startUpdateJob(true)
}

func (s *Service) startUpdateJob(force bool) (UpdateJobStatus, bool) {
	kind := updateJobKindUpdate
	if force {
		kind = updateJobKindRestart
	}
	initial := UpdateJobStatus{Kind: kind, Phase: updatePhaseChecking, Message: "Comprobando la última versión de Axiom…"}
	return s.startJob(initial, func() { s.runUpdateJob(force) })
}

// StartEcosystemUpgrade arranca la cadena upgrade -> sync de Ecosistema (RF-UPD-04)
// en el canal pedido, en el mismo trabajo único que StartUpdate: no depende de la
// petición HTTP ni de su WriteTimeout. Si ya hay un trabajo en curso devuelve su
// estado y no lanza otro.
func (s *Service) StartEcosystemUpgrade(channel string) (UpdateJobStatus, bool) {
	channel = strings.TrimSpace(channel)
	msg := "Comprobando y actualizando herramientas…"
	if channel != "" {
		msg = fmt.Sprintf("Comprobando y actualizando herramientas en el canal %s…", channel)
	}
	initial := UpdateJobStatus{Kind: updateJobKindEcosystem, Phase: updatePhaseUpgrading, Message: msg}
	return s.startJob(initial, func() {
		s.runEcosystemUpgradeJob(manualHintForChannel(channel), func() (*EcosystemActionResponse, error) { return s.RunUpgradeSequence(channel) })
	})
}

// startJob lanza run como el único trabajo del proceso, con initial como estado de
// partida. Devuelve el estado y si se ha lanzado un trabajo nuevo.
func (s *Service) startJob(initial UpdateJobStatus, run func()) (UpdateJobStatus, bool) {
	j := &s.update
	j.mu.Lock()
	if j.running {
		st := j.snapshotLocked()
		j.mu.Unlock()
		return st, false
	}
	j.running = true
	j.done = make(chan struct{})
	initial.FromVersion = s.versions.current()
	j.status = initial
	st := j.snapshotLocked()
	j.mu.Unlock()

	go run()
	return st, true
}

// UpdateStatus devuelve el estado del trabajo de actualización.
func (s *Service) UpdateStatus() UpdateJobStatus {
	return s.update.snapshot()
}

// runUpdateJob es el cuerpo del trabajo: comprobar, actualizar y, si el binario
// no se ha reemplazado, sincronizar. Nunca propaga un pánico: lo convierte en una
// fase failed con el comando manual, y el dashboard sigue sirviendo.
//
// Con force (reinicio forzado, RF-UPD-10) el dashboard se relanza siempre que no
// falle la instalación: también al día, con una compilación de desarrollo o si la
// comprobación de la última versión falla, porque reiniciar sigue cargando el
// binario instalado.
func (s *Service) runUpdateJob(force bool) {
	j := &s.update
	defer func() {
		if r := recover(); r != nil {
			j.finish(updatePhaseFailed, fmt.Sprintf("La actualización se interrumpió: %v", r), manualUpdateHint, nil)
		}
	}()

	// 1. Comprobar. El trabajo no depende del contexto de la petición.
	info := s.versions.Get(context.Background(), true)
	switch {
	case info.Status == versionStatusUpdateAvailable:
	case info.Status == versionStatusRestartRequired || force:
		// El binario instalado ya no es el de este proceso y no hay nada más reciente
		// que instalar, o el reinicio es forzado: basta con relanzar el dashboard.
		s.restartWithInstalled(info)
		return
	case info.Status == versionStatusUpToDate:
		j.finish(updatePhaseDone, "Axiom ya está en la última release publicada. Para traer lo último de main, usa «Buscar en main» en Ecosistema.", "", nil)
		return
	case info.Status == versionStatusDevBuild:
		j.finish(updatePhaseDone, "Esta es una compilación de desarrollo: no se actualiza automáticamente.", "", nil)
		return
	default:
		j.finish(updatePhaseFailed, "No se pudo comprobar si hay una versión nueva.", manualUpdateHint, nil)
		return
	}

	// 2. Actualizar con la misma cadena que el botón de Ecosistema (upgrade -> sync),
	// en el canal estable: el aviso anuncia releases y esto instala lo anunciado.
	from := info.Current
	if info.Installed != "" {
		from = info.Installed
	}
	j.setPhase(updatePhaseUpgrading, fmt.Sprintf("Actualizando Axiom de %s a %s…", from, info.Latest))
	resp, err := s.RunUpgradeSequence(update.ChannelStable)
	if err != nil || resp == nil || resp.Phases == nil {
		msg := "La actualización no produjo resultado."
		if err != nil {
			msg = err.Error()
		}
		j.finish(updatePhaseFailed, msg, manualUpdateHintFor(info.Latest), nil)
		return
	}
	upgrade := resp.Phases.Upgrade
	if !upgrade.Success {
		msg := upgrade.Error
		if msg == "" {
			msg = resp.Message
		}
		j.finish(updatePhaseFailed, msg, hintOrDefault(upgrade.ManualHint, info.Latest), nil)
		return
	}
	// «skipped»: la herramienta propia terminó en un relevo manual y no se reemplazó.
	if upgrade.Status == upgradereport.StatusSkipped && !upgrade.RestartRequired {
		j.finish(updatePhaseFailed, "Axiom no se pudo actualizar automáticamente.", hintOrDefault(upgrade.ManualHint, info.Latest), nil)
		return
	}

	sync := summarizeUpdateSync(resp.Phases.Sync)
	if upgrade.RestartRequired {
		// El binario en disco ya es el nuevo; este proceso sigue siendo el viejo y no
		// sincroniza (ResolveSyncSkip): lo hará el proceso nuevo tras relanzarse.
		// Si el relanzamiento falla, la UI ya tiene el comando manual.
		j.setRestarting("Axiom se ha actualizado. Reiniciando el dashboard con la versión nueva…", manualRelaunchHint(s.getRootPath()))
		s.afterSelfUpgrade(sync)
		return
	}
	if force {
		// El binario propio no se ha reemplazado, pero el reinicio es lo pedido.
		s.restartWithInstalled(info)
		return
	}
	j.finish(updatePhaseDone, resp.Message, "", sync)
}

// runEcosystemUpgradeJob es el cuerpo del trabajo de Ecosistema: la cadena upgrade
// -> sync completa que ejecuta run (en el canal o a la versión pedidos), con el
// informe consolidado en Result; manualHint es la orden manual si falla. Si Axiom
// se ha sustituido, relanza el dashboard como el reinicio de la barra lateral y el
// proceso nuevo sincroniza el workspace al arrancar.
func (s *Service) runEcosystemUpgradeJob(manualHint string, run func() (*EcosystemActionResponse, error)) {
	j := &s.update
	defer func() {
		if r := recover(); r != nil {
			j.finish(updatePhaseFailed, fmt.Sprintf("La actualización se interrumpió: %v", r), manualHint, nil)
		}
	}()

	resp, err := run()
	j.setResult(resp)
	if resp == nil || resp.Phases == nil {
		msg := "La actualización no produjo resultado."
		if err != nil {
			msg = err.Error()
		}
		j.finish(updatePhaseFailed, msg, manualHint, nil)
		return
	}
	upgrade := resp.Phases.Upgrade
	sync := summarizeUpdateSync(resp.Phases.Sync)
	if upgrade.RestartRequired {
		j.setRestarting("Axiom se ha actualizado. Reiniciando el dashboard con la versión nueva…", manualRelaunchHint(s.getRootPath()))
		s.afterSelfUpgrade(sync)
		return
	}
	if !resp.Success {
		msg := resp.Error
		if msg == "" {
			msg = resp.Message
		}
		hint := upgrade.ManualHint
		if hint == "" {
			hint = manualHint
		}
		j.finish(updatePhaseFailed, msg, hint, sync)
		return
	}
	j.finish(updatePhaseDone, resp.Message, upgrade.ManualHint, sync)
}

// manualHintForChannel es la orden manual del canal pedido en Ecosistema.
func manualHintForChannel(channel string) string {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "main", "beta", "nightly":
		return manualBetaUpdateHint
	default:
		return manualUpdateHint
	}
}

// afterSelfUpgrade se ejecuta cuando el binario propio ya se ha reemplazado. El
// servidor registra restartFn (relaunchAfterUpdate); sin servidor no hay a quién
// relanzar y se pide el reinicio manual.
func (s *Service) afterSelfUpgrade(sync *UpdateSyncSummary) {
	if s.restartFn != nil {
		s.restartFn(sync)
		return
	}
	s.update.finish(updatePhaseDone, "Axiom se ha actualizado. Reinicia el dashboard para usar la versión nueva.", "", sync)
}

// restartWithInstalled relanza el dashboard con el binario instalado, sin
// instalar nada. El proceso nuevo sincroniza el workspace al arrancar
// (--post-update-sync).
func (s *Service) restartWithInstalled(info VersionInfo) {
	msg := "Reiniciando el dashboard con el binario instalado…"
	if info.Installed != "" && info.Installed != info.Current {
		msg = fmt.Sprintf("El binario instalado (%s) es distinto del que sirve el dashboard (%s). Reiniciando con el instalado…", info.Installed, info.Current)
	}
	s.update.setRestarting(msg, manualRelaunchHint(s.getRootPath()))
	s.afterSelfUpgrade(nil)
}

// hintOrDefault devuelve la pista de la herramienta o, sin ella, el comando
// manual del canal de latest.
func hintOrDefault(hint, latest string) string {
	if hint != "" {
		return hint
	}
	return manualUpdateHintFor(latest)
}

func summarizeUpdateSync(p SyncPhaseReport) *UpdateSyncSummary {
	return &UpdateSyncSummary{
		Executed:      p.Executed,
		Success:       p.Success,
		SkippedReason: p.SkippedReason,
		Output:        p.Output,
		Error:         p.Error,
	}
}

// handleSystemUpdate responde POST /api/system/update: arranca el trabajo (o
// devuelve el que ya está en curso) y contesta enseguida, sin esperar a que termine.
func (s *Server) handleSystemUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !s.isLocalRequest(r) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
		return
	}
	st, _ := s.service.StartUpdate()
	s.respondJSON(w, http.StatusAccepted, st)
}

// handleSystemRestart responde POST /api/system/restart: el reinicio forzado con la
// última versión (RF-UPD-10). Como la actualización, solo lo admite el propio
// dashboard y contesta enseguida con el estado del trabajo.
func (s *Server) handleSystemRestart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !s.isLocalRequest(r) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
		return
	}
	st, _ := s.service.StartRestart()
	s.respondJSON(w, http.StatusAccepted, st)
}

// handleSystemUpdateStatus responde GET /api/system/update/status.
func (s *Server) handleSystemUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.respondJSON(w, http.StatusOK, s.service.UpdateStatus())
}

// manualSyncHint es el comando manual cuando la sincronización posterior falla.
const manualSyncHint = "axiom sync --scope workspace"

// StartPostUpdateSync lo llama el proceso relanzado tras una actualización
// (`axiom ui --post-update-sync`): sincroniza el workspace abierto con los assets del
// binario NUEVO, que es lo que el proceso viejo no podía hacer (ResolveSyncSkip).
//
// Deja el estado en `syncing` de forma síncrona (la UI que recarga lo ve ya) y
// ejecuta la sincronización en segundo plano. El proceso NO tiene el workspace como
// directorio de trabajo (runUI lo deja en un directorio neutro, ServerWorkDir): la raíz
// sincronizada es la de --path (getRootPath), que RunSync pasa como parámetro al
// sync (sin os.Chdir: el directorio del proceso no cambia). Un POST /api/system/update
// durante la sincronización devuelve este mismo trabajo en lugar de lanzar otro. Si ya
// hay un trabajo en curso no hace nada.
func (s *Service) StartPostUpdateSync() {
	j := &s.update
	j.mu.Lock()
	if j.pendingSync {
		j.pendingSync = false
		j.mu.Unlock()
		go s.runPostUpdateSync()
		return
	}
	if j.running {
		j.mu.Unlock()
		return
	}
	j.running = true
	j.done = make(chan struct{})
	j.status = UpdateJobStatus{Phase: updatePhaseSyncing, Message: "Sincronizando el workspace con la versión nueva de Axiom…"}
	j.mu.Unlock()

	go s.runPostUpdateSync()
}

// MarkPostUpdateSyncPending anuncia la sincronización posterior a la actualización
// (estado `syncing`) sin ejecutarla todavía. Se llama antes de enlazar el puerto para
// que la UI nunca vea «idle»; la sincronización real la arranca StartPostUpdateSync
// una vez enlazado, de modo que un fallo de enlace (os.Exit) no la corte a medias.
func (s *Service) MarkPostUpdateSyncPending() {
	j := &s.update
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.running {
		return
	}
	j.running = true
	j.pendingSync = true
	j.done = make(chan struct{})
	j.status = UpdateJobStatus{Phase: updatePhaseSyncing, Message: "Sincronizando el workspace con la versión nueva de Axiom…"}
}

func (s *Service) runPostUpdateSync() {
	j := &s.update
	defer func() {
		if r := recover(); r != nil {
			j.finish(updatePhaseFailed, fmt.Sprintf("La sincronización se interrumpió: %v", r), manualSyncHint, nil)
		}
	}()

	version := s.versions.current()
	// Sin axiom.yaml propio ni puntero .axiom-workspace no hay workspace de Axiom que sincronizar:
	// el ámbito workspace escribe en la carpeta, y no se hace en un directorio cualquiera. La regla
	// es la del hub, así que la maestra de un multirepo se sincroniza (H-61).
	if !hub.IsConfiguredAt(s.getRootPath()) {
		j.finish(updatePhaseDone, fmt.Sprintf("Axiom se ha actualizado a %s. La carpeta abierta no es un workspace de Axiom: no hay nada que sincronizar.", version), "",
			&UpdateSyncSummary{SkippedReason: "no-workspace"})
		return
	}

	resp, err := s.RunSync("workspace")
	if err != nil || resp == nil {
		msg := "La sincronización no produjo resultado."
		if err != nil {
			msg = err.Error()
		}
		j.finish(updatePhaseFailed, "Axiom se ha actualizado, pero la sincronización del workspace falló: "+msg, manualSyncHint,
			&UpdateSyncSummary{Executed: true, Error: msg})
		return
	}
	sync := &UpdateSyncSummary{Executed: true, Success: resp.Success, Output: resp.Output, Error: resp.Error}
	if !resp.Success {
		j.finish(updatePhaseFailed, "Axiom se ha actualizado, pero la sincronización del workspace falló: "+resp.Error, manualSyncHint, sync)
		return
	}
	j.finish(updatePhaseDone, fmt.Sprintf("Axiom se ha actualizado a %s y el workspace está sincronizado.", version), "", sync)
}
