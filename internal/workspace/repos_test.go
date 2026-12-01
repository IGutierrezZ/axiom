package workspace

import (
	"path/filepath"
	"testing"
)

func TestProjectRepositoriesOrdersSpecsFirstAndResolvesAgainstMaster(t *testing.T) {
	master := filepath.Join(t.TempDir(), "maestra")
	loc := Location{Master: master, Config: &WorkspaceConfig{
		Workspace: WorkspaceSection{SpecsRepository: "specs"},
		Roles: map[string]RoleConfig{
			"web": {Repositories: []RepositoryEntry{{Path: "web-b"}, {Path: "web-a"}}},
			"api": {Repositories: []RepositoryEntry{{Path: "api"}}},
		},
	}}
	got := ProjectRepositories(loc)
	want := []ProjectRepo{
		{Kind: RepoKindSpecs, Declared: "specs", Dir: filepath.Join(master, "specs")},
		{Kind: RepoKindRole, Role: "api", Declared: "api", Dir: filepath.Join(master, "api")},
		{Kind: RepoKindRole, Role: "web", Declared: "web-a", Dir: filepath.Join(master, "web-a")},
		{Kind: RepoKindRole, Role: "web", Declared: "web-b", Dir: filepath.Join(master, "web-b")},
	}
	if len(got) != len(want) {
		t.Fatalf("repositorios = %+v, se esperaban %d", got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("repositorio %d = %+v, se esperaba %+v", i, got[i], want[i])
		}
	}
}

func TestProjectRepositoriesWithoutConfigIsTheMasterFolder(t *testing.T) {
	got := ProjectRepositories(Location{Master: "/p"})
	if len(got) != 1 || got[0].Kind != RepoKindSpecs || got[0].Dir != "/p" {
		t.Fatalf("sin configuración debe salir solo la carpeta maestra: %+v", got)
	}
}
