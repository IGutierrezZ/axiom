package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/fileprim"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// DefaultSchemaVersion define la versión actual del archivo de registro global.
const DefaultSchemaVersion = "1.0"

// Manager administra la persistencia y operaciones del catálogo global de proyectos. Las
// lecturas no bloquean el fichero: cada escritura lo reemplaza de forma atómica. Las mutaciones
// leen, modifican y escriben bajo el bloqueo de withWriteLock, que también ordena procesos.
type Manager struct {
	configPath string
	mu         sync.RWMutex
}

// NewManager crea un nuevo gestor. Si configPath es vacío, usa workspaces.json bajo
// system.AxiomDir: AXIOM_STATE_DIR si está definida y, si no, ~/.axiom.
func NewManager(configPath string) (*Manager, error) {
	if configPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("no se pudo determinar el directorio home del usuario: %w", err)
		}
		configPath = filepath.Join(system.AxiomDir(homeDir), "workspaces.json")
	}

	return &Manager{
		configPath: configPath,
	}, nil
}

// GetConfigPath retorna la ruta absoluta del archivo de configuración administrado.
func (m *Manager) GetConfigPath() string {
	return m.configPath
}

// Load lee el archivo workspaces.json. Si no existe, retorna una configuración vacía válida.
func (m *Manager) Load() (*HubConfig, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.loadUnlocked()
}

func (m *Manager) loadUnlocked() (*HubConfig, error) {
	var data []byte
	err := m.retryTransient(func() error {
		var err error
		data, err = os.ReadFile(m.configPath)
		return err
	})
	if errors.Is(err, fs.ErrNotExist) {
		return &HubConfig{
			Version:         DefaultSchemaVersion,
			ActiveWorkspace: "",
			Workspaces:      make([]WorkspaceRecord, 0),
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error leyendo %s: %w", m.configPath, err)
	}

	var cfg HubConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("error analizando JSON de %s: %w", m.configPath, err)
	}

	if cfg.Workspaces == nil {
		cfg.Workspaces = make([]WorkspaceRecord, 0)
	}
	if cfg.Version == "" {
		cfg.Version = DefaultSchemaVersion
	}
	if err := checkSchemaVersion(m.configPath, cfg.Version); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// checkSchemaVersion falla cerrado ante un registro de una versión mayor de esquema que esta
// versión de Axiom no conoce: reescribirlo perdería los campos que no entiende. Como toda
// mutación carga antes de escribir, ese fichero nunca se sobrescribe.
func checkSchemaVersion(path, version string) error {
	supported, _, _ := strings.Cut(DefaultSchemaVersion, ".")
	supportedMajor, _ := strconv.Atoi(supported)
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	if err != nil || n < 1 {
		return fmt.Errorf("%s declara una versión de esquema no válida («%s»; esta versión de Axiom admite %s): no se ha modificado el fichero", path, version, DefaultSchemaVersion)
	}
	if n > supportedMajor {
		return fmt.Errorf("%s lo escribió una versión más nueva de Axiom (esquema %s; esta versión admite %s): actualiza Axiom; no se ha modificado el fichero", path, version, DefaultSchemaVersion)
	}
	return nil
}

// saveUnlocked escribe el registro con la secuencia de registry.Save: un temporal privado en la
// misma carpeta, Sync, reemplazo atómico sin borrar antes el fichero (MoveFileEx en Windows) y
// Sync de la carpeta. El fichero queda con permisos 0600. Quien llama tiene el bloqueo de
// withWriteLock.
func (m *Manager) saveUnlocked(cfg *HubConfig) error {
	dir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("error creando directorio %s: %w", dir, err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("error serializando configuración del hub: %w", err)
	}

	temporary, err := os.CreateTemp(dir, "."+filepath.Base(m.configPath)+"-*.tmp")
	if err != nil {
		return fmt.Errorf("error creando el temporal de %s: %w", m.configPath, err)
	}
	temporaryPath := temporary.Name()
	defer func() { _ = os.Remove(temporaryPath) }()
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("error fijando los permisos del temporal de %s: %w", m.configPath, err)
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("error escribiendo el temporal de %s: %w", m.configPath, err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("error sincronizando el temporal de %s: %w", m.configPath, err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("error cerrando el temporal de %s: %w", m.configPath, err)
	}
	if err := m.retryTransient(func() error { return fileprim.ReplaceAtomic(temporaryPath, m.configPath) }); err != nil {
		return fmt.Errorf("error reemplazando %s: %w", m.configPath, err)
	}
	if err := fileprim.SyncDirectory(dir); err != nil {
		return fmt.Errorf("error sincronizando el directorio %s: %w", dir, err)
	}
	return nil
}

// Una lectura del registro no toma el bloqueo. En Windows, mientras un lector tiene el fichero
// abierto, el reemplazo puede fallar un instante (y viceversa): esas operaciones se repiten un
// número acotado de veces antes de dar el error. La clasificación es la de fileprim; la espera
// es propia, de 50 intentos de 10 ms, porque la contención es entre procesos de Axiom y dura
// lo que una lectura, no lo que la inspección de un antivirus.
var hubBusyRetry = fileprim.BusyPolicy{
	Delays:    slices.Repeat([]time.Duration{10 * time.Millisecond}, 49),
	Sleep:     time.Sleep,
	Transient: fileprim.TransientBusy,
}

// retryTransient repite op sobre el registro mientras falle por una causa pasajera de la
// plataforma.
func (m *Manager) retryTransient(op func() error) error {
	return hubBusyRetry.Do(m.configPath, op)
}

// Register incorpora o actualiza un workspace en el catálogo global.
func (m *Manager) Register(path, name, topology string) (*WorkspaceRecord, error) {
	return m.register(path, name, topology, WorktreePrefs{})
}

// RegisterWithWorktreePrefs registra el proyecto como Register y aplica las preferencias de
// worktree que no están vacías (RF-HUB-08). Valida primero: un valor inválido no registra ni
// toca el hub. Es una fusión, no una sustitución: re-registrar con solo el modo conserva la
// raíz ya guardada y viceversa. El alta y las preferencias se escriben juntas, en una sola
// escritura dentro del mismo bloqueo.
func (m *Manager) RegisterWithWorktreePrefs(path, name, topology string, p WorktreePrefs) (*WorkspaceRecord, error) {
	if err := ValidateWorktreePrefs(p); err != nil {
		return nil, err
	}
	return m.register(path, name, topology, p)
}

func (m *Manager) register(path, name, topology string, p WorktreePrefs) (*WorkspaceRecord, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("ruta de workspace inválida: %w", err)
	}

	if IsGitWorktree(absPath) {
		return nil, linkedWorktreeRefusal(absPath)
	}
	explicitName := strings.TrimSpace(name) != ""
	name, topology = declaredIdentity(absPath, name, topology)

	var registered WorkspaceRecord
	err = m.withWriteLock(func() error {
		cfg, err := m.loadUnlocked()
		if err != nil {
			return err
		}
		i := upsertWorkspace(cfg, absPath, name, topology, explicitName)
		if p.Mode != "" {
			cfg.Workspaces[i].WorktreeMode = p.Mode
		}
		if p.Root != "" {
			cfg.Workspaces[i].WorktreeRoot = p.Root
		}
		if err := m.saveUnlocked(cfg); err != nil {
			return err
		}
		registered = cfg.Workspaces[i]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &registered, nil
}

// upsertWorkspace incorpora absPath al catálogo o, si ya está por su ruta normalizada, actualiza
// su nombre, topología y último acceso. Devuelve el índice de la entrada. Sin nombre explícito
// (explicitName false), una entrada existente conserva el nombre que ya tenía (H-120): la
// auto-alta del panel no pisa el que la persona dio en el hub. Solo un nombre vacío o el de la
// carpeta, que es el valor por defecto, pasa al nombre recibido (workspace.name).
func upsertWorkspace(cfg *HubConfig, absPath, name, topology string, explicitName bool) int {
	folderName := filepath.Base(absPath)
	if name == "" {
		name = folderName
	}
	if topology == "" {
		topology = "monorepo-embedded"
	}

	now := time.Now()
	cleanPath := filepath.Clean(absPath)
	isCfg := isConfiguredAt(cleanPath)

	// Verificar si ya existe por ruta normalizada
	for i, w := range cfg.Workspaces {
		if strings.EqualFold(filepath.Clean(w.Path), cleanPath) {
			if current := strings.TrimSpace(w.Name); explicitName || current == "" || strings.EqualFold(current, folderName) {
				cfg.Workspaces[i].Name = name
			}
			cfg.Workspaces[i].Topology = topology
			cfg.Workspaces[i].LastAccessed = now
			cfg.Workspaces[i].IsConfigured = isCfg

			if cfg.ActiveWorkspace == "" {
				cfg.ActiveWorkspace = cfg.Workspaces[i].ID
			}
			return i
		}
	}

	// Generar ID único
	baseID := slugify(name)
	if baseID == "" {
		baseID = "project"
	}
	uniqueID := baseID
	counter := 1
	for {
		collision := false
		for _, w := range cfg.Workspaces {
			if w.ID == uniqueID {
				collision = true
				break
			}
		}
		if !collision {
			break
		}
		counter++
		uniqueID = fmt.Sprintf("%s-%d", baseID, counter)
	}

	cfg.Workspaces = append(cfg.Workspaces, WorkspaceRecord{
		ID:           uniqueID,
		Name:         name,
		Path:         cleanPath,
		Topology:     topology,
		RegisteredAt: now,
		LastAccessed: now,
		IsConfigured: isCfg,
	})
	if cfg.ActiveWorkspace == "" {
		cfg.ActiveWorkspace = uniqueID
	}
	return len(cfg.Workspaces) - 1
}

// Unregister elimina un proyecto del catálogo sin alterar sus archivos físicos.
func (m *Manager) Unregister(idOrPath string) error {
	return m.withWriteLock(func() error {
		cfg, err := m.loadUnlocked()
		if err != nil {
			return err
		}

		targetIndex := -1
		cleanTarget := filepath.Clean(idOrPath)

		for i, w := range cfg.Workspaces {
			if w.ID == idOrPath || strings.EqualFold(filepath.Clean(w.Path), cleanTarget) {
				targetIndex = i
				break
			}
		}

		if targetIndex == -1 {
			return fmt.Errorf("no se encontró ningún workspace coincidente con '%s'", idOrPath)
		}

		removedID := cfg.Workspaces[targetIndex].ID
		cfg.Workspaces = append(cfg.Workspaces[:targetIndex], cfg.Workspaces[targetIndex+1:]...)

		if cfg.ActiveWorkspace == removedID {
			if len(cfg.Workspaces) > 0 {
				cfg.ActiveWorkspace = cfg.Workspaces[0].ID
			} else {
				cfg.ActiveWorkspace = ""
			}
		}

		return m.saveUnlocked(cfg)
	})
}

// Prune elimina del catálogo global aquellos workspaces cuya ruta física ya no existe
// o corresponde a un worktree de git. Retorna los IDs de los workspaces purgados.
func (m *Manager) Prune() ([]string, error) {
	var pruned []string
	err := m.withWriteLock(func() error {
		cfg, err := m.loadUnlocked()
		if err != nil {
			return err
		}

		valid := make([]WorkspaceRecord, 0, len(cfg.Workspaces))
		for _, w := range cfg.Workspaces {
			cleanPath := filepath.Clean(w.Path)
			if !dirExists(cleanPath) || IsGitWorktree(cleanPath) {
				pruned = append(pruned, w.ID)
				continue
			}
			valid = append(valid, w)
		}

		if len(pruned) == 0 {
			return nil
		}

		cfg.Workspaces = valid

		// Si el workspace activo fue purgado, reasignar al primero disponible o limpiar
		activeRemoved := true
		for _, w := range cfg.Workspaces {
			if w.ID == cfg.ActiveWorkspace {
				activeRemoved = false
				break
			}
		}
		if activeRemoved {
			if len(cfg.Workspaces) > 0 {
				cfg.ActiveWorkspace = cfg.Workspaces[0].ID
			} else {
				cfg.ActiveWorkspace = ""
			}
		}

		return m.saveUnlocked(cfg)
	})
	if err != nil {
		return nil, err
	}
	return pruned, nil
}

// List retorna todos los proyectos registrados con su estado de configuración actualizado.
func (m *Manager) List() ([]WorkspaceRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cfg, err := m.loadUnlocked()
	if err != nil {
		return nil, err
	}

	result := make([]WorkspaceRecord, len(cfg.Workspaces))
	for i, w := range cfg.Workspaces {
		result[i] = w
		result[i].IsConfigured = isConfiguredAt(w.Path)
	}

	return result, nil
}

// SetActive establece cuál es el workspace activo del desarrollador.
func (m *Manager) SetActive(idOrPath string) (*WorkspaceRecord, error) {
	var active *WorkspaceRecord
	err := m.withWriteLock(func() error {
		cfg, err := m.loadUnlocked()
		if err != nil {
			return err
		}

		cleanTarget := filepath.Clean(idOrPath)
		for i, w := range cfg.Workspaces {
			if w.ID == idOrPath || strings.EqualFold(filepath.Clean(w.Path), cleanTarget) {
				cfg.ActiveWorkspace = w.ID
				cfg.Workspaces[i].LastAccessed = time.Now()
				cfg.Workspaces[i].IsConfigured = isConfiguredAt(w.Path)

				if err := m.saveUnlocked(cfg); err != nil {
					return err
				}
				active = &cfg.Workspaces[i]
				return nil
			}
		}

		return fmt.Errorf("workspace '%s' no encontrado en el catálogo", idOrPath)
	})
	if err != nil {
		return nil, err
	}
	return active, nil
}

// GetActive resuelve el workspace activo actual con fallback inteligente.
func (m *Manager) GetActive() (*WorkspaceRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cfg, err := m.loadUnlocked()
	if err != nil {
		return nil, err
	}

	// 1. Probar active_workspace configurado
	if cfg.ActiveWorkspace != "" {
		for _, w := range cfg.Workspaces {
			if w.ID == cfg.ActiveWorkspace {
				w.IsConfigured = isConfiguredAt(w.Path)
				return &w, nil
			}
		}
	}

	// 2. Si no hay activo configurado pero hay workspaces, retornar el primero
	if len(cfg.Workspaces) > 0 {
		w := cfg.Workspaces[0]
		w.IsConfigured = isConfiguredAt(w.Path)
		return &w, nil
	}

	return nil, errors.New("no hay ningún workspace registrado en el hub")
}

// FindWorkspace busca un workspace por ID, nombre o ruta.
func (m *Manager) FindWorkspace(idOrPath string) (*WorkspaceRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	cfg, err := m.loadUnlocked()
	if err != nil {
		return nil, err
	}

	cleanTarget := filepath.Clean(idOrPath)
	for _, w := range cfg.Workspaces {
		if w.ID == idOrPath || strings.EqualFold(w.Name, idOrPath) || strings.EqualFold(filepath.Clean(w.Path), cleanTarget) {
			w.IsConfigured = isConfiguredAt(w.Path)
			return &w, nil
		}
	}

	return nil, fmt.Errorf("workspace '%s' no encontrado", idOrPath)
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			sb.WriteRune(r)
		} else if r == ' ' || r == '/' || r == '\\' || r == '.' {
			sb.WriteRune('-')
		}
	}
	res := sb.String()
	for strings.Contains(res, "--") {
		res = strings.ReplaceAll(res, "--", "-")
	}
	return strings.Trim(res, "-")
}
