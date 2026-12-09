package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/gitidentity"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// gitIdentityGap es un repositorio del proyecto sin identidad git completa y las claves
// que le faltan (gitidentity.KeyName, gitidentity.KeyEmail).
type gitIdentityGap struct {
	Dir     string
	Missing []string
}

// projectGitIdentityGaps devuelve los repositorios git del proyecto (la carpeta maestra
// si lo es, el de specs y los de rol, sin repetir) cuya identidad git no está completa.
// Lee la configuración efectiva de cada uno (local, global y de sistema) con la misma
// lectura que el actor de compuertas y kickoff: sin identidad registran «cli» (H-25).
func projectGitIdentityGaps(loc workspace.Location) []gitIdentityGap {
	var dirs []string
	add := func(dir string) {
		dir = filepath.Clean(dir)
		if !isDoctorDir(dir) || !isGitCheckout(dir) || containsDirectory(dirs, dir) {
			return
		}
		dirs = append(dirs, dir)
	}
	add(loc.Master)
	for _, repo := range workspace.ProjectRepositories(loc) {
		add(repo.Dir)
	}
	var gaps []gitIdentityGap
	for _, dir := range dirs {
		if identity := gitidentity.Resolve(context.Background(), dir); !identity.Complete() {
			gaps = append(gaps, gitIdentityGap{Dir: dir, Missing: identity.Missing()})
		}
	}
	return gaps
}

// describeGitIdentityGaps compone «<repo> (user.name, user.email); <repo> (user.email)».
func describeGitIdentityGaps(gaps []gitIdentityGap) string {
	parts := make([]string, 0, len(gaps))
	for _, gap := range gaps {
		parts = append(parts, gap.Dir+" ("+strings.Join(gap.Missing, ", ")+")")
	}
	return strings.Join(parts, "; ")
}

// checkGitIdentity es la comprobación `project:git_identity`: un aviso por los
// repositorios del proyecto que registrarían el actor «cli».
func checkGitIdentity(loc workspace.Location) doctor.Result {
	gaps := projectGitIdentityGaps(loc)
	if len(gaps) == 0 {
		return doctor.Result{Status: doctor.StatusPass, Detail: "every git repository of the project has user.name and user.email"}
	}
	return doctor.Result{Status: doctor.StatusWarn,
		Detail: "git identity incomplete in " + describeGitIdentityGaps(gaps) + ": gates and kickoff would record the actor '" + kickoff.FallbackActor + "'",
		Remedy: doctor.NewRemedy(doctor.RemedySetGitIdentity, "Run 'git config user.name \"<name>\"' and 'git config user.email \"<email>\"' in those repositories (or with --global)")}
}

// gitIdentityNotes es el aviso de `setup` en el ámbito workspace: los repositorios del
// proyecto sin identidad git completa, antes de que compuertas y kickoff registren
// «cli». Sin axiom.yaml no hay repositorios declarados que mirar.
func gitIdentityNotes(scope InstallScope, workspaceDir string) []string {
	if scope != ScopeWorkspace || strings.TrimSpace(workspaceDir) == "" {
		return nil
	}
	loc, err := workspace.LocateAt(workspaceDir)
	if err != nil || loc.Config == nil {
		return nil
	}
	gaps := projectGitIdentityGaps(loc)
	if len(gaps) == 0 {
		return nil
	}
	return []string{fmt.Sprintf("La identidad git no está completa en %s: las compuertas y el kickoff registrarían el actor %q. Configúrala con git config user.name \"<nombre>\" y git config user.email \"<email>\" en esos repositorios (o con --global).",
		describeGitIdentityGaps(gaps), kickoff.FallbackActor)}
}
