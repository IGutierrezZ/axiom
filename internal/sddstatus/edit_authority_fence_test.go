package sddstatus

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// H-116: a checkbox inside a fenced code block is an example, never an edit target. The detector
// reads the plan with multirole.ScanTaskLines, like the role barrier, the dashboard and status.
func TestEditAuthorityIgnoresCheckboxesInsideFencedCodeBlocks(t *testing.T) {
	t.Parallel()
	workspace := t.TempDir()
	planning := filepath.Join(workspace, "planning")
	example := filepath.Join(workspace, "example-service")
	realService := filepath.Join(workspace, "real-service")
	initEditAuthorityGitRepo(t, planning, false)
	initEditAuthorityGitRepo(t, example, false)
	initEditAuthorityGitRepo(t, realService, false)

	onlyExamples := strings.Join([]string{
		"## Formato",
		"",
		"```markdown",
		"- [ ] 1.1 Update `../example-service/internal/api/handler.go`",
		"```",
		"",
		"~~~",
		"- [x] 1.2 Update `../example-service/cmd/main.go`",
		"~~~",
		"",
		"- [ ] 1.3 Update `internal/api/handler.go`",
		"",
	}, "\n")
	if got := detectUnauthorizedEditRoots(onlyExamples, planning, []string{planning}, identityRebase); len(got) != 0 {
		t.Fatalf("detectUnauthorizedEditRoots() = %v, want none: fenced checkboxes are examples", got)
	}
	blocking, future := detectUnauthorizedEditRootsForCurrentWorkUnit(onlyExamples, planning, []string{planning}, identityRebase)
	if len(blocking) != 0 || len(future) != 0 {
		t.Fatalf("detectUnauthorizedEditRootsForCurrentWorkUnit() = %v, %v, want none", blocking, future)
	}

	// A fenced example numbered 1 must not become the current work unit and hide a real unit 2.
	withRealTarget := strings.Join([]string{
		"```",
		"- [ ] 1.1 Update `../example-service/internal/api/handler.go`",
		"```",
		"- [x] 1.1 Done `internal/api/handler.go`",
		"- [ ] 2.1 Update `../real-service/internal/worker/consume.go`",
		"",
	}, "\n")
	blocking, future = detectUnauthorizedEditRootsForCurrentWorkUnit(withRealTarget, planning, []string{planning}, identityRebase)
	if want := []string{realPath(t, realService)}; !reflect.DeepEqual(blocking, want) || len(future) != 0 {
		t.Fatalf("blocking, future = %v, %v; want %v and none: the real pending unit 2 is the current one", blocking, future, want)
	}
}
