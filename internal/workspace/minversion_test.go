package workspace

import (
	"testing"
)

// La versión mínima se lee del bloque `axiom:` tal como se declaró; sin bloque no
// exige nada.
func TestMinVersionIsLoaded(t *testing.T) {
	cases := map[string]struct {
		blocks string
		want   string
	}{
		"sin bloque":          {blocks: "", want: ""},
		"X.Y.Z":               {blocks: "axiom:\n  min_version: \"3.12.0\"\n", want: "3.12.0"},
		"con v":               {blocks: "axiom:\n  min_version: v3.12.0\n", want: "v3.12.0"},
		"sin comillas":        {blocks: "axiom:\n  min_version: 3.12.0\n", want: "3.12.0"},
		"bloque sin la clave": {blocks: "axiom: {}\n", want: ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := ParseConfig([]byte(declarationsBase + tc.blocks))
			if err != nil {
				t.Fatalf("ParseConfig: %v", err)
			}
			if cfg.Axiom.MinVersion != tc.want {
				t.Fatalf("axiom.min_version = %q, se esperaba %q", cfg.Axiom.MinVersion, tc.want)
			}
		})
	}
}

// Un valor que no es X.Y.Z es un error de configuración que nombra la clave.
func TestMinVersionRejectsNonSemver(t *testing.T) {
	for _, value := range []string{"pronto", "\"3.12\"", "3.12", "\"3.12.0-beta\"", "\"03.1.0\"", "\">=3.12.0\""} {
		t.Run(value, func(t *testing.T) {
			_, err := ParseConfig([]byte(declarationsBase + "axiom:\n  min_version: " + value + "\n"))
			wantErrorContains(t, err, "axiom.min_version", "X.Y.Z")
		})
	}
}

// El binario se compara con la mínima: más antiguo falla con el mensaje que pide
// actualizar; igual, más nuevo o `dev` pasan.
func TestCheckMinVersion(t *testing.T) {
	cfg, err := ParseConfig([]byte(declarationsBase + "axiom:\n  min_version: \"3.12.0\"\n"))
	if err != nil {
		t.Fatalf("ParseConfig: %v", err)
	}
	for _, binary := range []string{"v3.12.0", "3.12.0", "v3.12.1", "v4.0.0", "dev"} {
		if got := cfg.CheckMinVersion(binary); got != nil {
			t.Errorf("CheckMinVersion(%q) = %v, se esperaba nil", binary, got)
		}
	}
	for _, binary := range []string{"v3.11.9", "v3.11.1-0.20261201120000-abcdef123456", "v2.0.0"} {
		got := cfg.CheckMinVersion(binary)
		if got == nil {
			t.Fatalf("CheckMinVersion(%q) = nil, se esperaba un error", binary)
		}
		want := "este proyecto exige Axiom ≥ 3.12.0; tienes " + binary + "; ejecuta `axiom upgrade`"
		if got.Error() != want {
			t.Errorf("mensaje = %q, se esperaba %q", got.Error(), want)
		}
	}

	var none *WorkspaceConfig
	if got := none.CheckMinVersion("v1.0.0"); got != nil {
		t.Errorf("sin configuración no se exige nada: %v", got)
	}
	empty := &WorkspaceConfig{}
	if got := empty.CheckMinVersion("v1.0.0"); got != nil {
		t.Errorf("sin axiom.min_version no se exige nada: %v", got)
	}
}
