package sddpublish

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/docpaths"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// codeTouching devuelve, de los commits sin subir de la rama publicada, los que tocan alguna ruta
// fuera de la lista cerrada de documentación (SHA cortos) y esas rutas, sin repetir. La configuración
// versionada no es código: cuando se llega aquí, el paso 5b ya la ha aceptado para que suba con este
// cambio (H-152); un commit que además toca código sigue contando como código. Las rutas de un cambio
// incluido (include, H-164) tampoco son código: suben con este cambio.
func (p *Publisher) codeTouching(ctx context.Context, dir string, set docpaths.Set, unpublished, include []string) (commits, paths []string, err error) {
	for _, sha := range unpublished {
		touched, err := p.Git.CommitPaths(ctx, dir, sha)
		if err != nil {
			return nil, nil, fmt.Errorf("commit %s: %w", shortSHA(sha), err)
		}
		offending := false
		for _, rel := range touched {
			if other, foreign := set.Foreign(rel); !set.Contains(rel) && (!foreign || (other != "" && !slices.Contains(include, other))) {
				offending = true
				if !slices.Contains(paths, rel) {
					paths = append(paths, rel)
				}
			}
		}
		if offending {
			commits = append(commits, shortSHA(sha))
		}
	}
	return commits, paths, nil
}

// codeVoice es lo que el código del rol sin subir significa para lo que se publica: en el camino
// ordinario los documentos dan por hecho ese trabajo y la publicación se niega; en la publicación
// acotada de las marcas solo se avisa (H-67).
type codeVoice struct {
	effect string // qué implica para lo que se publica
	after  string // cola de la continuación, tras las órdenes de push
}

var (
	docsVoice  = codeVoice{"los documentos que se publicarían dan por hecho ese trabajo", ", y repite la publicación; la publicación no deshace la aprobación"}
	marksVoice = codeVoice{"las marcas de pruebas se publican igualmente, pero ese código sigue sin subir", "; este aviso no impide publicar las marcas"}
)

// codeBranchUnpublished son los commits sin subir de una rama de código de un multirepo.
type codeBranchUnpublished struct {
	branch  branch.PublicationCodeBranch
	commits []string // SHA cortos, del más antiguo al más reciente
}

// codeBranchesRefusal examina las ramas de código de un multirepo (H-40): los documentos del
// repositorio de specs dan por hechas las tareas de un rol, así que, mientras su rama tenga commits
// sin subir, `publish` se niega con `code_commits_unpublished`, igual que en el monorepo. Mide cada
// rama con la regla compartida con el estado del status (`PublicationCodeBranch.Range`), solo con
// lecturas locales. Una rama que no existe en local no tiene código que mirar. Devuelve nil si no
// falta nada por subir; un fallo de git es error.
func (p *Publisher) codeBranchesRefusal(ctx context.Context, target branch.PublicationTarget, committed bool, voice codeVoice) (*Refusal, error) {
	var pending []codeBranchUnpublished
	for _, code := range target.CodeBranches {
		codeRange, err := code.Range(func(ref string) (bool, error) {
			_, found, err := p.Git.ResolveCommit(ctx, code.GitRoot, ref)
			return found, err
		})
		if err != nil {
			return nil, fmt.Errorf("resolver las referencias de %s en %s: %w", code.Branch, code.Repository, err)
		}
		if codeRange.Absent {
			continue
		}
		if codeRange.Unknown {
			return refuse(CodeUnpublishedRangeUnknown,
				fmt.Sprintf("no existe %s en %s, ni en el remoto ni en local, y no se puede calcular qué commits de la rama %s faltan por subir; Axiom no sube código", code.IntegrationBranch, code.Repository, code.Branch),
				fmt.Sprintf("trae la integración con `git -C %s fetch origin` y repite la orden", pathquote.Quote(code.GitRoot)),
				map[string]any{"repository": code.Repository, "branch": code.Branch}), nil
		}
		unpublished, err := p.Git.UnpublishedCommits(ctx, code.GitRoot, codeRange.Head, codeRange.Exclude, maxUnpublishedCommits)
		if err != nil {
			return nil, fmt.Errorf("listar los commits sin subir de %s en %s: %w", code.Branch, code.Repository, err)
		}
		if len(unpublished) > maxUnpublishedCommits {
			return refuse(CodeUnpublishedRangeTooBig,
				fmt.Sprintf("hay más de %d commits sin subir en la rama %s de %s: no se examinan uno a uno", maxUnpublishedCommits, code.Branch, code.Repository),
				fmt.Sprintf("sube la rama tú con `%s` tras revisarla", pushCommand(code.GitRoot, code.Branch)),
				map[string]any{"limit": maxUnpublishedCommits, "repository": code.Repository, "branch": code.Branch}), nil
		}
		if len(unpublished) > 0 {
			pending = append(pending, codeBranchUnpublished{branch: code, commits: unpublished})
		}
	}
	if len(pending) == 0 {
		return nil, nil
	}
	return p.roleCodeRefusal(ctx, pending, committed, voice)
}

// roleCodeRefusal compone la negativa `code_commits_unpublished` de las ramas de código: nombra cada
// repositorio con su rama y sus commits, las rutas que tocan (con el repositorio delante) y el push
// de cada rama, que hace la persona.
func (p *Publisher) roleCodeRefusal(ctx context.Context, pending []codeBranchUnpublished, committed bool, voice codeVoice) (*Refusal, error) {
	var commits, paths, parts, pushes []string
	var repositories []map[string]any
	remaining := shownCodePaths
	for _, entry := range pending {
		code := entry.branch
		var short, branchPaths []string
		for _, sha := range entry.commits {
			short = append(short, shortSHA(sha))
			touched, err := p.Git.CommitPaths(ctx, code.GitRoot, sha)
			if err != nil {
				return nil, fmt.Errorf("leer las rutas del commit %s de %s: %w", shortSHA(sha), code.Repository, err)
			}
			for _, rel := range touched {
				qualified := code.Repository + "/" + rel
				if !slices.Contains(branchPaths, qualified) {
					branchPaths = append(branchPaths, qualified)
				}
				if !slices.Contains(paths, qualified) {
					paths = append(paths, qualified)
				}
			}
		}
		commits = append(commits, short...)
		part := fmt.Sprintf("la rama %s de %s tiene commits de código sin subir (%s)", code.Branch, code.Repository, strings.Join(short, ", "))
		numShown := min(len(branchPaths), remaining)
		if numShown > 0 {
			part += " que tocan " + strings.Join(branchPaths[:numShown], ", ")
		}
		if hidden := len(branchPaths) - numShown; hidden > 0 {
			part += fmt.Sprintf(" (rutas sin mostrar: %d)", hidden)
		}
		remaining -= numShown
		parts = append(parts, part)
		pushes = append(pushes, "`"+pushCommand(code.GitRoot, code.Branch)+"`")
		repositories = append(repositories, map[string]any{"repository": code.Repository, "branch": code.Branch, "commits": short})
	}
	shown := paths[:min(len(paths), shownCodePaths)]
	message := strings.Join(parts, "; ") + "; " + voice.effect
	if committed {
		message += "; el commit de los documentos se conserva en local"
	}
	message += "; Axiom no sube código"
	details := map[string]any{"commits": commits, "paths": shown, "pathCount": len(paths), "repositories": repositories}
	return refuse(CodeCodeCommitsUnpublished, message,
		fmt.Sprintf("sube tú, con el código revisado, %s%s", strings.Join(pushes, " y "), voice.after), details), nil
}
