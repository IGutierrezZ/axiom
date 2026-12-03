package update

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type workflowSteps struct {
	Permissions map[string]string `yaml:"permissions"`
	Jobs        map[string]struct {
		Steps []struct {
			Uses string            `yaml:"uses"`
			With map[string]string `yaml:"with"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func parseWorkflow(t *testing.T, name string) workflowSteps {
	t.Helper()
	var wf workflowSteps
	if err := yaml.Unmarshal([]byte(readRepositoryFile(t, ".github", "workflows", name)), &wf); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return wf
}

// Los workflows manuales que compilan una revisión distinta de main corren con los
// privilegios de main: si setup-go guardase su caché, el código compilado podría
// envenenar la que leen después los workflows de main, release incluida
// (alerta actions/cache-poisoning/poisonable-step).
func TestWorkflowsBuildingOtherRevisionsDoNotWriteCaches(t *testing.T) {
	for _, name := range []string{"promote-stable-rc.yml", "windows-artifact.yml"} {
		wf := parseWorkflow(t, name)
		found := 0
		for jobName, job := range wf.Jobs {
			for _, step := range job.Steps {
				if strings.HasPrefix(step.Uses, "actions/cache@") || strings.HasPrefix(step.Uses, "actions/cache/") {
					t.Errorf("%s/%s: no debe usar actions/cache (%s)", name, jobName, step.Uses)
				}
				if !strings.HasPrefix(step.Uses, "actions/setup-go@") {
					continue
				}
				found++
				if step.With["cache"] != "false" {
					t.Errorf("%s/%s: setup-go necesita `cache: false`, tiene %q", name, jobName, step.With["cache"])
				}
			}
		}
		if found == 0 {
			t.Errorf("%s: no se encontró ningún paso setup-go que comprobar", name)
		}
	}
}

// pr-check solo lee la PR con GITHUB_TOKEN: su permiso es de lectura y nada más
// (alerta actions/missing-workflow-permissions).
func TestPRCheckWorkflowTokenIsReadOnly(t *testing.T) {
	wf := parseWorkflow(t, "pr-check.yml")
	if len(wf.Permissions) != 1 || wf.Permissions["pull-requests"] != "read" {
		t.Fatalf("pr-check.yml debe declarar solo `pull-requests: read`, tiene %v", wf.Permissions)
	}
}
