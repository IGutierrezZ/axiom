package kirocli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeRun sustituye la ejecución de la CLI y apunta el binario a una ruta ficticia.
func fakeRun(t *testing.T, run func(ctx context.Context, path string, args []string) ([]byte, []byte, error)) {
	t.Helper()
	previousLook, previousRun := lookPath, runList
	lookPath = func(string) (string, error) { return "kiro-cli", nil }
	runList = run
	t.Cleanup(func() { lookPath, runList = previousLook, previousRun })
}

func kindOf(t *testing.T, err error) Kind {
	t.Helper()
	var kindErr *Error
	if !errors.As(err, &kindErr) {
		t.Fatalf("quiero un *Error, hay %v", err)
	}
	return kindErr.Kind
}

func TestListModelsClassifiesEveryFailure(t *testing.T) {
	notLogged := []byte("Not logged in. Set the KIRO_API_KEY environment variable or run `kiro-cli login` first.\n")
	for _, tt := range []struct {
		name   string
		stdout []byte
		stderr []byte
		err    error
		want   Kind
	}{
		{"sin sesión por stderr", nil, notLogged, errors.New("exit status 1"), KindNotLoggedIn},
		{"sin sesión aunque salga con 0", notLogged, nil, nil, KindNotLoggedIn},
		{"fallo sin explicación", nil, []byte("boom"), errors.New("exit status 2"), KindCommandFailed},
		{"salida demasiado grande", nil, nil, &Error{Kind: KindOutputTooLarge}, KindOutputTooLarge},
		{"salida que no es JSON", []byte("hola"), nil, nil, KindUnreadableOutput},
		{"lista vacía", []byte(`{"model_ids":[]}`), nil, nil, KindEmptyCatalog},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fakeRun(t, func(context.Context, string, []string) ([]byte, []byte, error) { return tt.stdout, tt.stderr, tt.err })
			models, err := ListModels(context.Background())
			if models != nil || kindOf(t, err) != tt.want {
				t.Fatalf("ListModels() = %v, %v; quiero el error %s", models, err, tt.want)
			}
		})
	}
}

func TestListModelsRunsTheDocumentedCommandAndReturnsTheModels(t *testing.T) {
	var got []string
	fakeRun(t, func(_ context.Context, path string, args []string) ([]byte, []byte, error) {
		got = append([]string{path}, args...)
		return []byte(`{"default_model":"auto","model_ids":["claude-sonnet-5.5","auto","claude-opus-5.5"]}`), nil, nil
	})
	models, err := ListModels(context.Background())
	if err != nil || strings.Join(models, ",") != "auto,claude-sonnet-5.5,claude-opus-5.5" {
		t.Fatalf("ListModels() = %v, %v; quiero el modelo por defecto primero y sin repetir", models, err)
	}
	if strings.Join(got, " ") != "kiro-cli chat --list-models --format json" {
		t.Errorf("comando = %q", strings.Join(got, " "))
	}
}

// realListModelsOutput es la salida de `kiro-cli chat --list-models --format json`
// (kiro-cli 3.11.1) con una sesión iniciada.
const realListModelsOutput = `{"models":[{"model_name":"auto","description":"Models chosen by task for optimal usage and consistent quality","model_id":"auto","context_window_tokens":1000000,"rate_multiplier":1.0,"rate_unit":"Credit"},{"model_name":"claude-opus-5.5","description":"Claude Opus 5.5 model with 1M context window","model_id":"claude-opus-5.5","context_window_tokens":1000000,"rate_multiplier":2.0,"rate_unit":"Credit"},{"model_name":"claude-sonnet-5.5","description":"Claude Sonnet 5.5 model with 1M context window","model_id":"claude-sonnet-5.5","context_window_tokens":1000000,"rate_multiplier":1.3,"rate_unit":"Credit"},{"model_name":"claude-haiku-5.5","description":"Claude Haiku 5.5 model with 1M context window","model_id":"claude-haiku-5.5","context_window_tokens":1000000,"rate_multiplier":0.06,"rate_unit":"Credit"},{"model_name":"minimax-m2.5","description":"MiniMax M2.5 model","model_id":"minimax-m2.5","context_window_tokens":196000,"rate_multiplier":0.25,"rate_unit":"Credit"}],"default_model":"auto"}`

func TestParseModelsReadsTheRealKiroCLIOutput(t *testing.T) {
	got, err := parseModels([]byte(realListModelsOutput))
	want := "auto,claude-opus-5.5,claude-sonnet-5.5,claude-haiku-5.5,minimax-m2.5"
	if err != nil || strings.Join(got, ",") != want {
		t.Fatalf("parseModels() = %v, %v; quiero %s", got, err, want)
	}
}

func TestListModelsReportsATimeout(t *testing.T) {
	fakeRun(t, func(ctx context.Context, _ string, _ []string) ([]byte, []byte, error) {
		<-ctx.Done()
		return nil, nil, ctx.Err()
	})
	// listTimeout es una constante: se prueba con un contexto que vence enseguida.
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if _, err := ListModels(ctx); kindOf(t, err) != KindTimeout {
		t.Fatalf("ListModels() = %v; quiero %s", err, KindTimeout)
	}
}

func TestResolveBinaryReportsAMissingCLI(t *testing.T) {
	previous := lookPath
	lookPath = func(string) (string, error) { return "", errors.New("no está") }
	t.Cleanup(func() { lookPath = previous })
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if _, err := resolveBinary(); kindOf(t, err) != KindMissingBinary {
		t.Fatalf("resolveBinary() = %v; quiero %s", err, KindMissingBinary)
	}
	if _, err := ListModels(context.Background()); kindOf(t, err) != KindMissingBinary {
		t.Fatalf("ListModels() sin binario = %v", err)
	}
}

// TestResolveBinaryFindsTheWindowsInstallOutsideThePath fija el caso real: el instalador
// añade %LOCALAPPDATA%\Kiro-Cli al PATH del usuario, pero el panel ya en marcha no lo ve.
func TestResolveBinaryFindsTheWindowsInstallOutsideThePath(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("la carpeta de instalación de Kiro CLI solo se busca en Windows")
	}
	previous := lookPath
	lookPath = func(string) (string, error) { return "", errors.New("no está en el PATH") }
	t.Cleanup(func() { lookPath = previous })
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	dir := filepath.Join(local, "Kiro-Cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "kiro-cli.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := resolveBinary(); err != nil || got != exe {
		t.Fatalf("resolveBinary() = %q, %v; quiero %q", got, err, exe)
	}
}

func TestParseModelsAcceptsTheKnownShapes(t *testing.T) {
	for _, tt := range []struct{ name, in, want string }{
		{"lista de textos", `["a","b","a"]`, "a,b"},
		{"lista de objetos", `[{"id":"a"},{"model_id":"b"},{"modelId":"c"},{"nombre":"x"}]`, "a,b,c"},
		{"objeto con models", `{"models":[{"id":"a"}]}`, "a"},
		{"por defecto primero", `{"defaultModel":"b","available_models":["a","b"]}`, "b,a"},
		{"descarta controles y vacíos", `["a\nb","", "  ","ok"]`, "ok"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseModels([]byte(tt.in))
			if err != nil || strings.Join(got, ",") != tt.want {
				t.Fatalf("parseModels(%s) = %v, %v; quiero %s", tt.in, got, err, tt.want)
			}
		})
	}
	for _, in := range []string{`{}`, `42`, `{"otra":[1]}`, ``} {
		if _, err := parseModels([]byte(in)); kindOf(t, err) != KindUnreadableOutput {
			t.Errorf("parseModels(%q) debe ser %s, es %v", in, KindUnreadableOutput, err)
		}
	}
}
