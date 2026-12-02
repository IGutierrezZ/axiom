package hub

import (
	"fmt"
	"os"
	"path/filepath"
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
	errs := make(chan error, 2*perManager)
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
