package releasepolicy

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"gopkg.in/yaml.v3"
)

// Las notas de release agrupan los commits por su asunto (docs/versionado.md).
// goreleaser solo comprueba los grupos al publicar: esta prueba repite su
// reparto (el primer grupo cuya regexp encaja se queda el commit; uno sin regexp
// recoge el resto) sobre asuntos de ejemplo.
func TestChangelogGroupsClassifyConventionalCommits(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Changelog struct {
			Groups []struct {
				Title  string `yaml:"title"`
				Regexp string `yaml:"regexp"`
			} `yaml:"groups"`
		} `yaml:"changelog"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatalf("leer .goreleaser.yaml: %v", err)
	}
	groups := config.Changelog.Groups
	if len(groups) == 0 {
		t.Fatal(".goreleaser.yaml no declara changelog.groups")
	}
	if last := groups[len(groups)-1]; last.Regexp != "" {
		t.Fatalf("el último grupo (%q) debe recoger el resto, sin regexp: goreleaser omite los commits que no encajan", last.Title)
	}
	patterns := make([]*regexp.Regexp, len(groups))
	for i, group := range groups {
		if group.Regexp == "" {
			continue
		}
		pattern, err := regexp.Compile(group.Regexp)
		if err != nil {
			t.Fatalf("la regexp del grupo %q no compila: %v", group.Title, err)
		}
		patterns[i] = pattern
	}
	classify := func(subject string) string {
		for i, group := range groups {
			if patterns[i] == nil || patterns[i].MatchString(subject) {
				return group.Title
			}
		}
		return ""
	}

	cases := []struct{ subject, want string }{
		{"feat!: retirar el verbo review", "Cambios incompatibles"},
		{"refactor(release-notes)!: cambiar el esquema de gates.yaml", "Cambios incompatibles"},
		{"fix(cli)!: --json deja de aceptar texto libre", "Cambios incompatibles"},
		{"feat(cli): axiom diagnose", "Novedades"},
		{"feat: notas agrupadas", "Novedades"},
		{"fix(branch): done rechaza la rama de archivado", "Correcciones"},
		{"fix: aviso!: con signo en el texto", "Correcciones"},
		{"refactor(cli): extraer el resolvedor", "Otros cambios"},
		{"Merge pull request #424 from IGutierrezZ/refactor/retirar-promote-stable-rc", "Otros cambios"},
	}
	for _, tc := range cases {
		if got := classify(tc.subject); got != tc.want {
			t.Errorf("%q cae en %q; quiero %q", tc.subject, got, tc.want)
		}
	}
}
