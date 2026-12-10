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
// cambio (H-106): los de otro cambio y la configuración versionada.
type foreignUnpublished struct {
	commits []string // SHA cortos, del más antiguo al más reciente
	changes []string // otros cambios, sin repetir y en orden de aparición
	paths   []string // rutas ajenas, sin repetir
	config  string   // la ruta de la configuración, si algún commit la toca
}

// foreignTouching clasifica los commits sin subir: devuelve los que tocan alguna ruta ajena al cambio.
// Un commit que mezcla lo ajeno con documentos propios o con código cuenta como ajeno: lo ajeno se
// resuelve primero, porque la orden de push de la rama lo subiría.
func (p *Publisher) foreignTouching(ctx context.Context, dir string, set docpaths.Set, unpublished []string) (foreignUnpublished, error) {
	var found foreignUnpublished
	for _, sha := range unpublished {
		touched, err := p.Git.CommitPaths(ctx, dir, sha)
		if err != nil {
			return foreignUnpublished{}, fmt.Errorf("commit %s: %w", shortSHA(sha), err)
		}
		foreign := false
		for _, rel := range touched {
			change, ok := set.Foreign(rel)
			if !ok {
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
	}
	return found, nil
}

// foreignRefusal mira, antes de confirmar nada, si la rama publicada tiene commits sin subir con
// documentos ajenos. Con documentos de otro cambio devuelve `foreign_docs_unpublished`. Con solo la
// configuración y acceptConfig, este cambio es el dueño de los documentos más antiguos de la rama
// (H-152): no hay negativa y devuelve esos commits, que suben con esta publicación y se avisan. Sin
// acceptConfig (la publicación acotada de las marcas), la configuración también se niega. Sin nada
// ajeno devuelve nil y nil. Un rango mayor que el límite no se examina aquí: lo rechaza el paso de
// los commits sin subir.
func (p *Publisher) foreignRefusal(ctx context.Context, dir, change, branchName, rangeBase string, set docpaths.Set, exclude []string, acceptConfig bool) (*Refusal, *foreignUnpublished, error) {
	unpublished, err := p.Git.UnpublishedCommits(ctx, dir, "HEAD", exclude, maxUnpublishedCommits)
	if err != nil {
		return nil, nil, fmt.Errorf("listar los commits sin subir: %w", err)
	}
	if len(unpublished) == 0 || len(unpublished) > maxUnpublishedCommits {
		return nil, nil, nil
	}
	found, err := p.foreignTouching(ctx, dir, set, unpublished)
	if err != nil {
		return nil, nil, fmt.Errorf("leer las rutas de los commits sin subir: %w", err)
	}
	if len(found.commits) == 0 {
		return nil, nil, nil
	}
	if acceptConfig && len(found.changes) == 0 {
		return nil, &found, nil
	}
	return foreignDocsUnpublished(dir, change, branchName, rangeBase, found), nil, nil
}

// configCommitsIncluded es el aviso de H-152: la rama tenía commits sin subir de la configuración,
// que no es documento de ningún cambio, y han subido con esta publicación porque ningún otro cambio
// tiene documentos sin subir en ella. Sin esos commits (found nil) no hay aviso.
func configCommitsIncluded(dir, branchName string, found *foreignUnpublished) []Warning {
	if found == nil {
		return nil
	}
	return []Warning{Warning(*refuse(CodeConfigCommitsIncluded,
		fmt.Sprintf("la rama %s tenía commits sin subir (%s) con la configuración (%s), que no es documento de ningún cambio; han subido con esta publicación porque ningún otro cambio tiene documentos sin subir en la rama",
			branchName, strings.Join(found.commits, ", "), found.config),
		fmt.Sprintf("revisa lo subido con `git -C %s show --stat %s`; este aviso no impide publicar",
			pathquote.Quote(dir), strings.Join(found.commits, " ")),
		map[string]any{"commits": found.commits, "config": found.config}))}
}

// foreignDocsUnpublished compone la negativa: nombra los commits, los cambios ajenos y las rutas, y
// la continuación lleva a publicar cada cambio ajeno con su propia orden o a revisar la configuración.
// Nunca da la orden de push de la rama, que subiría lo ajeno saltándose su guarda.
func foreignDocsUnpublished(dir, change, branchName, rangeBase string, found foreignUnpublished) *Refusal {
	var owners, steps []string
	if len(found.changes) > 0 {
		owners = append(owners, fmt.Sprintf("documentos de otro cambio (%s)", strings.Join(found.changes, ", ")))
		var publishes []string
		for _, other := range found.changes {
			publishes = append(publishes, "`axiom sdd publish --change "+other+"`")
		}
		steps = append(steps, fmt.Sprintf("publica antes ese cambio con %s (si se niega, sigue su continuación) y repite después esta orden", strings.Join(publishes, " y ")))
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
	details := map[string]any{"commits": found.commits, "changes": found.changes, "paths": shown, "pathCount": len(found.paths)}
	if found.config != "" {
		details["config"] = found.config
	}
	return refuse(CodeForeignDocsUnpublished, message, strings.Join(steps, "; ")+"; los documentos de este cambio siguen sin confirmar", details)
}
