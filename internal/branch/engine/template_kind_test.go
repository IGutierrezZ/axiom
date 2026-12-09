package engine

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// Pruebas de la excepción `--kind` (hallazgo C4): sin work item, `{kind}` sale de la invocación; con
// work item, una contradicción se rechaza con `plan_conflict` sin crear nada. Con git real y entorno
// aislado.

func wantNoBranchFor(t *testing.T, repo, change string) {
	t.Helper()
	if listed := runGit(t, repo, "branch", "--list", "*"+change+"*"); listed != "" {
		t.Errorf("no debía crearse ninguna rama del cambio y hay %q", listed)
	}
}

// Sin work item, `--kind fix` da `fix/<cambio>`; repetirlo es idempotente y pedir otro tipo sobre el
// cambio ya materializado es `plan_conflict`.
func TestEnsureKindExceptionNamesTheBranchWithoutAWorkItem(t *testing.T) {
	t.Parallel()
	repo := newProject(t, configWithRoles(map[string][]string{"core": {"."}}, gitTemplate("{kind}/{change}")))

	result := ensureOdd(t, repo, "mi-bug", EnsureRequest{Exceptions: branch.Exceptions{Kind: "fix"}})
	wantReady(t, result)
	branchByName(t, onlyRepository(t, result), "fix/mi-bug")

	again := ensureOdd(t, repo, "mi-bug", EnsureRequest{Exceptions: branch.Exceptions{Kind: "fix"}})
	wantReady(t, again)
	branchByName(t, onlyRepository(t, again), "fix/mi-bug")

	refused := ensureOdd(t, repo, "mi-bug", EnsureRequest{Exceptions: branch.Exceptions{Kind: "feature"}})
	if refused.Code != branch.CodePlanConflict || !strings.Contains(refused.Message, "--kind") {
		t.Fatalf("código = %q (%s), se esperaba plan_conflict que nombra --kind", refused.Code, refused.Message)
	}
}

// Sin `--kind` ni work item, `{kind}` sigue valiendo `feature`.
func TestEnsureWithoutKindKeepsFeature(t *testing.T) {
	t.Parallel()
	repo := newProject(t, configWithRoles(map[string][]string{"core": {"."}}, gitTemplate("{kind}/{change}")))

	result := ensureOdd(t, repo, "mi-feature", EnsureRequest{})
	wantReady(t, result)
	branchByName(t, onlyRepository(t, result), "feature/mi-feature")
}

// Un work item con tipo propio no se contradice: `--kind fix` frente a un incremento es
// `plan_conflict` sin crear nada; el mismo `--kind` que da el work item se acepta.
func TestEnsureKindExceptionAgainstTheWorkItem(t *testing.T) {
	t.Parallel()
	t.Run("contradicción", func(t *testing.T) {
		t.Parallel()
		repo := newProject(t, configWithRoles(map[string][]string{"core": {"."}}, gitTemplate("{kind}/{ref}-{slug}")))
		stageWorkItem(t, repo, "us-88-alta", "88", "incremento")

		refused := ensureOdd(t, repo, "us-88-alta", EnsureRequest{Exceptions: branch.Exceptions{Kind: "fix"}})

		if refused.Code != branch.CodePlanConflict || !strings.Contains(refused.Message, "88") || !strings.Contains(refused.Message, "--kind") || refused.Continuation == "" {
			t.Fatalf("código = %q (%s), se esperaba plan_conflict que nombra el work item y --kind, con continuación", refused.Code, refused.Message)
		}
		wantNoBranchFor(t, repo, "88-alta")
	})
	t.Run("coincidencia", func(t *testing.T) {
		t.Parallel()
		repo := newProject(t, configWithRoles(map[string][]string{"core": {"."}}, gitTemplate("{kind}/{ref}-{slug}")))
		stageWorkItem(t, repo, "us-88-alta", "88", "bug")

		result := ensureOdd(t, repo, "us-88-alta", EnsureRequest{Exceptions: branch.Exceptions{Kind: "fix"}})
		wantReady(t, result)
		branchByName(t, onlyRepository(t, result), "fix/88-alta")
	})
}

// SDD: `ensure --kind fix` antes del sellado deja la excepción en el registro, y la instantánea
// congela `kind: fix` en `template_values` y en sus excepciones.
func TestSnapshotFreezesTheKindException(t *testing.T) {
	t.Parallel()
	repo := newProject(t, configWithRoles(map[string][]string{"fullstack": {"."}}, gitTemplate("{kind}/{change}")))
	result := ensureWith(t, hubWorktree, EnsureRequest{CWD: repo, Change: "x", Exceptions: branch.Exceptions{Kind: "fix"}})
	wantReady(t, result)

	got := snapshotOf(t, repo, "x", "fullstack")

	if got.ChangeBranch != "fix/x" {
		t.Errorf("rama del cambio = %q", got.ChangeBranch)
	}
	if got.TemplateValues == nil || got.TemplateValues.Kind != "fix" {
		t.Errorf("template_values = %+v", got.TemplateValues)
	}
	if got.Exceptions == nil || got.Exceptions.Kind != "fix" {
		t.Errorf("exceptions = %+v", got.Exceptions)
	}
}

// `--archive` no admite `--kind`: la rama de archivado deriva de la del cambio.
func TestArchiveRefusesTheKindException(t *testing.T) {
	t.Parallel()
	refusal := branch.ArchiveOptionsConflict(branch.PlanInput{Operation: "ensure", Change: "x", Master: t.TempDir(), Exceptions: branch.Exceptions{Kind: "fix"}})
	if refusal.Code != branch.CodePlanConflict || !strings.Contains(refusal.Message, "--kind") {
		t.Fatalf("rechazo = %+v", refusal)
	}
}
