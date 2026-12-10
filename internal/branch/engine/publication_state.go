package engine

import (
	"context"
	"fmt"
	"slices"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/docpaths"
)

// PublicationState calcula, solo con lecturas, los hechos de la publicación pendiente de un cambio:
// si hay documentación sin confirmar y cuántos commits faltan por subir, y cuáles tocan código. Es
// lo que haría `axiom sdd publish` sin ejecutarlo: parte del mismo destino (`PublicationTarget`), la
// misma lista cerrada de rutas (`PublicationTarget.DocPaths`) y las mismas exclusiones del rango
// (RF-PUB-04). No toma el cerrojo, no escribe, no hace `fetch`, `pull`, `ls-remote`, `commit`, `add`
// ni `push`: el puerto de git no tiene ningún método que publique (RF-BRA-01).
//
// `CommitFiles` no lista rutas en un commit de fusión; para esos commits se leen las que resolvió la
// propia fusión (`MergeResolvedPaths`, `--cc`), como hace `publish`. Una fusión limpia no aporta
// ninguna; una que resolvió conflictos sobre código cuenta como código.
func (e *Engine) PublicationState(ctx context.Context, req branch.PublicationRequest) (branch.PublicationState, *branch.Refusal) {
	const operation = "status"
	target, location, refusal := e.resolvePublication(ctx, req)
	if refusal != nil {
		return branch.PublicationState{}, refusal
	}
	state := branch.PublicationState{Target: target}
	dir := target.GitRoot
	failed := func(what string, err error) (branch.PublicationState, *branch.Refusal) {
		return branch.PublicationState{}, branch.GitFailed(operation, dir, what, err)
	}

	set, err := target.DocPaths(location.Declarations, req.Change)
	if err != nil {
		return branch.PublicationState{}, &branch.Refusal{
			Code:         branch.CodeConfigInvalid,
			Message:      fmt.Sprintf("las rutas de documentación declaradas en axiom.yaml no son válidas: %v", err),
			Continuation: "corrige `technical_context` y `sdd.legacy_sources` en axiom.yaml y comprueba con `axiom workspace validate`",
		}
	}

	configured, err := e.git.RemoteConfigured(ctx, dir, "origin")
	if err != nil {
		return failed("leer la configuración del remoto origin", err)
	}
	if !configured {
		state.RemoteMissing = true
		return state, nil
	}

	// Rango sin subir: la misma regla que el paso 5 de `publish`.
	_, state.RemoteBranch, err = e.git.ResolveCommit(ctx, dir, "refs/remotes/origin/"+target.Branch)
	if err != nil {
		return failed("resolver la rama remota", err)
	}
	remoteIntegration := "refs/remotes/origin/" + target.IntegrationBranch
	_, remoteIntegrationExists, err := e.git.ResolveCommit(ctx, dir, remoteIntegration)
	if err != nil {
		return failed("resolver la integración remota", err)
	}
	var exclude []string
	switch {
	case state.RemoteBranch:
		exclude = append(exclude, "refs/remotes/origin/"+target.Branch)
		if remoteIntegrationExists {
			exclude = append(exclude, remoteIntegration)
		}
	case remoteIntegrationExists:
		exclude = append(exclude, remoteIntegration)
	default:
		localIntegration := "refs/heads/" + target.IntegrationBranch
		_, localExists, err := e.git.ResolveCommit(ctx, dir, localIntegration)
		if err != nil {
			return failed("resolver la rama de integración", err)
		}
		if !localExists {
			state.RangeUnknown = true
			return state, nil
		}
		exclude = append(exclude, localIntegration)
	}

	// Documentación sin confirmar: lo que la lista cerrada acepta, sin el estado local.
	dirty, err := e.git.DirtyPathsUnder(ctx, dir, set.Candidates())
	if err != nil {
		return failed("leer el estado de las rutas de documentación", err)
	}
	for _, rel := range dirty {
		if _, isDoc := set.Root(rel); isDoc && !set.LocalState(rel) {
			state.DirtyDocs = append(state.DirtyDocs, rel)
		}
	}
	slices.Sort(state.DirtyDocs)

	// Commits sin subir y cuáles tocan código, en una sola lectura.
	revisions := []string{"HEAD"}
	for _, ref := range exclude {
		revisions = append(revisions, "^"+ref)
	}
	commits, err := e.git.CommitFiles(ctx, dir, revisions...)
	if err != nil {
		return failed("listar los commits sin subir", err)
	}
	state.Unpushed = len(commits)
	if state.Unpushed > branch.PublicationMaxUnpushed {
		state.RangeTooBig = true
		return state, nil
	}
	// CommitFiles devuelve del más reciente al más antiguo; el estado los da en el orden contrario.
	touched := make([][]string, 0, len(commits))
	otherChange := false
	for i := len(commits) - 1; i >= 0; i-- {
		paths := commits[i].Paths
		if len(commits[i].Parents) > 1 {
			if paths, err = e.git.MergeResolvedPaths(ctx, dir, commits[i].SHA); err != nil {
				return failed("leer las rutas que resolvió la fusión "+shortSHA(commits[i].SHA), err)
			}
		}
		touched = append(touched, paths)
		otherChange = otherChange || slices.ContainsFunc(paths, func(rel string) bool {
			change, foreign := set.Foreign(rel)
			return foreign && change != ""
		})
	}
	for i, paths := range touched {
		sha := shortSHA(commits[len(commits)-1-i].SHA)
		// Sin documentos de otro cambio en el rango, la configuración sube con este cambio, como en
		// `publish` (H-152): no es ajena ni código, y el commit se avisa en ConfigCommits.
		if !otherChange && configCommit(set, paths) {
			state.ConfigCommits = append(state.ConfigCommits, sha)
			if slices.ContainsFunc(paths, func(rel string) bool { _, foreign := set.Foreign(rel); return !foreign && !set.Contains(rel) }) {
				state.CodeCommits = append(state.CodeCommits, sha)
			}
			continue
		}
		// Lo ajeno va primero, con la regla de `publish` (H-106, H-112): un commit con alguna ruta
		// de otro cambio o de la configuración es ajeno aunque toque también código.
		if foreignCommit(&state, set, paths) {
			state.ForeignCommits = append(state.ForeignCommits, sha)
			continue
		}
		if slices.ContainsFunc(paths, func(rel string) bool { return !set.Contains(rel) }) {
			state.CodeCommits = append(state.CodeCommits, sha)
		}
	}

	// Ramas de código de un multirepo (H-40): todo commit suyo sin subir es código.
	for _, code := range target.CodeBranches {
		codeState, err := e.codeBranchState(ctx, code)
		if err != nil {
			return branch.PublicationState{}, branch.GitFailed(operation, code.GitRoot, "listar los commits sin subir de "+code.Branch+" en "+code.Repository, err)
		}
		if len(codeState.Commits) > 0 || codeState.RangeUnknown || codeState.RangeTooBig {
			state.CodeBranches = append(state.CodeBranches, codeState)
		}
	}
	return state, nil
}

// configCommit dice si alguna de las rutas de un commit es la configuración versionada.
func configCommit(set docpaths.Set, paths []string) bool {
	return slices.ContainsFunc(paths, func(rel string) bool {
		change, foreign := set.Foreign(rel)
		return foreign && change == ""
	})
}

// foreignCommit dice si alguna de las rutas de un commit es ajena al cambio (`docpaths.Set.Foreign`)
// y anota en el estado los otros cambios y la configuración que toca.
func foreignCommit(state *branch.PublicationState, set docpaths.Set, paths []string) bool {
	foreign := false
	for _, rel := range paths {
		change, ok := set.Foreign(rel)
		if !ok {
			continue
		}
		foreign = true
		switch {
		case change == "":
			state.ForeignConfig = rel
		case !slices.Contains(state.ForeignChanges, change):
			state.ForeignChanges = append(state.ForeignChanges, change)
		}
	}
	return foreign
}

// codeBranchState mide lo que falta por subir de una rama de código con la regla compartida
// (`PublicationCodeBranch.Range`), la misma que aplica `axiom sdd publish`.
func (e *Engine) codeBranchState(ctx context.Context, code branch.PublicationCodeBranch) (branch.PublicationCodeState, error) {
	state := branch.PublicationCodeState{Branch: code}
	codeRange, err := code.Range(func(ref string) (bool, error) {
		_, found, err := e.git.ResolveCommit(ctx, code.GitRoot, ref)
		return found, err
	})
	if err != nil || codeRange.Absent {
		return state, err
	}
	if codeRange.Unknown {
		state.RangeUnknown = true
		return state, nil
	}
	revisions := []string{codeRange.Head}
	for _, ref := range codeRange.Exclude {
		revisions = append(revisions, "^"+ref)
	}
	commits, err := e.git.CommitFiles(ctx, code.GitRoot, revisions...)
	if err != nil {
		return state, err
	}
	if len(commits) > branch.PublicationMaxUnpushed {
		state.RangeTooBig = true
		return state, nil
	}
	for i := len(commits) - 1; i >= 0; i-- {
		state.Commits = append(state.Commits, shortSHA(commits[i].SHA))
	}
	return state, nil
}

// shortSHA son los siete primeros caracteres de un commit, como los cita `axiom sdd publish`.
func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}
