package hub

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// configCommitMessage es el mensaje del commit local que hace el alta con su axiom.yaml.
const configCommitMessage = "chore(axiom): versionar axiom.yaml del alta del proyecto"

// configCommitTimeout acota cada orden git del commit del alta.
const configCommitTimeout = 30 * time.Second

// commitConfig confirma en local el axiom.yaml que acaba de escribir el alta (H-22): en un
// multirepo, en el repositorio de specs; en monorepo, en el del proyecto. Solo confirma ese
// fichero (`git commit --only`): lo que la persona tuviera preparado sigue preparado. Nunca hace
// push: la nota da la orden para que lo suba la persona. Fuera de git, o sin nada que confirmar,
// no hay nota. Un fallo (sin identidad, un hook) no es un error del alta: la nota da las órdenes
// para hacerlo a mano.
func commitConfig(configPath string) string {
	root, ok := gitcommon.GitRootFromFiles(filepath.Dir(configPath))
	if !ok {
		return ""
	}
	rel, err := filepath.Rel(root, configPath)
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(rel)
	quotedRoot := pathquote.Quote(root)
	manual := fmt.Sprintf("`git -C %s add %s`, `git -C %s commit -m \"%s\" -- %s` y `git -C %s push`", quotedRoot, rel, quotedRoot, configCommitMessage, rel, quotedRoot)
	git := func(args ...string) (gitcommon.Result, error) {
		ctx, cancel := context.WithTimeout(context.Background(), configCommitTimeout)
		defer cancel()
		return gitcommon.RunWithTimeout(ctx, root, configCommitTimeout, args...)
	}
	failed := func(step string, res gitcommon.Result, err error) string {
		cause := strings.TrimSpace(res.Stderr)
		if err != nil {
			cause = err.Error()
		}
		return fmt.Sprintf("No se pudo confirmar %s en %s (%s: %s). Confírmalo y súbelo a mano para que lo vea el equipo: %s.", rel, quotedRoot, step, cause, manual)
	}

	if res, err := git("status", "--porcelain", "--", rel); err != nil || res.ExitCode != 0 {
		return failed("git status", res, err)
	} else if strings.TrimSpace(string(res.Stdout)) == "" {
		return "" // ya versionado y sin cambios
	}
	if res, err := git("add", "--", rel); err != nil || res.ExitCode != 0 {
		return failed("git add", res, err)
	}
	if res, err := git("commit", "--only", "-q", "-m", configCommitMessage, "--", rel); err != nil || res.ExitCode != 0 {
		return failed("git commit", res, err)
	}
	branch, sha := "", ""
	if res, err := git("rev-parse", "--abbrev-ref", "HEAD"); err == nil && res.ExitCode == 0 {
		branch = strings.TrimSpace(string(res.Stdout))
	}
	if res, err := git("rev-parse", "--short", "HEAD"); err == nil && res.ExitCode == 0 {
		sha = strings.TrimSpace(string(res.Stdout))
	}
	return fmt.Sprintf("Se ha confirmado %s en %s (rama %s, commit %s) para que viaje por git con la spec. El push es tuyo: `git -C %s push`.", rel, quotedRoot, branch, sha, quotedRoot)
}
