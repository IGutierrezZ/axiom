package opencodedefault

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const utf8BOM = "\xEF\xBB\xBF"

// userPermission es una política del usuario sensible al orden: OpenCode resuelve
// por última coincidencia, así que la regla anterior al catch-all queda anulada
// por él. Ordenarla alfabéticamente pondría "*" delante y cambiaría el resultado.
const userPermission = `"permission":{"bash":{"make deploy":"ask","*":"allow"}}`

// assertBOMAndPermissionOrder comprueba que el documento empieza por un único BOM
// y que las reglas de bash siguen en el orden del usuario.
func assertBOMAndPermissionOrder(t *testing.T, stage string, got []byte) {
	t.Helper()
	if !bytes.HasPrefix(got, []byte(utf8BOM)) || bytes.Count(got, []byte(utf8BOM)) != 1 {
		t.Fatalf("%s: se esperaba exactamente un BOM inicial:\n%q", stage, got)
	}
	deploy := bytes.Index(got, []byte(`"make deploy"`))
	catchAll := bytes.Index(got, []byte(`"*"`))
	if deploy < 0 || catchAll < 0 || deploy > catchAll {
		t.Fatalf("%s: las reglas de bash cambiaron de orden:\n%s", stage, got)
	}
}

func TestInstallKeepsBOMAndPermissionOrder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		prepare  func(string) (*InstallPlan, error)
		fileName string
	}{
		{"global json", PrepareInstall, "opencode.json"},
		{"proyecto json", PrepareInstallPreservingJSONC, "opencode.json"},
		{"proyecto jsonc", PrepareInstallPreservingJSONC, "opencode.jsonc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := filepath.Join(t.TempDir(), tc.fileName)
			check(t, os.WriteFile(settings, []byte(utf8BOM+`{`+userPermission+`,"profile":true}`), 0o644))

			plan, err := tc.prepare(settings)
			check(t, err)
			_, err = plan.Apply()
			check(t, err)

			got := read(t, settings)
			assertBOMAndPermissionOrder(t, "instalación", got)
			if !bytes.Contains(got, []byte(`"default_agent": "`+ManagedAgent+`"`)) {
				t.Fatalf("default_agent no se fijó:\n%s", got)
			}
		})
	}
}

func TestUninstallKeepsBOMAndPermissionOrder(t *testing.T) {
	for _, tc := range []struct {
		name        string
		previous    string
		wantDefault string
	}{
		{name: "quita el default de Axiom", previous: ""},
		{name: "devuelve el default anterior", previous: `"default_agent":"build",`, wantDefault: "build"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := filepath.Join(t.TempDir(), "opencode.json")
			check(t, os.WriteFile(settings, []byte(utf8BOM+`{`+tc.previous+userPermission+`,"profile":true}`), 0o644))

			install, err := PrepareInstall(settings)
			check(t, err)
			_, err = install.Apply()
			check(t, err)

			uninstall, err := PrepareUninstall(settings)
			check(t, err)
			raw := read(t, settings)
			_, removed, err := uninstall.Apply(raw, true)
			check(t, err)
			if removed {
				t.Fatal("el fichero del usuario no debía borrarse")
			}

			got := read(t, settings)
			assertBOMAndPermissionOrder(t, "desinstalación", got)
			switch {
			case tc.wantDefault == "" && strings.Contains(string(got), `"default_agent"`):
				t.Fatalf("default_agent debía desaparecer:\n%s", got)
			case tc.wantDefault != "" && !bytes.Contains(got, []byte(`"default_agent": "`+tc.wantDefault+`"`)):
				t.Fatalf("default_agent %q no se devolvió:\n%s", tc.wantDefault, got)
			}
			if !bytes.Contains(got, []byte(`"profile": true`)) && !bytes.Contains(got, []byte(`"profile":true`)) {
				t.Fatalf("se perdió una clave del usuario:\n%s", got)
			}
		})
	}
}

// Quitar default_agent edita el texto del documento: con la clave repetida deben
// desaparecer todas las apariciones, porque OpenCode leería la última.
func TestUninstallRemovesRepeatedManagedDefault(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "opencode.json")
	body := `{"default_agent":"` + ManagedAgent + `",` + userPermission + `,"default_agent":"` + ManagedAgent + `"}`
	check(t, os.WriteFile(settings, []byte(body), 0o644))

	plan, err := PrepareUninstall(settings)
	check(t, err)
	_, _, err = plan.Apply([]byte(body), true)
	check(t, err)

	got := read(t, settings)
	if bytes.Contains(got, []byte(`"default_agent"`)) || !bytes.Contains(got, []byte(`"make deploy"`)) {
		t.Fatalf("settings = %s", got)
	}
}
