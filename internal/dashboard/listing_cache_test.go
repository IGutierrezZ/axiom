package dashboard

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// countGit instala el git falso que cuenta procesos (gitcommon.Observe) y devuelve cómo leerlo. La
// prueba que lo usa no puede ser paralela: Observe es global.
func countGit(t *testing.T) func() []string {
	t.Helper()
	var mu sync.Mutex
	var processes []string
	gitcommon.Observe = func(dir string, args []string) {
		mu.Lock()
		defer mu.Unlock()
		processes = append(processes, strings.Join(args, " "))
	}
	t.Cleanup(func() { gitcommon.Observe = nil })
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		seen := processes
		processes = nil
		return seen
	}
}

// F1-2: con un worktree ODD registrado, un cambio pendiente de archivar y un archivado, la segunda
// ronda del listado sin cambios no lanza ningún git; cambiar el documento ODD del worktree invalida su
// entrada (se vuelve a evaluar y se ve el progreso nuevo) y la ronda siguiente vuelve a no lanzar git.
func TestIncrementsSecondRoundWithoutChangesLaunchesNoGit(t *testing.T) {
	ws := oddProject(t, map[string]string{
		"openspec/changes/y/proposal.md":                          "# y fusionado sin archivar\n",
		"openspec/changes/archive/2026-01-01-a/tasks.md":          "- [x] 1.1 a\n",
		"openspec/changes/archive/2026-01-01-a/archive-report.md": "# a\n",
	})
	worktree := oddWorktree(t, ws, branch.LaneSDD, "mi-feature")
	writeODD(t, worktree, "mi-feature", "# ODD: Mi feature\n- [ ] T1\n")
	svc := NewService(ws.Master)
	processes := countGit(t)

	first := getListing(t, svc)
	if cold := processes(); len(cold) == 0 {
		t.Fatalf("la primera ronda debía evaluar con git")
	}
	if !first.summary(t, "y", "active").PendingArchive {
		t.Fatalf("y debía figurar pendiente de archivar: %+v", first.list)
	}
	first.wantODD(t, "active:mi-feature")

	second := getListing(t, svc)
	if warm := processes(); len(warm) != 0 {
		t.Errorf("la segunda ronda sin cambios lanzó %d procesos git: %v", len(warm), warm)
	}
	if !second.summary(t, "y", "active").PendingArchive || second.oddItems()["active:mi-feature"].TasksTotal != 1 {
		t.Errorf("la ronda desde la caché debía dar el mismo listado: %+v", second.list)
	}

	writeODD(t, worktree, "mi-feature", "# ODD: Mi feature\n- [x] T1\n- [ ] T2\n")
	third := getListing(t, svc)
	if len(processes()) == 0 {
		t.Errorf("cambiar el documento ODD debía invalidar la entrada del worktree")
	}
	if item := third.oddItems()["active:mi-feature"]; item.TasksTotal != 2 || item.TasksCompleted != 1 {
		t.Errorf("el listado no vio el documento ODD cambiado: %+v", item)
	}
	getListing(t, svc)
	if warm := processes(); len(warm) != 0 {
		t.Errorf("tras reevaluar, la ronda siguiente sin cambios lanzó git: %v", warm)
	}

	// Un commit en la rama de integración cambia sus referencias e invalida también los pendientes.
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "z", "proposal.md"), "# z\n")
	commitAll(t, ws.Master, "feat: z")
	processes()
	if !getListing(t, svc).summary(t, "z", "active").PendingArchive {
		t.Errorf("z, recién fusionado, debía figurar pendiente de archivar")
	}
}
