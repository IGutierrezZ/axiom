package autoskill

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

// setRegistryMode fija el modo como lo haría el enlazador y lo restaura al acabar. Las pruebas
// que lo usan no son paralelas: la variable es global.
func setRegistryMode(t *testing.T, mode string) {
	t.Helper()
	original := RegistryMode
	RegistryMode = mode
	t.Cleanup(func() { RegistryMode = original })
}

// newCountingRegistry sirve un registro con la skill de Go y cuenta las peticiones que recibe.
func newCountingRegistry(t *testing.T) (url string, requests *atomic.Int64) {
	t.Helper()
	skill := []byte("---\nname: go-best-practices\ndescription: \"Trigger: código Go.\"\n---\n\nCuerpo.\n")
	sum := sha256.Sum256(skill)
	index, err := json.Marshal(RegistryIndex{Version: 1, Skills: map[string]RegistrySkillEntry{
		"go-best-practices": {
			SkillPath: "go-best-practices",
			Files:     []string{"SKILL.md"},
			SHA256:    map[string]string{"SKILL.md": hex.EncodeToString(sum[:])},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	requests = &atomic.Int64{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/index.json":
			_, _ = w.Write(index)
		case "/go-best-practices/SKILL.md":
			_, _ = w.Write(skill)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL, requests
}

// newGoWorkspace crea un proyecto cuyo stack (Go) tiene skill en el registro de prueba.
func newGoWorkspace(t *testing.T) string {
	t.Helper()
	workspace := t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "go.mod"), []byte("module ejemplo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return workspace
}

func TestRegistroEncendidoPorDefecto(t *testing.T) {
	if !RegistryEnabled() {
		t.Fatalf("sin -ldflags el registro debe estar encendido (RegistryMode = %q)", RegistryMode)
	}

	url, requests := newCountingRegistry(t)
	workspace := newGoWorkspace(t)
	client := NewClient(ClientOptions{BaseURL: url, CacheDir: filepath.Join(workspace, ".axiom", "cache", "autoskills")})
	report, err := NewManager(workspace, client, nil).Scan(context.Background(), "", false)
	if err != nil {
		t.Fatalf("Scan() con el registro encendido: %v", err)
	}
	if len(report.SkillsProposed) != 1 || report.TotalInInbox != 1 {
		t.Errorf("se esperaba una propuesta en el buzón, informe = %+v", report)
	}
	if requests.Load() == 0 {
		t.Error("el escaneo encendido debe consultar el registro")
	}
}

// Falla cerrado: solo el valor exacto enciende el registro.
func TestRegistroSoloSeEnciendeConElValorExacto(t *testing.T) {
	for mode, want := range map[string]bool{
		"enabled": true, "disabled": false, "": false, "off": false, "Enabled": false, "enabled ": false, "true": false,
	} {
		t.Run("modo="+mode, func(t *testing.T) {
			setRegistryMode(t, mode)
			if got := RegistryEnabled(); got != want {
				t.Errorf("RegistryEnabled() con %q = %v, want %v", mode, got, want)
			}
		})
	}
}

func TestRegistroApagadoNoHaceNingunaPeticionNiEscribe(t *testing.T) {
	setRegistryMode(t, "disabled")
	url, requests := newCountingRegistry(t)

	for _, offline := range []bool{false, true} {
		workspace := newGoWorkspace(t)
		// Una caché del registro anterior tampoco se lee.
		cacheDir := filepath.Join(t.TempDir(), "cache")
		if err := os.MkdirAll(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(cacheDir, "index.json"), []byte(`{"version":1,"skills":{}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		client := NewClient(ClientOptions{BaseURL: url, CacheDir: cacheDir, Offline: offline})

		if _, err := NewManager(workspace, client, nil).Scan(context.Background(), "", offline); !errors.Is(err, ErrRegistryDisabled) {
			t.Errorf("Scan(offline=%v) = %v, want ErrRegistryDisabled", offline, err)
		}
		if _, err := os.Stat(filepath.Join(workspace, ".axiom")); !os.IsNotExist(err) {
			t.Errorf("Scan(offline=%v) no debe crear carpetas (stat err = %v)", offline, err)
		}
		if _, err := client.FetchIndex(context.Background()); !errors.Is(err, ErrRegistryDisabled) {
			t.Errorf("FetchIndex(offline=%v) = %v, want ErrRegistryDisabled", offline, err)
		}
		if _, err := client.FetchSkillFile(context.Background(), "go-best-practices", "SKILL.md"); !errors.Is(err, ErrRegistryDisabled) {
			t.Errorf("FetchSkillFile(offline=%v) = %v, want ErrRegistryDisabled", offline, err)
		}
		entry := RegistrySkillEntry{Files: []string{"SKILL.md"}}
		if _, err := client.FetchAndVerifySkill(context.Background(), "go-best-practices", entry); err == nil {
			t.Errorf("FetchAndVerifySkill(offline=%v) debe fallar con el registro apagado", offline)
		}
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("el registro recibió %d peticiones con autoskills apagado", got)
	}
}

// Las propuestas que ya estaban en el buzón se gestionan en local, sin usar el registro.
func TestRegistroApagadoConservaElBuzon(t *testing.T) {
	setRegistryMode(t, "disabled")
	url, requests := newCountingRegistry(t)
	workspace := t.TempDir()
	for _, name := range []string{"previa", "descartable"} {
		writeInboxRaw(t, workspace, name, "---\nname: "+name+"\ndescription: \"Trigger: prueba.\"\n---\n\nCuerpo.\n",
			`{"name":"`+name+`","origin":"midudev","verified":true}`)
	}
	manager := NewManager(workspace, NewClient(ClientOptions{BaseURL: url}), nil)
	manager.RegenerateIndex = func(cwd, home string) error { return nil }

	inbox, err := manager.ListInbox()
	if err != nil || len(inbox) != 2 {
		t.Fatalf("ListInbox() = %d propuestas, err %v; want 2", len(inbox), err)
	}
	if outcome, err := manager.Approve("previa"); err != nil || !outcome.Promoted {
		t.Fatalf("Approve() = %+v, %v; want promoción local", outcome, err)
	}
	if _, err := os.Stat(filepath.Join(workspace, "skills", "previa", "SKILL.md")); err != nil {
		t.Errorf("la skill aprobada debe estar en skills/: %v", err)
	}
	if err := manager.Reject("descartable"); err != nil {
		t.Errorf("Reject() = %v", err)
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("aprobar y rechazar hicieron %d peticiones al registro", got)
	}
}

// El enlazador ignora en silencio un -X cuya ruta no existe: autoskills quedaría encendido. Esta
// prueba ata la ruta documentada a la del paquete, que cambia con la versión mayor del módulo.
func TestLaDocumentacionDaElLdflagsExacto(t *testing.T) {
	want := "-X " + reflect.TypeOf(Manager{}).PkgPath() + ".RegistryMode=disabled"
	for _, path := range []string{filepath.Join("..", "..", "docs", "usage.md"), "registry_switch.go"} {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), want) {
			t.Errorf("%s no contiene %q", path, want)
		}
	}
}

// Ninguna opción, variable de entorno ni fichero puede encender el registro si ningún código de
// producción asigna la variable: solo la nombra registry_switch.go.
func TestSoloElInterruptorNombraRegistryMode(t *testing.T) {
	root := filepath.Join("..", "..")
	scanned := 0
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			scanned++
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if strings.Contains(string(body), "RegistryMode") && d.Name() != "registry_switch.go" {
				t.Errorf("%s nombra RegistryMode: usa RegistryEnabled(); solo el enlazador fija el modo", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned < 100 {
		t.Fatalf("la guarda solo leyó %d ficheros: la raíz del repositorio no es la esperada", scanned)
	}
}
