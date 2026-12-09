package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// H-01: el alta multirepo completa se hace con opciones de `axiom init`, sin preguntas: el
// repositorio de specs, la rama de integración y los roles con sus repositorios y su tecnología.
func TestInitMultirepoTakesSpecsRepositoryRolesAndIntegrationBranchFromOptions(t *testing.T) {
	_, master := prefsHub(t)
	prompts := registrationConsole(t, false, nil)

	code, out := initProject(t, "--path", master, "--topology", "multirepo",
		"--specs-repo", "repo-specs", "--integration-branch", "develop",
		"--role", "backend=repo-api", "--role", "frontend=repo-web, repo-ds",
		"--role-tech", "backend=dotnet", "--role-tech", "frontend=angular,cypress")

	if code != 0 {
		t.Fatalf("init salió con %d:\n%s", code, out)
	}
	if prompts.Len() != 0 {
		t.Errorf("con opciones no se pregunta:\n%s", prompts)
	}
	if _, err := os.Stat(filepath.Join(master, workspace.WorkspacePointerFilename)); err != nil {
		t.Errorf("falta el puntero de la carpeta maestra: %v", err)
	}
	cfg, err := workspace.LoadConfig(filepath.Join(master, "repo-specs", "axiom.yaml"))
	if err != nil {
		t.Fatalf("axiom.yaml del repositorio de specs: %v", err)
	}
	if cfg.Workspace.Topology != workspace.TopologyMultirepo || cfg.Workspace.SpecsRepository != "repo-specs" {
		t.Errorf("workspace = %+v, se esperaba multirepo con specs_repository repo-specs", cfg.Workspace)
	}
	wantRepos := map[string][]string{"backend": {"repo-api"}, "frontend": {"repo-web", "repo-ds"}}
	wantTech := map[string][]string{"backend": {"dotnet"}, "frontend": {"angular", "cypress"}}
	if len(cfg.Roles) != len(wantRepos) {
		t.Fatalf("roles = %v, se esperaban backend y frontend", cfg.Roles)
	}
	for key, repos := range wantRepos {
		role, ok := cfg.Roles[key]
		if !ok {
			t.Fatalf("falta el rol %s: %v", key, cfg.Roles)
		}
		var got []string
		for _, r := range role.Repositories {
			got = append(got, r.Path)
		}
		if strings.Join(got, ",") != strings.Join(repos, ",") {
			t.Errorf("repositorios de %s = %v, se esperaban %v", key, got, repos)
		}
		if strings.Join(role.Tech, ",") != strings.Join(wantTech[key], ",") {
			t.Errorf("tecnología de %s = %v, se esperaba %v", key, role.Tech, wantTech[key])
		}
	}
	if cfg.Git == nil || cfg.Git.IntegrationBranch != "develop" {
		t.Errorf("git = %+v, se esperaba integration_branch develop", cfg.Git)
	}
}

// H-01: una opción de rol mal escrita se rechaza antes de escribir ni registrar nada.
func TestInitRejectsMalformedRoleOptionsWithoutWriting(t *testing.T) {
	cases := map[string][]string{
		"rol sin repositorio":       {"--role", "backend"},
		"rol con clave vacía":       {"--role", "=repo-api"},
		"rol repetido":              {"--role", "backend=repo-api", "--role", "backend=repo-otro"},
		"tecnología de rol ausente": {"--role", "backend=repo-api", "--role-tech", "qa=cypress"},
		"tecnología sin valores":    {"--role", "backend=repo-api", "--role-tech", "backend="},
		"specs fuera de multirepo":  {"--topology", "monorepo-embedded", "--specs-repo", "repo-specs"},
		"roles fuera de multirepo":  {"--topology", "monorepo-embedded", "--role", "backend=repo-api"},
		"rama de integración rota":  {"--integration-branch", "rama con espacios"},
	}
	for name, extra := range cases {
		t.Run(name, func(t *testing.T) {
			manager, master := prefsHub(t)
			registrationConsole(t, false, nil)
			args := append([]string{"--path", master}, extra...)
			if !containsArg(extra, "--topology") {
				args = append(args, "--topology", "multirepo")
			}

			code, out := initProject(t, args...)

			if code == 0 {
				t.Fatalf("init debía rechazarse:\n%s", out)
			}
			entries, _ := os.ReadDir(master)
			if len(entries) != 0 {
				t.Errorf("no debía escribirse nada en %s y hay %d entradas", master, len(entries))
			}
			cfg, err := manager.Load()
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Workspaces) != 0 {
				t.Errorf("no debía registrarse el proyecto: %+v", cfg.Workspaces)
			}
		})
	}
}

func containsArg(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}
