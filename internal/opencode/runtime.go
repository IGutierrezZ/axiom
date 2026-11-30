package opencode

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// RuntimeMajor is executable evidence, never inferred from user config keys.
type RuntimeMajor int

const (
	RuntimeUnknown RuntimeMajor = iota
	RuntimeV1
	RuntimeV2
)

var stableRuntimeVersion = regexp.MustCompile(`^(?:opencode |OpenCode )?v?([12])\.[0-9]+\.[0-9]+$`)

func ParseRuntimeMajor(version string) RuntimeMajor {
	match := stableRuntimeVersion.FindStringSubmatch(strings.TrimSpace(version))
	if len(match) != 2 {
		return RuntimeUnknown
	}
	if match[1] == "2" {
		return RuntimeV2
	}
	return RuntimeV1
}

// VersionRunnerOverride is a process seam for isolated tests, like adapter
// LookPathOverride. Production probes only --version with bounded output/time.
var VersionRunnerOverride CommandRunner = runCatalogCommand

// runtimeProbeTimeout acota «opencode --version»; es una variable para que las pruebas del
// límite no esperen los 3 s.
var runtimeProbeTimeout = 3 * time.Second

func DetectRuntimeMajor(ctx context.Context) (RuntimeMajor, error) {
	probeCtx, cancel := context.WithTimeout(ctx, runtimeProbeTimeout)
	defer cancel()
	output, err := VersionRunnerOverride(probeCtx, Command{Path: "opencode", Args: []string{"--version"}, OutputLimit: 4096})
	if err == nil && len(output.Stdout) <= 4096 && len(output.Stderr) <= 4096 {
		if major := ParseRuntimeMajor(string(output.Stdout)); major != RuntimeUnknown {
			return major, nil
		}
	}
	return RuntimeUnknown, newRuntimeProbeError(probeCtx, output, err)
}

// runtimeProbeError explica por qué no se pudo leer la versión de OpenCode: la orden, la causa
// y un extracto de lo que contestó. Conserva el error de la ejecución para errors.Is.
type runtimeProbeError struct {
	msg string
	err error
}

func (e *runtimeProbeError) Error() string { return e.msg }

func (e *runtimeProbeError) Unwrap() error { return e.err }

// newRuntimeProbeError distingue el ejecutable ausente, el límite de tiempo agotado, la salida
// demasiado grande, el fallo al ejecutar y la versión que no se reconoce. Antes todos daban el
// mismo mensaje genérico, que no decía al usuario qué arreglar.
func newRuntimeProbeError(ctx context.Context, output CommandOutput, err error) error {
	var catalogErr *CatalogError
	var cause string
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		cause = fmt.Sprintf("no respondió en %s; el primer arranque puede tardar más, vuelve a intentarlo", runtimeProbeTimeout)
	case errors.Is(err, exec.ErrNotFound):
		cause = "no se encontró el ejecutable opencode en el PATH del proceso"
	case errors.As(err, &catalogErr) && catalogErr.Kind == CatalogErrorOutputTooLarge:
		cause = "su salida supera el límite de 4096 bytes"
	case err != nil:
		cause = "falló: " + err.Error()
	default:
		cause = "no devolvió una versión estable 1.x o 2.x que Axiom reconozca"
	}
	msg := "no se pudo leer la versión de OpenCode con «opencode --version»: " + cause
	if excerpt := outputExcerpt(output); excerpt != "" {
		msg += " (salida: " + excerpt + ")"
	}
	return &runtimeProbeError{msg: msg + "; no se seleccionaron sus recursos gestionados", err: err}
}

// outputExcerpt devuelve la primera línea no vacía de stderr o, si no hay, de stdout, recortada
// a 200 caracteres.
func outputExcerpt(output CommandOutput) string {
	for _, raw := range [][]byte{output.Stderr, output.Stdout} {
		text := strings.TrimSpace(string(raw))
		if text == "" {
			continue
		}
		line, _, _ := strings.Cut(text, "\n")
		line = strings.TrimSpace(line)
		if runes := []rune(line); len(runes) > 200 {
			line = string(runes[:200]) + "…"
		}
		return line
	}
	return ""
}
func (major RuntimeMajor) PluginAssetDirectory() (string, error) {
	switch major {
	case RuntimeV1:
		return "opencode/plugins/", nil
	case RuntimeV2:
		return "opencode/plugins-v2/", nil
	}
	return "", errors.New("OpenCode runtime major is unknown")
}
func (major RuntimeMajor) PluginDependency() (string, error) {
	switch major {
	case RuntimeV1:
		return "@opencode-ai/plugin@latest", nil
	case RuntimeV2:
		return "@opencode/plugin@2.0.4", nil
	}
	return "", errors.New("OpenCode runtime major is unknown")
}
