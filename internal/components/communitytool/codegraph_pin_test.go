package communitytool

import (
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/components/toolpins"
	"github.com/IGutierrezZ/axiom/v3/internal/model"
)

// verifiedPackage sustituye, en las órdenes registradas por las pruebas, la ruta
// temporal del paquete ya verificado, que cambia en cada ejecución.
const verifiedPackage = "<paquete-verificado>"

var verifiedPackagePath = regexp.MustCompile(`\S*axiom-codegraph-\d+[\\/]colbymchenry-codegraph-[\d.]+\.tgz`)

func normalizeRecorded(s string) string {
	return verifiedPackagePath.ReplaceAllString(s, verifiedPackage)
}

func recordedCommand(name string, args []string) string {
	return normalizeRecorded(strings.Join(append([]string{name}, args...), " "))
}

// testCodeGraphPackage es el contenido que las pruebas fingen como paquete fijado.
var testCodeGraphPackage = []byte("paquete de codegraph de pruebas")

func integrityOf(content []byte) string {
	sum := sha512.Sum512(content)
	return "sha512-" + base64.StdEncoding.EncodeToString(sum[:])
}

// installFakeCodeGraphPackage fija una integridad de pruebas y hace que la obtención del
// paquete escriba content en destDir sin usar npm ni la red. TestMain la aplica a todas
// las pruebas; las que necesitan otro contenido la repiten con él.
func installFakeCodeGraphPackage(content []byte) (restore func(), fetches *int) {
	origPin, origFetch := codeGraphPin, codeGraphFetchPackage
	codeGraphPin.Integrity = integrityOf(testCodeGraphPackage)
	count := 0
	codeGraphFetchPackage = func(_ string, _ Runner, destDir string) (string, error) {
		count++
		path := filepath.Join(destDir, codeGraphTarballName(codeGraphPin))
		return path, os.WriteFile(path, content, 0o644)
	}
	return func() { codeGraphPin, codeGraphFetchPackage = origPin, origFetch }, &count
}

func useFakeCodeGraphPackage(t *testing.T, content []byte) *int {
	t.Helper()
	restore, fetches := installFakeCodeGraphPackage(content)
	t.Cleanup(restore)
	return fetches
}

func TestVerifyCodeGraphPackage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.tgz")
	if err := os.WriteFile(path, testCodeGraphPackage, 0o644); err != nil {
		t.Fatal(err)
	}
	good := integrityOf(testCodeGraphPackage)
	tests := []struct {
		name, integrity string
		wantErr         bool
	}{
		{"coincide", good, false},
		{"distinta", integrityOf([]byte("otro contenido")), true},
		{"sin prefijo sha512", strings.TrimPrefix(good, "sha512-"), true},
		{"sha1 no vale", "sha1-" + strings.TrimPrefix(good, "sha512-"), true},
		{"base64 roto", "sha512-%%%", true},
		{"longitud incorrecta", "sha512-" + base64.StdEncoding.EncodeToString([]byte("corto")), true},
		{"vacía", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := verifyCodeGraphPackage(path, tt.integrity)
			if (err != nil) != tt.wantErr {
				t.Fatalf("verifyCodeGraphPackage() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestInstallCodeGraphIntegrityMismatchInstallsNothing(t *testing.T) {
	home := t.TempDir()
	useFakeCodeGraphPackage(t, []byte("paquete manipulado"))

	var commands []string
	_, err := InstallWithHome(model.CommunityToolCodeGraph, "/work/project", home, RunnerFunc(func(name string, args ...string) error {
		commands = append(commands, recordedCommand(name, args))
		return nil
	}), DetectorFunc(func(string) (string, error) { return "", errors.New("not found") }))
	if err == nil || !strings.Contains(err.Error(), "integridad") {
		t.Fatalf("InstallWithHome() error = %v, want integrity mismatch", err)
	}
	if len(commands) != 0 {
		t.Fatalf("no debe ejecutarse ninguna orden tras un fallo de integridad, se ejecutó %#v", commands)
	}
}

func TestInstallCodeGraphFetchFailureInstallsNothing(t *testing.T) {
	origFetch := codeGraphFetchPackage
	t.Cleanup(func() { codeGraphFetchPackage = origFetch })
	codeGraphFetchPackage = func(string, Runner, string) (string, error) { return "", errors.New("registro caído") }

	var commands []string
	_, err := InstallWithHome(model.CommunityToolCodeGraph, "/work/project", t.TempDir(), RunnerFunc(func(name string, args ...string) error {
		commands = append(commands, name)
		return nil
	}), DetectorFunc(func(string) (string, error) { return "", errors.New("not found") }))
	if err == nil || !strings.Contains(err.Error(), "registro caído") {
		t.Fatalf("InstallWithHome() error = %v, want fetch error", err)
	}
	if len(commands) != 0 {
		t.Fatalf("no debe ejecutarse ninguna orden, se ejecutó %#v", commands)
	}
}

func TestInstallCodeGraphInstallsTheVerifiedPackageFileNotTheName(t *testing.T) {
	for _, pm := range []string{"npm", "pnpm"} {
		t.Run(pm, func(t *testing.T) {
			prev := codeGraphPackageLookPath
			t.Cleanup(func() { codeGraphPackageLookPath = prev })
			codeGraphPackageLookPath = func(name string) (string, error) {
				if name == pm {
					return "/bin/" + pm, nil
				}
				return "", errors.New("not found")
			}
			fetches := useFakeCodeGraphPackage(t, testCodeGraphPackage)

			var first []string
			installed := false
			_, err := InstallWithHome(model.CommunityToolCodeGraph, "/work/project", t.TempDir(), RunnerFunc(func(name string, args ...string) error {
				if first == nil {
					first = append([]string{name}, args...)
					if data, readErr := os.ReadFile(args[len(args)-1]); readErr != nil || string(data) != string(testCodeGraphPackage) {
						t.Errorf("el paquete verificado debe existir al instalar: %v", readErr)
					}
				}
				installed = true
				return nil
			}), DetectorFunc(func(string) (string, error) {
				if installed {
					return "/bin/codegraph", nil
				}
				return "", errors.New("not found")
			}))
			if err != nil {
				t.Fatalf("InstallWithHome() error = %v", err)
			}
			if *fetches != 1 {
				t.Fatalf("obtenciones del paquete = %d, want 1", *fetches)
			}
			wantHead := map[string][]string{"npm": {"npm", "install", "-g", "--ignore-scripts"}, "pnpm": {"pnpm", "add", "-g", "--ignore-scripts"}}[pm]
			if len(first) != len(wantHead)+1 || !reflect.DeepEqual(first[:len(wantHead)], wantHead) {
				t.Fatalf("primera orden = %#v, want %v <ruta del paquete>", first, wantHead)
			}
			if strings.Contains(strings.Join(first, " "), "@latest") || strings.Contains(first[len(first)-1], "@colbymchenry") {
				t.Fatalf("no debe instalarse por nombre ni con @latest: %#v", first)
			}
		})
	}
}

func TestDefaultCodeGraphFetchPackageNpmPacksThePinnedSpec(t *testing.T) {
	var got []string
	runner := RunnerFunc(func(name string, args ...string) error {
		got = append([]string{name}, args...)
		return nil
	})
	dest := t.TempDir()
	path, err := defaultCodeGraphFetchPackage("npm", runner, dest)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"npm", "pack", toolpins.CodeGraph.Spec(), "--pack-destination", dest}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("npm recibió %#v, want %#v", got, want)
	}
	if want := filepath.Join(dest, "colbymchenry-codegraph-"+toolpins.CodeGraph.Version+".tgz"); path != want {
		t.Fatalf("ruta = %q, want %q", path, want)
	}
}

func TestDefaultCodeGraphFetchPackagePnpmDownloadsFromRegistry(t *testing.T) {
	var requested string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested = r.URL.Path
		w.Write(testCodeGraphPackage)
	}))
	defer server.Close()
	origURL, origClient := codeGraphRegistryBaseURL, codeGraphHTTPClient
	codeGraphRegistryBaseURL, codeGraphHTTPClient = server.URL, server.Client()
	t.Cleanup(func() { codeGraphRegistryBaseURL, codeGraphHTTPClient = origURL, origClient })

	path, err := defaultCodeGraphFetchPackage("pnpm", RunnerFunc(func(string, ...string) error {
		t.Error("pnpm no debe ejecutar órdenes para obtener el paquete")
		return nil
	}), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if want := "/@colbymchenry/codegraph/-/codegraph-" + toolpins.CodeGraph.Version + ".tgz"; requested != want {
		t.Fatalf("ruta pedida = %q, want %q", requested, want)
	}
	if data, _ := os.ReadFile(path); string(data) != string(testCodeGraphPackage) {
		t.Fatalf("contenido descargado = %q", data)
	}
}

// pinCodeGraphVersion cambia la versión fijada durante la prueba. Las pruebas del
// contrato de objetivos (codeGraphUpstreamVersion) la igualan a la instalada para que
// la actualización a la versión fijada no tape lo que comprueban.
func pinCodeGraphVersion(t *testing.T, version string) {
	t.Helper()
	previous := codeGraphPin
	codeGraphPin.Version = version
	t.Cleanup(func() { codeGraphPin = previous })
}

// installCodeGraphWithInstalledVersion ejecuta InstallWithHome con una CLI ya instalada
// en la versión dada y devuelve las órdenes ejecutadas y el resultado.
func installCodeGraphWithInstalledVersion(t *testing.T, version string, ok bool) (Result, []string) {
	t.Helper()
	home := installHomeWithTwoNativeTargets(t)
	stubCodeGraphVersion(t, version, ok)
	previousLookPath := codeGraphPackageLookPath
	t.Cleanup(func() { codeGraphPackageLookPath = previousLookPath })
	codeGraphPackageLookPath = func(name string) (string, error) {
		if name == "npm" {
			return "/bin/npm", nil
		}
		return "", errors.New("not found")
	}
	var commands []string
	result, err := InstallWithHome(model.CommunityToolCodeGraph, "/work/project", home, RunnerFunc(func(name string, args ...string) error {
		commands = append(commands, recordedCommand(name, args))
		mustWrite(t, filepath.Join(home, ".claude.json"), `{"mcpServers":{"codegraph":{"command":"codegraph","args":["serve","--mcp"]}}}`)
		mustWrite(t, filepath.Join(home, ".cursor", "mcp.json"), `{"mcpServers":{"codegraph":{"command":"codegraph"}}}`)
		return nil
	}), DetectorFunc(func(string) (string, error) { return "/bin/codegraph", nil }))
	if err != nil {
		t.Fatalf("InstallWithHome() error = %v", err)
	}
	return result, commands
}

func TestInstallUpdatesInstalledCodeGraphOlderThanThePin(t *testing.T) {
	pinCodeGraphVersion(t, "1.6.7")
	_, commands := installCodeGraphWithInstalledVersion(t, "1.6.2", true)

	want := []string{
		"npm install -g --ignore-scripts " + verifiedPackage,
		"codegraph install --target claude,cursor --location global --yes",
	}
	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("órdenes = %#v, want %#v", commands, want)
	}
}

func TestInstallLeavesCodeGraphAtOrAboveThePinAlone(t *testing.T) {
	for _, installed := range []string{"1.6.7", "1.7.0"} {
		t.Run(installed, func(t *testing.T) {
			pinCodeGraphVersion(t, "1.6.7")
			_, commands := installCodeGraphWithInstalledVersion(t, installed, true)
			for _, command := range commands {
				if strings.HasPrefix(command, "npm ") {
					t.Fatalf("con %s instalada no debe reinstalarse el paquete: %#v", installed, commands)
				}
			}
		})
	}
}

func TestInstallWarnsWhenInstalledCodeGraphVersionIsUnreadable(t *testing.T) {
	pinCodeGraphVersion(t, "1.6.7")
	result, commands := installCodeGraphWithInstalledVersion(t, "", false)

	for _, command := range commands {
		if strings.HasPrefix(command, "npm ") {
			t.Fatalf("una versión ilegible no debe reinstalar el paquete: %#v", commands)
		}
	}
	if !hasManualActionContaining(result.ManualActions, "No se pudo leer la versión") {
		t.Fatalf("ManualActions = %#v, want aviso de versión ilegible", result.ManualActions)
	}
}
