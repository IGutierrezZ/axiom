package sddpublish

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/docpaths"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// foreignUnpublished son los commits sin subir de la rama publicada que tocan documentos ajenos al
// cambio (H-106): los de otro cambio y la configuración versionada. Los de un cambio que la persona
// incluye en la publicación (H-164) no son ajenos: van aparte, en included.
type foreignUnpublished struct {
	commits  []string // SHA cortos, del más antiguo al más reciente
	changes  []string // otros cambios, sin repetir y en orden de aparición
	paths    []string // rutas ajenas, sin repetir
	config   string   // la ruta de la configuración, si algún commit la toca
	included []IncludedChange
}

// validateRequest comprueba, antes de cualquier operación de git, que la petición es coherente: los
// cambios incluidos (H-164) y la publicación acotada (validateOnly).
func validateRequest(req Request) *Refusal {
	for _, other := range req.IncludeChanges {
		switch {
		case len(req.Only) > 0:
			return refuse(CodeIncludeChangeRejected,
				"la publicación acotada de las marcas no incluye otros cambios; no se ha escrito nada",
				"publica los cambios con `axiom sdd publish --change "+req.Change+" --include-change "+other+"`", nil)
		case other == req.Change:
			return refuse(CodeIncludeChangeRejected,
				fmt.Sprintf("--include-change nombra el propio cambio %s, que ya se publica; no se ha escrito nada", other),
				"quita esa bandera, o nombra con ella el otro cambio cuyos documentos sin subir están en la rama", nil)
		case other == "" || other == "." || other == ".." || strings.ContainsAny(other, `/\`):
			return refuse(CodeIncludeChangeRejected,
				fmt.Sprintf("--include-change %q no es un nombre de cambio; no se ha escrito nada", other),
				"nombra el otro cambio como en `axiom sdd publish --change <otro>`", nil)
		}
	}
	return validateOnly(req)
}

// foreignTouching clasifica los commits sin subir: devuelve los que tocan alguna ruta ajena al cambio.
// Un commit que mezcla lo ajeno con documentos propios o con código cuenta como ajeno: lo ajeno se
// resuelve primero, porque la orden de push de la rama lo subiría. Las rutas de un cambio
// incluido (include) no son ajenas: el commit se apunta a ese cambio en included y solo cuenta como
// ajeno si toca además otra ruta ajena.
func (p *Publisher) foreignTouching(ctx context.Context, dir string, set docpaths.Set, unpublished, include []string) (foreignUnpublished, error) {
	var found foreignUnpublished
	for _, sha := range unpublished {
		touched, err := p.Git.CommitPaths(ctx, dir, sha)
		if err != nil {
			return foreignUnpublished{}, fmt.Errorf("commit %s: %w", shortSHA(sha), err)
		}
		foreign := false
		var others []string
		for _, rel := range touched {
			change, ok := set.Foreign(rel)
			if !ok {
				continue
			}
			if change != "" && slices.Contains(include, change) {
				if !slices.Contains(others, change) {
					others = append(others, change)
				}
				continue
			}
			foreign = true
			if !slices.Contains(found.paths, rel) {
				found.paths = append(found.paths, rel)
			}
			switch {
			case change == "":
				found.config = rel
			case !slices.Contains(found.changes, change):
				found.changes = append(found.changes, change)
			}
		}
		if foreign {
			found.commits = append(found.commits, shortSHA(sha))
		}
		for _, other := range others {
			found.include(other, shortSHA(sha))
		}
	}
	return found, nil
}

// include apunta un commit al cambio incluido que toca, en el orden en que aparecen.
func (f *foreignUnpublished) include(change, sha string) {
	for i := range f.included {
		if f.included[i].Change == change {
			f.included[i].Commits = append(f.included[i].Commits, sha)
			return
		}
	}
	f.included = append(f.included, IncludedChange{Change: change, Commits: []string{sha}})
}

// foreignRefusal mira, antes de confirmar nada, si la rama publicada tiene commits sin subir con
// documentos ajenos. Con documentos de otro cambio que req no incluye devuelve
// `foreign_docs_unpublished`. Con solo la configuración, fuera de la publicación acotada de las
// marcas, este cambio es el dueño de los documentos más antiguos de la rama (H-152): no hay negativa
// y la configuración sube con esta publicación y se avisa. La publicación acotada también niega la
// configuración. Sin negativa devuelve lo encontrado, que acceptedForeign convierte en el aviso de la
// configuración y en los cambios incluidos que suben (H-164). Un rango mayor que el límite no se
// examina aquí: lo rechaza el paso de los commits sin subir.
func (p *Publisher) foreignRefusal(ctx context.Context, dir string, req Request, branchName, rangeBase string, set docpaths.Set, exclude []string) (*Refusal, *foreignUnpublished, error) {
	unpublished, err := p.Git.UnpublishedCommits(ctx, dir, "HEAD", exclude, maxUnpublishedCommits)
	if err != nil {
		return nil, nil, fmt.Errorf("listar los commits sin subir: %w", err)
	}
	if len(unpublished) == 0 || len(unpublished) > maxUnpublishedCommits {
		return nil, nil, nil
	}
	found, err := p.foreignTouching(ctx, dir, set, unpublished, req.IncludeChanges)
	if err != nil {
		return nil, nil, fmt.Errorf("leer las rutas de los commits sin subir: %w", err)
	}
	if len(found.commits) == 0 || (len(req.Only) == 0 && len(found.changes) == 0) {
		return nil, &found, nil
	}
	return foreignDocsUnpublished(dir, req, branchName, rangeBase, found), nil, nil
}

// acceptedForeign completa un resultado publicado con lo ajeno que ha subido en su push: el aviso de
// la configuración (H-152) y los cambios incluidos con sus commits (H-164). Sin nada (found nil) no
// añade nada.
func acceptedForeign(result *Result, dir, branchName string, found *foreignUnpublished) {
	if found == nil {
		return
	}
	result.Warnings = append(result.Warnings, configCommitsIncluded(dir, branchName, found)...)
	result.IncludedChanges = found.included
}

// configCommitsIncluded es el aviso de H-152: la rama tenía commits sin subir de la configuración,
// que no es documento de ningún cambio, y han subido con esta publicación porque ningún otro cambio
// tiene documentos sin subir en ella. Sin esos commits no hay aviso.
func configCommitsIncluded(dir, branchName string, found *foreignUnpublished) []Warning {
	if found == nil || len(found.commits) == 0 {
		return nil
	}
	return []Warning{Warning(*refuse(CodeConfigCommitsIncluded,
		fmt.Sprintf("la rama %s tenía commits sin subir (%s) con la configuración (%s), que no es documento de ningún cambio; han subido con esta publicación porque ningún otro cambio tiene documentos sin subir en la rama",
			branchName, strings.Join(found.commits, ", "), found.config),
		fmt.Sprintf("revisa lo subido con `git -C %s show --stat %s`; este aviso no impide publicar",
			pathquote.Quote(dir), strings.Join(found.commits, " ")),
		map[string]any{"commits": found.commits, "config": found.config}))}
}

// includeInvocation es la orden que repite la publicación incluyendo los cambios ajenos (H-164): la
// misma petición, con `--archive` y `--branch` si se dieron, y un `--include-change` por cada cambio
// ya incluido y por cada uno de others.
func includeInvocation(req Request, others []string) string {
	words := []string{"axiom sdd publish --change " + req.Change}
	if req.Archive {
		words = append(words, "--archive")
	}
	if req.Branch != "" {
		words = append(words, "--branch "+pathquote.ShellWord(req.Branch))
	}
	for _, other := range append(slices.Clone(req.IncludeChanges), others...) {
		words = append(words, "--include-change "+other)
	}
	return strings.Join(words, " ")
}

// foreignDocsUnpublished compone la negativa: nombra los commits, los cambios ajenos y las rutas. La
// continuación propone repetir la orden incluyendo esos cambios (H-164), que los sube juntos, o
// publicar antes cada uno con su propia orden, y dice qué pasa con la configuración. Nunca da la
// orden de push de la rama, que subiría lo ajeno saltándose su guarda. La publicación acotada de las
// marcas no incluye otros cambios: su continuación lleva a la publicación ordinaria.
func foreignDocsUnpublished(dir string, req Request, branchName, rangeBase string, found foreignUnpublished) *Refusal {
	change := req.Change
	var owners, steps []string
	details := map[string]any{"commits": found.commits, "changes": found.changes}
	if len(found.changes) > 0 {
		owners = append(owners, fmt.Sprintf("documentos de otro cambio (%s)", strings.Join(found.changes, ", ")))
		var publishes []string
		for _, other := range found.changes {
			publishes = append(publishes, "`axiom sdd publish --change "+other+"`")
		}
		if len(req.Only) == 0 {
			invocation := includeInvocation(req, found.changes)
			details["includeInvocation"] = invocation
			steps = append(steps, fmt.Sprintf("si quieres publicarlos juntos, repite la orden con `%s`, que sube también los commits de %s y los lista; o publica antes ese cambio con %s (si se niega, sigue su continuación) y repite después esta orden",
				invocation, strings.Join(found.changes, " y "), strings.Join(publishes, " y ")))
		} else {
			steps = append(steps, fmt.Sprintf("publica antes ese cambio con %s (si se niega, sigue su continuación) y repite después esta orden", strings.Join(publishes, " y ")))
		}
	}
	if found.config != "" {
		owners = append(owners, fmt.Sprintf("la configuración (%s)", found.config))
		review := fmt.Sprintf("`git -C %s log %s..HEAD --stat -- %s`", pathquote.Quote(dir), rangeBase, found.config)
		if len(found.changes) > 0 {
			// H-152: la configuración sube, con aviso, con la publicación del cambio dueño de los
			// documentos más antiguos; nunca hace falta subir la rama a mano.
			steps = append(steps, fmt.Sprintf("los commits de la configuración no son de ningún cambio: subirán, con aviso, con la publicación del cambio que ya no tenga delante documentos de otro cambio sin subir; revísalos antes con %s", review))
		} else {
			steps = append(steps, fmt.Sprintf("revisa los commits de la configuración con %s y publica con `axiom sdd publish --change %s`, que los sube con este cambio y avisa", review, change))
		}
	}
	shown, more := found.paths, 0
	if len(found.paths) > shownCodePaths {
		shown, more = found.paths[:shownCodePaths], len(found.paths)-shownCodePaths
	}
	message := fmt.Sprintf("la rama %s tiene commits sin subir (%s) con %s, ajenos al cambio %s, que tocan %s",
		branchName, strings.Join(found.commits, ", "), strings.Join(owners, " y "), change, strings.Join(shown, ", "))
	if more > 0 {
		message += fmt.Sprintf(" y %d rutas más", more)
	}
	message += "; Axiom no publica lo ajeno y no ha confirmado nada"
	details["paths"], details["pathCount"] = shown, len(found.paths)
	if found.config != "" {
		details["config"] = found.config
	}
	return refuse(CodeForeignDocsUnpublished, message, strings.Join(steps, "; ")+"; los documentos de este cambio siguen sin confirmar", details)
}
