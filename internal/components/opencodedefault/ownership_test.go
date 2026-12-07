package opencodedefault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	check(t, err)
	return data
}
func TestOwnershipLifecycle(t *testing.T) {
	settings := filepath.Join(t.TempDir(), "opencode.json")
	write := func(body string) { check(t, os.WriteFile(settings, []byte(body), 0o644)) }
	install := func() {
		plan, err := PrepareInstall(settings)
		check(t, err)
		_, err = plan.Apply()
		check(t, err)
	}
	uninstall := func() {
		plan, err := PrepareUninstall(settings)
		check(t, err)
		raw, err := os.ReadFile(settings)
		_, _, applyErr := plan.Apply(raw, err == nil)
		check(t, applyErr)
	}
	wantDefault := func(want string) {
		got := read(t, settings)
		if !bytes.Contains(got, []byte(`"default_agent": "`+want+`"`)) {
			t.Fatalf("default %q not restored: %s", want, got)
		}
	}
	write(`{"default_agent":"build","agent":{"gentle-orchestrator":{}},"profile":true}`)
	install()
	install()
	uninstall()
	wantDefault("build")
	write(`{"default_agent":"plan","profile":true}`)
	install()
	uninstall()
	wantDefault("plan")
	install()
	check(t, os.Remove(settings))
	write(`{"default_agent":"gentle-orchestrator","profile":true}`)
	install()
	uninstall()
	wantDefault("gentle-orchestrator")
	install()
	check(t, os.Remove(settings))
	uninstall()
	if _, err := os.Stat(OwnershipPath(settings)); !os.IsNotExist(err) {
		t.Fatalf("stale ownership remains: %v", err)
	}
	install()
	uninstall()
	if _, err := os.Stat(settings); !os.IsNotExist(err) {
		t.Fatalf("fresh absence was not restored: %v", err)
	}
	write(`{"default_agent":"build"}`)
	before := read(t, settings)
	check(t, os.WriteFile(OwnershipPath(settings), []byte(`{"schema":"wrong"}`), 0o644))
	if _, err := PrepareUninstall(settings); err == nil {
		t.Fatal("malformed ownership was accepted")
	}
	if after := read(t, settings); !bytes.Equal(before, after) {
		t.Fatalf("settings changed: %q", after)
	}
}

func TestUninstallWithoutOwnershipHandlesDefaultAgent(t *testing.T) {
	for _, tt := range []struct {
		name         string
		defaultAgent string
		wantPresent  bool
	}{
		{name: "managed default is removed", defaultAgent: ManagedAgent},
		{name: "user default is preserved", defaultAgent: "build", wantPresent: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			settings := filepath.Join(t.TempDir(), "opencode.json")
			original := `{"default_agent":"` + tt.defaultAgent + `","agent":{"gentle-orchestrator":{}},"profile":true}`
			check(t, os.WriteFile(settings, []byte(original), 0o644))
			plan, err := PrepareUninstall(settings)
			check(t, err)

			cleaned := []byte(`{"default_agent":"` + tt.defaultAgent + `","profile":true}`)
			_, _, err = plan.Apply(cleaned, true)
			check(t, err)

			// Sin cambio de default_agent el documento limpiado se escribe tal cual, así
			// que se compara su contenido, no su formato.
			got := read(t, settings)
			root, err := filemerge.UnmarshalJSONObject(got)
			check(t, err)
			value, present := root["default_agent"]
			if present != tt.wantPresent || present && value != tt.defaultAgent {
				t.Fatalf("settings = %s", got)
			}
		})
	}
}

func TestOwnershipMarkerMigratesLegacyName(t *testing.T) {
	dir := t.TempDir()
	settings := filepath.Join(dir, "opencode.json")
	legacy := filepath.Join(dir, ".gentle-ai-default-agent.json")
	check(t, os.WriteFile(settings, []byte("{}\n"), 0o644))
	check(t, os.WriteFile(legacy, []byte("viejo"), 0o644))

	if err := migrateLegacyOwnership(settings); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(OwnershipPath(settings)); err != nil || string(got) != "viejo" {
		t.Fatalf("el marcador no se movió a %s: %q, %v", OwnershipPath(settings), got, err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("el marcador heredado debía desaparecer: %v", err)
	}
	// Idempotente.
	if err := migrateLegacyOwnership(settings); err != nil {
		t.Fatal(err)
	}

	// Con el marcador nuevo presente, el heredado no se toca.
	check(t, os.WriteFile(legacy, []byte("otro"), 0o644))
	if err := migrateLegacyOwnership(settings); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(OwnershipPath(settings)); string(got) != "viejo" {
		t.Fatalf("el marcador nuevo se pisó: %q", got)
	}
	if got, _ := os.ReadFile(legacy); string(got) != "otro" {
		t.Fatalf("el marcador heredado debía quedar intacto: %q", got)
	}
}

func TestReadOwnershipAcceptsLegacySchemaAndRewritesWithAxiomSchema(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".axiom-default-agent.json")
	legacy := `{"schema":"` + legacySchema + `","version":1,"state":"managed","previous_state":"absent"}`
	check(t, os.WriteFile(path, []byte(legacy), 0o644))

	owned, err := readOwnership(path)
	if err != nil || owned == nil {
		t.Fatalf("el esquema heredado debía leerse: %v", err)
	}
	if got := newOwnership(fieldValue{}); got.Schema != schema || schema != "axiom.opencode-default-agent" {
		t.Fatalf("las escrituras nuevas deben llevar el esquema axiom, got %q", got.Schema)
	}
	check(t, os.WriteFile(path, []byte(`{"schema":"otro.esquema","version":1,"state":"managed","previous_state":"absent"}`), 0o644))
	if _, err := readOwnership(path); err == nil {
		t.Fatal("un esquema desconocido debía rechazarse")
	}
}
