package settings

import (
	"strings"
	"testing"
)

// H-30 (prov:WEB:1): en multirepo, Ajustes ofrece el repositorio de specs junto a los de los roles,
// con sus campos por repositorio, y el parche admite fijar su rama de integración.
func TestReadOffersTheSpecsRepositoryOfAMultirepo(t *testing.T) {
	snap := readSnapshot(t, multiDoc)
	for _, field := range []string{"integration_branch", "branch_prefix", "promotion", "branch_template"} {
		mustEntry(t, snap, "repositories[repo-specs]."+field)
	}
	mustEntry(t, snap, "repositories[repo-backend].integration_branch")
}

func TestPatchSetsTheIntegrationBranchOfTheSpecsRepository(t *testing.T) {
	got := mustPatch(t, multiDoc, Patch{"repositories[./repo-specs].integration_branch": "main"})
	if want := "repositories:\n  - path: \"repo-specs\"\n    integration_branch: \"main\"\n"; !strings.Contains(got, want) {
		t.Fatalf("entrada del repositorio de specs:\n%s", got)
	}
}

// El repositorio de specs solo es un repositorio con ajustes propios en multirepo, y nunca cuando es
// la propia carpeta maestra.
func TestSpecsRepositoryIsNotACandidateOutsideAMultirepo(t *testing.T) {
	for _, p := range parseDocument([]byte(monoDoc)).repositoryCandidates() {
		if p == "openspec" {
			t.Errorf("monorepo embebido: el repositorio de specs no es candidato: %v", p)
		}
	}
	master := strings.Replace(multiDoc, `specs_repository: "repo-specs"`, `specs_repository: "."`, 1)
	for _, p := range parseDocument([]byte(master)).repositoryCandidates() {
		if p == "." {
			t.Errorf("la carpeta maestra no es un repositorio con ajustes propios: %v", p)
		}
	}
}
