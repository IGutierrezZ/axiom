package branch

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// Rechazos de las excepciones por cambio y del repositorio de specs de un multirepo en `ensure`
// (RF-BRA-03, RF-BRA-05, RF-BRA-12, design D-04 y D-05). Cada uno nombra una orden ejecutable con las
// rutas citadas por pathquote.Quote (tasks.md, regla 11).

// ensureInvocation es la orden de `ensure` con el cambio, el carril (el de por defecto, `sdd`, no
// se repite), las excepciones que no están vacías y la carpeta de partida.
func ensureInvocation(operation, change, cwd string, lane Lane, exceptions Exceptions) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "axiom branch %s --change %s", operation, change)
	if lane == LaneODD {
		builder.WriteString(" --lane " + string(lane))
	}
	for _, flag := range exceptionFlags(exceptions) {
		builder.WriteString(" " + flag)
	}
	fmt.Fprintf(&builder, " --cwd %s", pathquote.Quote(cwd))
	return builder.String()
}

// exceptionFlags son las banderas de `ensure` de las excepciones que no están vacías, en el orden de
// su orden: `--prefix`, cada `--branch` (el sin cualificar y los `<repo>=<rama>` por repositorio),
// `--base` y `--kind`.
func exceptionFlags(exceptions Exceptions) []string {
	var flags []string
	if exceptions.Prefix != "" {
		flags = append(flags, "--prefix "+exceptions.Prefix)
	}
	for _, value := range branchFlagValues(exceptions) {
		flags = append(flags, "--branch "+value)
	}
	for _, flag := range []struct{ name, value string }{
		{"--base", exceptions.Base}, {"--kind", exceptions.Kind},
	} {
		if flag.value != "" {
			flags = append(flags, flag.name+" "+flag.value)
		}
	}
	return flags
}

// ValidateExceptions rechaza con `invalid_name`, sin efectos, una excepción de la invocación que no
// es válida (RF-BRA-03): un `--prefix` o un `--branch` que no son nombres de referencia git, o una
// `--base` que empieza por «-» y git leería como una opción (`--base` es una referencia que
// resuelve git, no un nombre). operation, dir y change componen la continuación. El motor lo
// comprueba antes de bloquear el cambio ni leer nada con él.
func ValidateExceptions(operation, dir, change string, exceptions Exceptions) *Refusal {
	if refusal := validateExceptions(PlanInput{Operation: operation, Change: change, Master: dir, Exceptions: exceptions}); refusal != nil {
		return refusal
	}
	if base := exceptions.Base; strings.HasPrefix(base, "-") {
		return invalidName("--base", "la base indicada con --base", base,
			errors.New("no puede empezar por «-»: git la leería como una opción"),
			fmt.Sprintf("repite la orden con una referencia válida: `axiom branch %s --change %s --base <ref> --cwd %s`", operation, change, pathquote.Quote(dir)))
	}
	return nil
}

// ExceptionConflict es el rechazo `plan_conflict` de una excepción que contradice la ya
// materializada del cambio (RF-BRA-12): una excepción no cambia lo que ya existe, y la repetición
// idéntica es idempotente. Nombra cada excepción que difiere, con su valor registrado y el pedido
// (un valor registrado vacío es la política del proyecto). No se ha tocado nada; la continuación
// repite `ensure` con las excepciones registradas.
func ExceptionConflict(operation, change, cwd string, lane Lane, materialized, requested Exceptions) *Refusal {
	var parts, fields []string
	for _, field := range []struct{ name, flag, registered, asked string }{
		{"prefix", "--prefix", materialized.Prefix, requested.Prefix},
		{"branch", "--branch", materialized.Branch, requested.Branch},
		{"base", "--base", materialized.Base, requested.Base},
		{"kind", "--kind", materialized.Kind, requested.Kind},
	} {
		if field.asked == "" || field.asked == field.registered {
			continue
		}
		registered := "la de la política"
		if field.registered != "" {
			registered = "«" + field.registered + "»"
		}
		fields = append(fields, field.name)
		parts = append(parts, fmt.Sprintf("%s: registrada %s, pedida «%s»", field.flag, registered, field.asked))
	}
	// `--branch <repo>=<rama>` (H-79), por orden de repositorio.
	for _, repository := range slices.Sorted(maps.Keys(requested.Branches)) {
		asked, registered := requested.Branches[repository], materialized.Branches[repository]
		if asked == registered {
			continue
		}
		shown := "la de la política"
		if registered != "" {
			shown = "«" + registered + "»"
		}
		if !slices.Contains(fields, "branch") {
			fields = append(fields, "branch")
		}
		parts = append(parts, fmt.Sprintf("--branch %s=: registrada %s, pedida «%s»", repository, shown, asked))
	}
	return &Refusal{
		Code: CodePlanConflict,
		Message: fmt.Sprintf("el cambio %s ya está materializado y las excepciones pedidas lo contradicen (%s): una excepción no cambia lo que ya existe; no se ha tocado nada",
			change, strings.Join(parts, "; ")),
		Continuation: fmt.Sprintf("repite con las excepciones registradas, `%s`, o sin excepciones", ensureInvocation(operation, change, cwd, lane, materialized)),
		Details:      map[string]string{"change": change, "fields": strings.Join(fields, ",")},
	}
}

// KindConflict es el rechazo `plan_conflict` de un `--kind` que contradice el tipo del work item de
// origen (hallazgo C4): el work item ya fija `{kind}` (`fix` si su perfil es bug, `feature` en otro
// caso) y `--kind` solo da el tipo cuando no hay work item. No se ha tocado nada; la continuación
// repite `ensure` sin `--kind`.
func KindConflict(operation, change, cwd string, lane Lane, exceptions Exceptions, workItemID, workItemKind string) *Refusal {
	without := exceptions
	without.Kind = ""
	return &Refusal{
		Code: CodePlanConflict,
		Message: fmt.Sprintf("--kind %s contradice el work item de origen %s del cambio %s, cuyo tipo da {kind} = %s: --kind solo fija el tipo de la rama cuando no hay work item; no se ha creado ninguna rama ni worktree",
			exceptions.Kind, workItemID, change, workItemKind),
		Continuation: fmt.Sprintf("repite sin --kind, `%s`, para usar el tipo del work item", ensureInvocation(operation, change, cwd, lane, without)),
		Details:      map[string]string{"change": change, "fields": "kind", "workItem": workItemID, "workItemKind": workItemKind, "requested": exceptions.Kind},
	}
}

// SpecsRepoNotOnIntegration es el rechazo `specs_repo_not_on_integration` (RF-BRA-05): en un
// multirepo, `ensure` trabaja el repositorio de specs in situ, en su rama de integración, y nunca
// hace checkout en él; si está en otra rama (una ajena o una rama de rol del cambio) o con HEAD
// desacoplado (detached), no se crea nada en ningún repositorio. current es la rama actual (vacía
// con HEAD desacoplado). La continuación cambia a la integración y repite la operación; si la rama
// de integración no existe en el repositorio de specs (missing), dice cómo fijarla (H-30).
func SpecsRepoNotOnIntegration(operation, change, cwd string, lane Lane, repo RepoPlan, current string, detached, missing bool) *Refusal {
	where := "está en la rama " + current
	if detached {
		where = "tiene HEAD desacoplado"
		current = ""
	}
	repeat := ensureInvocation(operation, change, cwd, lane, Exceptions{})
	continuation := fmt.Sprintf("cambia el repositorio de specs a su integración con `git -C %s switch %s` y repite `%s`",
		pathquote.Quote(repo.GitRoot), repo.IntegrationBranch, repeat)
	if missing {
		continuation = specsIntegrationMissingContinuation(repo, current, repeat)
	}
	return &Refusal{
		Code: CodeSpecsRepoNotOnIntegration,
		Message: fmt.Sprintf("el repositorio de specs %s (%s) %s y no está en su rama de integración %s: el repositorio de specs se trabaja in situ y no se hace checkout en él; no se ha creado ninguna rama ni worktree",
			repo.Name, repo.GitRoot, where, repo.IntegrationBranch),
		Continuation: continuation,
		Details:      map[string]string{"repository": repo.GitRoot, "branch": current, "expected": repo.IntegrationBranch},
	}
}

// specsIntegrationMissingContinuation es la continuación cuando la rama de integración del
// repositorio de specs no existe en él (ni local ni en origin): cambiar a ella no sirve, así que
// indica fijar la del repositorio de specs en Ajustes del panel o en axiom.yaml. Propone la rama
// actual como valor, o `<rama>` con HEAD desacoplado.
func specsIntegrationMissingContinuation(repo RepoPlan, current, repeat string) string {
	path := repo.RelPath
	if path == "" {
		path = repo.Name
	}
	value := current
	if value == "" {
		value = "<rama>"
	}
	return fmt.Sprintf("la rama de integración %s no existe en el repositorio de specs: fija la suya en Ajustes del panel (`axiom ui`, ajuste `repositories[%s].integration_branch`) o en axiom.yaml con `repositories: [{path: %s, integration_branch: %s}]`, y repite `%s`",
		repo.IntegrationBranch, path, path, value, repeat)
}

// BranchNotFromBase es el rechazo `branch_not_from_base` de `ensure` al adoptar `origin/<rama>`
// (H-80): la rama publicada no tiene un punto de bifurcación en la línea de primeros padres de la
// base (historias sin relación o un clon superficial). Una rama que solo se quedó atrás se adopta.
// No se ha creado nada; la continuación es comprobar la rama, borrar la remota si no es del cambio
// o elegir otro nombre con `--branch`. Axiom no ejecuta ninguna de esas órdenes.
func BranchNotFromBase(operation, cwd string, repo RepoPlan, name, base string) *Refusal {
	remote := "origin/" + name
	return &Refusal{
		Code: CodeBranchNotFromBase,
		Message: fmt.Sprintf("la rama publicada %s del repositorio %s no comparte historia con la base %s (no tiene punto de bifurcación en ella: historias sin relación o un clon superficial), así que no se adopta como rama del cambio; no se ha creado ninguna rama ni worktree",
			remote, repo.Name, base),
		Continuation: fmt.Sprintf("comprueba la rama con `git -C %s log --oneline -10 %s` (en un clon superficial, `git fetch --unshallow`); si no es del cambio, bórrala del remoto tú con `git -C %s push origin --delete %s` y repite `axiom branch %s`, o nombra otra rama con `--branch <rama>`",
			pathquote.Quote(repo.GitRoot), remote, pathquote.Quote(repo.GitRoot), name, operation),
		Details: map[string]string{"repository": repo.GitRoot, "branch": name, "remote": remote, "base": base, "cwd": cwd},
	}
}
