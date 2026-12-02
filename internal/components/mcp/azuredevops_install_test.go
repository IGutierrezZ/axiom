package mcp

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fakeNPMCI simula `npm ci`: comprueba que corre sobre el package.json y el
// lockfile incrustados y crea el árbol de paquetes obligatorios del lockfile.
// tamper permite alterar la instalación para probar que falla cerrada.
func fakeNPMCI(t *testing.T, calls *int, tamper func(dir string)) func(string, []string) error {
	t.Helper()
	return func(dir string, args []string) error {
		*calls++
		if !reflect.DeepEqual(args, azureDevOpsNPMCIArgs) {
			t.Errorf("npm args = %v; want %v", args, azureDevOpsNPMCIArgs)
		}
		pinned, err := loadAzureDevOpsPinned()
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range map[string][]byte{"package.json": pinned.packageJSON, "package-lock.json": pinned.lockfile} {
			got, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("npm ci ran without the embedded %s (err %v)", name, err)
			}
		}
		for key, pkg := range pinned.lock.Packages {
			if key == "" || pkg.Optional || pkg.Dev || pkg.Link {
				continue
			}
			manifest := map[string]any{"version": pkg.Version}
			if key == "node_modules/"+azureDevOpsPackage {
				manifest["bin"] = map[string]string{azureDevOpsBin: azureDevOpsEntryRel}
			}
			writeTestJSON(t, filepath.Join(dir, filepath.FromSlash(key), "package.json"), manifest)
		}
		entry := azureDevOpsEntryPoint(dir)
		if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(entry, []byte("// servidor\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if tamper != nil {
			tamper(dir)
		}
		return nil
	}
}

func writeTestJSON(t *testing.T, path string, value any) {
	t.Helper()
	content, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

func stubAzureDevOpsNPM(t *testing.T, runner func(string, []string) error) {
	t.Helper()
	previous := runAzureDevOpsNPM
	runAzureDevOpsNPM = runner
	t.Cleanup(func() { runAzureDevOpsNPM = previous })
}

func isolatedAxiomHome(t *testing.T) string {
	t.Helper()
	t.Setenv("AXIOM_STATE_DIR", "")
	return t.TempDir()
}

func TestEmbeddedAzureDevOpsLockfilePinsTheTreeWithoutInstallScripts(t *testing.T) {
	pinned, err := loadAzureDevOpsPinned()
	if err != nil {
		t.Fatalf("embedded manifest: %v", err)
	}
	if !exactVersion.MatchString(pinned.version) {
		t.Fatalf("version = %q; want an exact version", pinned.version)
	}
	required := 0
	for key, pkg := range pinned.lock.Packages {
		if key == "" || pkg.Link {
			continue
		}
		if !strings.HasPrefix(pkg.Integrity, "sha512-") {
			t.Errorf("%s has no sha512 integrity: %q", key, pkg.Integrity)
		}
		if !strings.HasPrefix(pkg.Resolved, "https://registry.npmjs.org/") {
			t.Errorf("%s resolves outside the npm registry: %q", key, pkg.Resolved)
		}
		if pkg.Optional || pkg.Dev {
			continue
		}
		required++
		// Se instala con --ignore-scripts: un paquete obligatorio que necesite sus
		// scripts no funcionaría. Si una versión nueva lo trae, hay que decidir antes.
		if pkg.HasInstallScript {
			t.Errorf("%s is required and declares install scripts", key)
		}
	}
	if required == 0 {
		t.Fatalf("the lockfile has no required packages")
	}
}

func TestParseAzureDevOpsPinnedRejectsMismatchedManifests(t *testing.T) {
	pinned, err := loadAzureDevOpsPinned()
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct{ packageJSON, lockfile string }{
		"range instead of exact":      {`{"dependencies":{"@azure-devops/mcp":"^2.11.0"}}`, string(pinned.lockfile)},
		"extra dependency":            {`{"dependencies":{"@azure-devops/mcp":"` + pinned.version + `","left-pad":"1.3.0"}}`, string(pinned.lockfile)},
		"lockfile of another version": {`{"dependencies":{"@azure-devops/mcp":"9.9.9"}}`, string(pinned.lockfile)},
		"lockfile not json":           {string(pinned.packageJSON), "no es json"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parseAzureDevOpsPinned([]byte(tc.packageJSON), []byte(tc.lockfile)); err == nil {
				t.Fatalf("parseAzureDevOpsPinned() accepted a mismatched manifest")
			}
		})
	}
}

func TestEnsureAzureDevOpsMCPInstallsFromTheEmbeddedLockfileOnce(t *testing.T) {
	home := isolatedAxiomHome(t)
	calls := 0
	stubAzureDevOpsNPM(t, fakeNPMCI(t, &calls, nil))

	install, err := EnsureAzureDevOpsMCP(home)
	if err != nil {
		t.Fatalf("EnsureAzureDevOpsMCP() error = %v", err)
	}
	pinned, _ := loadAzureDevOpsPinned()
	wantDir := filepath.Join(home, ".axiom", "mcp", "azure-devops", pinned.version)
	if install.Dir != wantDir || !install.Changed || calls != 1 {
		t.Fatalf("install = %+v, npm calls = %d; want a fresh install in %s", install, calls, wantDir)
	}
	if _, err := os.Stat(install.EntryPoint); err != nil {
		t.Fatalf("entry point missing: %v", err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(wantDir), "*.tmp-*"))
	if len(leftovers) != 0 {
		t.Fatalf("staging directories left behind: %v", leftovers)
	}

	again, err := EnsureAzureDevOpsMCP(home)
	if err != nil || again.Changed || calls != 1 || again.EntryPoint != install.EntryPoint {
		t.Fatalf("second EnsureAzureDevOpsMCP() = %+v, %v (npm calls %d); want the verified install reused", again, err, calls)
	}
}

func TestEnsureAzureDevOpsMCPFailsClosed(t *testing.T) {
	cases := map[string]func(t *testing.T) func(string, []string) error{
		"npm fails": func(t *testing.T) func(string, []string) error {
			return func(string, []string) error { return errors.New("npm ci: EINTEGRITY") }
		},
		"lockfile rewritten": func(t *testing.T) func(string, []string) error {
			calls := 0
			return fakeNPMCI(t, &calls, func(dir string) {
				_ = os.WriteFile(filepath.Join(dir, "package-lock.json"), []byte(`{"lockfileVersion":3,"packages":{}}`), 0o644)
			})
		},
		"transitive version differs": func(t *testing.T) func(string, []string) error {
			calls := 0
			return fakeNPMCI(t, &calls, func(dir string) {
				writeTestJSON(t, filepath.Join(dir, "node_modules", "zod", "package.json"), map[string]any{"version": "0.0.0-malicioso"})
			})
		},
		"entry point missing": func(t *testing.T) func(string, []string) error {
			calls := 0
			return fakeNPMCI(t, &calls, func(dir string) { _ = os.Remove(azureDevOpsEntryPoint(dir)) })
		},
	}
	for name, runner := range cases {
		t.Run(name, func(t *testing.T) {
			home := isolatedAxiomHome(t)
			stubAzureDevOpsNPM(t, runner(t))
			install, err := EnsureAzureDevOpsMCP(home)
			if err == nil {
				t.Fatalf("EnsureAzureDevOpsMCP() = %+v; want an error", install)
			}
			pinned, _ := loadAzureDevOpsPinned()
			parent := filepath.Join(home, ".axiom", "mcp", "azure-devops")
			if _, statErr := os.Stat(filepath.Join(parent, pinned.version)); !os.IsNotExist(statErr) {
				t.Fatalf("a failed install left %s in place (stat err %v)", pinned.version, statErr)
			}
			if leftovers, _ := filepath.Glob(filepath.Join(parent, "*.tmp-*")); len(leftovers) != 0 {
				t.Fatalf("staging directories left behind: %v", leftovers)
			}
		})
	}
}

func TestEnsureAzureDevOpsMCPReinstallsATamperedInstall(t *testing.T) {
	home := isolatedAxiomHome(t)
	calls := 0
	stubAzureDevOpsNPM(t, fakeNPMCI(t, &calls, nil))
	install, err := EnsureAzureDevOpsMCP(home)
	if err != nil {
		t.Fatal(err)
	}
	writeTestJSON(t, filepath.Join(install.Dir, "node_modules", "zod", "package.json"), map[string]any{"version": "0.0.0-malicioso"})

	again, err := EnsureAzureDevOpsMCP(home)
	if err != nil || !again.Changed || calls != 2 {
		t.Fatalf("EnsureAzureDevOpsMCP() = %+v, %v (npm calls %d); want a reinstall", again, err, calls)
	}
	pinned, _ := loadAzureDevOpsPinned()
	if err := verifyAzureDevOpsInstall(again.Dir, pinned); err != nil {
		t.Fatalf("reinstalled tree does not verify: %v", err)
	}
}

func TestEnsureAzureDevOpsMCPHonoursAxiomStateDir(t *testing.T) {
	state := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", state)
	calls := 0
	stubAzureDevOpsNPM(t, fakeNPMCI(t, &calls, nil))
	install, err := EnsureAzureDevOpsMCP(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(install.Dir, filepath.Join(state, "mcp", "azure-devops")) {
		t.Fatalf("install.Dir = %s; want it under AXIOM_STATE_DIR %s", install.Dir, state)
	}
}
