package cli

import (
	"bytes"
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
var ErrDoctorUnhealthy = errors.New("el diagnóstico tiene comprobaciones fallidas: aplica sus remedios y vuelve a ejecutar axiom doctor")

// doctorUILogPath es la ruta de ui.log que lee el paquete; las pruebas la sustituyen.
var doctorUILogPath = diagnostics.UILogPath

const doctorUsage = `Uso: axiom doctor [--json] [--bundle <fichero.zip>]

Diagnóstico de solo lectura del ecosistema y del proyecto de la carpeta actual.

Opciones:
  --json                  imprime el informe en JSON (el mismo documento que el panel)
  --bundle <fichero.zip>  guarda además un paquete de diagnóstico anonimizado para
                          soporte: informe, versión, plataforma, axiom.yaml y las
                          últimas líneas de ui.log, con el HOME como ~ y sin secretos
  --help                  muestra esta ayuda

Termina con código 1 si alguna comprobación falla.
`

// doctorArgs son las opciones de `axiom doctor`.
type doctorArgs struct {
	json   bool
	help   bool
	bundle string
}

// errBundlePath es el error de --bundle sin ruta.
var errBundlePath = errors.New("--bundle necesita la ruta del fichero .zip: axiom doctor --bundle diagnostico.zip")

// parseDoctorArgs acepta solo las opciones conocidas: cualquier otra, o un
// argumento suelto, es un error y el diagnóstico no se ejecuta.
func parseDoctorArgs(args []string) (doctorArgs, error) {
	var parsed doctorArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			parsed.json = true
		case arg == "--help" || arg == "-h":
			parsed.help = true
		case arg == "--bundle":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return doctorArgs{}, errBundlePath
			}
			i++
			parsed.bundle = args[i]
		case strings.HasPrefix(arg, "--bundle="):
			parsed.bundle = strings.TrimPrefix(arg, "--bundle=")
			if parsed.bundle == "" {
				return doctorArgs{}, errBundlePath
			}
		case strings.HasPrefix(arg, "-"):
			return doctorArgs{}, fmt.Errorf("opción desconocida de axiom doctor: %s (usa axiom doctor --help)", arg)
		default:
			return doctorArgs{}, fmt.Errorf("axiom doctor no admite argumentos: %s (usa axiom doctor --help)", arg)
		}
	}
	return parsed, nil
}

// RunDoctor ejecuta las comprobaciones del doctor y escribe el informe en w, en
// texto o, con --json, en JSON; con --bundle guarda además el paquete de
// diagnóstico. El proyecto es el que contiene la carpeta actual: se resuelve aquí,
// una vez, y el núcleo solo ve la raíz resultante. Con alguna comprobación fallida
// devuelve ErrDoctorUnhealthy después de escribir el informe y el paquete.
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
	now := time.Now()
	report := diagnostics.NewReport(result, root, now)

	if opts.json {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return fmt.Errorf("escribir el informe JSON: %w", err)
		}
	} else {
		footprint := collectMachineFootprint(homeDir, root, installedState)
		renderDoctorReportWithFootprint(w, result, &footprint)
	}
	if opts.bundle != "" {
		if err := writeDoctorBundle(opts.bundle, report, homeDir, root, now); err != nil {
			return err
		}
		if !opts.json {
			_, _ = fmt.Fprintf(w, "Paquete de diagnóstico: %s\n", opts.bundle)
		}
	}
	if result.Failed() {
		return ErrDoctorUnhealthy
	}
	return nil
}

// writeDoctorBundle arma el paquete en memoria y lo guarda en path, solo legible
// por su dueño.
func writeDoctorBundle(path string, report diagnostics.Report, home, root string, now time.Time) error {
	uiLog, _ := doctorUILogPath()
	var buf bytes.Buffer
	if err := diagnostics.WriteBundle(&buf, diagnostics.Bundle{
		Report: report, Version: AppVersion, Home: home, Root: root, UILog: uiLog, Now: now,
	}); err != nil {
		return fmt.Errorf("generar el paquete de diagnóstico: %w", err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("guardar el paquete de diagnóstico: %w", err)
	}
	return nil
}
