package branch

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ParseBranchRequests interpreta los valores de `--branch` (H-79), con la gramática de
// `--promotion`: un valor sin «=» es el nombre de la rama del cambio de todos los repositorios y
// solo se admite una vez; `<repo>=<rama>` la nombra en un solo repositorio, sin repetir
// repositorio. Un valor con «=» siempre se lee como `<repo>=<rama>`. Los nombres se validan
// después, con las demás excepciones (ValidateExceptions).
func ParseBranchRequests(values []string) (unqualified string, perRepo map[string]string, err error) {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return "", nil, errors.New("--branch no admite un valor vacío: usa <rama> o <repo>=<rama>")
		}
		repository, name, qualified := strings.Cut(value, "=")
		if !qualified {
			if unqualified != "" {
				return "", nil, errors.New("--branch sin <repo> solo se admite una vez: cualifica cada valor con <repo>=<rama>")
			}
			unqualified = strings.TrimSpace(value)
			continue
		}
		repository, name = strings.TrimSpace(repository), strings.TrimSpace(name)
		switch {
		case repository == "":
			return "", nil, fmt.Errorf("--branch %q no nombra el repositorio antes de «=»: usa <repo>=<rama>", value)
		case name == "":
			return "", nil, fmt.Errorf("--branch %q no indica la rama después de «=»: usa <repo>=<rama>", value)
		case perRepo[repository] != "":
			return "", nil, fmt.Errorf("--branch repite el repositorio «%s»: indica una sola rama por repositorio", repository)
		}
		if perRepo == nil {
			perRepo = map[string]string{}
		}
		perRepo[repository] = name
	}
	return unqualified, perRepo, nil
}

// branchFlagValues son los valores de `--branch` de una invocación reconstruida: el sin cualificar
// primero y después los `<repo>=<rama>`, por orden de repositorio para que la orden sea estable.
func branchFlagValues(exceptions Exceptions) []string {
	var values []string
	if exceptions.Branch != "" {
		values = append(values, exceptions.Branch)
	}
	for _, repository := range slices.Sorted(maps.Keys(exceptions.Branches)) {
		values = append(values, repository+"="+exceptions.Branches[repository])
	}
	return values
}

// UnknownBranchRepository es el rechazo `invalid_name` de un `--branch <repo>=<rama>` cuyo
// repositorio no es del plan del cambio (H-79), como el de `--promotion`. No se ha tocado nada; la
// continuación repite la orden sin ese valor.
func UnknownBranchRepository(args EnsureArgs, name string, available []string) *Refusal {
	available = slices.Clone(available)
	slices.Sort(available)
	listed := strings.Join(available, ", ")
	if listed == "" {
		listed = "ninguno"
	}
	without := args
	without.Exceptions.Branches = maps.Clone(args.Exceptions.Branches)
	delete(without.Exceptions.Branches, name)
	return &Refusal{
		Code: CodeInvalidName,
		Message: fmt.Sprintf("el repositorio «%s» de --branch no es ninguno del plan del cambio %s: los repositorios del plan son %s; no se ha creado ninguna rama ni worktree",
			name, args.Change, listed),
		Continuation: fmt.Sprintf("usa `--branch <repo>=<rama>` con uno de esos repositorios y repite `%s`", without.Invocation()),
		Details:      map[string]string{"change": args.Change, "repository": name, "available": strings.Join(available, "\n")},
	}
}
