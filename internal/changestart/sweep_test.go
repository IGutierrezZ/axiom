package changestart

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/branch"
)

// seedRetiredLeftover deja en <v1>/.tmp/<cambio>/ un staging ya retirado cuyo
// borrado falló, con datos del work item dentro.
func seedRetiredLeftover(t *testing.T, env Env, change string) string {
	t.Helper()
	leftover := filepath.Join(env.tmpDir(change), "abandonado", "context", "work-item.md")
	writeFile(t, leftover, "# datos de un work item retirado\n")
	return leftover
}

// Si el borrado del staging recién retirado falla, la propia adopción barre el
// resto al terminar, y no toca los temporales de otro cambio, que pueden estar en
// uso por otro proceso.
func TestAdoptSweepsRetiredStagingLeftovers(t *testing.T) {
	env := preparedEnv(t, branch.LaneSDD)
	seedFullStaging(t, env, "2525")
	other := seedRetiredLeftover(t, env, "otro-cambio")
	// Falla solo el borrado del staging aparcado en <v1>/.tmp/<cambio>/<aleatorio>;
	// el barrido de <v1>/.tmp/<cambio> entero funciona.
	parking := env.tmpDir(adoptChange) + string(filepath.Separator)
	failed := false
	env.FS.RemoveAll = func(path string) error {
		if strings.HasPrefix(path, parking) {
			failed = true
			return errors.New("borrado fallido simulado")
		}
		return os.RemoveAll(path)
	}

	mustAdopt(t, env, newAdoptTracker(), LaneSDD)

	if !failed {
		t.Fatal("la prueba debe simular el fallo del borrado del staging aparcado")
	}
	if exists(env.tmpDir(adoptChange)) {
		t.Error("los restos retirados del staging del cambio deben barrerse al adoptar")
	}
	if exists(env.StagingDir(adoptChange)) {
		t.Error("el staging debe retirarse")
	}
	if !exists(other) {
		t.Error("los temporales de otro cambio no se tocan")
	}
}

// Repetir la adopción de un cambio ya adoptado barre los restos que dejó un
// borrado fallido, sin red y sin tocar el contexto adoptado.
func TestAlreadyAdoptedSweepsRetiredStagingLeftovers(t *testing.T) {
	env := preparedEnv(t, branch.LaneODD)
	seedFullStaging(t, env, "2525")
	tr := newAdoptTracker()
	mustAdopt(t, env, tr, LaneODD)
	calls := tr.calls

	leftover := seedRetiredLeftover(t, env, adoptChange)
	before := snapshotTree(t, destDir(env, LaneODD))

	res := mustAdopt(t, env, tr, LaneODD)
	if res.Status != StatusAlreadyAdopted {
		t.Fatalf("estado = %s, quiero %s", res.Status, StatusAlreadyAdopted)
	}
	if exists(leftover) || exists(env.tmpDir(adoptChange)) {
		t.Error("los restos retirados deben barrerse también con una adopción ya completa")
	}
	if tr.calls != calls {
		t.Error("una adopción completa no hace peticiones de red")
	}
	if !sameSnapshot(before, snapshotTree(t, destDir(env, LaneODD))) {
		t.Error("el contexto adoptado no se modifica")
	}
}
