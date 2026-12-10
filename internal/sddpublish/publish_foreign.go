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
// documentos ajenos. Con alguno devuelve `foreign_docs_unpublished`; sin ninguno, nil. Un rango
// mayor que el límite no se examina aquí: lo rechaza el paso de los commits sin subir.
func (p *Publisher) foreignRefusal(ctx context.Context, dir, change, branchName, rangeBase string, set docpaths.Set, exclude []string) (*Refusal, error) {
	unpublished, err := p.Git.UnpublishedCommits(ctx, dir, "HEAD", exclude, maxUnpublishedCommits)
	if err != nil {
		return nil, fmt.Errorf("listar los commits sin subir: %w", err)
	}
	if len(unpublished) == 0 || len(unpublished) > maxUnpublishedCommits {
		return nil, nil
	}
	found, err := p.foreignTouching(ctx, dir, set, unpublished)
	if err != nil {
		return nil, fmt.Errorf("leer las rutas de los commits sin subir: %w", err)
	}
	if len(found.commits) == 0 {
		return nil, nil
	}
	return foreignDocsUnpublished(dir, change, branchName, rangeBase, found), nil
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
		steps = append(steps, fmt.Sprintf("revisa los commits de la configuración con `git -C %s log %s..HEAD --stat -- %s`: no es documento de ningún cambio y Axiom no la sube; súbelos tú tras revisarlos y repite esta orden",
			pathquote.Quote(dir), rangeBase, found.config))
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
