package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

var memUpdateCall = regexp.MustCompile(`mem_update\([^\n]*`)

// Engram exige `expected_project` en `mem_update` (H-256): sin él, la copia de
// Engram de las tareas no se actualiza. Toda llamada escrita en los textos
// instalados tiene que pasarlo.
func TestMemUpdateCallsPassTheExpectedProject(t *testing.T) {
	calls := 0
	err := fs.WalkDir(FS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		for _, call := range memUpdateCall.FindAllString(MustRead(path), -1) {
			calls++
			if !strings.Contains(call, "expected_project:") {
				t.Errorf("%s: falta expected_project en %q", path, call)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir error = %v", err)
	}
	if calls == 0 {
		t.Error("ningún texto llama a mem_update")
	}
	const skill = "skills/sdd-apply/SKILL.md"
	const update = "`mem_update` the `tasks` observation"
	content := MustRead(skill)
	if got, want := strings.Count(content, update+", with `expected_project: \"{project}\"`"), strings.Count(content, update); want == 0 || got != want {
		t.Errorf("%s: %d de %d menciones llevan expected_project", skill, got, want)
	}
}
