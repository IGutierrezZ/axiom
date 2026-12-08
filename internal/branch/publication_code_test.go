package branch

import (
	"errors"
	"reflect"
	"testing"
)

// H-40: la regla del rango sin subir de una rama de código, compartida por `publish` y el status.
func TestPublicationCodeBranchRange(t *testing.T) {
	t.Parallel()
	code := PublicationCodeBranch{Branch: "feat/x-backend", From: "feat/x", BaseBranch: "main", IntegrationBranch: "develop"}
	head := "refs/heads/feat/x-backend"
	cases := []struct {
		name string
		refs []string
		want CodeRange
	}{
		{"la rama no existe", nil, CodeRange{Head: head, Absent: true}},
		{"excluye las remotas que existen, sin repetir", []string{head, "refs/remotes/origin/feat/x-backend", "refs/remotes/origin/feat/x", "refs/remotes/origin/develop"},
			CodeRange{Head: head, Exclude: []string{"refs/remotes/origin/feat/x-backend", "refs/remotes/origin/feat/x", "refs/remotes/origin/develop"}}},
		{"la base remota también cuenta", []string{head, "refs/remotes/origin/main"},
			CodeRange{Head: head, Exclude: []string{"refs/remotes/origin/main"}}},
		{"sin remotas, la integración local", []string{head, "refs/heads/develop"},
			CodeRange{Head: head, Exclude: []string{"refs/heads/develop"}}},
		{"sin nada con que comparar", []string{head}, CodeRange{Head: head, Unknown: true}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := code.Range(func(ref string) (bool, error) {
				for _, known := range tc.refs {
					if known == ref {
						return true, nil
					}
				}
				return false, nil
			})
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Range = %+v, %v; se esperaba %+v", got, err, tc.want)
			}
		})
	}

	failure := errors.New("git roto")
	if _, err := code.Range(func(string) (bool, error) { return false, failure }); !errors.Is(err, failure) {
		t.Errorf("un fallo al resolver debe propagarse, error = %v", err)
	}
}
