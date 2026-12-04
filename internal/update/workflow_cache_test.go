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

// Los workflows manuales que compilan una revisión distinta de main corren con el
// ámbito de caché de main, y el código que ejecutan puede escribir en esa caché con
// el token del runner aunque ningún paso la use (alerta
// actions/cache-poisoning/poisonable-step). Por eso ningún workflow que firma o
// publica una release restaura caché, y los manuales tampoco la guardan.
func TestReleaseAndManualBuildWorkflowsDoNotUseCaches(t *testing.T) {
	for _, name := range []string{"release.yml", "promote-stable-rc.yml", "windows-artifact.yml"} {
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
