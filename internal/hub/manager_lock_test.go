package hub

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

// Dos gestores sobre el mismo fichero son dos procesos (la CLI y el panel): cada uno tiene su
// propio mutex y solo el bloqueo de fichero los ordena. Ninguna de sus altas concurrentes se
// pierde.
func TestTwoManagersWritingConcurrentlyLoseNoRegistration(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "state", "workspaces.json")
	managers := make([]*Manager, 2)
	for i := range managers {
		m, err := NewManager(configPath)
		if err != nil {
			t.Fatal(err)
		}
		managers[i] = m
	}

	const perManager = 12
	var wg sync.WaitGroup
	errs := make(chan error, 4*perManager)
	// Lectores sin bloqueo, como el sondeo del panel, mientras los dos gestores escriben.
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for _, m := range managers {
		readers.Add(1)
		go func(m *Manager) {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, err := m.List(); err != nil {
					errs <- fmt.Errorf("lectura concurrente: %w", err)
					return
				}
			}
		}(m)
	}
	for mi, m := range managers {
		for j := 0; j < perManager; j++ {
			dir := filepath.Join(root, fmt.Sprintf("proyecto-%d-%d", mi, j))
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			wg.Add(1)
			go func(m *Manager, dir string) {
				defer wg.Done()
				if _, err := m.Register(dir, "", ""); err != nil {
					errs <- err
					return
				}
				if _, _, err := m.SetAutofetch(dir, true); err != nil {
					errs <- err
				}
			}(m, dir)
		}
	}
	wg.Wait()
	close(stop)
	readers.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("una mutación concurrente falló: %v", err)
	}

	list, err := managers[0].List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2*perManager {
		t.Fatalf("se perdieron altas: hay %d proyectos registrados, se esperaban %d", len(list), 2*perManager)
	}
	for _, w := range list {
		if !w.Autofetch {
			t.Fatalf("se perdió el autofetch de %s", w.Path)
		}
	}
}

// RegisterWithWorktreePrefs escribe el alta y las preferencias en una sola escritura: el fichero
// nunca queda con el proyecto registrado y sin sus preferencias.
func TestRegisterWithWorktreePrefsWritesOnce(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "workspaces.json")
	m, err := NewManager(configPath)
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "proyecto")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	worktrees := filepath.Join(root, "wt")
	rec, err := m.RegisterWithWorktreePrefs(project, "", "", WorktreePrefs{Mode: WorktreeModeWorktree, Root: worktrees})
	if err != nil {
		t.Fatal(err)
	}
	if rec.WorktreeMode != WorktreeModeWorktree || rec.WorktreeRoot != worktrees {
		t.Fatalf("entrada devuelta sin preferencias: %+v", rec)
	}

	// Re-registrar solo con el modo conserva la raíz ya guardada.
	rec, err = m.RegisterWithWorktreePrefs(project, "", "", WorktreePrefs{Mode: WorktreeModeAsk})
	if err != nil {
		t.Fatal(err)
	}
	if rec.WorktreeMode != WorktreeModeAsk || rec.WorktreeRoot != worktrees {
		t.Fatalf("la fusión de preferencias no conservó la raíz: %+v", rec)
	}
	cfg, err := m.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Workspaces) != 1 || cfg.Workspaces[0].WorktreeMode != WorktreeModeAsk || cfg.Workspaces[0].WorktreeRoot != worktrees {
		t.Fatalf("registro persistido inesperado: %+v", cfg.Workspaces)
	}
}

// writeHubForTest persiste cfg tal cual, bajo el mismo bloqueo que una mutación. Sustituye al
// antiguo Manager.Save, que solo usaban las pruebas.
func writeHubForTest(t *testing.T, m *Manager, cfg *HubConfig) {
	t.Helper()
	if err := m.withWriteLock(func() error { return m.saveUnlocked(cfg) }); err != nil {
		t.Fatal(err)
	}
}

// Un registro escrito por una versión mayor más nueva de Axiom falla cerrado: ni se carga ni
// lo sobrescribe ninguna mutación, y el mensaje pide actualizar.
func TestFutureMajorSchemaVersionFailsClosedWithoutOverwriting(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "workspaces.json")
	project := filepath.Join(root, "proyecto")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	original := []byte(`{"version":"2.0","active_workspace":"p","workspaces":[{"id":"p","path":"/x","campo_nuevo":true}]}`)
	if err := os.WriteFile(configPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(configPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := m.Load(); err == nil || !strings.Contains(err.Error(), "actualiza Axiom") {
		t.Fatalf("Load debe rechazar la versión 2.0 pidiendo actualizar, obtuvo: %v", err)
	}
	mutations := map[string]func() error{
		"Register":         func() error { _, err := m.Register(project, "", ""); return err },
		"Unregister":       func() error { return m.Unregister("p") },
		"Prune":            func() error { _, err := m.Prune(); return err },
		"SetActive":        func() error { _, err := m.SetActive("p"); return err },
		"SetWorktreePrefs": func() error { _, err := m.SetWorktreePrefs("p", WorktreePrefs{Mode: WorktreeModeAsk}); return err },
		"SetAutofetch":     func() error { _, _, err := m.SetAutofetch("p", true); return err },
	}
	for name, mutate := range mutations {
		if err := mutate(); err == nil || !strings.Contains(err.Error(), "versión más nueva") {
			t.Errorf("%s debe fallar cerrado ante la versión 2.0, obtuvo: %v", name, err)
		}
	}
	got, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("el registro de la versión más nueva se sobrescribió:\n%s", got)
	}
}

// Una versión menor más nueva de la mayor 1 se sigue leyendo.
func TestNewerMinorSchemaVersionStillLoads(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "workspaces.json")
	if err := os.WriteFile(configPath, []byte(`{"version":"1.7","workspaces":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Load(); err != nil {
		t.Fatalf("la versión 1.7 debe cargarse: %v", err)
	}
}

// La escritura deja el registro con permisos 0600, también si antes tenía 0644, y no deja
// temporales en la carpeta.
func TestSaveWritesAPrivateFileAndNoTemporaries(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "workspaces.json")
	if err := os.WriteFile(configPath, []byte(`{"version":"1.0","workspaces":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(configPath)
	if err != nil {
		t.Fatal(err)
	}
	project := filepath.Join(root, "proyecto")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Register(project, "", ""); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(configPath)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("permisos de %s = %o, se esperaba 600", configPath, perm)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("quedó un temporal: %s", e.Name())
		}
	}
}
