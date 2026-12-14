package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// roleBarrier evalúa la barrera del cambio con multirole.EvaluateBarrier, como `axiom role
// status|barrier`, y añade a su lista de tareas diferidas las que llevan el marcador `[diferida: …]`
// en los planes del cambio (H-206), las mismas que `axiom sdd status` lista en `deferredTasks`. La
// barrera solo lista las pendientes de los roles `deferred`, que son las que se migran al
// acumulativo; las del marcador siguen en su plan y llevan su motivo (Reason).
func roleBarrier(changeDir, change string, roles []multirole.RoleAssignment) (*multirole.BarrierReport, error) {
	report, err := multirole.EvaluateBarrier(changeDir, change, roles)
	if err != nil {
		return nil, err
	}
	paths, err := sddstatus.ChangeArtifactPaths(changeDir)
	if err != nil {
		return report, nil
	}
	for _, file := range paths.Tasks {
		content, readErr := os.ReadFile(file)
		if readErr != nil {
			continue
		}
		name := filepath.Base(file)
		role := taskFileRole(name, roles)
		for _, task := range multirole.ScanTaskLines(string(content)) {
			if !task.Deferred() {
				continue
			}
			report.DeferredTasks = append(report.DeferredTasks, multirole.DeferredTask{Change: change, Role: role,
				TaskText: task.Text, ChangeDirRef: fmt.Sprintf("%s:%d", name, task.Line), Reason: task.DeferredReason})
		}
	}
	return report, nil
}

// taskFileRole es el rol de un plan: el de `tasks.<rol>.md` o, con `tasks.md`, el único rol del
// elenco. Sin rol único, `tasks.md` no es de ningún rol.
func taskFileRole(name string, roles []multirole.RoleAssignment) string {
	if rest, ok := strings.CutPrefix(name, "tasks."); ok {
		if role, ok := strings.CutSuffix(rest, ".md"); ok && role != "" {
			return role
		}
	}
	if len(roles) == 1 {
		return roles[0].Role
	}
	return ""
}
