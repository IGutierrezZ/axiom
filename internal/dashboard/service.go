package dashboard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/acceptancetests"
	"github.com/IGutierrezZ/axiom/v3/internal/app"
	"github.com/IGutierrezZ/axiom/v3/internal/autoskill"
	"github.com/IGutierrezZ/axiom/v3/internal/backup"
	"github.com/IGutierrezZ/axiom/v3/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v3/internal/cli"
	"github.com/IGutierrezZ/axiom/v3/internal/components/sdd"
	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
	"github.com/IGutierrezZ/axiom/v3/internal/explainer"
	"github.com/IGutierrezZ/axiom/v3/internal/handoff"
	"github.com/IGutierrezZ/axiom/v3/internal/hub"
	"github.com/IGutierrezZ/axiom/v3/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v3/internal/livingdoc"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
	"github.com/IGutierrezZ/axiom/v3/internal/multirole"
	"github.com/IGutierrezZ/axiom/v3/internal/pathsafe"
	"github.com/IGutierrezZ/axiom/v3/internal/sddstatus"
	"github.com/IGutierrezZ/axiom/v3/internal/skillregistry"
	"github.com/IGutierrezZ/axiom/v3/internal/system"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// Service provee la lógica de lectura y agregación del estado de Axiom.
type Service struct {
	mu       sync.RWMutex
	rootPath string
	// modelsMu serializa los guardados de modelos por fase: cada uno lee el estado del
	// proyecto, lo cambia y regenera ficheros.
	modelsMu sync.Mutex
	// agentsMu serializa las instalaciones de agentes desde el dashboard: cada una
	// lee y reescribe el estado del proyecto y regenera su configuración.
	agentsMu sync.Mutex
	// opMu serializa las operaciones de ecosistema que escriben o tardan (sync y las
	// acciones de remedio del Doctor): dos nunca se solapan.
	opMu sync.Mutex
	// settingsMu serializa los PUT de /api/settings: cada uno lee axiom.yaml, lo valida y lo
	// reemplaza, y la revisión solo detecta ediciones ajenas al proceso.
	settingsMu       sync.Mutex
	hubManager       *hub.Manager
	hubDetector      *hub.Detector
	autoskillManager *autoskill.Manager
	livingdocService *livingdoc.Service

	// versions comprueba la última versión publicada de Axiom (caché con TTL).
	versions *versionChecker

	// update es el único trabajo de actualización del proceso (update_job.go).
	update updateJobState

	// restartFn lo registra el Server: relanza el dashboard tras autoactualizarse.
	restartFn func(sync *UpdateSyncSummary)

	// instance identifica este proceso servidor: la UI recarga cuando responde otro,
	// aunque la versión no cambie (RF-UPD-10).
	instance string

	// marksMu protege marksPub; marksLocks es el cerrojo por cambio compartido entre marcar y
	// publicar (D7) y marksClock el reloj inyectable de las marcas (service_marks.go).
	marksMu    sync.Mutex
	marksPub   MarksPublisher
	marksLocks sync.Map
	marksClock marksClockState

	// gatesMu protege gatesGW, la pasarela inyectada de puertas (gates_port.go); gatesLocks es el
	// cerrojo por cambio compartido entre registrar y publicar una puerta (service_gates.go).
	gatesMu    sync.Mutex
	gatesGW    GatesGateway
	gatesLocks sync.Map

	// integrationsMu protege integrationsGW, la pasarela inyectada de integraciones (integrations_port.go).
	integrationsMu sync.Mutex
	integrationsGW IntegrationsGateway

	// Sondeo del panel (poll_cache.go, F1-2): una sola ejecución compartida por fuente y proyecto, y
	// la caché de la evaluación de cada carpeta de cambio. Sus valores cero están listos para usarse.
	incrementsFlight flight[incrementsListing]
	syncFlight       flight[*SpecsSyncStatusDTO]
	inboxFlight      flight[[]SkillProposalDTO]
	inspections      inspectionCache
	// listing es la caché del motor para los worktrees ODD y los pendientes de archivar.
	listing engine.ListingCache

	// El Doctor (doctor_cache.go): una ejecución compartida, su resultado durante doctorCacheTTL y
	// las costuras de las pruebas, doctorRun (nil ejecuta el doctor real) y doctorNow (nil, time.Now).
	doctorFlight flight[*DoctorReport]
	doctorCache  doctorCache
	doctorRun    func(root string) (*DoctorReport, error)
	doctorNow    func() time.Time
}

// incrementsListing es el resultado de una ronda del listado de incrementos: la lista y los avisos.
type incrementsListing struct {
	list  []IncrementSummaryDTO
	notes []string
}

// NewService crea una nueva instancia del servicio para el workspace dado.
func NewService(rootPath string) *Service {
	if rootPath == "" {
		rootPath = "."
	}
	absRoot, err := filepath.Abs(rootPath)
	if err == nil {
		rootPath = absRoot
	}

	hubMgr, _ := hub.NewManager("")
	hubDet := hub.NewDetector()

	s := &Service{
		rootPath:         rootPath,
		hubManager:       hubMgr,
		hubDetector:      hubDet,
		autoskillManager: newAutoskillManager(rootPath),
		livingdocService: livingdoc.NewService(rootPath, nil, nil),
		versions:         newVersionChecker(),
		instance:         newServerInstance(),
	}

	// Si el directorio tiene axiom.yaml y tenemos hubManager, auto-registrarlo (solo si no es un worktree)
	if hubMgr != nil && !hub.IsGitWorktree(rootPath) && fileExists(filepath.Join(rootPath, "axiom.yaml")) {
		_, _ = hubMgr.Register(rootPath, filepath.Base(rootPath), "monorepo-embedded")
	}

	return s
}

// NewServiceWithHub instancia el servicio inyectando explícitamente el gestor de Hub.
func NewServiceWithHub(rootPath string, hubMgr *hub.Manager) *Service {
	if rootPath == "" {
		rootPath = "."
	}
	absRoot, err := filepath.Abs(rootPath)
	if err == nil {
		rootPath = absRoot
	}

	hubDet := hub.NewDetector()
	return &Service{
		rootPath:         rootPath,
		hubManager:       hubMgr,
		hubDetector:      hubDet,
		autoskillManager: newAutoskillManager(rootPath),
		livingdocService: livingdoc.NewService(rootPath, nil, nil),
		versions:         newVersionChecker(),
		instance:         newServerInstance(),
	}
}

func (s *Service) getRootPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rootPath
}

// planningRoot devuelve el planning home de los cambios y del catálogo
// (`<planning home>/changes`, `<planning home>/specs`). Resuelve
// workspace.Locate desde la ruta registrada en cada llamada, sin guardar el
// resultado: el servicio vive mucho tiempo y la ruta registrada puede cambiar
// (SwitchWorkspace) o el espacio de trabajo cambiar en disco (RF-PLH-10, D-07).
// `rootPath` sigue siendo la ruta registrada en el Hub: en la topología canónica,
// la carpeta maestra, que no es el repositorio de especificaciones.
func (s *Service) planningRoot() (string, error) {
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		return "", err
	}
	return loc.PlanningHome, nil
}

// displayPath devuelve path relativa a la ruta registrada, con barras normales,
// o la ruta absoluta si queda fuera de ella.
func (s *Service) displayPath(path string) string {
	rel, err := filepath.Rel(s.getRootPath(), path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

// GetWorkspace obtiene la información del espacio de trabajo y su estado de cumplimiento.
func (s *Service) GetWorkspace() (*WorkspaceDTO, error) {
	curPath := s.getRootPath()
	configPath := filepath.Join(curPath, "axiom.yaml")

	cfg, err := workspace.LoadConfig(configPath)
	if err != nil {
		// Proyecto sin axiom.yaml: proveer información descriptiva para el Zero-Config Welcome
		detected, _ := s.hubDetector.Detect(curPath)
		policy, repositories := branchPolicyView(nil)
		return &WorkspaceDTO{
			Name:         filepath.Base(curPath),
			Topology:     "unconfigured",
			Root:         curPath,
			Roles:        make(map[string]RoleMeta),
			Compliant:    false,
			Message:      "Este proyecto aún no cuenta con un archivo axiom.yaml configurado.",
			IsConfigured: false,
			DetectedTech: detected,
			BranchPolicy: policy,
			Repositories: repositories,
		}, nil
	}

	valReport, valErr := workspace.Validate(workspace.DefaultFS(), cfg, curPath)
	compliant := (valErr == nil && valReport != nil && valReport.Valid)
	message := "Workspace conforme con la topología declarada"
	if !compliant {
		if valErr != nil {
			message = valErr.Error()
		} else if valReport != nil && len(valReport.Errors) > 0 {
			message = strings.Join(valReport.Errors, "; ")
		}
	}

	rolesMap := make(map[string]RoleMeta)
	for id, r := range cfg.Roles {
		var repoPaths []string
		for _, repo := range r.Repositories {
			repoPaths = append(repoPaths, repo.Path)
		}

		// El rol sin gate_policy declarado es bloqueante (valor por defecto de multirole).
		gatePolicy := strings.TrimSpace(r.GatePolicy)
		if gatePolicy == "" {
			gatePolicy = "blocking"
		}
		rolesMap[id] = RoleMeta{
			Name:         r.Name,
			GatePolicy:   gatePolicy,
			Repositories: repoPaths,
			Tech:         r.Tech,
		}
	}

	policy, repositories := branchPolicyView(cfg)
	return &WorkspaceDTO{
		Name:            cfg.Workspace.Name,
		Topology:        string(cfg.Workspace.Topology),
		SpecsRepository: cfg.Workspace.SpecsRepository,
		Root:            curPath,
		Roles:           rolesMap,
		Compliant:       compliant,
		Message:         message,
		IsConfigured:    true,
		BranchPolicy:    policy,
		Repositories:    repositories,
	}, nil
}

// GetIncrements escanea y lista los incrementos activos y archivados. Agrega a los del checkout
// principal los cambios activos de los worktrees registrados (RF-WEB-11): si uno figura en ambos
// sitios, prevalece el del worktree. Marca como `pendingArchive` los cambios activos ya presentes en la
// rama de integración (RF-BRA-21). Además del listado devuelve los avisos informativos que viajan en la
// cabecera `X-Axiom-Notes`: los cambios pendientes de archivar, los worktrees desaparecidos y la falta de
// la referencia de integración. Ninguno es un error ni bloquea el listado.
//
// Las peticiones simultáneas del mismo proyecto comparten una sola ejecución (F1-2): el resultado es
// compartido y quien lo recibe no lo modifica.
func (s *Service) GetIncrements() ([]IncrementSummaryDTO, []string, error) {
	root := s.getRootPath()
	listing, err := s.incrementsFlight.do(root, func() (incrementsListing, error) {
		list, notes, err := s.listIncrements(root)
		return incrementsListing{list: list, notes: notes}, err
	})
	return listing.list, listing.notes, err
}

// listIncrements calcula el listado de incrementos del proyecto con raíz rootPath. Reutiliza la
// evaluación de las carpetas que no cambiaron desde la ronda anterior (inspectionCache).
func (s *Service) listIncrements(rootPath string) ([]IncrementSummaryDTO, []string, error) {
	var list []IncrementSummaryDTO
	loc, err := workspace.Locate(rootPath)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	inspect := func(path, name, kind string) IncrementSummaryDTO {
		return s.inspections.summary(path, name, kind, seen, func() IncrementSummaryDTO {
			return s.inspectIncrement(path, name, kind)
		})
	}
	root := loc.PlanningHome
	registered, registryNotes := registeredIncrements(loc)

	// 1. Escanear cambios activos en <planning home>/changes/; los que viven en un worktree se
	// leen de él, no del checkout principal.
	activeDir := filepath.Join(root, "changes")
	if entries, err := os.ReadDir(activeDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() || e.Name() == "archive" || e.Name() == "e2e-cumulative" {
				continue
			}
			if _, inWorktree := registered[e.Name()]; inWorktree {
				continue
			}
			incPath := filepath.Join(activeDir, e.Name())
			summary := inspect(incPath, e.Name(), "active")
			list = append(list, summary)
		}
	}
	for name, change := range registered {
		summary := inspect(change.ChangeRoot, name, "active")
		summary.WorktreePath = change.WorktreeRoot
		summary.Branch = change.Branch
		list = append(list, summary)
	}

	// Cambios pendientes de archivar: informativos, sin error ni bloqueo.
	var notes []string
	branches := s.listingEngine()
	pending, pendingNotes := branches.PendingArchive(context.Background(), loc)
	if len(pending) > 0 {
		pendingSet := make(map[string]bool, len(pending))
		for _, change := range pending {
			pendingSet[change.Change] = true
		}
		for i := range list {
			list[i].PendingArchive = pendingSet[list[i].Name]
		}
		notes = append(notes, pendingArchiveNote(pending))
	}
	notes = append(notes, registryNotes...)
	notes = append(notes, pendingNotes...)

	// Features ODD: las activas de los worktrees (detectadas por contenido) y, como archivadas, las
	// del checkout principal. El aviso de «worktree ya integrado» viaja con los demás.
	oddList, oddNotes := oddIncrements(branches, loc)
	list = append(list, oddList...)
	for _, note := range oddNotes {
		if !slices.Contains(notes, note) {
			notes = append(notes, note)
		}
	}

	// 2. Escanear cambios archivados en <planning home>/changes/archive/
	archiveDir := filepath.Join(root, "changes", "archive")
	if entries, err := os.ReadDir(archiveDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			incPath := filepath.Join(archiveDir, e.Name())
			summary := inspect(incPath, e.Name(), "archived")
			list = append(list, summary)
		}
	}

	// Ordenar: activos primero, luego archivados en orden inverso
	sort.Slice(list, func(i, j int) bool {
		if list[i].Type != list[j].Type {
			return list[i].Type == "active"
		}
		return list[i].Name > list[j].Name
	})
	s.inspections.retain(seen)

	return list, notes, nil
}

func (s *Service) inspectIncrement(path, name, kind string) IncrementSummaryDTO {
	phase := "explore"
	date := ""

	// Extraer fecha de archivo si sigue el patrón YYYY-MM-DD-...
	parts := strings.SplitN(name, "-", 4)
	if len(parts) >= 4 && len(parts[0]) == 4 && len(parts[1]) == 2 && len(parts[2]) == 2 {
		date = fmt.Sprintf("%s-%s-%s", parts[0], parts[1], parts[2])
	}

	hasProposal := fileExists(filepath.Join(path, "proposal.md"))
	hasSpec := fileExists(filepath.Join(path, "spec.md"))
	if !hasSpec && dirExists(filepath.Join(path, "specs")) {
		if entries, err := os.ReadDir(filepath.Join(path, "specs")); err == nil && len(entries) > 0 {
			hasSpec = true
		}
	}
	hasDesign := fileExists(filepath.Join(path, "design.md"))
	hasTasks := fileExists(filepath.Join(path, "tasks.md"))
	hasVerify := fileExists(filepath.Join(path, "verify-report.md"))
	hasArchive := fileExists(filepath.Join(path, "archive-report.md"))

	// Detección exhaustiva de archivos de tareas y progreso por rol
	roleTaskFiles := make(map[string]string)
	if entries, err := os.ReadDir(path); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			nm := e.Name()
			if nm != "tasks.md" && strings.HasPrefix(nm, "tasks.") && strings.HasSuffix(nm, ".md") {
				hasTasks = true
				role := strings.TrimSuffix(strings.TrimPrefix(nm, "tasks."), ".md")
				if role != "" {
					roleTaskFiles[role] = filepath.Join(path, nm)
				}
			}
		}
	}

	tasksTotal, tasksCompleted, pct := 0, 0, 0
	if fileExists(filepath.Join(path, "tasks.md")) {
		if data, err := os.ReadFile(filepath.Join(path, "tasks.md")); err == nil {
			prog := multirole.CountTasks(string(data))
			tasksTotal += prog.Total
			tasksCompleted += prog.Completed
		}
	}
	for _, fPath := range roleTaskFiles {
		if data, err := os.ReadFile(fPath); err == nil {
			prog := multirole.CountTasks(string(data))
			tasksTotal += prog.Total
			tasksCompleted += prog.Completed
		}
	}
	if tasksTotal > 0 {
		pct = int((float64(tasksCompleted) / float64(tasksTotal)) * 100.0)
	}

	if kind == "archived" || hasArchive {
		phase = "archive"
	} else if hasVerify {
		phase = "verify"
	} else if hasTasks {
		phase = "apply"
	} else if hasDesign {
		phase = "tasks"
	} else if hasSpec {
		phase = "design"
	} else if hasProposal {
		phase = "spec"
	}

	// Roles asignados y resolución de pendientes (ODD-2.1 y ODD-2.2)
	var assignedRoles []string
	k, _ := kickoff.Load(path)
	if k != nil && len(k.Config.Roles) > 0 {
		for _, r := range k.Config.Roles {
			assignedRoles = append(assignedRoles, r.Role)
		}
	} else if hasDesign {
		if data, err := os.ReadFile(filepath.Join(path, "design.md")); err == nil {
			if dRoles, err2 := multirole.ParseRolesMarkdown(string(data)); err2 == nil {
				for _, r := range dRoles {
					assignedRoles = append(assignedRoles, r.Role)
				}
			}
		}
	}
	if len(assignedRoles) == 0 && len(roleTaskFiles) > 0 {
		for r := range roleTaskFiles {
			assignedRoles = append(assignedRoles, r)
		}
	}
	if len(assignedRoles) == 0 {
		assignedRoles = []string{"fullstack"}
	}

	ledger, _ := kickoff.LoadGates(path)
	isCheckpointed := (k != nil && k.Config.ExecutionStyle == kickoff.ExecutionCheckpointed)

	var pendingRoles []string
	if kind == "active" && hasDesign {
		for _, role := range assignedRoles {
			rolePending := false
			tFile, hasTFile := roleTaskFiles[role]
			if !hasTFile && role == "fullstack" && fileExists(filepath.Join(path, "tasks.md")) {
				tFile = filepath.Join(path, "tasks.md")
				hasTFile = true
			}

			if !hasTFile {
				rolePending = true
			} else if data, err := os.ReadFile(tFile); err == nil {
				prog := multirole.CountTasks(string(data))
				if prog.Pending > 0 || prog.Total == 0 {
					rolePending = true
				}
			}

			// Verificación de reporte por rol en entornos multi-rol
			if len(assignedRoles) > 1 || (len(assignedRoles) == 1 && assignedRoles[0] != "fullstack") {
				vFile := filepath.Join(path, fmt.Sprintf("verify-report.%s.md", role))
				if !fileExists(vFile) {
					rolePending = true
				} else if data, err := os.ReadFile(vFile); err == nil {
					if !strings.Contains(strings.ToLower(string(data)), "verdict: pass") {
						rolePending = true
					}
				}
			}

			// Verificación de compuerta role-apply si el flujo es con paradas (checkpointed)
			if isCheckpointed {
				gateKey := kickoff.RoleApplyGate(role)
				approved := false
				for i := len(ledger.Records) - 1; i >= 0; i-- {
					if ledger.Records[i].Gate == gateKey {
						if ledger.Records[i].Decision == kickoff.DecisionApproved {
							approved = true
						}
						break
					}
				}
				if !approved {
					rolePending = true
				}
			}

			if rolePending {
				pendingRoles = append(pendingRoles, role)
			}
		}
	}

	pendingSpec := (kind == "active" && !hasSpec && (hasProposal || phase == "explore" || phase == "spec"))
	readyForDesign := (kind == "active" && hasSpec && !hasDesign)
	waitingRoles := (kind == "active" && hasDesign && len(pendingRoles) > 0)
	readyForGlobalVerify := (kind == "active" && hasDesign && hasTasks && len(pendingRoles) == 0 && !hasVerify && !hasArchive)
	readyForArchive := (kind == "active" && hasVerify && !hasArchive)

	isBug := false
	changeType := "feature"
	lowerName := strings.ToLower(name)
	if strings.Contains(lowerName, "fix") || strings.Contains(lowerName, "bug") || strings.Contains(lowerName, "hotfix") || strings.Contains(lowerName, "defecto") {
		isBug = true
		changeType = "fix"
	}
	if hasProposal {
		if pData, err := os.ReadFile(filepath.Join(path, "proposal.md")); err == nil {
			pLower := strings.ToLower(string(pData))
			if strings.Contains(pLower, "type: fix") || strings.Contains(pLower, "tipo: fix") || strings.Contains(pLower, "tipo: corrección") || strings.Contains(pLower, "tipo: defecto") {
				isBug = true
				changeType = "fix"
			}
		}
	}

	return IncrementSummaryDTO{
		Name:                 name,
		Type:                 kind,
		Phase:                phase,
		TasksTotal:           tasksTotal,
		TasksCompleted:       tasksCompleted,
		ProgressPct:          pct,
		Date:                 date,
		PendingSpec:          pendingSpec,
		ReadyForDesign:       readyForDesign,
		WaitingRoles:         waitingRoles,
		PendingRoles:         pendingRoles,
		ReadyForGlobalVerify: readyForGlobalVerify,
		ReadyForArchive:      readyForArchive,
		ChangeType:           changeType,
		IsBug:                isBug,
	}
}

// FindIncrementPath busca la ruta de un incremento por nombre o prefijo/sufijo.
// Un cambio activo que vive en un worktree registrado se resuelve en el worktree y prevalece sobre
// el del checkout principal (RF-WEB-11).
func (s *Service) FindIncrementPath(name string) (string, string, error) {
	location, err := s.locateIncrement(name)
	if err != nil {
		return "", "", err
	}
	return location.path, location.kind, nil
}

// requireActiveIncrement devuelve la ruta de un cambio activo. Un fallo de la
// resolución del planning home se propaga tal cual, con su causa y su
// continuación; cualquier otro caso se informa como cambio activo inexistente.
func (s *Service) requireActiveIncrement(name string) (string, error) {
	path, kind, err := s.FindIncrementPath(name)
	var locateErr *workspace.LocateError
	if errors.As(err, &locateErr) {
		return "", err
	}
	if err != nil || kind != "active" {
		return "", fmt.Errorf("el incremento %q no existe como cambio activo", name)
	}
	return path, nil
}

// GetIncrementDetail retorna el detalle completo de un cambio y el contenido de sus artefactos.
func (s *Service) GetIncrementDetail(name string) (*IncrementDetailDTO, error) {
	location, err := s.locateIncrement(name)
	if err != nil {
		return nil, err
	}
	path, kind := location.path, location.kind

	root := s.getRootPath()
	summary := s.inspectIncrement(path, filepath.Base(path), kind)
	summary.WorktreePath = location.worktreePath
	summary.Branch = location.branch

	dto := &IncrementDetailDTO{
		Summary:     summary,
		HasProposal: fileExists(filepath.Join(path, "proposal.md")),
		HasDesign:   fileExists(filepath.Join(path, "design.md")),
		HasVerify:   fileExists(filepath.Join(path, "verify-report.md")),
		HasArchive:  fileExists(filepath.Join(path, "archive-report.md")),
	}
	dto.Explainer = s.incrementExplainer(path)
	if kind == "active" {
		dto.AcceptanceTests = s.incrementAcceptanceTests(path)
	}
	dto.Specs, dto.Tasks = readArtifactFiles(path)
	dto.HasSpec = len(dto.Specs) > 0
	dto.HasTasks = len(dto.Tasks) > 0

	if dto.HasProposal {
		dto.Proposal, _ = readFileString(filepath.Join(path, "proposal.md"))
	}
	if dto.HasDesign {
		dto.Design, _ = readFileString(filepath.Join(path, "design.md"))
	}
	if dto.HasVerify {
		dto.VerifyReport, _ = readFileString(filepath.Join(path, "verify-report.md"))
	}
	if dto.HasArchive {
		dto.ArchiveReport, _ = readFileString(filepath.Join(path, "archive-report.md"))
	}

	// Cargar barrera multi-rol si es posible
	cfg, errCfg := workspace.LoadConfig(filepath.Join(root, "axiom.yaml"))
	if errCfg == nil && dto.HasDesign {
		roles, errRoles := multirole.DetectRoles(filepath.Join(path, "design.md"), cfg)
		if errRoles == nil {
			report, errReport := multirole.EvaluateBarrier(path, filepath.Base(path), roles)
			if errReport == nil {
				dto.BarrierReport = NewBarrierDTO(report)
			}
		}
	}

	return dto, nil
}

// readArtifactFiles lee las specs y los ficheros de tareas del cambio con la regla canónica de
// `axiom sdd status` (sddstatus.ChangeArtifactPaths). Si la regla falla (p. ej. kickoff.yaml
// corrupto) no se rompe el detalle: se cae a la detección plana anterior (spec.md y tasks.md).
func readArtifactFiles(changeRoot string) (specs, tasks []ArtifactFileDTO) {
	var specPaths, taskPaths []string
	if paths, err := sddstatus.ChangeArtifactPaths(changeRoot); err == nil {
		specPaths, taskPaths = paths.Specs, paths.Tasks
	} else {
		if p := filepath.Join(changeRoot, "spec.md"); fileExists(p) {
			specPaths = append(specPaths, p)
		}
		if p := filepath.Join(changeRoot, "tasks.md"); fileExists(p) {
			taskPaths = append(taskPaths, p)
		}
	}
	return readArtifactList(changeRoot, specPaths), readArtifactList(changeRoot, taskPaths)
}

// readArtifactList convierte rutas absolutas en ficheros con ruta relativa al cambio (con `/`).
// Devuelve una lista vacía, no nil, para que el JSON lleve `[]`.
func readArtifactList(changeRoot string, paths []string) []ArtifactFileDTO {
	files := []ArtifactFileDTO{}
	for _, p := range paths {
		rel, err := filepath.Rel(changeRoot, p)
		if err != nil {
			rel = filepath.Base(p)
		}
		content, _ := readFileString(p)
		files = append(files, ArtifactFileDTO{Path: filepath.ToSlash(rel), Content: content})
	}
	return files
}

// GetRoleStatus obtiene el estado de los roles y la barrera de sincronización de un cambio.
func (s *Service) GetRoleStatus(changeName string) (*multirole.BarrierReport, error) {
	path, _, err := s.FindIncrementPath(changeName)
	if err != nil {
		return nil, err
	}

	root := s.getRootPath()
	cfg, err := workspace.LoadConfig(filepath.Join(root, "axiom.yaml"))
	if err != nil {
		return nil, fmt.Errorf("error cargando configuración de roles: %w", err)
	}

	designFile := filepath.Join(path, "design.md")
	roles, err := multirole.DetectRoles(designFile, cfg)
	if err != nil {
		return nil, fmt.Errorf("no se pudieron detectar los roles del cambio: %w", err)
	}

	return multirole.EvaluateBarrier(path, changeName, roles)
}

// GetHandoff obtiene el relevo estructurado handoff.md de un cambio.
func (s *Service) GetHandoff(changeName string) (*handoff.Handoff, error) {
	path, _, err := s.FindIncrementPath(changeName)
	if err != nil {
		return nil, err
	}

	handoffPath := filepath.Join(path, "handoff.md")
	if !fileExists(handoffPath) {
		return nil, errors.New("no existe handoff.md en el cambio especificado")
	}

	data, err := os.ReadFile(handoffPath)
	if err != nil {
		return nil, fmt.Errorf("error leyendo handoff.md: %w", err)
	}

	return handoff.Parse(bytes.NewReader(data))
}

// GetSkills escanea y cataloga las skills locales del proyecto, incluyendo repositorios multirrepo y specs_repository.
func (s *Service) GetSkills() ([]SkillDTO, error) {
	var skills []SkillDTO
	root := s.getRootPath()
	seen := make(map[string]bool)

	dirs := skillregistry.ProjectSkillDirs(root)
	dirs = append(dirs, filepath.Join(root, "internal", "assets", "skills"))

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			skillFile := filepath.Join(dir, e.Name(), "SKILL.md")
			if fileExists(skillFile) {
				if seen[e.Name()] {
					continue
				}
				seen[e.Name()] = true
				desc, trigger := extractSkillMeta(skillFile)
				relPath, err := filepath.Rel(root, skillFile)
				displayPath := filepath.ToSlash(relPath)
				if err != nil || strings.HasPrefix(displayPath, "../..") {
					displayPath = filepath.ToSlash(skillFile)
				}
				skills = append(skills, SkillDTO{
					Name:        e.Name(),
					Path:        displayPath,
					Description: desc,
					Trigger:     trigger,
				})
			}
		}
	}

	sort.Slice(skills, func(i, j int) bool {
		return skills[i].Name < skills[j].Name
	})

	return skills, nil
}

func extractSkillMeta(path string) (string, string) {
	content, err := readFileString(path)
	if err != nil {
		return "Skill de desarrollo", ""
	}

	desc := ""
	trigger := ""
	lines := strings.Split(content, "\n")
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if strings.HasPrefix(trimmed, "description:") {
			desc = strings.TrimSpace(strings.TrimPrefix(trimmed, "description:"))
			desc = strings.Trim(desc, `"'`)
		}
		if strings.HasPrefix(trimmed, "trigger:") {
			trigger = strings.TrimSpace(strings.TrimPrefix(trimmed, "trigger:"))
			trigger = strings.Trim(trigger, `"'`)
		}
	}

	if desc == "" && len(lines) > 2 {
		desc = "Skill para automatización de flujos y tareas de Axiom"
	}
	return desc, trigger
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func readFileString(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// GetSkillsInbox retorna las propuestas pendientes de revisión en el buzón transitorio.
// Las peticiones simultáneas del mismo proyecto comparten una sola ejecución (F1-2).
func (s *Service) GetSkillsInbox() ([]SkillProposalDTO, error) {
	return s.inboxFlight.do(s.getRootPath(), s.skillsInbox)
}

func (s *Service) skillsInbox() ([]SkillProposalDTO, error) {
	proposals, err := s.autoskillManager.ListInbox()
	if err != nil {
		return nil, err
	}

	var dtos []SkillProposalDTO
	for _, p := range proposals {
		dtos = append(dtos, SkillProposalDTO{
			Name:          p.Metadata.Name,
			Origin:        string(p.Metadata.Origin),
			Source:        p.Metadata.Source,
			Verified:      p.Metadata.Verified,
			Role:          p.Metadata.Role,
			DetectedBy:    p.Metadata.DetectedBy,
			Justification: p.Metadata.Justification,
			CreatedAt:     p.Metadata.CreatedAt.Format(time.RFC3339),
			SkillMD:       p.SkillMD,
			SHA256:        p.Metadata.SHA256,
		})
	}
	if dtos == nil {
		dtos = make([]SkillProposalDTO, 0)
	}
	return dtos, nil
}

// newAutoskillManager builds the autoskill manager with the production index
// regenerator wired in (RF-SKI-04): Manager.Approve refreshes the unified
// skills index so a promoted skill is available immediately.
func newAutoskillManager(rootPath string) *autoskill.Manager {
	manager := autoskill.NewManager(rootPath, nil, nil)
	manager.RegenerateIndex = app.RegenerateSkillsIndex
	return manager
}

// ScanSkills detecta el stack de todos los repositorios del proyecto y deposita en el buzón las skills del catálogo de autoskills que le corresponden.
func (s *Service) ScanSkills(ctx context.Context, role string, offline bool) (*autoskill.ScanReport, error) {
	return s.autoskillManager.Scan(ctx, role, offline)
}

// ApproveSkill aprueba y promociona una skill del buzón a skills/. La
// regeneración del índice vive en Manager.Approve (RF-SKI-04); su fallo se
// devuelve como aviso y nunca deshace la promoción (D-12).
func (s *Service) ApproveSkill(name string) (warning string, err error) {
	outcome, err := s.autoskillManager.Approve(name)
	if err != nil {
		return "", err
	}
	if outcome.RegenerateError != nil {
		return outcome.RegenerateError.Error(), nil
	}
	return "", nil
}

// RejectSkill descarta y purga una propuesta del buzón.
func (s *Service) RejectSkill(name string) error {
	return s.autoskillManager.Reject(name)
}

// GetLivingSpecs obtiene el catálogo maestro de especificaciones vivas.
func (s *Service) GetLivingSpecs(ctx context.Context) (*livingdoc.LivingCatalog, error) {
	return s.livingdocService.GetCatalog(ctx)
}

// GetLivingSpecDetail obtiene el detalle y contenido de una especificación viva por dominio.
func (s *Service) GetLivingSpecDetail(domain string) (*livingdoc.LivingSpecEntry, string, error) {
	return s.livingdocService.GetSpecDetail(domain)
}

// SyncLivingDocs sincroniza y regenera el índice de especificaciones vivas.
func (s *Service) SyncLivingDocs(ctx context.Context) (*livingdoc.SyncReport, error) {
	return s.livingdocService.Sync(ctx)
}

// SwitchWorkspace conmuta en tiempo de ejecución el proyecto gestionado por el servicio.
func (s *Service) SwitchWorkspace(targetPath string) (*WorkspaceDTO, error) {
	absPath, err := filepath.Abs(targetPath)
	if err != nil {
		return nil, fmt.Errorf("ruta de workspace inválida: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("el directorio '%s' no existe en el sistema", absPath)
	}

	s.mu.Lock()
	s.rootPath = absPath
	s.autoskillManager = newAutoskillManager(absPath)
	s.livingdocService = livingdoc.NewService(absPath, nil, nil)
	s.mu.Unlock()

	if s.hubManager != nil {
		_, _ = s.hubManager.SetActive(absPath)
	}

	return s.GetWorkspace()
}

// GetProjects obtiene la lista de proyectos registrados en el Hub global y el activo.
func (s *Service) GetProjects() (*ProjectListDTO, error) {
	if s.hubManager == nil {
		mgr, err := hub.NewManager("")
		if err != nil {
			return nil, err
		}
		s.hubManager = mgr
	}

	projects, err := s.hubManager.List()
	if err != nil {
		return nil, err
	}

	activeID := ""
	activeRec, err := s.hubManager.GetActive()
	if err == nil && activeRec != nil {
		activeID = activeRec.ID
	}

	projInterfaces := make([]interface{}, len(projects))
	for i, p := range projects {
		projInterfaces[i] = newProjectDTO(p)
	}

	return &ProjectListDTO{
		ActiveWorkspace: activeID,
		Projects:        projInterfaces,
	}, nil
}

// AddProject registra un proyecto existente en el Hub.
func (s *Service) AddProject(req ProjectAddRequest) (*hub.WorkspaceRecord, error) {
	if s.hubManager == nil {
		mgr, err := hub.NewManager("")
		if err != nil {
			return nil, err
		}
		s.hubManager = mgr
	}

	if req.Path == "" {
		return nil, errors.New("debes especificar la ruta del proyecto ('path')")
	}

	// El hub rechaza los worktrees enlazados con un mensaje que nombra su checkout principal.
	return s.hubManager.RegisterWithWorktreePrefs(req.Path, req.Name, req.Topology, hub.WorktreePrefs{Mode: req.WorktreeMode, Root: req.WorktreeRoot})
}

// InitProject inicializa un proyecto con axiom.yaml y lo registra.
func (s *Service) InitProject(req ProjectInitRequest) (*ProjectInitResponse, error) {
	targetPath := req.Path
	if targetPath == "" {
		targetPath = s.getRootPath()
	}

	ini := hub.NewInitializer(s.hubManager, s.hubDetector)
	opts := hub.InitOptions{
		Path:            targetPath,
		Name:            req.Name,
		Topology:        req.Topology,
		SpecsRepository: req.SpecsRepository,
		Roles:           req.Roles,
		WorktreePrefs:   hub.WorktreePrefs{Mode: req.WorktreeMode, Root: req.WorktreeRoot},
	}
	adapters := uniqueAdapterIDs(req.Adapters)
	// Los adaptadores inválidos se rechazan antes de escribir nada.
	if err := checkRequest(ini, opts, req.Adapters); err != nil {
		return nil, err
	}
	res, err := ini.Init(opts)
	if err != nil {
		return nil, err
	}

	// Conmutar automáticamente el workspace activo al inicializado
	_, _ = s.SwitchWorkspace(targetPath)

	response := &ProjectInitResponse{InitResult: res}
	if len(adapters) > 0 {
		// El proyecto ya está creado: un fallo de la instalación se informa como
		// fallo parcial y no lo deshace.
		outcome := &AdaptersOutcome{Requested: adapters, Installed: []string{}}
		installed, installErr := installAdapters(res.Record.Path, adapters)
		if installErr != nil {
			outcome.Error = installErr.Error()
		} else {
			outcome.Installed = installed
		}
		response.Adapters = outcome
	}
	return response, nil
}

// MigrateIncompleteTasksToCumulative transfiere tareas pendientes de un rol no bloqueante a su incremento acumulativo correspondiente.
func (s *Service) MigrateIncompleteTasksToCumulative(changeName, role string) (int, error) {
	// El rol compone `tasks.<rol>.md` y `changes/cumulative-<rol>`: tiene que ser un único
	// componente de ruta antes de tocar el disco.
	if err := pathsafe.Component(role); err != nil {
		return 0, err
	}
	path, kind, err := s.FindIncrementPath(changeName)
	if err != nil {
		return 0, err
	}

	root, err := s.planningRoot()
	if err != nil {
		return 0, err
	}
	// RF-BRA-20: la guarda A protege el cambio de origen, que es un cambio activo con rama propia; el
	// destino `cumulative-<rol>` es un sumidero exento por nombre y un origen archivado ya no es
	// un cambio. El rechazo no deja nada escrito.
	if kind == "active" {
		if err := guardIncrementFolder(path, changeName, "migrar tareas al acumulativo"); err != nil {
			return 0, err
		}
	}
	var tasksFiles []string

	// Buscar tasks.<role>.md o tasks.md
	roleTasksFile := filepath.Join(path, fmt.Sprintf("tasks.%s.md", role))
	if fileExists(roleTasksFile) {
		tasksFiles = append(tasksFiles, roleTasksFile)
	}
	generalTasksFile := filepath.Join(path, "tasks.md")
	if fileExists(generalTasksFile) && len(tasksFiles) == 0 {
		tasksFiles = append(tasksFiles, generalTasksFile)
	}

	if len(tasksFiles) == 0 {
		return 0, nil
	}

	var incompleteTasks []string
	for _, tf := range tasksFiles {
		data, err := os.ReadFile(tf)
		if err != nil {
			continue
		}
		lines := strings.Split(string(data), "\n")
		var modifiedLines []string
		fileChanged := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "- [ ]") {
				incompleteTasks = append(incompleteTasks, trimmed)
				taskText := strings.TrimPrefix(trimmed, "- [ ]")
				taskText = strings.TrimSpace(taskText)
				indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
				modifiedLines = append(modifiedLines, fmt.Sprintf("%s- [x] ~~(migrada a acumulativo %s)~~ %s", indent, role, taskText))
				fileChanged = true
			} else {
				modifiedLines = append(modifiedLines, line)
			}
		}
		if fileChanged {
			_ = os.WriteFile(tf, []byte(strings.Join(modifiedLines, "\n")), 0644)
		}
	}

	if len(incompleteTasks) == 0 {
		return 0, nil
	}

	// Directorio acumulativo para el rol, junto a los demás cambios del planning home
	cumulativeDir := filepath.Join(root, "changes", fmt.Sprintf("cumulative-%s", role))
	if err := os.MkdirAll(cumulativeDir, 0755); err != nil {
		return 0, fmt.Errorf("error creando directorio de incremento acumulativo: %w", err)
	}

	cumulativeTasksPath := filepath.Join(cumulativeDir, "tasks.md")
	var existingContent string
	if fileExists(cumulativeTasksPath) {
		if b, err := os.ReadFile(cumulativeTasksPath); err == nil {
			existingContent = string(b)
		}
	} else {
		existingContent = fmt.Sprintf("# Incremento Acumulativo de Deuda - Rol: %s\n\n> Tareas pendientes transferidas automáticamente desde incrementos archivados.\n\n", strings.ToUpper(role))
	}

	timestamp := time.Now().Format("2006-01-02")
	var sb strings.Builder
	sb.WriteString(existingContent)
	if !strings.HasSuffix(existingContent, "\n\n") {
		sb.WriteString("\n\n")
	}
	sb.WriteString(fmt.Sprintf("### Transferidas desde %s (%s)\n", changeName, timestamp))
	for _, t := range incompleteTasks {
		sb.WriteString(fmt.Sprintf("%s\n", t))
	}

	if err := os.WriteFile(cumulativeTasksPath, []byte(sb.String()), 0644); err != nil {
		return 0, fmt.Errorf("error guardando tareas acumulativas: %w", err)
	}

	return len(incompleteTasks), nil
}

// GetHubManager retorna el gestor de Hub asociado al servicio.
func (s *Service) GetHubManager() *hub.Manager {
	return s.hubManager
}

var validIncrementNameRegex = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CreateIncrement crea un nuevo cambio SDD con su plantilla inicial de proposal.md en español.
func (s *Service) CreateIncrement(req CreateIncrementRequest) (*CreateIncrementResponse, error) {
	name := strings.ToLower(strings.TrimSpace(req.Name))
	if name == "" {
		return nil, fmt.Errorf("el nombre del incremento no puede estar vacío")
	}
	if !validIncrementNameRegex.MatchString(name) {
		return nil, fmt.Errorf("el nombre %q no es válido: debe estar en minúsculas kebab-case (ej. mi-cambio-funcional)", name)
	}

	root, err := s.planningRoot()
	if err != nil {
		return nil, err
	}
	activePath := filepath.Join(root, "changes", name)
	if _, err := os.Stat(activePath); err == nil {
		return nil, fmt.Errorf("el incremento %q ya existe como cambio activo", name)
	}

	// Comprobar colisión con archivados
	archiveDir := filepath.Join(root, "changes", "archive")
	if entries, err := os.ReadDir(archiveDir); err == nil {
		for _, e := range entries {
			if e.IsDir() && (e.Name() == name || strings.HasSuffix(e.Name(), "-"+name)) {
				return nil, fmt.Errorf("el incremento %q ya existe archivado (%s)", name, e.Name())
			}
		}
	}

	// RF-WEB-09: `ensure` prepara la rama (y, en modo worktree, el worktree) del cambio antes de
	// escribir nada; el escritor guardado escribe en el planning home que devuelve.
	planningHome, err := s.ensureIncrementBranch(context.Background(), name, req.Mode)
	if err != nil {
		return nil, err
	}
	return s.writeIncrement(planningHome, name, req)
}

// VerifyIncrement valida formalmente el reporte de verificación contra las especificaciones.
func (s *Service) VerifyIncrement(name string) (*IncrementActionResponse, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("el nombre del incremento es obligatorio")
	}
	targetPath, err := s.requireActiveIncrement(name)
	if err != nil {
		return nil, err
	}

	verifyFile := filepath.Join(targetPath, "verify-report.md")
	if !fileExists(verifyFile) {
		return &IncrementActionResponse{
			Success:    false,
			ChangeName: name,
			Action:     "sdd-verify-validate",
			Output:     "No se encontró el archivo verify-report.md en el cambio. Se requiere completar la fase verify.",
			Error:      "verify-report.md ausente",
		}, nil
	}

	// La absorción de upstream (INC-20 F4, commit 62ce74b7) retira el
	// subcomando "sdd verify-validate": la verificación pasa a ser opcional
	// e informativa y deja de ser una compuerta independiente de archive.
	return &IncrementActionResponse{
		Success:    true,
		ChangeName: name,
		Action:     "sdd-verify-validate",
		Output:     "verify-report.md existe. La validación formal contra especificaciones ya no es una compuerta independiente de archive tras la absorción de upstream (verificación opcional, sin atestación).",
		Error:      "",
	}, nil
}

// CreateHandoff serializa y guarda un relevo formal estructurado en el cambio indicado.
func (s *Service) CreateHandoff(req CreateHandoffRequest) (*CreateHandoffResponse, error) {
	change := strings.TrimSpace(req.Change)
	if change == "" {
		return nil, fmt.Errorf("el nombre del cambio es obligatorio")
	}

	targetPath, err := s.requireActiveIncrement(change)
	if err != nil {
		return nil, err
	}

	fromPhase := handoff.Phase(strings.ToLower(strings.TrimSpace(req.FromPhase)))
	toPhase := handoff.Phase(strings.ToLower(strings.TrimSpace(req.ToPhase)))
	if fromPhase == "" {
		fromPhase = handoff.PhaseDesign
	}
	if toPhase == "" {
		toPhase = handoff.PhaseApply
	}

	status := handoff.Status(strings.ToLower(strings.TrimSpace(req.Status)))
	if status == "" {
		status = handoff.StatusReady
	}

	fromRole := strings.TrimSpace(req.FromRole)
	if fromRole == "" {
		fromRole = "architect"
	}
	toRole := strings.TrimSpace(req.ToRole)
	if toRole == "" {
		toRole = "developer"
	}

	execSummary := strings.TrimSpace(req.ExecutiveSummary)
	if execSummary == "" {
		return nil, fmt.Errorf("el resumen ejecutivo es obligatorio")
	}
	artifacts := strings.TrimSpace(req.Artifacts)
	if artifacts == "" {
		artifacts = s.displayPath(targetPath)
	}
	decisions := strings.TrimSpace(req.Decisions)
	if decisions == "" {
		decisions = "Ninguna decisión crítica adicional documentada."
	}
	risks := strings.TrimSpace(req.Risks)
	if risks == "" {
		risks = "Sin riesgos identificados al momento del relevo."
	}
	instructions := strings.TrimSpace(req.Instructions)
	if instructions == "" {
		instructions = "Continuar con el avance de la siguiente fase según spec y tasks."
	}

	ho := &handoff.Handoff{
		Metadata: handoff.Metadata{
			Change:    change,
			FromPhase: fromPhase,
			ToPhase:   toPhase,
			FromRole:  fromRole,
			ToRole:    toRole,
			Timestamp: time.Now().UTC(),
			Status:    status,
		},
		Sections: handoff.Sections{
			ExecutiveSummary:   execSummary,
			Artifacts:          artifacts,
			Decisions:          decisions,
			RisksAndBlockers:   risks,
			DirectInstructions: instructions,
		},
	}

	if err := handoff.Validate(ho, nil); err != nil {
		return nil, fmt.Errorf("handoff inválido: %w", err)
	}

	// RF-BRA-20: guarda A antes de escribir `handoff.md`; fuera de la rama del cambio se niega sin escribir.
	if err := guardIncrementFolder(targetPath, change, "crear el handoff"); err != nil {
		return nil, err
	}
	filePath := filepath.Join(targetPath, "handoff.md")
	if err := handoff.WriteFile(filePath, ho); err != nil {
		return nil, fmt.Errorf("error al escribir handoff.md: %w", err)
	}

	return &CreateHandoffResponse{
		Success:  true,
		Change:   change,
		FilePath: filePath,
		Message:  fmt.Sprintf("Handoff para %s creado correctamente", change),
	}, nil
}

func humanizeName(name string) string {
	words := strings.Split(name, "-")
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// GetDoctorDiagnostics ejecuta el doctor sobre el proyecto abierto y devuelve su
// resultado real: las comprobaciones globales (herramientas, Engram, disco) y las
// del proyecto, cada una con su categoría. La raíz sale de la ruta registrada en
// el servicio, no del directorio actual del proceso. Healthy es false si alguna
// comprobación falla; los avisos no cuentan.
//
// Sin force, reutiliza el diagnóstico del proyecto abierto hecho hace menos de doctorCacheTTL (F1-2):
// el Doctor arranca el MCP de Engram y no debe hacerlo en cada sondeo. Con force se ejecuta siempre.
// Las peticiones simultáneas comparten una sola ejecución.
func (s *Service) GetDoctorDiagnostics(force bool) (*DoctorReport, error) {
	root := s.getRootPath()
	if !force {
		if report, ok := s.doctorCache.get(root, s.doctorClock()); ok {
			return report, nil
		}
	}
	return s.doctorFlight.do(root, func() (*DoctorReport, error) {
		gen := s.doctorCache.generation()
		run := s.doctorRun
		if run == nil {
			run = diagnose
		}
		report, err := run(root)
		if err == nil {
			s.doctorCache.put(gen, root, s.doctorClock(), report)
		}
		return report, err
	})
}

func (s *Service) doctorClock() time.Time {
	if s.doctorNow != nil {
		return s.doctorNow()
	}
	return time.Now()
}

// diagnose ejecuta el doctor real sobre el proyecto con raíz root.
func diagnose(root string) (*DoctorReport, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolver el directorio de usuario: %w", err)
	}
	result := (doctor.Runner{Checks: cli.BuildDoctorChecks(doctor.Options{Home: home, Root: root})}).Run(context.Background())

	report := &DoctorReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Project:   root,
		Healthy:   !result.Failed(),
		Checks:    make([]DoctorCheck, 0, len(result.Checks)),
	}
	for _, c := range result.Checks {
		check := DoctorCheck{
			Name:     string(c.Name),
			Category: string(c.Scope),
			Status:   doctorStatusView(c.Status),
			Details:  c.Detail,
		}
		if c.Remedy != nil {
			check.Recommendation = c.Remedy.Description
			check.RemedyID = string(c.Remedy.ID)
			check.Actions = doctorActionsView(c.Remedy.ID)
		}
		report.Checks = append(report.Checks, check)
	}
	return report, nil
}

// doctorStatusView traduce el estado del doctor al vocabulario de la interfaz.
func doctorStatusView(status doctor.Status) string {
	switch status {
	case doctor.StatusPass:
		return "ok"
	case doctor.StatusWarn:
		return "warning"
	default:
		return "error"
	}
}

// runAppArgsFn executes an `axiom` command line in process. It is a
// package-level seam, like upgradeSequenceReportFn, so tests can observe the
// `sync` invocation (arguments and project root) without a real sync
// writing agent configuration into the project and the user's home.
var runAppArgsFn = app.RunArgsFrom

// RunSync ejecuta la sincronización de configuraciones y reglas de agentes del
// proyecto abierto. Solo admite el ámbito 'workspace': el global se pide en la
// terminal con --scope global explícito.
func (s *Service) RunSync(scopeOpt ...string) (*EcosystemActionResponse, error) {
	s.opMu.Lock()
	defer s.opMu.Unlock()
	// La sincronización cambia lo que el Doctor comprueba: su diagnóstico guardado deja de valer.
	defer s.doctorCache.clear()
	return s.runSyncLocked(scopeOpt...)
}

// runSyncLocked es el cuerpo de RunSync; quien lo llama ya tiene opMu.
func (s *Service) runSyncLocked(scopeOpt ...string) (*EcosystemActionResponse, error) {
	scope := "workspace"
	if len(scopeOpt) > 0 {
		if requested := strings.TrimSpace(scopeOpt[0]); requested != "" && requested != scope {
			return &EcosystemActionResponse{Success: false, Action: "sync", Error: "el dashboard solo sincroniza el ámbito workspace"}, fmt.Errorf("ámbito de sincronización no admitido en el dashboard: %q", requested)
		}
	}
	// La raíz viaja como parámetro: el panel es un servidor concurrente y cambiar el
	// directorio del proceso (os.Chdir) afectaría a todas las demás peticiones.
	var buf bytes.Buffer
	err := runAppArgsFn([]string{"sync", "--scope", scope}, &buf, s.getRootPath())
	rawOut := strings.TrimSpace(buf.String())
	var lines []string
	if rawOut != "" {
		lines = strings.Split(rawOut, "\n")
	}
	if err != nil {
		return &EcosystemActionResponse{
			Success: false,
			Action:  "sync",
			Message: "Error durante la sincronización",
			Error:   err.Error(),
			Output:  lines,
		}, nil
	}
	return &EcosystemActionResponse{
		Success: true,
		Action:  "sync",
		Message: "Sincronización completada exitosamente",
		Output:  lines,
	}, nil
}

// upgradeSequenceReportFn y upgradeSequenceSyncFn son las dos primitivas que
// compone la cadena upgrade->sync (D-06). Son seams a nivel de paquete para que
// los tests fijen la regla de salto sin sustituir binarios ni invocar un sync
// real.
var (
	upgradeSequenceReportFn = func(ctx context.Context, stdout io.Writer, channel ...string) (app.UpgradeRunReport, error) {
		ch := ""
		if len(channel) > 0 {
			ch = channel[0]
		}
		return app.RunUpgradeReportWithChannel(ctx, stdout, ch)
	}
	upgradeSequenceSyncFn = func(s *Service) (*EcosystemActionResponse, error) { return s.RunSync("workspace") }
)

// upgradeSequenceLiteral es el identificador de la cadena que este endpoint
// ejecuta (spec §2.2).
const upgradeSequenceLiteral = "upgrade->sync"

// RunUpgradeSequence ejecuta la cadena upgrade -> sync (RF-UPD-04) y devuelve el
// reporte consolidado de ambas fases.
//
// La fase upgrade es solo-binario: corresponde exactamente al comportamiento de
// `axiom upgrade`, que NO invoca install ni sync (RF-UPD-05). La fase sync se
// ejecuta solo cuando la regla de salto compartida lo permite; en caso contrario
// queda `executed: false` con su motivo explícito (REQ-22.6, D-08).
//
// Devuelve error solo cuando el servicio no logra producir reporte alguno
// (spec §2.4): un fallo de la fase upgrade es un reporte válido, no un 500.
func (s *Service) RunUpgradeSequence(channelOpt ...string) (*EcosystemActionResponse, error) {
	channel := ""
	if len(channelOpt) > 0 {
		channel = strings.TrimSpace(channelOpt[0])
	}

	var upBuf bytes.Buffer
	upReport, upErr := upgradeSequenceReportFn(context.Background(), &upBuf, channel)
	upLines := outputLines(upBuf.String())

	if upErr != nil && upReport.Status == "" {
		// Sin reporte alguno: ni siquiera el resultado de la primera fase.
		return &EcosystemActionResponse{
			Success: false,
			Action:  "upgrade",
			Message: "Error durante la actualización de herramientas",
			Error:   upErr.Error(),
			Output:  upLines,
		}, upErr
	}

	upgradePhase := UpgradePhaseReport{
		Success:         upReport.Status != app.UpgradeStatusFailed,
		Status:          upReport.Status,
		RestartRequired: upReport.RestartRequired,
		ManualHint:      upReport.ManualHint,
		Output:          upLines,
	}
	if upErr != nil {
		upgradePhase.Success = false
		upgradePhase.Error = upErr.Error()
		if upgradePhase.Status == "" {
			upgradePhase.Status = app.UpgradeStatusFailed
		}
	}

	skip, reason := app.ResolveSyncSkip(upReport)
	syncPhase := SyncPhaseReport{Success: false, SkippedReason: reason}
	if !skip {
		syncPhase.Executed = true
		syncPhase.SkippedReason = ""
		syncResp, syncErr := upgradeSequenceSyncFn(s)
		if syncErr != nil {
			syncPhase.Error = syncErr.Error()
		} else if syncResp != nil {
			syncPhase.Success = syncResp.Success
			syncPhase.Output = syncResp.Output
			syncPhase.Error = syncResp.Error
		}
	}

	// Regla §2.3.5: el éxito superior es true cuando toda fase ejecutada tuvo
	// éxito, incluso si sync quedó omitido por restart-required; false si alguna
	// fase ejecutada falló o si sync quedó omitido por upgrade-failed.
	overallSuccess := upgradePhase.Success && (syncPhase.Success || syncPhase.SkippedReason == "restart-required")

	resp := &EcosystemActionResponse{
		Success:  overallSuccess,
		Action:   "upgrade",
		Message:  upgradeSequenceMessage(upgradePhase, syncPhase),
		Output:   append(append([]string{}, upLines...), syncPhase.Output...),
		Sequence: upgradeSequenceLiteral,
		Phases: &EcosystemPhases{
			Upgrade: upgradePhase,
			Sync:    syncPhase,
		},
	}
	if !upgradePhase.Success && upgradePhase.Error != "" {
		resp.Error = upgradePhase.Error
	}
	if syncPhase.Executed && !syncPhase.Success && syncPhase.Error != "" {
		if resp.Error != "" {
			resp.Error += "; "
		}
		resp.Error += syncPhase.Error
	}
	return resp, nil
}

// upgradeSequenceMessage resume la cadena para el consumidor del DTO.
func upgradeSequenceMessage(upgrade UpgradePhaseReport, sync SyncPhaseReport) string {
	switch {
	case !upgrade.Success:
		return "Error durante la actualización de herramientas"
	case sync.SkippedReason == "restart-required":
		return "Upgrade completado; sync omitido — reinicia axiom antes de sincronizar"
	case sync.SkippedReason == "upgrade-failed":
		return "Upgrade falló; sync no se ejecutó"
	case sync.Executed && !sync.Success:
		return "Upgrade completado; sync con errores"
	case sync.Executed:
		return "Upgrade y sync completados"
	default:
		return "Actualización procesada exitosamente"
	}
}

// outputLines parte la salida ya renderizada en líneas no vacías, igual que
// hacen los endpoints de ecosistema existentes.
func outputLines(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// GetBackups retorna los respaldos existentes registrados en el sistema.
func (s *Service) GetBackups() ([]BackupItem, error) {
	manifests := app.ListBackups()
	items := make([]BackupItem, 0, len(manifests))
	for _, m := range manifests {
		files := make([]string, 0, len(m.Entries))
		for _, e := range m.Entries {
			if e.SnapshotPath != "" {
				files = append(files, e.OriginalPath)
			}
		}
		items = append(items, BackupItem{
			Name:        m.ID,
			Created:     m.CreatedAt.Format(time.RFC3339),
			Description: m.Description,
			Pinned:      m.Pinned,
			Source:      string(m.Source),
			Files:       files,
			SizeBytes:   backupSizeBytes(m.RootDir),
		})
	}
	return items, nil
}

// backupSizeBytes suma el tamaño de los ficheros regulares bajo la carpeta de un
// respaldo, comprimido o no. El manifiesto no guarda el tamaño, así que se calcula
// al listar; la retención limita cuántos respaldos hay. Si la carpeta no existe o
// no se puede leer, devuelve 0 y el campo se omite del JSON.
func backupSizeBytes(root string) int64 {
	if root == "" {
		return 0
	}
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

// CreateBackup genera un snapshot de respaldo bajo demanda. Se guarda con origen manual y
// fijado (RF-UIP-03): la rotación que hacen install, sync y upgrade no lo borra hasta que el
// usuario lo suelte.
func (s *Service) CreateBackup(description string) (*BackupItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("obtener directorio de usuario: %w", err)
	}
	backupRoot := backup.BackupRootFor(home)
	_ = os.MkdirAll(backupRoot, 0o755)

	snapshotID := time.Now().UTC().Format("20060102150405.000000000")
	snapshotDir := filepath.Join(backupRoot, snapshotID)

	targets := []string{}
	axiomDir := system.AxiomDir(home)
	if fileExists(axiomDir) || dirExists(axiomDir) {
		targets = append(targets, axiomDir)
	}
	opencodeDir := filepath.Join(home, ".config", "opencode")
	if fileExists(opencodeDir) || dirExists(opencodeDir) {
		targets = append(targets, opencodeDir)
	}
	curWs := s.getRootPath()
	wsCfg := filepath.Join(curWs, "axiom.yaml")
	if fileExists(wsCfg) {
		targets = append(targets, wsCfg)
	}

	snap := backup.NewSnapshotter()
	manifest, err := snap.Create(snapshotDir, targets)
	if err != nil {
		return nil, fmt.Errorf("crear snapshot: %w", err)
	}
	manifest.Description = description
	manifest.Source = backup.BackupSourceManual
	manifest.Pinned = true
	if err := backup.WriteManifest(filepath.Join(snapshotDir, backup.ManifestFilename), manifest); err != nil {
		return nil, fmt.Errorf("fijar el respaldo %s: %w", manifest.ID, err)
	}

	return &BackupItem{
		Name:        manifest.ID,
		Created:     manifest.CreatedAt.Format(time.RFC3339),
		Description: manifest.Description,
		Pinned:      manifest.Pinned,
		Source:      string(manifest.Source),
	}, nil
}

// SetBackupPinned fija o suelta un respaldo de la raíz de respaldos por su identificador. Un
// respaldo que no existe devuelve backup.ErrBackupNotFound.
func (s *Service) SetBackupPinned(name string, pinned bool) (*BackupItem, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("obtener directorio de usuario: %w", err)
	}
	m, err := backup.SetPinned(backup.BackupRootFor(home), name, pinned)
	if err != nil {
		return nil, err
	}
	return &BackupItem{
		Name:        m.ID,
		Created:     m.CreatedAt.Format(time.RFC3339),
		Description: m.Description,
		Pinned:      m.Pinned,
		Source:      string(m.Source),
	}, nil
}

// RestoreBackup restaura un respaldo previo por su ID. El ID se pasa como argumento posicional de
// `axiom restore`: uno que empiece por guion se leería como bandera, así que se rechaza antes.
func (s *Service) RestoreBackup(name string) (*EcosystemActionResponse, error) {
	if err := pathsafe.Component(name); err != nil || strings.HasPrefix(name, "-") {
		if err == nil {
			err = fmt.Errorf("%w %q: empieza por guion", pathsafe.ErrInvalidComponent, name)
		}
		return &EcosystemActionResponse{
			Success: false,
			Action:  "restore",
			Message: "Identificador de respaldo no válido",
			Error:   err.Error(),
		}, nil
	}
	var buf bytes.Buffer
	err := cli.RunRestore([]string{name, "--yes"}, &buf)
	rawOut := strings.TrimSpace(buf.String())
	var lines []string
	if rawOut != "" {
		lines = strings.Split(rawOut, "\n")
	}
	if err != nil {
		return &EcosystemActionResponse{
			Success: false,
			Action:  "restore",
			Message: fmt.Sprintf("Error restaurando respaldo %s", name),
			Error:   err.Error(),
			Output:  lines,
		}, nil
	}
	return &EcosystemActionResponse{
		Success: true,
		Action:  "restore",
		Message: fmt.Sprintf("Respaldo %s restaurado correctamente", name),
		Output:  lines,
	}, nil
}

// readOpenCodeConfigAssignments lee las asignaciones de modelo de opencode.json: el del
// proyecto y, si no hay, el de usuario. Sin ninguno devuelve un mapa vacío.
func readOpenCodeConfigAssignments(root string) map[string]model.ModelAssignment {
	home, _ := os.UserHomeDir()
	settingsCandidates := []string{
		filepath.Join(root, "opencode.json"),
		filepath.Join(home, ".config", "opencode", "opencode.json"),
	}
	for _, p := range settingsCandidates {
		if fileExists(p) {
			if mMap, err := sdd.ReadCurrentModelAssignments(p); err == nil {
				return mMap
			}
		}
	}
	return map[string]model.ModelAssignment{}
}

// GetModelAssignments consulta las configuraciones de modelos de IA activas: la lista
// plana de opencode.json que ya existía (assignments) y, por cada adaptador instalado
// en el proyecto abierto, sus asignaciones por fase y las opciones elegibles (adapters).
func (s *Service) GetModelAssignments() (*ModelAssignmentsDTO, error) {
	root := s.getRootPath()
	assignments := make([]ModelConfigItem, 0)
	for role, a := range readOpenCodeConfigAssignments(root) {
		assignments = append(assignments, ModelConfigItem{
			Agent:     "opencode",
			Role:      role,
			Model:     a.FullID(),
			Reasoning: a.Effort,
		})
	}

	dto := &ModelAssignmentsDTO{
		ActivePersona: "axiom",
		Assignments:   assignments,
		Adapters:      []AdapterModelsDTO{},
	}
	blocks, err := s.adapterModelBlocks(context.Background(), root)
	if err != nil {
		dto.AdaptersError = err.Error()
	} else {
		dto.Adapters = blocks
	}
	return dto, nil
}

// specsRepoDir resuelve la carpeta del repositorio de especificaciones: la raíz del proyecto o el
// repositorio de specs declarado en axiom.yaml.
func (s *Service) specsRepoDir() (root, specsDir string) {
	root = s.getRootPath()
	specsDir = root
	if cfg, err := workspace.LoadConfig(filepath.Join(root, "axiom.yaml")); err == nil && cfg.Workspace.SpecsRepository != "" {
		if filepath.IsAbs(cfg.Workspace.SpecsRepository) {
			specsDir = cfg.Workspace.SpecsRepository
		} else {
			specsDir = filepath.Join(root, cfg.Workspace.SpecsRepository)
		}
	}
	return root, specsDir
}

// GetSpecsSyncStatus consulta el estado de sincronización Git del repositorio de especificaciones
// (ODD-5.4). No toca la red: compara con la referencia remota tal como quedó en el último fetch y
// dice cuándo fue (last_fetch). El fetch lo hace FetchRepos, bajo demanda.
//
// Las peticiones simultáneas del mismo proyecto comparten una sola ejecución (F1-2); la ejecución no
// se cancela aunque se vaya la petición que la lanzó, porque otras esperan su resultado.
func (s *Service) GetSpecsSyncStatus(ctx context.Context) (*SpecsSyncStatusDTO, error) {
	shared := context.WithoutCancel(ctx)
	return s.syncFlight.do(s.getRootPath(), func() (*SpecsSyncStatusDTO, error) {
		return s.specsSyncStatus(shared)
	})
}

func (s *Service) specsSyncStatus(ctx context.Context) (*SpecsSyncStatusDTO, error) {
	root, specsDir := s.specsRepoDir()

	result := &SpecsSyncStatusDTO{
		Path:        specsDir,
		LastChecked: time.Now().Format(time.RFC3339),
	}

	// 1. Verificar si es un repositorio git
	gitDir := filepath.Join(specsDir, ".git")
	if _, err := os.Stat(gitDir); err != nil {
		if _, errRoot := os.Stat(filepath.Join(root, ".git")); errRoot != nil {
			result.IsGitRepo = false
			return result, nil
		}
	}
	result.IsGitRepo = true

	// 2. Obtener rama actual
	cmdBranch := exec.CommandContext(ctx, "git", "rev-parse", "--abbrev-ref", "HEAD")
	cmdBranch.Dir = specsDir
	if out, err := cmdBranch.Output(); err == nil {
		result.Branch = strings.TrimSpace(string(out))
	} else {
		result.Branch = s.planningIntegration()
	}

	// 3. Obtener remoto asociado
	cmdRemote := exec.CommandContext(ctx, "git", "remote")
	cmdRemote.Dir = specsDir
	if out, err := cmdRemote.Output(); err == nil {
		remotes := strings.Fields(string(out))
		if len(remotes) > 0 {
			result.Remote = remotes[0]
		}
	}

	if result.Remote == "" {
		return result, nil
	}

	// 4. Cuándo se trajo el remoto por última vez (sello compartido o FETCH_HEAD).
	if last, ok := lastRemoteFetch(specsDir); ok {
		result.LastFetch = last.UTC().Format(time.RFC3339)
	}

	// 5. Contar commits por delante / por detrás respecto al tracking upstream (@{u}), sin fetch.
	cmdCount := exec.CommandContext(ctx, "git", "rev-list", "--left-right", "--count", "HEAD...@{u}")
	cmdCount.Dir = specsDir
	if out, err := cmdCount.Output(); err == nil {
		parts := strings.Fields(string(out))
		if len(parts) >= 2 {
			ahead, _ := strconv.Atoi(parts[0])
			behind, _ := strconv.Atoi(parts[1])
			result.Ahead = ahead
			result.Behind = behind
		}
	}

	return result, nil
}

// ErrExplainerNotFound indica que el cambio o su HTML explicativo no existen (o no es un fichero regular).
var ErrExplainerNotFound = errors.New("resumen explicativo no encontrado")

// ReadExplainer lee el HTML explicativo de un cambio. La ruta se construye con la carpeta del
// cambio y el nombre de la lista blanca, nunca con texto del cliente.
func (s *Service) ReadExplainer(name string, kind explainer.Kind) ([]byte, error) {
	file := explainer.FileName(kind)
	if file == "" {
		return nil, ErrExplainerNotFound
	}
	location, err := s.locateIncrement(name)
	if err != nil {
		return nil, ErrExplainerNotFound
	}
	data, err := explainer.ReadFile(filepath.Join(location.path, file))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, explainer.ErrNotRegular) {
		return nil, ErrExplainerNotFound
	}
	return data, err
}

// incrementAcceptanceTests calcula el DTO de la batería con la misma función que el verbo
// `axiom sdd tests check` y el status. Si no se puede localizar el workspace, el DTO lleva `error`
// y el detalle se sirve igual.
func (s *Service) incrementAcceptanceTests(changeRoot string) *IncrementAcceptanceTestsDTO {
	dto := &IncrementAcceptanceTestsDTO{Cases: []AcceptanceCaseDTO{}, Findings: []AcceptanceFindingDTO{}}
	loc, err := workspace.Locate(s.getRootPath())
	if err != nil {
		dto.Error = err.Error()
		return dto
	}
	r := sddstatus.AcceptanceTestsFor(loc, changeRoot)
	dto.Active = r.Active
	dto.Environments = r.Environments
	dto.Present = r.Present
	dto.Error = r.DeclarationError
	if r.Error != "" {
		dto.Error = strings.TrimSpace(dto.Error + " " + r.Error)
	}
	if r.Missing {
		dto.Warning = string(acceptancetests.CodeMissing) + ": " + acceptancetests.MissingFinding().Message
	}
	if r.Present && r.Error == "" {
		dto.CaseCount = r.Report.Cases
		dto.Scenarios = AcceptanceCoverageDTO(r.Report.Scenarios)
		dto.Requirements = AcceptanceCoverageDTO(r.Report.Requirements)
		for _, c := range r.Report.Battery.Cases {
			dto.Cases = append(dto.Cases, AcceptanceCaseDTO{
				Line: c.Line, ID: c.ID, Role: c.Role, Type: c.Type, Priority: c.Priority,
				Preconditions: c.Preconditions, Steps: c.Steps, Expected: c.Expected,
				Cubre: c.CubreRaw, Environments: strings.Join(c.Environments, "; "),
			})
		}
	}
	for _, f := range r.Findings {
		dto.Findings = append(dto.Findings, AcceptanceFindingDTO{Code: string(f.Code), File: f.File, Line: f.Line, Message: f.Message})
	}
	dto.Marks = s.incrementAcceptanceMarks(loc, filepath.Base(changeRoot))
	return dto
}

// incrementExplainer calcula el DTO con la misma función de frescura que `axiom sdd status`.
func (s *Service) incrementExplainer(changeRoot string) IncrementExplainerDTO {
	store := sddstatus.ArtifactStoreOpenSpec
	if loc, err := workspace.Locate(s.getRootPath()); err == nil {
		if declared, ok := sddstatus.DeclaredArtifactStore(loc.PlanningHome); ok {
			store = declared
		}
	}
	r := sddstatus.ExplainerFreshness(changeRoot, store)
	dto := IncrementExplainerDTO{Sealed: string(r.Sealed), Enabled: r.Enabled, Error: r.Error, Items: []ExplainerDTO{}}
	if !r.Enabled {
		return dto
	}
	for _, item := range []struct {
		kind explainer.Kind
		proj *sddstatus.ExplainerArtifactProjection
	}{{explainer.KindSpec, r.Spec}, {explainer.KindDesign, r.Design}} {
		if item.proj != nil {
			dto.Items = append(dto.Items, ExplainerDTO{Kind: string(item.kind), State: item.proj.State, Error: item.proj.Error})
		}
	}
	return dto
}
