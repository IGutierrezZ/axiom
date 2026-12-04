package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/diagnostics"
	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

// ErrDoctorUnhealthy lo devuelve RunDoctor, después de imprimir el informe, cuando
// alguna comprobación ha fallado: `axiom doctor` termina entonces con código 1. Los
// avisos no lo provocan.
var ErrDoctorUnhealthy = errors.New("el diagnóstico tiene comprobaciones fallidas")

const doctorUsage = `Uso: axiom doctor [--json]

Diagnóstico de solo lectura del ecosistema y del proyecto de la carpeta actual.

Opciones:
  --json    imprime el informe en JSON (el mismo documento que el panel)
  --help    muestra esta ayuda

Termina con código 1 si alguna comprobación falla.
`

// doctorArgs son las opciones de `axiom doctor`.
type doctorArgs struct {
	json bool
	help bool
}

// parseDoctorArgs acepta solo las opciones conocidas: cualquier otra, o un
// argumento suelto, es un error y el diagnóstico no se ejecuta.
func parseDoctorArgs(args []string) (doctorArgs, error) {
	var parsed doctorArgs
	for _, arg := range args {
		switch arg {
		case "--json":
			parsed.json = true
		case "--help", "-h":
			parsed.help = true
		default:
			if strings.HasPrefix(arg, "-") {
				return doctorArgs{}, fmt.Errorf("opción desconocida de axiom doctor: %s (usa axiom doctor --help)", arg)
			}
			return doctorArgs{}, fmt.Errorf("axiom doctor no admite argumentos: %s (usa axiom doctor --help)", arg)
		}
	}
	return parsed, nil
}

// RunDoctor ejecuta las comprobaciones del doctor y escribe el informe en w, en
// texto o, con --json, en JSON. El proyecto es el que contiene la carpeta actual:
// se resuelve aquí, una vez, y el núcleo solo ve la raíz resultante. Con alguna
// comprobación fallida devuelve ErrDoctorUnhealthy después de escribir el informe.
func RunDoctor(ctx context.Context, args []string, w io.Writer) error {
	opts, err := parseDoctorArgs(args)
	if err != nil {
		return err
	}
	if opts.help {
		_, _ = io.WriteString(w, doctorUsage)
		return nil
	}
	homeDir, err := osUserHomeDirDoctor()
	if err != nil {
		return fmt.Errorf("resolve home directory: %w", err)
	}
	var root string
	if cwd, cwdErr := os.Getwd(); cwdErr == nil {
		root, _ = workspace.ResolveRoot(cwd, homeDir)
	}
	checks, installedState := buildDoctorChecks(doctor.Options{Home: homeDir, Root: root})
	result := (doctor.Runner{Checks: checks}).Run(ctx)

	if opts.json {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(diagnostics.NewReport(result, root, time.Now())); err != nil {
			return fmt.Errorf("escribir el informe JSON: %w", err)
		}
	} else {
		footprint := collectMachineFootprint(homeDir, root, installedState)
		renderDoctorReportWithFootprint(w, result, &footprint)
	}
	if result.Failed() {
		return ErrDoctorUnhealthy
	}
	return nil
}
