package opencode

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRuntimeMajor(t *testing.T) {
	for _, tt := range []struct {
		version string
		want    int
	}{{"1.18.30", 1}, {"2.0.4", 2}, {"opencode 2.0.4", 2}, {"opencode v2.0.4", 2}, {"2.0.4\n", 2}, {"3.0.0", 0}, {"2.0.4-beta.1", 0}, {"failure 2.0.4", 0}, {"", 0}} {
		t.Run(tt.version, func(t *testing.T) {
			if got := ParseRuntimeMajor(tt.version); int(got) != tt.want {
				t.Fatalf("major %v", got)
			}
		})
	}
}
func TestDetectRuntimeMajorBounded(t *testing.T) {
	old := VersionRunnerOverride
	t.Cleanup(func() { VersionRunnerOverride = old })
	VersionRunnerOverride = func(ctx context.Context, cmd Command) (CommandOutput, error) {
		if cmd.Path != "opencode" || len(cmd.Args) != 1 || cmd.Args[0] != "--version" || cmd.OutputLimit != 4096 {
			t.Fatalf("unsafe probe %+v", cmd)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("unbounded probe")
		}
		return CommandOutput{Stdout: []byte("2.0.4")}, nil
	}
	if got, err := DetectRuntimeMajor(context.Background()); got != RuntimeV2 || err != nil {
		t.Fatalf("%v %v", got, err)
	}
	VersionRunnerOverride = func(context.Context, Command) (CommandOutput, error) { return CommandOutput{}, errors.New("missing") }
	if _, err := DetectRuntimeMajor(context.Background()); err == nil {
		t.Fatal("unknown version accepted")
	}
}

// RF-WEB-14: el fallo de «opencode --version» llega al usuario (también al instalar OpenCode
// desde el dashboard) con la orden y la causa, no con un mensaje genérico.
func TestDetectRuntimeMajorExplainsTheCause(t *testing.T) {
	oldRunner, oldTimeout := VersionRunnerOverride, runtimeProbeTimeout
	t.Cleanup(func() { VersionRunnerOverride, runtimeProbeTimeout = oldRunner, oldTimeout })
	runtimeProbeTimeout = 20 * time.Millisecond

	notFound := &exec.Error{Name: "opencode", Err: exec.ErrNotFound}
	cases := []struct {
		name   string
		runner CommandRunner
		want   []string
		is     error
	}{
		{"sin ejecutable", func(context.Context, Command) (CommandOutput, error) { return CommandOutput{}, notFound },
			[]string{"no se encontró el ejecutable opencode en el PATH"}, exec.ErrNotFound},
		{"límite de tiempo", func(ctx context.Context, _ Command) (CommandOutput, error) {
			<-ctx.Done()
			return CommandOutput{}, ctx.Err()
		},
			[]string{"no respondió en 20ms", "vuelve a intentarlo"}, context.DeadlineExceeded},
		{"salida enorme", func(context.Context, Command) (CommandOutput, error) {
			return CommandOutput{}, &CatalogError{Kind: CatalogErrorOutputTooLarge}
		}, []string{"supera el límite de 4096 bytes"}, nil},
		{"falla al ejecutar", func(context.Context, Command) (CommandOutput, error) {
			return CommandOutput{Stderr: []byte("\nError: Cannot find module 'x'\n    at node:internal\n")}, errors.New("exit status 1")
		}, []string{"falló: exit status 1", "(salida: Error: Cannot find module 'x')"}, nil},
		{"versión no reconocida", func(context.Context, Command) (CommandOutput, error) {
			return CommandOutput{Stdout: []byte("opencode 3.0.0\n")}, nil
		}, []string{"no devolvió una versión estable 1.x o 2.x", "(salida: opencode 3.0.0)"}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			VersionRunnerOverride = tc.runner
			major, err := DetectRuntimeMajor(context.Background())
			if major != RuntimeUnknown || err == nil {
				t.Fatalf("DetectRuntimeMajor = %v, %v; quiero RuntimeUnknown y un error", major, err)
			}
			msg := err.Error()
			for _, want := range append([]string{"opencode --version", "no se seleccionaron sus recursos gestionados"}, tc.want...) {
				if !strings.Contains(msg, want) {
					t.Errorf("el error no contiene %q: %s", want, msg)
				}
			}
			if strings.Contains(msg, "unavailable or unsupported") {
				t.Errorf("queda el mensaje genérico: %s", msg)
			}
			if tc.is != nil && !errors.Is(err, tc.is) {
				t.Errorf("el error no conserva %v: %v", tc.is, err)
			}
		})
	}
}

func TestOutputExcerptCutsLongLines(t *testing.T) {
	long := strings.Repeat("x", 250)
	if got := outputExcerpt(CommandOutput{Stdout: []byte(long)}); got != strings.Repeat("x", 200)+"…" {
		t.Errorf("outputExcerpt de una línea larga = %q", got)
	}
	if got := outputExcerpt(CommandOutput{Stderr: []byte("  \n"), Stdout: []byte("2.0.4\n")}); got != "2.0.4" {
		t.Errorf("con stderr en blanco debe usar stdout: %q", got)
	}
	if got := outputExcerpt(CommandOutput{}); got != "" {
		t.Errorf("sin salida no hay extracto: %q", got)
	}
}
