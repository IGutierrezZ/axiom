package dashboard

import (
	"strings"
	"testing"
)

// H-101 (prov:WEB:1): la barra de repositorios guarda su estado en shell.js, fuera de la caché de
// core/overview.js. Se engancha a resetProjectData con onProjectReset y descarta las respuestas de
// otra época, tanto del estado como de la comprobación del remoto. La lógica de época la prueba
// jstest/overview.test.mjs.
func TestRepoBarFollowsTheOpenProject(t *testing.T) {
	t.Parallel()
	src := readAsset(t, "js/shell.js")
	for _, marker := range []string{
		"onProjectReset(forgetRepos)", "function forgetRepos()", "reposStatus = null;",
	} {
		if !strings.Contains(src, marker) {
			t.Errorf("shell.js no contiene %q", marker)
		}
	}
	for _, fn := range []string{"async function loadRepos()", "export async function checkRemote("} {
		start := strings.Index(src, fn)
		if start < 0 {
			t.Fatalf("shell.js no contiene %q", fn)
		}
		body := src[start:]
		body = body[:strings.Index(body, "\n}\n")]
		if !strings.Contains(body, "const epoch = projectEpochNow();") || !strings.Contains(body, "isCurrentProject(epoch)") {
			t.Errorf("%s debe descartar la respuesta lanzada antes de cambiar de proyecto", fn)
		}
	}
}
