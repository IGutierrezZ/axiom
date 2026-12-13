package branch

import (
	"reflect"
	"strings"
	"testing"
)

// H-79: `--branch` admite, como `--promotion`, un valor sin cualificar (todos los repositorios) y
// `<repo>=<rama>` por repositorio.
func TestParseBranchRequests(t *testing.T) {
	valid := []struct {
		name        string
		values      []string
		unqualified string
		perRepo     map[string]string
	}{
		{"sin valores", nil, "", nil},
		{"sin cualificar", []string{"inc/x"}, "inc/x", nil},
		{"cualificado", []string{"repo-backend=fix/5978"}, "", map[string]string{"repo-backend": "fix/5978"}},
		{"uno sin cualificar y dos cualificados", []string{"inc/x", "api=fix/a", " web = feature/b "}, "inc/x", map[string]string{"api": "fix/a", "web": "feature/b"}},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			unqualified, perRepo, err := ParseBranchRequests(tc.values)
			if err != nil || unqualified != tc.unqualified || !reflect.DeepEqual(perRepo, tc.perRepo) {
				t.Errorf("ParseBranchRequests(%q) = %q, %v, %v; se esperaba %q, %v", tc.values, unqualified, perRepo, err, tc.unqualified, tc.perRepo)
			}
		})
	}

	invalid := []struct {
		name   string
		values []string
		want   string
	}{
		{"valor vacío", []string{" "}, "valor vacío"},
		{"repositorio vacío", []string{"=fix/a"}, "no nombra el repositorio"},
		{"rama vacía", []string{"api="}, "no indica la rama"},
		{"dos sin cualificar", []string{"inc/x", "inc/y"}, "solo se admite una vez"},
		{"repositorio repetido", []string{"api=fix/a", "api=fix/b"}, "repite el repositorio"},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := ParseBranchRequests(tc.values); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("ParseBranchRequests(%q) = %v; se esperaba un error con %q", tc.values, err, tc.want)
			}
		})
	}
}

func TestExceptionsBranchFor(t *testing.T) {
	exceptions := Exceptions{Branch: "inc/x", Branches: map[string]string{"api": "fix/a"}}
	if got := exceptions.BranchFor("api"); got != "fix/a" {
		t.Errorf("BranchFor(api) = %q, se esperaba fix/a: el cualificado gana", got)
	}
	if got := exceptions.BranchFor("web"); got != "inc/x" {
		t.Errorf("BranchFor(web) = %q, se esperaba inc/x", got)
	}
	if !exceptions.HasBranch() || (Exceptions{Branches: map[string]string{"api": "fix/a"}}).IsZero() || !(Exceptions{}).IsZero() {
		t.Error("HasBranch e IsZero deben contar las ramas por repositorio")
	}
}

// Las invocaciones reconstruidas conservan cada `--branch <repo>=<rama>`, en orden estable.
func TestEnsureInvocationKeepsTheRepositoryBranches(t *testing.T) {
	exceptions := Exceptions{Branch: "inc/x", Branches: map[string]string{"web": "feature/b", "api": "fix/a"}}
	want := "--branch inc/x --branch api=fix/a --branch web=feature/b"
	if got := ensureInvocation("ensure", "x", `C:\ws`, LaneSDD, exceptions); !strings.Contains(got, want) {
		t.Errorf("ensureInvocation = %q, se esperaba que contuviera %q", got, want)
	}
	args := EnsureArgs{Operation: "ensure", Change: "x", CWD: `C:\ws`, Exceptions: exceptions}
	if got := args.Invocation(); !strings.Contains(got, want) {
		t.Errorf("EnsureArgs.Invocation = %q, se esperaba que contuviera %q", got, want)
	}
}

// Un nombre de rama inválido en `<repo>=<rama>` es `invalid_name`, como el sin cualificar.
func TestValidateExceptionsRejectsAnInvalidRepositoryBranch(t *testing.T) {
	refusal := ValidateExceptions("ensure", `C:\ws`, "x", Exceptions{Branches: map[string]string{"api": "fix..a"}})
	if refusal == nil || refusal.Code != CodeInvalidName || !strings.Contains(refusal.Message, "api") {
		t.Fatalf("refusal = %+v, se esperaba invalid_name que nombre el repositorio api", refusal)
	}
}

// Un `--branch <repo>=…` cuyo repositorio no es del plan se rechaza con `invalid_name` y la lista.
func TestUnknownBranchRepository(t *testing.T) {
	args := EnsureArgs{Operation: "ensure", Change: "x", CWD: `C:\ws`, Exceptions: Exceptions{Branches: map[string]string{"nope": "fix/a"}}}
	refusal := UnknownBranchRepository(args, "nope", []string{"repo-backend", "axiom"}, false)
	if refusal.Code != CodeInvalidName || !strings.Contains(refusal.Message, "nope") || !strings.Contains(refusal.Message, "los repositorios del plan son axiom, repo-backend") {
		t.Errorf("refusal = %+v", refusal)
	}
	// H-195: antes del sellado la lista incluye repositorios que aún no están en el plan.
	before := UnknownBranchRepository(args, "nope", []string{"repo-backend", "axiom"}, true)
	if !strings.Contains(before.Message, "los repositorios admitidos antes de sellar (los del plan y los que declaran los roles) son axiom, repo-backend") || strings.Contains(before.Message, "los repositorios del plan son") {
		t.Errorf("antes de sellar el mensaje no debe decir «los repositorios del plan son»: %s", before.Message)
	}
	if strings.Contains(refusal.Continuation, "nope=") {
		t.Errorf("la continuación no debe repetir el repositorio desconocido: %s", refusal.Continuation)
	}
}
